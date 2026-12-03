package baiduiot

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestSignBCERequestUsesCanonicalHeadersAndQuery(t *testing.T) {
	request, err := http.NewRequest(http.MethodGet, "https://iot.baidubce.com/v1/iotcore/core/device/list?name=a+b&pageSize=20", nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	signBCERequest(request, "test-ak", "test-sk", time.Date(2026, 7, 10, 4, 0, 0, 0, time.UTC))
	authorization := request.Header.Get("Authorization")
	if !strings.HasPrefix(authorization, "bce-auth-v1/test-ak/2026-07-10T04:00:00Z/1800/host;x-bce-date/") {
		t.Fatalf("Authorization = %q", authorization)
	}
	parts := strings.Split(authorization, "/")
	if len(parts) != 6 || len(parts[5]) != 64 {
		t.Fatalf("Authorization format = %q", authorization)
	}
}
