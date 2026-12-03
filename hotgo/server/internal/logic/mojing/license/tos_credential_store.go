package license

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/volcengine/ve-tos-golang-sdk/v2/tos"
	"hotgo/internal/model/mojingconfig"
)

const maxLicenseCredentialBytes = 1024 * 1024

type licenseCredentialObjectStore interface {
	Put(ctx context.Context, objectKey string, content []byte) error
	Get(ctx context.Context, objectKey string) ([]byte, error)
}

type tosObjectClient interface {
	PutObjectV2(ctx context.Context, input *tos.PutObjectV2Input) (*tos.PutObjectV2Output, error)
	GetObjectV2(ctx context.Context, input *tos.GetObjectV2Input) (*tos.GetObjectV2Output, error)
}

type tosLicenseCredentialObjectStore struct {
	client tosObjectClient
	bucket string
}

func (s *tosLicenseCredentialObjectStore) Put(ctx context.Context, objectKey string, content []byte) error {
	if len(content) == 0 {
		return errors.New("license credential is empty")
	}
	if len(content) > maxLicenseCredentialBytes {
		return fmt.Errorf("license credential exceeds %d bytes", maxLicenseCredentialBytes)
	}
	_, err := s.client.PutObjectV2(ctx, &tos.PutObjectV2Input{
		PutObjectBasicInput: tos.PutObjectBasicInput{
			Bucket:        s.bucket,
			Key:           objectKey,
			ContentLength: int64(len(content)),
			ContentType:   "application/octet-stream",
		},
		Content: bytes.NewReader(content),
	})
	return err
}

func (s *tosLicenseCredentialObjectStore) Get(ctx context.Context, objectKey string) ([]byte, error) {
	output, err := s.client.GetObjectV2(ctx, &tos.GetObjectV2Input{Bucket: s.bucket, Key: objectKey})
	if err != nil {
		return nil, err
	}
	if output == nil || output.Content == nil {
		return nil, errors.New("TOS returned an empty license credential body")
	}
	defer output.Content.Close()
	content, err := io.ReadAll(io.LimitReader(output.Content, maxLicenseCredentialBytes+1))
	if err != nil {
		return nil, err
	}
	if len(content) > maxLicenseCredentialBytes {
		return nil, fmt.Errorf("license credential exceeds %d bytes", maxLicenseCredentialBytes)
	}
	return content, nil
}

var licenseCredentialObjectStoreMu sync.RWMutex
var licenseCredentialObjectStoreOverride licenseCredentialObjectStore
var licenseCredentialObjectStoreOverrideSet bool

func SetLicenseCredentialObjectStoreForTest(store licenseCredentialObjectStore) func() {
	licenseCredentialObjectStoreMu.Lock()
	previous := licenseCredentialObjectStoreOverride
	previousSet := licenseCredentialObjectStoreOverrideSet
	licenseCredentialObjectStoreOverride = store
	licenseCredentialObjectStoreOverrideSet = true
	licenseCredentialObjectStoreMu.Unlock()
	return func() {
		licenseCredentialObjectStoreMu.Lock()
		licenseCredentialObjectStoreOverride = previous
		licenseCredentialObjectStoreOverrideSet = previousSet
		licenseCredentialObjectStoreMu.Unlock()
	}
}

func configuredLicenseCredentialObjectStore(ctx context.Context) (licenseCredentialObjectStore, error) {
	licenseCredentialObjectStoreMu.RLock()
	override := licenseCredentialObjectStoreOverride
	overrideSet := licenseCredentialObjectStoreOverrideSet
	licenseCredentialObjectStoreMu.RUnlock()
	if overrideSet {
		if override == nil {
			return nil, errors.New("license credential object store is disabled")
		}
		return override, nil
	}

	config, err := mojingconfig.Load(ctx)
	if err != nil {
		return nil, err
	}
	tosConfig := config.VolcTOS
	if !tosConfig.Enabled {
		return nil, errors.New("mojing.volcTos is disabled")
	}
	endpoint := strings.TrimSpace(tosConfig.Endpoint)
	region := strings.TrimSpace(tosConfig.Region)
	bucket := strings.TrimSpace(tosConfig.LicenseBucket)
	if bucket == "" {
		bucket = strings.TrimSpace(tosConfig.FirmwareBucket)
	}
	accessKey := resolveConfiguredSecret(tosConfig.AccessKeyRef)
	secretKey := resolveConfiguredSecret(tosConfig.SecretKeyRef)
	switch {
	case endpoint == "":
		return nil, errors.New("mojing.volcTos.endpoint is empty")
	case region == "":
		return nil, errors.New("mojing.volcTos.region is empty")
	case bucket == "":
		return nil, errors.New("mojing.volcTos.licenseBucket and firmwareBucket are empty")
	case accessKey == "":
		return nil, errors.New("mojing.volcTos.accessKeyRef is unresolved")
	case secretKey == "":
		return nil, errors.New("mojing.volcTos.secretKeyRef is unresolved")
	}
	client, err := tos.NewClientV2(endpoint,
		tos.WithRegion(region),
		tos.WithCredentials(tos.NewStaticCredentials(accessKey, secretKey)),
	)
	if err != nil {
		return nil, err
	}
	return &tosLicenseCredentialObjectStore{client: client, bucket: bucket}, nil
}
