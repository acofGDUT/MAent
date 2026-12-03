/**
 * 认证相关 API（对齐 mojing-uniapp/sheep/api/member/auth.js、mojing/auth.js）
 * 使用 miniprogram/utils/request.ts
 *
 * ## 与后端路径对齐
 * - 会员：`/member/auth/*` → 实际请求 `HTTP_BASE_URL + /app-api + /member/auth/...`（Member 模块 `controller.app`）。
 * - 魔镜：`/mojing/auth/*` → 实际请求 `HTTP_BASE_URL + /app-api + /mojing/auth/...`（MojingAuthController）。
 * - 后端 App 接口统一前缀为 **`/app-api`**，由芋道 `WebProperties` 注入，不是从 `/` 根路径直接访问。
 *
 * 登录成功后的令牌：
 * - 业务数据在 **CommonResult 的 `data`** 字段中，访问令牌为 **`result.data.accessToken`**（`result` 为 `request()` 返回的 Promise 结果，不是微信原始 `wx.request` 的 `res.data` 字符串）。
 * - 当 `result.code === 0` 时，`request.ts` 会自动执行 `wx.setStorageSync('token', accessToken)`（及 refresh-token）；后续请求自动携带 `Authorization: Bearer ...`。
 */

import request, { type ApiResponse, type RequestCustom } from '../utils/request'

// ---------------------------------------------------------------------------
// 通用：芋道 CommonResult.data 形态（登录成功后的 data）
// ---------------------------------------------------------------------------

/** 对应 ruoyi-vue-pro AppAuthLoginRespVO（/member/auth/* 登录类接口） */
export interface AppAuthLoginRespData {
  userId: number
  accessToken: string
  refreshToken: string
  /** 后端 LocalDateTime，JSON 一般为 ISO 字符串 */
  expiresTime: string
  /** 社交登录时可能返回，用于支付等 */
  openid?: string
}

/** 对应 ruoyi-vue-pro MojingAuthLoginRespVO（/mojing/auth/*） */
export interface MojingAuthLoginRespData extends AppAuthLoginRespData {
  idCode?: string
  infoCompleted?: boolean
  isGuest?: boolean
  nickname?: string
  avatar?: string
  mobile?: string
}

/**
 * 从登录类接口返回体中读取 accessToken（需已判断 `res.code === 0`）。
 * 令牌字段为 **`res.data.accessToken`**（CommonResult 内层 `data`）。
 */
export function getAccessTokenFromLoginResponse(res: ApiResponse<AppAuthLoginRespData>): string | undefined {
  if (res.code !== 0 || !res.data) return undefined
  const t = res.data.accessToken
  return typeof t === 'string' && t ? t : undefined
}

// ---------------------------------------------------------------------------
// /member/auth —— Request 体（与后端 VO 字段一致）
// ---------------------------------------------------------------------------

/** AppAuthLoginReqVO：手机+密码登录 */
export interface AppAuthLoginReq {
  mobile: string
  password: string
  /** 绑定社交时传递，参见 SocialTypeEnum */
  socialType?: number
  socialCode?: string
  socialState?: string
}

/** AppAuthSmsLoginReqVO：手机+验证码登录 */
export interface AppAuthSmsLoginReq {
  mobile: string
  code: string
  socialType?: number
  socialCode?: string
  socialState?: string
}

/** AppAuthSmsSendReqVO：发送验证码 */
export interface AppAuthSmsSendReq {
  mobile: string
  /** SmsSceneEnum 场景值 */
  scene: number
}

/** AppAuthSocialLoginReqVO：社交 code 登录（小程序 wx.login 的 code + type） */
export interface AppAuthSocialLoginReq {
  /** SocialTypeEnum，微信小程序等 */
  type: number
  code: string
  state: string
}

/**
 * AppAuthWeixinMiniAppLoginReqVO：微信小程序一键登录
 * - phoneCode：button open-type="getPhoneNumber" 回调里 e.detail.code（非 encryptedData/iv 老方案）
 * - loginCode：wx.login 取得的 code
 * - state：旧项目固定传 'default'
 */
export interface AppAuthWeixinMiniAppLoginReq {
  phoneCode: string
  loginCode: string
  state: string
}

// ---------------------------------------------------------------------------
// /mojing/auth —— Request 体
// ---------------------------------------------------------------------------

export interface MojingAuthRegisterByMobileReq {
  mobile: string
  code: string
  password: string
}

export interface MojingAuthLoginBySmsReq {
  mobile: string
  code: string
}

/** 与 AppAuthWeixinMiniAppLoginReq 字段一致，魔镜业务线 */
export interface MojingAuthWeixinMiniAppLoginReq {
  phoneCode: string
  loginCode: string
  state: string
}

export interface MojingAuthSendVerificationCodeRespData {
  eventId?: string
  targetType?: string
  target?: string
  scene?: string
  expiresAt?: string
}

type AnyRecord = Record<string, unknown>

function asRecord(value: unknown): AnyRecord {
  return value && typeof value === 'object' && !Array.isArray(value)
    ? value as AnyRecord
    : {}
}

function unwrapHotGoResult(value: unknown): AnyRecord {
  const root = asRecord(value)
  const result = asRecord(root.result)
  return Object.keys(result).length > 0 ? result : root
}

function stringValue(value: unknown): string | undefined {
  return typeof value === 'string' && value.trim() ? value.trim() : undefined
}

function normalizeMojingAuthLoginResponse(
  resp: ApiResponse<unknown>,
): ApiResponse<MojingAuthLoginRespData> {
  const result = unwrapHotGoResult(resp.data)
  const user = asRecord(result.user)
  const profile = asRecord(user.profile)
  const identity = asRecord(user.identity_summary)
  const accessToken = stringValue(result.accessToken) || stringValue(result.access_token) || ''
  const refreshToken = stringValue(result.refreshToken) || stringValue(result.refresh_token) || ''
  return {
    ...resp,
    data: {
      userId: Number(user.user_id) || 0,
      accessToken,
      refreshToken,
      expiresTime: stringValue(result.access_expires_at) || stringValue(result.expiresTime) || '',
      nickname: stringValue(profile.nickname),
      avatar: stringValue(profile.avatar_url),
      mobile: stringValue(identity.mobile_masked),
    },
  }
}

function normalizeSendVerificationResponse(
  resp: ApiResponse<unknown>,
): ApiResponse<MojingAuthSendVerificationCodeRespData> {
  const result = unwrapHotGoResult(resp.data)
  return {
    ...resp,
    data: {
      eventId: stringValue(result.event_id),
      targetType: stringValue(result.target_type),
      target: stringValue(result.target),
      scene: stringValue(result.scene),
      expiresAt: stringValue(result.expires_at),
    },
  }
}

// ---------------------------------------------------------------------------
// member/auth.js 映射
// ---------------------------------------------------------------------------

export const MemberAuth = {
  /** POST /member/auth/login — 手机+密码 */
  login(data: AppAuthLoginReq) {
    return request<AppAuthLoginRespData>({
      url: '/member/auth/login',
      method: 'POST',
      data: { ...data },
      custom: {
        showSuccess: true,
        loadingMsg: '登录中',
        successMsg: '登录成功',
      },
    })
  },

  /** POST /member/auth/sms-login — 手机+验证码 */
  smsLogin(data: AppAuthSmsLoginReq) {
    return request<AppAuthLoginRespData>({
      url: '/member/auth/sms-login',
      method: 'POST',
      data: { ...data },
      custom: {
        showSuccess: true,
        loadingMsg: '登录中',
        successMsg: '登录成功',
      },
    })
  },

  /** POST /member/auth/send-sms-code；scene 见后端 SmsSceneEnum，会员登录一般为 1（MEMBER_LOGIN） */
  sendSmsCode(mobile: string, scene: number, customOverrides?: Partial<RequestCustom>) {
    return request<boolean>({
      url: '/member/auth/send-sms-code',
      method: 'POST',
      data: { mobile, scene },
      custom: {
        loadingMsg: '发送中',
        showSuccess: true,
        successMsg: '验证码已发送',
        ...customOverrides,
      },
    })
  },

  /** POST /member/auth/logout */
  logout() {
    return request<boolean>({
      url: '/member/auth/logout',
      method: 'POST',
      custom: {},
    })
  },

  /** POST /member/auth/refresh-token?refreshToken= */
  refreshToken(refreshTokenValue: string) {
    return request<AppAuthLoginRespData>({
      url: '/member/auth/refresh-token',
      method: 'POST',
      params: { refreshToken: refreshTokenValue },
      custom: {
        showLoading: false,
        showError: false,
      },
    })
  },

  /** GET /member/auth/social-auth-redirect */
  socialAuthRedirect(type: number, redirectUri: string) {
    return request<string>({
      url: '/member/auth/social-auth-redirect',
      method: 'GET',
      params: { type, redirectUri },
      custom: {
        showSuccess: true,
        loadingMsg: '登陆中',
      },
    })
  },

  /** POST /member/auth/social-login — 使用 wx.login 的 code */
  socialLogin(type: number, code: string, state: string) {
    return request<AppAuthLoginRespData>({
      url: '/member/auth/social-login',
      method: 'POST',
      data: { type, code, state },
      custom: {
        showSuccess: true,
        loadingMsg: '登陆中',
      },
    })
  },

  /**
   * POST /member/auth/weixin-mini-app-login — 微信小程序一键登录
   * 入参与旧版一致：(phoneCode, loginCode, state)，非对象展开
   * 成功时令牌在返回值的 `data.accessToken`；Storage 由 request 层在 code===0 时自动写入。
   */
  weixinMiniAppLogin(phoneCode: string, loginCode: string, state: string) {
    return request<AppAuthLoginRespData>({
      url: '/member/auth/weixin-mini-app-login',
      method: 'POST',
      data: { phoneCode, loginCode, state },
      custom: {
        showSuccess: true,
        loadingMsg: '登陆中',
        successMsg: '登录成功',
      },
    })
  },
}

// ---------------------------------------------------------------------------
// mojing/auth.js 映射（魔镜注册 / 验证码登录 / 小程序一键登录）
// ---------------------------------------------------------------------------

export const MojingAuth = {
  /** POST /mojing/user/mobile */
  rebindMobile(phone: string, code: string) {
    return request<unknown>({
      url: '/mojing/user/mobile',
      method: 'POST',
      data: { phone, code },
      custom: {
        auth: true,
        showLoading: false,
        showError: false,
        showSuccess: false,
      },
    })
  },

  /** POST /mojing/auth/verification-codes/send */
  sendVerificationCode(mobile: string, scene = 'login', customOverrides?: Partial<RequestCustom>) {
    return request<unknown>({
      url: '/mojing/auth/verification-codes/send',
      method: 'POST',
      data: {
        target_type: 'phone',
        target: mobile,
        scene,
      },
      custom: {
        loadingMsg: '发送中',
        showSuccess: true,
        successMsg: '验证码已发送',
        ...customOverrides,
      },
    }).then(normalizeSendVerificationResponse)
  },

  /** POST /mojing/auth/register-by-mobile */
  registerByMobile(data: MojingAuthRegisterByMobileReq) {
    return request<unknown>({
      url: '/mojing/auth/phone-code-login',
      method: 'POST',
      data: {
        phone: data.mobile,
        code: data.code,
        client_platform: 'wechat_miniprogram',
      },
      custom: {
        showLoading: true,
        loadingMsg: '注册中',
        showSuccess: true,
        successMsg: '注册成功',
      },
    }).then(normalizeMojingAuthLoginResponse)
  },

  /**
   * POST /mojing/auth/login-by-sms — 验证码登录（自动注册）
   * @param customOverrides 页面自行 showLoading/toast 时可传 { showLoading: false, showError: false, showSuccess: false }
   */
  loginBySms(data: MojingAuthLoginBySmsReq, customOverrides?: Partial<RequestCustom>) {
    return request<unknown>({
      url: '/mojing/auth/phone-code-login',
      method: 'POST',
      data: {
        phone: data.mobile,
        code: data.code,
        client_platform: 'wechat_miniprogram',
      },
      custom: {
        showLoading: true,
        loadingMsg: '登录中',
        showSuccess: true,
        successMsg: '登录成功',
        ...customOverrides,
      },
    }).then(normalizeMojingAuthLoginResponse)
  },

  /**
   * POST /mojing/auth/weixin-mini-app-login — 微信小程序一键登录（自动注册）
   * 旧版为对象入参；字段与 Member 侧一致
   * 成功时令牌在返回值的 `data.accessToken`；Storage 由 request 层在 code===0 时自动写入。
   * @param customOverrides 页面自行 showLoading/toast 时可传 { showLoading: false, showError: false, showSuccess: false }
   */
  weixinMiniAppLogin(
    data: MojingAuthWeixinMiniAppLoginReq,
    customOverrides?: Partial<RequestCustom>,
  ) {
    return request<unknown>({
      url: '/mojing/auth/wechat-miniprogram-login',
      method: 'POST',
      data: {
        code: data.loginCode,
        phone_code: data.phoneCode,
        client_platform: 'wechat_miniprogram',
        client_id: data.state,
      },
      custom: {
        showLoading: true,
        loadingMsg: '登录中',
        showSuccess: true,
        successMsg: '登录成功',
        ...customOverrides,
      },
    }).then(normalizeMojingAuthLoginResponse)
  },
}

/** 便于默认导入：与旧项目两个 default 导出并列 */
const authApi = {
  member: MemberAuth,
  mojing: MojingAuth,
}

export default authApi

export type { ApiResponse } from '../utils/request'
