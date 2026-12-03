import { USER_INFO_STORAGE_KEY } from './user-info'
import { centrifugeClient } from './centrifuge-client'
import { clearBindFlowDraftState } from './bind-flow-state'
import { clearBehaviorIdentity } from './behavior-tracker'

const TOKEN_KEY = 'token'
const REFRESH_TOKEN_KEY = 'refresh-token'
const TOKEN_KEY_ALT = 'accessToken'
const AUTH_LOCK_KEY = 'auth-lock'

/**
 * 清除登录凭证与本地会员摘要，避免 401/注销后仍带着旧 token、userInfo 误显已登录。
 * 不调用 `wx.clearStorageSync`，以保留租户、聊天列表本地状态等非敏感缓存。
 */
export function clearAuthSessionStorage(): void {
  centrifugeClient.disconnect()
  clearBindFlowDraftState()
  clearBehaviorIdentity()
  try {
    wx.removeStorageSync(TOKEN_KEY)
    wx.removeStorageSync(REFRESH_TOKEN_KEY)
    wx.removeStorageSync(TOKEN_KEY_ALT)
    wx.removeStorageSync(USER_INFO_STORAGE_KEY)
    wx.removeStorageSync(AUTH_LOCK_KEY)
  } catch {
    /* ignore */
  }
}

/** 与 `app.ts` 冷启动无 token 时一致，走 splash 再进入业务页 */
export function reLaunchToSplashAfterLogout(): void {
  wx.reLaunch({ url: '/pages/splash/index' })
}
