package service

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

type IMojingAuth interface {
	SendVerificationCode(ctx context.Context, req g.Map) (g.Map, error)
	RebindMobile(ctx context.Context, req g.Map, meta MojingRequestContext) (g.Map, error)
	WechatMiniProgramLogin(ctx context.Context, req g.Map, meta MojingRequestContext) (g.Map, error)
	PhoneCodeLogin(ctx context.Context, req g.Map, meta MojingRequestContext) (g.Map, error)
	EmailCodeLogin(ctx context.Context, req g.Map, meta MojingRequestContext) (g.Map, error)
	PasswordRegister(ctx context.Context, req g.Map, meta MojingRequestContext) (g.Map, error)
	PasswordLogin(ctx context.Context, req g.Map, meta MojingRequestContext) (g.Map, error)
	Refresh(ctx context.Context, req g.Map, meta MojingRequestContext) (g.Map, error)
	Logout(ctx context.Context, meta MojingRequestContext) (g.Map, error)
	Me(ctx context.Context, meta MojingRequestContext) (g.Map, error)
	UpdateProfile(ctx context.Context, req g.Map, meta MojingRequestContext) (g.Map, error)
	UploadAvatar(ctx context.Context, file *ghttp.UploadFile, meta MojingRequestContext) (g.Map, error)
}

var localMojingAuth IMojingAuth

func MojingAuth() IMojingAuth {
	if localMojingAuth == nil {
		panic("implement not found for interface IMojingAuth, forgot register?")
	}
	return localMojingAuth
}

func RegisterMojingAuth(i IMojingAuth) {
	localMojingAuth = i
}
