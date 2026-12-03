package router

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/guid"
)

func TestAppBehaviorBodyLimitRejectsOversizedRequestBeforeHandler(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	server := g.Server(guid.S())
	server.SetDumpRouterMap(false)
	if err := server.SetListener(listener); err != nil {
		t.Fatalf("SetListener: %v", err)
	}
	var handlerCalled atomic.Bool
	server.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(limitAppBehaviorRequestBody)
		group.POST("/v1/app-events/batch", func(r *ghttp.Request) {
			handlerCalled.Store(true)
			r.Response.WriteStatus(http.StatusNoContent)
		})
	})
	server.Start()
	defer server.Shutdown()

	request, err := http.NewRequestWithContext(
		context.Background(),
		http.MethodPost,
		fmt.Sprintf("http://127.0.0.1:%d/v1/app-events/batch", server.GetListenedPort()),
		bytes.NewReader(make([]byte, appBehaviorMaxBodyBytes+1)),
	)
	if err != nil {
		t.Fatalf("NewRequestWithContext: %v", err)
	}
	request.ContentLength = -1
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("status=%d, want %d", response.StatusCode, http.StatusRequestEntityTooLarge)
	}
	if handlerCalled.Load() {
		t.Fatal("oversized request reached the behavior handler")
	}
}
