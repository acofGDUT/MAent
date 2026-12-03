package rtc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/model/mojingconfig"
	"hotgo/internal/service"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/google/uuid"
)

const buttonPhotoLLMMarker = "hotgo_hardware_button_photo"

type sMojingRTC struct {
	forwardMu        sync.Mutex
	forwardSequence  uint64
	deviceForwards   map[string]*deviceForwardCall
	deviceLatestSeqs map[string]uint64
}

type deviceForwardCall struct {
	sequence uint64
	cancel   context.CancelFunc
}

type rtcCredentialSession struct {
	RecordID      string
	DeviceID      string
	UserID        string
	RoomID        string
	TaskID        string
	RTCUserID     string
	BotUserID     string
	Token         string
	AutoLeaveAt   *time.Time
	StartRequest  g.Map
	StartResponse g.Map
}

type rtcReplacedSession struct {
	RecordID string
	RoomID   string
	TaskID   string
}

type StartVoiceChatProvider interface {
	StartVoiceChat(ctx context.Context, payload g.Map) (g.Map, error)
}

type StopVoiceChatProvider interface {
	StopVoiceChat(ctx context.Context, payload g.Map) (g.Map, error)
}

type UpdateVoiceChatProvider interface {
	UpdateVoiceChat(ctx context.Context, payload g.Map) (g.Map, error)
}

var testState struct {
	sync.RWMutex
	config         *mojingconfig.Config
	startProvider  StartVoiceChatProvider
	stopProvider   StopVoiceChatProvider
	updateProvider UpdateVoiceChatProvider
}

func init() {
	service.RegisterMojingRTC(New())
}

func New() service.IMojingRTC {
	return &sMojingRTC{
		deviceForwards:   map[string]*deviceForwardCall{},
		deviceLatestSeqs: map[string]uint64{},
	}
}

func (s *sMojingRTC) nextForwardSequence() uint64 {
	s.forwardMu.Lock()
	defer s.forwardMu.Unlock()
	s.forwardSequence++
	return s.forwardSequence
}

func (s *sMojingRTC) replaceDeviceForward(deviceID string, call *deviceForwardCall) bool {
	if deviceID == "" || call == nil {
		return true
	}
	s.forwardMu.Lock()
	defer s.forwardMu.Unlock()
	if s.deviceForwards == nil {
		s.deviceForwards = map[string]*deviceForwardCall{}
	}
	if s.deviceLatestSeqs == nil {
		s.deviceLatestSeqs = map[string]uint64{}
	}
	if latest := s.deviceLatestSeqs[deviceID]; latest > call.sequence {
		return false
	}
	s.deviceLatestSeqs[deviceID] = call.sequence
	s.deviceForwards[deviceID] = call
	return true
}

func (s *sMojingRTC) interruptDeviceForward(deviceID string) {
	deviceID = strings.TrimSpace(deviceID)
	if deviceID == "" {
		return
	}
	s.forwardMu.Lock()
	call := s.deviceForwards[deviceID]
	if call != nil {
		delete(s.deviceForwards, deviceID)
	}
	s.forwardMu.Unlock()
	if call != nil && call.cancel != nil {
		call.cancel()
	}
}

func (s *sMojingRTC) clearDeviceForward(deviceID string, call *deviceForwardCall) {
	if deviceID == "" || call == nil {
		return
	}
	s.forwardMu.Lock()
	defer s.forwardMu.Unlock()
	if s.deviceForwards[deviceID] == call {
		delete(s.deviceForwards, deviceID)
	}
}

func SetConfigForTest(config mojingconfig.Config) func() {
	testState.Lock()
	previous := testState.config
	copy := config
	testState.config = &copy
	testState.Unlock()
	return func() {
		testState.Lock()
		testState.config = previous
		testState.Unlock()
	}
}

func SetStartVoiceChatProviderForTest(provider StartVoiceChatProvider) func() {
	testState.Lock()
	previous := testState.startProvider
	testState.startProvider = provider
	testState.Unlock()
	return func() {
		testState.Lock()
		testState.startProvider = previous
		testState.Unlock()
	}
}

func SetStopVoiceChatProviderForTest(provider StopVoiceChatProvider) func() {
	testState.Lock()
	previous := testState.stopProvider
	testState.stopProvider = provider
	testState.Unlock()
	return func() {
		testState.Lock()
		testState.stopProvider = previous
		testState.Unlock()
	}
}

func (s *sMojingRTC) ResolveTextToSpeechTarget(ctx context.Context, command service.MojingCommandRecord) (service.MojingRTCSpeechTarget, error) {
	target := service.MojingRTCSpeechTarget{
		CommandID: strings.TrimSpace(command.CommandID),
		DeviceID:  strings.TrimSpace(command.DeviceID),
		UserID:    strings.TrimSpace(command.UserID),
	}
	if target.CommandID == "" || target.DeviceID == "" || target.UserID == "" {
		return service.MojingRTCSpeechTarget{}, service.ErrRTCSpeechTargetInvalid
	}
	// Pin the room that already existed when this capture was created.
	// A later room for the same user must not inherit this turn.
	row, err := mojingdb.DB().GetOne(ctx, `
		select r.id::text as record_id, r.room_id, r.task_id, b.id::text as binding_id
		from backend.device_commands c
		join backend.user_device_bindings b on b.device_id=c.device_id and b.user_id=c.user_id
		  and b.status='active' and b.deleted=false
		join backend.device_rtc_rooms r on r.device_id=c.device_id and r.user_id=c.user_id
		  and r.room_status='active' and r.start_status='started' and r.deleted=false
		  and r.created_at <= c.created_at
		where c.command_id=$1 and c.device_id=$2 and c.user_id=$3 and c.deleted=false
		  and c.source='internal' and c.command_name='capture_photo'
		order by r.created_at desc, r.id desc limit 1
	`, target.CommandID, target.DeviceID, target.UserID)
	if err != nil {
		return service.MojingRTCSpeechTarget{}, err
	}
	if row.IsEmpty() {
		return service.MojingRTCSpeechTarget{}, service.ErrRTCSpeechTargetInvalid
	}
	target.BindingID = row["binding_id"].String()
	target.RecordID = row["record_id"].String()
	target.RoomID = row["room_id"].String()
	target.TaskID = row["task_id"].String()
	return target, nil
}

// SubmitTextToSpeech asks Volcengine to POST AgentForward with ExternalTextToLLM.
// Message is marker|command_id|prompt so AgentForward can attach the captured photo.
func (s *sMojingRTC) SubmitTextToSpeech(ctx context.Context, target service.MojingRTCSpeechTarget, userMessage string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	userMessage = strings.TrimSpace(userMessage)
	if userMessage == "" || target.CommandID == "" || target.DeviceID == "" || target.UserID == "" || target.BindingID == "" ||
		target.RecordID == "" || target.RoomID == "" || target.TaskID == "" {
		return service.ErrRTCSpeechTargetInvalid
	}
	// Validate only the pinned target. Never look up a newer room for an old turn.
	room, err := mojingdb.DB().GetOne(ctx, `
		select r.id
		from backend.device_rtc_rooms r
		join backend.user_device_bindings b on b.device_id=r.device_id and b.user_id=r.user_id
		where r.id=$1 and r.device_id=$2 and r.user_id=$3 and r.room_id=$4 and r.task_id=$5
		  and r.room_status='active' and r.start_status='started' and r.deleted=false
		  and b.id=$6 and b.status='active' and b.deleted=false
	`, target.RecordID, target.DeviceID, target.UserID, target.RoomID, target.TaskID, target.BindingID)
	if err != nil {
		return err
	}
	if room.IsEmpty() {
		return service.ErrRTCSpeechTargetInvalid
	}
	config, err := loadRTCConfig(ctx)
	if err != nil {
		return err
	}
	_, err = updateVoiceProvider(config).UpdateVoiceChat(ctx, g.Map{
		"AppId":         config.VolcRTC.AppID,
		"RoomId":        target.RoomID,
		"TaskId":        target.TaskID,
		"Command":       "ExternalTextToLLM",
		"Message":       encodeButtonPhotoLLMMessage(target.CommandID, userMessage),
		"InterruptMode": 2,
	})
	return err
}

func (s *sMojingRTC) GetCredential(ctx context.Context, req g.Map, meta service.MojingRequestContext) (g.Map, error) {
	auth, err := service.MojingDevice().AuthenticateDevice(ctx, req, meta)
	if err != nil {
		return nil, err
	}
	config, err := loadRTCConfig(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(config.VolcRTC.AppID) == "" {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "VOLC_RTC_APP_ID_REQUIRED")
	}
	userID, err := service.MojingDevice().ActiveBindingOwner(ctx, auth.DeviceID)
	if err != nil {
		return nil, err
	}
	if userID == "" {
		return nil, shared.Fail(gcode.CodeNotFound, "DEVICE_NOT_BOUND")
	}
	audioCodec := strings.ToUpper(shared.FirstText(shared.StringField(req, "audio_codec"), "OPUS"))
	roomRecordID := uuid.NewString()
	roomID := generateRoomID(audioCodec, auth.DeviceID, roomRecordID)
	rtcUserID := "user_" + shared.HashShort(auth.DeviceID)
	botUserID := "bot_" + shared.HashShort(auth.DeviceID)
	taskID := "task_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	token, err := generatePermanentRTCToken(config.VolcRTC.AppID, resolveConfiguredSecret(config.VolcRTC.AppKeyRef), roomID, rtcUserID)
	if err != nil {
		return nil, err
	}
	var autoLeaveAt *time.Time
	if config.VolcRTC.MaxRoomDurationSeconds > 0 {
		deadline := time.Now().Add(time.Duration(config.VolcRTC.MaxRoomDurationSeconds) * time.Second)
		autoLeaveAt = &deadline
	}
	payload := buildStartVoiceChatPayload(config, roomID, taskID, rtcUserID, botUserID, auth.DeviceID, userID)
	recreateSession := g.NewVar(req["recreate_session"]).Bool()
	expectedRoomID := strings.TrimSpace(shared.StringField(req, "room_id"))
	if recreateSession && expectedRoomID == "" {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "RTC_RECREATE_ROOM_REQUIRED")
	}
	candidate := rtcCredentialSession{
		RecordID: roomRecordID, DeviceID: auth.DeviceID, UserID: userID,
		RoomID: roomID, TaskID: taskID, RTCUserID: rtcUserID, BotUserID: botUserID,
		Token: token, AutoLeaveAt: autoLeaveAt, StartRequest: payload, StartResponse: g.Map{},
	}
	session, replaced, created, err := s.prepareCredentialSession(ctx, candidate, recreateSession, expectedRoomID, meta.TraceID)
	if err != nil {
		return nil, err
	}
	if !created {
		session.Token, err = generatePermanentRTCToken(config.VolcRTC.AppID, resolveConfiguredSecret(config.VolcRTC.AppKeyRef), session.RoomID, session.RTCUserID)
		if err != nil {
			return nil, err
		}
		if _, err := mojingdb.DB().Exec(ctx, `
			update backend.device_rtc_rooms
			set rtc_token_hash=$2, trace_id=coalesce($3,trace_id), updated_at=now()
			where id=$1 and room_status='active' and deleted=false
		`, session.RecordID, shared.HashSecret(session.Token), shared.NullText(meta.TraceID)); err != nil {
			return nil, err
		}
		return buildCredentialResponse(auth, config, session, true, false), nil
	}
	if replaced != nil {
		if err := s.stopReplacedSession(ctx, config, *replaced); err != nil {
			g.Log().Warningf(ctx, "stop replaced RTC session failed: room_id=%s task_id=%s err=%v", replaced.RoomID, replaced.TaskID, err)
		}
	}
	providerResult, startErr := startVoiceProvider(config).StartVoiceChat(ctx, payload)
	startStatus := "started"
	errorMessage := ""
	if startErr != nil {
		startStatus = "failed"
		errorMessage = startErr.Error()
	}
	if err := s.finishRoomStart(ctx, roomID, providerResult, startStatus, errorMessage); err != nil {
		return nil, err
	}
	if startErr != nil {
		return nil, startErr
	}
	session.StartResponse = providerResult
	return buildCredentialResponse(auth, config, session, false, replaced != nil), nil
}

func buildCredentialResponse(auth *service.MojingDeviceAuthContext, config mojingconfig.Config, session rtcCredentialSession, reused, recreated bool) g.Map {
	result := g.Map{
		"device_id":          auth.DeviceID,
		"device_code":        auth.DeviceCode,
		"user_id":            session.UserID,
		"app_id":             config.VolcRTC.AppID,
		"room_id":            session.RoomID,
		"task_id":            session.TaskID,
		"user_id_for_rtc":    session.RTCUserID,
		"rtc_user_id":        session.RTCUserID,
		"bot_user_id":        session.BotUserID,
		"token":              session.Token,
		"start_voice_chat":   session.StartResponse,
		"room_duration_mode": "explicit_leave",
		"session_reused":     reused,
		"session_recreated":  recreated,
	}
	if session.AutoLeaveAt != nil {
		result["auto_leave_at"] = session.AutoLeaveAt.Format(time.RFC3339Nano)
		if config.VolcRTC.MaxRoomDurationSeconds > 0 {
			result["max_room_duration_seconds"] = config.VolcRTC.MaxRoomDurationSeconds
		}
	}
	return result
}

func (s *sMojingRTC) finishRoomStart(ctx context.Context, roomID string, response g.Map, startStatus, errorMessage string) error {
	if response == nil {
		response = g.Map{}
	}
	responseJSON, _ := json.Marshal(response)
	errorCode := ""
	if strings.TrimSpace(errorMessage) != "" {
		errorCode = "VOLC_RTC_START_VOICE_CHAT_FAILED"
	}
	_, err := mojingdb.DB().Exec(ctx, `
		update backend.device_rtc_rooms
		set start_status = $2, start_response = $3::jsonb, last_error_code = $4,
		    last_error_message = $5,
		    room_status = case when $2 = 'failed' then 'failed' else room_status end,
		    ended_at = case when $2 = 'failed' then coalesce(ended_at, now()) else ended_at end,
		    updated_at = now()
		where room_id = $1 and deleted = false
	`, roomID, startStatus, string(responseJSON), shared.NullText(errorCode), shared.NullText(errorMessage))
	return err
}

func (s *sMojingRTC) ExpireDueRooms(ctx context.Context, limit int) (int, error) {
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}
	rooms, err := mojingdb.DB().GetAll(ctx, `
		select id::text as id, device_id::text as device_id, coalesce(user_id::text,'') as user_id, room_id
		from backend.device_rtc_rooms
		where room_status='active' and auto_leave_at is not null and auto_leave_at<=now() and deleted=false
		order by auto_leave_at asc
		limit $1
	`, limit)
	if err != nil {
		return 0, err
	}
	dispatched := 0
	for _, room := range rooms {
		commandID := "cmd_rtc_duration_" + strings.ReplaceAll(room["id"].String(), "-", "")
		_, commandErr := service.MojingDevice().CreateInternalCommand(ctx, service.MojingDeviceCommandInput{
			CommandID: commandID,
			DeviceID:  room["device_id"].String(),
			UserID:    room["user_id"].String(),
			Source:    "system",
			Command:   "leaveRoom",
			Data: g.Map{
				"room_id": room["room_id"].String(),
				"reason":  "room_duration_reached",
			},
			TraceID:  "rtc-room-duration:" + room["id"].String(),
			MarkSent: true,
		})
		if commandErr != nil {
			return dispatched, commandErr
		}
		dispatched++
	}
	return dispatched, nil
}

func (s *sMojingRTC) ExpireIdleRooms(ctx context.Context, idleAfter time.Duration, limit int) (int, error) {
	if idleAfter <= 0 {
		idleAfter = time.Minute
	}
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}
	rooms, err := mojingdb.DB().GetAll(ctx, `
		select r.id::text as id, r.device_id::text as device_id, coalesce(r.user_id::text,'') as user_id, r.room_id
		from backend.device_rtc_rooms r
		where r.room_status='active' and r.deleted=false
		  and r.created_at < now() - ($1 * interval '1 second')
		  and not exists (
		    select 1
		    from backend.device_rtc_callback_events e
		    where e.room_id = r.room_id and e.deleted=false and e.received_at > now() - ($1 * interval '1 second')
		  )
		  and (r.auto_leave_at is null or r.auto_leave_at > now())
		order by r.created_at asc
		limit $2
	`, int64(idleAfter/time.Second), limit)
	if err != nil {
		return 0, err
	}
	dispatched := 0
	for _, room := range rooms {
		commandID := "cmd_rtc_idle_" + strings.ReplaceAll(room["id"].String(), "-", "")
		_, commandErr := service.MojingDevice().CreateInternalCommand(ctx, service.MojingDeviceCommandInput{
			CommandID: commandID,
			DeviceID:  room["device_id"].String(),
			UserID:    room["user_id"].String(),
			Source:    "system",
			Command:   "leaveRoom",
			Data: g.Map{
				"room_id": room["room_id"].String(),
				"reason":  "room_idle_timeout",
			},
			TraceID:  "rtc-room-idle:" + room["id"].String(),
			MarkSent: true,
		})
		if commandErr != nil {
			return dispatched, commandErr
		}
		dispatched++
	}
	return dispatched, nil
}

func (s *sMojingRTC) CloseDeviceRooms(ctx context.Context, deviceID, reason, traceID string) (g.Map, error) {
	config, err := loadRTCConfig(ctx)
	if err != nil {
		return nil, err
	}
	rooms, err := mojingdb.DB().GetAll(ctx, `
		select id::text as id, room_id, task_id
		from backend.device_rtc_rooms
		where device_id=$1 and room_status in ('active','closing') and deleted=false
		order by created_at asc
	`, deviceID)
	if err != nil {
		return nil, err
	}
	closedCount := 0
	failedCount := 0
	for _, room := range rooms {
		payload := g.Map{"AppId": config.VolcRTC.AppID, "RoomId": room["room_id"].String(), "TaskId": room["task_id"].String()}
		response, stopErr := stopVoiceProvider(config).StopVoiceChat(ctx, payload)
		status := "closed"
		errorCode := ""
		errorMessage := ""
		if stopErr != nil {
			status = "failed"
			errorCode = "VOLC_RTC_STOP_VOICE_CHAT_FAILED"
			errorMessage = stopErr.Error()
			failedCount++
		} else {
			closedCount++
		}
		evidence := g.Map{"stop_voice_chat": response, "close_reason": shared.FirstText(reason, "device_unbound"), "trace_id": traceID}
		if _, updateErr := mojingdb.DB().Exec(ctx, `
			update backend.device_rtc_rooms
			set room_status=$2, ended_at=coalesce(ended_at,now()), token_expires_at=least(coalesce(token_expires_at,now()),now()),
			    start_response=start_response || $3::jsonb, last_error_code=$4, last_error_message=$5, updated_at=now()
			where id=$1 and room_status in ('active','closing') and deleted=false
		`, room["id"].String(), status, string(mustJSON(evidence)), shared.NullText(errorCode), shared.NullText(errorMessage)); updateErr != nil {
			return nil, updateErr
		}
	}
	return g.Map{
		"device_id": deviceID, "total": len(rooms), "closed_count": closedCount, "failed_count": failedCount,
	}, nil
}

func (s *sMojingRTC) FinalizeLeaveRoom(ctx context.Context, commandID, outcome string) error {
	room, err := mojingdb.DB().GetOne(ctx, `
		select r.id::text as id, r.room_id, r.task_id
		from backend.device_commands c
		join backend.device_rtc_rooms r
		  on r.device_id=c.device_id and r.room_id=c.request_params->>'room_id' and r.deleted=false
		where c.command_id=$1 and c.command_name='leaveRoom' and c.deleted=false
		order by r.created_at desc limit 1
	`, commandID)
	if err != nil {
		return err
	}
	if room.IsEmpty() {
		return shared.Fail(gcode.CodeNotFound, "RTC_LEAVE_ROOM_MAPPING_NOT_FOUND")
	}
	config, err := loadRTCConfig(ctx)
	if err != nil {
		return err
	}
	payload := g.Map{"AppId": config.VolcRTC.AppID, "RoomId": room["room_id"].String(), "TaskId": room["task_id"].String()}
	response, stopErr := stopVoiceProvider(config).StopVoiceChat(ctx, payload)
	status := "closed"
	errorCode := ""
	errorMessage := ""
	if stopErr != nil {
		status = "failed"
		errorCode = "VOLC_RTC_STOP_VOICE_CHAT_FAILED"
		errorMessage = stopErr.Error()
	}
	_, updateErr := mojingdb.DB().Exec(ctx, `
		update backend.device_rtc_rooms
		set room_status=$2, ended_at=now(), start_response=start_response || $3::jsonb,
		    last_error_code=$4, last_error_message=$5, updated_at=now()
		where id=$1 and room_status in ('active','closing') and deleted=false
	`, room["id"].String(), status, string(mustJSON(g.Map{"stop_voice_chat": response, "leave_outcome": outcome})), shared.NullText(errorCode), shared.NullText(errorMessage))
	if updateErr != nil {
		return updateErr
	}
	if stopErr != nil {
		return stopErr
	}
	return nil
}

func mustJSON(value interface{}) []byte {
	encoded, _ := json.Marshal(value)
	return encoded
}

func (s *sMojingRTC) AgentForward(ctx context.Context, body []byte, headers map[string]string, write func([]byte) error) error {
	arrivalSequence := s.nextForwardSequence()
	forwardHeaders := map[string]string{}
	for key, value := range headers {
		forwardHeaders[key] = value
	}
	traceID := headerValue(forwardHeaders, "X-Trace-Id")
	if traceID == "" {
		traceID = shared.ResolveTraceID("", ctx)
		if traceID == "" {
			traceID = gctx.CtxId(ctx)
		}
		forwardHeaders["X-Trace-Id"] = traceID
	}
	deviceID, userID, _ := rtcForwardIdentity(parseRTCForwardCustomFromBody(body))
	link := shared.NewRequestLink(ctx, traceID, userID, "")
	link.Log(ctx, 0, "网关已收到请求")
	forwardCtx := ctx
	if deviceID != "" {
		var cancel context.CancelFunc
		forwardCtx, cancel = context.WithCancel(ctx)
		defer cancel()
		call := &deviceForwardCall{sequence: arrivalSequence, cancel: cancel}
		if !s.replaceDeviceForward(deviceID, call) {
			link.LogInterrupted(ctx)
			return context.Canceled
		}
		defer s.clearDeviceForward(deviceID, call)
	}

	config, err := loadRTCConfig(ctx)
	if err != nil {
		link.LogFail(ctx, "VOLC_RTC_CONFIG")
		return err
	}
	baseURL := strings.TrimRight(strings.TrimSpace(config.VolcRTC.AgentBackendURL), "/")
	if baseURL == "" {
		link.LogFail(ctx, "VOLC_RTC_AGENT_BACKEND_URL_REQUIRED")
		return fmt.Errorf("VOLC_RTC_AGENT_BACKEND_URL_REQUIRED")
	}
	targetURL, forwardBody, err := agentForwardTarget(ctx, baseURL, body, traceID, arrivalSequence)
	if err != nil {
		link.LogFail(ctx, "AGENT_FORWARD_TARGET")
		return err
	}
	req, err := http.NewRequestWithContext(forwardCtx, http.MethodPost, targetURL, bytes.NewReader(forwardBody))
	if err != nil {
		link.LogUpstreamErr(ctx, err, "AGENT_INGRESS_UNREACHABLE")
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	for key, value := range forwardHeaders {
		if strings.EqualFold(key, "host") || strings.EqualFold(key, "content-length") {
			continue
		}
		req.Header.Set(key, value)
	}
	link.LogNow(ctx, "网关开始转给Agent")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(forwardCtx.Err(), context.Canceled) {
			return context.Canceled
		}
		link.LogUpstreamErr(ctx, err, "AGENT_INGRESS_UNREACHABLE")
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		preview, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		link.LogBadStatus(ctx, resp.StatusCode)
		return fmt.Errorf("agent backend returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(preview)))
	}
	buf := make([]byte, 4096)
	firstByte := true
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if firstByte {
				link.LogNow(ctx, "网关等到Agent开始回传")
				firstByte = false
			}
			if write != nil {
				if err := write(append([]byte(nil), buf[:n]...)); err != nil {
					link.LogClientWriteErr(ctx, err)
					return err
				}
			}
		}
		if readErr == io.EOF {
			link.LogNow(ctx, "网关本轮结束")
			return nil
		}
		if readErr != nil {
			if errors.Is(readErr, context.Canceled) || errors.Is(forwardCtx.Err(), context.Canceled) {
				return context.Canceled
			}
			link.LogStreamReadErr(ctx, readErr)
			return readErr
		}
	}
}

func headerValue(headers map[string]string, name string) string {
	for key, value := range headers {
		if strings.EqualFold(key, name) {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func parseRTCForwardCustomFromBody(body []byte) g.Map {
	payload := g.Map{}
	if len(body) > 0 {
		_ = json.Unmarshal(body, &payload)
	}
	return parseAgentForwardCustom(shared.StringField(payload, "custom"))
}

func rtcForwardIdentity(custom g.Map) (deviceID, userID, sessionID string) {
	deviceID = shared.FirstText(shared.StringField(custom, "device_id"), shared.StringField(custom, "deviceId"))
	userID = shared.FirstText(shared.StringField(custom, "user_id"), shared.StringField(custom, "userId"))
	sessionID = shared.DeviceMainSessionID(deviceID)
	if sessionID == "" {
		sessionID = shared.FirstText(shared.StringField(custom, "session_id"), shared.StringField(custom, "sessionId"), userID)
	}
	return deviceID, userID, sessionID
}

func agentForwardTarget(ctx context.Context, agentBackendURL string, openAICompatibleBody []byte, traceID string, sequence uint64) (string, []byte, error) {
	parsed, err := url.Parse(agentBackendURL)
	if err != nil {
		return "", nil, err
	}
	if parsed.Scheme == "" || parsed.Host == "" {
		return "", nil, fmt.Errorf("VOLC_RTC_AGENT_BACKEND_URL_INVALID")
	}
	path := strings.TrimRight(parsed.Path, "/")
	if path == "" {
		return strings.TrimRight(agentBackendURL, "/") + "/v1/chat/completions", openAICompatibleBody, nil
	}
	if strings.HasSuffix(path, "/agent/ingress") {
		if photoBody, ok, err := buttonPhotoAgentIngress(ctx, openAICompatibleBody, sequence); err != nil {
			return "", nil, err
		} else if ok {
			return strings.TrimRight(agentBackendURL, "/"), photoBody, nil
		}
		body, err := openAIToAgentIngress(openAICompatibleBody, traceID, sequence)
		if err != nil {
			return "", nil, err
		}
		return strings.TrimRight(agentBackendURL, "/"), body, nil
	}
	return strings.TrimRight(agentBackendURL, "/"), openAICompatibleBody, nil
}

func buttonPhotoAgentIngress(ctx context.Context, body []byte, sequence uint64) ([]byte, bool, error) {
	payload := g.Map{}
	if len(body) > 0 {
		if err := json.Unmarshal(body, &payload); err != nil {
			return nil, false, err
		}
	}
	message := openAIMessageText(payload["messages"])
	if message == "" {
		message = shared.FirstText(shared.StringField(payload, "message"), shared.StringField(payload, "content"))
	}
	message = strings.TrimSpace(message)
	if isButtonPhotoLLMMessage(message) {
		commandID, userMessage, ok := parseButtonPhotoLLMMessage(message)
		if !ok {
			return nil, false, fmt.Errorf("BUTTON_PHOTO_FORWARD_INVALID")
		}
		custom := parseAgentForwardCustom(shared.StringField(payload, "custom"))
		deviceID, userID, sessionID := rtcForwardIdentity(custom)
		photoURL, deviceCode, err := lookupButtonPhotoForForward(ctx, commandID, deviceID, userID)
		if err != nil {
			return nil, false, err
		}
		if photoURL == "" {
			return nil, false, fmt.Errorf("BUTTON_PHOTO_FORWARD_NOT_FOUND")
		}
		tenantKey := userID
		if tenantKey == "" {
			tenantKey = "__default__"
		}
		ingress := g.Map{
			"message_type":          "user_message",
			"source":                "device",
			"tenant_key":            tenantKey,
			"user_id":               tenantKey,
			"session_id":            sessionID,
			"session_key":           sessionID,
			"origin_session_id":     sessionID,
			"origin_session_key":    sessionID,
			"message":               userMessage,
			"message_id":            commandID,
			"media":                 []string{photoURL},
			"device_id":             deviceID,
			"prompt_surface":        "device",
			"capture_photo_enabled": false,
			"upstream_trace_id":     commandID,
			"delivery": g.Map{
				"mode":   "sse",
				"format": "openai_compatible",
			},
			"model": shared.StringField(payload, "model"),
			"metadata": g.Map{
				"source":      "volc_rtc_agent_forward",
				"custom":      custom,
				"trigger":     "hardware_button_photo",
				"command_id":  commandID,
				"forward_seq": sequence,
			},
		}
		if deviceCode != "" {
			ingress["device_code"] = deviceCode
		}
		encoded, err := json.Marshal(ingress)
		if err != nil {
			return nil, false, err
		}
		return encoded, true, nil
	}
	return nil, false, nil
}

func encodeButtonPhotoLLMMessage(commandID, userMessage string) string {
	return buttonPhotoLLMMarker + "|" + strings.TrimSpace(commandID) + "|" + strings.TrimSpace(userMessage)
}

func isButtonPhotoLLMMessage(message string) bool {
	return message == buttonPhotoLLMMarker || strings.HasPrefix(message, buttonPhotoLLMMarker+"|")
}

func parseButtonPhotoLLMMessage(message string) (commandID, userMessage string, ok bool) {
	parts := strings.SplitN(strings.TrimSpace(message), "|", 3)
	if len(parts) != 3 || parts[0] != buttonPhotoLLMMarker {
		return "", "", false
	}
	commandID = strings.TrimSpace(parts[1])
	userMessage = strings.TrimSpace(parts[2])
	if commandID == "" || userMessage == "" {
		return "", "", false
	}
	return commandID, userMessage, true
}

func lookupButtonPhotoForForward(ctx context.Context, commandID, deviceID, userID string) (photoURL, deviceCode string, err error) {
	commandID = strings.TrimSpace(commandID)
	deviceID = strings.TrimSpace(deviceID)
	userID = strings.TrimSpace(userID)
	if commandID == "" || deviceID == "" || userID == "" {
		return "", "", nil
	}
	row, err := mojingdb.DB().GetOne(ctx, `
		select coalesce(ma.media_url, '') as photo_url,
		       coalesce(d.device_code, '') as device_code
		from backend.device_commands c
		join backend.devices d on d.id = c.device_id and d.deleted = false
		join backend.media_assets ma on ma.id = c.result_asset_id and ma.deleted = false
		where c.command_id = $1 and c.device_id = $2 and c.user_id = $3 and c.deleted = false
		  and c.source = 'internal' and c.command_name = 'capture_photo'
		  and c.result_ready = true
		  and coalesce(ma.media_url, '') <> ''
		limit 1
	`, commandID, deviceID, userID)
	if err != nil {
		return "", "", err
	}
	if row.IsEmpty() {
		return "", "", nil
	}
	return row["photo_url"].String(), row["device_code"].String(), nil
}

func openAIToAgentIngress(body []byte, traceID string, sequence uint64) ([]byte, error) {
	payload := g.Map{}
	if len(body) > 0 {
		if err := json.Unmarshal(body, &payload); err != nil {
			return nil, err
		}
	}
	custom := parseAgentForwardCustom(shared.StringField(payload, "custom"))
	deviceID, userID, sessionID := rtcForwardIdentity(custom)
	tenantKey := userID
	if tenantKey == "" {
		tenantKey = "__default__"
	}
	message := openAIMessageText(payload["messages"])
	if message == "" {
		message = shared.FirstText(shared.StringField(payload, "message"), shared.StringField(payload, "content"), "继续")
	}
	ingress := g.Map{
		"message_type":       "user_message",
		"source":             "device",
		"tenant_key":         tenantKey,
		"user_id":            tenantKey,
		"session_id":         sessionID,
		"session_key":        sessionID,
		"origin_session_id":  sessionID,
		"origin_session_key": sessionID,
		"message":            message,
		"device_id":          deviceID,
		"prompt_surface":     "device",
		"upstream_trace_id":  strings.TrimSpace(traceID),
		"delivery": g.Map{
			"mode":   "sse",
			"format": "openai_compatible",
		},
		"model": shared.StringField(payload, "model"),
		"metadata": g.Map{
			"source":      "volc_rtc_agent_forward",
			"custom":      custom,
			"forward_seq": sequence,
		},
	}
	return json.Marshal(ingress)
}

func parseAgentForwardCustom(raw string) g.Map {
	custom := g.Map{}
	if strings.TrimSpace(raw) == "" {
		return custom
	}
	_ = json.Unmarshal([]byte(raw), &custom)
	return custom
}

func openAIMessageText(messages interface{}) string {
	list, ok := messages.([]interface{})
	if !ok {
		return ""
	}
	for i := len(list) - 1; i >= 0; i-- {
		message, ok := list[i].(map[string]interface{})
		if !ok {
			continue
		}
		text := openAIContentText(message["content"])
		if text != "" {
			return text
		}
	}
	return ""
}

func openAIContentText(content interface{}) string {
	switch value := content.(type) {
	case string:
		return strings.TrimSpace(value)
	case []interface{}:
		parts := make([]string, 0, len(value))
		for _, part := range value {
			item, ok := part.(map[string]interface{})
			if !ok {
				continue
			}
			text := strings.TrimSpace(g.NewVar(item["text"]).String())
			if text != "" {
				parts = append(parts, text)
			}
		}
		return strings.TrimSpace(strings.Join(parts, "\n"))
	default:
		return ""
	}
}

func (s *sMojingRTC) RoomStatus(ctx context.Context, roomID string) (g.Map, error) {
	row, err := mojingdb.DB().GetOne(ctx, `
		select device_id::text as device_id, user_id::text as user_id, room_id, task_id, rtc_user_id, bot_user_id,
		       room_status, start_status, last_error_message, token_expires_at, auto_leave_at, created_at, updated_at
		from backend.device_rtc_rooms
		where room_id = $1 and deleted = false
		order by created_at desc
		limit 1
	`, roomID)
	if err != nil {
		return nil, err
	}
	if row.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotFound, "RTC_ROOM_NOT_FOUND")
	}
	result := g.Map{
		"device_id":          row["device_id"].String(),
		"user_id":            row["user_id"].String(),
		"room_id":            row["room_id"].String(),
		"task_id":            row["task_id"].String(),
		"rtc_user_id":        row["rtc_user_id"].String(),
		"bot_user_id":        row["bot_user_id"].String(),
		"room_status":        row["room_status"].String(),
		"start_status":       row["start_status"].String(),
		"last_error_message": row["last_error_message"].String(),
		"token_expires_at":   shared.ISOTime(row["token_expires_at"]),
		"auto_leave_at":      shared.ISOTime(row["auto_leave_at"]),
		"room_duration_mode": "explicit_leave",
		"created_at":         shared.ISOTime(row["created_at"]),
		"updated_at":         shared.ISOTime(row["updated_at"]),
	}
	callback, err := mojingdb.DB().GetOne(ctx, `
		select event_kind, coalesce(event_name, '') as event_name, coalesce(trace_id, '') as trace_id,
		       received_at, count(*) over() as callback_count
		from backend.device_rtc_callback_events
		where room_id = $1 and deleted = false
		order by received_at desc
		limit 1
	`, roomID)
	if err != nil {
		return nil, err
	}
	if callback.IsEmpty() {
		result["callback_count"] = int64(0)
		return result, nil
	}
	result["callback_count"] = callback["callback_count"].Int64()
	result["last_callback_kind"] = callback["event_kind"].String()
	result["last_callback_name"] = callback["event_name"].String()
	result["last_callback_trace_id"] = callback["trace_id"].String()
	result["last_callback_at"] = shared.ISOTime(callback["received_at"])
	return result, nil
}

func (s *sMojingRTC) prepareCredentialSession(ctx context.Context, candidate rtcCredentialSession, recreate bool, expectedRoomID, traceID string) (rtcCredentialSession, *rtcReplacedSession, bool, error) {
	requestJSON, _ := json.Marshal(candidate.StartRequest)
	responseJSON, _ := json.Marshal(candidate.StartResponse)
	var autoLeaveValue interface{}
	if candidate.AutoLeaveAt != nil {
		autoLeaveValue = *candidate.AutoLeaveAt
	}
	selected := candidate
	var replaced *rtcReplacedSession
	created := false
	err := mojingdb.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Exec(`select pg_advisory_xact_lock(hashtext($1))`, "rtc-room:"+candidate.DeviceID); err != nil {
			return err
		}
		active, err := tx.GetOne(`
			select id::text as id, device_id::text as device_id, coalesce(user_id::text,'') as user_id,
			       room_id, task_id, rtc_user_id, bot_user_id, token_expires_at, auto_leave_at,
			       start_request::text as start_request, start_response::text as start_response
			from backend.device_rtc_rooms
			where device_id=$1 and room_status='active' and deleted=false
			order by created_at desc
			limit 1
		`, candidate.DeviceID)
		if err != nil {
			return err
		}
		if !active.IsEmpty() {
			if active["token_expires_at"].IsNil() && (!recreate || active["room_id"].String() != expectedRoomID) {
				selected = rtcCredentialSession{
					RecordID: active["id"].String(), DeviceID: active["device_id"].String(), UserID: active["user_id"].String(),
					RoomID: active["room_id"].String(), TaskID: active["task_id"].String(),
					RTCUserID: active["rtc_user_id"].String(), BotUserID: active["bot_user_id"].String(),
					StartRequest: decodeJSONMap(active["start_request"].String()), StartResponse: decodeJSONMap(active["start_response"].String()),
				}
				if !active["auto_leave_at"].IsNil() {
					autoLeaveAt := active["auto_leave_at"].Time()
					selected.AutoLeaveAt = &autoLeaveAt
				}
				return nil
			}
			status := "closed"
			errorCode := "RTC_LEGACY_TOKEN_SESSION_RETIRED"
			errorMessage := "finite-token session retired during permanent-room migration"
			if recreate {
				status = "replaced"
				errorCode = "RTC_SESSION_RECREATE_REQUESTED"
				errorMessage = "active session replaced after device recovery reported it unavailable"
				replaced = &rtcReplacedSession{RecordID: active["id"].String(), RoomID: active["room_id"].String(), TaskID: active["task_id"].String()}
			}
			if _, err := tx.Exec(`
				update backend.device_rtc_rooms
				set room_status=$2, ended_at=coalesce(ended_at,now()),
				    last_error_code=$3, last_error_message=$4,
				    updated_at=now()
				where id=$1 and room_status='active' and deleted=false
			`, active["id"].String(), status, errorCode, errorMessage); err != nil {
				return err
			}
		}
		_, err = tx.GetSqlTX().ExecContext(ctx, `
			insert into backend.device_rtc_rooms
			  (id, device_id, user_id, room_id, task_id, rtc_user_id, bot_user_id,
			   rtc_token_hash, token_expires_at, auto_leave_at, room_status, start_status,
			   start_request, start_response, last_error_message, trace_id)
			values ($1,$2,$3,$4,$5,$6,$7,$8,null,$9,'active',$10,$11::jsonb,$12::jsonb,$13,$14)
		`, candidate.RecordID, candidate.DeviceID, candidate.UserID, candidate.RoomID, candidate.TaskID, candidate.RTCUserID, candidate.BotUserID,
			shared.HashSecret(candidate.Token), autoLeaveValue, "pending", string(requestJSON), string(responseJSON), nil, shared.NullText(traceID))
		if err == nil {
			created = true
		}
		return err
	})
	return selected, replaced, created, err
}

func (s *sMojingRTC) stopReplacedSession(ctx context.Context, config mojingconfig.Config, session rtcReplacedSession) error {
	payload := g.Map{"AppId": config.VolcRTC.AppID, "RoomId": session.RoomID, "TaskId": session.TaskID}
	response, stopErr := stopVoiceProvider(config).StopVoiceChat(ctx, payload)
	errorCode := ""
	errorMessage := ""
	if stopErr != nil {
		errorCode = "VOLC_RTC_STOP_REPLACED_SESSION_FAILED"
		errorMessage = stopErr.Error()
	}
	_, updateErr := mojingdb.DB().Exec(ctx, `
		update backend.device_rtc_rooms
		set start_response=start_response || $2::jsonb, last_error_code=coalesce($3,last_error_code),
		    last_error_message=coalesce($4,last_error_message), updated_at=now()
		where id=$1 and room_status='replaced' and deleted=false
	`, session.RecordID, string(mustJSON(g.Map{"stop_voice_chat": response, "replace_outcome": "device_recovery"})),
		shared.NullText(errorCode), shared.NullText(errorMessage))
	if updateErr != nil {
		return updateErr
	}
	return stopErr
}

func decodeJSONMap(value string) g.Map {
	result := g.Map{}
	_ = json.Unmarshal([]byte(value), &result)
	return result
}

func buildStartVoiceChatPayload(config mojingconfig.Config, roomID, taskID, rtcUserID, botUserID, deviceID, userID string) g.Map {
	callbackBase := strings.TrimRight(strings.TrimSpace(config.VolcRTC.CallbackBaseURL), "/")
	if callbackBase == "" {
		callbackBase = strings.TrimRight(strings.TrimSpace(config.Public.BaseURL), "/") + strings.TrimRight(strings.TrimSpace(config.Public.VolcCallbackPath), "/")
	}
	customLLMURL := strings.TrimSpace(config.VolcRTC.AgentForwardPublicURL)
	if customLLMURL == "" {
		customLLMURL = strings.TrimRight(strings.TrimSpace(config.Public.BaseURL), "/") + strings.TrimSpace(config.Public.AgentForwardPath)
	}
	custom, _ := json.Marshal(g.Map{"device_id": deviceID, "user_id": userID, "agent_backend_url": config.VolcRTC.AgentBackendURL})
	agentConfig := g.Map{
		"TargetUserId":                    []string{rtcUserID},
		"UserId":                          botUserID,
		"UseLicense":                      config.VolcRTC.UseLicense,
		"EnableConversationStateCallback": true,
		"ServerMessageURLForRTS":          callbackBase + "/" + roomID,
	}
	subtitleConfig := g.Map{
		"DisableRTSSubtitle": true,
		"ServerMessageUrl":   callbackBase + "/" + roomID,
		"SubtitleMode":       1,
	}
	functionCallingConfig := g.Map{
		"ServerMessageUrl": callbackBase + "/" + roomID + "/fc",
	}
	if callbackSignature := resolveConfiguredSecret(config.VolcRTC.CallbackSignatureRef); callbackSignature != "" {
		agentConfig["ServerMessageSignatureForRTS"] = callbackSignature
		subtitleConfig["ServerMessageSignature"] = callbackSignature
		functionCallingConfig["ServerMessageSignature"] = callbackSignature
	}
	return g.Map{
		"AppId":       config.VolcRTC.AppID,
		"RoomId":      roomID,
		"TaskId":      taskID,
		"AgentConfig": agentConfig,
		"Config": g.Map{
			"ASRConfig": g.Map{
				"Provider": "volcano",
				"ProviderParams": g.Map{
					"Mode":    "smallmodel",
					"AppId":   config.VolcRTC.ASRAppID,
					"Cluster": config.VolcRTC.ASRCluster,
				},
			},
			"TTSConfig": g.Map{
				"Provider": "volcano",
				"ProviderParams": g.Map{
					"app":   g.Map{"appid": config.VolcRTC.TTSAppID},
					"audio": g.Map{"voice_type": "zh_female_vv_uranus_bigtts"},
				},
			},
			"LLMConfig": g.Map{
				"Mode":      "CustomLLM",
				"Url":       customLLMURL,
				"ModelName": "gpt-4",
				"Custom":    string(custom),
			},
			"SubtitleConfig":        subtitleConfig,
			"FunctionCallingConfig": functionCallingConfig,
		},
	}
}

func loadRTCConfig(ctx context.Context) (mojingconfig.Config, error) {
	testState.RLock()
	if testState.config != nil {
		config := *testState.config
		testState.RUnlock()
		return config, nil
	}
	testState.RUnlock()
	return mojingconfig.Load(ctx)
}

func startVoiceProvider(config mojingconfig.Config) StartVoiceChatProvider {
	testState.RLock()
	provider := testState.startProvider
	testState.RUnlock()
	if provider != nil {
		return provider
	}
	return newVolcStartVoiceChatProvider(config)
}

func updateVoiceProvider(config mojingconfig.Config) UpdateVoiceChatProvider {
	testState.RLock()
	provider := testState.updateProvider
	testState.RUnlock()
	if provider != nil {
		return provider
	}
	return newVolcStartVoiceChatProvider(config)
}

func stopVoiceProvider(config mojingconfig.Config) StopVoiceChatProvider {
	testState.RLock()
	provider := testState.stopProvider
	testState.RUnlock()
	if provider != nil {
		return provider
	}
	return newVolcStartVoiceChatProvider(config)
}

func generateRoomID(audioCodec, deviceID, roomRecordID string) string {
	codec := strings.ToUpper(shared.FirstText(audioCodec, "OPUS"))
	return codec + "Room" + shared.HashShort(deviceID) + shared.HashShort(roomRecordID)
}
