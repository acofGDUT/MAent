package license

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/service"
)

type sMojingLicense struct{}

func init() {
	service.RegisterMojingLicense(New())
}

func New() service.IMojingLicense {
	return &sMojingLicense{}
}

func (s *sMojingLicense) BindLicense(ctx context.Context, deviceID string, req g.Map) (g.Map, error) {
	provider := shared.FirstText(shared.StringField(req, "license_provider"), shared.StringField(req, "provider"))
	if provider == "" {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "DEVICE_LICENSE_PROVIDER_REQUIRED")
	}
	if err := ensureDeviceExists(ctx, deviceID); err != nil {
		return nil, err
	}
	record, err := mojingdb.DB().GetOne(ctx, `
		select id::text as id
		from backend.device_licenses
		where device_id = $1 and license_provider = $2 and deleted = false
	`, deviceID, provider)
	if err != nil {
		return nil, err
	}
	db, err := mojingdb.DB().Master()
	if err != nil {
		return nil, err
	}
	providerDeviceID := shared.StringField(req, "provider_device_id")
	providerDeviceHash := ""
	if providerDeviceID != "" {
		providerDeviceHash = shared.HashSecret(providerDeviceID)
	}
	credentialMediaAssetID := shared.StringField(req, "credential_media_asset_id")
	if record.IsEmpty() {
		_, err = db.ExecContext(ctx, `
			insert into backend.device_licenses
			  (id, device_id, license_provider, product_no, provider_device_id_hash, license_type,
			   provider_device_type, license_status, bound_at, credential_object_key, credential_media_asset_id, trace_id)
			values ($1,$2,$3,$4,$5,$6,$7,'bound',now(),$8,$9,$10)
		`, uuid.NewString(), deviceID, provider, nullString(shared.StringField(req, "product_no")), nullString(providerDeviceHash),
			nullString(shared.StringField(req, "license_type")), nullString(shared.StringField(req, "provider_device_type")),
			nullString(shared.StringField(req, "credential_object_key")), nullUUID(credentialMediaAssetID), nullString(shared.StringField(req, "trace_id")))
	} else {
		_, err = db.ExecContext(ctx, `
			update backend.device_licenses
			set product_no = coalesce($3, product_no),
			    provider_device_id_hash = coalesce($4, provider_device_id_hash),
			    license_type = coalesce($5, license_type),
			    provider_device_type = coalesce($6, provider_device_type),
			    license_status = 'bound',
			    bound_at = coalesce(bound_at, now()),
			    credential_object_key = coalesce($7, credential_object_key),
			    credential_media_asset_id = coalesce($8, credential_media_asset_id),
			    trace_id = coalesce($9, trace_id),
			    last_error_code = null,
			    last_error_message = null,
			    updated_at = now()
			where device_id = $1 and license_provider = $2 and deleted = false
		`, deviceID, provider, nullString(shared.StringField(req, "product_no")), nullString(providerDeviceHash),
			nullString(shared.StringField(req, "license_type")), nullString(shared.StringField(req, "provider_device_type")),
			nullString(shared.StringField(req, "credential_object_key")), nullUUID(credentialMediaAssetID), nullString(shared.StringField(req, "trace_id")))
	}
	if err != nil {
		return nil, err
	}
	return s.LicenseStatus(ctx, deviceID, provider)
}

func (s *sMojingLicense) ActivateLicense(ctx context.Context, deviceID, provider string, req g.Map) (g.Map, error) {
	if configuredLicenseProvider(ctx) != nil {
		provider = shared.FirstText(provider, shared.StringField(req, "license_provider"), shared.StringField(req, "provider"), "volc_rtc")
		status, found, statusErr := s.readableStoredLicenseStatus(ctx, deviceID, provider)
		if statusErr != nil {
			return nil, statusErr
		}
		if found {
			return status, nil
		}
		return s.activateWithProvider(ctx, deviceID, provider, req, false)
	}
	return s.transition(ctx, deviceID, provider, "activated", g.Map{
		"activated_at": true,
		"trace_id":     shared.StringField(req, "trace_id"),
	})
}

func (s *sMojingLicense) FailLicense(ctx context.Context, deviceID, provider string, req g.Map) (g.Map, error) {
	if _, err := mojingdb.DB().Exec(ctx, `
		update backend.device_licenses
		set license_status = 'failed',
		    last_error_code = $3,
		    last_error_message = $4,
		    trace_id = coalesce($5, trace_id),
		    updated_at = now()
		where device_id = $1 and license_provider = $2 and deleted = false
	`, deviceID, provider, shared.NullText(shared.StringField(req, "error_code")), shared.NullText(shared.StringField(req, "error_message")), shared.NullText(shared.StringField(req, "trace_id"))); err != nil {
		return nil, err
	}
	return s.LicenseStatus(ctx, deviceID, provider)
}

func (s *sMojingLicense) RetryLicense(ctx context.Context, deviceID, provider string, req g.Map) (g.Map, error) {
	if configuredLicenseProvider(ctx) != nil {
		return s.activateWithProvider(ctx, deviceID, provider, req, true)
	}
	if _, err := mojingdb.DB().Exec(ctx, `
		update backend.device_licenses
		set license_status = 'bound',
		    retry_count = retry_count + 1,
		    last_retry_at = now(),
		    last_error_code = null,
		    last_error_message = null,
		    trace_id = coalesce($3, trace_id),
		    updated_at = now()
		where device_id = $1 and license_provider = $2 and deleted = false and license_status = 'failed'
	`, deviceID, provider, shared.NullText(shared.StringField(req, "trace_id"))); err != nil {
		return nil, err
	}
	return s.LicenseStatus(ctx, deviceID, provider)
}

func (s *sMojingLicense) LicenseStatus(ctx context.Context, deviceID, provider string) (g.Map, error) {
	provider = strings.TrimSpace(provider)
	record, err := mojingdb.DB().GetOne(ctx, `
		select id::text as license_id, device_id::text as device_id, license_provider, product_no,
		       provider_device_id_hash, license_type, provider_device_type, license_status,
		       credential_object_key, credential_media_asset_id::text as credential_media_asset_id,
		       provider_payload::text as provider_payload,
		       last_error_code, last_error_message, retry_count, trace_id, bound_at, activated_at, last_retry_at, updated_at
		from backend.device_licenses
		where device_id = $1 and license_provider = $2 and deleted = false
	`, deviceID, provider)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotFound, "DEVICE_LICENSE_NOT_FOUND")
	}
	providerPayload := g.Map{}
	if payloadText := record["provider_payload"].String(); payloadText != "" {
		_ = json.Unmarshal([]byte(payloadText), &providerPayload)
	}
	return g.Map{
		"license_id":                record["license_id"].String(),
		"device_id":                 record["device_id"].String(),
		"license_provider":          record["license_provider"].String(),
		"product_no":                record["product_no"].String(),
		"provider_device_id_hash":   record["provider_device_id_hash"].String(),
		"license_type":              record["license_type"].String(),
		"provider_device_type":      record["provider_device_type"].String(),
		"license_status":            record["license_status"].String(),
		"credential_object_key":     record["credential_object_key"].String(),
		"credential_media_asset_id": record["credential_media_asset_id"].String(),
		"provider_payload":          providerPayload,
		"last_error_code":           record["last_error_code"].String(),
		"last_error_message":        record["last_error_message"].String(),
		"retry_count":               record["retry_count"].Int(),
		"trace_id":                  record["trace_id"].String(),
		"bound_at":                  shared.ISOTime(record["bound_at"]),
		"activated_at":              shared.ISOTime(record["activated_at"]),
		"last_retry_at":             shared.ISOTime(record["last_retry_at"]),
		"updated_at":                shared.ISOTime(record["updated_at"]),
	}, nil
}

func (s *sMojingLicense) LicenseCredential(ctx context.Context, deviceID, provider string) (g.Map, error) {
	if strings.TrimSpace(provider) == "" {
		provider = "volc_rtc"
	}
	status, err := s.LicenseStatus(ctx, deviceID, provider)
	if err != nil {
		return nil, err
	}
	if status["license_status"] != "activated" {
		return nil, shared.Fail(gcode.CodeBusinessValidationFailed, "DEVICE_LICENSE_NOT_ACTIVATED")
	}
	objectKey := strings.TrimSpace(g.NewVar(status["credential_object_key"]).String())
	if objectKey == "" {
		return nil, shared.Fail(gcode.CodeNotFound, "DEVICE_LICENSE_CREDENTIAL_NOT_FOUND")
	}
	store, err := configuredLicenseCredentialObjectStore(ctx)
	if err != nil {
		return nil, shared.Fail(gcode.CodeNotFound, "DEVICE_LICENSE_CREDENTIAL_NOT_FOUND")
	}
	content, err := store.Get(ctx, objectKey)
	if err != nil {
		return nil, shared.Fail(gcode.CodeNotFound, "DEVICE_LICENSE_CREDENTIAL_NOT_FOUND")
	}
	return g.Map{
		"device_id":                  deviceID,
		"license_provider":           provider,
		"credential_object_key":      objectKey,
		"credential_media_asset_id":  status["credential_media_asset_id"],
		"credential_mime_type":       "application/octet-stream",
		"credential_size":            len(content),
		"credential_base64":          base64.StdEncoding.EncodeToString(content),
		"credential_delivery_format": "base64",
	}, nil
}

func (s *sMojingLicense) activateWithProvider(ctx context.Context, deviceID, provider string, req g.Map, incrementRetry bool) (g.Map, error) {
	provider = shared.FirstText(provider, shared.StringField(req, "license_provider"), shared.StringField(req, "provider"))
	if provider == "" {
		provider = "volc_rtc"
	}
	if err := ensureDeviceExists(ctx, deviceID); err != nil {
		return nil, err
	}
	providerDeviceID := shared.StringField(req, "provider_device_id")
	result, err := configuredLicenseProvider(ctx).BindAndActivate(ctx, LicenseProviderInput{
		DeviceID:           deviceID,
		Provider:           provider,
		ProductNo:          shared.StringField(req, "product_no"),
		ProviderDeviceID:   providerDeviceID,
		LicenseType:        shared.StringField(req, "license_type"),
		ProviderDeviceType: shared.StringField(req, "provider_device_type"),
		TraceID:            shared.StringField(req, "trace_id"),
	})
	if err != nil {
		if status, found, statusErr := s.readableStoredLicenseStatus(ctx, deviceID, provider); statusErr != nil {
			return nil, statusErr
		} else if found {
			return status, nil
		}
		providerCode, providerMessage, providerPayload := licenseProviderError(err)
		if recordErr := s.recordProviderFailure(ctx, deviceID, provider, req, providerCode, providerMessage, providerPayload); recordErr != nil {
			return nil, recordErr
		}
		return nil, shared.Fail(gcode.CodeBusinessValidationFailed, "DEVICE_LICENSE_PROVIDER_FAILED")
	}
	if result.ProviderDeviceID == "" {
		result.ProviderDeviceID = providerDeviceID
	}
	if result.LicenseType == "" {
		result.LicenseType = shared.StringField(req, "license_type")
	}
	if result.ProviderDeviceType == "" {
		result.ProviderDeviceType = shared.StringField(req, "provider_device_type")
	}
	if err := s.storeProviderSuccess(ctx, deviceID, provider, req, result, incrementRetry); err != nil {
		return nil, err
	}
	return s.LicenseStatus(ctx, deviceID, provider)
}

func (s *sMojingLicense) readableStoredLicenseStatus(ctx context.Context, deviceID, provider string) (g.Map, bool, error) {
	status, err := s.LicenseStatus(ctx, deviceID, provider)
	if err != nil {
		if strings.Contains(err.Error(), "DEVICE_LICENSE_NOT_FOUND") {
			return nil, false, nil
		}
		return nil, false, err
	}
	objectKey := strings.TrimSpace(g.NewVar(status["credential_object_key"]).String())
	if objectKey == "" {
		if status["license_status"] == "activated" {
			return nil, false, shared.Fail(gcode.CodeNotFound, "DEVICE_LICENSE_CREDENTIAL_NOT_FOUND")
		}
		return nil, false, nil
	}
	store, err := configuredLicenseCredentialObjectStore(ctx)
	if err != nil {
		if status["license_status"] == "activated" {
			return nil, false, shared.Fail(gcode.CodeNotFound, "DEVICE_LICENSE_CREDENTIAL_NOT_FOUND")
		}
		return nil, false, nil
	}
	if _, err = store.Get(ctx, objectKey); err != nil {
		if status["license_status"] == "activated" {
			return nil, false, shared.Fail(gcode.CodeNotFound, "DEVICE_LICENSE_CREDENTIAL_NOT_FOUND")
		}
		return nil, false, nil
	}
	if status["license_status"] != "activated" || g.NewVar(status["last_error_code"]).String() != "" {
		if _, err = mojingdb.DB().Exec(ctx, `
			update backend.device_licenses
			set license_status='activated',
			    activated_at=coalesce(activated_at,now()),
			    last_error_code=null,
			    last_error_message=null,
			    updated_at=now()
			where device_id=$1 and license_provider=$2 and deleted=false
		`, deviceID, provider); err != nil {
			return nil, false, err
		}
		status, err = s.LicenseStatus(ctx, deviceID, provider)
		if err != nil {
			return nil, false, err
		}
	}
	return status, true, nil
}

func (s *sMojingLicense) storeProviderSuccess(ctx context.Context, deviceID, provider string, req g.Map, result LicenseProviderResult, incrementRetry bool) error {
	payloadJSON, err := json.Marshal(nonNilPayload(result.ProviderPayload))
	if err != nil {
		return err
	}
	providerDeviceHash := ""
	if result.ProviderDeviceID != "" {
		providerDeviceHash = shared.HashSecret(result.ProviderDeviceID)
	}
	record, err := mojingdb.DB().GetOne(ctx, `
		select id::text as id
		from backend.device_licenses
		where device_id = $1 and license_provider = $2 and deleted = false
		order by created_at asc
		limit 1
	`, deviceID, provider)
	if err != nil {
		return err
	}
	if record.IsEmpty() {
		db, err := mojingdb.DB().Master()
		if err != nil {
			return err
		}
		_, err = db.ExecContext(ctx, `
			insert into backend.device_licenses
			  (id, device_id, license_provider, product_no, provider_device_id_hash, license_type,
			   provider_device_type, license_status, bound_at, activated_at, credential_object_key,
			   credential_media_asset_id, trace_id, provider_payload, retry_count)
			values ($1,$2,$3,$4,$5,$6,$7,'activated',now(),now(),$8,$9,$10,$11::jsonb,case when $12 then 1 else 0 end)
		`, uuid.NewString(), deviceID, provider, nullString(result.ProductNo), nullString(providerDeviceHash),
			nullString(result.LicenseType), nullString(result.ProviderDeviceType), nullString(result.CredentialObjectKey),
			nullUUID(result.CredentialMediaAssetID), nullString(shared.StringField(req, "trace_id")), string(payloadJSON), incrementRetry)
		return err
	}
	db, err := mojingdb.DB().Master()
	if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, `
		update backend.device_licenses
		set product_no = coalesce($3, product_no),
		    provider_device_id_hash = coalesce($4, provider_device_id_hash),
		    license_type = coalesce($5, license_type),
		    provider_device_type = coalesce($6, provider_device_type),
		    license_status = 'activated',
		    bound_at = coalesce(bound_at, now()),
		    activated_at = coalesce(activated_at, now()),
		    credential_object_key = coalesce($7, credential_object_key),
		    credential_media_asset_id = coalesce($8, credential_media_asset_id),
		    trace_id = coalesce($9, trace_id),
		    provider_payload = $10::jsonb,
		    retry_count = retry_count + case when $11 then 1 else 0 end,
		    last_retry_at = case when $11 then now() else last_retry_at end,
		    last_error_code = null,
		    last_error_message = null,
		    updated_at = now()
		where id = $1 and license_provider = $2 and deleted = false
	`, record["id"].String(), provider, nullString(result.ProductNo), nullString(providerDeviceHash),
		nullString(result.LicenseType), nullString(result.ProviderDeviceType), nullString(result.CredentialObjectKey),
		nullUUID(result.CredentialMediaAssetID), nullString(shared.StringField(req, "trace_id")), string(payloadJSON), incrementRetry)
	return err
}

func (s *sMojingLicense) recordProviderFailure(ctx context.Context, deviceID, provider string, req g.Map, code, message string, payload g.Map) error {
	payloadJSON, err := json.Marshal(nonNilPayload(payload))
	if err != nil {
		return err
	}
	providerDeviceID := shared.StringField(req, "provider_device_id")
	providerDeviceHash := ""
	if providerDeviceID != "" {
		providerDeviceHash = shared.HashSecret(providerDeviceID)
	}
	record, err := mojingdb.DB().GetOne(ctx, `
		select id::text as id
		from backend.device_licenses
		where device_id = $1 and license_provider = $2 and deleted = false
		order by created_at asc
		limit 1
	`, deviceID, provider)
	if err != nil {
		return err
	}
	if record.IsEmpty() {
		db, err := mojingdb.DB().Master()
		if err != nil {
			return err
		}
		_, err = db.ExecContext(ctx, `
			insert into backend.device_licenses
			  (id, device_id, license_provider, product_no, provider_device_id_hash, license_type,
			   provider_device_type, license_status, credential_object_key, credential_media_asset_id,
			   trace_id, provider_payload, last_error_code, last_error_message)
			values ($1,$2,$3,$4,$5,$6,$7,'failed',$8,$9,$10,$11::jsonb,$12,$13)
		`, uuid.NewString(), deviceID, provider, nullString(shared.StringField(req, "product_no")), nullString(providerDeviceHash),
			nullString(shared.StringField(req, "license_type")), nullString(shared.StringField(req, "provider_device_type")),
			nullString(shared.StringField(req, "credential_object_key")), nullUUID(shared.StringField(req, "credential_media_asset_id")),
			nullString(shared.StringField(req, "trace_id")), string(payloadJSON), nullString(code), nullString(message))
		return err
	}
	db, err := mojingdb.DB().Master()
	if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, `
		update backend.device_licenses
		set license_status = 'failed',
		    trace_id = coalesce($3, trace_id),
		    provider_payload = $4::jsonb,
		    last_error_code = $5,
		    last_error_message = $6,
		    updated_at = now()
		where id = $1 and license_provider = $2 and deleted = false and license_status <> 'activated'
	`, record["id"].String(), provider, nullString(shared.StringField(req, "trace_id")), string(payloadJSON), nullString(code), nullString(message))
	return err
}

func licenseProviderError(err error) (string, string, g.Map) {
	var providerErr LicenseProviderError
	if errors.As(err, &providerErr) {
		return shared.FirstText(providerErr.Code, "LICENSE_PROVIDER_ERROR"), providerErr.Message, nonNilPayload(providerErr.Payload)
	}
	return "LICENSE_PROVIDER_ERROR", err.Error(), g.Map{}
}

func nonNilPayload(payload g.Map) g.Map {
	if payload == nil {
		return g.Map{}
	}
	return payload
}

func (s *sMojingLicense) transition(ctx context.Context, deviceID, provider, status string, fields g.Map) (g.Map, error) {
	_, err := mojingdb.DB().Exec(ctx, `
		update backend.device_licenses
		set license_status = $3,
		    activated_at = case when $4 then coalesce(activated_at, now()) else activated_at end,
		    trace_id = coalesce($5, trace_id),
		    updated_at = now()
		where device_id = $1 and license_provider = $2 and deleted = false
	`, deviceID, provider, status, g.NewVar(fields["activated_at"]).Bool(), shared.NullText(g.NewVar(fields["trace_id"]).String()))
	if err != nil {
		return nil, err
	}
	return s.LicenseStatus(ctx, deviceID, provider)
}

func ensureDeviceExists(ctx context.Context, deviceID string) error {
	exists, err := mojingdb.DB().GetValue(ctx, `select exists(select 1 from backend.devices where id = $1 and deleted = false)`, deviceID)
	if err != nil {
		return err
	}
	if !exists.Bool() {
		return shared.Fail(gcode.CodeNotFound, "DEVICE_NOT_FOUND")
	}
	return nil
}

func nullString(value string) sql.NullString {
	return sql.NullString{String: strings.TrimSpace(value), Valid: strings.TrimSpace(value) != ""}
}

func nullUUID(value string) interface{} {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return value
}
