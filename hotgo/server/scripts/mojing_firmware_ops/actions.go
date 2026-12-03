package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/service"
)

const (
	actionList     = "list"
	actionStatus   = "status"
	actionOTA      = "ota"
	actionArtifact = "artifact"
)

func selectedAction(list, status, ota bool, artifact bool) (string, error) {
	chosen := make([]string, 0, 1)
	if list {
		chosen = append(chosen, actionList)
	}
	if status {
		chosen = append(chosen, actionStatus)
	}
	if ota {
		chosen = append(chosen, actionOTA)
	}
	if artifact {
		chosen = append(chosen, actionArtifact)
	}
	if len(chosen) != 1 {
		return "", errors.New("choose exactly one action: --list, --status, --ota, or --artifact")
	}
	return chosen[0], nil
}

func listReleases(ctx context.Context, hardwareModel, channel string) ([]g.Map, error) {
	if strings.TrimSpace(hardwareModel) == "" || strings.TrimSpace(channel) == "" {
		return nil, errors.New("hardware-model and channel are required")
	}
	rows, err := mojingdb.DB().GetAll(ctx, `
		select id::text as release_id, hardware_model, firmware_channel, version_name, version_code,
		       file_size_bytes as file_size, coalesce(checksum_md5,'') as file_md5,
		       coalesce(checksum_sha256,'') as checksum_sha256, is_latest, release_status
		from backend.firmware_releases
		where hardware_model = $1 and firmware_channel = $2 and release_status = 'released' and deleted = false
		order by version_code desc, released_at desc
	`, hardwareModel, channel)
	if err != nil {
		return nil, err
	}
	out := make([]g.Map, 0, len(rows))
	for _, row := range rows {
		out = append(out, g.Map{
			"release_id":       row["release_id"].String(),
			"hardware_model":   row["hardware_model"].String(),
			"firmware_channel": row["firmware_channel"].String(),
			"version_name":     row["version_name"].String(),
			"version_code":     row["version_code"].Int(),
			"file_size":        row["file_size"].Int64(),
			"file_md5":         row["file_md5"].String(),
			"checksum_sha256":  row["checksum_sha256"].String(),
			"is_latest":        row["is_latest"].Bool(),
			"release_status":   row["release_status"].String(),
		})
	}
	return out, nil
}

func deviceStatus(ctx context.Context, deviceID string) (g.Map, error) {
	deviceID = strings.TrimSpace(deviceID)
	if deviceID == "" {
		return nil, errors.New("device-id is required")
	}
	row, err := mojingdb.DB().GetOne(ctx, `
		select d.id::text as device_id, d.device_code, coalesce(d.device_sn,'') as device_sn,
		       d.hardware_model, d.firmware_channel, d.lifecycle_status,
		       coalesce(d.current_firmware_version,'') as current_version,
		       coalesce(d.current_firmware_version_code,0) as current_version_code,
		       coalesce(d.target_firmware_release_id::text,'') as target_firmware_release_id,
		       coalesce(d.target_firmware_version,'') as target_version,
		       coalesce(d.target_firmware_version_code,0) as target_version_code,
		       d.ota_status, coalesce(d.last_ota_command_id,'') as last_ota_command_id,
		       coalesce(d.last_ota_error_code,'') as last_ota_error_code,
		       coalesce(d.last_ota_error_message,'') as last_ota_error_message,
		       coalesce(c.status,'') as command_status,
		       coalesce(c.response_payload,'{}'::jsonb)::text as response_payload,
		       c.created_at as command_created_at, c.acked_at as command_acked_at,
		       coalesce(st.online_state,'unknown') as online_state,
		       coalesce(st.mqtt_state,'unknown') as mqtt_state,
		       st.last_message_at,
		       (select count(*) from backend.user_device_bindings b where b.device_id=d.id and b.status='active' and b.deleted=false) as active_bindings,
		       (select count(*) from backend.device_mqtt_credentials m where m.device_id=d.id and m.credential_status='active' and m.deleted=false) as active_mqtt,
		       (select count(*) from backend.device_rtc_rooms r where r.device_id=d.id and r.deleted=false and r.room_status in ('active','closing')) as active_rtc_rooms,
		       (select coalesce(l.license_status,'') from backend.device_licenses l where l.device_id=d.id and l.deleted=false order by l.updated_at desc limit 1) as license_status
		from backend.devices d
		left join backend.device_commands c on c.command_id=d.last_ota_command_id and c.deleted=false
		left join lateral (
			select online_state, mqtt_state, last_message_at
			from backend.device_state_current
			where device_id=d.id and deleted=false
			order by updated_at desc
			limit 1
		) st on true
		where d.id=$1 and d.deleted=false
	`, deviceID)
	if err != nil {
		return nil, err
	}
	if row.IsEmpty() {
		return nil, fmt.Errorf("device not found: %s", deviceID)
	}
	payload := map[string]any{}
	if raw := strings.TrimSpace(row["response_payload"].String()); raw != "" {
		_ = json.Unmarshal([]byte(raw), &payload)
	}
	return g.Map{
		"device_id":                  row["device_id"].String(),
		"device_code":                row["device_code"].String(),
		"device_sn":                  row["device_sn"].String(),
		"hardware_model":             row["hardware_model"].String(),
		"firmware_channel":           row["firmware_channel"].String(),
		"lifecycle_status":           row["lifecycle_status"].String(),
		"license_status":             row["license_status"].String(),
		"current_version":            row["current_version"].String(),
		"current_version_code":       row["current_version_code"].Int(),
		"target_firmware_release_id": row["target_firmware_release_id"].String(),
		"target_version":             row["target_version"].String(),
		"target_version_code":        row["target_version_code"].Int(),
		"ota_status":                 row["ota_status"].String(),
		"last_ota_command_id":        row["last_ota_command_id"].String(),
		"last_ota_error_code":        row["last_ota_error_code"].String(),
		"last_ota_error_message":     row["last_ota_error_message"].String(),
		"command_status":             row["command_status"].String(),
		"response_payload":           payload,
		"command_created_at":         shared.ISOTime(row["command_created_at"]),
		"command_acked_at":           shared.ISOTime(row["command_acked_at"]),
		"online_state":               row["online_state"].String(),
		"mqtt_state":                 row["mqtt_state"].String(),
		"last_message_at":            shared.ISOTime(row["last_message_at"]),
		"active_bindings":            row["active_bindings"].Int(),
		"active_mqtt":                row["active_mqtt"].Int(),
		"active_rtc_rooms":           row["active_rtc_rooms"].Int(),
	}, nil
}

func startOTA(ctx context.Context, deviceID, releaseID, reason, traceID, actor string) (g.Map, error) {
	if strings.TrimSpace(deviceID) == "" || strings.TrimSpace(releaseID) == "" {
		return nil, errors.New("device-id and release-id are required")
	}
	if strings.TrimSpace(reason) == "" {
		return nil, errors.New("reason is required")
	}
	result, err := service.MojingFirmware().StartOTARelease(ctx, deviceID, releaseID, g.Map{
		"source":   "admin",
		"trace_id": traceID,
	})
	if err != nil {
		return nil, err
	}
	if err := writeAudit(ctx, actor, "firmware.ota.admin", "device", deviceID, reason, traceID, g.Map{
		"command_id":          result["command_id"],
		"firmware_release_id": releaseID,
		"version_name":        result["version_name"],
		"version_code":        result["version_code"],
		"status":              result["status"],
	}); err != nil {
		fmt.Fprintf(os.Stderr, "audit write failed after OTA command was created: %v\n", err)
	}
	return result, nil
}

func writeAudit(ctx context.Context, actor, action, targetType, targetID, reason, traceID string, after g.Map) error {
	payload, err := json.Marshal(after)
	if err != nil {
		return err
	}
	_, err = mojingdb.DB().Exec(ctx, `
		insert into backend.admin_operation_audits
		  (id, actor_admin_id, action, target_type, target_id, reason, before_summary, after_summary, trace_id)
		values ($1,$2,$3,$4,$5,$6,'{}'::jsonb,$7::jsonb,$8)
	`, uuid.NewString(), nullText(actor), action, targetType, targetID, reason, string(payload), nullText(traceID))
	return err
}

func nullText(value string) sql.NullString {
	value = strings.TrimSpace(value)
	return sql.NullString{String: value, Valid: value != ""}
}
