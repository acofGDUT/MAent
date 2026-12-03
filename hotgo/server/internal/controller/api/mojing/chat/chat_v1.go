package chat

import (
	"context"

	v1 "hotgo/api/api/mojing/chat/v1"
	"hotgo/internal/consts"
	mojingctx "hotgo/internal/controller/api/mojing/shared"
	"hotgo/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

func (c *ControllerV1) CreateChatSession(ctx context.Context, req *v1.CreateChatSessionReq) (*v1.MapRes, error) {
	return mapRes(service.MojingChat().CreateChatSession(ctx, g.Map{"title": req.Title, "device_id": req.DeviceID, "session_type": req.SessionType}, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) ListChatSessions(ctx context.Context, req *v1.ListChatSessionsReq) (*v1.MapRes, error) {
	return mapRes(service.MojingChat().ListChatSessions(ctx, g.Map{"pageNo": req.PageNo, "pageSize": req.PageSize, "type": req.Type}, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) DeleteChatSession(ctx context.Context, req *v1.DeleteChatSessionReq) (*v1.MapRes, error) {
	return mapRes(service.MojingChat().DeleteChatSession(ctx, req.SessionID, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) SendChatMessage(ctx context.Context, req *v1.SendChatMessageReq) (*v1.EmptyRes, error) {
	r := g.RequestFromCtx(ctx)
	if r != nil {
		r.Response.Header().Set("Content-Type", consts.HTTPContentTypeStream)
		r.Response.Header().Set("Cache-Control", "no-cache")
		r.Response.Header().Set("X-Accel-Buffering", "no")
	}
	input := g.Map{
		"content":         req.Content,
		"message_type":    req.MessageType,
		"media_asset_id":  req.MediaAssetID,
		"image_url":       req.ImageURL,
		"voice_url":       req.VoiceURL,
		"report_id":       req.ReportID,
		"analysis_id":     req.AnalysisID,
		"card_id":         req.CardID,
		"option_id":       req.OptionID,
		"idempotency_key": req.IdempotencyKey,
	}
	if req.UserLocation != nil {
		input["user_location"] = g.Map{
			"latitude":        req.UserLocation.Latitude,
			"longitude":       req.UserLocation.Longitude,
			"coordinate_type": req.UserLocation.CoordinateType,
		}
	}
	err := service.MojingChat().StreamChatMessage(ctx, req.SessionID, input, mojingctx.RequestMeta(ctx), func(chunk []byte) error {
		if r == nil {
			return nil
		}
		r.Response.Write(chunk)
		r.Response.Flush()
		return nil
	})
	if err != nil {
		return nil, err
	}
	return nil, nil
}

func (c *ControllerV1) ListChatMessages(ctx context.Context, req *v1.ListChatMessagesReq) (*v1.MapRes, error) {
	return mapRes(service.MojingChat().ListChatMessages(ctx, req.SessionID, req.PageSize, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) SyncMessages(ctx context.Context, req *v1.SyncMessagesReq) (*v1.MapRes, error) {
	return mapRes(service.MojingChat().SyncMessages(ctx, g.Map{"session_id": req.SessionID, "after_seq": req.AfterSeq}, mojingctx.RequestMeta(ctx)))
}

func mapRes(result g.Map, err error) (*v1.MapRes, error) {
	if err != nil {
		return nil, err
	}
	return &v1.MapRes{Result: result}, nil
}

func (c *ControllerV1) ListHardwareSegments(ctx context.Context, req *v1.ListHardwareSegmentsReq) (*v1.MapRes, error) {
	return mapRes(service.MojingChat().ListHardwareSegments(ctx, g.Map{
		"before": req.Before, "page_size": req.PageSize, "current_session_id": req.CurrentSessionID,
	}, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) HardwareSegmentMessages(ctx context.Context, req *v1.HardwareSegmentMessagesReq) (*v1.MapRes, error) {
	return mapRes(service.MojingChat().HardwareSegmentMessages(ctx, req.SessionID, req.SegmentID, g.Map{
		"after": req.After, "page_size": req.PageSize, "exclude_turn_id": req.ExcludeTurnID,
	}, mojingctx.RequestMeta(ctx)))
}
