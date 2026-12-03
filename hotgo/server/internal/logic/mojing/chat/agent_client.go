package chat

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	mojingcard "hotgo/internal/logic/mojing/card"
	"hotgo/internal/logic/mojing/shared"
	"hotgo/internal/service"
)

type agentIngressClient struct {
	baseURL string
	client  *http.Client
}

type agentIngressRequest struct {
	TenantKey        string
	SessionID        string
	OriginSessionID  string
	Message          string
	MessageID        string
	Media            []string
	ReportID         string
	CapturePhoto     bool
	Source           string
	PromptSurface    string
	DeviceID         string
	DeviceCode       string
	TraceID          string
	RemoteIP         string
	Method           string
	Path             string
	StartedAt        time.Time
	RequestTiming    *service.RequestTiming
	SkipStartForward bool
	Metadata         map[string]interface{}
	Location         map[string]interface{}
	ProjectCard      func(map[string]interface{}, string) (map[string]interface{}, error)
}

func (req agentIngressRequest) requestLink() shared.RequestLink {
	link := shared.RequestLink{
		TraceID:   strings.TrimSpace(req.TraceID),
		UserID:    strings.TrimSpace(req.TenantKey),
		IP:        strings.TrimSpace(req.RemoteIP),
		Method:    strings.TrimSpace(req.Method),
		Path:      strings.TrimSpace(req.Path),
		StartedAt: req.StartedAt,
	}
	if link.StartedAt.IsZero() {
		link.StartedAt = time.Now()
	}
	return link
}

type agentStreamResult struct {
	AssistantText string
	Card          map[string]interface{}
	Cards         []map[string]interface{}
}

func newAgentIngressClient(baseURL string, client *http.Client) *agentIngressClient {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Minute}
	}
	return &agentIngressClient{
		baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		client:  client,
	}
}

func boundDeviceIngressRequest(userID, deviceID, message, messageID, traceID string) agentIngressRequest {
	sessionID := shared.DeviceMainSessionID(deviceID)
	return agentIngressRequest{
		TenantKey:       userID,
		SessionID:       sessionID,
		OriginSessionID: sessionID,
		Message:         message,
		MessageID:       messageID,
		Source:          "device",
		PromptSurface:   "device",
		DeviceID:        deviceID,
		CapturePhoto:    false,
		TraceID:         traceID,
		Metadata:        map[string]interface{}{"source": "aliyun_bailian_a2a"},
	}
}

func buildAgentIngressPayload(req agentIngressRequest) map[string]interface{} {
	source := shared.FirstText(strings.TrimSpace(req.Source), "app")
	promptSurface := strings.TrimSpace(req.PromptSurface)
	if promptSurface == "" {
		if source == "device" {
			promptSurface = "device"
		} else {
			promptSurface = "app"
		}
	}
	sessionID := strings.TrimSpace(req.SessionID)
	payload := map[string]interface{}{
		"message_type":               "user_message",
		"source":                     source,
		"tenant_key":                 strings.TrimSpace(req.TenantKey),
		"user_id":                    strings.TrimSpace(req.TenantKey),
		"session_id":                 sessionID,
		"session_key":                sessionID,
		"origin_session_id":          strings.TrimSpace(req.OriginSessionID),
		"origin_session_key":         strings.TrimSpace(req.OriginSessionID),
		"message":                    req.Message,
		"message_id":                 strings.TrimSpace(req.MessageID),
		"media":                      dedupeText(req.Media),
		"prompt_surface":             promptSurface,
		"capture_photo_enabled":      req.CapturePhoto,
		"delivery":                   map[string]interface{}{"mode": "sse", "format": "mojing"},
		"metadata":                   req.Metadata,
		"upstream_trace_id":          strings.TrimSpace(req.TraceID),
		"hotgo_chat_session_id":      sessionID,
		"hotgo_chat_user_message_id": strings.TrimSpace(req.MessageID),
	}
	if req.Location != nil {
		payload["location"] = req.Location
	}
	if reportID := strings.TrimSpace(req.ReportID); reportID != "" {
		payload["report_id"] = reportID
	}
	if deviceID := strings.TrimSpace(req.DeviceID); deviceID != "" {
		payload["device_id"] = deviceID
	}
	if deviceCode := strings.TrimSpace(req.DeviceCode); deviceCode != "" {
		payload["device_code"] = deviceCode
	}
	return payload
}

func (c *agentIngressClient) stream(ctx context.Context, req agentIngressRequest, write func([]byte) error) (*agentStreamResult, error) {
	link := req.requestLink()
	if c.baseURL == "" {
		link.LogFail(ctx, "MOJING_AGENT_BASE_URL_REQUIRED")
		return nil, fmt.Errorf("MOJING_AGENT_BASE_URL_REQUIRED")
	}
	body, err := json.Marshal(buildAgentIngressPayload(req))
	if err != nil {
		link.LogFail(ctx, "AGENT_INGRESS_PAYLOAD")
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/agent/ingress", bytes.NewReader(body))
	if err != nil {
		link.LogUpstreamErr(ctx, err, "AGENT_INGRESS_UNREACHABLE")
		return nil, err
	}
	httpReq.Header.Set("Accept", "text/event-stream")
	httpReq.Header.Set("Content-Type", "application/json")
	if traceID := strings.TrimSpace(req.TraceID); traceID != "" {
		httpReq.Header.Set("X-Trace-Id", traceID)
	}
	if req.RequestTiming != nil {
		// 记录 HotGo 发起下游处理请求的时间。
		req.RequestTiming.DownstreamRequestSentAt = time.Now()
		link.LogPhase(ctx, "downstream_request_sent", req.RequestTiming.DownstreamRequestSentAt, "已发起下游请求")
	} else if !req.SkipStartForward {
		link.LogNow(ctx, "网关开始转给Agent")
	}
	resp, err := c.client.Do(httpReq)
	if err != nil {
		link.LogUpstreamErr(ctx, err, "AGENT_INGRESS_UNREACHABLE")
		return nil, err
	}
	defer resp.Body.Close()
	if req.RequestTiming != nil {
		// 记录 HotGo 收到下游 HTTP 响应的时间。
		req.RequestTiming.DownstreamResponseReceivedAt = time.Now()
		link.LogPhase(ctx, "downstream_response_received", req.RequestTiming.DownstreamResponseReceivedAt, fmt.Sprintf("收到下游 HTTP 响应 http_status=%d", resp.StatusCode))
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		preview, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		link.LogBadStatus(ctx, resp.StatusCode)
		return nil, fmt.Errorf("agent ingress bad status %d: %s", resp.StatusCode, strings.TrimSpace(string(preview)))
	}
	collector := &mojingSSECollector{
		write:       write,
		projectCard: req.ProjectCard,
		onEvent: func() {
			if req.RequestTiming == nil || !req.RequestTiming.DownstreamFirstEventReceivedAt.IsZero() {
				return
			}
			// 记录 HotGo 解析到下游第一个完整事件的时间。
			req.RequestTiming.DownstreamFirstEventReceivedAt = time.Now()
			link.LogPhase(ctx, "downstream_first_event_received", req.RequestTiming.DownstreamFirstEventReceivedAt, "解析到下游首个完整事件")
		},
	}
	reader := bufio.NewReader(resp.Body)
	buf := make([]byte, 4096)
	firstByte := true
	for {
		n, readErr := reader.Read(buf)
		if n > 0 {
			if firstByte {
				if req.RequestTiming != nil {
					// 记录 HotGo 从下游响应体读取到第一个字节的时间。
					req.RequestTiming.DownstreamFirstByteReceivedAt = time.Now()
					link.LogPhase(ctx, "downstream_first_byte_received", req.RequestTiming.DownstreamFirstByteReceivedAt, "收到下游首字节")
				} else {
					link.LogNow(ctx, "网关等到Agent开始回传")
				}
				firstByte = false
			}
			chunk := append([]byte(nil), buf[:n]...)
			if err := collector.Feed(string(chunk)); err != nil {
				link.LogClientWriteErr(ctx, err)
				return nil, err
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			link.LogStreamReadErr(ctx, readErr)
			return nil, readErr
		}
	}
	if err := collector.Close(); err != nil {
		link.LogClientWriteErr(ctx, err)
		return nil, err
	}
	if req.RequestTiming != nil {
		// 记录 HotGo 完成下游响应处理的时间。
		req.RequestTiming.DownstreamResponseCompletedAt = time.Now()
		link.LogPhase(ctx, "downstream_response_completed", req.RequestTiming.DownstreamResponseCompletedAt, "下游响应处理完成")
	} else {
		link.LogNow(ctx, "网关本轮结束")
	}
	return &agentStreamResult{AssistantText: collector.Text(), Card: collector.Card, Cards: collector.Cards}, nil
}

type mojingSSECollector struct {
	buffer      strings.Builder
	text        strings.Builder
	lastSource  string
	Card        map[string]interface{}
	Cards       []map[string]interface{}
	write       func([]byte) error
	onEvent     func()
	projectCard func(map[string]interface{}, string) (map[string]interface{}, error)
}

func (c *mojingSSECollector) Feed(chunk string) error {
	c.buffer.WriteString(strings.ReplaceAll(chunk, "\r\n", "\n"))
	for {
		value := c.buffer.String()
		idx := strings.Index(value, "\n\n")
		if idx < 0 {
			return nil
		}
		block := value[:idx]
		rest := value[idx+2:]
		c.buffer.Reset()
		c.buffer.WriteString(rest)
		if err := c.consumeBlock(block, true); err != nil {
			return err
		}
	}
}

func (c *mojingSSECollector) Close() error {
	if strings.TrimSpace(c.buffer.String()) != "" {
		if err := c.consumeBlock(c.buffer.String(), false); err != nil {
			return err
		}
	}
	c.buffer.Reset()
	return nil
}

func (c *mojingSSECollector) Text() string {
	return c.text.String()
}

func (c *mojingSSECollector) consumeBlock(block string, terminated bool) error {
	var dataLines []string
	for _, line := range strings.Split(block, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "data:") {
			dataLines = append(dataLines, strings.TrimSpace(strings.TrimPrefix(line, "data:")))
		}
	}
	if len(dataLines) == 0 {
		return c.writeBlock(block, terminated)
	}
	if c.onEvent != nil {
		c.onEvent()
	}
	data := strings.Join(dataLines, "\n")
	var business struct {
		Type string `json:"type"`
		Data struct {
			Event map[string]interface{} `json:"event"`
		} `json:"data"`
	}
	if json.Unmarshal([]byte(data), &business) == nil && business.Type == "business_event" {
		card, eventID, err := mojingcard.FromBusinessEvent(business.Data.Event)
		if err != nil {
			return err
		}
		if c.projectCard == nil {
			// Device turns have no frontend card transport. Their registered
			// background delivery target owns main-session projection.
			if c.write == nil {
				return nil
			}
			return fmt.Errorf("business event projection is not configured")
		}
		card, err = c.projectCard(card, eventID)
		if err != nil {
			return err
		}
		encoded, err := json.Marshal(map[string]interface{}{"type": "card", "node": "expert", "data": map[string]interface{}{"card": card}})
		if err != nil {
			return err
		}
		// Already persisted: do not collect this card for end-of-turn insertion.
		return c.writeBlock("data: "+string(encoded), true)
	}
	var payload struct {
		Type string `json:"type"`
		Node string `json:"node"`
		Data struct {
			Text   string                 `json:"text"`
			Source string                 `json:"source"`
			Card   map[string]interface{} `json:"card"`
		} `json:"data"`
	}
	if json.Unmarshal([]byte(data), &payload) == nil && payload.Type == "card" && payload.Data.Card != nil {
		c.Card = payload.Data.Card
		// Preserve every card from this turn for history. Repeated snapshots of
		// the same card replace its state without creating another message.
		cardID, _ := payload.Data.Card["card_id"].(string)
		replaced := false
		if cardID != "" {
			for i, existing := range c.Cards {
				if existing["card_id"] == cardID {
					c.Cards[i] = payload.Data.Card
					replaced = true
					break
				}
			}
		}
		if !replaced {
			c.Cards = append(c.Cards, payload.Data.Card)
		}
	}
	if json.Unmarshal([]byte(data), &payload) == nil && payload.Type == "chunk" {
		source := strings.TrimSpace(payload.Data.Source)
		if c.lastSource == "first_token_llm" && source != "" && source != "first_token_llm" && payload.Data.Text != "" {
			c.text.WriteString("[BREAK]")
			if c.write != nil {
				boundary := []byte("data: {\"type\":\"chunk\",\"node\":\"segment_boundary\",\"data\":{\"text\":\"[BREAK]\",\"source\":\"hotgo\"}}\n\n")
				if err := c.write(boundary); err != nil {
					return err
				}
			}
		}
		c.text.WriteString(payload.Data.Text)
		if source != "" {
			c.lastSource = source
		}
	}
	return c.writeBlock(block, terminated)
}

func (c *mojingSSECollector) writeBlock(block string, terminated bool) error {
	if c.write == nil {
		return nil
	}
	suffix := ""
	if terminated {
		suffix = "\n\n"
	}
	return c.write([]byte(block + suffix))
}

func dedupeText(values []string) []string {
	out := make([]string, 0, len(values))
	seen := map[string]struct{}{}
	for _, value := range values {
		text := strings.TrimSpace(value)
		if text == "" {
			continue
		}
		if _, ok := seen[text]; ok {
			continue
		}
		seen[text] = struct{}{}
		out = append(out, text)
	}
	return out
}
