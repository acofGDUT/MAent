package auth

import (
	"context"

	v1 "hotgo/api/api/mojing/auth/v1"
	mojingctx "hotgo/internal/controller/api/mojing/shared"
	"hotgo/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

func (c *ControllerV1) SendVerificationCode(ctx context.Context, req *v1.SendVerificationCodeReq) (*v1.MapRes, error) {
	return mapRes(service.MojingAuth().SendVerificationCode(ctx, g.Map{"target_type": req.TargetType, "target": req.Target, "scene": req.Scene, "code": req.Code, "ttl_seconds": req.TTLSeconds}))
}

func (c *ControllerV1) WechatMiniProgramLogin(ctx context.Context, req *v1.WechatMiniProgramLoginReq) (*v1.MapRes, error) {
	return mapRes(service.MojingAuth().WechatMiniProgramLogin(ctx, g.Map{"code": req.Code, "phone_code": req.PhoneCode, "openid": req.OpenID, "unionid": req.UnionID, "client_platform": req.ClientPlatform, "client_id": req.ClientID, "nickname": req.Nickname}, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) PhoneCodeLogin(ctx context.Context, req *v1.PhoneCodeLoginReq) (*v1.MapRes, error) {
	return mapRes(service.MojingAuth().PhoneCodeLogin(ctx, g.Map{"phone": req.Phone, "code": req.Code, "client_platform": req.ClientPlatform, "client_id": req.ClientID, "nickname": req.Nickname}, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) EmailCodeLogin(ctx context.Context, req *v1.EmailCodeLoginReq) (*v1.MapRes, error) {
	return mapRes(service.MojingAuth().EmailCodeLogin(ctx, g.Map{"email": req.Email, "code": req.Code, "client_platform": req.ClientPlatform, "client_id": req.ClientID, "nickname": req.Nickname}, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) PasswordRegister(ctx context.Context, req *v1.PasswordRegisterReq) (*v1.MapRes, error) {
	return mapRes(service.MojingAuth().PasswordRegister(ctx, g.Map{"username": req.Username, "password": req.Password, "client_platform": req.ClientPlatform, "client_id": req.ClientID, "nickname": req.Nickname}, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) PasswordLogin(ctx context.Context, req *v1.PasswordLoginReq) (*v1.MapRes, error) {
	return mapRes(service.MojingAuth().PasswordLogin(ctx, g.Map{"username": req.Username, "password": req.Password, "client_platform": req.ClientPlatform, "client_id": req.ClientID}, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) Refresh(ctx context.Context, req *v1.RefreshReq) (*v1.MapRes, error) {
	return mapRes(service.MojingAuth().Refresh(ctx, g.Map{"refresh_token": req.RefreshToken, "client_id": req.ClientID}, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) Logout(ctx context.Context, req *v1.LogoutReq) (*v1.MapRes, error) {
	return mapRes(service.MojingAuth().Logout(ctx, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) Me(ctx context.Context, req *v1.MeReq) (*v1.MapRes, error) {
	return mapRes(service.MojingAuth().Me(ctx, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) GetProfile(ctx context.Context, req *v1.GetProfileReq) (*v1.MapRes, error) {
	return mapRes(service.MojingAuth().Me(ctx, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) UpdateProfile(ctx context.Context, req *v1.UpdateProfileReq) (*v1.MapRes, error) {
	return mapRes(service.MojingAuth().UpdateProfile(ctx, g.Map{"nickname": req.Nickname, "avatar_url": req.AvatarURL, "locale": req.Locale, "timezone": req.Timezone}, mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) UploadAvatar(ctx context.Context, _ *v1.UploadAvatarReq) (*v1.MapRes, error) {
	r := g.RequestFromCtx(ctx)
	return mapRes(service.MojingAuth().UploadAvatar(ctx, r.GetUploadFile("file"), mojingctx.RequestMeta(ctx)))
}

func (c *ControllerV1) RebindMobile(ctx context.Context, req *v1.RebindMobileReq) (*v1.MapRes, error) {
	return mapRes(service.MojingAuth().RebindMobile(ctx, g.Map{"phone": req.Phone, "code": req.Code}, mojingctx.RequestMeta(ctx)))
}

func mapRes(result g.Map, err error) (*v1.MapRes, error) {
	if err != nil {
		return nil, err
	}
	return &v1.MapRes{Result: result}, nil
}
