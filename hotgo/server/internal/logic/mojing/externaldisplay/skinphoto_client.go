package externaldisplay

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const defaultSkinPhotoRegion = "额头"

type SkinPhotoClient interface {
	Process(ctx context.Context, req SkinPhotoProcessServiceRequest) (*SkinPhotoProcessServiceResult, error)
}

type SkinPhotoProcessServiceRequest struct {
	ImageURL string
	Region   string
}

type SkinPhotoProcessServiceResult struct {
	URL    string
	Region string
	Size   int
	Width  int
	Height int
}

type skinPhotoHTTPClient struct {
	baseURL string
	client  *http.Client
}

func NewSkinPhotoHTTPClient(baseURL string, client *http.Client) SkinPhotoClient {
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	return &skinPhotoHTTPClient{
		baseURL: normalizedBaseURL(baseURL),
		client:  client,
	}
}

func (c *skinPhotoHTTPClient) Process(ctx context.Context, req SkinPhotoProcessServiceRequest) (*SkinPhotoProcessServiceResult, error) {
	if c.baseURL == "" {
		return nil, errExternalServiceUnavailable("SKIN_PHOTO_BASE_URL_REQUIRED")
	}
	imageURL := strings.TrimSpace(req.ImageURL)
	if imageURL == "" {
		return nil, errInvalidRequest("SKIN_PHOTO_IMAGE_URL_REQUIRED")
	}
	region := firstNonEmpty(strings.TrimSpace(req.Region), defaultSkinPhotoRegion)
	body, _ := json.Marshal(map[string]string{
		"image_url": imageURL,
		"region":    region,
	})
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/process", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, errExternalServiceFailed("SKIN_PHOTO_REQUEST_FAILED", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnprocessableEntity {
		return nil, errExternalServiceFailed("SKIN_PHOTO_NO_FACE", fmt.Errorf("status %d", resp.StatusCode))
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, errExternalServiceFailed("SKIN_PHOTO_BAD_STATUS", fmt.Errorf("status %d", resp.StatusCode))
	}
	var raw map[string]interface{}
	decoder := json.NewDecoder(resp.Body)
	decoder.UseNumber()
	if err := decoder.Decode(&raw); err != nil {
		return nil, errExternalServiceFailed("SKIN_PHOTO_BAD_JSON", err)
	}
	return &SkinPhotoProcessServiceResult{
		URL:    firstString(raw, "url", "image_url", "imageUrl"),
		Region: firstString(raw, "region"),
		Size:   firstInt(raw, "size"),
		Width:  skinPhotoSizeAt(raw, 0),
		Height: skinPhotoSizeAt(raw, 1),
	}, nil
}

func skinPhotoSizeAt(raw map[string]interface{}, index int) int {
	size := firstArray(raw, "size")
	if index < 0 || index >= len(size) {
		return 0
	}
	return firstInt(map[string]interface{}{"value": size[index]}, "value")
}
