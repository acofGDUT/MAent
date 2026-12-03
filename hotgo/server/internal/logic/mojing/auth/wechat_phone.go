package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"hotgo/internal/logic/mojing/shared"
	"hotgo/internal/model/mojingconfig"
)

type wechatPhoneLookup func(ctx context.Context, phoneCode string) (string, error)

var (
	wechatPhoneLookupMu       sync.RWMutex
	wechatPhoneLookupOverride wechatPhoneLookup
	wechatPhoneHTTPClient     = &http.Client{Timeout: 10 * time.Second}
)

func SetWechatPhoneLookupForTest(lookup wechatPhoneLookup) func() {
	wechatPhoneLookupMu.Lock()
	previous := wechatPhoneLookupOverride
	wechatPhoneLookupOverride = lookup
	wechatPhoneLookupMu.Unlock()
	return func() {
		wechatPhoneLookupMu.Lock()
		wechatPhoneLookupOverride = previous
		wechatPhoneLookupMu.Unlock()
	}
}

func lookupWechatPhoneNumber(ctx context.Context, phoneCode string) (string, error) {
	wechatPhoneLookupMu.RLock()
	override := wechatPhoneLookupOverride
	wechatPhoneLookupMu.RUnlock()
	if override != nil {
		return override(ctx, phoneCode)
	}
	return lookupWechatPhoneNumberFromAPI(ctx, phoneCode)
}

func lookupWechatPhoneNumberFromAPI(ctx context.Context, phoneCode string) (string, error) {
	config, err := mojingconfig.Load(ctx)
	if err != nil {
		return "", shared.Fail(gcode.CodeBusinessValidationFailed, "AUTH_WECHAT_PHONE_LOOKUP_FAILED")
	}
	appID := strings.TrimSpace(config.Runtime.Auth.WechatMiniAppID)
	secret := strings.TrimSpace(config.Runtime.Auth.WechatMiniAppSecret)
	if appID == "" || secret == "" {
		return "", shared.Fail(gcode.CodeBusinessValidationFailed, "AUTH_WECHAT_PHONE_LOOKUP_FAILED")
	}
	accessToken, err := fetchWechatAccessToken(ctx, appID, secret)
	if err != nil {
		return "", err
	}
	body, err := json.Marshal(map[string]string{"code": phoneCode})
	if err != nil {
		return "", err
	}
	endpoint := "https://api.weixin.qq.com/wxa/business/getuserphonenumber?access_token=" + url.QueryEscape(accessToken)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", shared.Fail(gcode.CodeBusinessValidationFailed, "AUTH_WECHAT_PHONE_LOOKUP_FAILED")
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := wechatPhoneHTTPClient.Do(req)
	if err != nil {
		return "", shared.Fail(gcode.CodeBusinessValidationFailed, "AUTH_WECHAT_PHONE_LOOKUP_FAILED")
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", shared.Fail(gcode.CodeBusinessValidationFailed, "AUTH_WECHAT_PHONE_LOOKUP_FAILED")
	}
	var decoded struct {
		ErrCode   int `json:"errcode"`
		PhoneInfo struct {
			PurePhoneNumber string `json:"purePhoneNumber"`
			PhoneNumber     string `json:"phoneNumber"`
		} `json:"phone_info"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return "", shared.Fail(gcode.CodeBusinessValidationFailed, "AUTH_WECHAT_PHONE_LOOKUP_FAILED")
	}
	if decoded.ErrCode != 0 {
		return "", shared.Fail(gcode.CodeBusinessValidationFailed, "AUTH_WECHAT_PHONE_LOOKUP_FAILED")
	}
	mobile := strings.TrimSpace(decoded.PhoneInfo.PurePhoneNumber)
	if mobile == "" {
		mobile = strings.TrimSpace(decoded.PhoneInfo.PhoneNumber)
	}
	if mobile == "" {
		return "", shared.Fail(gcode.CodeBusinessValidationFailed, "AUTH_WECHAT_PHONE_LOOKUP_FAILED")
	}
	return mobile, nil
}

func fetchWechatAccessToken(ctx context.Context, appID, secret string) (string, error) {
	endpoint := "https://api.weixin.qq.com/cgi-bin/token?grant_type=client_credential&appid=" + url.QueryEscape(appID) + "&secret=" + url.QueryEscape(secret)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", shared.Fail(gcode.CodeBusinessValidationFailed, "AUTH_WECHAT_PHONE_LOOKUP_FAILED")
	}
	resp, err := wechatPhoneHTTPClient.Do(req)
	if err != nil {
		return "", shared.Fail(gcode.CodeBusinessValidationFailed, "AUTH_WECHAT_PHONE_LOOKUP_FAILED")
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", shared.Fail(gcode.CodeBusinessValidationFailed, "AUTH_WECHAT_PHONE_LOOKUP_FAILED")
	}
	var decoded struct {
		AccessToken string `json:"access_token"`
		ErrCode     int    `json:"errcode"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil || decoded.ErrCode != 0 || strings.TrimSpace(decoded.AccessToken) == "" {
		return "", shared.Fail(gcode.CodeBusinessValidationFailed, "AUTH_WECHAT_PHONE_LOOKUP_FAILED")
	}
	return decoded.AccessToken, nil
}
