import { getMemberUserInfo, revokeMemberAccountCancellation } from '../api/member-user'
import type { AppMemberUserInfoRespVO } from '../api/member-user'
import { getAccessToken } from './request'
import { clearAuthSessionStorage, reLaunchToSplashAfterLogout } from './session-cleanup'

let accountCancelModalVisible = false
let lastCancellationGuardFetchAt = 0
const CANCELLATION_GUARD_MIN_INTERVAL_MS = 2500

/** 与后端约定：会员账号处于注销冷静期（字段名、取值以后端为准，此处多形态兼容） */
export function isMemberAccountInCancellation(user: AppMemberUserInfoRespVO | undefined | null): boolean {
  if (!user) return false
  const raw = (user as Record<string, unknown>).status ?? (user as Record<string, unknown>).accountStatus
  if (raw == null) return false
  if (typeof raw === 'string') {
    const s = raw.trim().toLowerCase()
    return s === 'canceling' || s === 'cancelling' || s === 'pending_cancel' || s === 'pendingcancellation'
  }
  if (typeof raw === 'number' && Number.isFinite(raw)) {
    // 若后端用枚举数值表示「注销中」，在此补充（示例：3）
    return raw === 3
  }
  return false
}

function showAccountCancellationModal(): void {
  if (accountCancelModalVisible) return
  accountCancelModalVisible = true
  wx.showModal({
    title: '账号注销提示',
    content: '您的账号正在注销期内，冷静期结束前将无法正常使用部分功能。',
    confirmText: '撤销注销',
    cancelText: '退出登录',
    success: async (res) => {
      if (res.confirm) {
        try {
          const body = await revokeMemberAccountCancellation()
          if (body.code === 0) {
            wx.showToast({ title: '已撤销注销', icon: 'success' })
            return
          }
          wx.showToast({
            title: body.msg || '撤销失败，请稍后重试',
            icon: 'none',
          })
        } catch {
          wx.showToast({
            title: '撤销失败，可能尚未开放该接口',
            icon: 'none',
          })
        }
        return
      }
      if (res.cancel) {
        clearAuthSessionStorage()
        reLaunchToSplashAfterLogout()
      }
    },
    complete: () => {
      accountCancelModalVisible = false
    },
  })
}

/** 在已拿到 `GET /member/user/get` 的 data 时调用，避免重复请求 */
export function promptAccountCancellationIfNeeded(user: AppMemberUserInfoRespVO | undefined | null): void {
  if (!getAccessToken()) return
  if (!isMemberAccountInCancellation(user)) return
  showAccountCancellationModal()
}

/** Tab 切换 / 小程序回到前台等场景：拉取用户信息后按需弹窗 */
export async function fetchAndPromptAccountCancellationIfNeeded(): Promise<void> {
  if (!getAccessToken()) return
  const now = Date.now()
  if (now - lastCancellationGuardFetchAt < CANCELLATION_GUARD_MIN_INTERVAL_MS) {
    return
  }
  lastCancellationGuardFetchAt = now
  try {
    const res = await getMemberUserInfo()
    if (res.code === 0 && res.data) {
      promptAccountCancellationIfNeeded(res.data)
    }
  } catch {
    /* ignore */
  }
}
