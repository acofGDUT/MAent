package device

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	mojingauth "hotgo/internal/logic/mojing/auth"
	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/model/mojingconfig"
	"hotgo/internal/service"
)

const defaultPairingSessionTTLSeconds = 30 * 60

func (s *sMojingDevice) CreatePairingSession(ctx context.Context, req g.Map, meta service.MojingRequestContext) (g.Map, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return nil, err
	}
	if req == nil {
		req = g.Map{}
	}
	operation := shared.FirstText(shared.StringField(req, "operation_type"), "initial")
	deviceID := shared.StringField(req, "device_id")
	if !shared.IsIn(operation, "initial", "reconfigure") || (operation == "initial" && deviceID != "") {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "PAIRING_OPERATION_INVALID")
	}
	deviceSN := ""
	if operation == "reconfigure" {
		if deviceID == "" {
			return nil, shared.Fail(gcode.CodeInvalidParameter, "DEVICE_ID_REQUIRED")
		}
		if err := s.ensureDeviceBound(ctx, auth.UserID, deviceID); err != nil {
			return nil, err
		}
		device, err := mojingdb.DB().GetOne(ctx, `select device_sn from backend.devices where id=$1 and deleted=false`, deviceID)
		if err != nil {
			return nil, err
		}
		deviceSN = device["device_sn"].String()
	}
	token := "pair_" + shared.RandomToken()
	sessionID := uuid.NewString()
	ttlSeconds := pairingSessionTTLSeconds(ctx)
	record, err := mojingdb.DB().GetOne(ctx, `
		insert into backend.device_pairing_sessions
		  (id, user_id, device_hint, pairing_token_hash, status, expires_at, trace_id, operation_type, device_id)
		values ($1,$2,$3,$4,'pending',now() + ($6 * interval '1 second'),$5,$7,nullif($8,'')::uuid)
		returning id::text as id, user_id::text as user_id, status, expires_at
	`, sessionID, auth.UserID, shared.NullText(shared.StringField(req, "device_hint")), shared.HashSecret(token), shared.NullText(shared.FirstText(shared.StringField(req, "trace_id"), meta.TraceID)), ttlSeconds, operation, deviceID)
	if err != nil {
		return nil, err
	}
	return g.Map{
		"pairing_session_id": record["id"].String(),
		"pairing_token":      token,
		"operation_type":     operation,
		"device_id":          deviceID,
		"device_sn":          deviceSN,
		"user_id":            record["user_id"].String(),
		"status":             record["status"].String(),
		"expires_at":         shared.ISOTime(record["expires_at"]),
	}, nil
}

func pairingSessionTTLSeconds(ctx context.Context) int {
	config, err := mojingconfig.Load(ctx)
	if err != nil || config.DeviceRegistration.PairingSessionTTLSeconds <= 0 {
		return defaultPairingSessionTTLSeconds
	}
	return config.DeviceRegistration.PairingSessionTTLSeconds
}

func (s *sMojingDevice) PairingSessionStatus(ctx context.Context, pairingSessionID string, meta service.MojingRequestContext) (g.Map, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return nil, err
	}
	if err := s.expirePairingSessionIfNeeded(ctx, pairingSessionID, auth.UserID); err != nil {
		return nil, err
	}
	record, err := mojingdb.DB().GetOne(ctx, `
		select id::text as id, user_id::text as user_id, device_id::text as device_id, operation_type, status, expires_at,
		       started_at, wifi_sent_at, device_registered_at, mqtt_online_at, activated_at, bound_at,
		       completed_at, cancelled_at, failed_at, last_error_code, last_error_message
		from backend.device_pairing_sessions
		where id = $1 and user_id = $2 and deleted = false
	`, pairingSessionID, auth.UserID)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotFound, "PAIRING_SESSION_NOT_FOUND")
	}
	if record["operation_type"].String() == "reconfigure" {
		if err := s.ensureDeviceBound(ctx, auth.UserID, record["device_id"].String()); err != nil {
			return nil, err
		}
	}
	return pairingStatusMap(record), nil
}

func (s *sMojingDevice) expirePairingSessionIfNeeded(ctx context.Context, pairingSessionID, userID string) error {
	_, err := mojingdb.DB().Exec(ctx, `
		update backend.device_pairing_sessions
		set status = 'timeout', updated_at = now()
		where id = $1 and user_id = $2 and expires_at <= now()
		  and status not in ('success','timeout','cancelled','failed')
		  and deleted = false
	`, pairingSessionID, userID)
	return err
}

func (s *sMojingDevice) ConfirmPairingWiFiSent(ctx context.Context, pairingSessionID string, req g.Map, meta service.MojingRequestContext) (g.Map, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return nil, err
	}
	record, err := mojingdb.DB().GetOne(ctx, `
		update backend.device_pairing_sessions
		set wifi_sent_at = coalesce(wifi_sent_at, now()),
		    status = case when status = 'pending' then 'wifi_sent' else status end,
		    updated_at = now()
		where id = $1 and user_id = $2 and expires_at > now()
		  -- The board can register and activate immediately after replying to
		  -- set_wifi. The phone's wifi-sent acknowledgement is therefore
		  -- allowed to arrive after those progress updates; it is still the
		  -- same authenticated pairing session. Only sessions that were
		  -- explicitly terminated must reject it.
		  and status not in ('timeout','cancelled','failed')
		  and deleted = false
		returning id::text as id, user_id::text as user_id, device_id::text as device_id, operation_type, status, expires_at,
		       started_at, wifi_sent_at, device_registered_at, mqtt_online_at, activated_at, bound_at,
		       completed_at, cancelled_at, failed_at, last_error_code, last_error_message
	`, pairingSessionID, auth.UserID)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotFound, "PAIRING_SESSION_NOT_FOUND")
	}
	if record["operation_type"].String() == "reconfigure" {
		if err := s.ensureDeviceBound(ctx, auth.UserID, record["device_id"].String()); err != nil {
			return nil, err
		}
	}
	return pairingStatusMap(record), nil
}

func (s *sMojingDevice) CancelPairingSession(ctx context.Context, pairingSessionID string, meta service.MojingRequestContext) (g.Map, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return nil, err
	}
	record, err := mojingdb.DB().GetOne(ctx, `
		update backend.device_pairing_sessions
		set status = 'cancelled',
		    cancelled_at = coalesce(cancelled_at, now()),
		    updated_at = now()
		where id = $1 and user_id = $2
		  and status not in ('success','timeout','cancelled','failed')
		  and deleted = false
		returning id::text as id, user_id::text as user_id, device_id::text as device_id, operation_type, status, expires_at,
		       started_at, wifi_sent_at, device_registered_at, mqtt_online_at, activated_at, bound_at,
		       completed_at, cancelled_at, failed_at, last_error_code, last_error_message
	`, pairingSessionID, auth.UserID)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotFound, "PAIRING_SESSION_NOT_FOUND")
	}
	if record["operation_type"].String() == "reconfigure" {
		if err := s.ensureDeviceBound(ctx, auth.UserID, record["device_id"].String()); err != nil {
			return nil, err
		}
	}
	return pairingStatusMap(record), nil
}

func (s *sMojingDevice) validatePairingTokenForRegistration(ctx context.Context, pairingToken, pairingSessionID string) error {
	record, err := mojingdb.DB().GetOne(ctx, `
		select id::text as id, status, device_id::text as device_id, expires_at < now() as expired
		from backend.device_pairing_sessions
		where pairing_token_hash = $1
		  and ($2 = '' or id = nullif($2, '')::uuid)
		  and deleted = false
	`, shared.HashSecret(pairingToken), pairingSessionID)
	if err != nil {
		return err
	}
	if record.IsEmpty() {
		return shared.Fail(gcode.CodeInvalidParameter, "PAIRING_TOKEN_INVALID")
	}
	if record["expired"].Bool() {
		_, _ = mojingdb.DB().Exec(ctx, `
			update backend.device_pairing_sessions
			set status = 'timeout', updated_at = now()
			where id = $1 and status not in ('success','cancelled','failed')
		`, record["id"].String())
		return shared.Fail(gcode.CodeInvalidParameter, "PAIRING_SESSION_EXPIRED")
	}
	if record["device_id"].String() != "" || !shared.IsIn(record["status"].String(), "pending", "wifi_sent") {
		return shared.Fail(gcode.CodeInvalidParameter, "PAIRING_TOKEN_USED")
	}
	return nil
}

func (s *sMojingDevice) markPairingDeviceRegistered(ctx context.Context, pairingToken, pairingSessionID, deviceID string) error {
	record, err := mojingdb.DB().GetOne(ctx, `
		update backend.device_pairing_sessions
		set device_id = $3,
		    status = 'device_registered',
		    device_registered_at = coalesce(device_registered_at, now()),
		    updated_at = now()
		where pairing_token_hash = $1
		  and ($2 = '' or id = nullif($2, '')::uuid)
		  and expires_at > now()
		  and device_id is null
		  and status in ('pending','wifi_sent')
		  and deleted = false
		returning id::text as id
	`, shared.HashSecret(pairingToken), pairingSessionID, deviceID)
	if err != nil {
		return err
	}
	if record.IsEmpty() {
		return shared.Fail(gcode.CodeInvalidParameter, "PAIRING_TOKEN_USED")
	}
	return nil
}

func (s *sMojingDevice) markPairingMQTTOnline(ctx context.Context, deviceID string) error {
	if _, err := mojingdb.DB().Exec(ctx, `
		update backend.device_pairing_sessions
		set mqtt_online_at = case when operation_type='reconfigure' then now() else coalesce(mqtt_online_at, now()) end, updated_at = now()
		where device_id = $1
		  and expires_at > now()
		  and status not in ('success','timeout','cancelled','failed')
		  and deleted = false
	`, deviceID); err != nil {
		return err
	}
	return s.refreshPairingProgress(ctx, deviceID)
}

func (s *sMojingDevice) markPairingActivated(ctx context.Context, deviceID string) error {
	if _, err := mojingdb.DB().Exec(ctx, `
		update backend.device_pairing_sessions
		set activated_at = coalesce(activated_at, now()), updated_at = now()
		where device_id = $1
		  and expires_at > now()
		  and status not in ('success','timeout','cancelled','failed')
		  and deleted = false
	`, deviceID); err != nil {
		return err
	}
	return s.refreshPairingProgress(ctx, deviceID)
}

func (s *sMojingDevice) markPairingBound(ctx context.Context, deviceID, userID string) error {
	if _, err := mojingdb.DB().Exec(ctx, `
		update backend.device_pairing_sessions
		set bound_at = coalesce(bound_at, now()), updated_at = now()
		where device_id = $1
		  and user_id = $2
		  and expires_at > now()
		  and status not in ('success','timeout','cancelled','failed')
		  and deleted = false
	`, deviceID, userID); err != nil {
		return err
	}
	return s.refreshPairingProgress(ctx, deviceID)
}

func (s *sMojingDevice) refreshPairingProgress(ctx context.Context, deviceID string) error {
	_, err := mojingdb.DB().Exec(ctx, `
		update backend.device_pairing_sessions
		set completed_at = case
		      when (operation_type = 'reconfigure' and wifi_sent_at is not null and mqtt_online_at >= wifi_sent_at) or (operation_type = 'initial' and device_registered_at is not null and mqtt_online_at is not null and activated_at is not null and bound_at is not null)
		      then coalesce(completed_at, now())
		      else completed_at
		    end,
		    status = case
		      when (operation_type = 'reconfigure' and wifi_sent_at is not null and mqtt_online_at >= wifi_sent_at) or (operation_type = 'initial' and device_registered_at is not null and mqtt_online_at is not null and activated_at is not null and bound_at is not null) then 'success'
		      when operation_type = 'reconfigure' then case when wifi_sent_at is not null then 'wifi_sent' else 'pending' end
		      when bound_at is not null then 'bound'
		      when activated_at is not null then 'activated'
		      when mqtt_online_at is not null then 'mqtt_online'
		      when device_registered_at is not null then 'device_registered'
		      when wifi_sent_at is not null then 'wifi_sent'
		      else status
		    end,
		    updated_at = now()
		where device_id = $1
          and (operation_type = 'initial' or exists (select 1 from backend.user_device_bindings b where b.device_id = device_pairing_sessions.device_id and b.user_id = device_pairing_sessions.user_id and b.status='active' and b.deleted=false))
		  and expires_at > now()
		  and status not in ('success','timeout','cancelled','failed')
		  and deleted = false
	`, deviceID)
	return err
}

func pairingStatusMap(record gdb.Record) g.Map {
	return g.Map{
		"pairing_session_id":   record["id"].String(),
		"operation_type":       record["operation_type"].String(),
		"user_id":              record["user_id"].String(),
		"device_id":            record["device_id"].String(),
		"status":               record["status"].String(),
		"expires_at":           shared.ISOTime(record["expires_at"]),
		"started_at":           shared.ISOTime(record["started_at"]),
		"wifi_sent_at":         shared.ISOTime(record["wifi_sent_at"]),
		"device_registered_at": shared.ISOTime(record["device_registered_at"]),
		"mqtt_online_at":       shared.ISOTime(record["mqtt_online_at"]),
		"activated_at":         shared.ISOTime(record["activated_at"]),
		"bound_at":             shared.ISOTime(record["bound_at"]),
		"completed_at":         shared.ISOTime(record["completed_at"]),
		"cancelled_at":         shared.ISOTime(record["cancelled_at"]),
		"failed_at":            shared.ISOTime(record["failed_at"]),
		"last_error_code":      record["last_error_code"].String(),
		"last_error_message":   record["last_error_message"].String(),
	}
}
