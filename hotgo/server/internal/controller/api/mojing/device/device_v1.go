package device

import (
	"context"

	v1 "hotgo/api/api/mojing/device/v1"
	mojingctx "hotgo/internal/controller/api/mojing/shared"
	"hotgo/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

func (c *ControllerV1) MyDevices(ctx context.Context, req *v1.MyDevicesReq) (*v1.MapRes, error) {
	return mapRes(service.MojingDevice().MyDevices(ctx, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) CreatePairingSession(ctx context.Context, req *v1.CreatePairingSessionReq) (*v1.MapRes, error) {
	return mapRes(service.MojingDevice().CreatePairingSession(ctx, g.Map{"device_hint": req.DeviceHint, "operation_type": req.OperationType, "device_id": req.DeviceID}, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) ConfirmPairingWiFiSent(ctx context.Context, req *v1.ConfirmPairingWiFiSentReq) (*v1.MapRes, error) {
	return mapRes(service.MojingDevice().ConfirmPairingWiFiSent(ctx, req.PairingSessionID, nil, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) CancelPairingSession(ctx context.Context, req *v1.CancelPairingSessionReq) (*v1.MapRes, error) {
	return mapRes(service.MojingDevice().CancelPairingSession(ctx, req.PairingSessionID, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) PairingSessionStatus(ctx context.Context, req *v1.PairingSessionStatusReq) (*v1.MapRes, error) {
	return mapRes(service.MojingDevice().PairingSessionStatus(ctx, req.PairingSessionID, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) BindDevice(ctx context.Context, req *v1.BindDeviceReq) (*v1.MapRes, error) {
	return mapRes(service.MojingDevice().BindDevice(ctx, req.DeviceID, g.Map{"alias": req.Alias}, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) UnbindDevice(ctx context.Context, req *v1.UnbindDeviceReq) (*v1.MapRes, error) {
	return mapRes(service.MojingDevice().UnbindDevice(ctx, req.DeviceID, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) SetDefaultDevice(ctx context.Context, req *v1.SetDefaultDeviceReq) (*v1.MapRes, error) {
	return mapRes(service.MojingDevice().SetDefaultDevice(ctx, req.DeviceID, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) DeviceSnapshot(ctx context.Context, req *v1.DeviceSnapshotReq) (*v1.MapRes, error) {
	return mapRes(service.MojingDevice().DeviceSnapshot(ctx, req.DeviceID, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) CreateDeviceCommand(ctx context.Context, req *v1.CreateDeviceCommandReq) (*v1.MapRes, error) {
	return mapRes(service.MojingDevice().CreateDeviceCommand(ctx, req.DeviceID, g.Map{"command_id": req.CommandID, "command": req.Command, "data": req.Data}, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) GetDeviceCommand(ctx context.Context, req *v1.GetDeviceCommandReq) (*v1.MapRes, error) {
	return mapRes(service.MojingDevice().GetDeviceCommand(ctx, req.DeviceID, req.CommandID, mojingctx.RequestMeta(ctx)))
}

func mapRes(result g.Map, err error) (*v1.MapRes, error) {
	if err != nil {
		return nil, err
	}
	return &v1.MapRes{Result: result}, nil
}
