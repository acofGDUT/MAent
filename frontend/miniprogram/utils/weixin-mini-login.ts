import authApi from '../api/auth'
import { trackAction } from './behavior-tracker'

export interface WeixinPhoneLoginResult {
  ok: boolean
  msg?: string
  /** 服务端手机号配置类错误，需展示长文案 Modal */
  phoneCfgHint?: boolean
}

/**
 * 微信 `getPhoneNumber` 返回的 code → 换后端 token（与 pages/activate 逻辑一致）
 */
export async function weixinMiniAppLoginWithPhoneCode(phoneCode: string): Promise<WeixinPhoneLoginResult> {
  try {
    const loginRes = await new Promise<WechatMiniprogram.LoginSuccessCallbackResult>(
      (resolve, reject) => {
        wx.login({
          success: (res) => resolve(res),
          fail: (e) => reject(e),
        })
      },
    )

    if (loginRes.errMsg !== 'login:ok' || !loginRes.code) {
      return { ok: false, msg: '微信登录失败，请重试' }
    }

    const res = await authApi.mojing.weixinMiniAppLogin(
      {
        phoneCode,
        loginCode: loginRes.code,
        state: 'default',
      },
      {
        showLoading: false,
        showError: false,
        showSuccess: false,
      },
    )

    if (res.code === 0 && res.data?.accessToken) {
      trackAction('auth.login_success', { value: 'wechat_phone' })
      return { ok: true }
    }

    const msg = res.msg || '激活失败，请稍后重试'
    const phoneCfgHint = /手机号/.test(msg) && /失败|错误/.test(msg)
    return { ok: false, msg, phoneCfgHint }
  } catch (err: unknown) {
    const msg =
      typeof (err as { msg?: string })?.msg === 'string'
        ? (err as { msg: string }).msg
        : typeof (err as { message?: string })?.message === 'string'
          ? (err as { message: string }).message
          : typeof (err as { errMsg?: string })?.errMsg === 'string'
            ? (err as { errMsg: string }).errMsg
            : '激活失败，请稍后重试'
    return { ok: false, msg }
  }
}
