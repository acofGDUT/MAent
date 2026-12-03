package externaldisplay

import "testing"

func TestRadarDimensionsComeFromDeepResearchRenderView(t *testing.T) {
	dimensions := radarDimensionsFromOverview(map[string]interface{}{
		"radarDimensions": []interface{}{
			map[string]interface{}{"name": "匀净度", "score": 90},
			map[string]interface{}{"name": "水油平衡", "score": 80},
		},
	})

	if len(dimensions) != 2 {
		t.Fatalf("len(dimensions) = %d, want 2", len(dimensions))
	}
	if dimensions[0]["name"] != "匀净度" {
		t.Fatalf("first dimension = %#v", dimensions[0])
	}
}

func TestSignedTOSObjectKeyExtractsDurableObjectKey(t *testing.T) {
	rawURL := "https://mojing-device-photo.tos-cn-guangzhou.volces.com/app-chat/user-1/photo.jpg?X-Tos-Algorithm=TOS4-HMAC-SHA256&X-Tos-Signature=expired"
	if got := signedTOSObjectKey(rawURL); got != "app-chat/user-1/photo.jpg" {
		t.Fatalf("signedTOSObjectKey() = %q", got)
	}
	if got := signedTOSObjectKey("https://example.com/image.jpg"); got != "" {
		t.Fatalf("unsigned URL object key = %q", got)
	}
}
