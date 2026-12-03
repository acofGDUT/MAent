import { configureRequestAuth, getAccessToken, setHttpBaseUrl } from './utils/request'
import { resolveHttpBaseUrl } from './config/api'
import { fetchAndPromptAccountCancellationIfNeeded } from './utils/account-cancel-guard'
import { clearAuthSessionStorage } from './utils/session-cleanup'
import { centrifugeClient } from './utils/centrifuge-client'
import {
  installPageBehaviorTracking,
  markBehaviorAuthenticated,
  trackAppHidden,
  trackAppShown,
} from './utils/behavior-tracker'

installPageBehaviorTracking()

const ACCOUNT_GUARD_SKIP_ROUTES = new Set([
  'pages/splash/index',
  'pages/onboard/index',
  'pages/activate/index',
  'pages/phone-login/index',
  'pages/legal/index',
])

function relaunchSplashIfNeeded() {
  try {
    const pages = getCurrentPages()
    const cur = pages[pages.length - 1]
    if (cur?.route === 'pages/splash/index') return
  } catch {
    /* ignore */
  }
  wx.reLaunch({ url: '/pages/splash/index' })
}

/**
 * 统一走 `config/api.ts`：
 * - 本机 HotGo：`config/api.ts` 里 `USE_LOCAL_HOTGO === true` → `http://127.0.0.1:8000`
 * - 远程 HTTPS：关掉 `USE_LOCAL_HOTGO`，且 `USE_NGROK_TUNNEL === false`
 * - ngrok：`USE_NGROK_TUNNEL = true` 并填隧道域名
 *
 * 开发者工具 / 体验版 / 正式版 均使用同一套 BaseURL，避免体验版仍指向旧 ngrok。
 */
App<IAppOption>({
  globalData: {},
  onLaunch() {
    setHttpBaseUrl(resolveHttpBaseUrl())

    configureRequestAuth({
      setToken: (accessToken, refreshToken) => {
        wx.setStorageSync('token', accessToken)
        if (refreshToken) {
          wx.setStorageSync('refresh-token', refreshToken)
        }
        markBehaviorAuthenticated()
        void centrifugeClient.connect().catch(() => {
          /* 页面首次同步仍可通过 HTTP 完成，连接会统一重试 */
        })
      },
      logout: () => {
        clearAuthSessionStorage()
      },
      loginPagePath: '/pages/phone-login/index',
    })

    // 仅冷启动进入 splash；从后台回前台不 reLaunch，避免中断当前页流程
    relaunchSplashIfNeeded()
  },
  onShow() {
    trackAppShown()
    // 从后台切回与冷启动后都会走 onShow；不再在此处 reLaunch splash
    if (getAccessToken()) {
      void centrifugeClient.connect().catch(() => {
        /* 连接失败不阻塞页面，领域页面仍会执行一次 HTTP 权威同步 */
      })
    }
    setTimeout(() => {
      try {
        const pages = getCurrentPages()
        const cur = pages[pages.length - 1]
        if (!cur?.route || ACCOUNT_GUARD_SKIP_ROUTES.has(cur.route)) return
      } catch {
        return
      }
      void fetchAndPromptAccountCancellationIfNeeded()
    }, 800)
  },
  onHide() {
    trackAppHidden()
  },
})
