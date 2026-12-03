package router

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/gogf/gf/v2/util/guid"
	"github.com/gorilla/websocket"
)

func TestCentrifugeWebSocketProxyUsesExistingHotGoRoute(t *testing.T) {
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/connection/websocket" {
			t.Errorf("upstream path = %q", r.URL.Path)
		}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("upgrade upstream: %v", err)
			return
		}
		defer conn.Close()
		messageType, payload, err := conn.ReadMessage()
		if err != nil {
			t.Errorf("read upstream message: %v", err)
			return
		}
		_ = conn.WriteMessage(messageType, append([]byte("proxied:"), payload...))
	}))
	defer upstream.Close()

	adapter, err := gcfg.NewAdapterContent(fmt.Sprintf(`
mojing:
  runtime:
    enabled: true
  centrifuge:
    enabled: true
    apiUrl: %s/api
`, upstream.URL))
	if err != nil {
		t.Fatalf("NewAdapterContent: %v", err)
	}
	globalConfig := g.Cfg()
	originalAdapter := globalConfig.GetAdapter()
	globalConfig.SetAdapter(adapter)
	defer globalConfig.SetAdapter(originalAdapter)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	server := g.Server(guid.S())
	server.SetDumpRouterMap(false)
	if err := server.SetListener(listener); err != nil {
		t.Fatalf("SetListener: %v", err)
	}
	server.Group("/", func(group *ghttp.RouterGroup) {
		registerMojingCentrifugeProxyRoute(context.Background(), group)
	})
	server.Start()
	defer server.Shutdown()

	proxyURL := fmt.Sprintf("ws://127.0.0.1:%d/connection/websocket", server.GetListenedPort())
	conn, _, err := websocket.DefaultDialer.Dial(proxyURL, nil)
	if err != nil {
		t.Fatalf("dial proxy: %v", err)
	}
	defer conn.Close()
	if err := conn.WriteMessage(websocket.TextMessage, []byte("hello")); err != nil {
		t.Fatalf("write proxy: %v", err)
	}
	_, payload, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("read proxy: %v", err)
	}
	if got := string(payload); !strings.EqualFold(got, "proxied:hello") {
		t.Fatalf("proxy response = %q", got)
	}
}
