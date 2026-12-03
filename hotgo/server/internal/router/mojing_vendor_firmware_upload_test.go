package router

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/guid"
	_ "hotgo/internal/logic/mojing/vendorops"
)

func TestVendorFirmwareUploadRouteRequiresVendorToken(t *testing.T) {
	ctx := context.Background()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	server := ghttp.GetServer(guid.S())
	server.SetDumpRouterMap(false)
	if err := server.SetListener(listener); err != nil {
		t.Fatalf("SetListener: %v", err)
	}
	server.Group("/", func(group *ghttp.RouterGroup) {
		RegisterMojingInternalRoutes(ctx, group)
	})
	server.Start()
	defer server.Shutdown()

	request, err := http.NewRequest(
		http.MethodPost,
		fmt.Sprintf("http://127.0.0.1:%d/vendor/mojing/firmware/releases", server.GetListenedPort()),
		strings.NewReader(""),
	)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("POST vendor firmware release: %v", err)
	}
	defer response.Body.Close()

	var envelope struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.StatusCode != http.StatusBadRequest || !strings.Contains(envelope.Message, "VENDOR_TOKEN_REQUIRED") {
		t.Fatalf("status=%d envelope=%#v", response.StatusCode, envelope)
	}
}
