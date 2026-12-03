package firmware

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/volcengine/ve-tos-golang-sdk/v2/tos"
	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/model/mojingconfig"
)

const maxFirmwareArtifactBytes = 64 << 20

var safeArtifactSegment = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

type firmwareArtifactStore interface {
	Put(ctx context.Context, objectKey string, content []byte) error
	Delete(ctx context.Context, objectKey string) error
	DownloadURL(ctx context.Context, objectKey string, expiresSeconds int64) (string, error)
}

type firmwareTOSClient interface {
	PutObjectV2(context.Context, *tos.PutObjectV2Input) (*tos.PutObjectV2Output, error)
	DeleteObjectV2(context.Context, *tos.DeleteObjectV2Input) (*tos.DeleteObjectV2Output, error)
	PreSignedURL(*tos.PreSignedURLInput) (*tos.PreSignedURLOutput, error)
}

type tosFirmwareArtifactStore struct {
	client firmwareTOSClient
	bucket string
}

func (s *tosFirmwareArtifactStore) Put(ctx context.Context, objectKey string, content []byte) error {
	_, err := s.client.PutObjectV2(ctx, &tos.PutObjectV2Input{
		PutObjectBasicInput: tos.PutObjectBasicInput{
			Bucket: s.bucket, Key: objectKey, ContentLength: int64(len(content)), ContentType: "application/octet-stream",
		},
		Content: bytes.NewReader(content),
	})
	return err
}

func (s *tosFirmwareArtifactStore) Delete(ctx context.Context, objectKey string) error {
	_, err := s.client.DeleteObjectV2(ctx, &tos.DeleteObjectV2Input{Bucket: s.bucket, Key: objectKey})
	return err
}

func (s *tosFirmwareArtifactStore) DownloadURL(_ context.Context, objectKey string, expiresSeconds int64) (string, error) {
	out, err := s.client.PreSignedURL(&tos.PreSignedURLInput{
		HTTPMethod: http.MethodGet, Bucket: s.bucket, Key: objectKey, Expires: expiresSeconds,
	})
	if err != nil {
		return "", err
	}
	return out.SignedUrl, nil
}

var firmwareArtifactStoreMu sync.RWMutex
var firmwareArtifactStoreOverride firmwareArtifactStore
var firmwareArtifactStoreOverrideSet bool

func SetFirmwareArtifactStoreForTest(store firmwareArtifactStore) func() {
	firmwareArtifactStoreMu.Lock()
	previous, previousSet := firmwareArtifactStoreOverride, firmwareArtifactStoreOverrideSet
	firmwareArtifactStoreOverride, firmwareArtifactStoreOverrideSet = store, true
	firmwareArtifactStoreMu.Unlock()
	return func() {
		firmwareArtifactStoreMu.Lock()
		firmwareArtifactStoreOverride, firmwareArtifactStoreOverrideSet = previous, previousSet
		firmwareArtifactStoreMu.Unlock()
	}
}

func configuredFirmwareArtifactStore(ctx context.Context) (firmwareArtifactStore, error) {
	firmwareArtifactStoreMu.RLock()
	override, overrideSet := firmwareArtifactStoreOverride, firmwareArtifactStoreOverrideSet
	firmwareArtifactStoreMu.RUnlock()
	if overrideSet {
		if override == nil {
			return nil, errors.New("firmware artifact store is disabled")
		}
		return override, nil
	}
	config, err := mojingconfig.Load(ctx)
	if err != nil {
		return nil, err
	}
	c := config.VolcTOS
	accessKey, secretKey := resolveArtifactSecret(c.AccessKeyRef), resolveArtifactSecret(c.SecretKeyRef)
	if !c.Enabled || strings.TrimSpace(c.Endpoint) == "" || strings.TrimSpace(c.Region) == "" || strings.TrimSpace(c.FirmwareBucket) == "" || accessKey == "" || secretKey == "" {
		return nil, errors.New("firmware TOS configuration is incomplete")
	}
	client, err := tos.NewClientV2(c.Endpoint, tos.WithRegion(c.Region), tos.WithCredentials(tos.NewStaticCredentials(accessKey, secretKey)))
	if err != nil {
		return nil, err
	}
	return &tosFirmwareArtifactStore{client: client, bucket: strings.TrimSpace(c.FirmwareBucket)}, nil
}

func resolveArtifactSecret(value string) string {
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

func (s *sMojingFirmware) PublishArtifact(ctx context.Context, req g.Map) (g.Map, error) {
	content, ok := req["artifact_content"].([]byte)
	if !ok || len(content) == 0 || len(content) > maxFirmwareArtifactBytes {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "FIRMWARE_FILE_SIZE_INVALID")
	}
	hardwareModel := shared.FirstText(shared.StringField(req, "hardware_model"), "mojing_mirror_v1")
	channel := shared.FirstText(shared.StringField(req, "firmware_channel"), "stable")
	versionName := shared.StringField(req, "version_name")
	filename := filepath.Base(shared.StringField(req, "filename"))
	if filename == "." || filename == "" {
		filename = "firmware.tar"
	}
	for _, segment := range []string{hardwareModel, channel, versionName, filename} {
		if !safeArtifactSegment.MatchString(segment) {
			return nil, shared.Fail(gcode.CodeInvalidParameter, "FIRMWARE_RELEASE_INVALID")
		}
	}
	md5Sum, sha256Sum := md5.Sum(content), sha256.Sum256(content)
	md5Hex, sha256Hex := hex.EncodeToString(md5Sum[:]), hex.EncodeToString(sha256Sum[:])
	objectKey := strings.Join([]string{"firmware", hardwareModel, channel, versionName, sha256Hex[:12] + "-" + filename}, "/")
	store, err := configuredFirmwareArtifactStore(ctx)
	if err != nil {
		return nil, err
	}
	if err := store.Put(ctx, objectKey, content); err != nil {
		return nil, err
	}
	publishReq := g.Map{
		"hardware_model": hardwareModel, "firmware_channel": channel,
		"version_name": versionName, "version_code": shared.IntField(req, "version_code"),
		"artifact_object_key": objectKey, "file_size": len(content), "file_md5": md5Hex,
		"checksum_sha256": sha256Hex, "release_notes": shared.StringField(req, "release_notes"),
		"set_latest": g.NewVar(req["set_latest"]).Bool(),
	}
	release, err := s.PublishRelease(ctx, publishReq)
	if err != nil {
		_ = store.Delete(ctx, objectKey)
		return nil, err
	}
	release["file_size"] = len(content)
	release["file_md5"] = md5Hex
	release["checksum_sha256"] = sha256Hex
	release["download_url"] = stableFirmwareDownloadURL(ctx, shared.StringField(release, "release_id"))
	return release, nil
}

func (s *sMojingFirmware) FirmwareDownloadURL(ctx context.Context, releaseID string) (string, error) {
	record, err := mojingdb.DB().GetOne(ctx, `
		select fr.artifact_object_key
		from backend.firmware_releases fr
		left join backend.media_assets ma on ma.id=fr.artifact_media_asset_id and ma.deleted=false
		where fr.id=$1 and fr.release_status='released' and fr.deleted=false
		  and (fr.artifact_media_asset_id is null or ma.upload_status='uploaded')
	`, releaseID)
	if err != nil {
		return "", err
	}
	if record.IsEmpty() {
		return "", shared.Fail(gcode.CodeNotFound, "FIRMWARE_RELEASE_NOT_FOUND")
	}
	store, err := configuredFirmwareArtifactStore(ctx)
	if err != nil {
		return "", err
	}
	return store.DownloadURL(ctx, record["artifact_object_key"].String(), 3600)
}

func stableFirmwareDownloadURL(ctx context.Context, releaseID string) string {
	config, err := mojingconfig.Load(ctx)
	if err == nil {
		if parsed, parseErr := url.Parse(strings.TrimSpace(config.Runtime.StableMediaBaseURL)); parseErr == nil && parsed.Scheme != "" && parsed.Host != "" {
			return parsed.Scheme + "://" + parsed.Host + "/api/mojing/firmware/releases/" + releaseID + "/download"
		}
	}
	return "/api/mojing/firmware/releases/" + releaseID + "/download"
}
