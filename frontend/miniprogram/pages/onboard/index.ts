import { ONBOARD_HERO_COMPOSITE } from '../../constants/figma-assets'
import { TAB_BAR_PROFILE_ICON } from '../../constants/ui-assets'
import { getBindStatusForEntry } from '../../utils/device-binding'
import { getAccessToken } from '../../utils/request'

Page({
  data: {
    statusBarHeight: 0,
    heroComposite: ONBOARD_HERO_COMPOSITE,
    profileTabIcon: TAB_BAR_PROFILE_ICON,
    showLoginSheet: false,
    /** 从精灵服务页未登录入口进入：登录成功后返回上一页 */
    entryFromChat: false,
    /** 从 profile 未登录入口进入：登录成功后返回上一页 */
    entryFromProfile: false,
  },

  onLoad(options: Record<string, string | undefined>) {
    this._syncStatusBarHeight()
    const fromChat = options.from === 'chat'
    const fromProfile = options.from === 'profile'
    const forceShowLoginSheet = options.showLoginSheet === '1'
    this.setData({
      entryFromChat: fromChat,
      entryFromProfile: fromProfile,
      showLoginSheet: forceShowLoginSheet,
    })
  },

  onShow() {
    this._syncStatusBarHeight()
  },

  _syncStatusBarHeight() {
    const sys = wx.getSystemInfoSync()
    this.setData({
      statusBarHeight: sys.statusBarHeight || 44,
    })
  },

  /**
   * 未登录：弹登录层；已登录：已绑定进对话，未绑定进绑定引导
   */
  onAddDevice() {
    if (getAccessToken()) {
      void this._afterOnboardLoginNavigate()
      return
    }
    this.setData({ showLoginSheet: true })
  },

  async _afterOnboardLoginNavigate() {
    if (this.data.entryFromChat || this.data.entryFromProfile) {
      wx.navigateBack()
      return
    }
    const bindStatus = await getBindStatusForEntry()
    if (bindStatus === 'unbound') {
      wx.redirectTo({ url: '/pages/provisioning-choice/index' })
      return
    }
    wx.switchTab({ url: '/pages/chat-detail/index' })
  },

  onLoginSheetMaskTap() {
    this.setData({ showLoginSheet: false })
  },

  onLoginSheetSuccess() {
    this.setData({ showLoginSheet: false })
    setTimeout(() => {
      void this._afterOnboardLoginNavigate()
    }, 600)
  },

  goPhoneLoginFromSheet() {
    this.setData({ showLoginSheet: false })
    wx.navigateTo({
      url: this.data.entryFromChat
        ? '/pages/phone-login/index?from=chat'
        : this.data.entryFromProfile
          ? '/pages/phone-login/index?from=profile'
          : '/pages/phone-login/index?from=onboard',
    })
  },

  goLoginAgreement() {
    wx.navigateTo({ url: '/pages/legal/index?type=agreement' })
  },

  goLoginPrivacy() {
    wx.navigateTo({ url: '/pages/legal/index?type=privacy' })
  },

  onDockChat() {
    wx.switchTab({ url: '/pages/chat-detail/index' })
  },

  onDockProfile() {
    wx.switchTab({ url: '/pages/profile/index' })
  },
})
