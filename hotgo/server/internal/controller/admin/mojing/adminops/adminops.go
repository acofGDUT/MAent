package adminops

import (
	"context"
	"io"
	"strconv"

	adminopsapi "hotgo/api/admin/mojing/adminops"
	"hotgo/internal/library/contexts"
	"hotgo/internal/logic/mojing/shared"
	"hotgo/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

const maxFirmwareUploadBytes = 64 << 20

type Controller struct{}

func New() *Controller {
	return &Controller{}
}

func (c *Controller) Overview(ctx context.Context, req *adminopsapi.OverviewReq) (*adminopsapi.MapRes, error) {
	return mapRes(service.MojingAdminOps().Overview(ctx, g.Map{}))
}

func (c *Controller) DeviceTroubleshooting(ctx context.Context, req *adminopsapi.DeviceTroubleshootingReq) (*adminopsapi.MapRes, error) {
	return mapRes(service.MojingAdminOps().DeviceTroubleshooting(ctx, req.DeviceID, g.Map{}))
}

func (c *Controller) AuditLogs(ctx context.Context, req *adminopsapi.AuditLogsReq) (*adminopsapi.MapRes, error) {
	return mapRes(service.MojingAdminOps().AuditLogs(ctx, g.Map{
		"target_type": req.TargetType,
		"target_id":   req.TargetID,
		"trace_id":    req.TraceID,
		"limit":       req.Limit,
	}))
}

func (c *Controller) RetryActivation(ctx context.Context, req *adminopsapi.RetryActivationReq) (*adminopsapi.MapRes, error) {
	return mapRes(service.MojingAdminOps().RetryActivation(ctx, req.DeviceID, g.Map{
		"actor_admin_id": adminActorID(ctx),
		"reason":         req.Reason,
		"trace_id":       adminTraceID(ctx, req.TraceID),
	}))
}

func (c *Controller) SetFirmwareLatest(ctx context.Context, req *adminopsapi.SetFirmwareLatestReq) (*adminopsapi.MapRes, error) {
	return mapRes(service.MojingAdminOps().SetFirmwareLatest(ctx, req.ReleaseID, g.Map{
		"actor_admin_id": adminActorID(ctx),
		"reason":         req.Reason,
		"trace_id":       adminTraceID(ctx, req.TraceID),
	}))
}

func (c *Controller) PublishFirmwareRelease(ctx context.Context, req *adminopsapi.PublishFirmwareReleaseReq) (*adminopsapi.MapRes, error) {
	r := g.RequestFromCtx(ctx)
	file := r.GetUploadFile("file")
	if file == nil {
		return nil, gerror.New("FIRMWARE_FILE_REQUIRED")
	}
	opened, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer opened.Close()
	content, err := io.ReadAll(io.LimitReader(opened, maxFirmwareUploadBytes+1))
	if err != nil {
		return nil, err
	}
	if len(content) == 0 || len(content) > maxFirmwareUploadBytes {
		return nil, gerror.New("FIRMWARE_FILE_SIZE_INVALID")
	}
	return mapRes(service.MojingAdminOps().PublishFirmwareRelease(ctx, g.Map{
		"actor_admin_id": adminActorID(ctx), "reason": req.Reason, "trace_id": adminTraceID(ctx, req.TraceID),
		"hardware_model": req.HardwareModel, "firmware_channel": req.FirmwareChannel,
		"version_code": req.VersionCode, "version_name": req.VersionName, "release_notes": req.ReleaseNotes,
		"set_latest": req.SetLatest, "filename": file.Filename, "artifact_content": content,
	}))
}

func (c *Controller) RetryOTA(ctx context.Context, req *adminopsapi.RetryOTAReq) (*adminopsapi.MapRes, error) {
	return mapRes(service.MojingAdminOps().RetryOTA(ctx, req.DeviceID, g.Map{
		"actor_admin_id": adminActorID(ctx),
		"reason":         req.Reason,
		"trace_id":       adminTraceID(ctx, req.TraceID),
	}))
}

func (c *Controller) ReplayCommand(ctx context.Context, req *adminopsapi.ReplayCommandReq) (*adminopsapi.MapRes, error) {
	return mapRes(service.MojingAdminOps().ReplayCommand(ctx, req.DeviceID, req.CommandID, g.Map{
		"actor_admin_id": adminActorID(ctx),
		"reason":         req.Reason,
		"trace_id":       adminTraceID(ctx, req.TraceID),
	}))
}

func (c *Controller) UnbindDevice(ctx context.Context, req *adminopsapi.UnbindDeviceReq) (*adminopsapi.MapRes, error) {
	return mapRes(service.MojingAdminOps().UnbindDevice(ctx, req.DeviceID, g.Map{
		"actor_admin_id": adminActorID(ctx),
		"reason":         req.Reason,
		"trace_id":       adminTraceID(ctx, req.TraceID),
	}))
}

func (c *Controller) DisableDevice(ctx context.Context, req *adminopsapi.DisableDeviceReq) (*adminopsapi.MapRes, error) {
	return mapRes(service.MojingAdminOps().DisableDevice(ctx, req.DeviceID, g.Map{
		"actor_admin_id": adminActorID(ctx),
		"reason":         req.Reason,
		"trace_id":       adminTraceID(ctx, req.TraceID),
	}))
}

func (c *Controller) RetireDevice(ctx context.Context, req *adminopsapi.RetireDeviceReq) (*adminopsapi.MapRes, error) {
	return mapRes(service.MojingAdminOps().RetireDevice(ctx, req.DeviceID, g.Map{
		"actor_admin_id": adminActorID(ctx),
		"reason":         req.Reason,
		"trace_id":       adminTraceID(ctx, req.TraceID),
	}))
}

func (c *Controller) RetryLicense(ctx context.Context, req *adminopsapi.RetryLicenseReq) (*adminopsapi.MapRes, error) {
	return mapRes(service.MojingAdminOps().RetryLicense(ctx, req.DeviceID, req.Provider, g.Map{
		"actor_admin_id": adminActorID(ctx),
		"reason":         req.Reason,
		"trace_id":       adminTraceID(ctx, req.TraceID),
	}))
}

func mapRes(result g.Map, err error) (*adminopsapi.MapRes, error) {
	if err != nil {
		return nil, err
	}
	return &adminopsapi.MapRes{Result: result}, nil
}

func adminActorID(ctx context.Context) string {
	if userID := contexts.GetUserId(ctx); userID > 0 {
		return strconv.FormatInt(userID, 10)
	}
	return ""
}

func adminTraceID(ctx context.Context, fallback string) string {
	if r := g.RequestFromCtx(ctx); r != nil {
		return shared.FirstText(r.Header.Get("X-Trace-Id"), fallback)
	}
	return fallback
}
