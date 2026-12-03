package adminops

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/logic/mojinginfra/devicemqtt"
	"hotgo/internal/model/mojingconfig"
	"hotgo/internal/service"
)

type sMojingAdminOps struct{}

func init() {
	service.RegisterMojingAdminOps(New())
}

func New() service.IMojingAdminOps {
	return &sMojingAdminOps{}
}

func (s *sMojingAdminOps) Overview(ctx context.Context, req g.Map) (g.Map, error) {
	sections := map[string]string{
		"users":         "backend.users",
		"devices":       "backend.devices",
		"commands":      "backend.device_commands",
		"tasks":         "backend.backend_tasks",
		"notifications": "backend.notifications",
		"firmware":      "backend.firmware_releases",
		"licenses":      "backend.device_licenses",
	}
	result := g.Map{}
	for key, table := range sections {
		total, err := mojingdb.DB().GetValue(ctx, `select count(*) from `+table+` where deleted = false`)
		if err != nil {
			return nil, err
		}
		result[key] = g.Map{"total": total.Int()}
	}
	return result, nil
}

func (s *sMojingAdminOps) DeviceTroubleshooting(ctx context.Context, deviceID string, req g.Map) (g.Map, error) {
	device, err := adminDeviceSummary(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	binding, err := adminDeviceBinding(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	mqtt, err := adminDeviceMQTT(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	runtime, err := adminDeviceRuntime(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	licenses, err := adminDeviceLicenses(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	commands, err := adminDeviceCommands(ctx, deviceID, 20)
	if err != nil {
		return nil, err
	}
	rtc, err := adminDeviceRTCRooms(ctx, deviceID, 5)
	if err != nil {
		return nil, err
	}
	inboundErrors, err := adminDeviceInboundErrors(ctx, deviceID, 20)
	if err != nil {
		return nil, err
	}
	return g.Map{
		"device":         device,
		"binding":        binding,
		"mqtt":           mqtt,
		"runtime":        runtime,
		"license":        licenses,
		"commands":       commands,
		"ota":            adminDeviceOTA(device),
		"rtc":            rtc,
		"inbound_errors": inboundErrors,
		"subscriber":     adminDeviceSubscriber(ctx),
	}, nil
}

func (s *sMojingAdminOps) AuditLogs(ctx context.Context, req g.Map) (g.Map, error) {
	limit := shared.IntField(req, "limit")
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := mojingdb.DB().GetAll(ctx, `
		select id::text as audit_id, actor_admin_id, action, target_type, target_id, reason,
		       before_summary::text as before_summary, after_summary::text as after_summary,
		       trace_id, created_at
		from backend.admin_operation_audits
		where deleted = false
		  and ($1 = '' or target_type = $1)
		  and ($2 = '' or target_id = $2)
		  and ($3 = '' or trace_id = $3)
		order by created_at desc
		limit $4
	`, shared.StringField(req, "target_type"), shared.StringField(req, "target_id"), shared.StringField(req, "trace_id"), limit)
	if err != nil {
		return nil, err
	}
	items := make([]g.Map, 0, len(rows))
	for _, row := range rows {
		items = append(items, g.Map{
			"audit_id":       row["audit_id"].String(),
			"actor_admin_id": row["actor_admin_id"].String(),
			"action":         row["action"].String(),
			"target_type":    row["target_type"].String(),
			"target_id":      row["target_id"].String(),
			"reason":         row["reason"].String(),
			"before":         jsonObject(row["before_summary"].String()),
			"after":          jsonObject(row["after_summary"].String()),
			"trace_id":       row["trace_id"].String(),
			"created_at":     shared.ISOTime(row["created_at"]),
		})
	}
	return g.Map{"items": items, "limit": limit}, nil
}

func (s *sMojingAdminOps) RetryActivation(ctx context.Context, deviceID string, req g.Map) (g.Map, error) {
	reason, err := requireAdminReason(req)
	if err != nil {
		return nil, err
	}
	before, err := adminDeviceSummary(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	after, err := service.MojingDevice().ActivateDevice(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	if err := writeAudit(ctx, auditInput{
		ActorAdminID: shared.StringField(req, "actor_admin_id"),
		Action:       "device.activation.retry",
		TargetType:   "device",
		TargetID:     deviceID,
		Reason:       reason,
		TraceID:      shared.StringField(req, "trace_id"),
		Before:       before,
		After:        after,
	}); err != nil {
		return nil, err
	}
	return after, nil
}

func (s *sMojingAdminOps) SetFirmwareLatest(ctx context.Context, releaseID string, req g.Map) (g.Map, error) {
	reason, err := requireAdminReason(req)
	if err != nil {
		return nil, err
	}
	target, err := firmwareReleaseSummary(ctx, releaseID)
	if err != nil {
		return nil, err
	}
	before, err := currentLatestFirmwareSummary(ctx, g.NewVar(target["hardware_model"]).String(), g.NewVar(target["firmware_channel"]).String())
	if err != nil {
		return nil, err
	}
	after, err := service.MojingFirmware().SetLatest(ctx, releaseID, g.Map{
		"trace_id": shared.StringField(req, "trace_id"),
	})
	if err != nil {
		return nil, err
	}
	if err := writeAudit(ctx, auditInput{
		ActorAdminID: shared.StringField(req, "actor_admin_id"),
		Action:       "firmware.set_latest",
		TargetType:   "firmware_release",
		TargetID:     releaseID,
		Reason:       reason,
		TraceID:      shared.StringField(req, "trace_id"),
		Before:       before,
		After:        after,
	}); err != nil {
		return nil, err
	}
	return after, nil
}

func (s *sMojingAdminOps) PublishFirmwareRelease(ctx context.Context, req g.Map) (g.Map, error) {
	reason, err := requireAdminReason(req)
	if err != nil {
		return nil, err
	}
	after, err := service.MojingFirmware().PublishArtifact(ctx, req)
	if err != nil {
		return nil, err
	}
	releaseID := shared.StringField(after, "release_id")
	if err := writeAudit(ctx, auditInput{
		ActorAdminID: shared.StringField(req, "actor_admin_id"),
		Action:       "firmware.release.publish",
		TargetType:   "firmware_release",
		TargetID:     releaseID,
		Reason:       reason,
		TraceID:      shared.StringField(req, "trace_id"),
		Before:       g.Map{},
		After:        after,
	}); err != nil {
		return nil, err
	}
	return after, nil
}

func (s *sMojingAdminOps) RetryLicense(ctx context.Context, deviceID, provider string, req g.Map) (g.Map, error) {
	reason, err := requireAdminReason(req)
	if err != nil {
		return nil, err
	}
	before, err := service.MojingLicense().LicenseStatus(ctx, deviceID, provider)
	if err != nil {
		return nil, err
	}
	after, err := service.MojingLicense().RetryLicense(ctx, deviceID, provider, g.Map{
		"trace_id": shared.StringField(req, "trace_id"),
	})
	if err != nil {
		return nil, err
	}
	if err := writeAudit(ctx, auditInput{
		ActorAdminID: shared.StringField(req, "actor_admin_id"),
		Action:       "license.retry",
		TargetType:   "device_license",
		TargetID:     deviceID,
		Reason:       reason,
		TraceID:      shared.StringField(req, "trace_id"),
		Before:       before,
		After:        after,
	}); err != nil {
		return nil, err
	}
	return after, nil
}

func (s *sMojingAdminOps) RetryOTA(ctx context.Context, deviceID string, req g.Map) (g.Map, error) {
	reason, err := requireAdminReason(req)
	if err != nil {
		return nil, err
	}
	before, err := s.DeviceTroubleshooting(ctx, deviceID, g.Map{})
	if err != nil {
		return nil, err
	}
	after, err := service.MojingFirmware().StartOTA(ctx, deviceID, g.Map{
		"source":   "admin",
		"trace_id": shared.StringField(req, "trace_id"),
	})
	if err != nil {
		return nil, err
	}
	if err := writeAudit(ctx, auditInput{
		ActorAdminID: shared.StringField(req, "actor_admin_id"),
		Action:       "firmware.ota.retry",
		TargetType:   "device",
		TargetID:     deviceID,
		Reason:       reason,
		TraceID:      shared.StringField(req, "trace_id"),
		Before:       before,
		After:        after,
	}); err != nil {
		return nil, err
	}
	return after, nil
}

func (s *sMojingAdminOps) ReplayCommand(ctx context.Context, deviceID, commandID string, req g.Map) (g.Map, error) {
	reason, err := requireAdminReason(req)
	if err != nil {
		return nil, err
	}
	before, err := adminCommandSummary(ctx, deviceID, commandID)
	if err != nil {
		return nil, err
	}
	params := g.Map{}
	if raw := g.NewVar(before["request_params"]).String(); raw != "" {
		_ = json.Unmarshal([]byte(raw), &params)
	}
	after, err := service.MojingDevice().CreateInternalCommand(ctx, service.MojingDeviceCommandInput{
		DeviceID: deviceID,
		UserID:   g.NewVar(before["user_id"]).String(),
		Source:   "admin_replay",
		Command:  g.NewVar(before["command_name"]).String(),
		Data:     params,
		TraceID:  shared.StringField(req, "trace_id"),
		MarkSent: true,
	})
	if err != nil {
		return nil, err
	}
	if err := writeAudit(ctx, auditInput{
		ActorAdminID: shared.StringField(req, "actor_admin_id"),
		Action:       "command.replay",
		TargetType:   "device_command",
		TargetID:     commandID,
		Reason:       reason,
		TraceID:      shared.StringField(req, "trace_id"),
		Before:       before,
		After:        after,
	}); err != nil {
		return nil, err
	}
	return after, nil
}

func (s *sMojingAdminOps) UnbindDevice(ctx context.Context, deviceID string, req g.Map) (g.Map, error) {
	reason, err := requireAdminReason(req)
	if err != nil {
		return nil, err
	}
	before, err := s.DeviceTroubleshooting(ctx, deviceID, g.Map{})
	if err != nil {
		return nil, err
	}
	after, err := service.MojingDevice().ForceUnbindDevice(ctx, deviceID, reason, shared.StringField(req, "trace_id"))
	if err != nil {
		return nil, err
	}
	if err := writeAudit(ctx, auditInput{
		ActorAdminID: shared.StringField(req, "actor_admin_id"),
		Action:       "device.unbind",
		TargetType:   "device",
		TargetID:     deviceID,
		Reason:       reason,
		TraceID:      shared.StringField(req, "trace_id"),
		Before:       before,
		After:        after,
	}); err != nil {
		return nil, err
	}
	return after, nil
}

func (s *sMojingAdminOps) DisableDevice(ctx context.Context, deviceID string, req g.Map) (g.Map, error) {
	return s.changeDeviceLifecycle(ctx, deviceID, req, "disabled", "device.disable")
}

func (s *sMojingAdminOps) RetireDevice(ctx context.Context, deviceID string, req g.Map) (g.Map, error) {
	return s.changeDeviceLifecycle(ctx, deviceID, req, "retired", "device.retire")
}

func (s *sMojingAdminOps) changeDeviceLifecycle(ctx context.Context, deviceID string, req g.Map, lifecycle, action string) (g.Map, error) {
	reason, err := requireAdminReason(req)
	if err != nil {
		return nil, err
	}
	before, err := adminDeviceSummary(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	result, err := mojingdb.DB().Exec(ctx, `
		update backend.devices
		set lifecycle_status = $2, updated_at = now()
		where id = $1 and deleted = false
	`, deviceID, lifecycle)
	if err != nil {
		return nil, err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return nil, shared.Fail(gcode.CodeNotFound, "DEVICE_NOT_FOUND")
	}
	if lifecycle == "retired" {
		if _, err := mojingdb.DB().Exec(ctx, `
			update backend.device_tokens
			set revoked_at = coalesce(revoked_at, now()), updated_at = now()
			where device_id = $1 and deleted = false and revoked_at is null
		`, deviceID); err != nil {
			return nil, err
		}
	}
	after := g.Map{"device_id": deviceID, "lifecycle_state": lifecycle}
	if err := writeAudit(ctx, auditInput{
		ActorAdminID: shared.StringField(req, "actor_admin_id"),
		Action:       action,
		TargetType:   "device",
		TargetID:     deviceID,
		Reason:       reason,
		TraceID:      shared.StringField(req, "trace_id"),
		Before:       before,
		After:        after,
	}); err != nil {
		return nil, err
	}
	return after, nil
}

type auditInput struct {
	ActorAdminID string
	Action       string
	TargetType   string
	TargetID     string
	Reason       string
	TraceID      string
	Before       g.Map
	After        g.Map
}

func requireAdminReason(req g.Map) (string, error) {
	reason := shared.StringField(req, "reason")
	if reason == "" {
		return "", shared.Fail(gcode.CodeInvalidParameter, "ADMIN_OPERATION_REASON_REQUIRED")
	}
	return reason, nil
}

func writeAudit(ctx context.Context, in auditInput) error {
	db, err := mojingdb.DB().Master()
	if err != nil {
		return err
	}
	before, err := json.Marshal(in.Before)
	if err != nil {
		return err
	}
	after, err := json.Marshal(in.After)
	if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, `
		insert into backend.admin_operation_audits
		  (id, actor_admin_id, action, target_type, target_id, reason, before_summary, after_summary, trace_id)
		values ($1,$2,$3,$4,$5,$6,$7::jsonb,$8::jsonb,$9)
	`, uuid.NewString(), nullText(in.ActorAdminID), in.Action, in.TargetType, in.TargetID, in.Reason, string(before), string(after), nullText(in.TraceID))
	return err
}

func adminDeviceSummary(ctx context.Context, deviceID string) (g.Map, error) {
	record, err := mojingdb.DB().GetOne(ctx, `
		select id::text as device_id, device_code, device_type, coalesce(display_name,'') as display_name,
		       lifecycle_status, hardware_model, firmware_channel,
		       coalesce(current_firmware_version,'') as current_firmware_version,
		       current_firmware_version_code,
		       target_firmware_release_id::text as target_firmware_release_id,
		       coalesce(target_firmware_version,'') as target_firmware_version,
		       target_firmware_version_code,
		       ota_status, coalesce(last_ota_command_id,'') as last_ota_command_id,
		       last_ota_result_at, coalesce(last_ota_error_code,'') as last_ota_error_code,
		       coalesce(last_ota_error_message,'') as last_ota_error_message,
		       coalesce(last_registration_error_code,'') as last_registration_error_code,
		       coalesce(last_registration_error_message,'') as last_registration_error_message,
		       coalesce(last_registration_trace_id,'') as last_registration_trace_id,
		       activated_at, created_at, updated_at
		from backend.devices
		where id = $1 and deleted = false
	`, deviceID)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotFound, "DEVICE_NOT_FOUND")
	}
	return g.Map{
		"device_id":                       record["device_id"].String(),
		"device_code":                     record["device_code"].String(),
		"device_type":                     record["device_type"].String(),
		"display_name":                    record["display_name"].String(),
		"lifecycle_state":                 record["lifecycle_status"].String(),
		"hardware_model":                  record["hardware_model"].String(),
		"firmware_channel":                record["firmware_channel"].String(),
		"current_firmware_version":        record["current_firmware_version"].String(),
		"current_firmware_version_code":   shared.NilIfEmpty(record["current_firmware_version_code"]),
		"target_firmware_release_id":      record["target_firmware_release_id"].String(),
		"target_firmware_version":         record["target_firmware_version"].String(),
		"target_firmware_version_code":    shared.NilIfEmpty(record["target_firmware_version_code"]),
		"ota_status":                      record["ota_status"].String(),
		"last_ota_command_id":             record["last_ota_command_id"].String(),
		"last_ota_result_at":              shared.ISOTime(record["last_ota_result_at"]),
		"last_ota_error_code":             record["last_ota_error_code"].String(),
		"last_ota_error_message":          record["last_ota_error_message"].String(),
		"last_registration_error_code":    record["last_registration_error_code"].String(),
		"last_registration_error_message": record["last_registration_error_message"].String(),
		"last_registration_trace_id":      record["last_registration_trace_id"].String(),
		"activated_at":                    shared.ISOTime(record["activated_at"]),
		"created_at":                      shared.ISOTime(record["created_at"]),
		"updated_at":                      shared.ISOTime(record["updated_at"]),
	}, nil
}

func adminDeviceBinding(ctx context.Context, deviceID string) (g.Map, error) {
	record, err := mojingdb.DB().GetOne(ctx, `
		select id::text as binding_id, user_id::text as user_id, status, is_primary, bound_at, updated_at
		from backend.user_device_bindings
		where device_id = $1 and deleted = false
		order by case when status = 'active' then 0 else 1 end, bound_at desc
		limit 1
	`, deviceID)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return g.Map{}, nil
	}
	return g.Map{
		"binding_id": record["binding_id"].String(),
		"user_id":    record["user_id"].String(),
		"status":     record["status"].String(),
		"is_primary": record["is_primary"].Bool(),
		"bound_at":   shared.ISOTime(record["bound_at"]),
		"updated_at": shared.ISOTime(record["updated_at"]),
	}, nil
}

func adminDeviceMQTT(ctx context.Context, deviceID string) (g.Map, error) {
	record, err := mojingdb.DB().GetOne(ctx, `
		select id::text as credential_id, provider, coalesce(region,'') as region, mqtt_device_key,
		       mqtt_secret_ref is not null and btrim(mqtt_secret_ref) <> '' as has_secret_ref,
		       coalesce(broker_host,'') as broker_host, broker_port, credential_status, created_at, updated_at
		from backend.device_mqtt_credentials
		where device_id = $1 and deleted = false
		order by case when credential_status = 'active' then 0 else 1 end, updated_at desc
		limit 1
	`, deviceID)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return g.Map{}, nil
	}
	return g.Map{
		"credential_id":     record["credential_id"].String(),
		"provider":          record["provider"].String(),
		"region":            record["region"].String(),
		"mqtt_device_key":   record["mqtt_device_key"].String(),
		"has_secret_ref":    record["has_secret_ref"].Bool(),
		"broker_host":       record["broker_host"].String(),
		"broker_port":       shared.NilIfEmpty(record["broker_port"]),
		"credential_status": record["credential_status"].String(),
		"created_at":        shared.ISOTime(record["created_at"]),
		"updated_at":        shared.ISOTime(record["updated_at"]),
	}, nil
}

func adminDeviceRuntime(ctx context.Context, deviceID string) (g.Map, error) {
	record, err := mojingdb.DB().GetOne(ctx, `
		select online_state, mqtt_state, last_connected_at, last_message_at, reported_at,
		       battery_percent, signal_percent, volume_percent, brightness_percent, color_temp_percent, updated_at
		from backend.device_state_current
		where device_id = $1 and deleted = false
	`, deviceID)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return g.Map{}, nil
	}
	return g.Map{
		"online_state":       record["online_state"].String(),
		"mqtt_state":         record["mqtt_state"].String(),
		"last_connected_at":  shared.ISOTime(record["last_connected_at"]),
		"last_message_at":    shared.ISOTime(record["last_message_at"]),
		"reported_at":        shared.ISOTime(record["reported_at"]),
		"battery_percent":    shared.NilIfEmpty(record["battery_percent"]),
		"signal_percent":     shared.NilIfEmpty(record["signal_percent"]),
		"volume_percent":     shared.NilIfEmpty(record["volume_percent"]),
		"brightness_percent": shared.NilIfEmpty(record["brightness_percent"]),
		"color_temp_percent": shared.NilIfEmpty(record["color_temp_percent"]),
		"updated_at":         shared.ISOTime(record["updated_at"]),
	}, nil
}

func adminDeviceLicenses(ctx context.Context, deviceID string) ([]g.Map, error) {
	rows, err := mojingdb.DB().GetAll(ctx, `
		select id::text as license_id, license_provider, product_no, license_type, provider_device_type,
		       license_status, credential_object_key is not null and btrim(credential_object_key) <> '' as has_credential_object,
		       credential_media_asset_id::text as credential_media_asset_id, last_error_code, last_error_message,
		       retry_count, trace_id, bound_at, activated_at, last_retry_at, updated_at
		from backend.device_licenses
		where device_id = $1 and deleted = false
		order by license_provider
	`, deviceID)
	if err != nil {
		return nil, err
	}
	out := make([]g.Map, 0, len(rows))
	for _, row := range rows {
		out = append(out, g.Map{
			"license_id":                row["license_id"].String(),
			"license_provider":          row["license_provider"].String(),
			"product_no":                row["product_no"].String(),
			"license_type":              row["license_type"].String(),
			"provider_device_type":      row["provider_device_type"].String(),
			"license_status":            row["license_status"].String(),
			"has_credential_object":     row["has_credential_object"].Bool(),
			"credential_media_asset_id": row["credential_media_asset_id"].String(),
			"last_error_code":           row["last_error_code"].String(),
			"last_error_message":        row["last_error_message"].String(),
			"retry_count":               row["retry_count"].Int(),
			"trace_id":                  row["trace_id"].String(),
			"bound_at":                  shared.ISOTime(row["bound_at"]),
			"activated_at":              shared.ISOTime(row["activated_at"]),
			"last_retry_at":             shared.ISOTime(row["last_retry_at"]),
			"updated_at":                shared.ISOTime(row["updated_at"]),
		})
	}
	return out, nil
}

func adminDeviceCommands(ctx context.Context, deviceID string, limit int) ([]g.Map, error) {
	rows, err := mojingdb.DB().GetAll(ctx, `
		select id::text as id, command_id, user_id::text as user_id, source, command_name,
		       request_params::text as request_params, response_payload::text as response_payload,
		       status, coalesce(mqtt_topic,'') as mqtt_topic, mqtt_qos, published_at, acked_at, timeout_at,
		       error_code, error_message, trace_id, owner_instance, created_at, updated_at
		from backend.device_commands
		where device_id = $1 and deleted = false
		order by created_at desc
		limit $2
	`, deviceID, limit)
	if err != nil {
		return nil, err
	}
	out := make([]g.Map, 0, len(rows))
	for _, row := range rows {
		out = append(out, adminCommandMap(row))
	}
	return out, nil
}

func adminCommandSummary(ctx context.Context, deviceID, commandID string) (g.Map, error) {
	record, err := mojingdb.DB().GetOne(ctx, `
		select id::text as id, command_id, device_id::text as device_id, user_id::text as user_id,
		       source, command_name, request_params::text as request_params, response_payload::text as response_payload,
		       status, coalesce(mqtt_topic,'') as mqtt_topic, mqtt_qos, published_at, acked_at, timeout_at,
		       error_code, error_message, trace_id, owner_instance, created_at, updated_at
		from backend.device_commands
		where device_id = $1 and command_id = $2 and deleted = false
	`, deviceID, commandID)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotFound, "DEVICE_COMMAND_NOT_FOUND")
	}
	out := adminCommandMap(record)
	out["device_id"] = deviceID
	return out, nil
}

func adminCommandMap(row gdb.Record) g.Map {
	request := jsonObject(row["request_params"].String())
	response := jsonObject(row["response_payload"].String())
	return g.Map{
		"id":             row["id"].String(),
		"command_id":     row["command_id"].String(),
		"user_id":        row["user_id"].String(),
		"source":         row["source"].String(),
		"command_name":   row["command_name"].String(),
		"request":        request,
		"request_params": row["request_params"].String(),
		"response":       response,
		"status":         row["status"].String(),
		"mqtt_topic":     row["mqtt_topic"].String(),
		"mqtt_qos":       shared.NilIfEmpty(row["mqtt_qos"]),
		"published_at":   shared.ISOTime(row["published_at"]),
		"acked_at":       shared.ISOTime(row["acked_at"]),
		"timeout_at":     shared.ISOTime(row["timeout_at"]),
		"error_code":     row["error_code"].String(),
		"error_message":  row["error_message"].String(),
		"trace_id":       row["trace_id"].String(),
		"owner_instance": row["owner_instance"].String(),
		"created_at":     shared.ISOTime(row["created_at"]),
		"updated_at":     shared.ISOTime(row["updated_at"]),
	}
}

func adminDeviceRTCRooms(ctx context.Context, deviceID string, limit int) ([]g.Map, error) {
	rows, err := mojingdb.DB().GetAll(ctx, `
		select id::text as id, room_id, task_id, rtc_user_id, bot_user_id, room_status, start_status,
		       last_error_code, last_error_message, trace_id, token_expires_at, ended_at, created_at, updated_at
		from backend.device_rtc_rooms
		where device_id = $1 and deleted = false
		order by created_at desc
		limit $2
	`, deviceID, limit)
	if err != nil {
		return nil, err
	}
	out := make([]g.Map, 0, len(rows))
	for _, row := range rows {
		out = append(out, g.Map{
			"id":                 row["id"].String(),
			"room_id":            row["room_id"].String(),
			"task_id":            row["task_id"].String(),
			"rtc_user_id":        row["rtc_user_id"].String(),
			"bot_user_id":        row["bot_user_id"].String(),
			"room_status":        row["room_status"].String(),
			"start_status":       row["start_status"].String(),
			"last_error_code":    row["last_error_code"].String(),
			"last_error_message": row["last_error_message"].String(),
			"trace_id":           row["trace_id"].String(),
			"token_expires_at":   shared.ISOTime(row["token_expires_at"]),
			"ended_at":           shared.ISOTime(row["ended_at"]),
			"created_at":         shared.ISOTime(row["created_at"]),
			"updated_at":         shared.ISOTime(row["updated_at"]),
		})
	}
	return out, nil
}

func adminDeviceInboundErrors(ctx context.Context, deviceID string, limit int) ([]g.Map, error) {
	rows, err := mojingdb.DB().GetAll(ctx, `
		select id::text as id, mqtt_device_key, topic, message_type, processing_status,
		       error_code, error_message, trace_id, received_at
		from backend.device_mqtt_inbound_events
		where device_id = $1 and deleted = false and processing_status = 'error'
		order by received_at desc
		limit $2
	`, deviceID, limit)
	if err != nil {
		return nil, err
	}
	out := make([]g.Map, 0, len(rows))
	for _, row := range rows {
		out = append(out, g.Map{
			"id":                row["id"].String(),
			"mqtt_device_key":   row["mqtt_device_key"].String(),
			"topic":             row["topic"].String(),
			"message_type":      row["message_type"].String(),
			"processing_status": row["processing_status"].String(),
			"error_code":        row["error_code"].String(),
			"error_message":     row["error_message"].String(),
			"trace_id":          row["trace_id"].String(),
			"received_at":       shared.ISOTime(row["received_at"]),
		})
	}
	return out, nil
}

func adminDeviceOTA(device g.Map) g.Map {
	return g.Map{
		"status":                        device["ota_status"],
		"target_firmware_release_id":    device["target_firmware_release_id"],
		"target_firmware_version":       device["target_firmware_version"],
		"target_firmware_version_code":  device["target_firmware_version_code"],
		"current_firmware_version":      device["current_firmware_version"],
		"current_firmware_version_code": device["current_firmware_version_code"],
		"last_ota_command_id":           device["last_ota_command_id"],
		"last_ota_result_at":            device["last_ota_result_at"],
		"last_ota_error_code":           device["last_ota_error_code"],
		"last_ota_error_message":        device["last_ota_error_message"],
	}
}

func adminDeviceSubscriber(ctx context.Context) g.Map {
	config, err := mojingconfig.Load(ctx)
	if err != nil {
		return g.Map{"config_status": "unavailable", "error": err.Error()}
	}
	status := "configured"
	if !config.DeviceMQTT.Enabled {
		status = "disabled"
	} else if err := devicemqtt.ValidatePublisherConfig(config.DeviceMQTT); err != nil {
		status = "invalid"
		return g.Map{
			"config_status":         status,
			"enabled":               config.DeviceMQTT.Enabled,
			"backend_identity_mode": config.DeviceMQTT.BackendIdentityMode,
			"readiness_connect":     config.DeviceMQTT.ReadinessConnect,
			"error":                 err.Error(),
		}
	}
	return g.Map{
		"config_status":         status,
		"enabled":               config.DeviceMQTT.Enabled,
		"backend_identity_mode": config.DeviceMQTT.BackendIdentityMode,
		"readiness_connect":     config.DeviceMQTT.ReadinessConnect,
	}
}

func jsonObject(raw string) g.Map {
	out := g.Map{}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return out
	}
	_ = json.Unmarshal([]byte(raw), &out)
	return out
}

func firmwareReleaseSummary(ctx context.Context, releaseID string) (g.Map, error) {
	record, err := mojingdb.DB().GetOne(ctx, `
		select id::text as release_id, hardware_model, firmware_channel, version_code, version_name, is_latest
		from backend.firmware_releases
		where id = $1 and release_status = 'released' and deleted = false
	`, releaseID)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotFound, "FIRMWARE_RELEASE_NOT_FOUND")
	}
	return g.Map{
		"release_id":       record["release_id"].String(),
		"hardware_model":   record["hardware_model"].String(),
		"firmware_channel": record["firmware_channel"].String(),
		"version_code":     record["version_code"].Int(),
		"version_name":     record["version_name"].String(),
		"is_latest":        record["is_latest"].Bool(),
	}, nil
}

func currentLatestFirmwareSummary(ctx context.Context, hardwareModel, channel string) (g.Map, error) {
	record, err := mojingdb.DB().GetOne(ctx, `
		select id::text as release_id, hardware_model, firmware_channel, version_code, version_name, is_latest
		from backend.firmware_releases
		where hardware_model = $1 and firmware_channel = $2 and release_status = 'released' and deleted = false and is_latest = true
		order by version_code desc, released_at desc
		limit 1
	`, hardwareModel, channel)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return g.Map{
			"hardware_model":   hardwareModel,
			"firmware_channel": channel,
			"latest_release":   nil,
		}, nil
	}
	return g.Map{
		"release_id":       record["release_id"].String(),
		"hardware_model":   record["hardware_model"].String(),
		"firmware_channel": record["firmware_channel"].String(),
		"version_code":     record["version_code"].Int(),
		"version_name":     record["version_name"].String(),
		"is_latest":        record["is_latest"].Bool(),
	}, nil
}

func nullText(value string) sql.NullString {
	value = strings.TrimSpace(value)
	return sql.NullString{String: value, Valid: value != ""}
}
