import { getAccessToken } from './request'
import { setNextPageTrigger } from './behavior-tracker'
import { rememberSkinDiaryReturnTabRoute } from './skin-diary-tab'

export const HUB_TAB_AGENT_PATH = '/pages/chat-detail/index'
export const HUB_TAB_SKIN_PATH = '/pages/skin-diary/index'
export const HUB_TAB_CARE_PATH = '/pages/skincare-cabinet/index'
export const HUB_TAB_ME_PATH = '/pages/profile/index'

export const HUB_TAB_CARE_LOGIN_TOAST = '登录后可使用护肤柜'

export type HubTabKey = 'agent' | 'skin' | 'care' | 'me'

export const HUB_TAB_ITEMS: Array<{
  key: HubTabKey
  label: string
  path: string
  index: number
}> = [
  { key: 'agent', label: 'Agent', path: HUB_TAB_AGENT_PATH, index: 0 },
  { key: 'skin', label: '肌肤', path: HUB_TAB_SKIN_PATH, index: 1 },
  { key: 'care', label: '护肤', path: HUB_TAB_CARE_PATH, index: 2 },
  { key: 'me', label: '我的', path: HUB_TAB_ME_PATH, index: 3 },
]

export function hubTabSelectedForRoute(route: string): number {
  const r = route || ''
  if (r.startsWith('pages/skin-diary') || r.startsWith('/pages/skin-diary')) return 1
  if (r.startsWith('pages/skincare-cabinet') || r.startsWith('/pages/skincare-cabinet')) return 2
  if (r.startsWith('pages/profile') || r.startsWith('/pages/profile')) return 3
  if (r.startsWith('pages/wiki') || r.startsWith('/pages/wiki')) return -1
  return 0
}

export function switchHubTab(path: string, opt?: { stayOnAgent?: boolean }): boolean {
  const target = String(path || '')
  if (!target) return false

  if (target === HUB_TAB_AGENT_PATH) {
    if (opt?.stayOnAgent) return true
    const loggedIn = Boolean(getAccessToken())
    if (!loggedIn) {
      setNextPageTrigger('tab_bar.chat_login_gate', 'page.onboard')
      wx.reLaunch({ url: '/pages/onboard/index' })
      return true
    }
    setNextPageTrigger('tab_bar.chat', 'page.chat_home')
    wx.switchTab({ url: target })
    return true
  }

  if (target === HUB_TAB_SKIN_PATH) {
    const pages = getCurrentPages()
    const currentPage = pages[pages.length - 1]
    rememberSkinDiaryReturnTabRoute(currentPage?.route || '')
    setNextPageTrigger('tab_bar.skin_diary', 'page.skin_diary_home')
    wx.switchTab({ url: target })
    return true
  }

  if (target === HUB_TAB_CARE_PATH) {
    if (!getAccessToken()) {
      wx.showToast({ title: HUB_TAB_CARE_LOGIN_TOAST, icon: 'none' })
      return false
    }
    setNextPageTrigger('tab_bar.cabinet', 'page.cabinet_home')
    wx.switchTab({ url: target })
    return true
  }

  if (target === HUB_TAB_ME_PATH) {
    setNextPageTrigger('tab_bar.profile', 'page.profile')
    wx.switchTab({ url: target })
    return true
  }
  return false
}
