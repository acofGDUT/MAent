import { ONBOARD_HERO_COMPOSITE } from '../../constants/figma-assets'

Page({
  data: {
    statusBarHeight: 0,
    heroComposite: ONBOARD_HERO_COMPOSITE,
  },

  onLoad() {
    const sys = wx.getSystemInfoSync()
    this.setData({ statusBarHeight: sys.statusBarHeight || 44 })
  },

  /** 开始连接设备 → 创建 Pairing Session 并连接设备热点 */
  onContinueProvisioning() {
    wx.navigateTo({
      url: '/pages/bind-mirror/index',
      fail: () => wx.showToast({ title: '无法打开连接页', icon: 'none' }),
    })
  },

  /** 稍后再说 → 主对话 Tab */
  onSkipProvisioning() {
    wx.switchTab({ url: '/pages/chat-detail/index' })
  },
})
