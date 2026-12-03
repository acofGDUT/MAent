import { AGREEMENT_FULL_TEXT } from './agreement-text'
import { PRIVACY_FULL_TEXT } from './privacy-text'

function computeNavBarInnerHeight(): number {
  try {
    const win = wx.getSystemInfoSync()
    const menu = wx.getMenuButtonBoundingClientRect()
    const topGap = menu.top - win.statusBarHeight
    return topGap * 2 + menu.height
  } catch {
    return 44
  }
}

Page({
  data: {
    statusBarHeight: 0,
    navBarInnerHeight: 44,
    scrollHeightPx: 500,
    title: '',
    legalContent: '',
  },

  onLoad(options: Record<string, string | undefined>) {
    const win = wx.getSystemInfoSync()
    const type = options.type === 'privacy' ? 'privacy' : 'agreement'
    const legalContent = type === 'agreement' ? AGREEMENT_FULL_TEXT : PRIVACY_FULL_TEXT
    const navBarInnerHeight = computeNavBarInnerHeight()
    const scrollHeightPx = Math.max(
      200,
      win.windowHeight - win.statusBarHeight - navBarInnerHeight,
    )
    this.setData({
      statusBarHeight: win.statusBarHeight,
      navBarInnerHeight,
      scrollHeightPx,
      title: type === 'agreement' ? '用户协议' : '隐私政策',
      legalContent,
    })
  },

  goBack() {
    wx.navigateBack()
  },
})
