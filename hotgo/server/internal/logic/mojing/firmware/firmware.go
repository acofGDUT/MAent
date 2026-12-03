package firmware

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/service"
)

type sMojingFirmware struct{}

func init() {
	service.RegisterMojingFirmware(New())
}

func New() service.IMojingFirmware {
	return &sMojingFirmware{}
}

func (s *sMojingFirmware) PublishRelease(ctx context.Context, req g.Map) (g.Map, error) {
	hardwareModel := shared.FirstText(shared.StringField(req, "hardware_model"), "mojing_mirror_v1")
	channel := shared.FirstText(shared.StringField(req, "firmware_channel"), "stable")
	versionName := shared.StringField(req, "version_name")
	versionCode := shared.IntField(req, "version_code")
	objectKey := shared.StringField(req, "artifact_object_key")
	if hardwareModel == "" || channel == "" || versionName == "" || versionCode <= 0 || objectKey == "" {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "FIRMWARE_RELEASE_INVALID")
	}
	fileSize := shared.IntField(req, "file_size")
	if fileSize == 0 {
		fileSize = shared.IntField(req, "file_size_bytes")
	}
	releaseID := uuid.NewString()
	artifactMediaAssetID := shared.StringField(req, "artifact_media_asset_id")
	createMediaAsset := artifactMediaAssetID == ""
	if createMediaAsset {
		artifactMediaAssetID = uuid.NewString()
	}
	setLatest := g.NewVar(req["set_latest"]).Bool()
	err := mojingdb.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if createMediaAsset {
			if _, err := tx.Exec(`
				insert into backend.media_assets
				  (id, source_type, media_type, object_key, media_url, mime_type, byte_size, upload_status, access_policy, uploaded_at)
				values ($1,'firmware_release','firmware',$2,$3,'application/octet-stream',$4,'uploaded','public_read',now())
			`, artifactMediaAssetID, objectKey, stableFirmwareDownloadURL(ctx, releaseID), shared.NullablePositiveInt64(int64(fileSize))); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(`
			insert into backend.firmware_releases
			  (id, device_type, hardware_model, firmware_channel, version_code, version_name,
			   artifact_object_key, artifact_media_asset_id, file_size_bytes, checksum_md5, checksum_sha256,
			   release_status, released_at, description, release_notes)
			values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,'released',now(),$12,$13)
		`, releaseID, "mojing_mirror", hardwareModel, channel, versionCode, versionName, objectKey,
			shared.NullText(artifactMediaAssetID), shared.NullablePositiveInt64(int64(fileSize)),
			shared.NullText(shared.StringField(req, "file_md5")), shared.NullText(shared.StringField(req, "checksum_sha256")),
			shared.NullText(shared.StringField(req, "release_notes")), shared.NullText(shared.StringField(req, "release_notes"))); err != nil {
			return err
		}
		if !setLatest {
			return nil
		}
		if _, err := tx.Exec(`
			update backend.firmware_releases
			set is_latest = false, updated_at = now()
			where hardware_model = $1 and firmware_channel = $2 and deleted = false and is_latest = true
		`, hardwareModel, channel); err != nil {
			return err
		}
		_, err := tx.Exec(`update backend.firmware_releases set is_latest = true, updated_at = now() where id = $1`, releaseID)
		return err
	})
	if err != nil {
		if strings.Contains(err.Error(), "uq_firmware_releases") {
			return nil, shared.Fail(gcode.CodeBusinessValidationFailed, "FIRMWARE_RELEASE_CONFLICT")
		}
		return nil, err
	}
	return g.Map{
		"release_id":              releaseID,
		"hardware_model":          hardwareModel,
		"firmware_channel":        channel,
		"version_code":            versionCode,
		"version_name":            versionName,
		"release_status":          "released",
		"is_latest":               setLatest,
		"artifact_object_key":     objectKey,
		"artifact_media_asset_id": artifactMediaAssetID,
	}, nil
}

func (s *sMojingFirmware) SetLatest(ctx context.Context, releaseID string, req g.Map) (g.Map, error) {
	release, err := mojingdb.DB().GetOne(ctx, `
		select id::text as release_id, hardware_model, firmware_channel
		from backend.firmware_releases
		where id = $1 and release_status = 'released' and deleted = false
	`, releaseID)
	if err != nil {
		return nil, err
	}
	if release.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotFound, "FIRMWARE_RELEASE_NOT_FOUND")
	}
	hardwareModel := release["hardware_model"].String()
	channel := release["firmware_channel"].String()
	if err := mojingdb.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Exec(`
			update backend.firmware_releases
			set is_latest = false, updated_at = now()
			where hardware_model = $1 and firmware_channel = $2 and deleted = false and is_latest = true
		`, hardwareModel, channel); err != nil {
			return err
		}
		_, err := tx.Exec(`
			update backend.firmware_releases
			set is_latest = true, updated_at = now()
			where id = $1 and release_status = 'released' and deleted = false
		`, releaseID)
		return err
	}); err != nil {
		return nil, err
	}
	return s.ReleaseByID(ctx, releaseID)
}

func (s *sMojingFirmware) ReleaseByID(ctx context.Context, releaseID string) (g.Map, error) {
	release, err := mojingdb.DB().GetOne(ctx, `
		select fr.id::text as release_id, fr.hardware_model, fr.firmware_channel, fr.version_code, fr.version_name,
		       fr.artifact_object_key, fr.artifact_media_asset_id::text as artifact_media_asset_id,
		       fr.file_size_bytes, coalesce(fr.checksum_md5,'') as checksum_md5, coalesce(fr.checksum_sha256,'') as checksum_sha256,
		       coalesce(fr.release_notes, fr.description, '') as release_notes,
		       coalesce(ma.media_url, '') as media_url, fr.is_latest
		from backend.firmware_releases fr
		left join backend.media_assets ma on ma.id = fr.artifact_media_asset_id and ma.deleted = false
		where fr.id = $1 and fr.deleted = false
	`, releaseID)
	if err != nil {
		return nil, err
	}
	if release.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotFound, "FIRMWARE_RELEASE_NOT_FOUND")
	}
	result := releaseMap(ctx, release)
	result["is_latest"] = release["is_latest"].Bool()
	return result, nil
}

func (s *sMojingFirmware) LatestForDevice(ctx context.Context, deviceID string) (g.Map, error) {
	device, err := mojingdb.DB().GetOne(ctx, `
		select hardware_model, firmware_channel, coalesce(current_firmware_version,'') as current_firmware_version,
		       coalesce(current_firmware_version_code, 0) as current_firmware_version_code
		from backend.devices
		where id = $1 and deleted = false
	`, deviceID)
	if err != nil {
		return nil, err
	}
	if device.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotFound, "DEVICE_NOT_FOUND")
	}
	release, err := mojingdb.DB().GetOne(ctx, `
		select fr.id::text as release_id, fr.hardware_model, fr.firmware_channel, fr.version_code, fr.version_name,
		       fr.artifact_object_key, fr.artifact_media_asset_id::text as artifact_media_asset_id,
		       fr.file_size_bytes, coalesce(fr.checksum_md5,'') as checksum_md5, coalesce(fr.checksum_sha256,'') as checksum_sha256,
		       coalesce(fr.release_notes, fr.description, '') as release_notes,
		       coalesce(ma.media_url, '') as media_url
		from backend.firmware_releases fr
		left join backend.media_assets ma on ma.id = fr.artifact_media_asset_id and ma.deleted = false
		where fr.hardware_model = $1 and fr.firmware_channel = $2 and fr.release_status = 'released' and fr.is_latest = true and fr.deleted = false
		order by fr.version_code desc, fr.released_at desc
		limit 1
	`, device["hardware_model"].String(), device["firmware_channel"].String())
	if err != nil {
		return nil, err
	}
	if release.IsEmpty() {
		return g.Map{
			"device_id":            deviceID,
			"hardware_model":       device["hardware_model"].String(),
			"firmware_channel":     device["firmware_channel"].String(),
			"current_version":      device["current_firmware_version"].String(),
			"current_version_code": device["current_firmware_version_code"].Int(),
			"upgrade_available":    false,
			"release":              nil,
		}, nil
	}
	currentCode := device["current_firmware_version_code"].Int()
	latestCode := release["version_code"].Int()
	upgrade := latestCode > currentCode
	if currentCode == 0 {
		upgrade = release["version_name"].String() != device["current_firmware_version"].String()
	}
	return g.Map{
		"device_id":            deviceID,
		"hardware_model":       device["hardware_model"].String(),
		"firmware_channel":     device["firmware_channel"].String(),
		"current_version":      device["current_firmware_version"].String(),
		"current_version_code": currentCode,
		"upgrade_available":    upgrade,
		"release":              releaseMap(ctx, release),
	}, nil
}

func (s *sMojingFirmware) StartOTA(ctx context.Context, deviceID string, req g.Map) (g.Map, error) {
	source, err := firmwareCommandSource(req)
	if err != nil {
		return nil, err
	}
	latest, err := s.LatestForDevice(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	if !g.NewVar(latest["upgrade_available"]).Bool() {
		return nil, shared.Fail(gcode.CodeBusinessValidationFailed, "FIRMWARE_NOT_UPGRADABLE")
	}
	release := g.NewVar(latest["release"]).Map()
	return s.startOTAForRelease(ctx, deviceID, release, source, req)
}

func (s *sMojingFirmware) StartOTARelease(ctx context.Context, deviceID, releaseID string, req g.Map) (g.Map, error) {
	source, err := firmwareCommandSource(req)
	if err != nil {
		return nil, err
	}
	device, err := mojingdb.DB().GetOne(ctx, `
		select id::text as device_id, hardware_model, firmware_channel,
		       coalesce(current_firmware_version,'') as current_firmware_version,
		       coalesce(current_firmware_version_code,0) as current_firmware_version_code
		from backend.devices where id=$1 and deleted=false
	`, deviceID)
	if err != nil {
		return nil, err
	}
	if device.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotFound, "DEVICE_NOT_FOUND")
	}
	record, err := mojingdb.DB().GetOne(ctx, `
		select fr.id::text as release_id, fr.hardware_model, fr.firmware_channel, fr.version_code, fr.version_name,
		       fr.artifact_object_key, coalesce(fr.artifact_media_asset_id::text,'') as artifact_media_asset_id,
		       fr.file_size_bytes, coalesce(fr.checksum_md5,'') as checksum_md5,
		       coalesce(fr.checksum_sha256,'') as checksum_sha256, coalesce(fr.release_notes,'') as release_notes
		from backend.firmware_releases fr
		left join backend.media_assets ma on ma.id=fr.artifact_media_asset_id and ma.deleted=false
		where fr.id=$1 and fr.release_status='released' and fr.deleted=false
		  and (fr.artifact_media_asset_id is null or ma.upload_status='uploaded')
	`, releaseID)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotFound, "FIRMWARE_RELEASE_NOT_FOUND")
	}
	if record["hardware_model"].String() != device["hardware_model"].String() || record["firmware_channel"].String() != device["firmware_channel"].String() {
		return nil, shared.Fail(gcode.CodeBusinessValidationFailed, "FIRMWARE_RELEASE_INCOMPATIBLE")
	}
	if record["version_code"].Int() == device["current_firmware_version_code"].Int() || record["version_name"].String() == device["current_firmware_version"].String() {
		return nil, shared.Fail(gcode.CodeBusinessValidationFailed, "FIRMWARE_ALREADY_INSTALLED")
	}
	return s.startOTAForRelease(ctx, deviceID, releaseMap(ctx, record), source, req)
}

func (s *sMojingFirmware) startOTAForRelease(ctx context.Context, deviceID string, release g.Map, source string, req g.Map) (g.Map, error) {
	inFlight, err := mojingdb.DB().GetValue(ctx, `
		select exists(
			select 1 from backend.device_commands
			where device_id=$1 and command_name='firmware_update' and deleted=false
			  and status in ('created','accepted','published','sent','executing')
		)
	`, deviceID)
	if err != nil {
		return nil, err
	}
	if inFlight.Bool() {
		return nil, shared.Fail(gcode.CodeBusinessValidationFailed, "FIRMWARE_OTA_ALREADY_IN_PROGRESS")
	}
	data := g.Map{
		"firmware_release_id": release["release_id"],
		"version_code":        release["version_code"],
		"version_name":        release["version_name"],
		"download_url":        release["download_url"],
		"file_md5":            release["file_md5"],
		"file_size":           release["file_size"],
	}
	owner, err := service.MojingDevice().ActiveBindingOwner(ctx, deviceID)
	if err != nil {
		return nil, err
	}
	command, err := service.MojingDevice().CreateInternalCommand(ctx, service.MojingDeviceCommandInput{
		DeviceID: deviceID,
		UserID:   owner,
		Source:   source,
		Command:  "firmware_update",
		Data:     data,
		TraceID:  shared.StringField(req, "trace_id"),
		MarkSent: true,
	})
	if err != nil {
		return nil, err
	}
	_, err = mojingdb.DB().Exec(ctx, `
		update backend.devices
		set target_firmware_release_id = $2,
		    target_firmware_version = $3,
		    target_firmware_version_code = $4,
		    ota_status = 'sent',
		    last_ota_command_id = $5,
		    last_ota_error_code = null,
		    last_ota_error_message = null,
		    updated_at = now()
		where id = $1 and deleted = false
	`, deviceID, release["release_id"], release["version_name"], release["version_code"], command["command_id"])
	if err != nil {
		return nil, err
	}
	command["firmware_release_id"] = release["release_id"]
	command["device_id"] = deviceID
	command["version_name"] = release["version_name"]
	command["version_code"] = release["version_code"]
	return command, nil
}

func firmwareCommandSource(req g.Map) (string, error) {
	source := shared.FirstText(shared.StringField(req, "source"), "admin")
	switch source {
	case "app", "admin", "system", "vendor":
		return source, nil
	default:
		return "", shared.Fail(gcode.CodeInvalidParameter, "FIRMWARE_COMMAND_SOURCE_INVALID")
	}
}

func releaseMap(ctx context.Context, record gdb.Record) g.Map {
	downloadURL := stableFirmwareDownloadURL(ctx, record["release_id"].String())
	return g.Map{
		"release_id":              record["release_id"].String(),
		"hardware_model":          record["hardware_model"].String(),
		"firmware_channel":        record["firmware_channel"].String(),
		"version_code":            record["version_code"].Int(),
		"version_name":            record["version_name"].String(),
		"artifact_object_key":     record["artifact_object_key"].String(),
		"artifact_media_asset_id": record["artifact_media_asset_id"].String(),
		"download_url":            downloadURL,
		"file_md5":                record["checksum_md5"].String(),
		"checksum_sha256":         record["checksum_sha256"].String(),
		"file_size":               record["file_size_bytes"].Int64(),
		"release_notes":           record["release_notes"].String(),
	}
}
