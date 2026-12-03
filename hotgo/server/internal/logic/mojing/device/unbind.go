package device

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	mojingauth "hotgo/internal/logic/mojing/auth"
	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	mojingrealtime "hotgo/internal/logic/mojinginfra/realtime"
	"hotgo/internal/service"
)

var deviceUnbindTimeout = 15 * time.Second

type unbindTarget struct {
	BindingID    string
	UserID       string
	DeviceCode   string
	MQTTProvider string
	MQTTKey      string
}

func (s *sMojingDevice) UnbindDevice(ctx context.Context, deviceID string, meta service.MojingRequestContext) (g.Map, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return nil, err
	}
	return s.unbindDevice(ctx, deviceID, auth.UserID, "user_request", meta.TraceID)
}

func (s *sMojingDevice) ForceUnbindDevice(ctx context.Context, deviceID, reason, traceID string) (g.Map, error) {
	return s.unbindDevice(ctx, deviceID, "", shared.FirstText(reason, "admin_operation"), traceID)
}

func (s *sMojingDevice) ResetDeviceToUnpaired(ctx context.Context, deviceSN, reason, traceID string) (g.Map, error) {
	return s.resetDeviceToUnpaired(ctx, deviceSN, reason, traceID, false)
}

func (s *sMojingDevice) ResetDeviceToUnpairedAndClearPublicKey(ctx context.Context, deviceSN, reason, traceID string) (g.Map, error) {
	return s.resetDeviceToUnpaired(ctx, deviceSN, reason, traceID, true)
}

func (s *sMojingDevice) resetDeviceToUnpaired(ctx context.Context, deviceSN, reason, traceID string, clearPublicKey bool) (g.Map, error) {
	sn := strings.ToUpper(strings.TrimSpace(deviceSN))
	if sn == "" {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "DEVICE_SN_REQUIRED")
	}
	reason = shared.FirstText(reason, "new_board_reset")
	traceID = shared.FirstText(traceID, "new-board-reset")
	devices, err := mojingdb.DB().GetAll(ctx, `
		select id::text as device_id, device_code, lifecycle_status,
		       coalesce(hardware_public_key,'') <> '' as has_public_key
		from backend.devices
		where device_sn = $1 and deleted = false
		order by created_at asc
	`, sn)
	if err != nil {
		return nil, err
	}
	if len(devices) == 0 {
		return g.Map{
			"device_sn": sn, "cloud_device": "absent", "uuid_preserved": false,
			"bound": false, "hardware_cleanup_status": "external_board_script",
			"mqtt_provider_revoked": false, "baidu_keys_revoked": 0,
			"pairing_sessions_cancelled": 0, "device_tokens_revoked": 0,
			"mqtt_credentials_revoked": 0,
		}, nil
	}
	if len(devices) != 1 {
		return nil, shared.Fail(gcode.CodeBusinessValidationFailed, "DEVICE_IDENTITY_AMBIGUOUS")
	}
	deviceID := devices[0]["device_id"].String()
	deviceCode := devices[0]["device_code"].String()
	hasPublicKey := devices[0]["has_public_key"].Bool()
	lifecycleStatus := devices[0]["lifecycle_status"].String()

	release, err := acquireDeviceUnbindLock(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	defer release()

	keyRows, err := mojingdb.DB().GetAll(ctx, `
		select distinct mqtt_device_key
		from backend.device_mqtt_credentials
		where device_id = $1 and deleted = false and coalesce(mqtt_device_key,'') <> ''
	`, deviceID)
	if err != nil {
		return nil, err
	}
	mqttKeys := make([]string, 0, len(keyRows))
	for _, row := range keyRows {
		mqttKeys = append(mqttKeys, row["mqtt_device_key"].String())
	}
	providerRevoked := len(mqttKeys) == 0
	if len(mqttKeys) > 0 {
		revoker := baiduDeviceRevoker()
		if revoker == nil {
			return nil, shared.Fail(gcode.CodeBusinessValidationFailed, "BAIDU_IOT_REVOKER_NOT_CONFIGURED")
		}
		for _, mqttKey := range mqttKeys {
			if err := revoker.RevokeDevice(ctx, BaiduRevokeInput{
				DeviceID: deviceID, DeviceCode: deviceCode, MQTTDeviceKey: mqttKey, TraceID: traceID,
			}); err != nil {
				g.Log().Warningf(ctx, "revoke Baidu IoT device during new-board reset failed: device_id=%s mqtt_device_key=%s err=%v", deviceID, mqttKey, err)
				return nil, shared.Fail(gcode.CodeBusinessValidationFailed, "BAIDU_IOT_REVOKE_FAILED")
			}
		}
		providerRevoked = true
	}

	rtcSummary := g.Map{"device_id": deviceID, "total": 0, "closed_count": 0, "failed_count": 0}
	if rtcService := service.MojingRTCOptional(); rtcService != nil {
		closed, closeErr := rtcService.CloseDeviceRooms(ctx, deviceID, "new_board_reset", traceID)
		if closeErr != nil {
			g.Log().Warningf(ctx, "close RTC rooms during new-board reset failed, cloud revocation continues: device_id=%s err=%v", deviceID, closeErr)
			rtcSummary["error"] = "RTC_CLOSE_FAILED"
		} else if closed != nil {
			rtcSummary = closed
		}
	}

	ownerRows, err := mojingdb.DB().GetAll(ctx, `
		select id::text as binding_id, user_id::text as user_id
		from backend.user_device_bindings
		where device_id = $1 and status = 'active' and deleted = false
	`, deviceID)
	if err != nil {
		return nil, err
	}
	ownerIDs := make([]string, 0, len(ownerRows))
	for _, row := range ownerRows {
		ownerIDs = append(ownerIDs, row["user_id"].String())
	}

	var tokensRevoked int64
	var mqttCredentialsRevoked int64
	var pairingCancelled int64
	var bindingsUnbound int64
	err = mojingdb.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if clearPublicKey {
			if _, err := tx.Exec(`
				update backend.devices
				set hardware_public_key = null, updated_at = now()
				where id = $1 and deleted = false
			`, deviceID); err != nil {
				return err
			}
		}
		bindingResult, err := tx.Exec(`
			update backend.user_device_bindings
			set status='unbound', unbound_at=now(), unbind_reason=$2, is_primary=false, updated_at=now()
			where device_id=$1 and status='active' and deleted=false
		`, deviceID, reason)
		if err != nil {
			return err
		}
		bindingsUnbound, _ = bindingResult.RowsAffected()
		tokenResult, err := tx.Exec(`
			update backend.device_tokens
			set revoked_at=coalesce(revoked_at,now()), updated_at=now()
			where device_id=$1 and revoked_at is null and deleted=false
		`, deviceID)
		if err != nil {
			return err
		}
		tokensRevoked, _ = tokenResult.RowsAffected()
		mqttResult, err := tx.Exec(`
			update backend.device_mqtt_credentials
			set credential_status='revoked', revoked_at=coalesce(revoked_at,now()), updated_at=now()
			where device_id=$1 and credential_status='active' and deleted=false
		`, deviceID)
		if err != nil {
			return err
		}
		mqttCredentialsRevoked, _ = mqttResult.RowsAffected()
		if _, err := tx.Exec(`
			update backend.device_state_current
			set online_state='offline', mqtt_state='disconnected', updated_at=now()
			where device_id=$1 and deleted=false
		`, deviceID); err != nil {
			return err
		}
		pairingResult, err := tx.Exec(`
			update backend.device_pairing_sessions
			set status='cancelled', cancelled_at=coalesce(cancelled_at, now()), updated_at=now()
			where device_id=$1 and deleted=false
			  and status not in ('success','timeout','cancelled','failed')
		`, deviceID)
		if err != nil {
			return err
		}
		pairingCancelled, _ = pairingResult.RowsAffected()
		_, err = tx.Exec(`
			update backend.device_commands
			set status='timeout', error_code='DEVICE_UNBOUND', error_message='device was reset to unpaired', acked_at=now(), updated_at=now()
			where device_id=$1 and deleted=false
			  and status in ('created','accepted','published','sent','executing')
		`, deviceID)
		return err
	})
	if err != nil {
		return nil, err
	}
	for _, ownerID := range ownerIDs {
		if err := s.refreshUserDeviceSummary(ctx, ownerID); err != nil {
			return nil, err
		}
		mojingrealtime.Publish(ctx, ownerID, "devices", "device.binding_changed", "device", deviceID, traceID, g.Map{
			"action": "unbound", "device_id": deviceID, "sync_path": "/api/mojing/devices/my",
		})
	}

	licenseStatus, err := mojingdb.DB().GetValue(ctx, `
		select coalesce(license_status,'') from backend.device_licenses
		where device_id=$1 and deleted=false
		order by updated_at desc
		limit 1
	`, deviceID)
	if err != nil {
		return nil, err
	}
	publicKeyAfter, err := mojingdb.DB().GetValue(ctx, `
		select coalesce(hardware_public_key,'') <> '' from backend.devices where id=$1 and deleted=false
	`, deviceID)
	if err != nil {
		return nil, err
	}
	return g.Map{
		"device_sn": sn, "device_id": deviceID, "cloud_device": "present",
		"uuid_preserved": true, "public_key_preserved": hasPublicKey && publicKeyAfter.Bool(),
		"lifecycle_status": lifecycleStatus, "license_status": licenseStatus.String(),
		"bound": false, "bindings_unbound": bindingsUnbound,
		"hardware_cleanup_status": "external_board_script",
		"device_tokens_revoked":   tokensRevoked, "mqtt_credentials_revoked": mqttCredentialsRevoked,
		"mqtt_provider_revoked": providerRevoked, "baidu_keys_revoked": len(mqttKeys),
		"pairing_sessions_cancelled": pairingCancelled, "rtc": rtcSummary,
	}, nil
}

func (s *sMojingDevice) unbindDevice(ctx context.Context, deviceID, requiredUserID, reason, traceID string) (g.Map, error) {
	release, err := acquireDeviceUnbindLock(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	defer release()

	target, err := loadUnbindTarget(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	if target == nil || requiredUserID != "" && target.UserID != requiredUserID {
		return nil, shared.Fail(gcode.CodeNotAuthorized, "DEVICE_NOT_BOUND")
	}

	commandID := "unbind:" + target.BindingID
	commandStatus := "not_sent"
	if target.MQTTKey != "" {
		_, commandErr := s.createCommand(ctx, commandID, deviceID, target.UserID, "system", "user_unbind", g.Map{
			"reason": shared.FirstText(reason, "user_unbind"),
		}, traceID, true)
		if commandErr != nil {
			g.Log().Warningf(ctx, "publish device unbind command failed, cloud revocation continues: device_id=%s command_id=%s err=%v", deviceID, commandID, commandErr)
		}
		commandStatus = s.waitUnbindCommand(ctx, deviceID, commandID)
	}

	rtcSummary := g.Map{"device_id": deviceID, "total": 0, "closed_count": 0, "failed_count": 0}
	if rtcService := service.MojingRTCOptional(); rtcService != nil {
		closed, closeErr := rtcService.CloseDeviceRooms(ctx, deviceID, "device_unbound", traceID)
		if closeErr != nil {
			g.Log().Warningf(ctx, "close RTC rooms during device unbind failed, cloud revocation continues: device_id=%s err=%v", deviceID, closeErr)
			rtcSummary["error"] = "RTC_CLOSE_FAILED"
		} else if closed != nil {
			rtcSummary = closed
		}
	}

	providerRevoked := target.MQTTKey == ""
	if target.MQTTKey != "" {
		revoker := baiduDeviceRevoker()
		if revoker == nil {
			return nil, shared.Fail(gcode.CodeBusinessValidationFailed, "BAIDU_IOT_REVOKER_NOT_CONFIGURED")
		}
		if err := revoker.RevokeDevice(ctx, BaiduRevokeInput{
			DeviceID: deviceID, DeviceCode: target.DeviceCode, MQTTDeviceKey: target.MQTTKey, TraceID: traceID,
		}); err != nil {
			g.Log().Warningf(ctx, "revoke Baidu IoT device during unbind failed: device_id=%s mqtt_device_key=%s err=%v", deviceID, target.MQTTKey, err)
			return nil, shared.Fail(gcode.CodeBusinessValidationFailed, "BAIDU_IOT_REVOKE_FAILED")
		}
		providerRevoked = true
	}

	var tokensRevoked int64
	var mqttCredentialsRevoked int64
	err = mojingdb.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		bindingResult, err := tx.Exec(`
			update backend.user_device_bindings
			set status='unbound', unbound_at=now(), unbind_reason=$3, is_primary=false, updated_at=now()
			where id=$1 and device_id=$2 and status='active' and deleted=false
		`, target.BindingID, deviceID, shared.FirstText(reason, "user_request"))
		if err != nil {
			return err
		}
		if affected, _ := bindingResult.RowsAffected(); affected != 1 {
			return shared.Fail(gcode.CodeNotAuthorized, "DEVICE_NOT_BOUND")
		}
		tokenResult, err := tx.Exec(`
			update backend.device_tokens
			set revoked_at=coalesce(revoked_at,now()), updated_at=now()
			where device_id=$1 and revoked_at is null and deleted=false
		`, deviceID)
		if err != nil {
			return err
		}
		tokensRevoked, _ = tokenResult.RowsAffected()
		mqttResult, err := tx.Exec(`
			update backend.device_mqtt_credentials
			set credential_status='revoked', revoked_at=coalesce(revoked_at,now()), updated_at=now()
			where device_id=$1 and credential_status='active' and deleted=false
		`, deviceID)
		if err != nil {
			return err
		}
		mqttCredentialsRevoked, _ = mqttResult.RowsAffected()
		if _, err := tx.Exec(`
			update backend.device_state_current
			set online_state='offline', mqtt_state='disconnected', updated_at=now()
			where device_id=$1 and deleted=false
		`, deviceID); err != nil {
			return err
		}
		_, err = tx.Exec(`
			update backend.device_commands
			set status='timeout', error_code='DEVICE_UNBOUND', error_message='device was unbound', acked_at=now(), updated_at=now()
			where device_id=$1 and command_id<>$2 and deleted=false
			  and status in ('created','accepted','published','sent','executing')
		`, deviceID, commandID)
		if err != nil {
			return err
		}
		storedCleanup, _ := hardwareCleanupStatuses(commandStatus)
		_, err = tx.Exec(`
			update backend.devices
			set hardware_cleanup_status=$2, last_unbind_command_id=$3, updated_at=now()
			where id=$1 and deleted=false
		`, deviceID, storedCleanup, shared.NullText(commandID))
		return err
	})
	if err != nil {
		return nil, err
	}
	if err := s.refreshUserDeviceSummary(ctx, target.UserID); err != nil {
		return nil, err
	}
	mojingrealtime.Publish(ctx, target.UserID, "devices", "device.binding_changed", "device", deviceID, traceID, g.Map{
		"action": "unbound", "device_id": deviceID, "sync_path": "/api/mojing/devices/my",
	})
	_, apiCleanup := hardwareCleanupStatuses(commandStatus)
	return g.Map{
		"device_id": deviceID, "bound": false,
		"unbind_command_id": commandID, "hardware_cleanup_status": apiCleanup,
		"device_tokens_revoked": tokensRevoked, "mqtt_credentials_revoked": mqttCredentialsRevoked,
		"mqtt_provider_revoked": providerRevoked, "rtc": rtcSummary,
	}, nil
}

func acquireDeviceUnbindLock(ctx context.Context, deviceID string) (func(), error) {
	db, err := mojingdb.DB().Master()
	if err != nil {
		return nil, err
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := conn.ExecContext(ctx, `select pg_advisory_lock(hashtextextended($1,0))`, "device-unbind:"+deviceID); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return func() {
		unlockCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_, _ = conn.ExecContext(unlockCtx, `select pg_advisory_unlock(hashtextextended($1,0))`, "device-unbind:"+deviceID)
		_ = conn.Close()
	}, nil
}

func loadUnbindTarget(ctx context.Context, deviceID string) (*unbindTarget, error) {
	record, err := mojingdb.DB().GetOne(ctx, `
		select b.id::text as binding_id, b.user_id::text as user_id, d.device_code,
		       coalesce(c.provider,'') as mqtt_provider, coalesce(c.mqtt_device_key,'') as mqtt_device_key
		from backend.devices d
		join backend.user_device_bindings b on b.device_id=d.id and b.status='active' and b.deleted=false
		left join backend.device_mqtt_credentials c on c.device_id=d.id and c.credential_status='active' and c.deleted=false
		where d.id=$1 and d.deleted=false
		order by c.assigned_at desc nulls last
		limit 1
	`, deviceID)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, nil
	}
	return &unbindTarget{
		BindingID: record["binding_id"].String(), UserID: record["user_id"].String(), DeviceCode: record["device_code"].String(),
		MQTTProvider: record["mqtt_provider"].String(), MQTTKey: record["mqtt_device_key"].String(),
	}, nil
}

func (s *sMojingDevice) waitUnbindCommand(ctx context.Context, deviceID, commandID string) string {
	deadline := time.Now().Add(deviceUnbindTimeout)
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		status, err := s.commandStatus(ctx, deviceID, commandID)
		if err == nil {
			value := shared.StringField(status, "status")
			if shared.IsIn(value, "ack_success", "ack_failed", "timeout", "publish_failed") {
				return value
			}
		}
		if !time.Now().Before(deadline) {
			_, _ = mojingdb.DB().Exec(ctx, `
				update backend.device_commands
				set status='timeout', error_code='DEVICE_COMMAND_TIMEOUT', error_message='command timed out', acked_at=now(), updated_at=now()
				where command_id=$1 and device_id=$2 and deleted=false
				  and status in ('created','accepted','published','sent','executing')
			`, commandID, deviceID)
			return "timeout"
		}
		select {
		case <-ctx.Done():
			return "interrupted"
		case <-ticker.C:
		}
	}
}

func hardwareCleanupStatuses(commandStatus string) (stored, api string) {
	if commandStatus == "ack_success" {
		return "completed", "ack_success"
	}
	return "pending", "pending"
}

func (s *sMojingDevice) markHardwareCleanupCompleted(ctx context.Context, deviceID string) error {
	_, err := mojingdb.DB().Exec(ctx, `
		update backend.devices
		set hardware_cleanup_status='completed', updated_at=now()
		where id=$1 and deleted=false and hardware_cleanup_status='pending'
	`, deviceID)
	return err
}

func (s *sMojingDevice) maybeResendPendingUserUnbind(ctx context.Context, deviceID, mqttKey, online, mqttState string) {
	if online != "online" || mqttState != "connected" {
		return
	}
	row, err := mojingdb.DB().GetOne(ctx, `
		select coalesce(hardware_cleanup_status,'idle') as hardware_cleanup_status
		from backend.devices
		where id=$1 and deleted=false
	`, deviceID)
	if err != nil || row.IsEmpty() || row["hardware_cleanup_status"].String() != "pending" {
		return
	}
	if owner, _ := s.activeBindingOwner(ctx, deviceID); owner != "" {
		return
	}
	if mqttKey != "" {
		cred, credErr := mojingdb.DB().GetOne(ctx, `
			select credential_status
			from backend.device_mqtt_credentials
			where device_id=$1 and mqtt_device_key=$2 and deleted=false
			order by assigned_at desc nulls last
			limit 1
		`, deviceID, mqttKey)
		if credErr == nil && !cred.IsEmpty() && cred["credential_status"].String() == "active" {
			if completeErr := s.markHardwareCleanupCompleted(ctx, deviceID); completeErr != nil {
				g.Log().Warningf(ctx, "mark hardware cleanup completed after re-register failed: device_id=%s err=%v", deviceID, completeErr)
			}
			return
		}
	}
	waiting, waitErr := mojingdb.DB().GetValue(ctx, `
		select count(*)
		from backend.device_commands
		where device_id=$1 and command_name='user_unbind' and deleted=false
		  and status in ('created','accepted','published','sent','executing')
	`, deviceID)
	if waitErr != nil || waiting.Int() > 0 {
		return
	}
	ownerID := ""
	if lastOwner, ownerErr := mojingdb.DB().GetValue(ctx, `
		select user_id::text
		from backend.user_device_bindings
		where device_id=$1 and deleted=false
		order by unbound_at desc nulls last, created_at desc
		limit 1
	`, deviceID); ownerErr == nil {
		ownerID = lastOwner.String()
	}
	commandID := fmt.Sprintf("unbind-retry:%s", uuid.NewString())
	rec, commandErr := s.createCommand(ctx, commandID, deviceID, ownerID, "system", "user_unbind", g.Map{
		"reason": "pending_hardware_cleanup",
	}, "", true)
	if commandErr != nil {
		g.Log().Warningf(ctx, "resend pending user_unbind failed: device_id=%s err=%v", deviceID, commandErr)
		return
	}
	if rec != nil {
		_, _ = mojingdb.DB().Exec(ctx, `
			update backend.devices
			set last_unbind_command_id=$2, updated_at=now()
			where id=$1 and deleted=false and hardware_cleanup_status='pending'
		`, deviceID, rec.CommandID)
	}
}
