package rtc

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/service"
)

func (s *sMojingRTC) HandleCallback(ctx context.Context, input service.MojingRTCCallbackInput) (g.Map, error) {
	roomID := strings.TrimSpace(input.RoomID)
	if roomID == "" {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "VOLC_RTC_CALLBACK_ROOM_REQUIRED")
	}
	config, err := loadRTCConfig(ctx)
	if err != nil {
		return nil, err
	}
	expectedSignature := resolveConfiguredSecret(config.VolcRTC.CallbackSignatureRef)
	if expectedSignature == "" {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "VOLC_RTC_CALLBACK_SIGNATURE_REQUIRED")
	}

	payload, eventKind, eventName, signature, err := parseRTCCallback(input)
	if err != nil {
		return nil, err
	}
	if subtle.ConstantTimeCompare([]byte(signature), []byte(expectedSignature)) != 1 {
		return nil, shared.Fail(gcode.CodeNotAuthorized, "VOLC_RTC_CALLBACK_SIGNATURE_INVALID")
	}
	room, err := mojingdb.DB().GetOne(ctx, `
		select id::text as id, device_id::text as device_id, user_id::text as user_id, room_id, task_id
		from backend.device_rtc_rooms
		where room_id = $1 and deleted = false
		order by created_at desc
		limit 1
	`, roomID)
	if err != nil {
		return nil, err
	}
	if room.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotFound, "RTC_ROOM_NOT_FOUND")
	}
	if callbackRoomID := shared.FirstText(shared.StringField(payload, "RoomID"), shared.StringField(payload, "RoomId")); callbackRoomID != "" && callbackRoomID != roomID {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "VOLC_RTC_CALLBACK_ROOM_MISMATCH")
	}
	if taskID := shared.FirstText(shared.StringField(payload, "TaskID"), shared.StringField(payload, "TaskId")); taskID != "" && taskID != room["task_id"].String() {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "VOLC_RTC_CALLBACK_TASK_MISMATCH")
	}
	digest := sha256.Sum256(input.Body)
	payloadJSON, _ := json.Marshal(payload)
	sqlDB, err := mojingdb.DB().Master()
	if err != nil {
		return nil, err
	}
	if _, err := sqlDB.ExecContext(ctx, `
		with room as (
			select id, device_id, user_id, room_id, task_id
			from backend.device_rtc_rooms
			where id = $2 and deleted = false
		)
		insert into backend.device_rtc_callback_events
		  (id, rtc_room_id, device_id, user_id, room_id, task_id, event_kind, event_name,
		   external_event_time, round_id, signature_valid, payload_sha256, payload, trace_id)
		values (
			$1, (select id from room), (select device_id from room), (select user_id from room),
			(select room_id from room), (select task_id from room), $3, $4, $5, $6, true, $7, $8::jsonb, $9
		)
		on conflict (room_id, event_kind, payload_sha256) where deleted = false
		do update set updated_at = now(), trace_id = excluded.trace_id
	`, uuid.NewString(), room["id"].String(), eventKind, shared.NullText(eventName),
		shared.NullablePositiveInt64(g.NewVar(payload["EventTime"]).Int64()), shared.NullablePositiveInt64(g.NewVar(payload["RoundID"]).Int64()),
		hex.EncodeToString(digest[:]), string(payloadJSON), shared.NullText(input.TraceID)); err != nil {
		return nil, err
	}
	deviceID := room["device_id"].String()
	if isVoiceInterruptCallback(eventKind, eventName) {
		s.interruptDeviceForward(deviceID)
	}
	return g.Map{
		"status":     "accepted",
		"event_kind": eventKind,
		"event_name": eventName,
		"room_id":    roomID,
		"task_id":    room["task_id"].String(),
		"device_id":  deviceID,
	}, nil
}

func isVoiceInterruptCallback(eventKind, eventName string) bool {
	return strings.EqualFold(strings.TrimSpace(eventKind), "status") &&
		strings.EqualFold(strings.TrimSpace(eventName), "interrupted")
}

func parseRTCCallback(input service.MojingRTCCallbackInput) (payload g.Map, eventKind, eventName, signature string, err error) {
	envelope := g.Map{}
	if err = json.Unmarshal(input.Body, &envelope); err != nil {
		err = shared.Fail(gcode.CodeInvalidParameter, "VOLC_RTC_CALLBACK_BODY_INVALID")
		return
	}
	if strings.EqualFold(strings.TrimSpace(input.Kind), "function_call") {
		signature = shared.FirstText(shared.StringField(envelope, "Signature"), shared.StringField(envelope, "signature"))
		delete(envelope, "Signature")
		delete(envelope, "signature")
		if rawMessage := shared.FirstText(shared.StringField(envelope, "Message"), shared.StringField(envelope, "message")); rawMessage != "" {
			var messagePayload interface{}
			if json.Unmarshal([]byte(rawMessage), &messagePayload) == nil {
				envelope["message_payload"] = messagePayload
			}
		}
		return envelope, "function_call", shared.FirstText(shared.StringField(envelope, "Type"), "function_call"), signature, nil
	}
	signature = shared.FirstText(shared.StringField(envelope, "signature"), shared.StringField(envelope, "Signature"))
	payload, eventKind, err = unpackRTCCallbackMessage(shared.FirstText(shared.StringField(envelope, "message"), shared.StringField(envelope, "Message")))
	if err != nil {
		return nil, "", "", "", err
	}
	switch eventKind {
	case "status":
		eventName = shared.StringField(shared.MapField(payload, "Stage"), "Description")
	case "subtitle":
		eventName = shared.FirstText(shared.StringField(payload, "type"), "subtitle")
	}
	return payload, eventKind, eventName, signature, nil
}

func unpackRTCCallbackMessage(encoded string) (g.Map, string, error) {
	data, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil || len(data) < 8 {
		return nil, "", shared.Fail(gcode.CodeInvalidParameter, "VOLC_RTC_CALLBACK_MESSAGE_INVALID")
	}
	length := int(binary.BigEndian.Uint32(data[4:8]))
	if length < 0 || len(data) != 8+length {
		return nil, "", shared.Fail(gcode.CodeInvalidParameter, "VOLC_RTC_CALLBACK_MESSAGE_LENGTH_INVALID")
	}
	eventKind := ""
	switch string(data[:4]) {
	case "conv":
		eventKind = "status"
	case "subv":
		eventKind = "subtitle"
	default:
		return nil, "", shared.Fail(gcode.CodeInvalidParameter, "VOLC_RTC_CALLBACK_MESSAGE_MAGIC_INVALID")
	}
	payload := g.Map{}
	if err := json.Unmarshal(data[8:], &payload); err != nil {
		return nil, "", shared.Fail(gcode.CodeInvalidParameter, "VOLC_RTC_CALLBACK_PAYLOAD_INVALID")
	}
	return payload, eventKind, nil
}
