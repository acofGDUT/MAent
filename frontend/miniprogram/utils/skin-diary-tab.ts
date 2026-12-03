/** 肌肤页与底部导航的选中态、可见性及返回来源管理。 */
const RETURN_TAB_ROUTE_STORAGE_KEY = 'skin_diary_return_tab_route'
const TAB_BAR_SYNC_DELAY_MS = 120
const tabBarSyncTimers = new WeakMap<object, number>()

export const DEFAULT_SKIN_DIARY_RETURN_TAB_ROUTE = '/pages/chat-detail/index'

const RETURN_TAB_ROUTE_BY_KEY: Partial<Record<TabBarRouteKey, string>> = {
  chat: DEFAULT_SKIN_DIARY_RETURN_TAB_ROUTE,
  wiki: '/pages/wiki/index',
  profile: '/pages/profile/index',
  cabinet: '/pages/skincare-cabinet/index',
}

export type TabBarRouteKey = 'chat' | 'profile' | 'wiki' | 'cabinet' | 'skindiary'

/** 从页面 route 推断 TabBarRouteKey */
export function tabBarRouteFromPageRoute(route: string): TabBarRouteKey {
  const r = route || ''
  if (r.startsWith('pages/skin-diary/')) return 'skindiary'
  if (r.startsWith('pages/profile/')) return 'profile'
  if (r.startsWith('pages/wiki/')) return 'wiki'
  if (r.startsWith('pages/skincare-cabinet/')) return 'cabinet'
  return 'chat'
}

/**
 * `switchTab` 会清空原页面栈。进入肌肤日记前记录来源 Tab，
 * 让肌肤日记左上角返回键仍能回到用户刚才所在的底部导航页。
 */
export function rememberSkinDiaryReturnTabRoute(pageRoute: string): void {
  const routeKey = tabBarRouteFromPageRoute(pageRoute)
  const returnRoute = RETURN_TAB_ROUTE_BY_KEY[routeKey] ?? DEFAULT_SKIN_DIARY_RETURN_TAB_ROUTE
  try {
    wx.setStorageSync(RETURN_TAB_ROUTE_STORAGE_KEY, returnRoute)
  } catch {
    /* ignore */
  }
}

/**
 * 读取后立即清理，避免直接启动肌肤日记时误用上一次会话的返回目标。
 */
export function consumeSkinDiaryReturnTabRoute(): string {
  let returnRoute = DEFAULT_SKIN_DIARY_RETURN_TAB_ROUTE
  try {
    const stored = String(wx.getStorageSync(RETURN_TAB_ROUTE_STORAGE_KEY) || '')
    if (Object.values(RETURN_TAB_ROUTE_BY_KEY).includes(stored)) {
      returnRoute = stored
    }
    wx.removeStorageSync(RETURN_TAB_ROUTE_STORAGE_KEY)
  } catch {
    /* ignore */
  }
  return returnRoute
}

/** 中枢四入口固定槽位：Agent / 肌肤 / 护肤 / 我的 */
export function tabBarMeta() {
  return {
    profileTabIndex: 3,
    cabinetTabIndex: 2,
    tabBarClassExtra: 'tab-bar--wide',
    maxIdx: 3,
  }
}

export function computeTabBarSelected(
  route: TabBarRouteKey,
): number {
  if (route === 'skindiary') return 1
  if (route === 'cabinet') return 2
  if (route === 'profile') return 3
  if (route === 'wiki') return -1
  return 0
}

/** Tab 页 onShow 调用：同步可见性与选中下标 */
export function syncCustomTabBarForPage(
  page: WechatMiniprogram.Page.Instance<WechatMiniprogram.IAnyObject, WechatMiniprogram.IAnyObject>,
  route: TabBarRouteKey,
): void {
  const key = page as unknown as object
  const oldTimer = tabBarSyncTimers.get(key)
  if (oldTimer) clearTimeout(oldTimer)
  const timer = setTimeout(() => {
    tabBarSyncTimers.delete(key)
    if (typeof wx.nextTick === 'function') {
      wx.nextTick(() => syncCustomTabBarForPageNow(page, route))
      return
    }
    syncCustomTabBarForPageNow(page, route)
  }, TAB_BAR_SYNC_DELAY_MS) as unknown as number
  tabBarSyncTimers.set(key, timer)
}

function syncCustomTabBarForPageNow(
  page: WechatMiniprogram.Page.Instance<WechatMiniprogram.IAnyObject, WechatMiniprogram.IAnyObject>,
  route: TabBarRouteKey,
): void {
  if (typeof page.getTabBar !== 'function') return
  const bar = page.getTabBar() as WechatMiniprogram.Component.TrivialInstance | undefined
  if (!bar || typeof bar.setData !== 'function') return
  const selected = computeTabBarSelected(route)
  bar.setData({
    selected,
    hidden: false,
  })
}

/**
 * 从二级页返回或直接进入非 Tab 页时，自定义 tabBar 可能仍保持 hidden（精灵半屏、资料页登录层曾隐藏）。
 * 从栈里找到仍持有 getTabBar 的 Tab 页并强制显示。
 */
export function ensureCustomTabBarVisible(): void {
  setTimeout(() => {
    if (typeof wx.nextTick === 'function') {
      wx.nextTick(() => ensureCustomTabBarVisibleNow())
      return
    }
    ensureCustomTabBarVisibleNow()
  }, TAB_BAR_SYNC_DELAY_MS)
}

function ensureCustomTabBarVisibleNow(): void {
  const pages = getCurrentPages()
  for (let i = pages.length - 1; i >= 0; i--) {
    const p = pages[i] as WechatMiniprogram.Page.Instance<
      WechatMiniprogram.IAnyObject,
      WechatMiniprogram.IAnyObject
    >
    if (typeof p.getTabBar !== 'function') continue
    const bar = p.getTabBar() as WechatMiniprogram.Component.TrivialInstance | undefined
    if (bar && typeof bar.setData === 'function') {
      bar.setData({ hidden: false })
    }
    return
  }
}
