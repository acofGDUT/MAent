package device

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
)

func TestExpireDeviceCommandsMarksOnlyPastDueWaitingCommands(t *testing.T) {
	ctx := context.Background()
	configureSmokeDB(t, ctx)
	deviceID := uuid.NewString()
	expiredCommandID := "cmd-timeout-expired-" + deviceID[:8]
	freshCommandID := "cmd-timeout-fresh-" + deviceID[:8]
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.devices
		  (id, device_code, device_type, hardware_model, firmware_channel, lifecycle_status)
		values ($1, $2, 'mojing_mirror', 'mirror-v1', 'stable', 'activated')
	`, deviceID, "timeout-device-"+deviceID[:8])
	if err != nil {
		t.Fatalf("insert device: %v", err)
	}
	_, err = mojingdb.DB().Exec(ctx, `
		insert into backend.device_commands
		  (id, command_id, device_id, source, command_name, request_params, response_payload,
		   status, mqtt_topic, mqtt_qos, published_at, timeout_at, trace_id)
		values
		  ($1,$2,$3,'test','volume_set','{"percentage":35}'::jsonb,'{}'::jsonb,
		   'sent','test/topic',1,now() - interval '20 seconds',now() - interval '1 second','trace-timeout-expired'),
		  ($4,$5,$3,'test','volume_set','{"percentage":36}'::jsonb,'{}'::jsonb,
		   'sent','test/topic',1,now(),now() + interval '15 seconds','trace-timeout-fresh')
	`, uuid.NewString(), expiredCommandID, deviceID, uuid.NewString(), freshCommandID)
	if err != nil {
		t.Fatalf("insert commands: %v", err)
	}
	t.Cleanup(func() {
		_, _ = mojingdb.DB().Exec(context.Background(), `delete from backend.device_commands where device_id = $1`, deviceID)
		_, _ = mojingdb.DB().Exec(context.Background(), `delete from backend.devices where id = $1`, deviceID)
	})

	count, err := New().ExpireDeviceCommands(ctx, 100)
	if err != nil {
		t.Fatalf("expire commands: %v", err)
	}
	if count < 1 {
		t.Fatalf("expired count = %d, want at least the inserted expired command", count)
	}
	records, err := mojingdb.DB().GetAll(ctx, `
		select command_id, status, error_code, acked_at
		from backend.device_commands
		where command_id in ($1,$2)
		order by command_id
	`, expiredCommandID, freshCommandID)
	if err != nil {
		t.Fatalf("query commands: %v", err)
	}
	states := map[string]string{}
	for _, record := range records {
		states[record["command_id"].String()] = record["status"].String()
		if record["command_id"].String() == expiredCommandID {
			if record["error_code"].String() != "DEVICE_COMMAND_TIMEOUT" || record["acked_at"].IsNil() {
				t.Fatalf("expired record = %#v", record)
			}
		}
	}
	if states[expiredCommandID] != "timeout" || states[freshCommandID] != "sent" {
		t.Fatalf("states = %#v at %s", states, time.Now())
	}
}

func TestExpireDevicePresenceMarksOnlyFifteenMinuteStaleOnlineDevices(t *testing.T) {
	ctx := context.Background()
	configureSmokeDB(t, ctx)
	staleDevice := uuid.NewString()
	freshDevice := uuid.NewString()
	for _, item := range []struct{ id, code string }{{staleDevice, "stale-" + staleDevice[:8]}, {freshDevice, "fresh-" + freshDevice[:8]}} {
		if _, err := mojingdb.DB().Exec(ctx, `insert into backend.devices (id,device_code,device_type,hardware_model,firmware_channel,lifecycle_status) values ($1,$2,'mojing_mirror','mirror-v1','stable','activated')`, item.id, item.code); err != nil {
			t.Fatalf("insert device: %v", err)
		}
	}
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.device_state_current (id,device_id,online_state,mqtt_state,last_message_at)
		values ($1,$2,'online','connected',now()-interval '16 minutes'),
		       ($3,$4,'online','connected',now()-interval '14 minutes')
	`, uuid.NewString(), staleDevice, uuid.NewString(), freshDevice)
	if err != nil {
		t.Fatalf("insert state: %v", err)
	}
	t.Cleanup(func() {
		_, _ = mojingdb.DB().Exec(context.Background(), `delete from backend.device_state_current where device_id in ($1,$2)`, staleDevice, freshDevice)
		_, _ = mojingdb.DB().Exec(context.Background(), `delete from backend.devices where id in ($1,$2)`, staleDevice, freshDevice)
	})

	count, err := New().ExpireDevicePresence(ctx, 15*time.Minute, 100)
	if err != nil {
		t.Fatalf("expire presence: %v", err)
	}
	if count < 1 {
		t.Fatalf("expired count=%d", count)
	}
	rows, _ := mojingdb.DB().GetAll(ctx, `select device_id::text as device_id,online_state,mqtt_state from backend.device_state_current where device_id in ($1,$2)`, staleDevice, freshDevice)
	states := map[string]string{}
	for _, row := range rows {
		states[row["device_id"].String()] = row["online_state"].String() + "/" + row["mqtt_state"].String()
	}
	if states[staleDevice] != "offline/disconnected" || states[freshDevice] != "online/connected" {
		t.Fatalf("states=%#v", states)
	}
}
