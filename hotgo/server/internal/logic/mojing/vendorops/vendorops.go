package vendorops

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	"hotgo/internal/logic/mojing/factoryidentity"
	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/model/mojingconfig"
	"hotgo/internal/service"
)

type sMojingVendorOps struct{}

type tokenContext struct {
	ID   string
	Name string
}

func init() {
	service.RegisterMojingVendorOps(New())
}

func New() service.IMojingVendorOps {
	return &sMojingVendorOps{}
}

func (s *sMojingVendorOps) Authorize(ctx context.Context, authorization string) error {
	_, err := authenticate(ctx, authorization)
	return err
}

func (s *sMojingVendorOps) FactoryBootstrap(ctx context.Context, authorization string) (g.Map, error) {
	token, err := authenticate(ctx, authorization)
	if err != nil {
		return nil, err
	}
	config, err := mojingconfig.Load(ctx)
	if err != nil {
		return nil, err
	}
	if !config.DeviceRegistration.Enabled {
		return nil, shared.Fail(gcode.CodeBusinessValidationFailed, "DEVICE_REGISTRATION_DISABLED")
	}
	registrationSecret, claims, secretVersion, err := factoryRegistrationSecret(config.DeviceRegistration)
	if err != nil {
		return nil, shared.Fail(gcode.CodeBusinessValidationFailed, "FACTORY_REGISTRATION_SECRET_UNRESOLVED")
	}
	if registrationSecret == "" {
		return nil, shared.Fail(gcode.CodeBusinessValidationFailed, "FACTORY_REGISTRATION_SECRET_UNRESOLVED")
	}
	_, auditErr := mojingdb.DB().Exec(ctx, `
		insert into backend.admin_operation_audits
		  (id, actor_admin_id, action, target_type, target_id, reason, before_summary, after_summary)
		values ($1,$2,'factory.bootstrap.read','factory','device-registration',
		        'vendor fetched factory test bootstrap','{}'::jsonb,
		        jsonb_build_object(
		          'registration_secret_delivered',true,
		          'secret_value_logged',false,
		          'registration_secret_version',cast($3 as text),
		          'factory_batch_id',cast($4 as text),
		          'factory_manufactured_at',cast($5 as bigint)
		        ))
	`, uuid.NewString(), "vendor-token:"+token.ID, secretVersion, claims.BatchID, claims.ManufacturedAtMS)
	if auditErr != nil {
		g.Log().Warningf(ctx, "write vendor factory bootstrap audit failed: %v", auditErr)
		return nil, shared.Fail(gcode.CodeBusinessValidationFailed, "FACTORY_BOOTSTRAP_AUDIT_FAILED")
	}
	return g.Map{
		"registration_secret":         registrationSecret,
		"registration_secret_version": secretVersion,
		"factory_batch_id":            claims.BatchID,
		"factory_manufactured_at":     claims.ManufacturedAtMS,
		"device_type":                 "mojing_mirror",
		"hardware_model":              "mojing_mirror_v1",
		"firmware_channel":            "stable",
		"device_sn":                   "hardware_fingerprint",
		"hardware_fingerprint":        "12 uppercase hexadecimal characters without separators",
		"device_key_algorithm":        "RSA-2048",
		"ap_ssid_pattern":             "MoJing_{device_sn}_AP",
		"ap_ip":                       "192.168.4.1",
		"tcp_port":                    9999,
		"registration_endpoint":       "/internal/devices/register",
		"secret_handling":             "write to protected device storage; never log or commit the value",
	}, nil
}

func factoryRegistrationSecret(config mojingconfig.DeviceRegistrationConfig) (string, factoryidentity.RegistrationClaims, string, error) {
	signedConfigurationPresent := strings.TrimSpace(config.RegistrationSigningKey) != "" ||
		strings.TrimSpace(config.RegistrationSigningKeyRef) != "" ||
		strings.TrimSpace(config.FactoryBatchID) != "" ||
		config.FactoryManufacturedAtMS != 0
	if signedConfigurationPresent {
		secret, claims, err := factoryidentity.IssueRegistrationSecret(
			resolveLiteral(config.RegistrationSigningKey, config.RegistrationSigningKeyRef),
			config.FactoryBatchID,
			config.FactoryManufacturedAtMS,
		)
		return secret, claims, "mrs4", err
	}
	secret := resolveLiteral(config.RegistrationSecret, config.RegistrationSecretRef)
	return secret, factoryidentity.RegistrationClaims{}, "legacy", nil
}

func resolveLiteral(value, ref string) string {
	if strings.TrimSpace(value) != "" {
		return strings.TrimSpace(value)
	}
	if strings.HasPrefix(strings.TrimSpace(ref), "literal://") {
		return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(ref), "literal://"))
	}
	return ""
}

func (s *sMojingVendorOps) ListFirmwareReleases(ctx context.Context, authorization string, req g.Map) (g.Map, error) {
	if _, err := authenticate(ctx, authorization); err != nil {
		return nil, err
	}
	hardwareModel := shared.StringField(req, "hardware_model")
	channel := shared.StringField(req, "firmware_channel")
	rows, err := mojingdb.DB().GetAll(ctx, `
		select id::text as release_id, hardware_model, firmware_channel, version_code, version_name,
		       file_size_bytes, coalesce(checksum_md5,'') as file_md5,
		       coalesce(checksum_sha256,'') as checksum_sha256, is_latest,
		       coalesce(release_notes,'') as release_notes, released_at
		from backend.firmware_releases
		where release_status='released' and deleted=false
		  and ($1='' or hardware_model=$1)
		  and ($2='' or firmware_channel=$2)
		order by hardware_model, firmware_channel, version_code desc
		limit 100
	`, hardwareModel, channel)
	if err != nil {
		return nil, err
	}
	items := make([]g.Map, 0, len(rows))
	for _, row := range rows {
		items = append(items, g.Map{
			"firmware_release_id": row["release_id"].String(), "hardware_model": row["hardware_model"].String(),
			"firmware_channel": row["firmware_channel"].String(), "version_code": row["version_code"].Int(),
			"version_name": row["version_name"].String(), "file_size": row["file_size_bytes"].Int64(),
			"file_md5": row["file_md5"].String(), "checksum_sha256": row["checksum_sha256"].String(),
			"is_latest": row["is_latest"].Bool(), "release_notes": row["release_notes"].String(),
			"released_at": row["released_at"],
		})
	}
	return g.Map{"items": items}, nil
}

func (s *sMojingVendorOps) PublishFirmwareRelease(ctx context.Context, authorization string, req g.Map) (g.Map, error) {
	token, err := authenticate(ctx, authorization)
	if err != nil {
		return nil, err
	}
	if req == nil {
		req = g.Map{}
	}
	reason := shared.FirstText(shared.StringField(req, "reason"), "vendor firmware upload")
	req["set_latest"] = false
	release, err := service.MojingFirmware().PublishArtifact(ctx, req)
	if err != nil {
		return nil, err
	}
	releaseID := shared.StringField(release, "release_id")
	release["firmware_release_id"] = releaseID
	if _, err := mojingdb.DB().Exec(ctx, `
		insert into backend.admin_operation_audits
		  (id, actor_admin_id, action, target_type, target_id, reason, before_summary, after_summary, trace_id)
		values ($1,$2,'firmware.release.publish.vendor','firmware_release',$3,$4,'{}'::jsonb,
		        jsonb_build_object(
		          'firmware_release_id',cast($3 as text),
		          'hardware_model',cast($5 as text),
		          'firmware_channel',cast($6 as text),
		          'version_name',cast($7 as text),
		          'version_code',cast($8 as integer),
		          'file_size',cast($9 as bigint),
		          'file_md5',cast($10 as text),
		          'checksum_sha256',cast($11 as text),
		          'is_latest',false
		        ),$12)
	`, uuid.NewString(), "vendor-token:"+token.ID, releaseID, reason,
		shared.StringField(release, "hardware_model"), shared.StringField(release, "firmware_channel"),
		shared.StringField(release, "version_name"), shared.IntField(release, "version_code"),
		g.NewVar(release["file_size"]).Int64(), shared.StringField(release, "file_md5"),
		shared.StringField(release, "checksum_sha256"), shared.NullText(shared.StringField(req, "trace_id"))); err != nil {
		return nil, err
	}
	return release, nil
}

func (s *sMojingVendorOps) DeviceOTAStatus(ctx context.Context, authorization, deviceID string) (g.Map, error) {
	if _, err := authenticate(ctx, authorization); err != nil {
		return nil, err
	}
	record, err := mojingdb.DB().GetOne(ctx, `
		select d.id::text as device_id, d.device_code, coalesce(d.device_sn,'') as device_sn, d.hardware_model, d.firmware_channel,
		       coalesce(d.current_firmware_version,'') as current_firmware_version,
		       coalesce(d.current_firmware_version_code,0) as current_firmware_version_code,
		       coalesce(d.target_firmware_release_id::text,'') as target_firmware_release_id,
		       coalesce(d.target_firmware_version,'') as target_firmware_version,
		       coalesce(d.target_firmware_version_code,0) as target_firmware_version_code,
		       d.ota_status, coalesce(d.last_ota_command_id,'') as last_ota_command_id,
		       coalesce(d.last_ota_error_code,'') as last_ota_error_code,
		       coalesce(d.last_ota_error_message,'') as last_ota_error_message,
		       coalesce(c.status,'') as command_status, coalesce(c.response_payload,'{}'::jsonb) as response_payload,
		       c.created_at as command_created_at, c.acked_at as command_acked_at
		from backend.devices d
		left join backend.device_commands c on c.command_id=d.last_ota_command_id and c.deleted=false
		where d.id=$1 and d.deleted=false
	`, deviceID)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotFound, "DEVICE_NOT_FOUND")
	}
	return g.Map{
		"device_id": record["device_id"].String(), "device_code": record["device_code"].String(),
		"device_sn":      record["device_sn"].String(),
		"hardware_model": record["hardware_model"].String(), "firmware_channel": record["firmware_channel"].String(),
		"current_version": record["current_firmware_version"].String(), "current_version_code": record["current_firmware_version_code"].Int(),
		"target_firmware_release_id": record["target_firmware_release_id"].String(),
		"target_version":             record["target_firmware_version"].String(), "target_version_code": record["target_firmware_version_code"].Int(),
		"ota_status": record["ota_status"].String(), "last_ota_command_id": record["last_ota_command_id"].String(),
		"last_ota_error_code": record["last_ota_error_code"].String(), "last_ota_error_message": record["last_ota_error_message"].String(),
		"command_status": record["command_status"].String(), "response_payload": record["response_payload"].Map(),
		"command_created_at": shared.NilIfEmpty(record["command_created_at"]), "command_acked_at": shared.NilIfEmpty(record["command_acked_at"]),
	}, nil
}

func (s *sMojingVendorOps) StartDeviceOTA(ctx context.Context, authorization, deviceID, releaseID string, req g.Map) (g.Map, error) {
	token, err := authenticate(ctx, authorization)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(releaseID) == "" {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "FIRMWARE_RELEASE_ID_REQUIRED")
	}
	reason := shared.FirstText(shared.StringField(req, "reason"), "vendor test OTA")
	result, err := service.MojingFirmware().StartOTARelease(ctx, deviceID, releaseID, g.Map{
		"source": "vendor", "trace_id": shared.StringField(req, "trace_id"),
	})
	if err != nil {
		return nil, err
	}
	result["device_id"] = deviceID
	result["firmware_release_id"] = releaseID
	_, auditErr := mojingdb.DB().Exec(ctx, `
		insert into backend.admin_operation_audits
		  (id, actor_admin_id, action, target_type, target_id, reason, before_summary, after_summary, trace_id)
		values ($1,$2,'firmware.ota.vendor','device',$3,$4,'{}'::jsonb,
		        jsonb_build_object(
		          'command_id',cast($5 as text),
		          'firmware_release_id',cast($6 as text),
		          'version_name',cast($7 as text),
		          'version_code',cast($8 as integer),
		          'status',cast($9 as text)
		        ),$10)
	`, uuid.NewString(), "vendor-token:"+token.ID, deviceID, reason,
		shared.StringField(result, "command_id"), releaseID, shared.StringField(result, "version_name"),
		shared.IntField(result, "version_code"), shared.StringField(result, "status"), shared.NullText(shared.StringField(req, "trace_id")))
	if auditErr != nil {
		g.Log().Warningf(ctx, "write vendor OTA audit failed: %v", auditErr)
	}
	return result, nil
}

func authenticate(ctx context.Context, authorization string) (*tokenContext, error) {
	header := strings.TrimSpace(authorization)
	if !strings.HasPrefix(header, "Bearer ") {
		return nil, shared.Fail(gcode.CodeNotAuthorized, "VENDOR_TOKEN_REQUIRED")
	}
	token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	if token == "" {
		return nil, shared.Fail(gcode.CodeNotAuthorized, "VENDOR_TOKEN_REQUIRED")
	}
	record, err := mojingdb.DB().GetOne(ctx, `
		select id::text as token_id, name
		from backend.vendor_test_tokens
		where token_hash=$1 and enabled=true and revoked_at is null and deleted=false
		limit 1
	`, shared.HashSecret(token))
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotAuthorized, "VENDOR_TOKEN_INVALID")
	}
	_, _ = mojingdb.DB().Exec(ctx, `update backend.vendor_test_tokens set last_used_at=now(),updated_at=now() where id=$1`, record["token_id"].String())
	return &tokenContext{ID: record["token_id"].String(), Name: record["name"].String()}, nil
}
