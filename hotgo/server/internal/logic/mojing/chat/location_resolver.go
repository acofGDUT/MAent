package chat

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"hotgo/internal/model/mojingconfig"
)

type cachedLocation struct {
	value     map[string]interface{}
	expiresAt time.Time
}

// 一条令牌缓存
type cachedQWeatherToken struct {
	identity  string
	token     string
	refreshAt time.Time
}

// 地址结果缓存
var (
	resolvedLocationCache sync.Map
	qweatherTokenMu       sync.Mutex
	qweatherTokenCache    cachedQWeatherToken
)

// 解析用户位置的前置检查和配置加载
func resolveUserLocation(ctx context.Context, value interface{}) (map[string]interface{}, error) {
	coordinates := validUserLocation(value)
	if coordinates == nil {
		return nil, nil
	}
	config, err := mojingconfig.Load(ctx)
	if err != nil {
		return nil, fmt.Errorf("load qweather config: %w", err)
	}
	return reverseGeocodeLocation(ctx, coordinates, config.QWeather, nil)
}

// 真正的地址解析函数
func reverseGeocodeLocation(
	ctx context.Context,
	coordinates map[string]interface{},
	config mojingconfig.QWeatherConfig,
	client *http.Client,
) (map[string]interface{}, error) {
	if !config.Enabled {
		return nil, nil
	}
	latitude, latitudeOK := coordinates["latitude"].(float64)
	longitude, longitudeOK := coordinates["longitude"].(float64)
	if !latitudeOK || !longitudeOK {
		return nil, errors.New("authorized coordinates are invalid")
	}
	if !inMainlandChina(latitude, longitude) {
		return nil, nil
	}
	apiHost := strings.TrimRight(strings.TrimSpace(config.APIHost), "/")
	privateKey := resolveConfiguredSecret(config.PrivateKey, config.PrivateKeyRef)
	if apiHost == "" || privateKey == "" || strings.TrimSpace(config.KeyID) == "" || strings.TrimSpace(config.ProjectID) == "" || strings.TrimSpace(config.DeveloperID) == "" {
		return nil, nil
	}

	cacheTTL := time.Duration(config.CacheTTLSeconds) * time.Second
	if cacheTTL <= 0 {
		cacheTTL = 10 * time.Minute
	}
	cacheKey := fmt.Sprintf("%s|%.5f,%.5f", apiHost, latitude, longitude)
	if cached, ok := resolvedLocationCache.Load(cacheKey); ok {
		entry := cached.(cachedLocation)
		if time.Now().Before(entry.expiresAt) {
			return entry.value, nil
		}
		resolvedLocationCache.Delete(cacheKey)
	}

	gcjLat, gcjLng := wgs84ToGCJ02(latitude, longitude)
	endpoint, err := url.Parse(apiHost + "/geo/v2/city/lookup")
	if err != nil {
		return nil, errors.New("qweather api host is invalid")
	}
	query := endpoint.Query()
	query.Set("location", fmt.Sprintf("%.6f,%.6f", gcjLng, gcjLat))
	query.Set("range", "cn")
	query.Set("number", "1")
	query.Set("lang", "zh")
	endpoint.RawQuery = query.Encode()

	token, err := qweatherJWT(config, privateKey, time.Now())
	if err != nil {
		return nil, err
	}
	if client == nil {
		timeout := time.Duration(config.TimeoutSeconds) * time.Second
		if timeout <= 0 {
			timeout = 3 * time.Second
		}
		client = &http.Client{Timeout: timeout}
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, errors.New("create qweather city lookup request failed")
	}
	request.Header.Set("Authorization", "Bearer "+token)
	response, err := client.Do(request)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return nil, errors.New("qweather city lookup timed out")
		}
		var netErr interface{ Timeout() bool }
		if errors.As(err, &netErr) && netErr.Timeout() {
			return nil, errors.New("qweather city lookup timed out")
		}
		return nil, errors.New("qweather city lookup failed")
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return nil, errors.New("read qweather city lookup response failed")
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("qweather city lookup returned HTTP %d", response.StatusCode)
	}

	var payload struct {
		Code     string `json:"code"`
		Location []struct {
			Name string `json:"name"`
			Adm1 string `json:"adm1"`
			Adm2 string `json:"adm2"`
		} `json:"location"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, errors.New("decode qweather city lookup response failed")
	}
	if payload.Code != "200" {
		return nil, fmt.Errorf("qweather city lookup returned code %s", payload.Code)
	}
	if len(payload.Location) == 0 {
		return nil, errors.New("qweather city lookup returned no administrative area")
	}
	location := buildQWeatherLocation(payload.Location[0].Adm1, payload.Location[0].Adm2, payload.Location[0].Name)
	if location == nil {
		return nil, errors.New("qweather city lookup returned no administrative area")
	}
	resolvedLocationCache.Store(cacheKey, cachedLocation{value: location, expiresAt: time.Now().Add(cacheTTL)})
	return location, nil
}

//返回的地名收成省、市、区
func buildQWeatherLocation(adm1, adm2, name string) map[string]interface{} {
	province := strings.TrimSpace(adm1)
	city := strings.TrimSpace(adm2)
	district := strings.TrimSpace(name)
	if province == "" && city == "" && district == "" {
		return nil
	}
	return map[string]interface{}{
		"province": province,
		"city":     city,
		"district": district,
	}
}

// 取出和风私钥
func resolveConfiguredSecret(value, reference string) string {
	if secret := strings.TrimSpace(value); secret != "" {
		return normalizePEM(secret)
	}
	reference = strings.TrimSpace(reference)
	switch {
	case strings.HasPrefix(reference, "env://"):
		return normalizePEM(os.Getenv(strings.TrimPrefix(reference, "env://")))
	case strings.HasPrefix(reference, "literal://"):
		return normalizePEM(strings.TrimPrefix(reference, "literal://"))
	default:
		return normalizePEM(reference)
	}
}

// 把私钥整理成签名库能识别的 PEM 文本
func normalizePEM(value string) string {
	value = strings.TrimSpace(value)
	if value == "" || strings.Contains(value, "\n") {
		return value
	}
	return strings.ReplaceAll(value, `\n`, "\n")
}

// 负责拿出一张和风访问令牌
func qweatherJWT(config mojingconfig.QWeatherConfig, privateKey string, now time.Time) (string, error) {
	identity := strings.Join([]string{config.KeyID, config.ProjectID, config.DeveloperID, privateKey}, "\n")
	qweatherTokenMu.Lock()
	defer qweatherTokenMu.Unlock()
	if qweatherTokenCache.identity == identity && qweatherTokenCache.token != "" && now.Before(qweatherTokenCache.refreshAt) {
		return qweatherTokenCache.token, nil
	}
	key, err := jwt.ParseEdPrivateKeyFromPEM([]byte(privateKey))
	if err != nil {
		return "", errors.New("qweather private key is invalid")
	}
	if _, ok := key.(ed25519.PrivateKey); !ok {
		return "", errors.New("qweather private key is invalid")
	}
	issuedAt := now.Add(-30 * time.Second).Unix()
	expiresAt := issuedAt + 15*60
	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, jwt.MapClaims{
		"iss": config.DeveloperID,
		"sub": config.ProjectID,
		"iat": issuedAt,
		"exp": expiresAt,
	})
	delete(token.Header, "typ")
	token.Header["kid"] = config.KeyID
	signed, err := token.SignedString(key)
	if err != nil {
		return "", errors.New("sign qweather jwt failed")
	}
	qweatherTokenCache = cachedQWeatherToken{
		identity:  identity,
		token:     signed,
		refreshAt: time.Unix(expiresAt, 0).Add(-60 * time.Second),
	}
	return signed, nil
}

