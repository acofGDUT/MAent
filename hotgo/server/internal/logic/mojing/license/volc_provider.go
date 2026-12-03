package license

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	"hotgo/internal/logic/mojing/shared"
	"hotgo/internal/logic/mojinginfra/configutil"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/model/mojingconfig"
)

const volcRTCLicenseAPIVersion = "2020-12-01"

type volcRTCLicenseProviderConfig struct {
	AppID              string
	APIHost            string
	AccessKey          string
	SecretKey          string
	LicenseType        string
	ProviderDeviceType string
	BaseURL            string
	HTTPClient         *http.Client
	CredentialStore    volcRTCLicenseCredentialStore
}

type volcRTCLicenseProvider struct {
	config volcRTCLicenseProviderConfig
}

type volcRTCLicenseCredentialInput struct {
	DeviceID         string
	ProductNo        string
	ProviderDeviceID string
	Content          []byte
	TraceID          string
}

type volcRTCLicenseCredentialResult struct {
	ObjectKey    string
	MediaAssetID string
}

type volcRTCLicenseCredentialStore interface {
	StoreLicenseCredential(ctx context.Context, in volcRTCLicenseCredentialInput) (volcRTCLicenseCredentialResult, error)
}

func newVolcRTCLicenseProvider(config volcRTCLicenseProviderConfig) *volcRTCLicenseProvider {
	if config.HTTPClient == nil {
		config.HTTPClient = &http.Client{Timeout: 15 * time.Second}
	}
	if config.APIHost == "" {
		config.APIHost = "rtc.volcengineapi.com"
	}
	if config.LicenseType == "" {
		config.LicenseType = "release"
	}
	if config.ProviderDeviceType == "" {
		config.ProviderDeviceType = "aigcBasic"
	}
	if config.CredentialStore == nil {
		config.CredentialStore = defaultVolcRTCLicenseCredentialStore{}
	}
	return &volcRTCLicenseProvider{config: config}
}

func volcRTCProviderConfigFromMojingConfig(config mojingconfig.Config) (volcRTCLicenseProviderConfig, bool) {
	if !config.DeviceLicense.Enabled || !config.VolcRTC.Enabled {
		return volcRTCLicenseProviderConfig{}, false
	}
	provider := strings.TrimSpace(config.DeviceLicense.ProviderType)
	if provider == "" {
		provider = strings.TrimSpace(config.DeviceLicense.Provider)
	}
	if provider != "" && provider != "volc_rtc" {
		return volcRTCLicenseProviderConfig{}, false
	}
	return volcRTCLicenseProviderConfig{
		AppID:              strings.TrimSpace(config.VolcRTC.AppID),
		APIHost:            strings.TrimSpace(config.VolcRTC.APIHost),
		AccessKey:          resolveConfiguredSecret(config.VolcRTC.AccessKeyRef),
		SecretKey:          resolveConfiguredSecret(config.VolcRTC.SecretKeyRef),
		LicenseType:        strings.TrimSpace(config.DeviceLicense.LicenseType),
		ProviderDeviceType: strings.TrimSpace(config.DeviceLicense.ProviderDeviceType),
	}, true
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

func (p *volcRTCLicenseProvider) BindAndActivate(ctx context.Context, in LicenseProviderInput) (LicenseProviderResult, error) {
	if err := p.validate(); err != nil {
		return LicenseProviderResult{}, err
	}
	productNo, providerDeviceID, err := p.resolveDeviceFields(ctx, in)
	if err != nil {
		return LicenseProviderResult{}, err
	}
	licenseType := shared.FirstText(in.LicenseType, p.config.LicenseType)
	deviceType := shared.FirstText(in.ProviderDeviceType, p.config.ProviderDeviceType)
	bindRequestID, err := p.bindProductNo(ctx, productNo, licenseType, deviceType)
	if err != nil {
		return LicenseProviderResult{}, err
	}
	licenseContent, activateRequestID, err := p.activateLicense(ctx, productNo, providerDeviceID, licenseType, deviceType)
	if err != nil {
		return LicenseProviderResult{}, err
	}
	credentialDeviceID, err := volcRTCLicenseDeviceID(licenseContent)
	if err != nil {
		return LicenseProviderResult{}, LicenseProviderError{Code: "VOLC_LICENSE_CREDENTIAL_INVALID", Message: err.Error()}
	}
	if credentialDeviceID != providerDeviceID {
		return LicenseProviderResult{}, LicenseProviderError{
			Code:    "VOLC_LICENSE_DEVICE_ID_MISMATCH",
			Message: fmt.Sprintf("Volc RTC License DeviceId %q does not match requested DeviceId %q", credentialDeviceID, providerDeviceID),
		}
	}
	credential, err := p.config.CredentialStore.StoreLicenseCredential(ctx, volcRTCLicenseCredentialInput{
		DeviceID:         in.DeviceID,
		ProductNo:        productNo,
		ProviderDeviceID: providerDeviceID,
		Content:          licenseContent,
		TraceID:          in.TraceID,
	})
	if err != nil {
		return LicenseProviderResult{}, LicenseProviderError{Code: "VOLC_LICENSE_CREDENTIAL_STORE_FAILED", Message: err.Error()}
	}
	return LicenseProviderResult{
		ProductNo:              productNo,
		ProviderDeviceID:       providerDeviceID,
		LicenseType:            licenseType,
		ProviderDeviceType:     deviceType,
		CredentialObjectKey:    credential.ObjectKey,
		CredentialMediaAssetID: credential.MediaAssetID,
		ProviderPayload: g.Map{
			"bind_request_id":     bindRequestID,
			"activate_request_id": activateRequestID,
			"license_size":        len(licenseContent),
			"license_sha256":      sha256HexBytes(licenseContent),
		},
	}, nil
}

func (p *volcRTCLicenseProvider) validate() error {
	switch {
	case strings.TrimSpace(p.config.AppID) == "":
		return LicenseProviderError{Code: "VOLC_RTC_APP_ID_MISSING", Message: "mojing.volcRtc.appId is empty"}
	case strings.TrimSpace(p.config.AccessKey) == "":
		return LicenseProviderError{Code: "VOLC_RTC_ACCESS_KEY_MISSING", Message: "mojing.volcRtc.accessKeyRef is unresolved"}
	case strings.TrimSpace(p.config.SecretKey) == "":
		return LicenseProviderError{Code: "VOLC_RTC_SECRET_KEY_MISSING", Message: "mojing.volcRtc.secretKeyRef is unresolved"}
	default:
		return nil
	}
}

func (p *volcRTCLicenseProvider) resolveDeviceFields(ctx context.Context, in LicenseProviderInput) (string, string, error) {
	productNo := strings.TrimSpace(in.ProductNo)
	providerDeviceID := strings.TrimSpace(in.ProviderDeviceID)
	if productNo != "" && providerDeviceID != "" {
		canonicalDeviceID, err := canonicalVolcRTCDeviceID(providerDeviceID)
		return productNo, canonicalDeviceID, err
	}
	record, err := mojingdb.DB().GetOne(ctx, `
		select device_code, coalesce(device_sn, '') as device_sn
		from backend.devices
		where id = $1 and deleted = false
	`, in.DeviceID)
	if err != nil {
		return "", "", err
	}
	if record.IsEmpty() {
		return "", "", LicenseProviderError{Code: "DEVICE_NOT_FOUND", Message: "device not found"}
	}
	if productNo == "" {
		productNo = record["device_code"].String()
	}
	if providerDeviceID == "" {
		providerDeviceID = record["device_sn"].String()
	}
	canonicalDeviceID, err := canonicalVolcRTCDeviceID(providerDeviceID)
	return productNo, canonicalDeviceID, err
}

func canonicalVolcRTCDeviceID(value string) (string, error) {
	deviceID := strings.ToUpper(strings.TrimSpace(value))
	if len(deviceID) != 12 {
		return "", LicenseProviderError{Code: "VOLC_LICENSE_DEVICE_ID_INVALID", Message: "Volc RTC DeviceId must be exactly 12 hexadecimal characters"}
	}
	if _, err := hex.DecodeString(deviceID); err != nil {
		return "", LicenseProviderError{Code: "VOLC_LICENSE_DEVICE_ID_INVALID", Message: "Volc RTC DeviceId must be exactly 12 hexadecimal characters"}
	}
	return deviceID, nil
}

func (p *volcRTCLicenseProvider) bindProductNo(ctx context.Context, productNo, licenseType, deviceType string) (string, error) {
	payload := g.Map{
		"AppId":      p.config.AppID,
		"Type":       licenseType,
		"ProductNos": []string{productNo},
		"UseLicNum":  1,
		"DeviceType": deviceType,
	}
	response, err := p.request(ctx, "BatchBindProductNo", payload)
	if err != nil {
		var providerErr LicenseProviderError
		if errors.As(err, &providerErr) && providerErr.Code == "Conflict.Bind" {
			return response.RequestID, nil
		}
		return "", err
	}
	message := stringField(response.Result, "Message")
	if message != "" && message != "Success" {
		return "", LicenseProviderError{Code: "VOLC_LICENSE_BIND_FAILED", Message: message, Payload: response.Payload}
	}
	return response.RequestID, nil
}

func (p *volcRTCLicenseProvider) activateLicense(ctx context.Context, productNo, providerDeviceID, licenseType, deviceType string) ([]byte, string, error) {
	payload := g.Map{
		"AppId":      p.config.AppID,
		"Type":       licenseType,
		"DeviceId":   providerDeviceID,
		"ProductNo":  productNo,
		"DeviceType": deviceType,
	}
	response, err := p.request(ctx, "ActivateLicenseV2", payload)
	if err != nil {
		return nil, "", err
	}
	licenseBase64 := stringField(response.Result, "License")
	if strings.TrimSpace(licenseBase64) == "" {
		return nil, response.RequestID, LicenseProviderError{Code: "VOLC_LICENSE_EMPTY", Message: "ActivateLicenseV2 response has no License", Payload: response.Payload}
	}
	content, err := normalizeVolcRTCLicenseFile([]byte(licenseBase64))
	if err != nil {
		return nil, response.RequestID, LicenseProviderError{Code: "VOLC_LICENSE_INVALID_FORMAT", Message: err.Error(), Payload: response.Payload}
	}
	return content, response.RequestID, nil
}

type volcRTCAPIResponse struct {
	RequestID string
	Result    g.Map
	Payload   g.Map
}

func (p *volcRTCLicenseProvider) request(ctx context.Context, action string, payload g.Map) (volcRTCAPIResponse, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return volcRTCAPIResponse{}, err
	}
	query := "Action=" + url.QueryEscape(action) + "&Version=" + url.QueryEscape(volcRTCLicenseAPIVersion)
	xDate := time.Now().UTC().Format("20060102T150405Z")
	contentSHA := sha256HexBytes(body)
	signature := p.signature("POST", "/", query, string(body), xDate, contentSHA)
	endpoint := p.config.BaseURL
	if endpoint == "" {
		endpoint = "https://" + p.config.APIHost
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(endpoint, "/")+"/?"+query, bytes.NewReader(body))
	if err != nil {
		return volcRTCAPIResponse{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Host", p.config.APIHost)
	req.Header.Set("X-Content-Sha256", contentSHA)
	req.Header.Set("X-Date", xDate)
	scope := xDate[:8] + "/cn-north-1/rtc/request"
	req.Header.Set("Authorization", fmt.Sprintf("HMAC-SHA256 Credential=%s/%s, SignedHeaders=content-type;host;x-content-sha256;x-date, Signature=%s", p.config.AccessKey, scope, signature))

	resp, err := p.config.HTTPClient.Do(req)
	if err != nil {
		return volcRTCAPIResponse{}, LicenseProviderError{Code: "VOLC_LICENSE_HTTP_ERROR", Message: err.Error()}
	}
	defer resp.Body.Close()
	responseBody, _ := io.ReadAll(resp.Body)
	var decoded map[string]interface{}
	if len(responseBody) > 0 {
		if err := json.Unmarshal(responseBody, &decoded); err != nil {
			return volcRTCAPIResponse{}, LicenseProviderError{Code: "VOLC_LICENSE_RESPONSE_INVALID", Message: err.Error()}
		}
	}
	response := volcResponseFromMap(decoded)
	if resp.StatusCode != http.StatusOK {
		code, message := volcErrorFromPayload(decoded)
		return response, LicenseProviderError{Code: shared.FirstText(code, "VOLC_LICENSE_HTTP_STATUS"), Message: shared.FirstText(message, fmt.Sprintf("HTTP %d", resp.StatusCode)), Payload: response.Payload}
	}
	if code, message := volcErrorFromPayload(decoded); code != "" {
		return response, LicenseProviderError{Code: code, Message: message, Payload: response.Payload}
	}
	return response, nil
}

func (p *volcRTCLicenseProvider) signature(method, path, query, body, xDate, contentSHA string) string {
	canonicalHeaders := fmt.Sprintf("content-type:%s\nhost:%s\nx-content-sha256:%s\nx-date:%s\n", "application/json", p.config.APIHost, contentSHA, xDate)
	signedHeaders := "content-type;host;x-content-sha256;x-date"
	canonicalRequest := strings.ToUpper(method) + "\n" + path + "\n" + query + "\n" + canonicalHeaders + "\n" + signedHeaders + "\n" + contentSHA
	scope := xDate[:8] + "/cn-north-1/rtc/request"
	stringToSign := "HMAC-SHA256\n" + xDate + "\n" + scope + "\n" + sha256HexString(canonicalRequest)
	signature := []byte(p.config.SecretKey)
	for _, part := range strings.Split(scope, "/") {
		signature = hmacSHA256Bytes(signature, part)
	}
	signature = hmacSHA256Bytes(signature, stringToSign)
	return hex.EncodeToString(signature)
}

type defaultVolcRTCLicenseCredentialStore struct{}

func (defaultVolcRTCLicenseCredentialStore) StoreLicenseCredential(ctx context.Context, in volcRTCLicenseCredentialInput) (volcRTCLicenseCredentialResult, error) {
	objectKey := "licenses/volc_rtc/" + safeObjectSegment(in.ProductNo) + "/" + shared.HashShort(in.ProviderDeviceID) + "-" + time.Now().UTC().Format("20060102150405") + ".license"
	store, err := configuredLicenseCredentialObjectStore(ctx)
	if err != nil {
		return volcRTCLicenseCredentialResult{}, err
	}
	if err := store.Put(ctx, objectKey, in.Content); err != nil {
		return volcRTCLicenseCredentialResult{}, err
	}
	assetID := uuid.NewString()
	_, err = mojingdb.DB().Exec(ctx, `
		insert into backend.media_assets
		  (id, device_id, source_type, media_type, object_key, media_url, mime_type, byte_size, upload_status, access_policy, uploaded_at)
		values ($1,$2,'device_license','license',$3,$4,'application/octet-stream',$5,'uploaded','device_private',now())
	`, assetID, nullUUID(in.DeviceID), objectKey, configutil.StableMediaURL(ctx, assetID), len(in.Content))
	if err != nil {
		return volcRTCLicenseCredentialResult{}, err
	}
	return volcRTCLicenseCredentialResult{ObjectKey: objectKey, MediaAssetID: assetID}, nil
}

func volcResponseFromMap(decoded map[string]interface{}) volcRTCAPIResponse {
	payload := g.Map{}
	for key, value := range decoded {
		payload[key] = value
	}
	result := mapField(decoded, "Result")
	metadata := mapField(decoded, "ResponseMetadata")
	return volcRTCAPIResponse{RequestID: stringField(metadata, "RequestId"), Result: result, Payload: payload}
}

func volcErrorFromPayload(decoded map[string]interface{}) (string, string) {
	metadata := mapField(decoded, "ResponseMetadata")
	errMap := mapField(metadata, "Error")
	return stringField(errMap, "Code"), stringField(errMap, "Message")
}

func mapField(source map[string]interface{}, key string) g.Map {
	raw, ok := source[key]
	if !ok || raw == nil {
		return g.Map{}
	}
	switch typed := raw.(type) {
	case map[string]interface{}:
		return g.Map(typed)
	default:
		return g.Map{}
	}
}

func stringField(source map[string]interface{}, key string) string {
	return strings.TrimSpace(g.NewVar(source[key]).String())
}

func safeObjectSegment(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "unknown"
	}
	replacer := strings.NewReplacer("/", "_", "\\", "_", " ", "_", ":", "_")
	return replacer.Replace(value)
}

func sha256HexString(value string) string {
	return sha256HexBytes([]byte(value))
}

func sha256HexBytes(value []byte) string {
	sum := sha256.Sum256(value)
	return hex.EncodeToString(sum[:])
}

func hmacSHA256Bytes(key []byte, data string) []byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(data))
	return mac.Sum(nil)
}
