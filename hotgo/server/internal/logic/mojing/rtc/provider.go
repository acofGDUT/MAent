package rtc

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"hotgo/internal/logic/mojing/shared"
	"hotgo/internal/model/mojingconfig"
)

type volcStartVoiceChatProvider struct {
	config mojingconfig.Config
	client *http.Client
}

func newVolcStartVoiceChatProvider(config mojingconfig.Config) *volcStartVoiceChatProvider {
	return &volcStartVoiceChatProvider{
		config: config,
		client: &http.Client{Timeout: 15 * time.Second},
	}
}

func (p *volcStartVoiceChatProvider) StartVoiceChat(ctx context.Context, payload g.Map) (g.Map, error) {
	if err := p.validate(); err != nil {
		return nil, err
	}
	response, err := p.request(ctx, "StartVoiceChat", payload)
	if err != nil {
		return nil, err
	}
	return response, nil
}

func (p *volcStartVoiceChatProvider) StopVoiceChat(ctx context.Context, payload g.Map) (g.Map, error) {
	if err := p.validate(); err != nil {
		return nil, err
	}
	return p.request(ctx, "StopVoiceChat", payload)
}

func (p *volcStartVoiceChatProvider) UpdateVoiceChat(ctx context.Context, payload g.Map) (g.Map, error) {
	if err := p.validate(); err != nil {
		return nil, err
	}
	return p.request(ctx, "UpdateVoiceChat", payload)
}

func (p *volcStartVoiceChatProvider) validate() error {
	switch {
	case strings.TrimSpace(p.config.VolcRTC.AppID) == "":
		return fmt.Errorf("VOLC_RTC_APP_ID_MISSING")
	case strings.TrimSpace(resolveConfiguredSecret(p.config.VolcRTC.AccessKeyRef)) == "":
		return fmt.Errorf("VOLC_RTC_ACCESS_KEY_MISSING")
	case strings.TrimSpace(resolveConfiguredSecret(p.config.VolcRTC.SecretKeyRef)) == "":
		return fmt.Errorf("VOLC_RTC_SECRET_KEY_MISSING")
	default:
		return nil
	}
}

func (p *volcStartVoiceChatProvider) request(ctx context.Context, action string, payload g.Map) (g.Map, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	version := shared.FirstText(p.config.VolcRTC.APIVersion, "2024-12-01")
	query := "Action=" + url.QueryEscape(action) + "&Version=" + url.QueryEscape(version)
	xDate := time.Now().UTC().Format("20060102T150405Z")
	contentSHA := sha256HexBytes(body)
	host := shared.FirstText(p.config.VolcRTC.APIHost, "rtc.volcengineapi.com")
	accessKey := resolveConfiguredSecret(p.config.VolcRTC.AccessKeyRef)
	secretKey := resolveConfiguredSecret(p.config.VolcRTC.SecretKeyRef)
	signature := volcSignature("POST", "/", query, "application/json", host, contentSHA, xDate, accessKey, secretKey)
	endpoint := "https://" + host
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+"/?"+query, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Host", host)
	req.Header.Set("X-Content-Sha256", contentSHA)
	req.Header.Set("X-Date", xDate)
	scope := xDate[:8] + "/cn-north-1/rtc/request"
	req.Header.Set("Authorization", fmt.Sprintf("HMAC-SHA256 Credential=%s/%s, SignedHeaders=content-type;host;x-content-sha256;x-date, Signature=%s", accessKey, scope, signature))
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	responseBody, _ := io.ReadAll(resp.Body)
	decoded := g.Map{}
	if len(responseBody) > 0 {
		if err := json.Unmarshal(responseBody, &decoded); err != nil {
			return nil, err
		}
	}
	if resp.StatusCode != http.StatusOK {
		code, message := volcError(decoded)
		return decoded, fmt.Errorf("%s: %s", shared.FirstText(code, "VOLC_RTC_HTTP_STATUS"), shared.FirstText(message, fmt.Sprintf("HTTP %d", resp.StatusCode)))
	}
	if code, message := volcError(decoded); code != "" {
		return decoded, fmt.Errorf("%s: %s", code, message)
	}
	if result := g.NewVar(decoded["Result"]).String(); result != "" && result != "ok" {
		return decoded, fmt.Errorf("VOLC_RTC_%s_FAILED: %s", strings.ToUpper(action), result)
	}
	return decoded, nil
}

func resolveConfiguredSecret(value string) string {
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

func volcSignature(method, path, query, contentType, host, contentSHA, xDate, accessKey, secretKey string) string {
	canonicalHeaders := fmt.Sprintf("content-type:%s\nhost:%s\nx-content-sha256:%s\nx-date:%s\n", contentType, host, contentSHA, xDate)
	signedHeaders := "content-type;host;x-content-sha256;x-date"
	canonicalRequest := strings.ToUpper(method) + "\n" + path + "\n" + query + "\n" + canonicalHeaders + "\n" + signedHeaders + "\n" + contentSHA
	scope := xDate[:8] + "/cn-north-1/rtc/request"
	stringToSign := "HMAC-SHA256\n" + xDate + "\n" + scope + "\n" + sha256HexString(canonicalRequest)
	signature := []byte(secretKey)
	for _, part := range strings.Split(scope, "/") {
		signature = hmacSHA256Bytes(signature, part)
	}
	signature = hmacSHA256Bytes(signature, stringToSign)
	return hex.EncodeToString(signature)
}

func sha256HexBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func sha256HexString(data string) string {
	return sha256HexBytes([]byte(data))
}

func hmacSHA256Bytes(key []byte, data string) []byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(data))
	return mac.Sum(nil)
}

func volcError(decoded g.Map) (string, string) {
	metadata := g.NewVar(decoded["ResponseMetadata"]).Map()
	errMap := g.NewVar(metadata["Error"]).Map()
	return g.NewVar(errMap["Code"]).String(), g.NewVar(errMap["Message"]).String()
}
