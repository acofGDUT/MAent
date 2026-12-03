package rtc

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "hotgo/internal/logic/mojing/auth"
	_ "hotgo/internal/logic/mojing/chat"
	_ "hotgo/internal/logic/mojing/device"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/logic/mojinginfra/devicemqtt"
	"hotgo/internal/model/mojingconfig"
	"hotgo/internal/service"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
)

func TestRTCStatusCallbackStoresRoomEvidence(t *testing.T) {
	ctx := context.Background()
	configureRTCTestDB(t, ctx)
	deviceID, _, userID := insertRTCDeviceWithBinding(t, ctx)
	roomID := "OPUSRoom" + strings.ReplaceAll(uuid.NewString(), "-", "")
	taskID := "task_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	insertRTCTestRoom(t, ctx, deviceID, userID, roomID, taskID)
	t.Cleanup(func() { cleanupRTCTestRows(ctx, deviceID, userID) })
	restoreConfig := SetConfigForTest(mojingconfig.Config{VolcRTC: mojingconfig.VolcRTCConfig{
		CallbackSignatureRef: "literal://rtc-callback-secret",
	}})
	defer restoreConfig()

	message := encodeRTCCallbackMessage(t, "conv", g.Map{
		"TaskId":    taskID,
		"UserID":    "user_" + deviceID[:8],
		"RoundID":   7,
		"EventTime": 1720000000123,
		"Stage": g.Map{
			"Code":        3,
			"Description": "answerStart",
		},
	})
	body, err := json.Marshal(g.Map{
		"message":   message,
		"signature": "rtc-callback-secret",
	})
	if err != nil {
		t.Fatalf("marshal callback: %v", err)
	}

	result, err := New().HandleCallback(ctx, service.MojingRTCCallbackInput{
		RoomID:      roomID,
		ContentType: "application/json",
		Body:        body,
		TraceID:     "trace-rtc-status-callback",
	})
	if err != nil {
		t.Fatalf("HandleCallback: %v", err)
	}
	if result["event_kind"] != "status" || result["event_name"] != "answerStart" {
		t.Fatalf("callback result = %#v", result)
	}
	row, err := mojingdb.DB().GetOne(ctx, `
		select device_id::text as device_id, room_id, task_id, event_kind, event_name,
		       signature_valid, trace_id, payload->'Stage'->>'Description' as stage
		from backend.device_rtc_callback_events
		where room_id = $1 and deleted = false
		order by received_at desc
		limit 1
	`, roomID)
	if err != nil {
		t.Fatalf("query callback evidence: %v", err)
	}
	if row["device_id"].String() != deviceID || row["task_id"].String() != taskID {
		t.Fatalf("callback room mapping = %#v", row)
	}
	if row["event_kind"].String() != "status" || row["event_name"].String() != "answerStart" || !row["signature_valid"].Bool() {
		t.Fatalf("callback evidence = %#v", row)
	}
	if row["trace_id"].String() != "trace-rtc-status-callback" || row["stage"].String() != "answerStart" {
		t.Fatalf("callback trace/payload = %#v", row)
	}
	roomStatus, err := New().RoomStatus(ctx, roomID)
	if err != nil {
		t.Fatalf("RoomStatus: %v", err)
	}
	if roomStatus["callback_count"] != int64(1) || roomStatus["last_callback_kind"] != "status" {
		t.Fatalf("room callback summary = %#v", roomStatus)
	}
	if roomStatus["last_callback_name"] != "answerStart" || roomStatus["last_callback_trace_id"] != "trace-rtc-status-callback" {
		t.Fatalf("room callback evidence = %#v", roomStatus)
	}
}

func TestRTCSubtitleCallbackStoresDecodedEvidence(t *testing.T) {
	ctx := context.Background()
	configureRTCTestDB(t, ctx)
	deviceID, _, userID := insertRTCDeviceWithBinding(t, ctx)
	roomID := "OPUSRoom" + strings.ReplaceAll(uuid.NewString(), "-", "")
	taskID := "task_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	insertRTCTestRoom(t, ctx, deviceID, userID, roomID, taskID)
	t.Cleanup(func() { cleanupRTCTestRows(ctx, deviceID, userID) })
	restoreConfig := SetConfigForTest(mojingconfig.Config{VolcRTC: mojingconfig.VolcRTCConfig{
		CallbackSignatureRef: "literal://rtc-callback-secret",
	}})
	defer restoreConfig()

	message := encodeRTCCallbackMessage(t, "subv", g.Map{
		"type": "subtitle",
		"data": []g.Map{{
			"text":      "你好魔镜",
			"userId":    "user_" + deviceID[:8],
			"sequence":  4,
			"definite":  true,
			"paragraph": true,
			"roundId":   2,
		}},
	})
	body, err := json.Marshal(g.Map{"message": message, "signature": "rtc-callback-secret"})
	if err != nil {
		t.Fatalf("marshal callback: %v", err)
	}
	result, err := New().HandleCallback(ctx, service.MojingRTCCallbackInput{
		RoomID: roomID, ContentType: "application/json", Body: body, TraceID: "trace-rtc-subtitle-callback",
	})
	if err != nil {
		t.Fatalf("HandleCallback: %v", err)
	}
	if result["event_kind"] != "subtitle" || result["event_name"] != "subtitle" {
		t.Fatalf("callback result = %#v", result)
	}
	row, err := mojingdb.DB().GetOne(ctx, `
		select event_kind, event_name, payload->'data'->0->>'text' as text,
		       payload->'data'->0->>'userId' as speaker, trace_id
		from backend.device_rtc_callback_events
		where room_id = $1 and event_kind = 'subtitle' and deleted = false
		order by received_at desc
		limit 1
	`, roomID)
	if err != nil {
		t.Fatalf("query subtitle evidence: %v", err)
	}
	if row["text"].String() != "你好魔镜" || row["speaker"].String() != "user_"+deviceID[:8] {
		t.Fatalf("subtitle evidence = %#v", row)
	}
	if row["trace_id"].String() != "trace-rtc-subtitle-callback" {
		t.Fatalf("subtitle trace = %#v", row)
	}
}

func TestRTCFunctionCallingCallbackStoresRoomEvidence(t *testing.T) {
	ctx := context.Background()
	configureRTCTestDB(t, ctx)
	deviceID, _, userID := insertRTCDeviceWithBinding(t, ctx)
	roomID := "OPUSRoom" + strings.ReplaceAll(uuid.NewString(), "-", "")
	taskID := "task_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	insertRTCTestRoom(t, ctx, deviceID, userID, roomID, taskID)
	t.Cleanup(func() { cleanupRTCTestRows(ctx, deviceID, userID) })
	restoreConfig := SetConfigForTest(mojingconfig.Config{VolcRTC: mojingconfig.VolcRTCConfig{
		CallbackSignatureRef: "literal://rtc-callback-secret",
	}})
	defer restoreConfig()

	body, err := json.Marshal(g.Map{
		"Message":   `[{"id":"call-1","type":"function","function":{"name":"control_device","arguments":"{\"command\":\"volume_up\"}"}}]`,
		"Signature": "rtc-callback-secret",
		"Type":      "tool_calls",
		"RoomID":    roomID,
		"TaskID":    taskID,
		"TaskType":  "voiceChat",
	})
	if err != nil {
		t.Fatalf("marshal callback: %v", err)
	}
	result, err := New().HandleCallback(ctx, service.MojingRTCCallbackInput{
		RoomID: roomID, Kind: "function_call", ContentType: "application/json", Body: body, TraceID: "trace-rtc-fc-callback",
	})
	if err != nil {
		t.Fatalf("HandleCallback: %v", err)
	}
	if result["event_kind"] != "function_call" || result["event_name"] != "tool_calls" {
		t.Fatalf("callback result = %#v", result)
	}
	row, err := mojingdb.DB().GetOne(ctx, `
		select event_kind, event_name, payload->>'Type' as type,
		       payload->'message_payload'->0->'function'->>'name' as function_name,
		       jsonb_exists(payload, 'Signature') as has_signature, trace_id
		from backend.device_rtc_callback_events
		where room_id = $1 and event_kind = 'function_call' and deleted = false
		order by received_at desc
		limit 1
	`, roomID)
	if err != nil {
		t.Fatalf("query function calling evidence: %v", err)
	}
	if row["type"].String() != "tool_calls" || row["function_name"].String() != "control_device" {
		t.Fatalf("function calling evidence = %#v", row)
	}
	if row["has_signature"].Bool() || row["trace_id"].String() != "trace-rtc-fc-callback" {
		t.Fatalf("function calling secret/trace = %#v", row)
	}
}

func TestRTCCallbackRetryIsIdempotent(t *testing.T) {
	ctx := context.Background()
	configureRTCTestDB(t, ctx)
	deviceID, _, userID := insertRTCDeviceWithBinding(t, ctx)
	roomID := "OPUSRoom" + strings.ReplaceAll(uuid.NewString(), "-", "")
	taskID := "task_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	insertRTCTestRoom(t, ctx, deviceID, userID, roomID, taskID)
	t.Cleanup(func() { cleanupRTCTestRows(ctx, deviceID, userID) })
	restoreConfig := SetConfigForTest(mojingconfig.Config{VolcRTC: mojingconfig.VolcRTCConfig{
		CallbackSignatureRef: "literal://rtc-callback-secret",
	}})
	defer restoreConfig()

	message := encodeRTCCallbackMessage(t, "conv", g.Map{
		"TaskId": taskID,
		"Stage":  g.Map{"Code": 2, "Description": "llmOutput"},
	})
	body, err := json.Marshal(g.Map{"message": message, "signature": "rtc-callback-secret"})
	if err != nil {
		t.Fatalf("marshal callback: %v", err)
	}
	input := service.MojingRTCCallbackInput{RoomID: roomID, ContentType: "application/json", Body: body, TraceID: "trace-rtc-retry"}
	for attempt := 1; attempt <= 2; attempt++ {
		result, err := New().HandleCallback(ctx, input)
		if err != nil {
			t.Fatalf("HandleCallback attempt %d: %v", attempt, err)
		}
		if result["status"] != "accepted" {
			t.Fatalf("callback attempt %d result = %#v", attempt, result)
		}
	}
	count, err := mojingdb.DB().GetCount(ctx, `
		select count(*) from backend.device_rtc_callback_events
		where room_id = $1 and event_kind = 'status' and deleted = false
	`, roomID)
	if err != nil {
		t.Fatalf("count callback evidence: %v", err)
	}
	if count != 1 {
		t.Fatalf("callback evidence count = %d, want 1", count)
	}
}

func TestRTCCallbackRejectsInvalidSignatureWithoutEvidence(t *testing.T) {
	ctx := context.Background()
	configureRTCTestDB(t, ctx)
	deviceID, _, userID := insertRTCDeviceWithBinding(t, ctx)
	roomID := "OPUSRoom" + strings.ReplaceAll(uuid.NewString(), "-", "")
	taskID := "task_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	insertRTCTestRoom(t, ctx, deviceID, userID, roomID, taskID)
	t.Cleanup(func() { cleanupRTCTestRows(ctx, deviceID, userID) })
	restoreConfig := SetConfigForTest(mojingconfig.Config{VolcRTC: mojingconfig.VolcRTCConfig{
		CallbackSignatureRef: "literal://rtc-callback-secret",
	}})
	defer restoreConfig()

	message := encodeRTCCallbackMessage(t, "conv", g.Map{
		"TaskId": taskID,
		"Stage":  g.Map{"Code": 1, "Description": "listening"},
	})
	body, err := json.Marshal(g.Map{"message": message, "signature": "wrong-secret"})
	if err != nil {
		t.Fatalf("marshal callback: %v", err)
	}
	_, err = New().HandleCallback(ctx, service.MojingRTCCallbackInput{RoomID: roomID, ContentType: "application/json", Body: body})
	if err == nil || !strings.Contains(err.Error(), "VOLC_RTC_CALLBACK_SIGNATURE_INVALID") {
		t.Fatalf("HandleCallback error = %v", err)
	}
	count, err := mojingdb.DB().GetCount(ctx, `
		select count(*) from backend.device_rtc_callback_events
		where room_id = $1 and deleted = false
	`, roomID)
	if err != nil {
		t.Fatalf("count callback evidence: %v", err)
	}
	if count != 0 {
		t.Fatalf("invalid callback evidence count = %d, want 0", count)
	}
}

type fakeStartVoiceProvider struct {
	payload  g.Map
	callback func(g.Map) error
	calls    int
}

type fakeStopVoiceProvider struct{ payload g.Map }

func (p *fakeStopVoiceProvider) StopVoiceChat(_ context.Context, payload g.Map) (g.Map, error) {
	p.payload = payload
	return g.Map{"Result": "ok", "request_id": "fake-stop-voice"}, nil
}

func TestFinalizeLeaveRoomStopsCloudRoomAndClosesMapping(t *testing.T) {
	ctx := context.Background()
	configureRTCTestDB(t, ctx)
	deviceID, _, userID := insertRTCDeviceWithBinding(t, ctx)
	commandID := "cmd-leave-" + deviceID[:8]
	roomID := "room-leave-" + deviceID[:8]
	taskID := "task-leave-" + deviceID[:8]
	t.Cleanup(func() { cleanupRTCTestRows(ctx, deviceID, userID) })
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.device_rtc_rooms
		  (id,device_id,user_id,room_id,task_id,rtc_user_id,bot_user_id,room_status,start_status)
		values ($1,$2,$3,$4,$5,'rtc-user','rtc-bot','closing','started')
	`, uuid.NewString(), deviceID, userID, roomID, taskID)
	if err == nil {
		_, err = mojingdb.DB().Exec(ctx, `
			insert into backend.device_commands
			  (id,command_id,device_id,user_id,source,command_name,request_params,response_payload,status)
			values ($1,$2,$3,$4,'test','leaveRoom',$5::jsonb,'{}'::jsonb,'ack_success')
		`, uuid.NewString(), commandID, deviceID, userID, `{"room_id":"`+roomID+`","reason":"test"}`)
	}
	if err != nil {
		t.Fatalf("insert leave room fixtures: %v", err)
	}
	restoreConfig := SetConfigForTest(mojingconfig.Config{VolcRTC: mojingconfig.VolcRTCConfig{AppID: "rtc-app-test"}})
	defer restoreConfig()
	provider := &fakeStopVoiceProvider{}
	restoreProvider := SetStopVoiceChatProviderForTest(provider)
	defer restoreProvider()
	if err := New().FinalizeLeaveRoom(ctx, commandID, "ack_success"); err != nil {
		t.Fatalf("FinalizeLeaveRoom: %v", err)
	}
	room, _ := mojingdb.DB().GetOne(ctx, `select room_status,ended_at from backend.device_rtc_rooms where room_id=$1`, roomID)
	if room["room_status"].String() != "closed" || room["ended_at"].IsNil() {
		t.Fatalf("room=%#v", room)
	}
	if provider.payload["RoomId"] != roomID || provider.payload["TaskId"] != taskID {
		t.Fatalf("stop payload=%#v", provider.payload)
	}
}

func TestCloseDeviceRoomsStopsEveryActiveRoom(t *testing.T) {
	ctx := context.Background()
	configureRTCTestDB(t, ctx)
	deviceID, _, userID := insertRTCDeviceWithBinding(t, ctx)
	roomID := "room-unbind-" + deviceID[:8]
	taskID := "task-unbind-" + deviceID[:8]
	t.Cleanup(func() { cleanupRTCTestRows(ctx, deviceID, userID) })
	insertRTCTestRoom(t, ctx, deviceID, userID, roomID, taskID)
	restoreConfig := SetConfigForTest(mojingconfig.Config{VolcRTC: mojingconfig.VolcRTCConfig{AppID: "rtc-app-test"}})
	defer restoreConfig()
	provider := &fakeStopVoiceProvider{}
	restoreProvider := SetStopVoiceChatProviderForTest(provider)
	defer restoreProvider()

	result, err := New().CloseDeviceRooms(ctx, deviceID, "device_unbound", "trace-unbind")
	if err != nil {
		t.Fatalf("CloseDeviceRooms: %v", err)
	}
	if result["closed_count"] != 1 || result["failed_count"] != 0 {
		t.Fatalf("result = %#v", result)
	}
	room, err := mojingdb.DB().GetOne(ctx, `
		select room_status,ended_at,token_expires_at<=now() as token_expired,
		       start_response->>'close_reason' as close_reason
		from backend.device_rtc_rooms where room_id=$1
	`, roomID)
	if err != nil {
		t.Fatalf("query room: %v", err)
	}
	if room["room_status"].String() != "closed" || room["ended_at"].IsNil() || !room["token_expired"].Bool() {
		t.Fatalf("room = %#v", room)
	}
	if room["close_reason"].String() != "device_unbound" || provider.payload["RoomId"] != roomID {
		t.Fatalf("close evidence=%#v provider=%#v", room, provider.payload)
	}
}

func (p *fakeStartVoiceProvider) StartVoiceChat(_ context.Context, payload g.Map) (g.Map, error) {
	p.calls++
	p.payload = payload
	if p.callback != nil {
		if err := p.callback(payload); err != nil {
			return nil, err
		}
	}
	return g.Map{"request_id": "fake-start-voice"}, nil
}

func TestRTCRoomMappingExistsBeforeStartVoiceChatCanCallback(t *testing.T) {
	ctx := context.Background()
	configureRTCTestDB(t, ctx)
	deviceID, _, userID := insertRTCDeviceWithBinding(t, ctx)
	issued, err := service.MojingDevice().IssueDeviceToken(ctx, deviceID)
	if err != nil {
		t.Fatalf("IssueDeviceToken: %v", err)
	}
	token := g.NewVar(issued["device_token"]).String()
	t.Cleanup(func() { cleanupRTCTestRows(ctx, deviceID, userID) })
	restoreConfig := SetConfigForTest(mojingconfig.Config{
		VolcRTC: mojingconfig.VolcRTCConfig{
			AppID: "6954f49874637e01797f12bd", AppKeyRef: "literal://rtc-app-key-for-test",
			CallbackBaseURL:      "https://public.example.com/app-api/volc/callback",
			CallbackSignatureRef: "literal://rtc-callback-secret",
		},
		Public: mojingconfig.PublicConfig{BaseURL: "https://public.example.com", AgentForwardPath: "/app-api/agent/forward/v1/chat/completions"},
	})
	defer restoreConfig()
	provider := &fakeStartVoiceProvider{}
	provider.callback = func(payload g.Map) error {
		roomID := g.NewVar(payload["RoomId"]).String()
		taskID := g.NewVar(payload["TaskId"]).String()
		message := encodeRTCCallbackMessage(t, "conv", g.Map{
			"TaskId": taskID,
			"Stage":  g.Map{"Code": 0, "Description": "taskStart"},
		})
		body, marshalErr := json.Marshal(g.Map{"message": message, "signature": "rtc-callback-secret"})
		if marshalErr != nil {
			return marshalErr
		}
		_, callbackErr := New().HandleCallback(ctx, service.MojingRTCCallbackInput{
			RoomID: roomID, ContentType: "application/json", Body: body, TraceID: "trace-rtc-start-callback",
		})
		return callbackErr
	}
	restoreProvider := SetStartVoiceChatProviderForTest(provider)
	defer restoreProvider()

	credential, err := New().GetCredential(ctx, g.Map{"device_id": deviceID}, service.MojingRequestContext{
		Authorization: "Bearer " + token,
		TraceID:       "trace-rtc-start-race",
	})
	if err != nil {
		t.Fatalf("GetCredential: %v", err)
	}
	roomID := g.NewVar(credential["room_id"]).String()
	count, err := mojingdb.DB().GetCount(ctx, `
		select count(*) from backend.device_rtc_callback_events
		where room_id = $1 and event_name = 'taskStart' and deleted = false
	`, roomID)
	if err != nil {
		t.Fatalf("count callback evidence: %v", err)
	}
	if count != 1 {
		t.Fatalf("taskStart callback evidence count = %d, want 1", count)
	}
}

func TestRTCCredentialRequiresDeviceTokenStoresRoomAndStartsVoiceChat(t *testing.T) {
	ctx := context.Background()
	configureRTCTestDB(t, ctx)
	deviceID, deviceCode, userID := insertRTCDeviceWithBinding(t, ctx)
	issued, err := service.MojingDevice().IssueDeviceToken(ctx, deviceID)
	if err != nil {
		t.Fatalf("IssueDeviceToken: %v", err)
	}
	token := g.NewVar(issued["device_token"]).String()
	provider := &fakeStartVoiceProvider{}
	restoreProvider := SetStartVoiceChatProviderForTest(provider)
	defer restoreProvider()
	restoreConfig := SetConfigForTest(mojingconfig.Config{
		VolcRTC: mojingconfig.VolcRTCConfig{
			Enabled:               true,
			AppID:                 "6954f49874637e01797f12bd",
			AppKeyRef:             "literal://rtc-app-key-for-test",
			AccessKeyRef:          "literal://volc-ak",
			SecretKeyRef:          "literal://volc-sk",
			APIHost:               "rtc.volcengineapi.com",
			APIVersion:            "2024-12-01",
			UseLicense:            true,
			ASRAppID:              "asr-app",
			ASRCluster:            "volcengine_streaming_common",
			TTSAppID:              "tts-app",
			LLMMode:               "custom",
			AgentBackendURL:       "http://agent.local",
			AgentForwardPublicURL: "https://rtc-gateway.example.com/app-api/agent/forward/v1/chat/completions",
			CallbackBaseURL:       "https://public.example.com/app-api/volc/callback",
			CallbackSignatureRef:  "literal://rtc-callback-secret",
		},
		Public: mojingconfig.PublicConfig{
			BaseURL:          "https://public.example.com",
			AgentForwardPath: "/app-api/agent/forward/v1/chat/completions",
		},
	})
	defer restoreConfig()
	t.Cleanup(func() { cleanupRTCTestRows(ctx, deviceID, userID) })

	if _, err := New().GetCredential(ctx, g.Map{"device_id": deviceID}, service.MojingRequestContext{}); err == nil {
		t.Fatalf("GetCredential without device token error = nil, want error")
	}
	credential, err := New().GetCredential(ctx, g.Map{"device_id": deviceID, "audio_codec": "OPUS"}, service.MojingRequestContext{
		Authorization: "Bearer " + token,
		TraceID:       "trace-rtc-credential",
	})
	if err != nil {
		t.Fatalf("GetCredential: %v", err)
	}
	if credential["app_id"] != "6954f49874637e01797f12bd" || credential["room_id"] == "" || credential["task_id"] == "" {
		t.Fatalf("credential missing ids: %#v", credential)
	}
	if !strings.HasPrefix(g.NewVar(credential["token"]).String(), "0016954f49874637e01797f12bd") {
		t.Fatalf("token prefix invalid: %q", g.NewVar(credential["token"]).String()[:12])
	}
	if provider.payload == nil {
		t.Fatalf("StartVoiceChat provider was not called")
	}
	if provider.payload["AppId"] != "6954f49874637e01797f12bd" || provider.payload["RoomId"] != credential["room_id"] || provider.payload["TaskId"] != credential["task_id"] {
		t.Fatalf("StartVoiceChat ids = %#v", provider.payload)
	}
	agentConfig := g.NewVar(provider.payload["AgentConfig"]).Map()
	if agentConfig["UseLicense"] != true {
		t.Fatalf("AgentConfig.UseLicense = %#v", agentConfig["UseLicense"])
	}
	if agentConfig["ServerMessageSignatureForRTS"] != "rtc-callback-secret" {
		t.Fatalf("AgentConfig.ServerMessageSignatureForRTS = %#v", agentConfig["ServerMessageSignatureForRTS"])
	}
	config := g.NewVar(provider.payload["Config"]).Map()
	llm := g.NewVar(config["LLMConfig"]).Map()
	if llm["Url"] != "https://rtc-gateway.example.com/app-api/agent/forward/v1/chat/completions" {
		t.Fatalf("LLMConfig.Url = %#v", llm["Url"])
	}
	if !strings.Contains(g.NewVar(llm["Custom"]).String(), deviceID) || !strings.Contains(g.NewVar(llm["Custom"]).String(), userID) {
		t.Fatalf("LLMConfig.Custom = %#v", llm["Custom"])
	}
	subtitle := g.NewVar(config["SubtitleConfig"]).Map()
	if subtitle["ServerMessageUrl"] != "https://public.example.com/app-api/volc/callback/"+g.NewVar(credential["room_id"]).String() {
		t.Fatalf("SubtitleConfig.ServerMessageUrl = %#v", subtitle["ServerMessageUrl"])
	}
	if subtitle["ServerMessageSignature"] != "rtc-callback-secret" {
		t.Fatalf("SubtitleConfig.ServerMessageSignature = %#v", subtitle["ServerMessageSignature"])
	}
	fc := g.NewVar(config["FunctionCallingConfig"]).Map()
	if fc["ServerMessageUrl"] != "https://public.example.com/app-api/volc/callback/"+g.NewVar(credential["room_id"]).String()+"/fc" {
		t.Fatalf("FunctionCallingConfig.ServerMessageUrl = %#v", fc["ServerMessageUrl"])
	}
	if fc["ServerMessageSignature"] != "rtc-callback-secret" {
		t.Fatalf("FunctionCallingConfig.ServerMessageSignature = %#v", fc["ServerMessageSignature"])
	}
	row, err := mojingdb.DB().GetOne(ctx, `
		select device_id::text as device_id, user_id::text as user_id, room_id, task_id, rtc_user_id, bot_user_id, start_status
		from backend.device_rtc_rooms
		where room_id = $1 and deleted = false
	`, credential["room_id"])
	if err != nil {
		t.Fatalf("query rtc room: %v", err)
	}
	if row["device_id"].String() != deviceID || row["user_id"].String() != userID || row["start_status"].String() != "started" {
		t.Fatalf("rtc room row = %#v", row)
	}
	if row["room_id"].String() == "" || row["task_id"].String() == "" || row["rtc_user_id"].String() == "" || row["bot_user_id"].String() == "" {
		t.Fatalf("rtc room ids missing: %#v", row)
	}
	_ = deviceCode
}

func TestRTCCredentialIsPermanentAndNextSessionUsesNewRoom(t *testing.T) {
	ctx := context.Background()
	configureRTCTestDB(t, ctx)
	deviceID, _, userID := insertRTCDeviceWithBinding(t, ctx)
	issued, err := service.MojingDevice().IssueDeviceToken(ctx, deviceID)
	if err != nil {
		t.Fatalf("IssueDeviceToken: %v", err)
	}
	deviceToken := g.NewVar(issued["device_token"]).String()
	startProvider := &fakeStartVoiceProvider{}
	restoreStartProvider := SetStartVoiceChatProviderForTest(startProvider)
	defer restoreStartProvider()
	stopProvider := &fakeStopVoiceProvider{}
	restoreStopProvider := SetStopVoiceChatProviderForTest(stopProvider)
	defer restoreStopProvider()
	restoreConfig := SetConfigForTest(mojingconfig.Config{VolcRTC: mojingconfig.VolcRTCConfig{
		AppID:        "6954f49874637e01797f12bd",
		AppKeyRef:    "literal://rtc-app-key-for-test",
		AccessKeyRef: "literal://volc-ak",
		SecretKeyRef: "literal://volc-sk",
	}})
	defer restoreConfig()
	t.Cleanup(func() { cleanupRTCTestRows(ctx, deviceID, userID) })

	getCredential := func(traceID string) g.Map {
		t.Helper()
		credential, getErr := New().GetCredential(ctx, g.Map{
			"device_id": deviceID, "audio_codec": "G711A",
		}, service.MojingRequestContext{Authorization: "Bearer " + deviceToken, TraceID: traceID})
		if getErr != nil {
			t.Fatalf("GetCredential: %v", getErr)
		}
		return credential
	}

	first := getCredential("trace-permanent-first")
	firstRoomID := g.NewVar(first["room_id"]).String()
	if !strings.HasPrefix(firstRoomID, "G711ARoom") {
		t.Fatalf("room_id = %q, want G711ARoom prefix", firstRoomID)
	}
	if _, ok := first["expires_at"]; ok {
		t.Fatalf("credential unexpectedly contains expires_at: %#v", first)
	}
	if _, ok := first["expires_in_seconds"]; ok {
		t.Fatalf("credential unexpectedly contains expires_in_seconds: %#v", first)
	}
	if _, ok := first["token_refresh_in_seconds"]; ok {
		t.Fatalf("credential unexpectedly contains token_refresh_in_seconds: %#v", first)
	}
	if expiresAt := decodeRTCTokenExpireAt(t, g.NewVar(first["token"]).String(), "6954f49874637e01797f12bd"); expiresAt != 0 {
		t.Fatalf("token expire_at = %d, want 0 for permanent token", expiresAt)
	}
	room, err := mojingdb.DB().GetOne(ctx, `select token_expires_at from backend.device_rtc_rooms where room_id=$1`, firstRoomID)
	if err != nil {
		t.Fatalf("query first room: %v", err)
	}
	if !room["token_expires_at"].IsNil() {
		t.Fatalf("token_expires_at = %v, want null", room["token_expires_at"])
	}
	recovered, err := New().GetCredential(ctx, g.Map{
		"device_id": deviceID, "audio_codec": "G711A",
	}, service.MojingRequestContext{Authorization: "Bearer " + deviceToken, TraceID: "trace-after-device-restart"})
	if err != nil {
		t.Fatalf("GetCredential after device restart: %v", err)
	}
	if recovered["room_id"] != first["room_id"] || recovered["task_id"] != first["task_id"] || recovered["rtc_user_id"] != first["rtc_user_id"] {
		t.Fatalf("recovered credential changed active session: first=%#v recovered=%#v", first, recovered)
	}
	if g.NewVar(recovered["token"]).String() == "" {
		t.Fatalf("recovered credential token is empty: %#v", recovered)
	}
	if expiresAt := decodeRTCTokenExpireAt(t, g.NewVar(recovered["token"]).String(), "6954f49874637e01797f12bd"); expiresAt != 0 {
		t.Fatalf("recovered token expire_at = %d, want 0", expiresAt)
	}
	if recovered["session_reused"] != true {
		t.Fatalf("session_reused = %#v, want true", recovered["session_reused"])
	}
	if startProvider.calls != 1 {
		t.Fatalf("StartVoiceChat calls = %d, want 1 across restart recovery", startProvider.calls)
	}

	leaveCommandID := "cmd-leave-permanent-" + deviceID[:8]
	if _, err := service.MojingDevice().CreateInternalCommand(ctx, service.MojingDeviceCommandInput{
		CommandID: leaveCommandID,
		DeviceID:  deviceID,
		UserID:    userID,
		Source:    "system",
		Command:   "leaveRoom",
		Data:      g.Map{"room_id": firstRoomID, "reason": "test_next_session"},
		MarkSent:  true,
	}); err != nil {
		t.Fatalf("CreateInternalCommand leaveRoom: %v", err)
	}
	if err := New().FinalizeLeaveRoom(ctx, leaveCommandID, "ack_success"); err != nil {
		t.Fatalf("FinalizeLeaveRoom: %v", err)
	}

	second := getCredential("trace-permanent-second")
	secondRoomID := g.NewVar(second["room_id"]).String()
	if secondRoomID == firstRoomID {
		t.Fatalf("second room_id = first room_id = %q, want a new room session", secondRoomID)
	}
	if g.NewVar(second["task_id"]).String() == g.NewVar(first["task_id"]).String() {
		t.Fatalf("second task_id reused first task_id: %#v", second)
	}
}

func TestRTCCredentialRetiresLegacyFiniteTokenRoom(t *testing.T) {
	ctx := context.Background()
	configureRTCTestDB(t, ctx)
	deviceID, _, userID := insertRTCDeviceWithBinding(t, ctx)
	issued, err := service.MojingDevice().IssueDeviceToken(ctx, deviceID)
	if err != nil {
		t.Fatalf("IssueDeviceToken: %v", err)
	}
	deviceToken := g.NewVar(issued["device_token"]).String()
	restoreProvider := SetStartVoiceChatProviderForTest(&fakeStartVoiceProvider{})
	defer restoreProvider()
	restoreConfig := SetConfigForTest(mojingconfig.Config{VolcRTC: mojingconfig.VolcRTCConfig{
		AppID: "6954f49874637e01797f12bd", AppKeyRef: "literal://rtc-app-key-for-test",
	}})
	defer restoreConfig()
	t.Cleanup(func() { cleanupRTCTestRows(ctx, deviceID, userID) })

	legacyRoomID := "G711ARoomLegacy" + deviceID[:8]
	_, err = mojingdb.DB().Exec(ctx, `
		insert into backend.device_rtc_rooms
		  (id,device_id,user_id,room_id,task_id,rtc_user_id,bot_user_id,room_status,start_status,token_expires_at)
		values ($1,$2,$3,$4,$5,'rtc-user','rtc-bot','active','started',now()-interval '1 minute')
	`, uuid.NewString(), deviceID, userID, legacyRoomID, "task_legacy_"+deviceID[:8])
	if err != nil {
		t.Fatalf("insert legacy room: %v", err)
	}

	credential, err := New().GetCredential(ctx, g.Map{"device_id": deviceID, "audio_codec": "G711A"}, service.MojingRequestContext{
		Authorization: "Bearer " + deviceToken,
	})
	if err != nil {
		t.Fatalf("GetCredential after legacy room: %v", err)
	}
	if g.NewVar(credential["room_id"]).String() == legacyRoomID {
		t.Fatalf("new credential reused legacy room: %#v", credential)
	}
	legacy, err := mojingdb.DB().GetOne(ctx, `
		select room_status,last_error_code from backend.device_rtc_rooms where room_id=$1
	`, legacyRoomID)
	if err != nil {
		t.Fatalf("query legacy room: %v", err)
	}
	if legacy["room_status"].String() != "closed" || legacy["last_error_code"].String() != "RTC_LEGACY_TOKEN_SESSION_RETIRED" {
		t.Fatalf("legacy room not retired: %#v", legacy)
	}
}

func TestRTCCredentialRecreatesActiveSessionWhenRecoveryReportsTaskUnavailable(t *testing.T) {
	ctx := context.Background()
	configureRTCTestDB(t, ctx)
	deviceID, _, userID := insertRTCDeviceWithBinding(t, ctx)
	issued, err := service.MojingDevice().IssueDeviceToken(ctx, deviceID)
	if err != nil {
		t.Fatalf("IssueDeviceToken: %v", err)
	}
	deviceToken := g.NewVar(issued["device_token"]).String()
	startProvider := &fakeStartVoiceProvider{}
	restoreStartProvider := SetStartVoiceChatProviderForTest(startProvider)
	defer restoreStartProvider()
	stopProvider := &fakeStopVoiceProvider{}
	restoreStopProvider := SetStopVoiceChatProviderForTest(stopProvider)
	defer restoreStopProvider()
	restoreConfig := SetConfigForTest(mojingconfig.Config{VolcRTC: mojingconfig.VolcRTCConfig{
		AppID: "6954f49874637e01797f12bd", AppKeyRef: "literal://rtc-app-key-for-test",
	}})
	defer restoreConfig()
	t.Cleanup(func() { cleanupRTCTestRows(ctx, deviceID, userID) })

	first, err := New().GetCredential(ctx, g.Map{"device_id": deviceID, "audio_codec": "G711A"}, service.MojingRequestContext{
		Authorization: "Bearer " + deviceToken,
	})
	if err != nil {
		t.Fatalf("first GetCredential: %v", err)
	}
	recreated, err := New().GetCredential(ctx, g.Map{
		"device_id": deviceID, "audio_codec": "G711A", "recreate_session": true, "room_id": first["room_id"],
	}, service.MojingRequestContext{Authorization: "Bearer " + deviceToken})
	if err != nil {
		t.Fatalf("recreate GetCredential: %v", err)
	}
	if recreated["room_id"] == first["room_id"] || recreated["task_id"] == first["task_id"] {
		t.Fatalf("recreated session reused stale ids: first=%#v recreated=%#v", first, recreated)
	}
	if recreated["session_reused"] != false || recreated["session_recreated"] != true {
		t.Fatalf("recreated flags = reused:%#v recreated:%#v", recreated["session_reused"], recreated["session_recreated"])
	}
	if startProvider.calls != 2 {
		t.Fatalf("StartVoiceChat calls = %d, want 2", startProvider.calls)
	}
	if stopProvider.payload["RoomId"] != first["room_id"] || stopProvider.payload["TaskId"] != first["task_id"] {
		t.Fatalf("StopVoiceChat payload = %#v, want first room/task", stopProvider.payload)
	}
	retried, err := New().GetCredential(ctx, g.Map{
		"device_id": deviceID, "audio_codec": "G711A", "recreate_session": true, "room_id": first["room_id"],
	}, service.MojingRequestContext{Authorization: "Bearer " + deviceToken})
	if err != nil {
		t.Fatalf("retry recreate GetCredential: %v", err)
	}
	if retried["room_id"] != recreated["room_id"] || retried["task_id"] != recreated["task_id"] || retried["session_reused"] != true {
		t.Fatalf("retry recreate did not reuse replacement: recreated=%#v retried=%#v", recreated, retried)
	}
	if startProvider.calls != 2 {
		t.Fatalf("StartVoiceChat calls after retry = %d, want 2", startProvider.calls)
	}
	rooms, err := mojingdb.DB().GetAll(ctx, `
		select room_id,room_status,last_error_code from backend.device_rtc_rooms
		where device_id=$1 and deleted=false order by created_at asc
	`, deviceID)
	if err != nil {
		t.Fatalf("query recreated rooms: %v", err)
	}
	if len(rooms) != 2 || rooms[0]["room_status"].String() != "replaced" || rooms[1]["room_status"].String() != "active" {
		t.Fatalf("recreated room states = %#v", rooms)
	}
	if rooms[0]["last_error_code"].String() != "RTC_SESSION_RECREATE_REQUESTED" {
		t.Fatalf("replaced room error code = %q", rooms[0]["last_error_code"].String())
	}
}

func TestRTCCredentialOptionalDurationSchedulesLeave(t *testing.T) {
	ctx := context.Background()
	configureRTCTestDB(t, ctx)
	deviceID, _, userID := insertRTCDeviceWithBinding(t, ctx)
	issued, err := service.MojingDevice().IssueDeviceToken(ctx, deviceID)
	if err != nil {
		t.Fatalf("IssueDeviceToken: %v", err)
	}
	deviceToken := g.NewVar(issued["device_token"]).String()
	restoreProvider := SetStartVoiceChatProviderForTest(&fakeStartVoiceProvider{})
	defer restoreProvider()
	restoreConfig := SetConfigForTest(mojingconfig.Config{VolcRTC: mojingconfig.VolcRTCConfig{
		AppID: "6954f49874637e01797f12bd", AppKeyRef: "literal://rtc-app-key-for-test", MaxRoomDurationSeconds: 600,
	}})
	defer restoreConfig()
	t.Cleanup(func() { cleanupRTCTestRows(ctx, deviceID, userID) })

	credential, err := New().GetCredential(ctx, g.Map{"device_id": deviceID}, service.MojingRequestContext{
		Authorization: "Bearer " + deviceToken,
	})
	if err != nil {
		t.Fatalf("GetCredential: %v", err)
	}
	if credential["max_room_duration_seconds"] != 600 || g.NewVar(credential["auto_leave_at"]).String() == "" {
		t.Fatalf("duration fields = %#v", credential)
	}
	room, err := mojingdb.DB().GetOne(ctx, `
		select auto_leave_at between now()+interval '9 minutes' and now()+interval '11 minutes' as scheduled
		from backend.device_rtc_rooms where room_id=$1
	`, credential["room_id"])
	if err != nil {
		t.Fatalf("query scheduled room: %v", err)
	}
	if !room["scheduled"].Bool() {
		t.Fatalf("auto_leave_at not scheduled for ten minutes: %#v", room)
	}
}

func TestExpireDueRoomsPublishesLeaveRoom(t *testing.T) {
	ctx := context.Background()
	configureRTCTestDB(t, ctx)
	deviceID, _, userID := insertRTCDeviceWithBinding(t, ctx)
	t.Cleanup(func() { cleanupRTCTestRows(ctx, deviceID, userID) })
	recorder := &recordingRTCPublisher{}
	restorePublisher := devicemqtt.SetPublisherForTest(recorder)
	defer restorePublisher()

	roomID := "G711ARoom" + strings.ReplaceAll(uuid.NewString(), "-", "")
	taskID := "task_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.device_rtc_rooms
		  (id,device_id,user_id,room_id,task_id,rtc_user_id,bot_user_id,room_status,start_status,auto_leave_at)
		values ($1,$2,$3,$4,$5,'rtc-user','rtc-bot','active','started',now()-interval '1 second')
	`, uuid.NewString(), deviceID, userID, roomID, taskID)
	if err != nil {
		t.Fatalf("insert due room: %v", err)
	}

	count, err := New().ExpireDueRooms(ctx, 100)
	if err != nil {
		t.Fatalf("ExpireDueRooms: %v", err)
	}
	if count != 1 || len(recorder.messages) != 1 {
		t.Fatalf("count/messages = %d/%d, want 1/1", count, len(recorder.messages))
	}
	payload := g.NewVar(recorder.messages[0].Payload).Map()
	if payload["cmd"] != "leaveRoom" {
		t.Fatalf("payload cmd = %#v, want leaveRoom", payload["cmd"])
	}
	data := g.NewVar(payload["data"]).Map()
	if data["room_id"] != roomID || data["reason"] != "room_duration_reached" {
		t.Fatalf("leaveRoom data = %#v", data)
	}
	room, err := mojingdb.DB().GetOne(ctx, `select room_status from backend.device_rtc_rooms where room_id=$1`, roomID)
	if err != nil {
		t.Fatalf("query due room: %v", err)
	}
	if room["room_status"].String() != "closing" {
		t.Fatalf("room_status = %q, want closing", room["room_status"].String())
	}
	count, err = New().ExpireDueRooms(ctx, 100)
	if err != nil || count != 0 || len(recorder.messages) != 1 {
		t.Fatalf("second sweep count/messages/err = %d/%d/%v, want 0/1/nil", count, len(recorder.messages), err)
	}
}

func decodeRTCTokenExpireAt(t *testing.T, token, appID string) int32 {
	t.Helper()
	prefix := "001" + appID
	if !strings.HasPrefix(token, prefix) {
		t.Fatalf("token prefix invalid: %q", token)
	}
	content, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(token, prefix))
	if err != nil {
		t.Fatalf("decode token: %v", err)
	}
	if len(content) < 2 {
		t.Fatalf("token content too short: %d", len(content))
	}
	messageLength := int(binary.LittleEndian.Uint16(content[:2]))
	if messageLength < 12 || len(content) < 2+messageLength {
		t.Fatalf("token message length = %d, content=%d", messageLength, len(content))
	}
	message := content[2 : 2+messageLength]
	return int32(binary.LittleEndian.Uint32(message[8:12]))
}

func TestRTCAgentForwardStreamsAgentBackend(t *testing.T) {
	ctx := context.Background()
	var forwarded map[string]interface{}
	agent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Fatalf("agent path = %s", r.URL.Path)
		}
		if r.Header.Get("X-Trace-Id") != "trace-agent-forward" {
			t.Fatalf("trace header = %q", r.Header.Get("X-Trace-Id"))
		}
		if err := json.NewDecoder(r.Body).Decode(&forwarded); err != nil {
			t.Fatalf("decode forwarded body: %v", err)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"hello\"}}]}\n\n"))
		_, _ = w.Write([]byte("data: [DONE]\n\n"))
	}))
	defer agent.Close()
	restoreConfig := SetConfigForTest(mojingconfig.Config{VolcRTC: mojingconfig.VolcRTCConfig{AgentBackendURL: agent.URL}})
	defer restoreConfig()

	var chunks []string
	err := New().AgentForward(ctx, []byte(`{"model":"gpt-4","custom":"{\"device_id\":\"dev-1\",\"user_id\":\"user-1\"}"}`), map[string]string{
		"X-Trace-Id": "trace-agent-forward",
	}, func(chunk []byte) error {
		chunks = append(chunks, string(chunk))
		return nil
	})
	if err != nil {
		t.Fatalf("AgentForward: %v", err)
	}
	if forwarded["model"] != "gpt-4" || !strings.Contains(strings.Join(chunks, ""), "hello") {
		t.Fatalf("forwarded=%#v chunks=%#v", forwarded, chunks)
	}
}

func TestRTCAgentForwardCanTargetAgentIngress(t *testing.T) {
	ctx := context.Background()
	var forwarded map[string]interface{}
	agent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/agent/ingress" {
			t.Fatalf("agent path = %s", r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&forwarded); err != nil {
			t.Fatalf("decode forwarded body: %v", err)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"你好\"}}]}\n\n"))
		_, _ = w.Write([]byte("data: [DONE]\n\n"))
	}))
	defer agent.Close()
	restoreConfig := SetConfigForTest(mojingconfig.Config{VolcRTC: mojingconfig.VolcRTCConfig{AgentBackendURL: agent.URL + "/agent/ingress"}})
	defer restoreConfig()

	body := []byte(`{
		"model": "gpt-4",
		"messages": [{"role":"user","content":"打开灯"}],
		"custom": "{\"device_id\":\"dev-1\",\"user_id\":\"user-1\",\"room_id\":\"room-1\"}"
	}`)
	var chunks []string
	err := New().AgentForward(ctx, body, map[string]string{"X-Trace-Id": "trace-agent-ingress"}, func(chunk []byte) error {
		chunks = append(chunks, string(chunk))
		return nil
	})
	if err != nil {
		t.Fatalf("AgentForward: %v", err)
	}
	if forwarded["message_type"] != "user_message" || forwarded["source"] != "device" {
		t.Fatalf("forwarded ingress envelope = %#v", forwarded)
	}
	if forwarded["tenant_key"] != "user-1" || forwarded["user_id"] != "user-1" {
		t.Fatalf("forwarded identity = %#v", forwarded)
	}
	if forwarded["session_id"] != "main:dev-1" || forwarded["session_key"] != "main:dev-1" || forwarded["device_id"] != "dev-1" {
		t.Fatalf("forwarded context = %#v", forwarded)
	}
	if forwarded["upstream_trace_id"] != "trace-agent-ingress" {
		t.Fatalf("forwarded trace = %#v", forwarded)
	}
	delivery := g.NewVar(forwarded["delivery"]).Map()
	if forwarded["message"] != "打开灯" || delivery["format"] != "openai_compatible" || !strings.Contains(strings.Join(chunks, ""), "你好") {
		t.Fatalf("forwarded=%#v chunks=%#v", forwarded, chunks)
	}
}

func TestOpenAIToAgentIngressUsesMainDeviceSession(t *testing.T) {
	body := []byte(`{
		"model": "gpt-4",
		"messages": [{"role":"user","content":"打开灯"}],
		"custom": "{\"device_id\":\"dev-1\",\"user_id\":\"user-1\",\"room_id\":\"room-1\"}"
	}`)
	encoded, err := openAIToAgentIngress(body, "trace-1")
	if err != nil {
		t.Fatalf("openAIToAgentIngress: %v", err)
	}
	forwarded := g.Map{}
	if err := json.Unmarshal(encoded, &forwarded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if forwarded["session_id"] != "main:dev-1" || forwarded["session_key"] != "main:dev-1" {
		t.Fatalf("session = %#v", forwarded)
	}
	if forwarded["user_id"] != "user-1" || forwarded["upstream_trace_id"] != "trace-1" {
		t.Fatalf("identity = %#v", forwarded)
	}
}

func configureRTCTestDB(t *testing.T, ctx context.Context) {
	t.Helper()
	restorePublisher := devicemqtt.SetPublisherForTest(fakeRTCPublisher{})
	t.Cleanup(restorePublisher)
	if os.Getenv("GF_GCFG_PATH") == "" {
		os.Setenv("GF_GCFG_PATH", findRTCServerConfigPath(t))
	}
	if os.Getenv("GF_GCFG_FILE") == "" {
		os.Setenv("GF_GCFG_FILE", "config.yaml")
	}
	if err := mojingdb.Configure(ctx); err != nil {
		t.Fatalf("configure Mojing DB: %v", err)
	}
}

type fakeRTCPublisher struct{}

func (fakeRTCPublisher) Publish(context.Context, devicemqtt.Message) error { return nil }
func (fakeRTCPublisher) Check(context.Context) error                       { return nil }

type recordingRTCPublisher struct {
	messages []devicemqtt.Message
}

func (p *recordingRTCPublisher) Publish(_ context.Context, message devicemqtt.Message) error {
	p.messages = append(p.messages, message)
	return nil
}

func (*recordingRTCPublisher) Check(context.Context) error { return nil }

func insertRTCTestRoom(t *testing.T, ctx context.Context, deviceID, userID, roomID, taskID string) {
	t.Helper()
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.device_rtc_rooms
		  (id, device_id, user_id, room_id, task_id, rtc_user_id, bot_user_id, room_status, start_status)
		values ($1,$2,$3,$4,$5,$6,$7,'active','started')
	`, uuid.NewString(), deviceID, userID, roomID, taskID, "user_"+deviceID[:8], "bot_"+deviceID[:8])
	if err != nil {
		t.Fatalf("insert rtc room: %v", err)
	}
}

func encodeRTCCallbackMessage(t *testing.T, magic string, payload g.Map) string {
	t.Helper()
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal rtc callback payload: %v", err)
	}
	message := make([]byte, 8+len(data))
	copy(message[:4], []byte(magic))
	binary.BigEndian.PutUint32(message[4:8], uint32(len(data)))
	copy(message[8:], data)
	return base64.StdEncoding.EncodeToString(message)
}

func insertRTCDeviceWithBinding(t *testing.T, ctx context.Context) (deviceID, deviceCode, userID string) {
	t.Helper()
	userID, _ = createRTCAppUser(t, ctx)
	deviceID = uuid.NewString()
	deviceCode = "tdd-rtc-device-" + uuid.NewString()
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.devices
		  (id, device_code, device_type, hardware_model, firmware_channel, lifecycle_status)
		values ($1,$2,'mojing_mirror','mirror-v1','stable','activated')
	`, deviceID, deviceCode)
	if err != nil {
		t.Fatalf("insert device: %v", err)
	}
	_, err = mojingdb.DB().Exec(ctx, `
		insert into backend.device_mqtt_credentials
		  (id, device_id, provider, mqtt_device_key, mqtt_secret_ref, credential_status)
		values ($1,$2,'baidu-iot',$3,'secret://rtc','active')
	`, uuid.NewString(), deviceID, "tdd-rtc-mqtt-"+deviceID[:8])
	if err != nil {
		t.Fatalf("insert mqtt credential: %v", err)
	}
	_, err = mojingdb.DB().Exec(ctx, `
		insert into backend.user_device_bindings
		  (id, user_id, device_id, is_primary, status, bind_source)
		values ($1,$2,$3,true,'active','test')
	`, uuid.NewString(), userID, deviceID)
	if err != nil {
		t.Fatalf("insert binding: %v", err)
	}
	return deviceID, deviceCode, userID
}

func createRTCAppUser(t *testing.T, ctx context.Context) (string, string) {
	t.Helper()
	result, err := service.MojingAuth().PasswordRegister(ctx, g.Map{
		"username":  "tdd-rtc-user-" + uuid.NewString(),
		"password":  "Password123!",
		"client_id": "tdd-rtc-" + uuid.NewString(),
	}, service.MojingRequestContext{RemoteIP: "127.0.0.1", UserAgent: "tdd-rtc"})
	if err != nil {
		t.Fatalf("PasswordRegister: %v", err)
	}
	token := g.NewVar(result["access_token"]).String()
	user := g.NewVar(result["user"]).Map()
	return g.NewVar(user["user_id"]).String(), token
}

func cleanupRTCTestRows(ctx context.Context, deviceID, userID string) {
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_rtc_callback_events where device_id = $1 or user_id = $2`, deviceID, userID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_rtc_rooms where device_id = $1 or user_id = $2`, deviceID, userID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_commands where device_id = $1`, deviceID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.user_device_bindings where device_id = $1 or user_id = $2`, deviceID, userID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_tokens where device_id = $1`, deviceID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.device_mqtt_credentials where device_id = $1`, deviceID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.devices where id = $1`, deviceID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.auth_tokens where user_id = $1`, userID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.auth_identities where user_id = $1`, userID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.users where id = $1`, userID)
}

func findRTCServerConfigPath(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		candidate := filepath.Join(dir, "manifest", "config", "config.yaml")
		if _, err := os.Stat(candidate); err == nil {
			return filepath.Join(dir, "manifest", "config")
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("manifest/config/config.yaml not found from %s", dir)
		}
		dir = parent
	}
}
