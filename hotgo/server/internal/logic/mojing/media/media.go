package media

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/google/uuid"
	"github.com/volcengine/ve-tos-golang-sdk/v2/tos"
	"github.com/volcengine/ve-tos-golang-sdk/v2/tos/enum"
	mojingauth "hotgo/internal/logic/mojing/auth"
	"hotgo/internal/logic/mojing/shared"
	"hotgo/internal/logic/mojinginfra/configutil"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/service"
)

type sMojingMedia struct{}

const maxAppMediaUploadBytes = 5 * 1024 * 1024

func init() {
	service.RegisterMojingMedia(New())
}

func New() service.IMojingMedia {
	return &sMojingMedia{}
}

func (s *sMojingMedia) CreateMediaAsset(ctx context.Context, req g.Map, meta service.MojingRequestContext) (g.Map, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return nil, err
	}
	deviceID := shared.StringField(req, "device_id")
	if deviceID != "" {
		if err := service.MojingDevice().EnsureDeviceBound(ctx, auth.UserID, deviceID); err != nil {
			return nil, err
		}
	}
	sourceType := shared.FirstText(shared.StringField(req, "source_type"), "app_upload")
	mediaType := shared.FirstText(shared.StringField(req, "media_type"), "image")
	objectKey := shared.StringField(req, "object_key")
	if objectKey == "" {
		objectKey = "uploads/" + auth.UserID + "/" + uuid.NewString()
	}
	mimeType := shared.FirstText(shared.StringField(req, "mime_type"), "application/octet-stream")
	uploadURL, err := s.presignedMediaURL(ctx, http.MethodPut, objectKey, mimeType)
	if err != nil {
		return nil, err
	}
	asset, err := s.createMediaAsset(ctx, service.MojingMediaAssetInput{
		UserID:       auth.UserID,
		DeviceID:     deviceID,
		SourceType:   sourceType,
		MediaType:    mediaType,
		ObjectKey:    objectKey,
		MimeType:     mimeType,
		ByteSize:     int64(shared.IntField(req, "byte_size")),
		Quality:      shared.StringField(req, "quality"),
		UploadStatus: "uploading",
		AccessPolicy: "owner_private",
	})
	if err != nil {
		return nil, err
	}
	return g.Map{
		"asset":      asset,
		"upload_url": uploadURL,
		"stable_url": asset["media_url"],
	}, nil
}

func (s *sMojingMedia) UploadMediaAsset(ctx context.Context, file *ghttp.UploadFile, req g.Map, meta service.MojingRequestContext) (g.Map, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return nil, err
	}
	if file == nil || file.FileHeader == nil {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "MEDIA_FILE_REQUIRED")
	}
	opened, err := file.FileHeader.Open()
	if err != nil {
		return nil, err
	}
	defer opened.Close()
	content, err := io.ReadAll(io.LimitReader(opened, maxAppMediaUploadBytes+1))
	if err != nil {
		return nil, err
	}
	if len(content) == 0 {
		return nil, errors.New("uploaded media file is empty")
	}
	if len(content) > maxAppMediaUploadBytes {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "MEDIA_FILE_TOO_LARGE")
	}
	mimeType := http.DetectContentType(content)
	extension := ""
	switch mimeType {
	case "image/jpeg":
		extension = ".jpg"
	case "image/png":
		extension = ".png"
	case "image/webp":
		extension = ".webp"
	default:
		return nil, shared.Fail(gcode.CodeInvalidParameter, "MEDIA_IMAGE_FORMAT_UNSUPPORTED")
	}
	objectKey := "app-chat/" + auth.UserID + "/" + uuid.NewString() + extension
	config, client, err := captureTOSClient(ctx)
	if err != nil {
		return nil, err
	}
	if _, err = client.PutObjectV2(ctx, &tos.PutObjectV2Input{
		PutObjectBasicInput: tos.PutObjectBasicInput{
			Bucket:        config.VolcTOS.PhotoBucket,
			Key:           objectKey,
			ContentLength: int64(len(content)),
			ContentType:   mimeType,
		},
		Content: bytes.NewReader(content),
	}); err != nil {
		return nil, err
	}
	asset, err := s.createMediaAsset(ctx, service.MojingMediaAssetInput{
		UserID:       auth.UserID,
		SourceType:   shared.FirstText(shared.StringField(req, "source_type"), "app_chat_upload"),
		MediaType:    "image",
		ObjectKey:    objectKey,
		MimeType:     mimeType,
		ByteSize:     int64(len(content)),
		UploadStatus: "uploaded",
		AccessPolicy: "owner_private",
	})
	if err != nil {
		return nil, err
	}
	return g.Map{"asset": asset, "stable_url": asset["media_url"]}, nil
}

func (s *sMojingMedia) CompleteMediaAsset(ctx context.Context, assetID string, meta service.MojingRequestContext) (g.Map, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return nil, err
	}
	asset, err := s.mediaAsset(ctx, assetID)
	if err != nil {
		return nil, err
	}
	if owner := g.NewVar(asset["user_id"]).String(); owner != auth.UserID {
		return nil, shared.Fail(gcode.CodeNotAuthorized, "MEDIA_FORBIDDEN")
	}
	if _, err = mojingdb.DB().Exec(ctx, `
		update backend.media_assets
		set upload_status='uploaded', uploaded_at=coalesce(uploaded_at,now()), updated_at=now()
		where id=$1 and user_id=$2::uuid and deleted=false
	`, assetID, auth.UserID); err != nil {
		return nil, err
	}
	downloadURL, err := s.MediaDownloadURL(ctx, assetID)
	if err != nil {
		return nil, err
	}
	return g.Map{"asset_id": assetID, "stable_url": asset["media_url"], "download_url": downloadURL, "upload_status": "uploaded"}, nil
}

func (s *sMojingMedia) CreateMediaAssetInternal(ctx context.Context, in service.MojingMediaAssetInput) (g.Map, error) {
	return s.createMediaAsset(ctx, in)
}

func (s *sMojingMedia) MediaAsset(ctx context.Context, assetID string) (g.Map, error) {
	return s.mediaAsset(ctx, assetID)
}

func (s *sMojingMedia) GetMediaAsset(ctx context.Context, assetID string, meta service.MojingRequestContext) (g.Map, error) {
	auth, err := mojingauth.AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return nil, err
	}
	asset, err := s.mediaAsset(ctx, assetID)
	if err != nil {
		return nil, err
	}
	if owner := g.NewVar(asset["user_id"]).String(); owner != "" && owner != auth.UserID {
		return nil, shared.Fail(gcode.CodeNotAuthorized, "MEDIA_FORBIDDEN")
	}
	return asset, nil
}

func (s *sMojingMedia) PublicMediaAsset(ctx context.Context, assetID string) (g.Map, error) {
	asset, err := s.mediaAsset(ctx, assetID)
	if err != nil {
		return nil, err
	}
	return g.Map{
		"asset_id":    asset["asset_id"],
		"media_type":  asset["media_type"],
		"object_key":  asset["object_key"],
		"mime_type":   asset["mime_type"],
		"media_url":   asset["media_url"],
		"stable":      true,
		"access_note": "stable media URL; binary serving can be backed by object storage",
	}, nil
}

func (s *sMojingMedia) MediaDownloadURL(ctx context.Context, assetID string) (string, error) {
	asset, err := s.mediaAsset(ctx, assetID)
	if err != nil {
		return "", err
	}
	if g.NewVar(asset["upload_status"]).String() != "uploaded" {
		return "", shared.Fail(gcode.CodeNotFound, "MEDIA_NOT_READY")
	}
	return s.presignedMediaURL(ctx, http.MethodGet, g.NewVar(asset["object_key"]).String(), "")
}

func (s *sMojingMedia) StableMediaURLByObjectKey(ctx context.Context, userID, objectKey string) (string, error) {
	userID = strings.TrimSpace(userID)
	objectKey = strings.TrimLeft(strings.TrimSpace(objectKey), "/")
	if userID == "" || objectKey == "" {
		return "", shared.Fail(gcode.CodeInvalidParameter, "MEDIA_OBJECT_KEY_REQUIRED")
	}
	record, err := mojingdb.DB().GetOne(ctx, `
		select media_url
		from backend.media_assets
		where user_id = $1
		  and object_key = $2
		  and upload_status = 'uploaded'
		  and deleted = false
		order by created_at desc
		limit 1
	`, userID, objectKey)
	if err != nil {
		return "", err
	}
	if record.IsEmpty() {
		return "", shared.Fail(gcode.CodeNotFound, "MEDIA_NOT_FOUND")
	}
	return record["media_url"].String(), nil
}

func (s *sMojingMedia) presignedMediaURL(ctx context.Context, method, objectKey, mimeType string) (string, error) {
	config, client, err := captureTOSClient(ctx)
	if err != nil {
		return "", err
	}
	ttl := config.VolcTOS.PresignTTLSeconds
	if ttl <= 0 {
		ttl = 300
	}
	input := &tos.PreSignedURLInput{
		HTTPMethod: enum.HttpMethodType(method),
		Bucket:     config.VolcTOS.PhotoBucket,
		Key:        strings.TrimLeft(objectKey, "/"),
		Expires:    int64(ttl),
	}
	if method == http.MethodPut && mimeType != "" {
		input.Header = map[string]string{"Content-Type": mimeType}
	}
	result, err := client.PreSignedURL(input)
	if err != nil {
		return "", err
	}
	return result.SignedUrl, nil
}

func (s *sMojingMedia) createMediaAsset(ctx context.Context, in service.MojingMediaAssetInput) (g.Map, error) {
	assetID := uuid.NewString()
	if in.UploadStatus == "" {
		in.UploadStatus = "uploaded"
	}
	if in.AccessPolicy == "" {
		in.AccessPolicy = "owner_private"
	}
	mediaURL := configutil.StableMediaURL(ctx, assetID)
	if _, err := mojingdb.DB().Exec(ctx, `
		insert into backend.media_assets
		  (id, user_id, device_id, source_command_id, source_type, media_type, object_key, media_url,
		   mime_type, byte_size, quality, upload_status, access_policy, uploaded_at)
		values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,case when $12 = 'uploaded' then now() else null end)
	`, assetID, shared.NullText(in.UserID), shared.NullText(in.DeviceID), shared.NullText(in.SourceCommandID), in.SourceType, in.MediaType, in.ObjectKey, mediaURL, shared.NullText(in.MimeType), shared.NullablePositiveInt64(in.ByteSize), shared.NullText(in.Quality), in.UploadStatus, in.AccessPolicy); err != nil {
		return nil, err
	}
	return g.Map{
		"asset_id":      assetID,
		"user_id":       in.UserID,
		"device_id":     in.DeviceID,
		"source_type":   in.SourceType,
		"media_type":    in.MediaType,
		"object_key":    in.ObjectKey,
		"media_url":     mediaURL,
		"external_url":  in.ExternalURL,
		"mime_type":     in.MimeType,
		"byte_size":     in.ByteSize,
		"upload_status": in.UploadStatus,
		"access_policy": in.AccessPolicy,
	}, nil
}

func (s *sMojingMedia) mediaAsset(ctx context.Context, assetID string) (g.Map, error) {
	record, err := mojingdb.DB().GetOne(ctx, `
		select user_id::text as user_id, device_id::text as device_id, source_command_id::text as source_command_id,
		       source_type, media_type, object_key, media_url, mime_type, byte_size, upload_status, access_policy
		from backend.media_assets
		where id = $1 and deleted = false
	`, assetID)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotFound, "MEDIA_NOT_FOUND")
	}
	return g.Map{
		"asset_id":          assetID,
		"user_id":           record["user_id"].String(),
		"device_id":         record["device_id"].String(),
		"source_command_id": record["source_command_id"].String(),
		"source_type":       record["source_type"].String(),
		"media_type":        record["media_type"].String(),
		"object_key":        record["object_key"].String(),
		"media_url":         record["media_url"].String(),
		"mime_type":         record["mime_type"].String(),
		"byte_size":         shared.NilIfEmpty(record["byte_size"]),
		"upload_status":     record["upload_status"].String(),
		"access_policy":     record["access_policy"].String(),
	}, nil
}
