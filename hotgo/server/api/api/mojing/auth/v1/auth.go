package v1

import "github.com/gogf/gf/v2/frame/g"

type MapRes struct {
	Result g.Map `json:"result"`
}

type SendVerificationCodeReq struct {
	g.Meta     `path:"/mojing/auth/verification-codes/send" method:"post" tags:"Mojing auth" summary:"发送验证码"`
	TargetType string `json:"target_type" v:"required|in:phone,email"`
	Target     string `json:"target" v:"required"`
	Scene      string `json:"scene"`
	Code       string `json:"code"`
	TTLSeconds int    `json:"ttl_seconds"`
}

type WechatMiniProgramLoginReq struct {
	g.Meta         `path:"/mojing/auth/wechat-miniprogram-login" method:"post" tags:"Mojing auth" summary:"微信小程序登录"`
	Code           string `json:"code"`
	PhoneCode      string `json:"phone_code"`
	OpenID         string `json:"openid"`
	UnionID        string `json:"unionid"`
	ClientPlatform string `json:"client_platform"`
	ClientID       string `json:"client_id"`
	Nickname       string `json:"nickname"`
}

type PhoneCodeLoginReq struct {
	g.Meta         `path:"/mojing/auth/phone-code-login" method:"post" tags:"Mojing auth" summary:"手机号验证码登录"`
	Phone          string `json:"phone" v:"required"`
	Code           string `json:"code" v:"required"`
	ClientPlatform string `json:"client_platform"`
	ClientID       string `json:"client_id"`
	Nickname       string `json:"nickname"`
}

type EmailCodeLoginReq struct {
	g.Meta         `path:"/mojing/auth/email-code-login" method:"post" tags:"Mojing auth" summary:"邮箱验证码登录"`
	Email          string `json:"email" v:"required"`
	Code           string `json:"code" v:"required"`
	ClientPlatform string `json:"client_platform"`
	ClientID       string `json:"client_id"`
	Nickname       string `json:"nickname"`
}

type PasswordRegisterReq struct {
	g.Meta         `path:"/mojing/auth/password-register" method:"post" tags:"Mojing auth" summary:"账号密码注册"`
	Username       string `json:"username" v:"required"`
	Password       string `json:"password" v:"required|min-length:8"`
	ClientPlatform string `json:"client_platform"`
	ClientID       string `json:"client_id"`
	Nickname       string `json:"nickname"`
}

type PasswordLoginReq struct {
	g.Meta         `path:"/mojing/auth/password-login" method:"post" tags:"Mojing auth" summary:"账号密码登录"`
	Username       string `json:"username" v:"required"`
	Password       string `json:"password" v:"required"`
	ClientPlatform string `json:"client_platform"`
	ClientID       string `json:"client_id"`
}

type RefreshReq struct {
	g.Meta       `path:"/mojing/auth/refresh" method:"post" tags:"Mojing auth" summary:"刷新 token"`
	RefreshToken string `json:"refresh_token" v:"required"`
	ClientID     string `json:"client_id"`
}

type LogoutReq struct {
	g.Meta `path:"/mojing/auth/logout" method:"post" tags:"Mojing auth" summary:"登出"`
}

type MeReq struct {
	g.Meta `path:"/mojing/auth/me" method:"get" tags:"Mojing auth" summary:"当前用户"`
}

type GetProfileReq struct {
	g.Meta `path:"/mojing/user/profile" method:"get" tags:"Mojing user" summary:"读取用户资料"`
}

type UpdateProfileReq struct {
	g.Meta    `path:"/mojing/user/profile" method:"post" tags:"Mojing user" summary:"更新用户资料"`
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatar_url"`
	Locale    string `json:"locale"`
	Timezone  string `json:"timezone"`
}

type UploadAvatarReq struct {
	g.Meta `path:"/mojing/user/avatar" method:"post" tags:"Mojing user" summary:"上传并更新用户头像" mime:"multipart/form-data"`
}

type RebindMobileReq struct {
	g.Meta `path:"/mojing/user/mobile" method:"post" tags:"Mojing user" summary:"换绑手机号"`
	Phone  string `json:"phone" v:"required"`
	Code   string `json:"code" v:"required"`
}
