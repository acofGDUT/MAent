// Package router
// @Link  https://github.com/bufanyun/hotgo
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/bufanyun/hotgo/blob/master/LICENSE
package router

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"hotgo/internal/consts"
	"hotgo/internal/logic/mojing/shared"
	"hotgo/internal/model/mojingconfig"
	"hotgo/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gctx"
)

const maxVendorFirmwareUploadBytes = 64 << 20

func writeHardwarePhotoTrigger(r *ghttp.Request, code int, msg string, data bool) {
	r.Response.Status = 200
	r.Response.WriteJson(g.Map{
		"code": code,
		"msg":  msg,
		"data": data,
	})
}

func hardwarePhotoTrigger(r *ghttp.Request) {
	req := r.GetMap()
	if req == nil {
		req = g.Map{}
	}
	var jsonReq map[string]interface{}
	if body := r.GetBody(); len(body) > 0 {
		if err := json.Unmarshal(body, &jsonReq); err == nil {
			for key, value := range jsonReq {
				req[key] = value
			}
		}
	}
	deviceCode := strings.TrimSpace(g.NewVar(req["deviceCode"]).String())
	if deviceCode == "" {
		deviceCode = strings.TrimSpace(g.NewVar(req["device_code"]).String())
	}
	deviceID := strings.TrimSpace(g.NewVar(req["deviceId"]).String())
	if deviceID == "" {
		deviceID = strings.TrimSpace(g.NewVar(req["device_id"]).String())
	}
	quality := strings.TrimSpace(g.NewVar(req["quality"]).String())
	if quality == "" {
		quality = "medium"
	}
	if deviceID == "" && deviceCode == "" {
		writeHardwarePhotoTrigger(r, 1, "MISSING_DEVICE_CODE", false)
		return
	}

	id, err := service.MojingDevice().ResolveDeviceIDByCode(r.Context(), deviceID, deviceCode)
	if err != nil {
		logMojingError(r, err)
		writeHardwarePhotoTrigger(r, 1, err.Error(), false)
		return
	}
	owner, err := service.MojingDevice().ActiveBindingOwner(r.Context(), id)
	if err != nil {
		logMojingError(r, err)
		writeHardwarePhotoTrigger(r, 1, err.Error(), false)
		return
	}
	if owner == "" {
		writeHardwarePhotoTrigger(r, 1, "DEVICE_NOT_BOUND", false)
		return
	}

	_, err = service.MojingDevice().CreateInternalCommand(r.Context(), service.MojingDeviceCommandInput{
		DeviceID: id,
		UserID:   owner,
		Source:   "internal",
		Command:  "capture_photo",
		Data:     g.Map{"quality": quality},
		TraceID:  r.Header.Get("X-Trace-Id"),
		MarkSent: true,
	})
	if err != nil {
		logMojingError(r, err)
		writeHardwarePhotoTrigger(r, 1, err.Error(), false)
		return
	}
	writeHardwarePhotoTrigger(r, 0, "", true)
}

// RegisterMojingInternalRoutes registers Mojing internal/public routes into the HotGo GoFrame server.
func RegisterMojingInternalRoutes(ctx context.Context, group *ghttp.RouterGroup) {
	registerMojingA2ARoutes(ctx, group)
	group.POST("/internal/devices/register", mojingJSON(func(r *ghttp.Request) (g.Map, error) {
		return service.MojingDevice().RegisterDevice(r.Context(), r.GetMap())
	}))
	group.POST("/mojing/app-api/hardware/photo/trigger", hardwarePhotoTrigger)
	group.POST("/internal/devices/{device_id}/activate", mojingJSON(func(r *ghttp.Request) (g.Map, error) {
		auth, _, err := mojingDeviceAuth(r, g.Map{"device_id": r.Get("device_id").String()})
		if err != nil {
			return nil, err
		}
		return service.MojingDevice().ActivateDevice(r.Context(), auth.DeviceID)
	}))
	group.GET("/internal/devices/{device_id}/license-credential", mojingJSON(func(r *ghttp.Request) (g.Map, error) {
		auth, _, err := mojingDeviceAuth(r, g.Map{"device_id": r.Get("device_id").String()})
		if err != nil {
			return nil, err
		}
		return service.MojingLicense().LicenseCredential(r.Context(), auth.DeviceID, r.Get("provider").String())
	}))
	group.POST("/internal/devices/{device_id}/license/activate", mojingJSON(func(r *ghttp.Request) (g.Map, error) {
		auth, req, err := mojingDeviceAuth(r, r.GetMap())
		if err != nil {
			return nil, err
		}
		provider := g.NewVar(req["provider"]).String()
		if provider == "" {
			provider = "volc_rtc"
		}
		return service.MojingLicense().ActivateLicense(r.Context(), auth.DeviceID, provider, req)
	}))
	group.POST("/internal/devices/{device_id}/rtc/credential", mojingJSON(func(r *ghttp.Request) (g.Map, error) {
		req := r.GetMap()
		req["device_id"] = r.Get("device_id").String()
		return service.MojingRTC().GetCredential(r.Context(), req, mojingMeta(r))
	}))
	group.POST("/internal/mqtt/presence", mojingJSON(func(r *ghttp.Request) (g.Map, error) {
		_, req, err := mojingDeviceAuth(r, r.GetMap())
		if err != nil {
			return nil, err
		}
		return service.MojingDevice().MQTTPresence(r.Context(), req, mojingMeta(r))
	}))
	group.POST("/internal/mqtt/state", mojingJSON(func(r *ghttp.Request) (g.Map, error) {
		_, req, err := mojingDeviceAuth(r, r.GetMap())
		if err != nil {
			return nil, err
		}
		return service.MojingDevice().MQTTState(r.Context(), req, mojingMeta(r))
	}))
	group.POST("/internal/mqtt/command-responses", mojingJSON(func(r *ghttp.Request) (g.Map, error) {
		_, req, err := mojingDeviceAuth(r, r.GetMap())
		if err != nil {
			return nil, err
		}
		return service.MojingDevice().MQTTCommandResponse(r.Context(), req, mojingMeta(r))
	}))
	group.POST("/internal/agent/device-commands", mojingJSON(func(r *ghttp.Request) (g.Map, error) {
		return service.MojingDevice().AgentDeviceCommand(r.Context(), r.GetMap(), mojingMeta(r))
	}))
	// agent 的 device_status 工具解析 {code:0,data:{allFields|fieldValue}}，不能用 mojingJSON 的 {code:"OK"} 封装
	group.POST("/internal/agent/device-status", func(r *ghttp.Request) {
		data, err := service.MojingDevice().AgentDeviceStatus(r.Context(), r.GetMap(), mojingMeta(r))
		if err != nil {
			logMojingError(r, err)
			r.Response.Status = 400
			r.Response.WriteJson(g.Map{
				"code":      -1,
				"msg":       err.Error(),
				"trace_id":  r.Header.Get("X-Trace-Id"),
				"timestamp": gtimeNow(),
			})
			return
		}
		r.Response.WriteJson(g.Map{
			"code":      0,
			"msg":       "ok",
			"data":      data,
			"trace_id":  r.Header.Get("X-Trace-Id"),
			"timestamp": gtimeNow(),
		})
	})
	group.POST("/internal/agent/chat-messages", mojingJSON(func(r *ghttp.Request) (g.Map, error) {
		return service.MojingChat().ProjectAgentMessage(r.Context(), r.GetMap(), mojingMeta(r))
	}))
	group.POST("/internal/agent/media-download-url", mojingJSON(func(r *ghttp.Request) (g.Map, error) {
		return service.MojingChat().RefreshAgentImageDownload(r.Context(), r.GetMap(), mojingMeta(r))
	}))
	group.POST("/internal/agent/hardware-dialogues", mojingJSON(func(r *ghttp.Request) (g.Map, error) {
		return service.MojingChat().ProjectAgentHardwareDialogue(r.Context(), r.GetMap(), mojingMeta(r))
	}))
	group.POST("/internal/hardware-dialogues", mojingJSON(func(r *ghttp.Request) (g.Map, error) {
		_, req, err := mojingDeviceAuth(r, r.GetMap())
		if err != nil {
			return nil, err
		}
		return service.MojingChat().ProjectHardwareDialogue(r.Context(), req, mojingMeta(r))
	}))
	group.POST("/internal/commands/{command_id}/timeout", mojingJSON(func(r *ghttp.Request) (g.Map, error) {
		return service.MojingDevice().CommandTimeout(r.Context(), r.Get("command_id").String(), mojingMeta(r))
	}))
	group.GET("/media/assets/{asset_id}", func(r *ghttp.Request) {
		target, err := service.MojingMedia().MediaDownloadURL(r.Context(), r.Get("asset_id").String())
		if err != nil {
			r.Response.WriteStatus(404, "media asset not ready")
			return
		}
		r.Response.RedirectTo(target, 302)
	})
	group.GET("/media/captures/{command_id}", func(r *ghttp.Request) {
		target, err := service.MojingMedia().CaptureDownloadURL(r.Context(), r.Get("command_id").String())
		if err != nil {
			r.Response.WriteStatus(404, "capture image not ready")
			return
		}
		r.Response.RedirectTo(target, 302)
	})
	group.GET("/api/mojing/firmware/releases/{release_id}/download", func(r *ghttp.Request) {
		target, err := service.MojingFirmware().FirmwareDownloadURL(r.Context(), r.Get("release_id").String())
		if err != nil {
			r.Response.WriteStatus(404, "firmware release not found")
			return
		}
		r.Response.RedirectTo(target, 302)
	})
	group.GET("/vendor/mojing/firmware/releases", mojingJSON(func(r *ghttp.Request) (g.Map, error) {
		return service.MojingVendorOps().ListFirmwareReleases(r.Context(), r.Header.Get("Authorization"), r.GetMap())
	}))
	group.POST("/vendor/mojing/firmware/releases", mojingJSON(func(r *ghttp.Request) (g.Map, error) {
		authorization := r.Header.Get("Authorization")
		if err := service.MojingVendorOps().Authorize(r.Context(), authorization); err != nil {
			return nil, err
		}
		file := r.GetUploadFile("file")
		if file == nil {
			return nil, gerror.New("FIRMWARE_FILE_REQUIRED")
		}
		opened, err := file.Open()
		if err != nil {
			return nil, err
		}
		defer opened.Close()
		content, err := io.ReadAll(io.LimitReader(opened, maxVendorFirmwareUploadBytes+1))
		if err != nil {
			return nil, err
		}
		if len(content) == 0 || len(content) > maxVendorFirmwareUploadBytes {
			return nil, gerror.New("FIRMWARE_FILE_SIZE_INVALID")
		}
		req := r.GetMap()
		req["filename"] = file.Filename
		req["artifact_content"] = content
		req["trace_id"] = r.Header.Get("X-Trace-Id")
		return service.MojingVendorOps().PublishFirmwareRelease(r.Context(), authorization, req)
	}))
	group.GET("/vendor/mojing/factory/bootstrap", mojingJSON(func(r *ghttp.Request) (g.Map, error) {
		r.Response.Header().Set("Cache-Control", "no-store")
		r.Response.Header().Set("Pragma", "no-cache")
		return service.MojingVendorOps().FactoryBootstrap(r.Context(), r.Header.Get("Authorization"))
	}))
	group.GET("/vendor/mojing/devices/{device_id}/ota", mojingJSON(func(r *ghttp.Request) (g.Map, error) {
		return service.MojingVendorOps().DeviceOTAStatus(r.Context(), r.Header.Get("Authorization"), r.Get("device_id").String())
	}))
	group.POST("/vendor/mojing/devices/{device_id}/firmware/ota", mojingJSON(func(r *ghttp.Request) (g.Map, error) {
		req := r.GetMap()
		return service.MojingVendorOps().StartDeviceOTA(
			r.Context(), r.Header.Get("Authorization"), r.Get("device_id").String(),
			g.NewVar(req["firmware_release_id"]).String(), req,
		)
	}))
	registerMojingAgentForwardRoute(ctx, group)
	registerMojingVolcCallbackRoutes(ctx, group)
	registerMojingCentrifugeProxyRoute(ctx, group)
}

func registerMojingCentrifugeProxyRoute(ctx context.Context, group *ghttp.RouterGroup) {
	config, err := mojingconfig.Load(ctx)
	if err != nil || !config.Centrifuge.Enabled {
		return
	}
	upstream, err := url.Parse(strings.TrimSuffix(strings.TrimSpace(config.Centrifuge.APIURL), "/api"))
	if err != nil || upstream.Scheme == "" || upstream.Host == "" {
		g.Log().Warningf(ctx, "skip Mojing Centrifuge WebSocket proxy: invalid API URL")
		return
	}
	proxy := httputil.NewSingleHostReverseProxy(upstream)
	proxy.FlushInterval = -1
	proxy.ErrorHandler = func(w http.ResponseWriter, _ *http.Request, proxyErr error) {
		g.Log().Warningf(ctx, "proxy Mojing Centrifuge WebSocket failed: %v", proxyErr)
		http.Error(w, "realtime service unavailable", http.StatusBadGateway)
	}
	group.ALL("/connection/websocket", func(r *ghttp.Request) {
		proxy.ServeHTTP(r.Response.Writer, r.Request)
	})
}

func registerMojingAgentForwardRoute(ctx context.Context, group *ghttp.RouterGroup) {
	config, err := mojingconfig.Load(ctx)
	if err != nil {
		return
	}
	path := strings.TrimSpace(config.Public.AgentForwardPath)
	if path == "" {
		path = "/agent/forward/v1/chat/completions"
	}
	group.POST(path, func(r *ghttp.Request) {
		r.Response.Header().Set("Content-Type", consts.HTTPContentTypeStream)
		r.Response.Header().Set("Cache-Control", "no-cache")
		r.Response.Header().Set("X-Accel-Buffering", "no")
		headers := map[string]string{}
		for key, values := range r.Header {
			if len(values) > 0 {
				headers[key] = values[0]
			}
		}
		if err := service.MojingRTC().AgentForward(r.Context(), r.GetBody(), headers, func(chunk []byte) error {
			r.Response.Write(chunk)
			r.Response.Flush()
			return nil
		}); err != nil {
			if errors.Is(err, context.Canceled) {
				return
			}
			r.Response.Status = 502
			r.Response.Header().Set("Content-Type", consts.HTTPContentTypeJson)
			r.Response.WriteJson(g.Map{"code": "AGENT_FORWARD_FAILED", "message": err.Error(), "timestamp": gtimeNow()})
		}
	})
}

func registerMojingVolcCallbackRoutes(ctx context.Context, group *ghttp.RouterGroup) {
	config, err := mojingconfig.Load(ctx)
	if err != nil {
		return
	}
	basePath := strings.TrimRight(strings.TrimSpace(config.Public.VolcCallbackPath), "/")
	if basePath == "" {
		basePath = "/volc/callback"
	}
	group.GET(basePath+"/status", func(r *ghttp.Request) {
		r.Response.WriteJson(g.Map{"code": "OK", "message": "ok", "timestamp": gtimeNow()})
	})
	group.POST(basePath+"/{room_id}", mojingJSON(func(r *ghttp.Request) (g.Map, error) {
		return service.MojingRTC().HandleCallback(r.Context(), service.MojingRTCCallbackInput{
			RoomID:      r.Get("room_id").String(),
			ContentType: r.Header.Get("Content-Type"),
			Body:        r.GetBody(),
			TraceID:     callbackTraceID(r),
		})
	}))
	group.POST(basePath+"/{room_id}/fc", mojingJSON(func(r *ghttp.Request) (g.Map, error) {
		return service.MojingRTC().HandleCallback(r.Context(), service.MojingRTCCallbackInput{
			RoomID:      r.Get("room_id").String(),
			ContentType: r.Header.Get("Content-Type"),
			Body:        r.GetBody(),
			TraceID:     callbackTraceID(r),
			Kind:        "function_call",
		})
	}))
}

func callbackTraceID(r *ghttp.Request) string {
	if traceID := strings.TrimSpace(r.Header.Get("X-Trace-Id")); traceID != "" {
		return traceID
	}
	return gctx.CtxId(r.Context())
}

func mojingJSON(fn func(r *ghttp.Request) (g.Map, error)) ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		data, err := fn(r)
		if err != nil {
			logMojingError(r, err)
			r.Response.Status = 400
			r.Response.WriteJson(g.Map{
				"code":      gerror.Code(err).Message(),
				"message":   err.Error(),
				"trace_id":  r.Header.Get("X-Trace-Id"),
				"timestamp": gtimeNow(),
			})
			return
		}
		r.Response.WriteJson(g.Map{
			"code":      "OK",
			"message":   "ok",
			"data":      data,
			"trace_id":  r.Header.Get("X-Trace-Id"),
			"timestamp": gtimeNow(),
		})
	}
}

func logMojingError(r *ghttp.Request, err error) {
	if err == nil {
		return
	}
	code := shared.ShortCode(err, "UNKNOWN")
	line := strings.TrimSpace(r.Method + " " + r.URL.Path + " " + code)
	if shared.IsExpectedClientError(err) {
		g.Log().Warning(r.Context(), line)
		return
	}
	detail := strings.TrimSpace(err.Error())
	if i := strings.Index(detail, "\n"); i >= 0 {
		detail = strings.TrimSpace(detail[:i])
	}
	if len(detail) > 180 {
		detail = detail[:180]
	}
	if detail != "" && detail != code {
		line += " " + detail
	}
	g.Log().Error(r.Context(), line)
}

func mojingMeta(r *ghttp.Request) service.MojingRequestContext {
	return service.MojingRequestContext{
		Authorization: r.Header.Get("Authorization"),
		TraceID:       r.Header.Get("X-Trace-Id"),
		RemoteIP:      r.GetClientIp(),
		UserAgent:     r.UserAgent(),
	}
}

func mojingDeviceAuth(r *ghttp.Request, req g.Map) (*service.MojingDeviceAuthContext, g.Map, error) {
	if req == nil {
		req = g.Map{}
	}
	auth, err := service.MojingDevice().AuthenticateDevice(r.Context(), req, mojingMeta(r))
	if err != nil {
		return nil, nil, err
	}
	req["device_id"] = auth.DeviceID
	req["device_code"] = auth.DeviceCode
	return auth, req, nil
}

func gtimeNow() string {
	return time.Now().Format(time.RFC3339Nano)
}
