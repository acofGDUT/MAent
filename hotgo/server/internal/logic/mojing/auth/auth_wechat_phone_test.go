package auth

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/service"
)

func TestWechatMiniProgramLoginRequiresPhoneCode(t *testing.T) {
	ctx := context.Background()
	configureAuthTestDB(t, ctx)
	loginCode := "wx-code-" + uuid.NewString()
	_, err := New().WechatMiniProgramLogin(ctx, g.Map{
		"code":            loginCode,
		"client_platform": "wechat_miniprogram",
		"client_id":       "tdd-wechat-" + uuid.NewString(),
	}, service.MojingRequestContext{RemoteIP: "127.0.0.1", UserAgent: "tdd-wechat"})
	if err == nil || !strings.Contains(err.Error(), "AUTH_WECHAT_PHONE_REQUIRED") {
		t.Fatalf("missing phone_code error = %v", err)
	}
	subject := "openid_" + shared.HashShort(loginCode)
	count, queryErr := mojingdb.DB().GetValue(ctx, `
		select count(*) from backend.auth_identities where subject=$1 and deleted=false
	`, subject)
	if queryErr != nil {
		t.Fatalf("query hashed openid identity: %v", queryErr)
	}
	if count.Int() != 0 {
		t.Fatalf("created hashed openid user without phone_code")
	}
}

func TestWechatMiniProgramLoginSharesPhoneAccountWithSms(t *testing.T) {
	ctx := context.Background()
	configureAuthTestDB(t, ctx)
	phone := "199" + strings.ReplaceAll(uuid.NewString(), "-", "")[:8]
	restoreLookup := SetWechatPhoneLookupForTest(func(_ context.Context, phoneCode string) (string, error) {
		if phoneCode != "wx-phone-code" {
			t.Fatalf("unexpected phone_code")
		}
		return phone, nil
	})
	defer restoreLookup()

	if _, err := New().SendVerificationCode(ctx, g.Map{
		"target_type": "phone", "target": phone, "scene": "login", "code": "123456",
	}); err != nil {
		t.Fatalf("SendVerificationCode: %v", err)
	}
	sms, err := New().PhoneCodeLogin(ctx, g.Map{
		"phone": phone, "code": "123456", "client_id": "tdd-sms-" + uuid.NewString(),
	}, service.MojingRequestContext{RemoteIP: "127.0.0.1", UserAgent: "tdd-sms"})
	if err != nil {
		t.Fatalf("PhoneCodeLogin: %v", err)
	}
	smsUserID := g.NewVar(g.NewVar(sms["user"]).Map()["user_id"]).String()
	t.Cleanup(func() { cleanupAuthTestUser(ctx, smsUserID) })

	wechat, err := New().WechatMiniProgramLogin(ctx, g.Map{
		"code":            "wx-login-" + uuid.NewString(),
		"phone_code":      "wx-phone-code",
		"client_platform": "wechat_miniprogram",
		"client_id":       "tdd-wechat-" + uuid.NewString(),
	}, service.MojingRequestContext{RemoteIP: "127.0.0.1", UserAgent: "tdd-wechat"})
	if err != nil {
		t.Fatalf("WechatMiniProgramLogin: %v", err)
	}
	wechatUser := g.NewVar(wechat["user"]).Map()
	wechatUserID := g.NewVar(wechatUser["user_id"]).String()
	if wechatUserID != smsUserID {
		t.Fatalf("wechat and sms created different users")
	}
	identity := g.NewVar(wechatUser["identity_summary"]).Map()
	if g.NewVar(identity["has_phone"]).Bool() != true {
		t.Fatalf("has_phone = %#v, want true", identity["has_phone"])
	}
}

func configureAuthTestDB(t *testing.T, ctx context.Context) {
	t.Helper()
	if os.Getenv("GF_GCFG_PATH") == "" {
		os.Setenv("GF_GCFG_PATH", findAuthConfigPath(t))
	}
	if os.Getenv("GF_GCFG_FILE") == "" {
		os.Setenv("GF_GCFG_FILE", "config.yaml")
	}
	if err := mojingdb.Configure(ctx); err != nil {
		t.Fatalf("configure Mojing DB: %v", err)
	}
	if err := mojingdb.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure Mojing DB schema: %v", err)
	}
}

func findAuthConfigPath(t *testing.T) string {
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

func cleanupAuthTestUser(ctx context.Context, userID string) {
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.user_device_bindings where user_id = $1`, userID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.auth_tokens where user_id = $1`, userID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.auth_identities where user_id = $1`, userID)
	_, _ = mojingdb.DB().Exec(ctx, `delete from backend.users where id = $1`, userID)
}
