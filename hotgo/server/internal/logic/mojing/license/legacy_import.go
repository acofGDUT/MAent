package license

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
)

type ExistingCredentialImportInput struct {
	DeviceID           string
	Provider           string
	ProductNo          string
	ProviderDeviceID   string
	LicenseType        string
	ProviderDeviceType string
	Source             string
	TraceID            string
	ExpectedSHA256     string
	Content            []byte
}

// ImportExistingCredential moves an already activated, device-bound License
// into HotGo's managed TOS and database flow without calling the provider again.
func ImportExistingCredential(ctx context.Context, in ExistingCredentialImportInput) (g.Map, error) {
	in.DeviceID = strings.TrimSpace(in.DeviceID)
	in.Provider = strings.TrimSpace(in.Provider)
	in.ProductNo = strings.TrimSpace(in.ProductNo)
	in.ProviderDeviceID = strings.TrimSpace(in.ProviderDeviceID)
	in.LicenseType = strings.TrimSpace(in.LicenseType)
	in.ProviderDeviceType = strings.TrimSpace(in.ProviderDeviceType)
	in.Source = strings.TrimSpace(in.Source)
	in.TraceID = strings.TrimSpace(in.TraceID)
	in.ExpectedSHA256 = strings.ToLower(strings.TrimSpace(in.ExpectedSHA256))
	if in.DeviceID == "" || in.Source == "" || in.ExpectedSHA256 == "" {
		return nil, errors.New("device id, migration source and expected SHA-256 are required")
	}
	if len(in.Content) == 0 || len(in.Content) > maxLicenseCredentialBytes {
		return nil, fmt.Errorf("license credential size must be between 1 and %d bytes", maxLicenseCredentialBytes)
	}
	digest := sha256.Sum256(in.Content)
	sourceSHA256 := hex.EncodeToString(digest[:])
	if sourceSHA256 != in.ExpectedSHA256 {
		return nil, fmt.Errorf("license credential SHA-256 mismatch: got %s", sourceSHA256)
	}
	licenseFile, err := normalizeVolcRTCLicenseFile(in.Content)
	if err != nil {
		return nil, err
	}
	licenseDigest := sha256.Sum256(licenseFile)
	licenseSHA256 := hex.EncodeToString(licenseDigest[:])

	record, err := mojingdb.DB().GetOne(ctx, `
		select device_code, coalesce(hardware_fingerprint_hint, '') as hardware_fingerprint_hint
		from backend.devices
		where id=$1 and deleted=false
	`, in.DeviceID)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, errors.New("device not found")
	}
	if in.Provider == "" {
		in.Provider = "volc_rtc"
	}
	if in.ProductNo == "" {
		in.ProductNo = record["device_code"].String()
	}
	if in.ProviderDeviceID == "" {
		in.ProviderDeviceID = record["hardware_fingerprint_hint"].String()
	}
	if in.ProviderDeviceID == "" {
		return nil, errors.New("provider device id is required")
	}
	if in.LicenseType == "" {
		in.LicenseType = "release"
	}
	if in.ProviderDeviceType == "" {
		in.ProviderDeviceType = "aigcBasic"
	}

	credential := volcRTCLicenseCredentialResult{}
	existing, err := mojingdb.DB().GetOne(ctx, `
		select credential_object_key, credential_media_asset_id::text as credential_media_asset_id
		from backend.device_licenses
		where device_id=$1 and license_provider=$2 and deleted=false
	`, in.DeviceID, in.Provider)
	if err != nil {
		return nil, err
	}
	if !existing.IsEmpty() {
		objectKey := strings.TrimSpace(existing["credential_object_key"].String())
		mediaAssetID := strings.TrimSpace(existing["credential_media_asset_id"].String())
		if objectKey != "" && mediaAssetID != "" {
			store, storeErr := configuredLicenseCredentialObjectStore(ctx)
			if storeErr != nil {
				return nil, storeErr
			}
			storedContent, getErr := store.Get(ctx, objectKey)
			if getErr == nil {
				if bytes.Equal(storedContent, licenseFile) {
					credential = volcRTCLicenseCredentialResult{ObjectKey: objectKey, MediaAssetID: mediaAssetID}
				} else {
					storedLicenseFile, normalizeErr := normalizeVolcRTCLicenseFile(storedContent)
					if normalizeErr != nil || !bytes.Equal(storedLicenseFile, licenseFile) {
						storedDigest := sha256.Sum256(storedContent)
						return nil, fmt.Errorf("existing HotGo License credential SHA-256 differs: got %s", hex.EncodeToString(storedDigest[:]))
					}
					// The existing object is the same License in the legacy decoded-JSON
					// representation. Store a new SDK-readable Base64 text object below.
				}
			}
		}
	}
	if credential.ObjectKey == "" {
		credential, err = (defaultVolcRTCLicenseCredentialStore{}).StoreLicenseCredential(ctx, volcRTCLicenseCredentialInput{
			DeviceID:         in.DeviceID,
			ProductNo:        in.ProductNo,
			ProviderDeviceID: in.ProviderDeviceID,
			Content:          licenseFile,
			TraceID:          in.TraceID,
		})
		if err != nil {
			return nil, err
		}
	}
	s := &sMojingLicense{}
	err = s.storeProviderSuccess(ctx, in.DeviceID, in.Provider, g.Map{"trace_id": in.TraceID}, LicenseProviderResult{
		ProductNo:              in.ProductNo,
		ProviderDeviceID:       in.ProviderDeviceID,
		LicenseType:            in.LicenseType,
		ProviderDeviceType:     in.ProviderDeviceType,
		CredentialObjectKey:    credential.ObjectKey,
		CredentialMediaAssetID: credential.MediaAssetID,
		ProviderPayload: g.Map{
			"migration_source":           in.Source,
			"provider_activation_reused": true,
			"source_license_size":        len(in.Content),
			"source_license_sha256":      sourceSHA256,
			"license_size":               len(licenseFile),
			"license_sha256":             licenseSHA256,
		},
	}, false)
	if err != nil {
		return nil, err
	}
	return s.LicenseStatus(ctx, in.DeviceID, in.Provider)
}
