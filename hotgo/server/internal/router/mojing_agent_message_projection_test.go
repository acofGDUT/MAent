package router

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/guid"
	"github.com/google/uuid"
	mojingauth "hotgo/internal/logic/mojing/auth"
	chatlogic "hotgo/internal/logic/mojing/chat"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/service"
)

func TestAgentMessageProjectionHTTPContract(t *testing.T) {
	ctx := context.Background()
	configureAgentMessageRouteTestDB(t, ctx)
	t.Setenv("MOJING_AGENT_PROJECTION_TOKEN", "tdd-agent-route-token")

	originalChatService := service.MojingChat()
	chatService := chatlogic.New()
	service.RegisterMojingChat(chatService)
	defer service.RegisterMojingChat(originalChatService)

	userID, userToken := createAgentMessageRouteTestUser(t, ctx)
	session, err := chatService.CreateChatSession(ctx, g.Map{"title": "Agent route acceptance"}, service.MojingRequestContext{
		Authorization: "Bearer " + userToken,
	})
	if err != nil {
		t.Fatalf("CreateChatSession: %v", err)
	}
	sessionID := g.NewVar(g.NewVar(session["session"]).Map()["session_id"]).String()
	t.Cleanup(func() { cleanupAgentMessageRouteTestUser(ctx, userID) })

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
		RegisterMojingInternalRoutes(ctx, group)
	})
	server.Start()
	defer server.Shutdown()

	body, _ := json.Marshal(g.Map{
		"user_id":         userID,
		"session_id":      sessionID,
		"content":         "Agent HTTP 接入验收完成。",
		"idempotency_key": "http-route:" + userID + ":001",
		"source_type":     "system_activation",
		"source_id":       "http-route-001",
	})
	request, err := http.NewRequest(
		http.MethodPost,
		fmt.Sprintf("http://127.0.0.1:%d/internal/agent/chat-messages", server.GetListenedPort()),
		bytes.NewReader(body),
	)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	request.Header.Set("Authorization", "Bearer tdd-agent-route-token")
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("POST /internal/agent/chat-messages: %v", err)
	}
	defer response.Body.Close()
	var envelope struct {
		Code string `json:"code"`
		Data g.Map  `json:"data"`
	}
	if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.StatusCode != http.StatusOK || envelope.Code != "OK" {
		t.Fatalf("status=%d envelope=%#v", response.StatusCode, envelope)
	}
	if g.NewVar(envelope.Data["session_id"]).String() != sessionID || g.NewVar(envelope.Data["message_id"]).String() == "" {
		t.Fatalf("response data = %#v", envelope.Data)
	}

	synced, err := chatService.SyncMessages(ctx, g.Map{
		"session_id": sessionID,
		"after_seq":  0,
	}, service.MojingRequestContext{Authorization: "Bearer " + userToken})
	if err != nil {
		t.Fatalf("SyncMessages: %v", err)
	}
	messages := g.NewVar(synced["messages"]).Maps()
	if len(messages) != 1 || g.NewVar(messages[0]["content"]).String() != "Agent HTTP 接入验收完成。" {
		t.Fatalf("synced messages = %#v", messages)
	}
}

func configureAgentMessageRouteTestDB(t *testing.T, ctx context.Context) {
	t.Helper()
	if os.Getenv("GF_GCFG_PATH") == "" {
		os.Setenv("GF_GCFG_PATH", findAgentMessageRouteConfigPath(t))
	}
	if os.Getenv("GF_GCFG_FILE") == "" {
		os.Setenv("GF_GCFG_FILE", "config.yaml")
	}
	if err := mojingdb.Configure(ctx); err != nil {
		t.Fatalf("configure Mojing DB: %v", err)
	}
}

func findAgentMessageRouteConfigPath(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		candidate := filepath.Join(dir, "manifest", "config", "config.yaml")
		if _, err := os.Stat(candidate); err == nil {
			return filepath.Join(dir, "manifest", "config")
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("manifest/config/config.yaml not found from %s", dir)
		}
		dir = parent
	}
}

func createAgentMessageRouteTestUser(t *testing.T, ctx context.Context) (string, string) {
	t.Helper()
	result, err := mojingauth.New().PasswordRegister(ctx, g.Map{
		"username":  "tdd-agent-route-" + uuid.NewString(),
		"password":  "Password123!",
		"client_id": "tdd-agent-route-" + uuid.NewString(),
	}, service.MojingRequestContext{RemoteIP: "127.0.0.1", UserAgent: "tdd-agent-route"})
	if err != nil {
		t.Fatalf("PasswordRegister: %v", err)
	}
	return g.NewVar(g.NewVar(result["user"]).Map()["user_id"]).String(), g.NewVar(result["access_token"]).String()
}

func cleanupAgentMessageRouteTestUser(ctx context.Context, userID string) {
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.chat_messages where user_id = $1`, userID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.chat_sessions where user_id = $1`, userID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.auth_tokens where user_id = $1`, userID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.auth_identities where user_id = $1`, userID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.users where id = $1`, userID)
}
