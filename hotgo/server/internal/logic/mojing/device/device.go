package device

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	mojingauth "hotgo/internal/logic/mojing/auth"
	"hotgo/internal/logic/mojing/shared"
	"hotgo/internal/logic/mojinginfra/configutil"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/logic/mojinginfra/devicemqtt"
	mojingrealtime "hotgo/internal/logic/mojinginfra/realtime"
	"hotgo/internal/service"
)

type sMojingDevice struct{}

var agentMQTTPublishDelay = 2 * time.Second

func init() {
	service.RegisterMojingDevice(New())
}

func New() service.IMojingDevice {
	return &sMojingDevice{}
}

type commandRecord struct {
	ID            string
	CommandID     string
	DeviceID      string
	UserID        string
	CommandName   string
	Status        string
	MQTTTopic     string
	MQTTQOS       int
	RequestParams g.Map
	Downlink      g.Map
}

func (s *sMojingDevice) RegisterDevice(ctx context.Context, req g.Map) (g.Map, error) {
	policy := registrationPolicy(ctx)
	registrationClaims, err := validateRegistrationRequest(ctx, req, policy)
	if err != nil {
		return nil, err
	}
	pairingToken := shared.StringField(req, "pairing_token")
	pairingSessionID := shared.StringField(req, "pairing_session_id")
	if pairingToken != "" {
		if err := s.validatePairingTokenForRegistration(ctx, pairingToken, pairingSessionID); err != nil {
			return nil, err
		}
	}
	deviceCode := shared.StringField(req, "device_code")
	if deviceCode == "" {
		deviceCode = generateDeviceCode(policy)
	}
	deviceType := shared.FirstText(shared.StringField(req, "device_type"), "mojing_mirror")
	hardwareFingerprint := normalizeHardwareFingerprint(req)
	if hardwareFingerprint == "" {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "DEVICE_HARDWARE_FINGERPRINT_REQUIRED")
	}
	deviceSN := normalizeDeviceSN(req, hardwareFingerprint)
	if deviceSN == "" {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "DEVICE_SN_REQUIRED")
	}
	hardwareHash := shared.FirstText(shared.StringField(req, "hardware_fingerprint_hash"), shared.HashSecret(hardwareFingerprint))
	hardwarePublicKey := shared.FirstText(shared.StringField(req, "hardware_public_key"), shared.StringField(req, "public_key"))
	if err := s.ensureRegistrationIdentityAvailable(ctx, hardwareHash, deviceSN, deviceCode, hardwarePublicKey); err != nil {
		return nil, err
	}
	registrationSecretVersion := "legacy"
	factoryBatchID := ""
	var factoryManufacturedAt any
	if registrationClaims.Version > 0 {
		registrationSecretVersion = fmt.Sprintf("mrs%d", registrationClaims.Version)
		factoryBatchID = registrationClaims.BatchID
		factoryManufacturedAt = registrationClaims.ManufacturedAt
	}
	deviceID, storedCode, err := s.upsertDevice(
		ctx, deviceCode, deviceSN, deviceType, shared.StringField(req, "display_name"),
		shared.StringField(req, "firmware_version"), hardwareFingerprint, hardwareHash, hardwarePublicKey,
		factoryBatchID, factoryManufacturedAt, registrationSecretVersion, shared.StringField(req, "registration_secret"),
	)
	if err != nil {
		return nil, err
	}
	credential, err := s.registrationMQTTCredential(ctx, deviceID, storedCode, deviceType, hardwareFingerprint, hardwarePublicKey, req)
	if err != nil {
		_ = s.recordRegistrationError(ctx, deviceID, "BAIDU_IOT_PROVISION_FAILED", err.Error(), shared.StringField(req, "trace_id"))
		return nil, shared.Fail(gcode.CodeBusinessValidationFailed, "BAIDU_IOT_PROVISION_FAILED")
	}
	if err := s.upsertMQTTCredential(ctx, deviceID, credential.Provider, credential.IoTCoreID, credential.Region, credential.DeviceKey, credential.SecretRef, credential.BrokerHost, credential.BrokerPort); err != nil {
		return nil, err
	}
	if err := s.ensureDeviceState(ctx, deviceID); err != nil {
		return nil, err
	}
	if err := s.clearRegistrationError(ctx, deviceID); err != nil {
		return nil, err
	}
	if err := s.markDeviceRegistered(ctx, deviceID); err != nil {
		return nil, err
	}
	if pairingToken != "" {
		if err := s.markPairingDeviceRegistered(ctx, pairingToken, pairingSessionID, deviceID); err != nil {
			return nil, err
		}
	}
	if err := s.markHardwareCleanupCompleted(ctx, deviceID); err != nil {
		return nil, err
	}
	deviceAuth, err := s.IssueDeviceToken(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	mqtt := g.Map{
		"iotcore_id":     credential.IoTCoreID,
		"device_key":     credential.DeviceKey,
		"auth_algorithm": credential.AuthAlgorithm,
		"topic_command":  fmt.Sprintf("$iot/%s/user/command", credential.DeviceKey),
		"topic_response": fmt.Sprintf("$iot/%s/user/response", credential.DeviceKey),
		"topic_status":   fmt.Sprintf("$iot/%s/user/status", credential.DeviceKey),
		"broker_host":    credential.BrokerHost,
		"broker_port":    credential.BrokerPort,
		"region":         credential.Region,
		"use_tls":        credential.UseTLS,
		"qos":            1,
	}
	if credential.DeviceSecret != "" {
		mqtt["device_secret"] = credential.DeviceSecret
		mqtt["secret_delivery"] = "one_time"
	}
	return g.Map{
		"device_id":       deviceID,
		"device_code":     storedCode,
		"device_sn":       deviceSN,
		"lifecycle_state": "registered",
		"mqtt":            mqtt,
		"device_auth":     deviceAuth,
	}, nil
}

func (s *sMojingDevice) ActivateDevice(ctx context.Context, deviceID string) (g.Map, error) {
	if err := s.ensureDeviceActivationReady(ctx, deviceID); err != nil {
		return nil, err
	}
	_, err := mojingdb.DB().Exec(ctx, `
		update backend.devices
		set lifecycle_status = 'activated', activated_at = coalesce(activated_at, now()), updated_at = now()
		where id = $1 and deleted = false
	`, deviceID)
	if err != nil {
		return nil, err
	}
	if err := s.markPairingActivated(ctx, deviceID); err != nil {
		return nil, err
	}
	return g.Map{"device_id": deviceID, "lifecycle_state": "activated"}, nil
}

func (s *sMojingDevice) MyDevices(ctx context.Context, meta service.MojingRequestContext) (g.Map, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return nil, err
	}
	rows, err := mojingdb.DB().GetAll(ctx, `
		select d.id::text as device_id, d.device_code, coalesce(d.device_sn,'') as device_sn,
		       d.device_type, coalesce(d.display_name,'') as display_name, d.lifecycle_status,
		       coalesce(d.current_firmware_version,'') as firmware_version, b.is_primary, b.bound_at,
		       coalesce(st.online_state,'unknown') as online_state, coalesce(st.mqtt_state,'unknown') as mqtt_state,
		       st.last_connected_at, st.last_message_at,
		       st.battery_percent, st.signal_percent, st.volume_percent, st.brightness_percent, st.color_temp_percent
		from backend.user_device_bindings b
		join backend.devices d on d.id = b.device_id and d.deleted = false
		left join backend.device_state_current st on st.device_id = d.id and st.deleted = false
		where b.user_id = $1 and b.status = 'active' and b.deleted = false
		order by b.is_primary desc, b.bound_at desc
	`, auth.UserID)
	if err != nil {
		return nil, err
	}
	devices := make([]g.Map, 0, len(rows))
	for _, row := range rows {
		devices = append(devices, g.Map{
			"device_id":          row["device_id"].String(),
			"device_code":        row["device_code"].String(),
			"device_sn":          row["device_sn"].String(),
			"device_type":        row["device_type"].String(),
			"display_name":       row["display_name"].String(),
			"lifecycle_state":    row["lifecycle_status"].String(),
			"firmware_version":   row["firmware_version"].String(),
			"is_primary":         row["is_primary"].Bool(),
			"bound_at":           shared.ISOTime(row["bound_at"]),
			"online_state":       row["online_state"].String(),
			"mqtt_state":         row["mqtt_state"].String(),
			"last_connected_at":  shared.ISOTime(row["last_connected_at"]),
			"last_message_at":    shared.ISOTime(row["last_message_at"]),
			"battery_percent":    shared.NilIfEmpty(row["battery_percent"]),
			"signal_percent":     shared.NilIfEmpty(row["signal_percent"]),
			"volume_percent":     shared.NilIfEmpty(row["volume_percent"]),
			"brightness_percent": shared.NilIfEmpty(row["brightness_percent"]),
			"color_temp_percent": shared.NilIfEmpty(row["color_temp_percent"]),
		})
	}
	return g.Map{"devices": devices}, nil
}

func (s *sMojingDevice) BindDevice(ctx context.Context, deviceID string, req g.Map, meta service.MojingRequestContext) (g.Map, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return nil, err
	}
	if err := s.ensureUserHasPhone(ctx, auth.UserID); err != nil {
		return nil, err
	}
	if err := s.ensureDeviceBindable(ctx, deviceID); err != nil {
		return nil, err
	}
	alias := shared.StringField(req, "alias")
	var binding gdb.Record
	err = mojingdb.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Exec(`select pg_advisory_xact_lock(hashtextextended('device-bind-user:' || $1::text, 0))`, auth.UserID); err != nil {
			return err
		}
		device, err := tx.GetOne(`
			select lifecycle_status
			from backend.devices
			where id = $1 and deleted = false
			for update
		`, deviceID)
		if err != nil {
			return err
		}
		if device.IsEmpty() {
			return shared.Fail(gcode.CodeNotFound, "DEVICE_NOT_FOUND")
		}
		state := device["lifecycle_status"].String()
		if err := rejectTerminalLifecycle(state); err != nil {
			return err
		}
		if state != "activated" {
			return shared.Fail(gcode.CodeBusinessValidationFailed, "DEVICE_NOT_ACTIVATED")
		}

		binding, err = tx.GetOne(`
			select id::text as binding_id, user_id::text as user_id, coalesce(device_alias, '') as device_alias,
			       is_primary, bound_at
			from backend.user_device_bindings
			where device_id = $1 and status = 'active' and deleted = false
			for update
		`, deviceID)
		if err != nil {
			return err
		}
		if !binding.IsEmpty() {
			if binding["user_id"].String() != auth.UserID {
				return shared.Fail(gcode.CodeBusinessValidationFailed, "DEVICE_BOUND_CONFLICT")
			}
			if alias != "" {
				binding, err = tx.GetOne(`
					update backend.user_device_bindings
					set device_alias = $2, updated_at = now()
					where id = $1
					returning id::text as binding_id, user_id::text as user_id, coalesce(device_alias, '') as device_alias,
					          is_primary, bound_at
				`, binding["binding_id"].String(), alias)
			}
			return err
		}

		count, err := tx.GetValue(`
			select count(*) from backend.user_device_bindings
			where user_id = $1 and status = 'active' and deleted = false
		`, auth.UserID)
		if err != nil {
			return err
		}
		binding, err = tx.GetOne(`
			insert into backend.user_device_bindings
			  (id, user_id, device_id, device_alias, is_primary, status, bind_source)
			values ($1,$2,$3,$4,$5,'active',$6)
			returning id::text as binding_id, user_id::text as user_id, coalesce(device_alias, '') as device_alias,
			          is_primary, bound_at
		`, uuid.NewString(), auth.UserID, deviceID, shared.NullText(alias), count.Int() == 0, shared.SourceFromPlatform(auth.Platform))
		return err
	})
	if err != nil {
		return nil, err
	}
	if err := s.refreshUserDeviceSummary(ctx, auth.UserID); err != nil {
		return nil, err
	}
	if err := s.markPairingBound(ctx, deviceID, auth.UserID); err != nil {
		return nil, err
	}
	mojingrealtime.Publish(ctx, auth.UserID, "devices", "device.binding_changed", "device", deviceID, meta.TraceID, g.Map{
		"action": "bound", "device_id": deviceID, "sync_path": "/api/mojing/devices/my",
	})
	hardwareSessionID := "main:" + deviceID
	mojingrealtime.Publish(ctx, auth.UserID, "messages", "messages.changed", "chat_session", hardwareSessionID, meta.TraceID, g.Map{
		"action": "hardware_dialogue_owner_changed", "session_id": hardwareSessionID, "device_id": deviceID, "sync_path": "/api/mojing/messages/sync",
	})
	return g.Map{
		"binding_id":   binding["binding_id"].String(),
		"device_id":    deviceID,
		"device_alias": binding["device_alias"].String(),
		"bound":        true,
		"is_primary":   binding["is_primary"].Bool(),
		"bound_at":     shared.ISOTime(binding["bound_at"]),
	}, nil
}

func (s *sMojingDevice) SetDefaultDevice(ctx context.Context, deviceID string, meta service.MojingRequestContext) (g.Map, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return nil, err
	}
	if err := s.ensureDeviceBound(ctx, auth.UserID, deviceID); err != nil {
		return nil, err
	}
	err = mojingdb.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Exec(`update backend.user_device_bindings set is_primary = false, updated_at = now() where user_id = $1 and status = 'active' and deleted = false`, auth.UserID); err != nil {
			return err
		}
		_, err := tx.Exec(`update backend.user_device_bindings set is_primary = true, updated_at = now() where user_id = $1 and device_id = $2 and status = 'active' and deleted = false`, auth.UserID, deviceID)
		return err
	})
	if err != nil {
		return nil, err
	}
	if err := s.refreshUserDeviceSummary(ctx, auth.UserID); err != nil {
		return nil, err
	}
	mojingrealtime.Publish(ctx, auth.UserID, "devices", "device.binding_changed", "device", deviceID, meta.TraceID, g.Map{
		"action": "default_changed", "device_id": deviceID, "is_primary": true, "sync_path": "/api/mojing/devices/my",
	})
	return g.Map{"device_id": deviceID, "is_primary": true}, nil
}

func (s *sMojingDevice) DeviceSnapshot(ctx context.Context, deviceID string, meta service.MojingRequestContext) (g.Map, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return nil, err
	}
	if err := s.ensureDeviceBound(ctx, auth.UserID, deviceID); err != nil {
		return nil, err
	}
	return s.deviceSnapshot(ctx, deviceID)
}

func (s *sMojingDevice) CreateDeviceCommand(ctx context.Context, deviceID string, req g.Map, meta service.MojingRequestContext) (g.Map, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return nil, err
	}
	if err := s.ensureDeviceBound(ctx, auth.UserID, deviceID); err != nil {
		return nil, err
	}
	command := shared.StringField(req, "command")
	if command == "user_unbind" {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "DEVICE_COMMAND_INVALID")
	}
	if shared.StringField(req, "command_id") == "" {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "DEVICE_COMMAND_ID_REQUIRED")
	}
	data := shared.MapField(req, "data")
	if err := validateCommand(command, data); err != nil {
		return nil, err
	}
	rec, err := s.createCommand(ctx, shared.StringField(req, "command_id"), deviceID, auth.UserID, shared.SourceFromPlatform(auth.Platform), command, data, meta.TraceID, true)
	if err != nil {
		return nil, err
	}
	s.publishCommandChanged(ctx, auth.UserID, meta.TraceID, "created", g.Map{
		"command_id": rec.CommandID, "device_id": deviceID, "command": rec.CommandName, "status": rec.Status,
	})
	return g.Map{
		"command_id": rec.CommandID,
		"status":     "accepted",
		"downlink":   g.Map{"topic": rec.MQTTTopic, "qos": rec.MQTTQOS, "payload": rec.Downlink},
	}, nil
}

func (s *sMojingDevice) GetDeviceCommand(ctx context.Context, deviceID, commandID string, meta service.MojingRequestContext) (g.Map, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return nil, err
	}
	if err := s.ensureDeviceBound(ctx, auth.UserID, deviceID); err != nil {
		return nil, err
	}
	return s.commandStatus(ctx, deviceID, commandID)
}

func (s *sMojingDevice) MQTTPresence(ctx context.Context, req g.Map, meta service.MojingRequestContext) (g.Map, error) {
	deviceID, err := s.resolveDeviceID(ctx, shared.StringField(req, "device_id"), shared.StringField(req, "mqtt_device_key"))
	if err != nil {
		return nil, err
	}
	online := shared.FirstText(shared.StringField(req, "online_state"), "online")
	mqtt := shared.FirstText(shared.StringField(req, "mqtt_state"), "connected")
	if !shared.IsIn(online, "online", "offline", "unknown") || !shared.IsIn(mqtt, "connected", "disconnected", "error", "unknown") {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "DEVICE_STATE_INVALID")
	}
	if err := s.upsertDeviceState(ctx, deviceID, online, mqtt, nil); err != nil {
		return nil, err
	}
	if online == "online" && mqtt == "connected" {
		if err := s.markPairingMQTTOnline(ctx, deviceID); err != nil {
			return nil, err
		}
	}
	s.maybeResendPendingUserUnbind(ctx, deviceID, shared.StringField(req, "mqtt_device_key"), online, mqtt)
	if owner, _ := s.activeBindingOwner(ctx, deviceID); owner != "" {
		mojingrealtime.Publish(ctx, owner, "devices", "device.online_changed", "device", deviceID, meta.TraceID, g.Map{
			"action": "online_changed", "device_id": deviceID, "online_state": online, "mqtt_state": mqtt, "sync_path": "/api/mojing/devices/" + deviceID + "/snapshot",
		})
	}
	return g.Map{"device_id": deviceID, "online_state": online, "mqtt_state": mqtt}, nil
}

func (s *sMojingDevice) MQTTState(ctx context.Context, req g.Map, meta service.MojingRequestContext) (g.Map, error) {
	deviceID, err := s.resolveDeviceID(ctx, shared.StringField(req, "device_id"), shared.StringField(req, "mqtt_device_key"))
	if err != nil {
		return nil, err
	}
	online := shared.FirstText(shared.StringField(req, "online_state"), "online")
	mqtt := shared.FirstText(shared.StringField(req, "mqtt_state"), "connected")
	values := map[string]*int{}
	for _, key := range []string{"battery_percent", "signal_percent", "volume_percent", "brightness_percent", "color_temp_percent"} {
		if _, ok := req[key]; ok && req[key] != nil {
			value := g.NewVar(req[key]).Int()
			if value < 0 || value > 100 {
				return nil, shared.Fail(gcode.CodeInvalidParameter, "DEVICE_STATE_INVALID")
			}
			values[key] = &value
		}
	}
	if err := s.upsertDeviceState(ctx, deviceID, online, mqtt, values); err != nil {
		return nil, err
	}
	if online == "online" && mqtt == "connected" {
		if err := s.markPairingMQTTOnline(ctx, deviceID); err != nil {
			return nil, err
		}
	}
	s.maybeResendPendingUserUnbind(ctx, deviceID, shared.StringField(req, "mqtt_device_key"), online, mqtt)
	if err := s.syncFirmwareFromStateReport(ctx, deviceID, req); err != nil {
		return nil, err
	}
	snapshot, err := s.deviceSnapshot(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	if owner, _ := s.activeBindingOwner(ctx, deviceID); owner != "" {
		mojingrealtime.Publish(ctx, owner, "devices", "device.snapshot_changed", "device", deviceID, meta.TraceID, g.Map{
			"action": "snapshot_changed", "device_id": deviceID, "online_state": online, "mqtt_state": mqtt, "sync_path": "/api/mojing/devices/" + deviceID + "/snapshot",
		})
	}
	return snapshot, nil
}

func (s *sMojingDevice) MQTTCommandResponse(ctx context.Context, req g.Map, meta service.MojingRequestContext) (g.Map, error) {
	commandID := shared.StringField(req, "command_id")
	if commandID == "" {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "DEVICE_COMMAND_RESPONSE_INVALID")
	}
	resp, err := s.applyCommandResponse(ctx, shared.StringField(req, "mqtt_device_key"), commandID, shared.StringField(req, "command"), shared.StringField(req, "status"), shared.StringField(req, "message"), shared.MapField(req, "result"), int64(shared.IntField(req, "timestamp")))
	if err != nil {
		return nil, err
	}
	if shouldPublishCommandResponse(resp) {
		if _, userID, ok := s.commandOwner(ctx, commandID); ok {
			s.publishCommandChanged(ctx, userID, meta.TraceID, "ack_changed", resp)
		}
	}
	return resp, nil
}

func shouldPublishCommandResponse(resp g.Map) bool {
	return !g.NewVar(resp["late"]).Bool() && !g.NewVar(resp["duplicate"]).Bool()
}

func (s *sMojingDevice) CommandTimeout(ctx context.Context, commandID string, meta service.MojingRequestContext) (g.Map, error) {
	record, err := mojingdb.DB().GetOne(ctx, `
		update backend.device_commands
		set status = 'timeout', error_code = 'DEVICE_COMMAND_TIMEOUT', error_message = 'command timed out',
		    acked_at = now(), updated_at = now()
		where command_id = $1 and deleted = false
		  and status in ('created','accepted','published','sent','executing')
		  and timeout_at is not null and timeout_at <= now()
		returning id::text as id, device_id::text as device_id, user_id::text as user_id, command_name
	`, commandID)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotFound, "DEVICE_COMMAND_NOT_FOUND")
	}
	if record["command_name"].String() == "firmware_update" {
		if err := s.syncFirmwareCommandTimeout(ctx, record["device_id"].String(), commandID); err != nil {
			return nil, err
		}
	}
	if record["command_name"].String() == "leaveRoom" {
		if err := service.MojingRTC().FinalizeLeaveRoom(ctx, commandID, "timeout"); err != nil {
			g.Log().Warningf(ctx, "finalize leaveRoom after timeout failed: command_id=%s err=%v", commandID, err)
		}
	}
	if userID := record["user_id"].String(); userID != "" {
		statusMap, statusErr := s.commandStatus(ctx, record["device_id"].String(), commandID)
		if statusErr != nil {
			return nil, statusErr
		}
		s.publishCommandChanged(ctx, userID, meta.TraceID, "timeout", statusMap)
		return statusMap, nil
	}
	return g.Map{"command_id": commandID, "status": "timeout"}, nil
}

func (s *sMojingDevice) ExpireDeviceCommands(ctx context.Context, limit int) (int, error) {
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}
	records, err := mojingdb.DB().GetAll(ctx, `
		with expired as (
		  select id
		  from backend.device_commands
		  where deleted = false
		    and status in ('created','accepted','published','sent','executing')
		    and timeout_at is not null
		    and timeout_at <= now()
		  order by timeout_at asc
		  limit $1
		  for update skip locked
		)
		update backend.device_commands dc
		set status = 'timeout',
		    error_code = 'DEVICE_COMMAND_TIMEOUT',
		    error_message = 'command timed out',
		    acked_at = now(),
		    updated_at = now()
		from expired
		where dc.id = expired.id
		returning dc.command_id, dc.device_id::text as device_id,
		          dc.user_id::text as user_id, dc.command_name
	`, limit)
	if err != nil {
		return 0, err
	}
	for _, record := range records {
		commandID := record["command_id"].String()
		deviceID := record["device_id"].String()
		if record["command_name"].String() == "firmware_update" {
			if err := s.syncFirmwareCommandTimeout(ctx, deviceID, commandID); err != nil {
				return len(records), err
			}
		}
		if record["command_name"].String() == "capture_photo" {
			_, _ = mojingdb.DB().Exec(ctx, `update backend.media_assets set upload_status='failed',updated_at=now() where source_command_id=(select id from backend.device_commands where command_id=$1) and deleted=false`, commandID)
		}
		if record["command_name"].String() == "leaveRoom" {
			if err := service.MojingRTC().FinalizeLeaveRoom(ctx, commandID, "timeout"); err != nil {
				g.Log().Warningf(ctx, "finalize leaveRoom after timeout failed: command_id=%s err=%v", commandID, err)
			}
		}
		if userID := record["user_id"].String(); userID != "" {
			s.publishCommandChanged(ctx, userID, "", "timeout", g.Map{
				"command_id": commandID, "device_id": deviceID, "command": record["command_name"].String(),
				"status": "timeout", "error_code": "DEVICE_COMMAND_TIMEOUT", "error_message": "command timed out",
				"updated_at": time.Now().UTC().Format(time.RFC3339Nano),
			})
		}
	}
	return len(records), nil
}

func (s *sMojingDevice) ExpireDevicePresence(ctx context.Context, staleAfter time.Duration, limit int) (int, error) {
	if staleAfter <= 0 {
		staleAfter = 15 * time.Minute
	}
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}
	records, err := mojingdb.DB().GetAll(ctx, `
		with stale as (
		  select id
		  from backend.device_state_current
		  where deleted = false and online_state = 'online'
		    and last_message_at is not null
		    and last_message_at <= now() - ($1 * interval '1 second')
		  order by last_message_at asc
		  limit $2
		  for update skip locked
		)
		update backend.device_state_current state
		set online_state = 'offline', mqtt_state = 'disconnected', updated_at = now()
		from stale
		where state.id = stale.id
		returning state.device_id::text as device_id
	`, int64(staleAfter/time.Second), limit)
	if err != nil {
		return 0, err
	}
	return len(records), nil
}

func (s *sMojingDevice) AgentDeviceCommand(ctx context.Context, req g.Map, meta service.MojingRequestContext) (g.Map, error) {
	command := shared.StringField(req, "command")
	if !isAgentDeviceCommand(command) {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "AGENT_COMMAND_UNSUPPORTED")
	}
	deviceID := shared.StringField(req, "device_id")
	if deviceID == "" {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "AGENT_DEVICE_ID_REQUIRED")
	}
	if err := s.ensureDeviceExists(ctx, deviceID); err != nil {
		return nil, err
	}
	params, err := s.prepareAgentCommandParams(ctx, deviceID, command, shared.MapField(req, "params"))
	if err != nil {
		return nil, err
	}
	owner, err := s.activeBindingOwner(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	if owner == "" {
		return nil, shared.Fail(gcode.CodeNotAuthorized, "DEVICE_NOT_BOUND")
	}
	traceID := shared.FirstText(shared.StringField(req, "trace_id"), meta.TraceID)
	commandID := shared.StringField(req, "command_id")
	if commandID == "" {
		commandID = fmt.Sprintf("cmd_%s_%d_%s", shared.HashShort(deviceID), time.Now().UnixMilli(), shared.RandomToken()[:8])
	}
	if err := waitAgentMQTTPublishDelay(ctx); err != nil {
		return nil, err
	}
	rec, err := s.createCommand(ctx, commandID, deviceID, owner, "agent", command, params, traceID, true)
	if err != nil {
		if status, statusErr := s.commandStatus(ctx, deviceID, commandID); statusErr == nil && shared.StringField(status, "status") == "publish_failed" {
			return status, nil
		}
		return nil, err
	}
	s.publishCommandChanged(ctx, owner, traceID, "created", g.Map{
		"command_id": rec.CommandID, "device_id": deviceID, "command": rec.CommandName, "status": rec.Status,
	})
	return s.waitAgentCommandResult(ctx, deviceID, rec.CommandID, command, traceID)
}

func waitAgentMQTTPublishDelay(ctx context.Context) error {
	if agentMQTTPublishDelay <= 0 {
		return nil
	}
	timer := time.NewTimer(agentMQTTPublishDelay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func isAgentDeviceCommand(command string) bool {
	switch strings.TrimSpace(command) {
	case "volume_up", "volume_down", "volume_set",
		"light_brightness_up", "light_brightness_down", "light_brightness_set",
		"light_color_temp", "light_preset_mode", "set_idle_timeout", "capture_photo", "leaveRoom":
		return true
	default:
		return false
	}
}

// AgentDeviceStatus 供 agent 的 device_status 工具查询设备实时状态（电量、信号、音量、灯光、色温等）。
// 响应字段名与 mojing_agent-main/Mojing/tools/device_status.py 对齐；只读，不会触发硬件动作。
func (s *sMojingDevice) AgentDeviceStatus(ctx context.Context, req g.Map, meta service.MojingRequestContext) (g.Map, error) {
	// agent 的 device_status 工具发送 camelCase（deviceId/deviceCode），兼容后端 snake_case 两种写法
	deviceID, err := s.resolveDeviceIDByCode(
		ctx,
		shared.FirstText(shared.StringField(req, "device_id"), shared.StringField(req, "deviceId")),
		shared.FirstText(shared.StringField(req, "device_code"), shared.StringField(req, "deviceCode")),
	)
	if err != nil {
		return nil, err
	}
	field := strings.TrimSpace(shared.StringField(req, "field"))
	record, err := mojingdb.DB().GetOne(ctx, `
		select d.device_code,
		       coalesce(d.display_name, '') as display_name,
		       coalesce(d.current_firmware_version, '') as firmware,
		       coalesce(st.online_state, 'unknown') as online_state,
		       coalesce(st.mqtt_state, 'unknown') as mqtt_state,
		       st.last_connected_at, st.last_message_at,
		       st.battery_percent, st.signal_percent, st.volume_percent,
		       st.brightness_percent, st.color_temp_percent
		from backend.devices d
		left join backend.device_state_current st on st.device_id = d.id and st.deleted = false
		where d.id = $1 and d.deleted = false
	`, deviceID)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotFound, "DEVICE_NOT_FOUND")
	}
	deviceName := record["display_name"].String()
	if deviceName == "" {
		deviceName = record["device_code"].String()
	}
	allFields := g.Map{
		"battery_level":          shared.NilIfEmpty(record["battery_percent"]),
		"signal_strength":        shared.NilIfEmpty(record["signal_percent"]),
		"status":                 deviceOnlineInt(record["online_state"].String()),
		"mqtt_status":            deviceMQTTConnectedInt(record["mqtt_state"].String()),
		"firmware_version":       record["firmware"].String(),
		"device_name":            deviceName,
		"current_volume":         shared.NilIfEmpty(record["volume_percent"]),
		"current_brightness":     shared.NilIfEmpty(record["brightness_percent"]),
		"color_temp_percentage":  shared.NilIfEmpty(record["color_temp_percent"]),
		"last_connect_time":      shared.ISOTime(record["last_connected_at"]),
		"last_mqtt_message_time": shared.ISOTime(record["last_message_at"]),
	}
	if field != "" {
		value, ok := allFields[field]
		if !ok {
			return nil, shared.Fail(gcode.CodeInvalidParameter, "DEVICE_STATUS_UNSUPPORTED_FIELD")
		}
		return g.Map{"fieldValue": value}, nil
	}
	return g.Map{"allFields": allFields}, nil
}

func deviceOnlineInt(onlineState string) int {
	if strings.EqualFold(onlineState, "online") {
		return 1
	}
	return 0
}

func deviceMQTTConnectedInt(mqttState string) int {
	if strings.EqualFold(mqttState, "connected") {
		return 1
	}
	return 0
}

func (s *sMojingDevice) prepareAgentCommandParams(ctx context.Context, deviceID, command string, input g.Map) (g.Map, error) {
	params := g.Map{}
	for key, value := range input {
		params[key] = value
	}
	if command == "capture_photo" && shared.StringField(params, "quality") == "" {
		params["quality"] = "medium"
	}
	if command == "leaveRoom" {
		roomID := shared.StringField(params, "room_id")
		if roomID == "" {
			room, err := mojingdb.DB().GetOne(ctx, `
				select room_id from backend.device_rtc_rooms
				where device_id=$1 and room_status='active' and deleted=false
				order by created_at desc limit 1
			`, deviceID)
			if err != nil {
				return nil, err
			}
			if room.IsEmpty() {
				return nil, shared.Fail(gcode.CodeNotFound, "RTC_ACTIVE_ROOM_NOT_FOUND")
			}
			roomID = room["room_id"].String()
		}
		params["room_id"] = roomID
		if shared.StringField(params, "reason") == "" {
			params["reason"] = "agent_user_request"
		}
	}
	if err := validateCommand(command, params); err != nil {
		return nil, err
	}
	return params, nil
}

func (s *sMojingDevice) waitAgentCommandResult(ctx context.Context, deviceID, commandID, command, traceID string) (g.Map, error) {
	record, err := mojingdb.DB().GetOne(ctx, `
		select timeout_at
		from backend.device_commands
		where command_id=$1 and device_id=$2 and source='agent' and deleted=false
	`, commandID, deviceID)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotFound, "AGENT_DEVICE_COMMAND_NOT_FOUND")
	}
	deadline := record["timeout_at"].Time()
	if deadline.IsZero() {
		deadline = time.Now().Add(15 * time.Second)
	}
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		result, err := s.commandStatus(ctx, deviceID, commandID)
		if err != nil {
			return nil, err
		}
		status := shared.StringField(result, "status")
		switch status {
		case "ack_success":
			if command != "capture_photo" || (g.NewVar(result["result_ready"]).Bool() && shared.StringField(result, "photo_url") != "") {
				return result, nil
			}
		case "ack_failed", "timeout", "publish_failed":
			return result, nil
		}
		if !time.Now().Before(deadline) {
			_, timeoutErr := s.CommandTimeout(ctx, commandID, service.MojingRequestContext{TraceID: traceID})
			if timeoutErr != nil {
				latest, latestErr := s.commandStatus(ctx, deviceID, commandID)
				if latestErr != nil {
					return nil, timeoutErr
				}
				if shared.IsIn(shared.StringField(latest, "status"), "ack_success", "ack_failed", "timeout", "publish_failed") {
					return latest, nil
				}
				return nil, timeoutErr
			}
			result, err = s.commandStatus(ctx, deviceID, commandID)
			if err != nil {
				return nil, err
			}
			return result, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ticker.C:
		}
	}
}

func (s *sMojingDevice) CreateInternalCommand(ctx context.Context, in service.MojingDeviceCommandInput) (g.Map, error) {
	if err := s.ensureDeviceExists(ctx, in.DeviceID); err != nil {
		return nil, err
	}
	if err := validateCommand(in.Command, in.Data); err != nil {
		return nil, err
	}
	rec, err := s.createCommand(ctx, in.CommandID, in.DeviceID, in.UserID, shared.FirstText(in.Source, "internal"), in.Command, in.Data, in.TraceID, in.MarkSent)
	if err != nil {
		return nil, err
	}
	if rec.UserID != "" {
		s.publishCommandChanged(ctx, rec.UserID, in.TraceID, "created", g.Map{
			"command_id": rec.CommandID, "device_id": rec.DeviceID, "command": rec.CommandName, "status": rec.Status,
		})
	}
	return g.Map{
		"command_id": rec.CommandID,
		"status":     "accepted",
		"downlink":   g.Map{"topic": rec.MQTTTopic, "qos": rec.MQTTQOS, "payload": rec.Downlink},
	}, nil
}

func (s *sMojingDevice) upsertDevice(ctx context.Context, code, deviceSN, typ, displayName, firmware, hardwareHint, hardwareHash, hardwarePublicKey, factoryBatchID string, factoryManufacturedAt any, registrationSecretVersion, registrationSecret string) (string, string, error) {
	record, err := mojingdb.DB().GetOne(ctx, `
		select id::text as id, device_code, coalesce(hardware_public_key,'') as hardware_public_key
		from backend.devices
		where deleted = false and (
		  ($1 <> '' and hardware_fingerprint_hash = $1) or ($2 <> '' and device_sn = $2) or device_code = $3
		)
		order by case when $1 <> '' and hardware_fingerprint_hash = $1 then 0 when $2 <> '' and device_sn = $2 then 1 else 2 end, created_at asc
		limit 1
	`, hardwareHash, deviceSN, code)
	if err != nil {
		return "", "", err
	}
	if !record.IsEmpty() {
		id := record["id"].String()
		storedPublicKey := strings.TrimSpace(record["hardware_public_key"].String())
		providedPublicKey := strings.TrimSpace(hardwarePublicKey)
		if storedPublicKey != "" && providedPublicKey == "" {
			return "", "", shared.Fail(gcode.CodeInvalidParameter, "DEVICE_HARDWARE_PUBLIC_KEY_REQUIRED")
		}
		if storedPublicKey != "" && providedPublicKey != "" && storedPublicKey != providedPublicKey {
			return "", "", shared.Fail(gcode.CodeNotAuthorized, "DEVICE_HARDWARE_PUBLIC_KEY_MISMATCH")
		}
		_, err = mojingdb.DB().Exec(ctx, `
			update backend.devices
			set device_sn = coalesce(device_sn, $2), device_type = $3, display_name = coalesce($4, display_name),
			    current_firmware_version = coalesce($5, current_firmware_version),
			    hardware_fingerprint_hint = coalesce($6, hardware_fingerprint_hint),
			    hardware_fingerprint_hash = coalesce($7, hardware_fingerprint_hash),
			    hardware_public_key = coalesce($8, hardware_public_key),
			    factory_batch_id = coalesce($9, factory_batch_id),
			    factory_manufactured_at = coalesce($10, factory_manufactured_at),
			    registration_secret_version = coalesce($11, registration_secret_version),
			    registration_secret = coalesce($12, registration_secret),
			    lifecycle_status = case
			      when lifecycle_status in ('registered','activated') and not exists (
			        select 1 from backend.device_mqtt_credentials
			        where device_id = $1 and credential_status = 'active' and deleted = false
			      ) then 'provisioning'
			      else lifecycle_status
			    end,
			    updated_at = now()
			where id = $1
		`, id, shared.NullText(deviceSN), typ, shared.NullText(displayName), shared.NullText(firmware), shared.NullText(hardwareHint), shared.NullText(hardwareHash), shared.NullText(hardwarePublicKey), shared.NullText(factoryBatchID), factoryManufacturedAt, shared.NullText(registrationSecretVersion), shared.NullText(registrationSecret))
		return id, record["device_code"].String(), err
	}
	id := uuid.NewString()
	_, err = mojingdb.DB().Exec(ctx, `
		insert into backend.devices
		  (id, device_code, device_sn, device_type, display_name, current_firmware_version, hardware_fingerprint_hint, hardware_fingerprint_hash, hardware_public_key,
		   factory_batch_id, factory_manufactured_at, registration_secret_version, registration_secret, lifecycle_status)
		values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,'provisioning')
	`, id, code, deviceSN, typ, shared.NullText(displayName), shared.NullText(firmware), shared.NullText(hardwareHint), shared.NullText(hardwareHash), shared.NullText(hardwarePublicKey), shared.NullText(factoryBatchID), factoryManufacturedAt, shared.NullText(registrationSecretVersion), shared.NullText(registrationSecret))
	return id, code, err
}

func (s *sMojingDevice) ensureRegistrationIdentityAvailable(ctx context.Context, hardwareHash, deviceSN, deviceCode, hardwarePublicKey string) error {
	record, err := mojingdb.DB().GetOne(ctx, `
		select d.id::text as device_id, coalesce(d.hardware_public_key,'') as hardware_public_key,
		       coalesce(d.device_sn,'') as device_sn, coalesce(d.hardware_fingerprint_hash,'') as hardware_fingerprint_hash,
		       exists(
		         select 1 from backend.user_device_bindings b
		         where b.device_id=d.id and b.status='active' and b.deleted=false
		       ) as actively_bound
		from backend.devices d
		where d.deleted=false and (
		  ($1 <> '' and d.hardware_fingerprint_hash=$1) or ($2 <> '' and d.device_sn=$2) or d.device_code=$3
		)
		order by case when $1 <> '' and d.hardware_fingerprint_hash=$1 then 0 when $2 <> '' and d.device_sn=$2 then 1 else 2 end, d.created_at asc
		limit 1
	`, hardwareHash, deviceSN, deviceCode)
	if err != nil {
		return err
	}
	if record.IsEmpty() {
		return nil
	}
	if record["actively_bound"].Bool() {
		return shared.Fail(gcode.CodeBusinessValidationFailed, "DEVICE_BOUND_CONFLICT")
	}
	storedSN := strings.TrimSpace(record["device_sn"].String())
	if storedSN != "" && storedSN != deviceSN {
		return shared.Fail(gcode.CodeBusinessValidationFailed, "DEVICE_SN_MISMATCH")
	}
	storedHardwareHash := strings.TrimSpace(record["hardware_fingerprint_hash"].String())
	if storedHardwareHash != "" && storedHardwareHash != hardwareHash {
		return shared.Fail(gcode.CodeBusinessValidationFailed, "DEVICE_SN_CONFLICT")
	}
	storedPublicKey := strings.TrimSpace(record["hardware_public_key"].String())
	providedPublicKey := strings.TrimSpace(hardwarePublicKey)
	if storedPublicKey != "" && providedPublicKey == "" {
		return shared.Fail(gcode.CodeInvalidParameter, "DEVICE_HARDWARE_PUBLIC_KEY_REQUIRED")
	}
	if storedPublicKey != "" && providedPublicKey != "" && storedPublicKey != providedPublicKey {
		return shared.Fail(gcode.CodeNotAuthorized, "DEVICE_HARDWARE_PUBLIC_KEY_MISMATCH")
	}
	return nil
}

func (s *sMojingDevice) upsertMQTTCredential(ctx context.Context, deviceID, provider, providerInstanceID, region, key, secretRef, host string, port int) error {
	record, err := mojingdb.DB().GetOne(ctx, `
		select id::text as id from backend.device_mqtt_credentials
		where device_id = $1 and credential_status = 'active' and deleted = false
	`, deviceID)
	if err != nil {
		return err
	}
	if !record.IsEmpty() {
		_, err = mojingdb.DB().Exec(ctx, `
			update backend.device_mqtt_credentials
			set provider = $2, provider_instance_id = $3, region = $4, mqtt_device_key = $5, mqtt_secret_ref = $6,
			    broker_host = $7, broker_port = $8, updated_at = now()
			where id = $1
		`, record["id"].String(), provider, shared.NullText(providerInstanceID), shared.NullText(region), key, secretRef, shared.NullText(host), port)
		return err
	}
	_, err = mojingdb.DB().Exec(ctx, `
		insert into backend.device_mqtt_credentials
		  (id, device_id, provider, provider_instance_id, region, mqtt_device_key, mqtt_secret_ref, broker_host, broker_port, auth_type, credential_status)
		values ($1,$2,$3,$4,$5,$6,$7,$8,$9,'device_secret','active')
	`, uuid.NewString(), deviceID, provider, shared.NullText(providerInstanceID), shared.NullText(region), key, secretRef, shared.NullText(host), port)
	return err
}

func (s *sMojingDevice) ensureDeviceState(ctx context.Context, deviceID string) error {
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.device_state_current (id, device_id, online_state, mqtt_state)
		select $1, $2, 'unknown', 'unknown'
		where not exists (
		  select 1 from backend.device_state_current where device_id = $2 and deleted = false
		)
	`, uuid.NewString(), deviceID)
	return err
}

func (s *sMojingDevice) ensureDeviceExists(ctx context.Context, deviceID string) error {
	exists, err := mojingdb.DB().GetValue(ctx, `select exists(select 1 from backend.devices where id = $1 and deleted = false)`, deviceID)
	if err != nil {
		return err
	}
	if !exists.Bool() {
		return shared.Fail(gcode.CodeNotFound, "DEVICE_NOT_FOUND")
	}
	return nil
}

func (s *sMojingDevice) ensureDeviceBound(ctx context.Context, userID, deviceID string) error {
	exists, err := mojingdb.DB().GetValue(ctx, `
		select exists(
		  select 1 from backend.user_device_bindings
		  where user_id = $1 and device_id = $2 and status = 'active' and deleted = false
		)
	`, userID, deviceID)
	if err != nil {
		return err
	}
	if !exists.Bool() {
		return shared.Fail(gcode.CodeNotAuthorized, "DEVICE_NOT_BOUND")
	}
	return nil
}

func (s *sMojingDevice) ensureUserHasPhone(ctx context.Context, userID string) error {
	row, err := mojingdb.DB().GetOne(ctx, `
		select has_phone_identity, coalesce(mobile,'') as mobile
		from backend.users
		where id=$1 and deleted=false
	`, userID)
	if err != nil {
		return err
	}
	if row.IsEmpty() {
		return shared.Fail(gcode.CodeNotFound, "USER_NOT_FOUND")
	}
	if !row["has_phone_identity"].Bool() || strings.TrimSpace(row["mobile"].String()) == "" {
		return shared.Fail(gcode.CodeBusinessValidationFailed, "USER_PHONE_REQUIRED")
	}
	return nil
}

func (s *sMojingDevice) EnsureDeviceBound(ctx context.Context, userID, deviceID string) error {
	return s.ensureDeviceBound(ctx, userID, deviceID)
}

func (s *sMojingDevice) activeBindingOwner(ctx context.Context, deviceID string) (string, error) {
	record, err := mojingdb.DB().GetOne(ctx, `
		select user_id::text as user_id
		from backend.user_device_bindings
		where device_id = $1::uuid and status = 'active' and deleted = false
		order by bound_at desc
		limit 1
	`, deviceID)
	if err != nil {
		return "", err
	}
	if record.IsEmpty() {
		return "", nil
	}
	return record["user_id"].String(), nil
}

func (s *sMojingDevice) ActiveBindingOwner(ctx context.Context, deviceID string) (string, error) {
	return s.activeBindingOwner(ctx, deviceID)
}

func (s *sMojingDevice) refreshUserDeviceSummary(ctx context.Context, userID string) error {
	_, err := mojingdb.DB().Exec(ctx, `
		with active as (
		  select b.*, d.device_code, d.device_type, d.display_name, d.lifecycle_status, d.current_firmware_version
		  from backend.user_device_bindings b
		  join backend.devices d on d.id = b.device_id and d.deleted = false
		  where b.user_id = $1 and b.status = 'active' and b.deleted = false
		), primary_device as (
		  select * from active order by is_primary desc, bound_at desc limit 1
		), summary as (
		  select count(*)::int as bound_count,
		         coalesce(jsonb_agg(jsonb_build_object(
		           'device_id', device_id,
		           'device_code', device_code,
		           'display_name', display_name,
		           'device_type', device_type,
		           'lifecycle_status', lifecycle_status,
		           'is_primary', is_primary,
		           'bound_at', bound_at
		         ) order by is_primary desc, bound_at desc), '[]'::jsonb) as snapshot
		  from active
		)
		update backend.users u
		set has_bound_device = summary.bound_count > 0,
		    bound_device_count = summary.bound_count,
		    primary_device_id = p.device_id,
		    primary_device_code = p.device_code,
		    primary_device_name = p.display_name,
		    primary_device_type = p.device_type,
		    primary_device_lifecycle_status = p.lifecycle_status,
		    primary_device_firmware_version = p.current_firmware_version,
		    primary_device_bound_at = p.bound_at,
		    bound_devices_snapshot = summary.snapshot,
		    updated_at = now()
		from summary
		left join primary_device p on true
		where u.id = $1
	`, userID)
	return err
}

func (s *sMojingDevice) resolveDeviceID(ctx context.Context, deviceID, key string) (string, error) {
	if strings.TrimSpace(deviceID) != "" {
		if err := s.ensureDeviceExists(ctx, deviceID); err != nil {
			return "", err
		}
		return deviceID, nil
	}
	record, err := mojingdb.DB().GetOne(ctx, `
		select d.id::text as id
		from backend.devices d
		join backend.device_mqtt_credentials c on c.device_id = d.id and c.deleted = false
		where c.mqtt_device_key = $1 and d.deleted = false
		order by case when c.credential_status = 'active' then 0 else 1 end, c.assigned_at desc nulls last
		limit 1
	`, key)
	if err != nil {
		return "", err
	}
	if record.IsEmpty() {
		return "", shared.Fail(gcode.CodeNotFound, "DEVICE_NOT_FOUND")
	}
	return record["id"].String(), nil
}

func (s *sMojingDevice) resolveDeviceIDByCode(ctx context.Context, deviceID, deviceCode string) (string, error) {
	if deviceID != "" {
		return s.resolveDeviceID(ctx, deviceID, "")
	}
	record, err := mojingdb.DB().GetOne(ctx, `select id::text as id from backend.devices where device_code = $1 and deleted = false`, deviceCode)
	if err != nil {
		return "", err
	}
	if record.IsEmpty() {
		return "", shared.Fail(gcode.CodeNotFound, "DEVICE_NOT_FOUND")
	}
	return record["id"].String(), nil
}

func (s *sMojingDevice) ResolveDeviceIDByCode(ctx context.Context, deviceID, deviceCode string) (string, error) {
	return s.resolveDeviceIDByCode(ctx, deviceID, deviceCode)
}

func (s *sMojingDevice) upsertDeviceState(ctx context.Context, deviceID, onlineState, mqttState string, values map[string]*int) error {
	if values == nil {
		values = map[string]*int{}
	}
	if err := s.ensureDeviceState(ctx, deviceID); err != nil {
		return err
	}
	_, err := mojingdb.DB().Exec(ctx, `
		update backend.device_state_current
		set online_state = $2, mqtt_state = $3,
		    last_connected_at = case when $2 = 'online' then now() else last_connected_at end,
		    last_message_at = now(),
		    reported_at = now(),
		    battery_percent = coalesce($4, battery_percent),
		    signal_percent = coalesce($5, signal_percent),
		    volume_percent = coalesce($6, volume_percent),
		    brightness_percent = coalesce($7, brightness_percent),
		    color_temp_percent = coalesce($8, color_temp_percent),
		    updated_at = now()
		where device_id = $1 and deleted = false
	`, deviceID, onlineState, mqttState, intPtrValue(values["battery_percent"]), intPtrValue(values["signal_percent"]), intPtrValue(values["volume_percent"]), intPtrValue(values["brightness_percent"]), intPtrValue(values["color_temp_percent"]))
	return err
}

func (s *sMojingDevice) deviceSnapshot(ctx context.Context, deviceID string) (g.Map, error) {
	record, err := mojingdb.DB().GetOne(ctx, `
		select d.device_code, d.device_type, d.lifecycle_status, coalesce(d.display_name,'') as display_name, coalesce(d.current_firmware_version,'') as firmware,
		       coalesce(st.online_state,'unknown') as online_state, coalesce(st.mqtt_state,'unknown') as mqtt_state, st.last_connected_at, st.last_message_at,
		       st.battery_percent, st.signal_percent, st.volume_percent, st.brightness_percent, st.color_temp_percent
		from backend.devices d
		left join backend.device_state_current st on st.device_id = d.id and st.deleted = false
		where d.id = $1 and d.deleted = false
	`, deviceID)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotFound, "DEVICE_NOT_FOUND")
	}
	return g.Map{
		"device_id":       deviceID,
		"device_code":     record["device_code"].String(),
		"device_type":     record["device_type"].String(),
		"display_name":    record["display_name"].String(),
		"lifecycle_state": record["lifecycle_status"].String(),
		"firmware":        record["firmware"].String(),
		"runtime": g.Map{
			"online_state":       record["online_state"].String(),
			"mqtt_state":         record["mqtt_state"].String(),
			"last_connected_at":  shared.ISOTime(record["last_connected_at"]),
			"last_message_at":    shared.ISOTime(record["last_message_at"]),
			"battery_percent":    shared.NilIfEmpty(record["battery_percent"]),
			"signal_percent":     shared.NilIfEmpty(record["signal_percent"]),
			"volume_percent":     shared.NilIfEmpty(record["volume_percent"]),
			"brightness_percent": shared.NilIfEmpty(record["brightness_percent"]),
			"color_temp_percent": shared.NilIfEmpty(record["color_temp_percent"]),
		},
	}, nil
}

func (s *sMojingDevice) createCommand(ctx context.Context, requestedCommandID, deviceID, userID, source, command string, params g.Map, traceID string, markSent bool) (*commandRecord, error) {
	if params == nil {
		params = g.Map{}
	}
	if command == "capture_photo" {
		clean := g.Map{}
		for key, value := range params {
			if key != "upload_url" && key != "photo_id" && key != "media_asset_id" {
				clean[key] = value
			}
		}
		params = clean
	}
	if command == "leaveRoom" {
		roomID := shared.StringField(params, "room_id")
		room, roomErr := mojingdb.DB().GetOne(ctx, `
			select id from backend.device_rtc_rooms
			where device_id=$1 and room_id=$2 and room_status in ('active','closing') and deleted=false
			limit 1
		`, deviceID, roomID)
		if roomErr != nil {
			return nil, roomErr
		}
		if room.IsEmpty() {
			return nil, shared.Fail(gcode.CodeNotFound, "RTC_ACTIVE_ROOM_NOT_FOUND")
		}
	}
	cred, err := mojingdb.DB().GetOne(ctx, `
		select mqtt_device_key
		from backend.device_mqtt_credentials
		where device_id = $1 and credential_status = 'active' and deleted = false
		limit 1
	`, deviceID)
	if err != nil {
		return nil, err
	}
	if cred.IsEmpty() && command == "user_unbind" {
		cred, err = mojingdb.DB().GetOne(ctx, `
			select mqtt_device_key
			from backend.device_mqtt_credentials
			where device_id = $1 and deleted = false and coalesce(mqtt_device_key,'') <> ''
			order by assigned_at desc nulls last
			limit 1
		`, deviceID)
		if err != nil {
			return nil, err
		}
	}
	if cred.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotFound, "DEVICE_MQTT_CREDENTIAL_NOT_FOUND")
	}
	mqttKey := cred["mqtt_device_key"].String()
	commandID := strings.TrimSpace(requestedCommandID)
	if commandID == "" {
		commandID = fmt.Sprintf("cmd_%s_%d_%s", shared.HashShort(deviceID), time.Now().UnixMilli(), shared.RandomToken()[:8])
	}
	if !validCommandID(commandID) {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "DEVICE_COMMAND_ID_INVALID")
	}
	topic := fmt.Sprintf("$iot/%s/user/command", mqttKey)
	paramsJSON, _ := json.Marshal(params)
	status := "accepted"
	recordID := uuid.NewString()
	sqlDB, err := mojingdb.DB().Master()
	if err != nil {
		return nil, err
	}
	insertResult, err := sqlDB.ExecContext(ctx, `
		insert into backend.device_commands
		  (id, command_id, device_id, user_id, source, command_name, request_params, response_payload,
		   status, mqtt_topic, mqtt_qos, published_at, timeout_at, trace_id, owner_instance)
		values ($1,$2,$3,$4,$5,$6,$7::jsonb,'{}'::jsonb,$8,$9,1,$10,now() + interval '15 seconds',$11,$12)
		on conflict do nothing
	`, recordID, commandID, deviceID, shared.NullText(userID), source, command, string(paramsJSON), status, topic, nil, shared.NullText(traceID), shared.NullText(configutil.InstanceID(ctx)))
	if err != nil {
		return nil, err
	}
	inserted, _ := insertResult.RowsAffected()
	if inserted == 0 {
		existing, err := s.existingCommand(ctx, commandID, deviceID, userID, command, string(paramsJSON))
		if err != nil {
			return nil, err
		}
		if existing == nil {
			return nil, shared.Fail(gcode.CodeBusinessValidationFailed, "DEVICE_COMMAND_ID_CONFLICT")
		}
		return existing, nil
	}
	if command == "leaveRoom" {
		_, _ = mojingdb.DB().Exec(ctx, `
			update backend.device_rtc_rooms set room_status='closing',updated_at=now()
			where device_id=$1 and room_id=$2 and room_status='active' and deleted=false
		`, deviceID, shared.StringField(params, "room_id"))
	}
	publishParams := g.Map{}
	for key, value := range params {
		publishParams[key] = value
	}
	if command == "capture_photo" {
		quality := shared.FirstText(shared.StringField(params, "quality"), "medium")
		capture, prepareErr := service.MojingMedia().PrepareCaptureUpload(ctx, recordID, commandID, deviceID, userID, quality)
		if prepareErr != nil {
			_, _ = mojingdb.DB().Exec(ctx, `update backend.device_commands set status='publish_failed',error_code='CAPTURE_UPLOAD_PREPARE_FAILED',error_message=$2,updated_at=now() where id=$1`, recordID, prepareErr.Error())
			return nil, prepareErr
		}
		publishParams["upload_url"] = capture["upload_url"]
		params["object_key"] = capture["object_key"]
		params["photo_url"] = capture["photo_url"]
		paramsJSON, _ = json.Marshal(params)
		_, _ = mojingdb.DB().Exec(ctx, `update backend.device_commands set request_params=$2::jsonb,updated_at=now() where id=$1`, recordID, string(paramsJSON))
	}
	payload := g.Map{"cmd": command, "data": publishParams, "timestamp": time.Now().UnixMilli(), "command_id": commandID}
	if markSent {
		if err := devicemqtt.Publish(ctx, devicemqtt.Message{Topic: topic, QOS: 1, Payload: payload}); err != nil {
			if errors.Is(err, devicemqtt.ErrDisabled) {
				return &commandRecord{ID: recordID, CommandID: commandID, DeviceID: deviceID, UserID: userID, CommandName: command, Status: status, MQTTTopic: topic, MQTTQOS: 1, RequestParams: params, Downlink: payload}, nil
			}
			_, _ = mojingdb.DB().Exec(ctx, `
				update backend.device_commands
				set status = 'publish_failed',
				    error_code = 'DEVICE_MQTT_PUBLISH_FAILED',
				    error_message = $2,
				    updated_at = now()
				where command_id = $1 and deleted = false
			`, commandID, err.Error())
			if command == "leaveRoom" {
				if finalizeErr := service.MojingRTC().FinalizeLeaveRoom(ctx, commandID, "publish_failed"); finalizeErr != nil {
					g.Log().Warningf(ctx, "finalize leaveRoom after publish failure failed: command_id=%s err=%v", commandID, finalizeErr)
				}
			}
			return nil, err
		}
		status = "sent"
		if _, err := mojingdb.DB().Exec(ctx, `
			update backend.device_commands
			set status = 'sent', published_at = now(), updated_at = now()
			where command_id = $1 and deleted = false
		`, commandID); err != nil {
			return nil, err
		}
	}
	return &commandRecord{ID: recordID, CommandID: commandID, DeviceID: deviceID, UserID: userID, CommandName: command, Status: status, MQTTTopic: topic, MQTTQOS: 1, RequestParams: params, Downlink: payload}, nil
}

func validCommandID(commandID string) bool {
	if len(commandID) < 1 || len(commandID) > 128 {
		return false
	}
	for _, r := range commandID {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || strings.ContainsRune("_.:-", r) {
			continue
		}
		return false
	}
	return true
}

func (s *sMojingDevice) existingCommand(ctx context.Context, commandID, deviceID, userID, command, paramsJSON string) (*commandRecord, error) {
	record, err := mojingdb.DB().GetOne(ctx, `
		select id::text as id, command_id, device_id::text as device_id, coalesce(user_id::text,'') as user_id,
		       command_name, status, coalesce(mqtt_topic,'') as mqtt_topic, coalesce(mqtt_qos,1) as mqtt_qos,
		       request_params::text as request_params
		from backend.device_commands
		where command_id = $1 and device_id = $2 and coalesce(user_id::text,'') = $3
		  and command_name = $4 and deleted = false
	`, commandID, deviceID, userID, command)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, nil
	}
	params := g.Map{}
	_ = json.Unmarshal([]byte(record["request_params"].String()), &params)
	wantParams := g.Map{}
	_ = json.Unmarshal([]byte(paramsJSON), &wantParams)
	compareParams := g.Map{}
	for key, value := range params {
		if command == "capture_photo" && (key == "object_key" || key == "photo_url") {
			continue
		}
		compareParams[key] = value
	}
	actualJSON, _ := json.Marshal(compareParams)
	wantJSON, _ := json.Marshal(wantParams)
	if string(actualJSON) != string(wantJSON) {
		return nil, nil
	}
	return &commandRecord{
		ID: record["id"].String(), CommandID: commandID, DeviceID: deviceID, UserID: userID,
		CommandName: command, Status: record["status"].String(), MQTTTopic: record["mqtt_topic"].String(),
		MQTTQOS: record["mqtt_qos"].Int(), RequestParams: params,
		Downlink: g.Map{"cmd": command, "data": params, "command_id": commandID},
	}, nil
}

func (s *sMojingDevice) commandStatus(ctx context.Context, deviceID, commandID string) (g.Map, error) {
	record, err := mojingdb.DB().GetOne(ctx, `
		select dc.status, dc.command_name, coalesce(dc.mqtt_topic,'') as mqtt_topic, dc.mqtt_qos, dc.response_payload::text as response_payload,
		       dc.error_code, dc.error_message, dc.result_type, dc.result_asset_id::text as result_asset_id, dc.result_ready,
		       coalesce(ma.media_url,'') as photo_url, dc.created_at, dc.updated_at
		from backend.device_commands dc
		left join backend.media_assets ma on ma.id=dc.result_asset_id and ma.deleted=false
		where dc.device_id = $1 and dc.command_id = $2 and dc.deleted = false
	`, deviceID, commandID)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotFound, "DEVICE_COMMAND_NOT_FOUND")
	}
	var response interface{} = g.Map{}
	_ = json.Unmarshal([]byte(record["response_payload"].String()), &response)
	return g.Map{
		"command_id":      commandID,
		"device_id":       deviceID,
		"command":         record["command_name"].String(),
		"status":          record["status"].String(),
		"mqtt_topic":      record["mqtt_topic"].String(),
		"mqtt_qos":        shared.NilIfEmpty(record["mqtt_qos"]),
		"response":        response,
		"error_code":      record["error_code"].String(),
		"error_message":   record["error_message"].String(),
		"result_type":     record["result_type"].String(),
		"result_asset_id": record["result_asset_id"].String(),
		"result_ready":    record["result_ready"].Bool(),
		"photo_url":       record["photo_url"].String(),
		"created_at":      shared.ISOTime(record["created_at"]),
		"updated_at":      shared.ISOTime(record["updated_at"]),
	}, nil
}

func (s *sMojingDevice) applyCommandResponse(ctx context.Context, mqttKey, commandID, command, status, message string, result g.Map, ts int64) (g.Map, error) {
	if result == nil {
		result = g.Map{}
	}
	record, err := mojingdb.DB().GetOne(ctx, `
		select dc.id::text as id, dc.device_id::text as device_id, dc.command_name, dc.status, dc.user_id::text as user_id,
		       coalesce(dc.source, '') as source, coalesce(d.device_code, '') as device_code,
		       coalesce(dc.mqtt_topic,'') as mqtt_topic, coalesce(dc.mqtt_qos,1) as mqtt_qos
		from backend.device_commands dc
		left join backend.devices d on d.id = dc.device_id and d.deleted = false
		where dc.command_id = $1 and dc.deleted = false
		  and (
		    $2 = ''
		    or exists (
		      select 1 from backend.device_mqtt_credentials c
		      where c.device_id = dc.device_id and c.deleted = false and c.mqtt_device_key = $2
		    )
		  )
	`, commandID, mqttKey)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotFound, "DEVICE_COMMAND_NOT_FOUND")
	}
	_ = s.touchDeviceMessage(ctx, record["device_id"].String())
	if command == "" {
		command = record["command_name"].String()
	}
	if record["command_name"].String() == "firmware_update" && strings.EqualFold(status, "accepted") {
		responsePayload := g.Map{"command_id": commandID, "command": command, "status": status, "message": message, "result": result, "timestamp": ts}
		responseJSON, _ := json.Marshal(responsePayload)
		updated, err := mojingdb.DB().GetOne(ctx, `
			update backend.device_commands
			set status='executing', response_payload=$2::jsonb, acked_at=now(),
			    timeout_at=now()+interval '10 minutes', error_code=null, error_message=null, updated_at=now()
			where command_id=$1 and deleted=false
			  and status in ('created','accepted','published','sent')
			  and (timeout_at is null or timeout_at > now())
			returning device_id::text as device_id
		`, commandID, string(responseJSON))
		if err != nil {
			return nil, err
		}
		if !updated.IsEmpty() {
			_, _ = mojingdb.DB().Exec(ctx, `
				update backend.devices
				set ota_status='downloading', last_ota_command_id=$2, updated_at=now()
				where id=$1 and deleted=false
			`, updated["device_id"].String(), commandID)
		}
		statusMap, statusErr := s.commandStatus(ctx, record["device_id"].String(), commandID)
		if statusErr != nil {
			return nil, statusErr
		}
		if updated.IsEmpty() {
			statusMap["duplicate"] = true
			if statusMap["status"] == "timeout" {
				statusMap["late"] = true
			}
		}
		return statusMap, nil
	}
	if shared.IsIn(record["status"].String(), "ack_success", "ack_failed", "timeout") {
		if record["command_name"].String() == "user_unbind" && strings.EqualFold(status, "success") {
			if completeErr := s.markHardwareCleanupCompleted(ctx, record["device_id"].String()); completeErr != nil {
				return nil, completeErr
			}
		}
		statusMap, err := s.commandStatus(ctx, record["device_id"].String(), commandID)
		if err != nil {
			return nil, err
		}
		statusMap["duplicate"] = true
		if record["status"].String() == "timeout" {
			statusMap["late"] = true
		}
		return statusMap, nil
	}
	if record["command_name"].String() == "firmware_update" && record["status"].String() != "executing" {
		return nil, shared.Fail(gcode.CodeBusinessValidationFailed, "FIRMWARE_UPDATE_NOT_ACCEPTED")
	}
	newStatus := "ack_failed"
	var errorCode interface{} = "DEVICE_COMMAND_ACK_FAILED"
	var errorMessage interface{} = shared.NullText(message)
	if strings.EqualFold(status, "success") {
		newStatus = "ack_success"
		errorCode = nil
		errorMessage = nil
	}
	responsePayload := g.Map{"command_id": commandID, "command": command, "status": status, "message": message, "result": result, "timestamp": ts}
	responseJSON, _ := json.Marshal(responsePayload)
	updateResult, err := mojingdb.DB().Exec(ctx, `
		update backend.device_commands
		set status = $2, response_payload = $3::jsonb, acked_at = now(),
		    error_code = $4, error_message = $5, updated_at = now()
		where command_id = $1 and deleted = false
		  and status in ('created','accepted','published','sent','executing')
		  and (timeout_at is null or timeout_at > now())
	`, commandID, newStatus, string(responseJSON), errorCode, errorMessage)
	if err != nil {
		return nil, err
	}
	updated, _ := updateResult.RowsAffected()
	if updated == 0 {
		_, _ = mojingdb.DB().Exec(ctx, `
			update backend.device_commands
			set status = 'timeout', error_code = 'DEVICE_COMMAND_TIMEOUT', error_message = 'command timed out',
			    acked_at = now(), updated_at = now()
			where command_id = $1 and deleted = false
			  and status in ('created','accepted','published','sent','executing')
			  and timeout_at is not null and timeout_at <= now()
		`, commandID)
		statusMap, statusErr := s.commandStatus(ctx, record["device_id"].String(), commandID)
		if statusErr != nil {
			return nil, statusErr
		}
		statusMap["duplicate"] = true
		if statusMap["status"] == "timeout" {
			statusMap["late"] = true
		}
		return statusMap, nil
	}
	if newStatus == "ack_success" {
		_ = s.syncRuntimeFromCommandResult(ctx, record["device_id"].String(), result)
	} else if record["command_name"].String() == "capture_photo" {
		_, _ = mojingdb.DB().Exec(ctx, `update backend.media_assets set upload_status='failed',updated_at=now() where source_command_id=$1 and deleted=false`, record["id"].String())
	}
	if record["command_name"].String() == "firmware_update" {
		_ = s.syncFirmwareFromCommandResult(ctx, record["device_id"].String(), commandID, newStatus, message, result)
	}
	var photoReady interface{}
	if record["command_name"].String() == "capture_photo" && newStatus == "ack_success" {
		photo, err := service.MojingChat().HandleCapturePhotoResult(ctx, service.MojingCommandRecord{
			ID:          record["id"].String(),
			CommandID:   commandID,
			DeviceID:    record["device_id"].String(),
			DeviceCode:  record["device_code"].String(),
			UserID:      record["user_id"].String(),
			Source:      record["source"].String(),
			CommandName: record["command_name"].String(),
		}, result)
		if err != nil {
			return nil, err
		}
		photoReady = photo
	}
	if record["command_name"].String() == "leaveRoom" {
		if err := service.MojingRTC().FinalizeLeaveRoom(ctx, commandID, newStatus); err != nil {
			g.Log().Warningf(ctx, "finalize leaveRoom after response failed: command_id=%s err=%v", commandID, err)
		}
	}
	statusMap, err := s.commandStatus(ctx, record["device_id"].String(), commandID)
	if err != nil {
		return nil, err
	}
	if photoReady != nil {
		statusMap["photo_ready"] = photoReady
	}
	return statusMap, nil
}

func (s *sMojingDevice) syncRuntimeFromCommandResult(ctx context.Context, deviceID string, result g.Map) error {
	values := map[string]*int{}
	if v, ok := shared.NumericResult(result, "current_volume"); ok {
		values["volume_percent"] = &v
	}
	if v, ok := shared.NumericResult(result, "current_brightness"); ok {
		values["brightness_percent"] = &v
	}
	if v, ok := shared.NumericResult(result, "color_temp_percentage"); ok {
		values["color_temp_percent"] = &v
	}
	if len(values) == 0 {
		return nil
	}
	if err := s.ensureDeviceState(ctx, deviceID); err != nil {
		return err
	}
	_, err := mojingdb.DB().Exec(ctx, `
		update backend.device_state_current
		set volume_percent = coalesce($2, volume_percent),
		    brightness_percent = coalesce($3, brightness_percent),
		    color_temp_percent = coalesce($4, color_temp_percent),
		    last_message_at = now(), updated_at = now()
		where device_id = $1 and deleted = false
	`, deviceID, intPtrValue(values["volume_percent"]), intPtrValue(values["brightness_percent"]), intPtrValue(values["color_temp_percent"]))
	return err
}

func (s *sMojingDevice) touchDeviceMessage(ctx context.Context, deviceID string) error {
	if err := s.ensureDeviceState(ctx, deviceID); err != nil {
		return err
	}
	_, err := mojingdb.DB().Exec(ctx, `
		update backend.device_state_current
		set last_message_at = now(), updated_at = now()
		where device_id = $1 and deleted = false
	`, deviceID)
	return err
}

func (s *sMojingDevice) syncFirmwareFromCommandResult(ctx context.Context, deviceID, commandID, commandStatus, message string, result g.Map) error {
	if commandStatus != "ack_success" {
		_, err := mojingdb.DB().Exec(ctx, `
			update backend.devices
			set ota_status = 'failed',
			    last_ota_command_id = $2,
			    last_ota_result_at = now(),
			    last_ota_error_code = 'DEVICE_COMMAND_ACK_FAILED',
			    last_ota_error_message = $3,
			    updated_at = now()
			where id = $1 and deleted = false
		`, deviceID, commandID, shared.NullText(message))
		return err
	}
	versionName := shared.FirstText(shared.StringField(result, "version_name"), shared.StringField(result, "version"), shared.StringField(result, "current_firmware_version"))
	versionCode, hasVersionCode := shared.NumericResult(result, "version_code")
	if versionName == "" || !hasVersionCode {
		record, err := mojingdb.DB().GetOne(ctx, `
			select coalesce(target_firmware_version, '') as target_firmware_version,
			       coalesce(target_firmware_version_code, 0) as target_firmware_version_code
			from backend.devices
			where id = $1 and deleted = false
		`, deviceID)
		if err != nil {
			return err
		}
		if versionName == "" {
			versionName = record["target_firmware_version"].String()
		}
		if !hasVersionCode {
			versionCode = record["target_firmware_version_code"].Int()
		}
	}
	_, err := mojingdb.DB().Exec(ctx, `
		update backend.devices
		set current_firmware_version = coalesce($2, current_firmware_version),
		    current_firmware_version_code = coalesce($3, current_firmware_version_code),
		    ota_status = 'completed',
		    last_ota_command_id = $4,
		    last_ota_result_at = now(),
		    last_ota_error_code = null,
		    last_ota_error_message = null,
		    updated_at = now()
		where id = $1 and deleted = false
	`, deviceID, shared.NullText(versionName), nullablePositiveInt(versionCode), commandID)
	return err
}

func (s *sMojingDevice) syncFirmwareFromStateReport(ctx context.Context, deviceID string, req g.Map) error {
	versionName := shared.FirstText(shared.StringField(req, "firmware_version"), shared.StringField(req, "version"), shared.StringField(req, "current_firmware_version"))
	versionCode, hasVersionCode := shared.NumericResult(req, "version_code")
	if !hasVersionCode {
		versionCode, hasVersionCode = shared.NumericResult(req, "firmware_version_code")
	}
	otaStatus := shared.StringField(req, "ota_status")
	if otaStatus != "" && !shared.IsIn(otaStatus, "idle", "pending", "sent", "downloading", "ack_success", "ack_failed", "failed", "completed", "timeout") {
		return shared.Fail(gcode.CodeInvalidParameter, "DEVICE_STATE_INVALID")
	}
	if versionName == "" && !hasVersionCode && otaStatus == "" {
		return nil
	}
	_, err := mojingdb.DB().Exec(ctx, `
		update backend.devices
		set current_firmware_version = coalesce($2, current_firmware_version),
		    current_firmware_version_code = coalesce($3, current_firmware_version_code),
		    ota_status = coalesce($4, ota_status),
		    last_ota_result_at = case when $4 is null then last_ota_result_at else now() end,
		    updated_at = now()
		where id = $1 and deleted = false
	`, deviceID, shared.NullText(versionName), nullablePositiveInt(versionCode), shared.NullText(otaStatus))
	return err
}

func (s *sMojingDevice) syncFirmwareCommandTimeout(ctx context.Context, deviceID, commandID string) error {
	_, err := mojingdb.DB().Exec(ctx, `
		update backend.devices
		set ota_status = 'timeout',
		    last_ota_command_id = $2,
		    last_ota_result_at = now(),
		    last_ota_error_code = 'DEVICE_COMMAND_TIMEOUT',
		    last_ota_error_message = 'command timed out',
		    updated_at = now()
		where id = $1 and deleted = false
	`, deviceID, commandID)
	return err
}

func (s *sMojingDevice) commandOwner(ctx context.Context, commandID string) (deviceID string, userID string, ok bool) {
	record, err := mojingdb.DB().GetOne(ctx, `select device_id::text as device_id, user_id::text as user_id from backend.device_commands where command_id = $1 and deleted = false`, commandID)
	if err != nil || record.IsEmpty() || record["user_id"].String() == "" {
		return "", "", false
	}
	return record["device_id"].String(), record["user_id"].String(), true
}

func (s *sMojingDevice) publishCommandChanged(ctx context.Context, userID, traceID, action string, statusMap g.Map) {
	data := commandRealtimeData(action, statusMap)
	commandID := shared.StringField(data, "command_id")
	mojingrealtime.Publish(ctx, userID, "devices", "device.command_changed", "device_command", commandID, traceID, data)
}

func commandRealtimeData(action string, statusMap g.Map) g.Map {
	commandID := shared.StringField(statusMap, "command_id")
	deviceID := shared.StringField(statusMap, "device_id")
	status := shared.StringField(statusMap, "status")
	response := shared.MapField(statusMap, "response")
	result := g.Map{}
	if shared.IsIn(status, "ack_success", "executing") {
		result = sanitizeCommandRealtimeMap(shared.MapField(response, "result"))
	}
	data := g.Map{
		"action":        action,
		"command_id":    commandID,
		"device_id":     deviceID,
		"command":       shared.StringField(statusMap, "command"),
		"status":        status,
		"result":        result,
		"error_code":    shared.StringField(statusMap, "error_code"),
		"error_message": shared.StringField(statusMap, "error_message"),
		"result_ready":  g.NewVar(statusMap["result_ready"]).Bool(),
		"sync_path":     "/api/mojing/devices/" + deviceID + "/commands/" + commandID,
	}
	if message := shared.StringField(response, "message"); message != "" {
		data["message"] = sanitizeCommandRealtimeValue(message)
	}
	if photoURL := shared.StringField(statusMap, "photo_url"); photoURL != "" && g.NewVar(statusMap["result_ready"]).Bool() {
		data["photo_url"] = sanitizeCommandRealtimeValue(photoURL)
	}
	if updatedAt := shared.StringField(statusMap, "updated_at"); updatedAt != "" {
		data["updated_at"] = updatedAt
	}
	return data
}

func sanitizeCommandRealtimeMap(values g.Map) g.Map {
	clean := g.Map{}
	for key, value := range values {
		normalized := strings.ToLower(strings.TrimSpace(key))
		if strings.Contains(normalized, "secret") || strings.Contains(normalized, "token") || strings.Contains(normalized, "credential") || normalized == "authorization" {
			clean[key] = "[REDACTED]"
			continue
		}
		clean[key] = sanitizeCommandRealtimeValue(value)
	}
	return clean
}

func sanitizeCommandRealtimeValue(value interface{}) interface{} {
	switch typed := value.(type) {
	case map[string]interface{}:
		return sanitizeCommandRealtimeMap(g.Map(typed))
	case []interface{}:
		clean := make([]interface{}, len(typed))
		for i, item := range typed {
			clean[i] = sanitizeCommandRealtimeValue(item)
		}
		return clean
	case string:
		parsed, err := url.Parse(typed)
		if err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.RawQuery != "" {
			parsed.RawQuery = "redacted=1"
			return parsed.String()
		}
		return typed
	default:
		return value
	}
}

func validateCommand(command string, data g.Map) error {
	command = strings.TrimSpace(command)
	if command == "" {
		return shared.Fail(gcode.CodeInvalidParameter, "DEVICE_COMMAND_INVALID")
	}
	switch command {
	case "volume_up", "volume_down", "light_brightness_up", "light_brightness_down":
		return validateIntRange(data, "step", 1, 100)
	case "volume_set", "light_brightness_set":
		return validateIntRange(data, "percentage", 0, 100)
	case "capture_photo":
		if data == nil {
			return nil
		}
		if uploadURL := shared.StringField(data, "upload_url"); uploadURL != "" && !strings.HasPrefix(uploadURL, "http://") && !strings.HasPrefix(uploadURL, "https://") {
			return shared.Fail(gcode.CodeInvalidParameter, "DEVICE_COMMAND_PARAMS_INVALID")
		}
		if quality := shared.StringField(data, "quality"); quality != "" && !shared.IsIn(quality, "low", "medium", "high") {
			return shared.Fail(gcode.CodeInvalidParameter, "DEVICE_COMMAND_PARAMS_INVALID")
		}
	case "light_color_temp":
		mode := shared.StringField(data, "mode")
		_, hasPercentage := data["percentage"]
		if (mode != "") == hasPercentage {
			return shared.Fail(gcode.CodeInvalidParameter, "DEVICE_COMMAND_PARAMS_INVALID")
		}
		if mode != "" && !shared.IsIn(mode, "cool", "warm", "mixed") {
			return shared.Fail(gcode.CodeInvalidParameter, "DEVICE_COMMAND_PARAMS_INVALID")
		}
		if hasPercentage {
			return validateIntRange(data, "percentage", 0, 100)
		}
	case "light_preset_mode":
		if !shared.IsIn(shared.StringField(data, "mode"), "commute", "energetic", "dating", "streaming", "skincare", "banquet", "makeup_removal", "reading") {
			return shared.Fail(gcode.CodeInvalidParameter, "DEVICE_COMMAND_PARAMS_INVALID")
		}
	case "set_idle_timeout":
		return validateIntRange(data, "minutes", 1, 1440)
	case "firmware_update":
		if data == nil {
			return shared.Fail(gcode.CodeInvalidParameter, "DEVICE_COMMAND_PARAMS_INVALID")
		}
		if shared.StringField(data, "firmware_release_id") == "" ||
			shared.StringField(data, "version_name") == "" ||
			shared.StringField(data, "download_url") == "" ||
			shared.StringField(data, "file_md5") == "" {
			return shared.Fail(gcode.CodeInvalidParameter, "DEVICE_COMMAND_PARAMS_INVALID")
		}
		if _, ok := shared.NumericResult(data, "version_code"); !ok {
			return shared.Fail(gcode.CodeInvalidParameter, "DEVICE_COMMAND_PARAMS_INVALID")
		}
		if size, ok := shared.NumericResult(data, "file_size"); !ok || size <= 0 {
			return shared.Fail(gcode.CodeInvalidParameter, "DEVICE_COMMAND_PARAMS_INVALID")
		}
	case "leaveRoom":
		if strings.TrimSpace(shared.StringField(data, "room_id")) == "" {
			return shared.Fail(gcode.CodeInvalidParameter, "DEVICE_COMMAND_PARAMS_INVALID")
		}
		return nil
	case "user_unbind":
		if data != nil {
			for key := range data {
				if key != "reason" {
					return shared.Fail(gcode.CodeInvalidParameter, "DEVICE_COMMAND_PARAMS_INVALID")
				}
			}
		}
		return nil
	default:
		return shared.Fail(gcode.CodeInvalidParameter, "DEVICE_COMMAND_INVALID")
	}
	return nil
}

func validateIntRange(data g.Map, key string, min, max int) error {
	if data == nil {
		return shared.Fail(gcode.CodeInvalidParameter, "DEVICE_COMMAND_PARAMS_INVALID")
	}
	v, ok := shared.NumericResult(data, key)
	if !ok || v < min || v > max {
		return shared.Fail(gcode.CodeInvalidParameter, "DEVICE_COMMAND_PARAMS_INVALID")
	}
	return nil
}

func intPtrValue(value *int) interface{} {
	if value == nil {
		return nil
	}
	return *value
}

func nullablePositiveInt(value int) interface{} {
	if value > 0 {
		return value
	}
	return nil
}
