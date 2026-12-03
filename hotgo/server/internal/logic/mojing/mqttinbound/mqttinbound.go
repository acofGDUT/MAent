package mqttinbound

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/logic/mojinginfra/devicemqtt"
	"hotgo/internal/service"
)

type sMojingMQTTInbound struct{}

type inboundTopic struct {
	MQTTDeviceKey string
	MessageType   string
}

func init() {
	service.RegisterMojingMQTTInbound(New())
}

func New() service.IMojingMQTTInbound {
	return &sMojingMQTTInbound{}
}

func (s *sMojingMQTTInbound) HandleInboundMQTT(ctx context.Context, message devicemqtt.InboundMessage) error {
	if _, err := s.ProcessInboundMQTT(ctx, message); err != nil {
		g.Log().Warningf(ctx, "device mqtt inbound process failed: topic=%s err=%v", message.Topic, err)
	}
	return nil
}

func (s *sMojingMQTTInbound) ProcessInboundMQTT(ctx context.Context, message devicemqtt.InboundMessage) (g.Map, error) {
	topic, err := parseInboundTopic(message.Topic)
	if err != nil {
		return s.finish(ctx, message, inboundTopic{}, nil, "ignored", "MQTT_INBOUND_INVALID_TOPIC", err.Error(), nil), nil
	}
	payload, err := message.JSONMap()
	if err != nil {
		return s.finish(ctx, message, topic, nil, "ignored", "MQTT_INBOUND_INVALID_JSON", err.Error(), nil), nil
	}
	switch topic.MessageType {
	case "command":
		return s.finish(ctx, message, topic, payload, "ignored", "", "", g.Map{"reason": "downlink_echo"}), nil
	case "status":
		return s.handleStatus(ctx, message, topic, payload), nil
	case "response":
		return s.handleResponse(ctx, message, topic, payload), nil
	case "log", "data":
		return s.finish(ctx, message, topic, payload, "handled", "", "", g.Map{"kind": topic.MessageType}), nil
	default:
		return s.finish(ctx, message, topic, payload, "ignored", "MQTT_INBOUND_UNKNOWN_MESSAGE_TYPE", "unknown message type", g.Map{"reason": "unknown_message_type"}), nil
	}
}

func (s *sMojingMQTTInbound) handleStatus(ctx context.Context, message devicemqtt.InboundMessage, topic inboundTopic, payload g.Map) g.Map {
	req := g.Map{"mqtt_device_key": topic.MQTTDeviceKey}
	online := shared.FirstText(shared.StringField(payload, "online_state"), shared.StringField(payload, "status"), "online")
	if strings.EqualFold(online, "connected") {
		online = "online"
	}
	if strings.EqualFold(online, "disconnected") {
		online = "offline"
	}
	req["online_state"] = online
	mqttState := shared.FirstText(shared.StringField(payload, "mqtt_state"), "connected")
	if online == "offline" && shared.StringField(payload, "mqtt_state") == "" {
		mqttState = "disconnected"
	}
	req["mqtt_state"] = mqttState
	copyFirstNumber(req, payload, "battery_percent", "battery_percent", "battery_level", "battery")
	copyFirstNumber(req, payload, "signal_percent", "signal_percent", "signal_strength", "signal")
	copyFirstNumber(req, payload, "volume_percent", "volume_percent", "current_volume")
	copyFirstNumber(req, payload, "brightness_percent", "brightness_percent", "current_brightness")
	copyFirstNumber(req, payload, "color_temp_percent", "color_temp_percent", "color_temp_percentage")
	copyFirstText(req, payload, "firmware_version", "firmware_version", "version", "current_firmware_version")
	copyFirstNumber(req, payload, "version_code", "version_code", "firmware_version_code")
	copyFirstText(req, payload, "ota_status", "ota_status")
	result, err := service.MojingDevice().MQTTState(ctx, req, service.MojingRequestContext{TraceID: shared.StringField(payload, "trace_id")})
	if err != nil {
		return s.finish(ctx, message, topic, payload, "error", "MQTT_INBOUND_STATUS_FAILED", err.Error(), nil)
	}
	return s.finish(ctx, message, topic, payload, "handled", "", "", result)
}

func (s *sMojingMQTTInbound) handleResponse(ctx context.Context, message devicemqtt.InboundMessage, topic inboundTopic, payload g.Map) g.Map {
	commandID := shared.StringField(payload, "command_id")
	if commandID == "" {
		return s.finish(ctx, message, topic, payload, "ignored", "MQTT_INBOUND_COMMAND_ID_REQUIRED", "command_id is empty", nil)
	}
	command := shared.StringField(payload, "command")
	if command == "" {
		return s.finish(ctx, message, topic, payload, "ignored", "MQTT_INBOUND_COMMAND_REQUIRED", "command is empty", g.Map{"command_id": commandID})
	}
	req := g.Map{
		"mqtt_device_key": topic.MQTTDeviceKey,
		"command_id":      commandID,
		"command":         command,
		"status":          shared.StringField(payload, "status"),
		"message":         shared.FirstText(shared.StringField(payload, "message"), shared.StringField(payload, "error_message")),
		"result":          shared.MapField(payload, "result"),
		"timestamp":       shared.IntField(payload, "timestamp"),
	}
	if req["status"] == "" {
		req["status"] = "failed"
	}
	result, err := service.MojingDevice().MQTTCommandResponse(ctx, req, service.MojingRequestContext{TraceID: shared.StringField(payload, "trace_id")})
	if err != nil {
		return s.finish(ctx, message, topic, payload, "error", "MQTT_INBOUND_RESPONSE_FAILED", err.Error(), g.Map{"command_id": commandID})
	}
	if g.NewVar(result["late"]).Bool() {
		return s.finish(ctx, message, topic, payload, "ignored", "MQTT_INBOUND_LATE_RESPONSE", "response arrived after command deadline", result)
	}
	if g.NewVar(result["duplicate"]).Bool() {
		return s.finish(ctx, message, topic, payload, "ignored", "MQTT_INBOUND_DUPLICATE_RESPONSE", "duplicate response ignored", result)
	}
	return s.finish(ctx, message, topic, payload, "handled", "", "", result)
}

func (s *sMojingMQTTInbound) finish(ctx context.Context, message devicemqtt.InboundMessage, topic inboundTopic, payload g.Map, status, errorCode, errorMessage string, result g.Map) g.Map {
	out := g.Map{
		"status":          status,
		"mqtt_device_key": topic.MQTTDeviceKey,
		"message_type":    topic.MessageType,
	}
	if errorCode != "" {
		out["error_code"] = errorCode
		out["error_message"] = errorMessage
	}
	for key, value := range result {
		if _, exists := out[key]; !exists {
			out[key] = value
		}
	}
	if shouldRecordInbound(out) {
		if err := recordInboundEvent(ctx, message, topic, payload, out); err != nil {
			g.Log().Warningf(ctx, "record device mqtt inbound event failed: topic=%s err=%v", message.Topic, err)
		}
	}
	return out
}

func shouldRecordInbound(result g.Map) bool {
	return shared.StringField(result, "error_code") != "" || shared.StringField(result, "status") == "error"
}

func parseInboundTopic(raw string) (inboundTopic, error) {
	parts := strings.Split(strings.TrimSpace(raw), "/")
	if len(parts) != 4 || parts[0] != "$iot" || parts[2] != "user" {
		return inboundTopic{}, fmt.Errorf("invalid device mqtt inbound topic: %s", raw)
	}
	if strings.TrimSpace(parts[1]) == "" || strings.TrimSpace(parts[3]) == "" {
		return inboundTopic{}, errors.New("device mqtt inbound topic is incomplete")
	}
	return inboundTopic{MQTTDeviceKey: parts[1], MessageType: parts[3]}, nil
}

func recordInboundEvent(ctx context.Context, message devicemqtt.InboundMessage, topic inboundTopic, payload g.Map, result g.Map) error {
	deviceID := ""
	if topic.MQTTDeviceKey != "" {
		record, err := mojingdb.DB().GetOne(ctx, `
			select device_id::text as device_id
			from backend.device_mqtt_credentials
			where mqtt_device_key = $1 and credential_status = 'active' and deleted = false
			limit 1
		`, topic.MQTTDeviceKey)
		if err != nil {
			return err
		}
		if !record.IsEmpty() {
			deviceID = record["device_id"].String()
		}
	}
	payloadJSON := "{}"
	if payload != nil {
		raw, err := json.Marshal(redactInboundValue(payload))
		if err != nil {
			return err
		}
		payloadJSON = string(raw)
	}
	resultJSON, err := json.Marshal(redactInboundValue(result))
	if err != nil {
		return err
	}
	sqlDB, err := mojingdb.DB().Master()
	if err != nil {
		return err
	}
	_, err = sqlDB.ExecContext(ctx, `
		insert into backend.device_mqtt_inbound_events
		  (id, mqtt_device_key, device_id, topic, message_type, processing_status,
		   error_code, error_message, payload, result_summary, trace_id, command_id, raw_payload_preview)
		values ($1,$2,$3,$4,$5,$6,$7,$8,$9::jsonb,$10::jsonb,$11,$12,$13)
	`, uuid.NewString(), topic.MQTTDeviceKey, shared.NullText(deviceID), message.Topic, shared.FirstText(topic.MessageType, "unknown"),
		shared.StringField(result, "status"), shared.NullText(shared.StringField(result, "error_code")), shared.NullText(shared.StringField(result, "error_message")),
		payloadJSON, string(resultJSON), shared.NullText(shared.StringField(payload, "trace_id")), shared.NullText(shared.FirstText(shared.StringField(payload, "command_id"), shared.StringField(result, "command_id"))), payloadPreview(message.Payload))
	return err
}

func payloadPreview(raw []byte) string {
	const max = 4096
	var decoded interface{}
	if json.Unmarshal(raw, &decoded) == nil {
		if encoded, err := json.Marshal(redactInboundValue(decoded)); err == nil {
			raw = encoded
		}
	} else {
		raw = []byte(redactRawPreview(string(raw)))
	}
	if len(raw) > max {
		raw = raw[:max]
	}
	return string(raw)
}

var secretQueryValue = regexp.MustCompile(`(?i)(x-tos-[a-z0-9-]+|signature|token|secret|credential|authorization)=([^&"\\s]+)`)

func redactRawPreview(value string) string {
	return secretQueryValue.ReplaceAllString(value, "$1=[REDACTED]")
}

func redactInboundValue(value interface{}) interface{} {
	switch typed := value.(type) {
	case map[string]interface{}:
		clean := map[string]interface{}{}
		for key, item := range typed {
			clean[key] = redactInboundField(key, item)
		}
		return clean
	case []interface{}:
		clean := make([]interface{}, len(typed))
		for i, item := range typed {
			clean[i] = redactInboundValue(item)
		}
		return clean
	case string:
		parsed, err := url.Parse(typed)
		if err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.RawQuery != "" {
			parsed.RawQuery = "redacted=1"
			return parsed.String()
		}
		return redactRawPreview(typed)
	default:
		return value
	}
}

func redactInboundField(key string, value interface{}) interface{} {
	normalized := strings.ToLower(strings.TrimSpace(key))
	if strings.Contains(normalized, "secret") || strings.Contains(normalized, "token") || strings.Contains(normalized, "credential") || normalized == "authorization" {
		return "[REDACTED]"
	}
	return redactInboundValue(value)
}

func (s *sMojingMQTTInbound) PurgeExpiredInboundEvents(ctx context.Context, retentionDays, limit int) (int, error) {
	if retentionDays <= 0 {
		retentionDays = 30
	}
	if limit <= 0 || limit > 10000 {
		limit = 1000
	}
	result, err := mojingdb.DB().Exec(ctx, `
		delete from backend.device_mqtt_inbound_events
		where id in (
		  select id from backend.device_mqtt_inbound_events
		  where received_at < now() - ($1 * interval '1 day')
		  order by received_at asc limit $2
		)
	`, retentionDays, limit)
	if err != nil {
		return 0, err
	}
	count, _ := result.RowsAffected()
	return int(count), nil
}

func copyFirstText(dst, src g.Map, dstKey string, sourceKeys ...string) {
	for _, key := range sourceKeys {
		if value := shared.StringField(src, key); value != "" {
			dst[dstKey] = value
			return
		}
	}
}

func copyFirstNumber(dst, src g.Map, dstKey string, sourceKeys ...string) {
	for _, key := range sourceKeys {
		if value, ok := shared.NumericResult(src, key); ok {
			dst[dstKey] = value
			return
		}
	}
}
