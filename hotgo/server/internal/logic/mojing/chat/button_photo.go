package chat

import (
	"context"
	"strings"
	"sync"
	"time"

	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

const buttonPhotoUserMessage = "用户按了拍照键，照片已拍好，请基于这张图分析。"

var buttonPhotoInflight sync.Map

func shouldStartButtonPhotoAgentTurn(source string) bool {
	return strings.TrimSpace(source) == "internal"
}

func beginButtonPhotoAgentTurn(deviceID string) bool {
	deviceID = strings.TrimSpace(deviceID)
	if deviceID == "" {
		return false
	}
	_, loaded := buttonPhotoInflight.LoadOrStore(deviceID, struct{}{})
	return !loaded
}

func endButtonPhotoAgentTurn(deviceID string) {
	buttonPhotoInflight.Delete(strings.TrimSpace(deviceID))
}

func buttonPhotoIngressRequest(rec service.MojingCommandRecord, photoURL string) agentIngressRequest {
	deviceID := strings.TrimSpace(rec.DeviceID)
	sessionID := "main:" + deviceID
	return agentIngressRequest{
		TenantKey:       strings.TrimSpace(rec.UserID),
		SessionID:       sessionID,
		OriginSessionID: sessionID,
		Message:         buttonPhotoUserMessage,
		MessageID:       strings.TrimSpace(rec.CommandID),
		Media:           []string{strings.TrimSpace(photoURL)},
		CapturePhoto:    false,
		Source:          "device",
		PromptSurface:   "device",
		DeviceID:        deviceID,
		DeviceCode:      strings.TrimSpace(rec.DeviceCode),
		TraceID:         strings.TrimSpace(rec.CommandID),
		Metadata: g.Map{
			"trigger":    "hardware_button_photo",
			"command_id": strings.TrimSpace(rec.CommandID),
		},
	}
}

func buttonPhotoRequestLink(rec service.MojingCommandRecord) shared.RequestLink {
	return shared.RequestLink{
		TraceID: strings.TrimSpace(rec.CommandID),
		UserID:  strings.TrimSpace(rec.UserID),
	}
}

func logButtonPhotoSkip(ctx context.Context, rec service.MojingCommandRecord, code string) {
	buttonPhotoRequestLink(rec).Log(ctx, 0, "网关跳过按键拍照("+strings.TrimSpace(code)+")")
}

func (s *sMojingChat) scheduleButtonPhotoAgentTurn(ctx context.Context, rec service.MojingCommandRecord, photoURL string) {
	if !shouldStartButtonPhotoAgentTurn(rec.Source) {
		return
	}
	if !beginButtonPhotoAgentTurn(rec.DeviceID) {
		logButtonPhotoSkip(ctx, rec, "PHOTO_IN_FLIGHT")
		return
	}
	bg := context.WithoutCancel(ctx)
	go func() {
		defer endButtonPhotoAgentTurn(rec.DeviceID)
		defer func() {
			if panicVal := recover(); panicVal != nil {
				g.Log().Errorf(bg, "button photo agent turn panic: command_id=%s device_id=%s panic=%v", rec.CommandID, rec.DeviceID, panicVal)
			}
		}()
		_ = s.startButtonPhotoAgentTurn(bg, rec, photoURL)
	}()
}

func (s *sMojingChat) startButtonPhotoAgentTurn(ctx context.Context, rec service.MojingCommandRecord, photoURL string) error {
	photoURL = strings.TrimSpace(photoURL)
	deviceID := strings.TrimSpace(rec.DeviceID)
	userID := strings.TrimSpace(rec.UserID)
	if photoURL == "" || deviceID == "" || userID == "" {
		logButtonPhotoSkip(ctx, rec, "PHOTO_MISSING")
		return nil
	}
	rtc := service.MojingRTC()
	target, resolveErr := rtc.ResolveTextToSpeechTarget(ctx, rec)
	if resolveErr != nil {
		// Text analysis still runs, but this turn must never attach to a later room.
		g.Log().Warningf(ctx, "button photo speech disabled: command_id=%s device_id=%s err=%v", rec.CommandID, deviceID, resolveErr)
		if strings.TrimSpace(rec.DeviceCode) == "" {
			rec.DeviceCode = lookupDeviceCode(ctx, deviceID)
		}
		req := buttonPhotoIngressRequest(rec, photoURL)
		req.SkipStartForward = true
		req.StartedAt = time.Now()
		req.requestLink().Log(ctx, 0, "网关照片已就绪开始转给Agent")
		_, err := agentClientFromConfig(ctx).stream(ctx, req, nil)
		return err
	}
	if err := rtc.SubmitTextToSpeech(ctx, target, buttonPhotoUserMessage); err != nil {
		g.Log().Warningf(ctx, "button photo submit text to llm failed: command_id=%s device_id=%s room_id=%s task_id=%s err=%v", target.CommandID, deviceID, target.RoomID, target.TaskID, err)
		return err
	}
	return nil
}

func lookupDeviceCode(ctx context.Context, deviceID string) string {
	record, err := mojingdb.DB().GetOne(ctx, `
		select coalesce(device_code, '') as device_code
		from backend.devices
		where id = $1 and deleted = false
	`, deviceID)
	if err != nil || record.IsEmpty() {
		return ""
	}
	return record["device_code"].String()
}
