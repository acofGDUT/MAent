package rtc

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	_ "hotgo/internal/logic/mojing/device"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/logic/mojinginfra/devicemqtt"
	"hotgo/internal/model/mojingconfig"
	"hotgo/internal/service"
)

const rtcIdleIntegrationDatabasePrefix = "hotgo_it_"

type timedRTCPublish struct {
	At      time.Time
	Message devicemqtt.Message
}

type timelineRTCPublisher struct {
	mu            sync.Mutex
	messages      []timedRTCPublish
	notifications chan timedRTCPublish
	failCommand   string
}

func newTimelineRTCPublisher() *timelineRTCPublisher {
	return &timelineRTCPublisher{notifications: make(chan timedRTCPublish, 64)}
}

func (p *timelineRTCPublisher) Publish(_ context.Context, message devicemqtt.Message) error {
	published := timedRTCPublish{At: time.Now(), Message: message}
	p.mu.Lock()
	p.messages = append(p.messages, published)
	p.mu.Unlock()
	p.notifications <- published
	if g.NewVar(message.Payload).Map()["cmd"] == p.failCommand {
		return errors.New("forced MQTT publish failure")
	}
	return nil
}

func (*timelineRTCPublisher) Check(context.Context) error { return nil }

func (p *timelineRTCPublisher) snapshot() []timedRTCPublish {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]timedRTCPublish(nil), p.messages...)
}

type rtcIdleTestDevice struct {
	DeviceID string
	UserID   string
	MQTTKey  string
}

func TestExpireIdleRoomsSelectionAndIdempotency(t *testing.T) {
	ctx := configureRTCIdleIntegrationDB(t)
	device := insertRTCIdleTestDevice(t, ctx)
	publisher := newTimelineRTCPublisher()
	restorePublisher := devicemqtt.SetPublisherForTest(publisher)
	t.Cleanup(restorePublisher)

	idleNeverActive := insertRTCIdleTestRoom(t, ctx, device, "idle-never-active", 11*time.Minute, nil)
	idleOldCallback := insertRTCIdleTestRoom(t, ctx, device, "idle-old-callback", 11*time.Minute, nil)
	insertRTCIdleTestCallback(t, ctx, device, idleOldCallback, 11*time.Minute)
	recentCallback := insertRTCIdleTestRoom(t, ctx, device, "recent-callback", 11*time.Minute, nil)
	insertRTCIdleTestCallback(t, ctx, device, recentCallback, time.Minute)
	youngRoom := insertRTCIdleTestRoom(t, ctx, device, "young-room", 9*time.Minute, nil)
	dueAt := time.Now().Add(-time.Minute)
	dueRoom := insertRTCIdleTestRoom(t, ctx, device, "duration-due", 11*time.Minute, &dueAt)
	futureAt := time.Now().Add(20 * time.Minute)
	idleBeforeDuration := insertRTCIdleTestRoom(t, ctx, device, "idle-before-duration", 11*time.Minute, &futureAt)

	count, err := New().ExpireIdleRooms(ctx, 10*time.Minute, 100)
	if err != nil {
		t.Fatalf("ExpireIdleRooms: %v", err)
	}
	if count != 3 {
		t.Fatalf("ExpireIdleRooms count=%d, want 3", count)
	}
	messages := publisher.snapshot()
	if len(messages) != 3 {
		t.Fatalf("MQTT messages=%d, want 3", len(messages))
	}
	wantIdleRooms := map[string]bool{
		idleNeverActive:    true,
		idleOldCallback:    true,
		idleBeforeDuration: true,
	}
	for _, published := range messages {
		payload := g.NewVar(published.Message.Payload).Map()
		data := g.NewVar(payload["data"]).Map()
		roomID := g.NewVar(data["room_id"]).String()
		if payload["cmd"] != "leaveRoom" || data["reason"] != "room_idle_timeout" || !wantIdleRooms[roomID] {
			t.Fatalf("unexpected idle MQTT payload=%#v", payload)
		}
		delete(wantIdleRooms, roomID)
	}
	if len(wantIdleRooms) != 0 {
		t.Fatalf("idle rooms not dispatched=%v", wantIdleRooms)
	}

	assertRTCIdleRoomStatus(t, ctx, idleNeverActive, "closing")
	assertRTCIdleRoomStatus(t, ctx, idleOldCallback, "closing")
	assertRTCIdleRoomStatus(t, ctx, idleBeforeDuration, "closing")
	assertRTCIdleRoomStatus(t, ctx, recentCallback, "active")
	assertRTCIdleRoomStatus(t, ctx, youngRoom, "active")
	assertRTCIdleRoomStatus(t, ctx, dueRoom, "active")

	count, err = New().ExpireIdleRooms(ctx, 10*time.Minute, 100)
	if err != nil || count != 0 || len(publisher.snapshot()) != 3 {
		t.Fatalf("second idle sweep count/messages/err=%d/%d/%v, want 0/3/nil", count, len(publisher.snapshot()), err)
	}

	count, err = New().ExpireDueRooms(ctx, 100)
	if err != nil || count != 1 || len(publisher.snapshot()) != 4 {
		t.Fatalf("duration sweep count/messages/err=%d/%d/%v, want 1/4/nil", count, len(publisher.snapshot()), err)
	}
	durationPayload := g.NewVar(publisher.snapshot()[3].Message.Payload).Map()
	if data := g.NewVar(durationPayload["data"]).Map(); durationPayload["cmd"] != "leaveRoom" || data["room_id"] != dueRoom || data["reason"] != "room_duration_reached" {
		t.Fatalf("duration MQTT payload=%#v", durationPayload)
	}

	commandSources, err := mojingdb.DB().GetAll(ctx, `
		select source, request_params->>'reason' as reason, count(*) as count
		from backend.device_commands
		group by source, request_params->>'reason'
		order by reason
	`)
	if err != nil {
		t.Fatalf("query command sources: %v", err)
	}
	commandCounts := map[string]int{}
	for _, row := range commandSources {
		if row["source"].String() != "system" {
			t.Fatalf("command source=%q, want system", row["source"].String())
		}
		commandCounts[row["reason"].String()] = row["count"].Int()
	}
	if commandCounts["room_idle_timeout"] != 3 || commandCounts["room_duration_reached"] != 1 {
		t.Fatalf("command counts=%#v, want idle=3 duration=1", commandCounts)
	}
}

func TestAgentDelayAndRTCIdleTogether(t *testing.T) {
	ctx := configureRTCIdleIntegrationDB(t)
	agentDevice := insertRTCIdleTestDevice(t, ctx)
	idleDevice := insertRTCIdleTestDevice(t, ctx)
	idleRoom := insertRTCIdleTestRoom(t, ctx, idleDevice, "joint-idle", 11*time.Minute, nil)
	publisher := newTimelineRTCPublisher()
	restorePublisher := devicemqtt.SetPublisherForTest(publisher)
	t.Cleanup(restorePublisher)
	stopProvider := &fakeStopVoiceProvider{}
	restoreStopProvider := SetStopVoiceChatProviderForTest(stopProvider)
	t.Cleanup(restoreStopProvider)
	restoreConfig := SetConfigForTest(mojingconfig.Config{VolcRTC: mojingconfig.VolcRTCConfig{AppID: "rtc-local-it"}})
	t.Cleanup(restoreConfig)

	agentCommandID := "cmd_agent_joint_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	agentStartedAt := time.Now()
	agentResult := make(chan g.Map, 1)
	agentErr := make(chan error, 1)
	go func() {
		result, err := service.MojingDevice().AgentDeviceCommand(ctx, g.Map{
			"device_id":  agentDevice.DeviceID,
			"command_id": agentCommandID,
			"command":    "light_brightness_set",
			"params":     g.Map{"percentage": 35},
		}, service.MojingRequestContext{TraceID: "trace-agent-joint"})
		if err != nil {
			agentErr <- err
			return
		}
		agentResult <- result
	}()

	time.Sleep(50 * time.Millisecond)
	rtcStartedAt := time.Now()
	count, err := New().ExpireIdleRooms(ctx, 10*time.Minute, 100)
	if err != nil || count != 1 {
		t.Fatalf("ExpireIdleRooms count/err=%d/%v, want 1/nil", count, err)
	}
	first := receiveRTCPublishBefore(t, publisher.notifications, time.Second)
	firstPayload := g.NewVar(first.Message.Payload).Map()
	firstData := g.NewVar(firstPayload["data"]).Map()
	if firstPayload["cmd"] != "leaveRoom" || firstData["room_id"] != idleRoom {
		t.Fatalf("first MQTT payload=%#v, want RTC leaveRoom", firstPayload)
	}
	rtcElapsed := first.At.Sub(rtcStartedAt)
	if rtcElapsed >= time.Second {
		t.Fatalf("RTC idle MQTT delay=%s, want less than 1s", rtcElapsed)
	}
	ackRTCCommand(t, ctx, idleDevice, firstPayload)
	assertRTCIdleRoomStatus(t, ctx, idleRoom, "closed")

	noAgentBefore := time.Until(agentStartedAt.Add(1800 * time.Millisecond))
	if noAgentBefore > 0 {
		select {
		case early := <-publisher.notifications:
			t.Fatalf("Agent MQTT published too early after %s: %#v", early.At.Sub(agentStartedAt), early.Message.Payload)
		case <-time.After(noAgentBefore):
		}
	}
	agentPublished := receiveRTCPublishBefore(t, publisher.notifications, time.Until(agentStartedAt.Add(5*time.Second)))
	agentPayload := g.NewVar(agentPublished.Message.Payload).Map()
	if agentPayload["cmd"] != "light_brightness_set" || g.NewVar(agentPayload["command_id"]).String() != agentCommandID {
		t.Fatalf("Agent MQTT payload=%#v", agentPayload)
	}
	agentElapsed := agentPublished.At.Sub(agentStartedAt)
	if agentElapsed < 2*time.Second {
		t.Fatalf("Agent MQTT published after %s, want at least 2s", agentElapsed)
	}
	t.Logf("joint timing: RTC idle MQTT=%s, Agent MQTT=%s", rtcElapsed, agentElapsed)
	ackRTCCommand(t, ctx, agentDevice, agentPayload)

	select {
	case err := <-agentErr:
		t.Fatalf("AgentDeviceCommand: %v", err)
	case result := <-agentResult:
		if result["status"] != "ack_success" {
			t.Fatalf("Agent result=%#v, want ack_success", result)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("AgentDeviceCommand did not return after ACK")
	}

	rows, err := mojingdb.DB().GetAll(ctx, `select command_id, source from backend.device_commands order by created_at`)
	if err != nil || len(rows) != 2 {
		t.Fatalf("command rows/err=%#v/%v", rows, err)
	}
	sources := map[string]string{}
	for _, row := range rows {
		sources[row["command_id"].String()] = row["source"].String()
	}
	if sources[agentCommandID] != "agent" {
		t.Fatalf("Agent command source=%q, want agent", sources[agentCommandID])
	}
	if stopProvider.payload["RoomId"] != idleRoom {
		t.Fatalf("StopVoiceChat payload=%#v, want room=%s", stopProvider.payload, idleRoom)
	}
}

func TestAgentCommandCancellationDuringDelayDoesNotPublishOrPersist(t *testing.T) {
	ctx := configureRTCIdleIntegrationDB(t)
	device := insertRTCIdleTestDevice(t, ctx)
	publisher := newTimelineRTCPublisher()
	restorePublisher := devicemqtt.SetPublisherForTest(publisher)
	t.Cleanup(restorePublisher)

	commandID := "cmd_agent_cancel_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	commandCtx, cancel := context.WithCancel(ctx)
	errCh := make(chan error, 1)
	go func() {
		_, err := service.MojingDevice().AgentDeviceCommand(commandCtx, g.Map{
			"device_id":  device.DeviceID,
			"command_id": commandID,
			"command":    "light_brightness_set",
			"params":     g.Map{"percentage": 35},
		}, service.MojingRequestContext{})
		errCh <- err
	}()
	time.Sleep(200 * time.Millisecond)
	cancel()

	select {
	case err := <-errCh:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("AgentDeviceCommand error=%v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("AgentDeviceCommand did not stop after cancellation")
	}
	if len(publisher.snapshot()) != 0 {
		t.Fatalf("MQTT messages=%d, want 0", len(publisher.snapshot()))
	}
	commandCount, err := mojingdb.DB().GetValue(ctx, `select count(*) from backend.device_commands where command_id=$1`, commandID)
	if err != nil || commandCount.Int() != 0 {
		t.Fatalf("persisted command count/err=%d/%v, want 0/nil", commandCount.Int(), err)
	}
}

func TestExpireIdleRoomsConcurrentSweepPublishesOnce(t *testing.T) {
	ctx := configureRTCIdleIntegrationDB(t)
	device := insertRTCIdleTestDevice(t, ctx)
	roomID := insertRTCIdleTestRoom(t, ctx, device, "concurrent-idle", 11*time.Minute, nil)
	publisher := newTimelineRTCPublisher()
	restorePublisher := devicemqtt.SetPublisherForTest(publisher)
	t.Cleanup(restorePublisher)

	start := make(chan struct{})
	errs := make(chan error, 8)
	var workers sync.WaitGroup
	for i := 0; i < 8; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-start
			_, err := New().ExpireIdleRooms(ctx, 10*time.Minute, 100)
			errs <- err
		}()
	}
	close(start)
	workers.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent ExpireIdleRooms: %v", err)
		}
	}
	if messages := publisher.snapshot(); len(messages) != 1 {
		t.Fatalf("concurrent MQTT messages=%d, want 1", len(messages))
	}
	commandCount, err := mojingdb.DB().GetValue(ctx, `select count(*) from backend.device_commands where request_params->>'room_id'=$1`, roomID)
	if err != nil || commandCount.Int() != 1 {
		t.Fatalf("concurrent command count/err=%d/%v, want 1/nil", commandCount.Int(), err)
	}
}

func TestExpireIdleRoomsPublishFailureClosesCloudRoom(t *testing.T) {
	ctx := configureRTCIdleIntegrationDB(t)
	device := insertRTCIdleTestDevice(t, ctx)
	roomID := insertRTCIdleTestRoom(t, ctx, device, "publish-failure", 11*time.Minute, nil)
	publisher := newTimelineRTCPublisher()
	publisher.failCommand = "leaveRoom"
	restorePublisher := devicemqtt.SetPublisherForTest(publisher)
	t.Cleanup(restorePublisher)
	stopProvider := &fakeStopVoiceProvider{}
	restoreStopProvider := SetStopVoiceChatProviderForTest(stopProvider)
	t.Cleanup(restoreStopProvider)
	restoreConfig := SetConfigForTest(mojingconfig.Config{VolcRTC: mojingconfig.VolcRTCConfig{AppID: "rtc-local-it"}})
	t.Cleanup(restoreConfig)

	count, err := New().ExpireIdleRooms(ctx, 10*time.Minute, 100)
	if err == nil || count != 0 {
		t.Fatalf("ExpireIdleRooms count/err=%d/%v, want 0/error", count, err)
	}
	assertRTCIdleRoomStatus(t, ctx, roomID, "closed")
	status, queryErr := mojingdb.DB().GetValue(ctx, `select status from backend.device_commands where request_params->>'room_id'=$1`, roomID)
	if queryErr != nil || status.String() != "publish_failed" {
		t.Fatalf("command status/err=%q/%v, want publish_failed/nil", status.String(), queryErr)
	}
	if stopProvider.payload["RoomId"] != roomID {
		t.Fatalf("StopVoiceChat payload=%#v, want room=%s", stopProvider.payload, roomID)
	}
}

func configureRTCIdleIntegrationDB(t *testing.T) context.Context {
	t.Helper()
	if os.Getenv("MOJING_LOCAL_IT") != "1" {
		t.Skip("set MOJING_LOCAL_IT=1 to run isolated PostgreSQL integration tests")
	}
	host := strings.TrimSpace(os.Getenv("MOJING_LOCAL_IT_HOST"))
	if host == "" {
		host = "127.0.0.1"
	}
	if host != "127.0.0.1" && host != "localhost" && host != "::1" {
		t.Fatalf("refusing non-local integration database host %q", host)
	}
	database := strings.TrimSpace(os.Getenv("MOJING_LOCAL_IT_DATABASE"))
	if !strings.HasPrefix(database, rtcIdleIntegrationDatabasePrefix) {
		t.Fatalf("integration database %q must start with %q", database, rtcIdleIntegrationDatabasePrefix)
	}
	port := strings.TrimSpace(os.Getenv("MOJING_LOCAL_IT_PORT"))
	if port == "" {
		port = "55432"
	}
	user := strings.TrimSpace(os.Getenv("MOJING_LOCAL_IT_USER"))
	if user == "" {
		user = "postgres"
	}
	if err := gdb.SetConfigGroup(mojingdb.Group, gdb.ConfigGroup{{
		Type: "pgsql", Host: host, Port: port, User: user,
		Pass: os.Getenv("MOJING_LOCAL_IT_PASSWORD"), Name: database, Extra: "sslmode=disable",
	}}); err != nil {
		t.Fatalf("configure local integration DB: %v", err)
	}
	ctx := context.Background()
	statements := []string{
		`drop schema if exists backend cascade`,
		`create schema backend`,
		`create table backend.devices (
			id uuid primary key, device_code text not null unique,
			lifecycle_status text not null default 'activated',
			created_at timestamptz not null default now(), updated_at timestamptz not null default now(),
			deleted boolean not null default false
		)`,
		`create table backend.user_device_bindings (
			id uuid primary key, user_id uuid not null, device_id uuid not null,
			status text not null default 'active', bound_at timestamptz not null default now(),
			created_at timestamptz not null default now(), updated_at timestamptz not null default now(),
			deleted boolean not null default false
		)`,
		`create table backend.device_mqtt_credentials (
			id uuid primary key, device_id uuid not null, mqtt_device_key text not null,
			credential_status text not null default 'active',
			created_at timestamptz not null default now(), updated_at timestamptz not null default now(),
			deleted boolean not null default false
		)`,
		`create table backend.device_state_current (
			id uuid primary key, device_id uuid not null, online_state text not null default 'unknown',
			mqtt_state text not null default 'unknown', last_message_at timestamptz,
			volume_percent integer, brightness_percent integer, color_temp_percent integer,
			created_at timestamptz not null default now(), updated_at timestamptz not null default now(),
			deleted boolean not null default false
		)`,
		`create unique index uq_device_state_current_device on backend.device_state_current(device_id) where deleted=false`,
		`create table backend.media_assets (
			id uuid primary key, media_url text, deleted boolean not null default false
		)`,
		`create table backend.device_rtc_rooms (
			id uuid primary key, device_id uuid not null, user_id uuid, room_id text not null, task_id text not null,
			rtc_user_id text not null, bot_user_id text not null, token_expires_at timestamptz, auto_leave_at timestamptz,
			room_status text not null default 'active', start_status text not null default 'started',
			start_response jsonb not null default '{}'::jsonb, last_error_code text, last_error_message text,
			ended_at timestamptz, created_at timestamptz not null default now(), updated_at timestamptz not null default now(),
			deleted boolean not null default false
		)`,
		`create index idx_device_rtc_rooms_active on backend.device_rtc_rooms(device_id, created_at desc) where deleted=false and room_status='active'`,
		`create table backend.device_rtc_callback_events (
			id uuid primary key, rtc_room_id uuid not null, device_id uuid not null, user_id uuid,
			room_id text not null, task_id text not null, event_kind text not null, payload_sha256 text not null,
			payload jsonb not null default '{}'::jsonb, received_at timestamptz not null default now(),
			created_at timestamptz not null default now(), updated_at timestamptz not null default now(),
			deleted boolean not null default false
		)`,
		`create index idx_device_rtc_callback_events_room on backend.device_rtc_callback_events(room_id, received_at desc) where deleted=false`,
		`create table backend.device_commands (
			id uuid primary key, command_id text not null, device_id uuid not null, user_id uuid,
			source text not null, command_name text not null, request_params jsonb not null default '{}'::jsonb,
			response_payload jsonb not null default '{}'::jsonb, status text not null,
			mqtt_topic text, mqtt_qos integer, published_at timestamptz, acked_at timestamptz, timeout_at timestamptz,
			error_code text, error_message text, trace_id text, owner_instance text,
			result_type text, result_asset_id uuid, result_ready boolean not null default false,
			created_at timestamptz not null default now(), updated_at timestamptz not null default now(),
			deleted boolean not null default false
		)`,
		`create unique index uq_device_commands_command_id on backend.device_commands(command_id) where deleted=false`,
	}
	for _, statement := range statements {
		if _, err := mojingdb.DB().Exec(ctx, statement); err != nil {
			t.Fatalf("initialize local integration schema: %v\nSQL: %s", err, statement)
		}
	}
	return ctx
}

func insertRTCIdleTestDevice(t *testing.T, ctx context.Context) rtcIdleTestDevice {
	t.Helper()
	device := rtcIdleTestDevice{
		DeviceID: uuid.NewString(), UserID: uuid.NewString(),
		MQTTKey: "rtc-it-" + strings.ReplaceAll(uuid.NewString(), "-", ""),
	}
	if _, err := mojingdb.DB().Exec(ctx, `insert into backend.devices(id,device_code) values($1,$2)`, device.DeviceID, "rtc-it-device-"+device.DeviceID); err != nil {
		t.Fatalf("insert RTC idle test device: %v", err)
	}
	if _, err := mojingdb.DB().Exec(ctx, `insert into backend.user_device_bindings(id,user_id,device_id) values($1,$2,$3)`, uuid.NewString(), device.UserID, device.DeviceID); err != nil {
		t.Fatalf("insert RTC idle test binding: %v", err)
	}
	if _, err := mojingdb.DB().Exec(ctx, `insert into backend.device_mqtt_credentials(id,device_id,mqtt_device_key) values($1,$2,$3)`, uuid.NewString(), device.DeviceID, device.MQTTKey); err != nil {
		t.Fatalf("insert RTC idle test MQTT credential: %v", err)
	}
	return device
}

func insertRTCIdleTestRoom(t *testing.T, ctx context.Context, device rtcIdleTestDevice, label string, age time.Duration, autoLeaveAt *time.Time) string {
	t.Helper()
	roomRecordID := uuid.NewString()
	roomID := "G711ARoom" + strings.ReplaceAll(uuid.NewString(), "-", "")
	taskID := "task_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := mojingdb.DB().Exec(ctx, `
		insert into backend.device_rtc_rooms
		  (id,device_id,user_id,room_id,task_id,rtc_user_id,bot_user_id,auto_leave_at,created_at)
		values ($1,$2,$3,$4,$5,$6,$7,$8,now()-($9 * interval '1 second'))
	`, roomRecordID, device.DeviceID, device.UserID, roomID, taskID, "rtc-user-"+label, "rtc-bot-"+label, autoLeaveAt, int64(age/time.Second)); err != nil {
		t.Fatalf("insert RTC idle test room %s: %v", label, err)
	}
	return roomID
}

func insertRTCIdleTestCallback(t *testing.T, ctx context.Context, device rtcIdleTestDevice, roomID string, age time.Duration) {
	t.Helper()
	room, err := mojingdb.DB().GetOne(ctx, `select id::text as id,task_id from backend.device_rtc_rooms where room_id=$1`, roomID)
	if err != nil || room.IsEmpty() {
		t.Fatalf("query callback room %s: %v", roomID, err)
	}
	if _, err := mojingdb.DB().Exec(ctx, `
		insert into backend.device_rtc_callback_events
		  (id,rtc_room_id,device_id,user_id,room_id,task_id,event_kind,payload_sha256,received_at)
		values ($1,$2,$3,$4,$5,$6,'status',$7,now()-($8 * interval '1 second'))
	`, uuid.NewString(), room["id"].String(), device.DeviceID, device.UserID, roomID, room["task_id"].String(), strings.ReplaceAll(uuid.NewString(), "-", ""), int64(age/time.Second)); err != nil {
		t.Fatalf("insert RTC idle callback: %v", err)
	}
}

func assertRTCIdleRoomStatus(t *testing.T, ctx context.Context, roomID, want string) {
	t.Helper()
	status, err := mojingdb.DB().GetValue(ctx, `select room_status from backend.device_rtc_rooms where room_id=$1`, roomID)
	if err != nil || status.String() != want {
		t.Fatalf("room %s status/err=%q/%v, want %q/nil", roomID, status.String(), err, want)
	}
}

func receiveRTCPublishBefore(t *testing.T, notifications <-chan timedRTCPublish, timeout time.Duration) timedRTCPublish {
	t.Helper()
	if timeout <= 0 {
		t.Fatal("MQTT publish deadline already elapsed")
	}
	select {
	case published := <-notifications:
		return published
	case <-time.After(timeout):
		t.Fatalf("MQTT publish not received within %s", timeout)
		return timedRTCPublish{}
	}
}

func ackRTCCommand(t *testing.T, ctx context.Context, device rtcIdleTestDevice, payload g.Map) {
	t.Helper()
	if _, err := service.MojingDevice().MQTTCommandResponse(ctx, g.Map{
		"mqtt_device_key": device.MQTTKey,
		"command_id":      g.NewVar(payload["command_id"]).String(),
		"command":         g.NewVar(payload["cmd"]).String(),
		"status":          "success",
		"result":          g.Map{},
		"timestamp":       time.Now().UnixMilli(),
	}, service.MojingRequestContext{TraceID: fmt.Sprintf("trace-ack-%s", device.DeviceID)}); err != nil {
		t.Fatalf("ack command %s: %v", payload["command_id"], err)
	}
}
