package device

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/service"
)

func (s *sMojingDevice) IssueDeviceToken(ctx context.Context, deviceID string) (g.Map, error) {
	record, err := mojingdb.DB().GetOne(ctx, `
		select id::text as id, device_code
		from backend.devices
		where id = $1 and deleted = false
	`, deviceID)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotFound, "DEVICE_NOT_FOUND")
	}
	token := "dev_" + shared.RandomToken()
	tokenID := uuid.NewString()
	_, err = mojingdb.DB().Exec(ctx, `
		insert into backend.device_tokens
		  (id, device_id, token_hash, token_scope)
		values ($1,$2,$3,'hardware_api')
	`, tokenID, deviceID, shared.HashSecret(token))
	if err != nil {
		return nil, err
	}
	return g.Map{
		"device_id":    deviceID,
		"device_code":  record["device_code"].String(),
		"device_token": token,
		"token_type":   "Bearer",
	}, nil
}

func (s *sMojingDevice) AuthenticateDevice(ctx context.Context, req g.Map, meta service.MojingRequestContext) (*service.MojingDeviceAuthContext, error) {
	token := deviceBearerToken(meta.Authorization)
	if token == "" {
		return nil, shared.Fail(gcode.CodeNotAuthorized, "DEVICE_TOKEN_REQUIRED")
	}
	record, err := mojingdb.DB().GetOne(ctx, `
		select t.id::text as token_id,
		       d.id::text as device_id,
		       d.device_code,
		       d.lifecycle_status,
		       t.revoked_at is not null as revoked
		from backend.device_tokens t
		join backend.devices d on d.id = t.device_id and d.deleted = false
		where t.token_hash = $1 and t.deleted = false
		order by t.created_at desc
		limit 1
	`, shared.HashSecret(token))
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() || record["revoked"].Bool() {
		return nil, shared.Fail(gcode.CodeNotAuthorized, "DEVICE_TOKEN_INVALID")
	}
	switch record["lifecycle_status"].String() {
	case "disabled":
		return nil, shared.Fail(gcode.CodeNotAuthorized, "DEVICE_DISABLED")
	case "retired":
		return nil, shared.Fail(gcode.CodeNotAuthorized, "DEVICE_RETIRED")
	}
	deviceID := record["device_id"].String()
	deviceCode := record["device_code"].String()
	if bodyDeviceID := shared.StringField(req, "device_id"); bodyDeviceID != "" && bodyDeviceID != deviceID {
		return nil, shared.Fail(gcode.CodeNotAuthorized, "DEVICE_AUTH_DEVICE_MISMATCH")
	}
	if bodyDeviceCode := shared.StringField(req, "device_code"); bodyDeviceCode != "" && bodyDeviceCode != deviceCode {
		return nil, shared.Fail(gcode.CodeNotAuthorized, "DEVICE_AUTH_DEVICE_MISMATCH")
	}
	_, _ = mojingdb.DB().Exec(ctx, `
		update backend.device_tokens
		set last_used_at = now(), updated_at = now()
		where id = $1
	`, record["token_id"].String())
	return &service.MojingDeviceAuthContext{
		TokenID:    record["token_id"].String(),
		DeviceID:   deviceID,
		DeviceCode: deviceCode,
	}, nil
}

func deviceBearerToken(authorization string) string {
	header := strings.TrimSpace(authorization)
	if header == "" {
		return ""
	}
	token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	if token == header {
		return ""
	}
	return token
}
