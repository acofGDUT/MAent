package media

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	"github.com/volcengine/ve-tos-golang-sdk/v2/tos"
	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/model/mojingconfig"
)

func (s *sMojingMedia) PrepareCaptureUpload(ctx context.Context, commandRecordID, commandID, deviceID, userID, quality string) (g.Map, error) {
	config, client, err := captureTOSClient(ctx)
	if err != nil {
		return nil, err
	}
	objectKey := "hardware/capture/" + deviceID + "/" + commandID + ".jpg"
	ttl := config.VolcTOS.PresignTTLSeconds
	if ttl <= 0 {
		ttl = 300
	}
	upload, err := client.PreSignedURL(&tos.PreSignedURLInput{
		HTTPMethod: http.MethodPut, Bucket: config.VolcTOS.PhotoBucket, Key: objectKey, Expires: int64(ttl),
		Header: map[string]string{"Content-Type": "image/jpeg"},
	})
	if err != nil {
		return nil, err
	}
	assetID := uuid.NewString()
	stableURL := stableCaptureURL(config, commandID)
	_, err = mojingdb.DB().Exec(ctx, `
		insert into backend.media_assets
		  (id,user_id,device_id,source_command_id,source_type,media_type,object_key,media_url,mime_type,quality,upload_status,access_policy)
		values ($1,$2,$3,$4,'hardware_capture','image',$5,$6,'image/jpeg',$7,'uploading','agent_internal')
	`, assetID, shared.NullText(userID), deviceID, commandRecordID, objectKey, stableURL, shared.NullText(quality))
	if err != nil {
		return nil, err
	}
	return g.Map{"asset_id": assetID, "object_key": objectKey, "upload_url": upload.SignedUrl, "photo_url": stableURL}, nil
}

func (s *sMojingMedia) CompleteCapture(ctx context.Context, commandRecordID string) (g.Map, error) {
	record, err := mojingdb.DB().GetOne(ctx, `
		update backend.media_assets
		set upload_status='uploaded', uploaded_at=now(), updated_at=now()
		where source_command_id=$1 and source_type='hardware_capture' and deleted=false
		returning id::text as asset_id, object_key, media_url
	`, commandRecordID)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotFound, "CAPTURE_MEDIA_NOT_FOUND")
	}
	return g.Map{"asset_id": record["asset_id"].String(), "object_key": record["object_key"].String(), "photo_url": record["media_url"].String()}, nil
}

func (s *sMojingMedia) CaptureDownloadURL(ctx context.Context, commandID string) (string, error) {
	record, err := mojingdb.DB().GetOne(ctx, `
		select ma.object_key
		from backend.media_assets ma
		join backend.device_commands dc on dc.id=ma.source_command_id and dc.deleted=false
		where dc.command_id=$1 and dc.status='ack_success' and ma.upload_status='uploaded' and ma.deleted=false
	`, commandID)
	if err != nil {
		return "", err
	}
	if record.IsEmpty() {
		return "", shared.Fail(gcode.CodeNotFound, "CAPTURE_MEDIA_NOT_READY")
	}
	config, client, err := captureTOSClient(ctx)
	if err != nil {
		return "", err
	}
	download, err := client.PreSignedURL(&tos.PreSignedURLInput{
		HTTPMethod: http.MethodGet, Bucket: config.VolcTOS.PhotoBucket, Key: record["object_key"].String(), Expires: 300,
	})
	if err != nil {
		return "", err
	}
	return download.SignedUrl, nil
}

func captureTOSClient(ctx context.Context) (*mojingconfig.Config, *tos.ClientV2, error) {
	config, err := mojingconfig.Load(ctx)
	if err != nil {
		return nil, nil, err
	}
	c := config.VolcTOS
	accessKey := captureSecret(c.AccessKeyRef)
	secretKey := captureSecret(c.SecretKeyRef)
	if !c.Enabled || strings.TrimSpace(c.Endpoint) == "" || strings.TrimSpace(c.Region) == "" || strings.TrimSpace(c.PhotoBucket) == "" || accessKey == "" || secretKey == "" {
		return nil, nil, errors.New("photo TOS configuration is incomplete")
	}
	client, err := tos.NewClientV2(c.Endpoint, tos.WithRegion(c.Region), tos.WithCredentials(tos.NewStaticCredentials(accessKey, secretKey)))
	if err != nil {
		return nil, nil, err
	}
	return &config, client, nil
}

func captureSecret(value string) string {
	value = strings.Trim(strings.TrimSpace(value), `"`)
	switch {
	case strings.HasPrefix(value, "literal://"):
		return strings.TrimPrefix(value, "literal://")
	case strings.HasPrefix(value, "env://"):
		return os.Getenv(strings.TrimPrefix(value, "env://"))
	default:
		return value
	}
}

func stableCaptureURL(config *mojingconfig.Config, commandID string) string {
	base := strings.TrimRight(strings.TrimSpace(config.Runtime.StableMediaBaseURL), "/")
	base = strings.TrimSuffix(base, "/media/assets")
	if base == "" {
		base = strings.TrimRight(strings.TrimSpace(config.Public.BaseURL), "/")
	}
	return base + "/media/captures/" + commandID
}
