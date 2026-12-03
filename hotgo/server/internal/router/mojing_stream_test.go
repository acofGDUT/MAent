package router

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/gogf/gf/v2/util/guid"

	"hotgo/internal/logic/mojing/rtc"
	"hotgo/internal/model/mojingconfig"
)

func TestAgentForwardDeliversFirstSSEChunkBeforeUpstreamCompletes(t *testing.T) {
	firstUpstreamChunkSent := make(chan struct{})
	releaseUpstream := make(chan struct{})
	var releaseOnce sync.Once
	release := func() {
		releaseOnce.Do(func() { close(releaseUpstream) })
	}
	defer release()

	agent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, ok := w.(http.Flusher)
		if !ok {
			t.Error("agent test server does not support flushing")
			return
		}
		_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"opener\"}}]}\n\n")
		flusher.Flush()
		close(firstUpstreamChunkSent)
		<-releaseUpstream
		_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"main\"}}]}\n\n")
		_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
		flusher.Flush()
	}))
	defer agent.Close()

	restoreRTCConfig := rtc.SetConfigForTest(mojingconfig.Config{
		Runtime: mojingconfig.RuntimeConfig{Enabled: true},
		VolcRTC: mojingconfig.VolcRTCConfig{AgentBackendURL: agent.URL},
		Public:  mojingconfig.PublicConfig{AgentForwardPath: "/agent/forward/v1/chat/completions"},
	})
	defer restoreRTCConfig()

	configAdapter, err := gcfg.NewAdapterContent(`
mojing:
  runtime:
    enabled: true
  public:
    agentForwardPath: /agent/forward/v1/chat/completions
`)
	if err != nil {
		t.Fatalf("NewAdapterContent: %v", err)
	}
	globalConfig := g.Cfg()
	originalAdapter := globalConfig.GetAdapter()
	globalConfig.SetAdapter(configAdapter)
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
		registerMojingAgentForwardRoute(context.Background(), group)
	})
	server.Start()
	defer server.Shutdown()

	requestBody := []byte(`{"model":"gpt-4","messages":[{"role":"user","content":"hello"}],"custom":"{}"}`)
	request, err := http.NewRequest(http.MethodPost,
		fmt.Sprintf("http://127.0.0.1:%d/agent/forward/v1/chat/completions", server.GetListenedPort()),
		bytes.NewReader(requestBody),
	)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	request.Header.Set("Content-Type", "application/json")

	firstClientLine := make(chan string, 1)
	clientError := make(chan error, 1)
	clientDone := make(chan error, 1)
	go func() {
		response, requestErr := http.DefaultClient.Do(request)
		if requestErr != nil {
			clientError <- requestErr
			return
		}
		defer response.Body.Close()
		reader := bufio.NewReader(response.Body)
		line, readErr := reader.ReadString('\n')
		if readErr != nil {
			clientError <- readErr
			return
		}
		firstClientLine <- line
		_, readErr = io.Copy(io.Discard, reader)
		clientDone <- readErr
	}()

	select {
	case <-firstUpstreamChunkSent:
	case <-time.After(2 * time.Second):
		t.Fatal("upstream agent did not send the first SSE chunk")
	}

	select {
	case err := <-clientError:
		release()
		t.Fatalf("read first client chunk: %v", err)
	case line := <-firstClientLine:
		release()
		if !strings.Contains(line, "opener") {
			t.Fatalf("first client chunk = %q, want opener", line)
		}
	case <-time.After(500 * time.Millisecond):
		release()
		t.Fatal("first SSE chunk was buffered until the upstream response completed")
	}

	select {
	case err := <-clientDone:
		if err != nil {
			t.Fatalf("read remaining SSE response: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("SSE response did not finish after releasing the upstream")
	}
}
