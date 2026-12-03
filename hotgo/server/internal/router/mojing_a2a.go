package router

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/google/uuid"

	"hotgo/internal/consts"
	"hotgo/internal/logic/mojing/shared"
	"hotgo/internal/model/mojingconfig"
	"hotgo/internal/service"
)

const (
	mojingA2AProtocolVersion      = "0.2.5"
	mojingA2AProtocolExtensionURI = "https://help.aliyun.com/zh/model-studio/multimodal-integration-a2a-protocol"
	mojingA2ADefaultPath          = "/bailian/a2a"
	mojingA2AMaxBodyBytes         = 1 << 20
	mojingA2AMaxEventBytes        = 1 << 20
)

var (
	errMojingA2AIdentityMismatch = errors.New("A2A_IDENTITY_MISMATCH")
	errMojingA2ADeviceRequired   = errors.New("A2A_DEVICE_REQUIRED")
)

type mojingA2ARouteOptions struct {
	Path          string
	PublicBaseURL string
	APIKey        string
}

type parsedMojingA2ARequest struct {
	ID        json.RawMessage
	ContextID string
	MessageID string
	Text      string
	UserID    string
	DeviceID  string
	ChatID    string
	ImageURL  string
	Location  map[string]interface{}
}

type mojingA2AEnvelope struct {
	JSONRPC string           `json:"jsonrpc"`
	ID      json.RawMessage  `json:"id"`
	Method  string           `json:"method"`
	Params  *mojingA2AParams `json:"params"`
}

type mojingA2AParams struct {
	Message *mojingA2AMessage `json:"message"`
}

type mojingA2AMessage struct {
	Kind      string                     `json:"kind"`
	Role      string                     `json:"role"`
	Parts     []mojingA2APart            `json:"parts"`
	MessageID string                     `json:"messageId"`
	ContextID string                     `json:"contextId"`
	Metadata  map[string]json.RawMessage `json:"metadata"`
}

type mojingA2APart struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
}

func registerMojingA2ARoutes(ctx context.Context, group *ghttp.RouterGroup) {
	config, err := mojingconfig.Load(ctx)
	if err != nil || !config.AliyunBailian.Enabled {
		return
	}
	options, err := buildMojingA2ARouteOptions(config)
	if err != nil {
		g.Log().Warningf(ctx, "skip Mojing Alibaba Bailian A2A routes: %v", err)
		return
	}
	registerMojingA2ARoutesWithOptions(group, options)
}

func buildMojingA2ARouteOptions(config mojingconfig.Config) (mojingA2ARouteOptions, error) {
	if !config.AliyunBailian.Enabled {
		return mojingA2ARouteOptions{}, errors.New("ALIYUN_BAILIAN_A2A_DISABLED")
	}
	apiKey := strings.TrimSpace(config.AliyunBailian.APIKey)
	if apiKey == "" {
		return mojingA2ARouteOptions{}, errors.New("ALIYUN_BAILIAN_API_KEY_REQUIRED")
	}
	return mojingA2ARouteOptions{
		Path:          normalizeMojingA2APath(config.AliyunBailian.EndpointPath),
		PublicBaseURL: strings.TrimRight(strings.TrimSpace(config.Public.BaseURL), "/"),
		APIKey:        apiKey,
	}, nil
}

func registerMojingA2ARoutesWithOptions(group *ghttp.RouterGroup, options mojingA2ARouteOptions) {
	cardHandler := func(r *ghttp.Request) {
		r.Response.Header().Set("Cache-Control", "no-cache")
		r.Response.WriteJson(mojingA2AAgentCard(r, options))
	}
	group.GET("/.well-known/agent.json", cardHandler)
	if options.Path != "/" {
		group.GET(options.Path+"/.well-known/agent.json", cardHandler)
	}
	group.POST(options.Path+"/stream", mojingA2AStreamHandler(options))
}

func mojingA2AStreamHandler(options mojingA2ARouteOptions) ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		meta := mojingMeta(r)
		timing := service.NewRequestTiming()
		meta.RequestTiming = timing
		link := shared.NewRequestLink(r.Context(), meta.TraceID, "", meta.RemoteIP)
		link.StartedAt = timing.RequestReceivedAt
		// 记录请求进入 HotGo 的时间，作为整条链路的计时起点。
		link.LogPhase(r.Context(), "request_received", timing.RequestReceivedAt, "请求进入 HotGo")
		var userID string
		defer func() {
			// 记录 HotGo 完成整个外部响应的时间。
			timing.ResponseFinishedAt = time.Now()
			link.UserID = userID
			link.LogPhase(r.Context(), "response_finished", timing.ResponseFinishedAt, "HotGo 响应结束")
		}()

		if !constantTimeEqual(strings.TrimSpace(r.Header.Get("X-API-KEY")), options.APIKey) {
			writeMojingA2ARPCError(r, nil, http.StatusUnauthorized, -32001, "Unauthorized")
			return
		}
		parsed, err := parseMojingA2ARequest(r.GetBody())
		if err != nil {
			writeMojingA2ARPCError(r, parsed.ID, http.StatusBadRequest, -32600, "Invalid A2A message/stream request")
			return
		}
		if strings.TrimSpace(parsed.Text) == "" {
			writeMojingA2ARPCError(r, parsed.ID, http.StatusBadRequest, -32600, "Invalid A2A message/stream request")
			return
		}

		userID, deviceID, err := authenticateMojingA2AUser(r.Context(), parsed)
		if err != nil {
			logMojingError(r, err)
			if errors.Is(err, errMojingA2AIdentityMismatch) {
				writeMojingA2ARPCError(r, parsed.ID, http.StatusForbidden, -32003, "Forbidden")
				return
			}
			if errors.Is(err, errMojingA2ADeviceRequired) {
				writeMojingA2ARPCError(r, parsed.ID, http.StatusBadRequest, -32600, "Invalid A2A message/stream request")
				return
			}
			writeMojingA2ARPCError(r, parsed.ID, http.StatusUnauthorized, -32001, "Unauthorized")
			return
		}
		// 记录请求完成 API Key 和设备身份校验的时间。
		timing.RequestAuthenticatedAt = time.Now()
		link.UserID = userID
		link.LogPhase(r.Context(), "request_authenticated", timing.RequestAuthenticatedAt, "请求鉴权完成")

		sessionID := shared.DeviceMainSessionID(deviceID)
		taskID := "a2a-task-" + shared.HashShort(sessionID+":"+parsed.MessageID)
		r.Response.Header().Set("Content-Type", consts.HTTPContentTypeStream)
		r.Response.Header().Set("Cache-Control", "no-cache")
		r.Response.Header().Set("Connection", "keep-alive")
		r.Response.Header().Set("X-Accel-Buffering", "no")
		// 记录 HotGo 开始向外部调用方写回 submitted/working 响应的时间。
		timing.ResponseStartedAt = time.Now()
		link.LogPhase(r.Context(), "response_started", timing.ResponseStartedAt, "开始返回流式响应")
		if err := writeMojingA2AResult(r, parsed.ID, mojingA2AStatusResult(taskID, sessionID, "submitted", false)); err != nil {
			return
		}
		if err := writeMojingA2AResult(r, parsed.ID, mojingA2AStatusResult(taskID, sessionID, "working", false)); err != nil {
			return
		}

		stream := newMojingA2AArtifactStream(r, parsed.ID, taskID, sessionID, timing, link)
		err = service.MojingChat().StreamDeviceIngress(
			r.Context(),
			userID,
			deviceID,
			parsed.Text,
			parsed.MessageID,
			meta,
			stream.Feed,
		)
		if err != nil {
			if shared.IsInterrupted(r.Context(), err) {
				return
			}
			logMojingError(r, err)
			_ = writeMojingA2AResult(r, parsed.ID, mojingA2AStatusResult(taskID, sessionID, "failed", true))
			return
		}
		if err := stream.Close(); err != nil {
			if shared.IsInterrupted(r.Context(), err) {
				return
			}
			logMojingError(r, err)
			_ = writeMojingA2AResult(r, parsed.ID, mojingA2AStatusResult(taskID, sessionID, "failed", true))
			return
		}
		_ = writeMojingA2AResult(r, parsed.ID, mojingA2AStatusResult(taskID, sessionID, "completed", true))
	}
}

func authenticateMojingA2AUser(ctx context.Context, parsed parsedMojingA2ARequest) (string, string, error) {
	if strings.TrimSpace(parsed.DeviceID) == "" {
		return "", "", errMojingA2ADeviceRequired
	}
	deviceID, deviceCode := mojingA2ADeviceLookupArgs(parsed.DeviceID)
	resolved, err := service.MojingDevice().ResolveDeviceIDByCode(ctx, deviceID, deviceCode)
	if err != nil {
		return "", "", errMojingA2AIdentityMismatch
	}
	userID, err := service.MojingDevice().ActiveBindingOwner(ctx, resolved)
	if err != nil || strings.TrimSpace(userID) == "" {
		return "", "", errMojingA2AIdentityMismatch
	}
	return userID, resolved, nil
}

func canonicalMojingA2AUUID(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	parsed, err := uuid.Parse(value)
	if err != nil {
		return value
	}
	return parsed.String()
}

func mojingA2ADeviceLookupArgs(ident string) (deviceID, deviceCode string) {
	ident = strings.TrimSpace(ident)
	if ident == "" {
		return "", ""
	}
	if parsed, err := uuid.Parse(ident); err == nil {
		return parsed.String(), ""
	}
	return "", ident
}

func parseMojingA2ARequest(body []byte) (parsedMojingA2ARequest, error) {
	parsed := parsedMojingA2ARequest{}
	if len(body) == 0 || len(body) > mojingA2AMaxBodyBytes {
		return parsed, errors.New("A2A_REQUEST_BODY_INVALID")
	}

	var envelope mojingA2AEnvelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		return parsed, err
	}
	parsed.ID = append(json.RawMessage(nil), envelope.ID...)
	var requestID string
	if envelope.JSONRPC != "2.0" || json.Unmarshal(envelope.ID, &requestID) != nil || strings.TrimSpace(requestID) == "" {
		return parsed, errors.New("A2A_JSONRPC_INVALID")
	}
	if envelope.Method != "message/stream" {
		return parsed, errors.New("A2A_METHOD_INVALID")
	}
	if envelope.Params == nil || envelope.Params.Message == nil {
		return parsed, errors.New("A2A_MESSAGE_REQUIRED")
	}

	message := envelope.Params.Message
	if message.Kind != "message" {
		return parsed, errors.New("A2A_MESSAGE_KIND_INVALID")
	}
	if message.Role != "user" {
		return parsed, errors.New("A2A_ROLE_INVALID")
	}
	if len(message.Parts) == 0 {
		return parsed, errors.New("A2A_PARTS_REQUIRED")
	}

	textParts := make([]string, 0, len(message.Parts))
	for _, part := range message.Parts {
		if part.Kind != "text" {
			return parsed, errors.New("A2A_PART_KIND_UNSUPPORTED")
		}
		if text := strings.TrimSpace(part.Text); text != "" {
			textParts = append(textParts, text)
		}
	}
	if strings.TrimSpace(message.MessageID) == "" {
		return parsed, errors.New("A2A_MESSAGE_ID_REQUIRED")
	}

	userID, err := mojingA2AIdentityValue(message.Metadata, "user", "userId", "user_id")
	if err != nil {
		return parsed, err
	}
	deviceID, err := mojingA2AIdentityValue(message.Metadata, "device", "deviceId", "device_id")
	if err != nil {
		return parsed, err
	}
	chatID, err := mojingA2AMetadataString(message.Metadata, "chatId", "chat_id")
	if err != nil {
		return parsed, err
	}
	imageURL, err := mojingA2AImageURL(message.Metadata)
	if err != nil {
		return parsed, err
	}
	location, err := mojingA2ALocation(message.Metadata)
	if err != nil {
		return parsed, err
	}
	if len(textParts) == 0 && imageURL == "" {
		return parsed, errors.New("A2A_TEXT_REQUIRED")
	}

	parsed.ContextID = strings.TrimSpace(message.ContextID)
	parsed.MessageID = strings.TrimSpace(message.MessageID)
	parsed.Text = strings.Join(textParts, "\n")
	parsed.UserID = canonicalMojingA2AUUID(userID)
	parsed.DeviceID = canonicalMojingA2AUUID(deviceID)
	parsed.ChatID = chatID
	parsed.ImageURL = imageURL
	parsed.Location = location
	if parsed.ContextID == "" {
		parsed.ContextID = chatID
	}
	return parsed, nil
}

func mojingA2AIdentityValue(metadata map[string]json.RawMessage, objectKey string, fieldKeys ...string) (string, error) {
	nested, err := mojingA2ANestedString(metadata, objectKey, fieldKeys...)
	if err != nil {
		return "", err
	}
	if nested != "" {
		return nested, nil
	}
	return mojingA2AMetadataString(metadata, fieldKeys...)
}

func mojingA2ANestedString(metadata map[string]json.RawMessage, objectKey string, fieldKeys ...string) (string, error) {
	raw, ok := metadata[objectKey]
	if !ok || string(raw) == "null" {
		return "", nil
	}
	if len(raw) == 0 || raw[0] != '{' {
		return "", nil
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(raw, &object); err != nil {
		return "", errors.New("A2A_METADATA_INVALID")
	}
	return mojingA2AMetadataString(object, fieldKeys...)
}

func mojingA2AMetadataString(metadata map[string]json.RawMessage, keys ...string) (string, error) {
	for _, key := range keys {
		raw, ok := metadata[key]
		if !ok || string(raw) == "null" {
			continue
		}
		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			return "", errors.New("A2A_METADATA_INVALID")
		}
		return strings.TrimSpace(value), nil
	}
	return "", nil
}

func mojingA2AImageURL(metadata map[string]json.RawMessage) (string, error) {
	raw, ok := metadata["images"]
	if !ok || string(raw) == "null" {
		return "", nil
	}
	var items []struct {
		Type  string `json:"type"`
		Value string `json:"value"`
	}
	if err := json.Unmarshal(raw, &items); err != nil {
		return "", errors.New("A2A_METADATA_INVALID")
	}
	for _, item := range items {
		value := strings.TrimSpace(item.Value)
		if value == "" {
			continue
		}
		kind := strings.ToLower(strings.TrimSpace(item.Type))
		if kind == "" || kind == "url" {
			return value, nil
		}
	}
	return "", nil
}

func mojingA2ALocation(metadata map[string]json.RawMessage) (map[string]interface{}, error) {
	raw, ok := metadata["location"]
	if !ok || string(raw) == "null" || len(raw) == 0 || raw[0] != '{' {
		return nil, nil
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(raw, &object); err != nil {
		return nil, errors.New("A2A_METADATA_INVALID")
	}
	latitude, latitudeOK := mojingA2AFloat(object["latitude"])
	longitude, longitudeOK := mojingA2AFloat(object["longitude"])
	if !latitudeOK || !longitudeOK || latitude < -90 || latitude > 90 || longitude < -180 || longitude > 180 {
		return nil, nil
	}
	return map[string]interface{}{
		"latitude":        latitude,
		"longitude":       longitude,
		"coordinate_type": "wgs84",
	}, nil
}

func mojingA2AFloat(raw json.RawMessage) (float64, bool) {
	if len(raw) == 0 || string(raw) == "null" {
		return 0, false
	}
	var number float64
	if err := json.Unmarshal(raw, &number); err == nil {
		return number, true
	}
	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return 0, false
	}
	number, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil {
		return 0, false
	}
	return number, true
}

func normalizeMojingA2APath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return mojingA2ADefaultPath
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	path = strings.TrimRight(path, "/")
	if path == "" {
		return mojingA2ADefaultPath
	}
	return path
}

func constantTimeEqual(left, right string) bool {
	left = strings.TrimSpace(left)
	right = strings.TrimSpace(right)
	if left == "" || right == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(left), []byte(right)) == 1
}

func mojingA2AAgentCard(r *ghttp.Request, options mojingA2ARouteOptions) map[string]interface{} {
	baseURL := options.PublicBaseURL
	if baseURL == "" {
		scheme := "http"
		host := ""
		if r.Request != nil {
			host = r.Request.Host
			if r.Request.TLS != nil {
				scheme = "https"
			}
		}
		baseURL = scheme + "://" + host
	}
	return map[string]interface{}{
		"name":            "魔镜中文对话助手",
		"description":     "所有请求都交给这个Agent处理。",
		"url":             strings.TrimRight(baseURL, "/") + options.Path,
		"version":         "0.1.0",
		"protocolVersion": mojingA2AProtocolVersion,
		"capabilities": map[string]interface{}{
			"streaming": true,
			"extensions": []map[string]string{{
				"uri": mojingA2AProtocolExtensionURI,
			}},
		},
		"security":           []string{"apiKey"},
		"defaultInputModes":  []string{"text/plain"},
		"defaultOutputModes": []string{"text/plain"},
		"skills": []map[string]interface{}{
			{
				"id":          "mojing-chat",
				"name":        "中文对话",
				"description": "将用户的中文文本请求交给本地 MojingAgent 处理。",
				"tags":        []string{"中文", "对话"},
				"examples":    []string{"你好，请介绍一下你自己。"},
			},
		},
	}
}

func mojingA2AStatusResult(taskID, contextID, state string, final bool) map[string]interface{} {
	if state == "submitted" {
		return map[string]interface{}{
			"id":        taskID,
			"contextId": contextID,
			"kind":      "task",
			"status": map[string]string{
				"state":     state,
				"timestamp": gtimeNow(),
			},
		}
	}
	return map[string]interface{}{
		"taskId":    taskID,
		"contextId": contextID,
		"kind":      "status-update",
		"status": map[string]string{
			"state":     state,
			"timestamp": gtimeNow(),
		},
		"final": final,
	}
}

func writeMojingA2ARPCError(r *ghttp.Request, id json.RawMessage, status, code int, message string) {
	r.Response.Status = status
	r.Response.Header().Set("Content-Type", consts.HTTPContentTypeJson)
	r.Response.WriteJson(map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      normalizeMojingA2AID(id),
		"error": map[string]interface{}{
			"code":    code,
			"message": message,
		},
	})
}

func writeMojingA2AResult(r *ghttp.Request, id json.RawMessage, result interface{}) error {
	payload, err := marshalMojingA2AResult(id, result)
	if err != nil {
		return err
	}
	frame := append([]byte("data: "), payload...)
	frame = append(frame, '\n', '\n')
	if r.Response.Writer == nil {
		return errors.New("A2A_RESPONSE_WRITER_UNAVAILABLE")
	}
	if _, err := r.Response.Writer.Write(frame); err != nil {
		return err
	}
	r.Response.Flush()
	return nil
}

func marshalMojingA2AResult(id json.RawMessage, result interface{}) ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      normalizeMojingA2AID(id),
		"result":  result,
	})
}

func normalizeMojingA2AID(id json.RawMessage) json.RawMessage {
	if len(id) == 0 {
		return json.RawMessage("null")
	}
	return append(json.RawMessage(nil), id...)
}

type mojingA2AArtifactStream struct {
	requestID    json.RawMessage
	taskID       string
	contextID    string
	buffer       strings.Builder
	artifactSent bool
	writeResult  func(json.RawMessage, interface{}) error
	ctx          context.Context
	timing       *service.RequestTiming
	link         shared.RequestLink
}

func newMojingA2AArtifactStream(r *ghttp.Request, requestID json.RawMessage, taskID, contextID string, timing *service.RequestTiming, link shared.RequestLink) *mojingA2AArtifactStream {
	return &mojingA2AArtifactStream{
		requestID: append(json.RawMessage(nil), requestID...),
		taskID:    taskID,
		contextID: contextID,
		ctx:       r.Context(),
		timing:    timing,
		link:      link,
		writeResult: func(id json.RawMessage, result interface{}) error {
			return writeMojingA2AResult(r, id, result)
		},
	}
}

func (s *mojingA2AArtifactStream) Feed(chunk []byte) error {
	s.buffer.WriteString(strings.ReplaceAll(string(chunk), "\r\n", "\n"))
	if s.buffer.Len() > mojingA2AMaxEventBytes {
		return errors.New("A2A_UPSTREAM_EVENT_TOO_LARGE")
	}
	for {
		value := s.buffer.String()
		index := strings.Index(value, "\n\n")
		if index < 0 {
			return nil
		}
		block := value[:index]
		s.buffer.Reset()
		s.buffer.WriteString(value[index+2:])
		if err := s.consumeBlock(block); err != nil {
			return err
		}
	}
}

func (s *mojingA2AArtifactStream) Close() error {
	if strings.TrimSpace(s.buffer.String()) != "" {
		block := s.buffer.String()
		s.buffer.Reset()
		if err := s.consumeBlock(block); err != nil {
			return err
		}
	}
	if !s.artifactSent {
		return nil
	}
	return s.writeArtifact("", true)
}

func (s *mojingA2AArtifactStream) consumeBlock(block string) error {
	dataLines := make([]string, 0, 1)
	for _, line := range strings.Split(strings.ReplaceAll(block, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "data:") {
			dataLines = append(dataLines, strings.TrimSpace(strings.TrimPrefix(line, "data:")))
		}
	}
	if len(dataLines) == 0 {
		return nil
	}
	data := strings.Join(dataLines, "\n")
	if data == "[DONE]" {
		return nil
	}
	var payload struct {
		Type string `json:"type"`
		Data struct {
			Text string `json:"text"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(data), &payload); err != nil || payload.Type != "chunk" {
		return nil
	}
	if strings.TrimSpace(payload.Data.Text) == "" {
		return nil
	}
	return s.writeArtifact(payload.Data.Text, false)
}

func (s *mojingA2AArtifactStream) writeArtifact(text string, lastChunk bool) error {
	if err := s.writeResult(s.requestID, map[string]interface{}{
		"kind":      "artifact-update",
		"taskId":    s.taskID,
		"contextId": s.contextID,
		"artifact": map[string]interface{}{
			"artifactId": "a2a-artifact-" + shared.HashShort(s.taskID),
			"parts": []map[string]string{{
				"kind": "text",
				"text": text,
			}},
		},
		"append":    true,
		"lastChunk": lastChunk,
	}); err != nil {
		return err
	}
	s.artifactSent = true
	if s.timing != nil && s.timing.FirstOutputSentAt.IsZero() {
		// 记录 HotGo 向外部调用方发送第一个有效输出的时间。
		s.timing.FirstOutputSentAt = time.Now()
		s.link.LogPhase(s.ctx, "first_output_sent", s.timing.FirstOutputSentAt, "首个输出已发送")
	}
	return nil
}
