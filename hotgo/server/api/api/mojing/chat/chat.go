package chat

import (
	"context"

	v1 "hotgo/api/api/mojing/chat/v1"
)

type IChatV1 interface {
	ListHardwareSegments(ctx context.Context, req *v1.ListHardwareSegmentsReq) (*v1.MapRes, error)
	HardwareSegmentMessages(ctx context.Context, req *v1.HardwareSegmentMessagesReq) (*v1.MapRes, error)
	CreateChatSession(ctx context.Context, req *v1.CreateChatSessionReq) (*v1.MapRes, error)
	SendChatMessage(ctx context.Context, req *v1.SendChatMessageReq) (*v1.EmptyRes, error)
	ListChatMessages(ctx context.Context, req *v1.ListChatMessagesReq) (*v1.MapRes, error)
	SyncMessages(ctx context.Context, req *v1.SyncMessagesReq) (*v1.MapRes, error)
}
