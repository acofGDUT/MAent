package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	mojingauth "hotgo/internal/logic/mojing/auth"
	mojingcard "hotgo/internal/logic/mojing/card"
	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	mojingrealtime "hotgo/internal/logic/mojinginfra/realtime"
	"hotgo/internal/model/mojingconfig"
	"hotgo/internal/service"
)

type sMojingChat struct {
	agentMessagePublisher AgentMessagePublisher
}

func init() {
	service.RegisterMojingChat(New())
}

func New() service.IMojingChat {
	return NewWithAgentMessagePublisher(defaultAgentMessagePublisher{})
}

func NewWithAgentMessagePublisher(publisher AgentMessagePublisher) service.IMojingChat {
	if publisher == nil {
		publisher = defaultAgentMessagePublisher{}
	}
	return &sMojingChat{agentMessagePublisher: publisher}
}

func (s *sMojingChat) CreateChatSession(ctx context.Context, req g.Map, meta service.MojingRequestContext) (g.Map, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return nil, err
	}
	deviceID := shared.StringField(req, "device_id")
	if deviceID != "" {
		if err := service.MojingDevice().EnsureDeviceBound(ctx, auth.UserID, deviceID); err != nil {
			return nil, err
		}
	}
	session, err := s.createChatSession(ctx, auth.UserID, deviceID, shared.StringField(req, "session_type"), shared.StringField(req, "title"), meta.TraceID)
	if err != nil {
		return nil, err
	}
	return g.Map{"session": session}, nil
}

func (s *sMojingChat) StreamDeviceIngress(ctx context.Context, userID, deviceID, message, messageID string, meta service.MojingRequestContext, write func([]byte) error) error {
	req := boundDeviceIngressRequest(userID, deviceID, message, messageID, meta.TraceID)
	req.RequestTiming = meta.RequestTiming
	link := shared.NewRequestLink(ctx, meta.TraceID, userID, meta.RemoteIP)
	if timing := meta.RequestTiming; timing != nil && !timing.RequestReceivedAt.IsZero() {
		link.StartedAt = timing.RequestReceivedAt
	}
	req.RemoteIP = link.IP
	req.Method = link.Method
	req.Path = link.Path
	req.StartedAt = link.StartedAt
	if meta.RequestTiming == nil {
		link.Log(ctx, 0, "网关已收到请求")
	}
	_, err := agentClientFromConfig(ctx).stream(ctx, req, write)
	return err
}

func (s *sMojingChat) ListChatSessions(ctx context.Context, req g.Map, meta service.MojingRequestContext) (g.Map, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return nil, err
	}
	pageNo := shared.IntField(req, "pageNo")
	if pageNo <= 0 {
		pageNo = 1
	}
	pageSize := shared.IntField(req, "pageSize")
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	offset := (pageNo - 1) * pageSize
	sessionType := chatSessionTypeFromCode(shared.IntField(req, "type"))
	if sessionType == "hardware_dialogue" {
		return s.listAgentHardwareSessions(ctx, auth.UserID, pageNo, pageSize, offset)
	}

	total, err := mojingdb.DB().GetValue(ctx, `
		select count(1)
		from backend.chat_sessions
		where user_id = $1::uuid and session_type = $2 and status = 'active' and deleted = false
	`, auth.UserID, sessionType)
	if err != nil {
		return nil, err
	}
	rows, err := mojingdb.DB().GetAll(ctx, `
		select s.session_id, coalesce(s.title, '') as title, coalesce(s.session_type, '') as session_type,
		       coalesce(s.status, '') as status, s.device_id::text as device_id,
		       s.created_at, s.updated_at, s.last_message_at,
		       m.message_type as last_message_type, coalesce(m.content, '') as last_message_content,
		       m.created_at as last_message_send_time
		from backend.chat_sessions s
		left join backend.chat_messages m
		  on m.message_id = s.last_message_id and m.deleted = false
		where s.user_id = $1::uuid and s.session_type = $2 and s.status = 'active' and s.deleted = false
		order by coalesce(s.last_message_at, s.updated_at, s.created_at) desc
		limit $3 offset $4
	`, auth.UserID, sessionType, pageSize, offset)
	if err != nil {
		return nil, err
	}
	list := make([]g.Map, 0, len(rows))
	for _, row := range rows {
		sessionType := row["session_type"].String()
		item := g.Map{
			"session_id":   row["session_id"].String(),
			"sessionId":    row["session_id"].String(),
			"title":        row["title"].String(),
			"session_type": sessionType,
			"type":         chatSessionTypeCode(sessionType),
			"status":       0,
			"device_id":    row["device_id"].String(),
			"deviceId":     row["device_id"].String(),
			"created_at":   shared.ISOTime(row["created_at"]),
			"createTime":   shared.ISOTime(row["created_at"]),
			"updated_at":   shared.ISOTime(row["updated_at"]),
			"updateTime":   shared.ISOTime(row["updated_at"]),
		}
		if !row["last_message_send_time"].IsNil() {
			item["lastMessage"] = g.Map{
				"content":     row["last_message_content"].String(),
				"messageType": row["last_message_type"].String(),
				"sendTime":    shared.ISOTime(row["last_message_send_time"]),
			}
			item["last_message"] = item["lastMessage"]
		}
		list = append(list, item)
	}
	return g.Map{"list": list, "total": total.Int(), "pageNo": pageNo, "pageSize": pageSize}, nil
}

func (s *sMojingChat) DeleteChatSession(ctx context.Context, sessionID string, meta service.MojingRequestContext) (g.Map, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return nil, err
	}
	result, err := mojingdb.DB().Exec(ctx, `
		update backend.chat_sessions
		set status = 'deleted', deleted = true, updated_at = now()
		where user_id = $1::uuid and session_id = $2 and status = 'active' and deleted = false
	`, auth.UserID, sessionID)
	if err != nil {
		return nil, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		return nil, shared.Fail(gcode.CodeNotFound, "CHAT_SESSION_NOT_FOUND")
	}
	mojingrealtime.Publish(ctx, auth.UserID, "messages", "messages.changed", "chat_session", sessionID, meta.TraceID, g.Map{
		"action": "chat_session_deleted", "session_id": sessionID, "sync_path": "/api/mojing/messages/sync",
	})
	return g.Map{"deleted": true, "session_id": sessionID}, nil
}

func (s *sMojingChat) SendChatMessage(ctx context.Context, sessionID string, req g.Map, meta service.MojingRequestContext) ([]g.Map, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(shared.StringField(req, "content")) == "" && strings.TrimSpace(shared.StringField(req, "media_asset_id")) == "" {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "CHAT_MESSAGE_EMPTY")
	}
	if err := s.ensureChatSessionOwner(ctx, auth.UserID, sessionID); err != nil {
		return nil, err
	}
	messageType := shared.FirstText(shared.StringField(req, "message_type"), "text")
	mediaAssetID := shared.StringField(req, "media_asset_id")
	imageURL := ""
	voiceURL := ""
	if mediaAssetID != "" {
		asset, err := service.MojingMedia().MediaAsset(ctx, mediaAssetID)
		if err != nil {
			return nil, err
		}
		if owner := g.NewVar(asset["user_id"]).String(); owner != "" && owner != auth.UserID {
			return nil, shared.Fail(gcode.CodeNotAuthorized, "MEDIA_FORBIDDEN")
		}
		mediaType := g.NewVar(asset["media_type"]).String()
		if messageType == "text" && mediaType != "" {
			messageType = mediaType
		}
		if mediaType == "image" || messageType == "image" {
			imageURL = g.NewVar(asset["media_url"]).String()
		}
		if mediaType == "voice" || mediaType == "audio" || messageType == "voice" {
			voiceURL = g.NewVar(asset["media_url"]).String()
		}
	}
	userMessage, err := s.appendChatMessage(ctx, auth.UserID, sessionID, "user", messageType, shared.StringField(req, "content"), mediaAssetID, imageURL, voiceURL, "", meta.TraceID)
	if err != nil {
		return nil, err
	}
	assistantContent := "已收到：" + shared.StringField(req, "content")
	assistantMessage, err := s.appendChatMessage(ctx, auth.UserID, sessionID, "assistant", "text", assistantContent, "", "", "", "", meta.TraceID)
	if err != nil {
		return nil, err
	}
	mojingrealtime.Publish(ctx, auth.UserID, "messages", "messages.changed", "chat_session", sessionID, meta.TraceID, g.Map{
		"action": "chat_messages_changed", "session_id": sessionID, "user_message_id": userMessage["message_id"], "assistant_message_id": assistantMessage["message_id"], "sync_path": "/api/mojing/messages/sync",
	})
	return []g.Map{
		{"event": "token", "content": assistantContent, "message_id": assistantMessage["message_id"], "trace_id": meta.TraceID},
		{"event": "done", "user_message_id": userMessage["message_id"], "assistant_message_id": assistantMessage["message_id"], "trace_id": meta.TraceID},
	}, nil
}

func (s *sMojingChat) StreamChatMessage(ctx context.Context, sessionID string, req g.Map, meta service.MojingRequestContext, write func([]byte) error) error {
	auth, err := mojingauth.AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return err
	}
	content := shared.StringField(req, "content")
	cardID := shared.StringField(req, "card_id")
	optionID := shared.StringField(req, "option_id")
	if strings.TrimSpace(content) == "" &&
		strings.TrimSpace(shared.StringField(req, "media_asset_id")) == "" &&
		strings.TrimSpace(shared.StringField(req, "image_url")) == "" &&
		(cardID == "" || optionID == "") {
		return shared.Fail(gcode.CodeInvalidParameter, "CHAT_MESSAGE_EMPTY")
	}
	if err := s.ensureChatSessionOwner(ctx, auth.UserID, sessionID); err != nil {
		return err
	}

	link := shared.NewRequestLink(ctx, meta.TraceID, auth.UserID, meta.RemoteIP)
	link.Log(ctx, 0, "网关已收到请求")
	failTurn := func(err error, fallback string) error {
		link.LogTurnFail(ctx, shared.ShortCode(err, fallback))
		return err
	}

	messageType := shared.FirstText(shared.StringField(req, "message_type"), "text")
	mediaAssetID := shared.StringField(req, "media_asset_id")
	imageURL := shared.StringField(req, "image_url")
	agentImageURL := imageURL
	voiceURL := shared.StringField(req, "voice_url")
	if mediaAssetID != "" {
		asset, err := service.MojingMedia().MediaAsset(ctx, mediaAssetID)
		if err != nil {
			return failTurn(err, "MEDIA_ASSET")
		}
		if owner := g.NewVar(asset["user_id"]).String(); owner != "" && owner != auth.UserID {
			return failTurn(shared.Fail(gcode.CodeNotAuthorized, "MEDIA_FORBIDDEN"), "MEDIA_FORBIDDEN")
		}
		mediaType := g.NewVar(asset["media_type"]).String()
		if messageType == "text" && mediaType != "" {
			messageType = mediaType
		}
		if imageURL == "" && (mediaType == "image" || messageType == "image") {
			imageURL = g.NewVar(asset["media_url"]).String()
		}
		if mediaType == "image" || messageType == "image" {
			agentImageURL, err = service.MojingMedia().MediaDownloadURL(ctx, mediaAssetID)
			if err != nil {
				return failTurn(err, "MEDIA_DOWNLOAD")
			}
			link.LogNow(ctx, "网关已备好图片地址")
		}
		if voiceURL == "" && (mediaType == "voice" || mediaType == "audio" || messageType == "voice") {
			voiceURL = g.NewVar(asset["media_url"]).String()
		}
	}

	var decisionMeta map[string]interface{}
	if cardID != "" || optionID != "" {
		if cardID == "" || optionID == "" {
			return failTurn(shared.Fail(gcode.CodeInvalidParameter, "CARD_OPTION_INVALID"), "CARD_OPTION_INVALID")
		}
		selection, replay, err := s.confirmSessionDecision(ctx, auth.UserID, sessionID, cardID, optionID, shared.StringField(req, "idempotency_key"))
		if err != nil {
			return failTurn(decisionError(err), shared.ShortCode(err, "CARD_DECISION"))
		}
		if replay {
			return writeDecisionReplay(write, selection.Card)
		}
		if strings.TrimSpace(content) == "" {
			content = selection.SendText
		}
		decisionMeta = map[string]interface{}{
			"card_id":         cardID,
			"option_id":       optionID,
			"decision_status": "done",
		}
	}

	userMessage, err := s.appendChatMessage(ctx, auth.UserID, sessionID, "user", messageType, content, mediaAssetID, imageURL, voiceURL, "", meta.TraceID)
	if err != nil {
		return failTurn(err, "CHAT_APPEND")
	}
	location, locationErr := resolveUserLocation(ctx, req["user_location"])
	if locationErr != nil {
		g.Log().Warningf(ctx, "resolve authorized user location failed: %v", locationErr)
	}
	agentMetadata := map[string]interface{}{
		"analysis_id":  shared.StringField(req, "analysis_id"),
		"message_type": messageType,
	}
	if decisionMeta != nil {
		agentMetadata["decision"] = decisionMeta
	}
	result, err := agentClientFromConfig(ctx).stream(ctx, agentIngressRequest{
		TenantKey:       auth.UserID,
		SessionID:       sessionID,
		OriginSessionID: sessionID,
		Message:         content,
		MessageID:       g.NewVar(userMessage["message_id"]).String(),
		Media:           []string{agentImageURL},
		ReportID:        shared.StringField(req, "report_id"),
		CapturePhoto:    true,
		PromptSurface:   "app",
		TraceID:         meta.TraceID,
		RemoteIP:        link.IP,
		Method:          link.Method,
		Path:            link.Path,
		StartedAt:       link.StartedAt,
		Metadata:        agentMetadata,
		ProjectCard: func(card map[string]interface{}, eventID string) (map[string]interface{}, error) {
			_, _, err := s.appendAgentMessageWithCard(ctx, auth.UserID, sessionID, g.NewVar(card["body"]).String(), eventID, "business_event", "", meta.TraceID, card)
			return card, err
		},
		Location: location,
	}, write)
	if err != nil {
		return err
	}

	var assistantMessage g.Map
	if result != nil {
		cards := result.Cards
		if len(cards) == 0 && (strings.TrimSpace(result.AssistantText) != "" || result.Card != nil) {
			cards = []map[string]interface{}{result.Card}
		}
		for i, card := range cards {
			text := ""
			if i == 0 {
				text = result.AssistantText
			} else if card != nil {
				text = g.NewVar(card["body"]).String()
			}
			assistantMessage, err = s.appendChatMessageWithCard(ctx, auth.UserID, sessionID, "assistant", "text", text, "", "", "", "", meta.TraceID, card)
			if err != nil {
				return failTurn(err, "CHAT_APPEND")
			}
		}
	}
	mojingrealtime.Publish(ctx, auth.UserID, "messages", "messages.changed", "chat_session", sessionID, meta.TraceID, g.Map{
		"action": "chat_messages_changed", "session_id": sessionID, "user_message_id": userMessage["message_id"], "assistant_message_id": assistantMessage["message_id"], "sync_path": "/api/mojing/messages/sync",
	})
	return nil
}

func (s *sMojingChat) ListChatMessages(ctx context.Context, sessionID string, pageSize int, meta service.MojingRequestContext) (g.Map, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return nil, err
	}
	limit := 50
	if pageSize > 0 {
		limit = pageSize
	}
	if limit > 200 {
		limit = 200
	}
	messages, err := s.chatMessages(ctx, auth.UserID, sessionID, 0, limit)
	if err != nil {
		return nil, err
	}
	return g.Map{"messages": historyMessagesNewestFirst(messages)}, nil
}

// chatMessages 按 message_seq 正序供增量同步使用；历史页契约保持最新消息在前，
// 由客户端反转为聊天窗口的旧到新展示顺序。
func historyMessagesNewestFirst(messages []g.Map) []g.Map {
	out := append([]g.Map(nil), messages...)
	for left, right := 0, len(out)-1; left < right; left, right = left+1, right-1 {
		out[left], out[right] = out[right], out[left]
	}
	return out
}

func (s *sMojingChat) SyncMessages(ctx context.Context, req g.Map, meta service.MojingRequestContext) (g.Map, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return nil, err
	}
	sessionID := shared.StringField(req, "session_id")
	if sessionID == "" {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "CHAT_SESSION_REQUIRED")
	}
	messages, err := s.chatMessages(ctx, auth.UserID, sessionID, int64(shared.IntField(req, "after_seq")), 0)
	if err != nil {
		return nil, err
	}
	return g.Map{"messages": messages}, nil
}

func (s *sMojingChat) ProjectHardwareDialogue(ctx context.Context, req g.Map, meta service.MojingRequestContext) (g.Map, error) {
	return s.projectHardwareDialogue(ctx, req, meta)
}

func (s *sMojingChat) projectHardwareDialogue(ctx context.Context, req g.Map, meta service.MojingRequestContext) (g.Map, error) {
	deviceID, err := service.MojingDevice().ResolveDeviceIDByCode(ctx, shared.StringField(req, "device_id"), shared.StringField(req, "device_code"))
	if err != nil {
		return nil, err
	}
	userID, err := service.MojingDevice().ActiveBindingOwner(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	if userID == "" {
		return nil, shared.Fail(gcode.CodeNotFound, "DEVICE_NOT_BOUND")
	}
	traceID := shared.FirstText(shared.StringField(req, "trace_id"), meta.TraceID)
	sessionID, err := s.hardwareDialogueSession(ctx, userID, deviceID, shared.StringField(req, "session_key"), shared.StringField(req, "origin_session_key"), traceID)
	if err != nil {
		return nil, err
	}
	messageCount := 0
	if userText := shared.StringField(req, "user_text"); userText != "" {
		if _, err := s.appendChatMessage(ctx, userID, sessionID, "user", "text", userText, "", "", "", "", traceID); err != nil {
			return nil, err
		}
		messageCount++
	}
	if photoAssetID := shared.StringField(req, "photo_asset_id"); photoAssetID != "" {
		asset, err := service.MojingMedia().MediaAsset(ctx, photoAssetID)
		if err != nil {
			return nil, err
		}
		if owner := g.NewVar(asset["user_id"]).String(); owner != "" && owner != userID {
			return nil, shared.Fail(gcode.CodeNotAuthorized, "MEDIA_FORBIDDEN")
		}
		if _, err := s.appendChatMessage(ctx, userID, sessionID, "user", "image", "", photoAssetID, g.NewVar(asset["media_url"]).String(), "", "", traceID); err != nil {
			return nil, err
		}
		messageCount++
	} else if photoURL := strings.TrimSpace(shared.StringField(req, "photo_url")); photoURL != "" {
		if _, err := s.appendChatMessage(ctx, userID, sessionID, "user", "image", "", "", photoURL, "", "", traceID); err != nil {
			return nil, err
		}
		messageCount++
	}
	if assistantText := shared.StringField(req, "assistant_text"); assistantText != "" {
		if _, err := s.appendChatMessage(ctx, userID, sessionID, "assistant", "text", assistantText, "", "", "", "", traceID); err != nil {
			return nil, err
		}
		messageCount++
	}
	mojingrealtime.Publish(ctx, userID, "messages", "messages.changed", "chat_session", sessionID, traceID, g.Map{
		"action": "hardware_dialogue_projected", "session_id": sessionID, "device_id": deviceID, "message_count": messageCount, "sync_path": "/api/mojing/messages/sync",
	})
	return g.Map{"session_id": sessionID, "device_id": deviceID, "user_id": userID, "message_count": messageCount}, nil
}

func (s *sMojingChat) HandleCapturePhotoResult(ctx context.Context, rec service.MojingCommandRecord, result g.Map) (g.Map, error) {
	asset, err := service.MojingMedia().CompleteCapture(ctx, rec.ID)
	if err != nil {
		return nil, err
	}
	assetID := g.NewVar(asset["asset_id"]).String()
	if _, err := mojingdb.DB().Exec(ctx, `
		update backend.device_commands
		set result_type = 'image', result_asset_id = $2, result_ready = true, result_at = now(), updated_at = now()
		where id = $1
	`, rec.ID, assetID); err != nil {
		return nil, err
	}
	s.scheduleButtonPhotoAgentTurn(ctx, rec, g.NewVar(asset["photo_url"]).String())
	return g.Map{"photo_url": asset["photo_url"], "asset_id": assetID, "command_id": rec.CommandID}, nil
}

func (s *sMojingChat) createChatSession(ctx context.Context, userID, deviceID, sessionType, title, traceID string) (g.Map, error) {
	sessionID := "chat_session_" + shared.HashShort(userID+time.Now().String()+shared.RandomToken())
	sessionType = shared.FirstText(sessionType, "app_chat")
	title = shared.FirstText(title, "New chat")
	record, err := mojingdb.DB().GetOne(ctx, `
		insert into backend.chat_sessions (
		  id, session_id, user_id, device_id, session_type, title, status, trace_id,
		  created_at, updated_at, deleted
		) values (
		  $1::uuid, $2, $3::uuid, $4::uuid, $5, $6, 'active', $7, now(), now(), false
		)
		returning created_at
	`, uuid.NewString(), sessionID, userID, shared.NullText(deviceID), sessionType, title, traceID)
	if err != nil {
		return nil, err
	}
	return g.Map{"session_id": sessionID, "user_id": userID, "device_id": shared.NullText(deviceID), "session_type": sessionType, "title": title, "status": "active", "created_at": shared.ISOTime(record["created_at"]), "trace_id": traceID}, nil
}

func chatSessionTypeCode(sessionType string) int {
	switch strings.TrimSpace(sessionType) {
	case "skin_diary":
		return 3
	case "deep_report":
		return 2
	case "hardware_dialogue":
		return 1
	default:
		return 0
	}
}

func chatSessionTypeFromCode(code int) string {
	switch code {
	case 1:
		return "hardware_dialogue"
	case 2:
		return "deep_report"
	case 3:
		return "skin_diary"
	default:
		return "app_chat"
	}
}

func agentClientFromConfig(ctx context.Context) *agentIngressClient {
	config, err := mojingconfig.Load(ctx)
	if err != nil {
		return newAgentIngressClient("", nil)
	}
	timeout := 10 * time.Minute
	if config.Agent.TimeoutSeconds > 0 {
		timeout = time.Duration(config.Agent.TimeoutSeconds) * time.Second
	}
	return newAgentIngressClient(config.Agent.BaseURL, &http.Client{Timeout: timeout})
}

func (s *sMojingChat) hardwareDialogueSession(ctx context.Context, userID, deviceID, sessionKey, originSessionKey, traceID string) (string, error) {
	sessionKey = strings.TrimSpace(sessionKey)
	if sessionKey == "" {
		sessionKey = "device:" + deviceID
	}
	record, err := mojingdb.DB().GetOne(ctx, `select chat_session_id from backend.hardware_dialogue_session_links where session_key = $1 and deleted = false`, sessionKey)
	if err != nil {
		return "", err
	}
	if !record.IsEmpty() {
		return record["chat_session_id"].String(), nil
	}
	session, err := s.createChatSession(ctx, userID, deviceID, "hardware_dialogue", "Hardware dialogue", traceID)
	if err != nil {
		return "", err
	}
	sessionID := g.NewVar(session["session_id"]).String()
	_, err = mojingdb.DB().Exec(ctx, `
		insert into backend.hardware_dialogue_session_links (
		  id, session_key, origin_session_key, device_id, user_id, chat_session_id, trace_id,
		  created_at, updated_at, deleted
		) values (
		  $1::uuid, $2, $3, $4::uuid, $5::uuid, $6, $7, now(), now(), false
		)
		on conflict (session_key) where deleted = false do update set
		  origin_session_key = coalesce(nullif($3, ''), backend.hardware_dialogue_session_links.origin_session_key),
		  updated_at = now()
	`, uuid.NewString(), sessionKey, originSessionKey, deviceID, userID, sessionID, traceID)
	return sessionID, err
}

func (s *sMojingChat) ensureChatSessionOwner(ctx context.Context, userID, sessionID string) error {
	exists, err := mojingdb.DB().GetValue(ctx, `
		select exists(
		  select 1 from backend.chat_sessions
		  where user_id = $1::uuid and session_id = $2 and status = 'active' and deleted = false
		)
	`, userID, sessionID)
	if err != nil {
		return err
	}
	if !exists.Bool() {
		return shared.Fail(gcode.CodeNotFound, "CHAT_SESSION_NOT_FOUND")
	}
	return nil
}

func decisionError(err error) error {
	if err == nil {
		return nil
	}
	switch err.Error() {
	case "CARD_NOT_FOUND":
		return shared.Fail(gcode.CodeNotFound, err.Error())
	default:
		return shared.Fail(gcode.CodeInvalidParameter, err.Error())
	}
}

func writeDecisionReplay(write func([]byte) error, card map[string]interface{}) error {
	if write == nil {
		return nil
	}
	payload, err := json.Marshal(map[string]interface{}{
		"type": "card",
		"node": "expert",
		"data": map[string]interface{}{"card": card},
	})
	if err != nil {
		return err
	}
	if err := write([]byte("data: " + string(payload) + "\n\n")); err != nil {
		return err
	}
	return write([]byte("data: {\"type\":\"done\",\"node\":null,\"data\":{\"current_state\":\"expert\",\"decision_replay\":true}}\n\n"))
}

const decisionReplayWindow = 30 * time.Second

func (s *sMojingChat) confirmSessionDecision(ctx context.Context, userID, sessionID, cardID, optionID, idempotencyKey string) (*mojingcard.Selection, bool, error) {
	var selection *mojingcard.Selection
	var replay bool
	err := mojingdb.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if err := s.ensureChatSessionOwner(ctx, userID, sessionID); err != nil {
			return err
		}
		row, err := tx.GetOne(`
			select message_id, card_json, updated_at
			from backend.chat_messages
			where user_id = $1::uuid and session_id = $2 and deleted = false
			  and card_json is not null and card_json->>'card_id' = $3
			order by
			  case when coalesce(card_json->>'selected_option_id', '') = ''
			        and coalesce(card_json->>'decision_status', 'pending') <> 'done'
			       then 0 else 1 end,
			  message_seq desc
			limit 1
			for update
		`, userID, sessionID, cardID)
		if err != nil {
			return err
		}
		if row.IsEmpty() {
			return fmt.Errorf("CARD_NOT_FOUND")
		}
		raw := strings.TrimSpace(row["card_json"].String())
		var existing map[string]interface{}
		if raw != "" && raw != "null" {
			if err := json.Unmarshal([]byte(raw), &existing); err != nil {
				return fmt.Errorf("CARD_NOT_FOUND")
			}
		}
		result, err := mojingcard.ApplySelection(existing, optionID)
		if err != nil {
			return err
		}
		selection = result
		replay = result.Replay
		if result.Replay {
			// Same card_id is reused for later offers of the same product.
			// Only suppress Agent for a recent duplicate click, not a new choice
			// on a previously confirmed card.
			confirmedAt := row["updated_at"].Time()
			if !confirmedAt.IsZero() && time.Since(confirmedAt) < decisionReplayWindow {
				return nil
			}
			replay = false
			if _, err := tx.Exec(`
				update backend.chat_messages
				set updated_at = now()
				where message_id = $1 and user_id = $2::uuid and deleted = false
			`, row["message_id"].String(), userID); err != nil {
				return err
			}
			return nil
		}
		if strings.TrimSpace(idempotencyKey) != "" {
			result.Card["confirmation_idempotency_key"] = strings.TrimSpace(idempotencyKey)
		}
		cardJSON, err := mojingcard.JSON(result.Card)
		if err != nil {
			return err
		}
		_, err = tx.Exec(`
			update backend.chat_messages
			set card_json = CAST($1 AS jsonb), updated_at = now()
			where message_id = $2 and user_id = $3::uuid and deleted = false
		`, string(cardJSON), row["message_id"].String(), userID)
		return err
	})
	return selection, replay, err
}

func (s *sMojingChat) appendChatMessage(ctx context.Context, userID, sessionID, senderType, messageType, content, mediaAssetID, imageURL, voiceURL, commandID, traceID string) (g.Map, error) {
	return s.appendChatMessageWithCard(ctx, userID, sessionID, senderType, messageType, content, mediaAssetID, imageURL, voiceURL, commandID, traceID, nil)
}

func (s *sMojingChat) appendChatMessageWithCard(ctx context.Context, userID, sessionID, senderType, messageType, content, mediaAssetID, imageURL, voiceURL, commandID, traceID string, messageCard map[string]interface{}) (g.Map, error) {
	var out g.Map
	cardJSON, err := mojingcard.JSON(messageCard)
	if err != nil {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "CHAT_MESSAGE_CARD_INVALID")
	}
	var cardValue interface{}
	if len(cardJSON) > 0 {
		cardValue = string(cardJSON)
	}
	err = mojingdb.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		session, err := tx.GetOne(`
			select device_id::text as device_id
			from backend.chat_sessions
			where user_id = $1::uuid and session_id = $2 and status = 'active' and deleted = false
			for update
		`, userID, sessionID)
		if err != nil {
			return err
		}
		if session.IsEmpty() {
			return shared.Fail(gcode.CodeNotFound, "CHAT_SESSION_NOT_FOUND")
		}
		seqVar, err := tx.GetValue(`select coalesce(max(message_seq), 0) + 1 from backend.chat_messages where session_id = $1 and deleted = false`, sessionID)
		if err != nil {
			return err
		}
		messageSeq := seqVar.Int64()
		messageID := "chat_message_" + shared.HashShort(sessionID+senderType+time.Now().String()+shared.RandomToken())
		created, err := tx.GetOne(`
			insert into backend.chat_messages (
			  id, message_id, session_id, message_seq, user_id, device_id, sender_type,
			  message_type, content, media_asset_id, image_url, voice_url, command_id, trace_id, card_json,
			  created_at, updated_at, deleted
			) values (
			  $1::uuid, $2, $3, $4, $5::uuid, $6::uuid, $7,
			  $8, $9, $10::uuid, $11, $12, $13, $14, $15::jsonb, now(), now(), false
			)
			returning created_at
		`, uuid.NewString(), messageID, sessionID, messageSeq, userID, shared.NullText(session["device_id"].String()), senderType, messageType, content, shared.NullText(mediaAssetID), shared.NullText(imageURL), shared.NullText(voiceURL), shared.NullText(commandID), traceID, cardValue)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`update backend.chat_sessions set last_message_id = $2, last_message_at = $3, updated_at = now() where session_id = $1 and deleted = false`, sessionID, messageID, created["created_at"].Time()); err != nil {
			return err
		}
		out = g.Map{
			"message_id":     messageID,
			"session_id":     sessionID,
			"message_seq":    messageSeq,
			"user_id":        userID,
			"device_id":      session["device_id"].String(),
			"sender_type":    senderType,
			"message_type":   messageType,
			"content":        content,
			"media_asset_id": mediaAssetID,
			"image_url":      imageURL,
			"voice_url":      voiceURL,
			"command_id":     commandID,
			"trace_id":       traceID,
			"created_at":     shared.ISOTime(created["created_at"]),
		}
		if len(cardJSON) > 0 {
			out["card"] = messageCard
		}
		return nil
	})
	return out, err
}

func (s *sMojingChat) chatMessages(ctx context.Context, userID, sessionID string, afterSeq int64, limit int) ([]g.Map, error) {
	if messages, found, err := s.agentHardwareMessages(ctx, userID, sessionID, afterSeq, limit); err != nil {
		return nil, err
	} else if found {
		return messages, nil
	}
	if err := s.ensureChatSessionOwner(ctx, userID, sessionID); err != nil {
		return nil, err
	}
	limitClause := ""
	if limit > 0 {
		limitClause = fmt.Sprintf(" limit %d", limit)
	}
	rows, err := mojingdb.DB().GetAll(ctx, `
		select message_id, session_id, message_seq, user_id::text as user_id, device_id::text as device_id,
		       sender_type, message_type, coalesce(content,'') as content, media_asset_id::text as media_asset_id,
		       coalesce(image_url,'') as image_url, coalesce(voice_url,'') as voice_url, coalesce(task_id,'') as task_id, coalesce(command_id,'') as command_id,
		       coalesce(trace_id,'') as trace_id, card_json, created_at
		from backend.chat_messages
		where session_id = $1 and user_id = $2::uuid and message_seq > $3 and deleted = false
		order by message_seq desc`+limitClause, sessionID, userID, afterSeq)
	if err != nil {
		return nil, err
	}
	messages := make([]g.Map, 0, len(rows))
	for _, row := range rows {
		messages = append(messages, g.Map{
			"message_id":     row["message_id"].String(),
			"session_id":     row["session_id"].String(),
			"message_seq":    row["message_seq"].Int64(),
			"user_id":        row["user_id"].String(),
			"device_id":      row["device_id"].String(),
			"sender_type":    row["sender_type"].String(),
			"message_type":   row["message_type"].String(),
			"content":        row["content"].String(),
			"media_asset_id": row["media_asset_id"].String(),
			"image_url":      row["image_url"].String(),
			"voice_url":      row["voice_url"].String(),
			"task_id":        row["task_id"].String(),
			"command_id":     row["command_id"].String(),
			"trace_id":       row["trace_id"].String(),
			"created_at":     shared.ISOTime(row["created_at"]),
		})
		if raw := strings.TrimSpace(row["card_json"].String()); raw != "" && raw != "null" {
			var messageCard map[string]interface{}
			if json.Unmarshal([]byte(raw), &messageCard) == nil && messageCard != nil {
				messages[len(messages)-1]["card"] = messageCard
			}
		}
	}
	// rows 按 message_seq 倒序返回；保持 chatMessages 契约为正序（供增量同步使用）
	for left, right := 0, len(messages)-1; left < right; left, right = left+1, right-1 {
		messages[left], messages[right] = messages[right], messages[left]
	}
	return messages, nil
}
