package service

import (
	"context"
	"errors"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

type IMojingRTC interface {
	GetCredential(ctx context.Context, req g.Map, meta MojingRequestContext) (g.Map, error)
	ExpireDueRooms(ctx context.Context, limit int) (int, error)
	ExpireIdleRooms(ctx context.Context, idleAfter time.Duration, limit int) (int, error)
	CloseDeviceRooms(ctx context.Context, deviceID, reason, traceID string) (g.Map, error)
	FinalizeLeaveRoom(ctx context.Context, commandID, outcome string) error
	ResolveTextToSpeechTarget(ctx context.Context, command MojingCommandRecord) (MojingRTCSpeechTarget, error)
	SubmitTextToSpeech(ctx context.Context, target MojingRTCSpeechTarget, userMessage string) error
	HandleCallback(ctx context.Context, input MojingRTCCallbackInput) (g.Map, error)
	AgentForward(ctx context.Context, body []byte, headers map[string]string, write func([]byte) error) error
	RoomStatus(ctx context.Context, roomID string) (g.Map, error)
}

var ErrRTCSpeechTargetInvalid = errors.New("RTC_SPEECH_TARGET_INVALID")

// MojingRTCSpeechTarget is resolved once before a photo turn and passed by value.
// A room or binding change invalidates it; callers must not resolve a replacement.
type MojingRTCSpeechTarget struct {
	CommandID string
	DeviceID  string
	UserID    string
	BindingID string
	RecordID  string
	RoomID    string
	TaskID    string
}

type MojingRTCCallbackInput struct {
	RoomID      string
	ContentType string
	Body        []byte
	TraceID     string
	Kind        string
}

var localMojingRTC IMojingRTC

func MojingRTC() IMojingRTC {
	if localMojingRTC == nil {
		panic("implement not found for interface IMojingRTC, forgot register?")
	}
	return localMojingRTC
}

func MojingRTCOptional() IMojingRTC {
	return localMojingRTC
}

func RegisterMojingRTC(i IMojingRTC) {
	localMojingRTC = i
}
