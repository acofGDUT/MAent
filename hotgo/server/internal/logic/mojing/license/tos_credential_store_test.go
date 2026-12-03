package license

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/volcengine/ve-tos-golang-sdk/v2/tos"
)

func TestTOSLicenseCredentialObjectStorePutAndGet(t *testing.T) {
	client := &fakeTOSObjectClient{getContent: "license-content"}
	store := &tosLicenseCredentialObjectStore{client: client, bucket: "license-bucket"}
	if err := store.Put(context.Background(), "licenses/device.license", []byte("license-content")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if client.putBucket != "license-bucket" || client.putKey != "licenses/device.license" || client.putContent != "license-content" {
		t.Fatalf("put input = bucket %q key %q content %q", client.putBucket, client.putKey, client.putContent)
	}
	content, err := store.Get(context.Background(), "licenses/device.license")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if string(content) != "license-content" {
		t.Fatalf("content = %q", string(content))
	}
}

func TestTOSLicenseCredentialObjectStoreRejectsOversizedObject(t *testing.T) {
	store := &tosLicenseCredentialObjectStore{client: &fakeTOSObjectClient{}, bucket: "license-bucket"}
	if err := store.Put(context.Background(), "large.license", make([]byte, maxLicenseCredentialBytes+1)); err == nil {
		t.Fatal("Put oversized credential succeeded")
	}
}

type fakeTOSObjectClient struct {
	putBucket  string
	putKey     string
	putContent string
	getContent string
}

func (c *fakeTOSObjectClient) PutObjectV2(_ context.Context, input *tos.PutObjectV2Input) (*tos.PutObjectV2Output, error) {
	content, err := io.ReadAll(input.Content)
	if err != nil {
		return nil, err
	}
	c.putBucket = input.Bucket
	c.putKey = input.Key
	c.putContent = string(content)
	return &tos.PutObjectV2Output{}, nil
}

func (c *fakeTOSObjectClient) GetObjectV2(_ context.Context, _ *tos.GetObjectV2Input) (*tos.GetObjectV2Output, error) {
	return &tos.GetObjectV2Output{Content: io.NopCloser(strings.NewReader(c.getContent))}, nil
}
