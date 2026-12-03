package device

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/logic/mojinginfra/devicemqtt"
)

type countingDevicePublisher struct{ messages []devicemqtt.Message }

func (p *countingDevicePublisher) Publish(_ context.Context, message devicemqtt.Message) error {
	p.messages = append(p.messages, message)
	return nil
}

func (p *countingDevicePublisher) Check(context.Context) error { return nil }

func TestCreateCommandReusesCallerCommandIDWithoutRepublish(t *testing.T) {
	ctx := context.Background()
	deviceID := insertCommandTestDevice(t, ctx)
	publisher := &countingDevicePublisher{}
	restore := devicemqtt.SetPublisherForTest(publisher)
	t.Cleanup(restore)
	commandID := "app-command-" + deviceID[:8]

	first, err := New().(*sMojingDevice).createCommand(ctx, commandID, deviceID, "", "app", "volume_set", g.Map{"percentage": 35}, "trace-first", true)
	if err != nil {
		t.Fatalf("first create: %v", err)
	}
	second, err := New().(*sMojingDevice).createCommand(ctx, commandID, deviceID, "", "app", "volume_set", g.Map{"percentage": 35}, "trace-retry", true)
	if err != nil {
		t.Fatalf("retry create: %v", err)
	}
	if first.ID != second.ID || first.CommandID != second.CommandID {
		t.Fatalf("first=%#v second=%#v", first, second)
	}
	if len(publisher.messages) != 1 {
		t.Fatalf("published=%d, want 1", len(publisher.messages))
	}
}

func TestFailedAndLateResponsesDoNotChangeCurrentValues(t *testing.T) {
	ctx := context.Background()
	deviceID := insertCommandTestDevice(t, ctx)
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.device_state_current (id, device_id, online_state, mqtt_state, volume_percent, last_message_at)
		values ($1,$2,'online','connected',20,now())
	`, uuid.NewString(), deviceID)
	if err != nil {
		t.Fatalf("insert state: %v", err)
	}

	failedID := "failed-command-" + deviceID[:8]
	lateID := "late-command-" + deviceID[:8]
	alreadyTimedOutID := "already-timeout-" + deviceID[:8]
	_, err = mojingdb.DB().Exec(ctx, `
		insert into backend.device_commands
		  (id,command_id,device_id,source,command_name,request_params,response_payload,status,timeout_at)
		values
		  ($1,$2,$3,'test','volume_set','{"percentage":99}'::jsonb,'{}'::jsonb,'sent',now()+interval '15 seconds'),
		  ($4,$5,$3,'test','volume_set','{"percentage":99}'::jsonb,'{}'::jsonb,'sent',now()-interval '1 second'),
		  ($6,$7,$3,'test','volume_set','{"percentage":99}'::jsonb,'{}'::jsonb,'timeout',now()-interval '2 seconds')
	`, uuid.NewString(), failedID, deviceID, uuid.NewString(), lateID, uuid.NewString(), alreadyTimedOutID)
	if err != nil {
		t.Fatalf("insert commands: %v", err)
	}

	failed, err := New().(*sMojingDevice).applyCommandResponse(ctx, "test-key-"+deviceID[:8], failedID, "volume_set", "failed", "speaker busy", g.Map{"current_volume": 99}, time.Now().UnixMilli())
	if err != nil {
		t.Fatalf("failed response: %v", err)
	}
	late, err := New().(*sMojingDevice).applyCommandResponse(ctx, "test-key-"+deviceID[:8], lateID, "volume_set", "success", "", g.Map{"current_volume": 99}, time.Now().UnixMilli())
	if err != nil {
		t.Fatalf("late response: %v", err)
	}
	alreadyTimedOut, err := New().(*sMojingDevice).applyCommandResponse(ctx, "test-key-"+deviceID[:8], alreadyTimedOutID, "volume_set", "success", "", g.Map{"current_volume": 99}, time.Now().UnixMilli())
	if err != nil {
		t.Fatalf("response after timeout worker: %v", err)
	}
	state, _ := mojingdb.DB().GetOne(ctx, `select volume_percent from backend.device_state_current where device_id=$1`, deviceID)
	if failed["status"] != "ack_failed" || late["status"] != "timeout" || !g.NewVar(late["late"]).Bool() || !g.NewVar(alreadyTimedOut["late"]).Bool() || state["volume_percent"].Int() != 20 {
		t.Fatalf("failed=%#v late=%#v alreadyTimedOut=%#v state=%#v", failed, late, alreadyTimedOut, state)
	}
}

func TestAgentWaitReturnsCompletedCaptureWithoutSecondGET(t *testing.T) {
	ctx := context.Background()
	deviceID := insertCommandTestDevice(t, ctx)
	commandRecordID := uuid.NewString()
	commandID := "agent-photo-" + deviceID[:8]
	assetID := uuid.NewString()
	photoURL := "https://hotgo-test.onrunlab.com/media/captures/" + commandID
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.device_commands
		  (id,command_id,device_id,source,command_name,request_params,response_payload,status)
		values ($1,$2,$3,'agent','capture_photo','{"quality":"medium"}'::jsonb,
		        '{"status":"success"}'::jsonb,'ack_success')
	`, commandRecordID, commandID, deviceID)
	if err == nil {
		_, err = mojingdb.DB().Exec(ctx, `
			insert into backend.media_assets
			  (id,device_id,source_command_id,source_type,media_type,object_key,media_url,mime_type,quality,upload_status,access_policy)
			values ($1,$2,$3,'hardware_capture','image',$4,$5,'image/jpeg','medium','uploaded','agent_internal')
		`, assetID, deviceID, commandRecordID, "hardware/capture/"+deviceID+"/"+commandID+".jpg", photoURL)
	}
	if err == nil {
		_, err = mojingdb.DB().Exec(ctx, `update backend.device_commands set result_type='image',result_asset_id=$2,result_ready=true,result_at=now() where id=$1`, commandRecordID, assetID)
	}
	if err != nil {
		t.Fatalf("insert agent capture fixtures: %v", err)
	}
	t.Cleanup(func() {
		_, _ = mojingdb.DB().Exec(context.Background(), `delete from backend.media_assets where id=$1`, assetID)
	})
	result, err := New().(*sMojingDevice).waitAgentCommandResult(ctx, deviceID, commandID, "capture_photo", "trace-agent-photo")
	if err != nil {
		t.Fatalf("waitAgentCommandResult: %v", err)
	}
	if result["status"] != "ack_success" || result["photo_url"] != photoURL || !g.NewVar(result["result_ready"]).Bool() {
		t.Fatalf("result=%#v", result)
	}
	if _, exists := result["photo_id"]; exists {
		t.Fatalf("result contains redundant photo_id: %#v", result)
	}
}

func TestAgentWaitReturnsOnlyAfterOrdinaryCommandAck(t *testing.T) {
	ctx := context.Background()
	deviceID := insertCommandTestDevice(t, ctx)
	commandID := "agent-volume-" + deviceID[:8]
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.device_commands
		  (id,command_id,device_id,source,command_name,request_params,response_payload,status)
		values ($1,$2,$3,'agent','volume_set','{"percentage":35}'::jsonb,
		        '{"status":"success","result":{"current_volume":35}}'::jsonb,'ack_success')
	`, uuid.NewString(), commandID, deviceID)
	if err != nil {
		t.Fatalf("insert agent command fixture: %v", err)
	}
	result, err := New().(*sMojingDevice).waitAgentCommandResult(ctx, deviceID, commandID, "volume_set", "trace-agent-volume")
	if err != nil {
		t.Fatalf("waitAgentCommandResult: %v", err)
	}
	if result["status"] != "ack_success" || result["command"] != "volume_set" {
		t.Fatalf("result=%#v", result)
	}
}

func TestAgentCommandCatalogUsesCurrentMQTTCommands(t *testing.T) {
	for _, command := range []string{
		"volume_up", "volume_down", "volume_set", "capture_photo", "light_color_temp",
		"light_brightness_up", "light_brightness_down", "light_brightness_set",
		"light_preset_mode", "set_idle_timeout", "leaveRoom",
	} {
		if !isAgentDeviceCommand(command) {
			t.Fatalf("command %q should be available to Agent", command)
		}
	}
	for _, command := range []string{"notification", "firmware_update", "user_unbind", "refreshCredential"} {
		if isAgentDeviceCommand(command) {
			t.Fatalf("command %q must not be available to Agent", command)
		}
	}
}

func TestAgentMQTTPublishDelayWaitsAndHonorsCancellation(t *testing.T) {
	previousDelay := agentMQTTPublishDelay
	t.Cleanup(func() { agentMQTTPublishDelay = previousDelay })

	agentMQTTPublishDelay = 25 * time.Millisecond
	startedAt := time.Now()
	if err := waitAgentMQTTPublishDelay(context.Background()); err != nil {
		t.Fatalf("waitAgentMQTTPublishDelay: %v", err)
	}
	if elapsed := time.Since(startedAt); elapsed < 20*time.Millisecond {
		t.Fatalf("delay elapsed=%s, want at least 20ms", elapsed)
	}

	agentMQTTPublishDelay = time.Second
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	startedAt = time.Now()
	err := waitAgentMQTTPublishDelay(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled wait error=%v, want context.Canceled", err)
	}
	if elapsed := time.Since(startedAt); elapsed > 100*time.Millisecond {
		t.Fatalf("canceled wait elapsed=%s, want immediate return", elapsed)
	}
}

func TestAgentLeaveRoomResolvesCurrentRoomFromDeviceID(t *testing.T) {
	ctx := context.Background()
	deviceID := insertCommandTestDevice(t, ctx)
	roomRecordID := uuid.NewString()
	roomID := "room-agent-" + deviceID[:8]
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.device_rtc_rooms
		  (id,device_id,room_id,task_id,rtc_user_id,bot_user_id,room_status,start_status)
		values ($1,$2,$3,$4,'agent-user','agent-bot','active','started')
	`, roomRecordID, deviceID, roomID, "task-"+deviceID[:8])
	if err != nil {
		t.Fatalf("insert rtc room: %v", err)
	}
	t.Cleanup(func() {
		_, _ = mojingdb.DB().Exec(context.Background(), `delete from backend.device_rtc_rooms where id=$1`, roomRecordID)
	})

	params, err := New().(*sMojingDevice).prepareAgentCommandParams(ctx, deviceID, "leaveRoom", g.Map{})
	if err != nil {
		t.Fatalf("prepareAgentCommandParams: %v", err)
	}
	if params["room_id"] != roomID || params["reason"] != "agent_user_request" {
		t.Fatalf("params=%#v", params)
	}
}

func insertCommandTestDevice(t *testing.T, ctx context.Context) string {
	t.Helper()
	configureSmokeDB(t, ctx)
	deviceID := uuid.NewString()
	key := "test-key-" + deviceID[:8]
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.devices (id,device_code,device_type,hardware_model,firmware_channel,lifecycle_status)
		values ($1,$2,'mojing_mirror','mirror-v1','stable','activated')
	`, deviceID, "command-test-"+deviceID[:8])
	if err == nil {
		_, err = mojingdb.DB().Exec(ctx, `
		insert into backend.device_mqtt_credentials
		  (id,device_id,provider,region,mqtt_device_key,mqtt_secret_ref,broker_host,broker_port,credential_status)
		values ($1,$2,'baidu-iot','cn-guangzhou',$3,'test-secret-ref','test-broker',1884,'active')
	`, uuid.NewString(), deviceID, key)
	}
	if err != nil {
		t.Fatalf("insert device: %v", err)
	}
	t.Cleanup(func() {
		_, _ = mojingdb.DB().Exec(context.Background(), `delete from backend.device_commands where device_id=$1`, deviceID)
		_, _ = mojingdb.DB().Exec(context.Background(), `delete from backend.device_state_current where device_id=$1`, deviceID)
		_, _ = mojingdb.DB().Exec(context.Background(), `delete from backend.device_mqtt_credentials where device_id=$1`, deviceID)
		_, _ = mojingdb.DB().Exec(context.Background(), `delete from backend.devices where id=$1`, deviceID)
	})
	return deviceID
}
