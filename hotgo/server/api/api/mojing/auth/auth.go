package auth

import (
	"context"

	v1 "hotgo/api/api/mojing/auth/v1"
)

type IAuthV1 interface {
	SendVerificationCode(ctx context.Context, req *v1.SendVerificationCodeReq) (*v1.MapRes, error)
	WechatMiniProgramLogin(ctx context.Context, req *v1.WechatMiniProgramLoginReq) (*v1.MapRes, error)
	PhoneCodeLogin(ctx context.Context, req *v1.PhoneCodeLoginReq) (*v1.MapRes, error)
	EmailCodeLogin(ctx context.Context, req *v1.EmailCodeLoginReq) (*v1.MapRes, error)
	PasswordRegister(ctx context.Context, req *v1.PasswordRegisterReq) (*v1.MapRes, error)
	PasswordLogin(ctx context.Context, req *v1.PasswordLoginReq) (*v1.MapRes, error)
	Refresh(ctx context.Context, req *v1.RefreshReq) (*v1.MapRes, error)
	Logout(ctx context.Context, req *v1.LogoutReq) (*v1.MapRes, error)
	Me(ctx context.Context, req *v1.MeReq) (*v1.MapRes, error)
	GetProfile(ctx context.Context, req *v1.GetProfileReq) (*v1.MapRes, error)
	UpdateProfile(ctx context.Context, req *v1.UpdateProfileReq) (*v1.MapRes, error)
	UploadAvatar(ctx context.Context, req *v1.UploadAvatarReq) (*v1.MapRes, error)
	RebindMobile(ctx context.Context, req *v1.RebindMobileReq) (*v1.MapRes, error)
}
