package service

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
)

type IMojingChat interface {
	ListHardwareSegments(ctx context.Context, req g.Map, meta MojingRequestContext) (g.Map, error)
	HardwareSegmentMessages(ctx context.Context, sessionID, segmentID string, req g.Map, meta MojingRequestContext) (g.Map, error)
	CreateChatSession(ctx context.Context, req g.Map, meta MojingRequestContext) (g.Map, error)
	StreamDeviceIngress(ctx context.Context, userID, deviceID, message, messageID string, meta MojingRequestContext, write func([]byte) error) error
	ListChatSessions(ctx context.Context, req g.Map, meta MojingRequestContext) (g.Map, error)
	DeleteChatSession(ctx context.Context, sessionID string, meta MojingRequestContext) (g.Map, error)
	SendChatMessage(ctx context.Context, sessionID string, req g.Map, meta MojingRequestContext) ([]g.Map, error)
	StreamChatMessage(ctx context.Context, sessionID string, req g.Map, meta MojingRequestContext, write func([]byte) error) error
	ListChatMessages(ctx context.Context, sessionID string, pageSize int, meta MojingRequestContext) (g.Map, error)
	SyncMessages(ctx context.Context, req g.Map, meta MojingRequestContext) (g.Map, error)
	ProjectAgentMessage(ctx context.Context, req g.Map, meta MojingRequestContext) (g.Map, error)
	RefreshAgentImageDownload(ctx context.Context, req g.Map, meta MojingRequestContext) (g.Map, error)
	ProjectAgentHardwareDialogue(ctx context.Context, req g.Map, meta MojingRequestContext) (g.Map, error)
	ProjectHardwareDialogue(ctx context.Context, req g.Map, meta MojingRequestContext) (g.Map, error)
	HandleCapturePhotoResult(ctx context.Context, rec MojingCommandRecord, result g.Map) (g.Map, error)
}

var localMojingChat IMojingChat

func MojingChat() IMojingChat {
	if localMojingChat == nil {
		panic("implement not found for interface IMojingChat, forgot register?")
	}
	return localMojingChat
}

func RegisterMojingChat(i IMojingChat) {
	localMojingChat = i
}
