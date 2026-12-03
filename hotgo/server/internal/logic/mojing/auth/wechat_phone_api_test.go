package auth

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
)

type wechatRoundTripFunc func(*http.Request) (*http.Response, error)

func (fn wechatRoundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func TestWechatPhoneLookupUsesBusinessEndpoint(t *testing.T) {
	adapter, err := gcfg.NewAdapterContent(`
mojing:
  runtime:
    enabled: true
    auth:
      wechatMiniAppId: test-app-id
      wechatMiniAppSecret: test-app-secret
`)
	if err != nil {
		t.Fatalf("create config adapter: %v", err)
	}
	config := g.Cfg()
	originalAdapter := config.GetAdapter()
	config.SetAdapter(adapter)
	t.Cleanup(func() { config.SetAdapter(originalAdapter) })

	originalClient := wechatPhoneHTTPClient
	var phoneEndpoint string
	wechatPhoneHTTPClient = &http.Client{Transport: wechatRoundTripFunc(func(req *http.Request) (*http.Response, error) {
		body := `{"phone_info":{"purePhoneNumber":"13800138000"}}`
		if req.URL.Path == "/cgi-bin/token" {
			body = `{"access_token":"test-access-token","expires_in":7200}`
		} else {
			phoneEndpoint = req.URL.Path
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(body)),
			Request:    req,
		}, nil
	})}
	t.Cleanup(func() { wechatPhoneHTTPClient = originalClient })

	if _, err := lookupWechatPhoneNumberFromAPI(context.Background(), "test-phone-code"); err != nil {
		t.Fatalf("lookup WeChat phone number: %v", err)
	}
	if phoneEndpoint != "/wxa/business/getuserphonenumber" {
		t.Fatalf("phone endpoint = %q, want %q", phoneEndpoint, "/wxa/business/getuserphonenumber")
	}
}
