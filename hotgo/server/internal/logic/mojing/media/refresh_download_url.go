package media

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/model/mojingconfig"
)

// RefreshDownloadURL returns a TOS download URL signed for this request.
// Stable HotGo media addresses and previously signed photo URLs both resolve
// through the stored object; other URLs are rejected.
func (s *sMojingMedia) RefreshDownloadURL(ctx context.Context, rawURL string) (string, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return "", shared.Fail(gcode.CodeInvalidParameter, "MEDIA_URL_REQUIRED")
	}
	if kind, id, ok := imageDownloadTarget(rawURL); ok {
		if kind == "asset" {
			return s.MediaDownloadURL(ctx, id)
		}
		return s.CaptureDownloadURL(ctx, id)
	}

	config, err := mojingconfig.Load(ctx)
	if err != nil {
		return "", err
	}
	objectKey, ok := photoObjectKey(config.VolcTOS, rawURL)
	if !ok {
		return "", shared.Fail(gcode.CodeInvalidParameter, "MEDIA_URL_NOT_REFRESHABLE")
	}
	record, err := mojingdb.DB().GetOne(ctx, `
		select object_key
		from backend.media_assets
		where object_key = $1
		  and upload_status = 'uploaded'
		  and deleted = false
		order by created_at desc
		limit 1
	`, objectKey)
	if err != nil {
		return "", err
	}
	if record.IsEmpty() {
		return "", shared.Fail(gcode.CodeNotFound, "MEDIA_NOT_FOUND")
	}
	return s.presignedMediaURL(ctx, http.MethodGet, record["object_key"].String(), "")
}

func imageDownloadTarget(rawURL string) (kind, id string, ok bool) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || parsed.Host == "" {
		return "", "", false
	}
	path := strings.Trim(parsed.EscapedPath(), "/")
	switch {
	case strings.HasPrefix(path, "media/assets/"):
		id = singlePathID(strings.TrimPrefix(path, "media/assets/"))
		kind = "asset"
	case strings.HasPrefix(path, "media/captures/"):
		id = singlePathID(strings.TrimPrefix(path, "media/captures/"))
		kind = "capture"
	default:
		return "", "", false
	}
	if id == "" {
		return "", "", false
	}
	return kind, id, true
}

func photoObjectKey(config mojingconfig.VolcTOSConfig, rawURL string) (string, bool) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || parsed.Host == "" {
		return "", false
	}
	bucket := strings.ToLower(strings.TrimSpace(config.PhotoBucket))
	if bucket == "" {
		return "", false
	}
	host := strings.ToLower(parsed.Hostname())
	endpoints := photoEndpoints(config)
	path := strings.Trim(parsed.EscapedPath(), "/")
	if path == "" {
		return "", false
	}
	for _, endpoint := range endpoints {
		if host == bucket+"."+endpoint {
			return path, true
		}
		if host == endpoint && strings.HasPrefix(path, bucket+"/") {
			key := strings.TrimPrefix(path, bucket+"/")
			if key != "" {
				return key, true
			}
		}
	}
	return "", false
}

func photoEndpoints(config mojingconfig.VolcTOSConfig) []string {
	seen := map[string]struct{}{}
	var endpoints []string
	for _, raw := range []string{config.Endpoint, config.PublicEndpoint} {
		endpoint := endpointHost(raw)
		if endpoint == "" {
			continue
		}
		if _, ok := seen[endpoint]; ok {
			continue
		}
		seen[endpoint] = struct{}{}
		endpoints = append(endpoints, endpoint)
	}
	return endpoints
}

func endpointHost(raw string) string {
	raw = strings.ToLower(strings.TrimSpace(raw))
	raw = strings.TrimPrefix(raw, "https://")
	raw = strings.TrimPrefix(raw, "http://")
	raw = strings.Trim(raw, "/")
	if raw == "" {
		return ""
	}
	if parsed, err := url.Parse("https://" + raw); err == nil && parsed.Hostname() != "" {
		return parsed.Hostname()
	}
	return raw
}

func singlePathID(raw string) string {
	id, err := url.PathUnescape(strings.Trim(raw, "/"))
	if err != nil {
		return ""
	}
	id = strings.TrimSpace(id)
	if id == "" || strings.Contains(id, "/") {
		return ""
	}
	return id
}
