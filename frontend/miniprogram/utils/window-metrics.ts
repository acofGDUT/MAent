/**
 * 代替已弃用的 wx.getSystemInfoSync 中与本页相关的字段；基础库较旧时回落到 getSystemInfoSync。
 */
export function getWindowLayoutMetrics(): { statusBarHeight: number; windowWidth: number } {
  type WxWithWindow = WechatMiniprogram.Wx & {
    getWindowInfo?: () => { statusBarHeight: number; windowWidth: number }
  }
  const wxw = wx as WxWithWindow
  if (typeof wxw.getWindowInfo === 'function') {
    const w = wxw.getWindowInfo()
    return { statusBarHeight: w.statusBarHeight, windowWidth: w.windowWidth }
  }
  const sys = wx.getSystemInfoSync()
  return { statusBarHeight: sys.statusBarHeight, windowWidth: sys.windowWidth }
}

const rpxToPx = (rpx: number, windowWidth: number) => Math.ceil((rpx * windowWidth) / 750)

/**
 * 初值：`headerOffset ≈` 固定顶栏实际高度，避免用 Figma「设计稿 px」缩放出的值过大，在顶栏与滚动内容之间留出白带。
 * 精确值：在页面 `onReady` 中调用 {@link syncPageHeaderOffsetPx}。
 */
export function provisionalHeaderOffsetPx(
  statusBarHeight: number,
  windowWidth: number,
  /** 与自定义导航 `.nav-bar` 内 `min-height` + `padding-bottom` 等相关的 rpx 总和（不含状态栏） */
  navBodyRpx: number
): number {
  return statusBarHeight + rpxToPx(navBodyRpx, windowWidth)
}

/**
 * 测量固定顶栏高度并写入页面 data（默认 `headerOffset`），与 `padding-top` / `scroll-view` 高度一致，消除顶栏下误判留白。
 */
export function syncPageHeaderOffsetPx(
  page: WechatMiniprogram.Page.Instance<WechatMiniprogram.IAnyObject, WechatMiniprogram.IAnyObject>,
  selector: string,
  dataKey: string = 'headerOffset'
): void {
  wx.nextTick(() => {
    wx.createSelectorQuery()
      .select(selector)
      .boundingClientRect()
      .exec((res) => {
        const rect = res?.[0] as WechatMiniprogram.BoundingClientRectCallbackResult | undefined
        if (!rect?.height || rect.height <= 0) return
        page.setData({ [dataKey]: Math.ceil(rect.height) } as WechatMiniprogram.IAnyObject)
      })
  })
}
