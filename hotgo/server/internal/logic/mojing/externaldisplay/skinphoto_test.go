package externaldisplay

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSkinPhotoProcessUsesProductionProcessEndpoint(t *testing.T) {
	var requestBody map[string]interface{}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/crop" {
			t.Fatalf("must not call debug crop endpoint")
		}
		if r.URL.Path != "/api/process" {
			http.NotFound(w, r)
			return
		}
		if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
			t.Fatalf("Decode request body error = %v", err)
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"url":    "https://cdn.example/cropped-nose.jpg",
			"region": "鼻子",
			"size":   []int{336, 321},
		})
	}))
	defer upstream.Close()

	service := NewService(Dependencies{
		SkinPhoto: NewSkinPhotoHTTPClient(upstream.URL, upstream.Client()),
	})
	result, err := service.ProcessSkinPhoto(context.Background(), SkinPhotoProcessRequest{
		ImageURL: "https://cdn.example/original.jpg",
		Region:   "鼻子",
	})
	if err != nil {
		t.Fatalf("ProcessSkinPhoto() error = %v", err)
	}
	if requestBody["image_url"] != "https://cdn.example/original.jpg" || requestBody["region"] != "鼻子" {
		t.Fatalf("request body = %#v", requestBody)
	}
	if result.ImageURL != "https://cdn.example/cropped-nose.jpg" {
		t.Fatalf("ImageURL = %q", result.ImageURL)
	}
	if result.Region != "鼻子" || result.Width != 336 || result.Height != 321 {
		t.Fatalf("result = %#v", result)
	}

	body, _ := json.Marshal(result)
	if bytes.Contains(body, []byte("progress")) {
		t.Fatalf("response contains progress field: %s", body)
	}
}

func TestSkinPhotoProcessDefaultsToSupportedRegion(t *testing.T) {
	var requestBody map[string]interface{}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/process" {
			http.NotFound(w, r)
			return
		}
		if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
			t.Fatalf("Decode request body error = %v", err)
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"url":    "https://cdn.example/cropped-forehead.jpg",
			"region": defaultSkinPhotoRegion,
			"size":   []interface{}{json.Number("100"), json.Number("80")},
		})
	}))
	defer upstream.Close()

	service := NewService(Dependencies{
		SkinPhoto: NewSkinPhotoHTTPClient(upstream.URL, upstream.Client()),
	})
	result, err := service.ProcessSkinPhoto(context.Background(), SkinPhotoProcessRequest{
		ImageURL: "https://cdn.example/original.jpg",
	})
	if err != nil {
		t.Fatalf("ProcessSkinPhoto() error = %v", err)
	}
	if requestBody["region"] != defaultSkinPhotoRegion {
		t.Fatalf("region = %#v, want %q", requestBody["region"], defaultSkinPhotoRegion)
	}
	if result.Width != 100 || result.Height != 80 {
		t.Fatalf("result = %#v", result)
	}
}
