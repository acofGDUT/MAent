import { weixinMiniAppLoginWithPhoneCode } from '../../utils/weixin-mini-login'
import { getBindStatusForEntry } from '../../utils/device-binding'

Page({
  data: {
    statusBarHeight: 0,
    /** 深色激活页标题区：Figma 870:15275 距屏顶 211px，减去状态栏后与稿对齐 */
    heroMarginTop: 156,
    /** 从精灵服务未登录入口进入时，登录成功后返回 profile 而非配网页 */
    entryFromProfile: false,
    /** 从对话页「去登录」进入时，登录成功后 navigateBack 回对话 */
    entryFromChat: false,
    /** 主界面协议勾选：一键登录 / 其他手机号登录前必须勾选 */
    isAgreed: false,
  },

  onLoad(options: Record<string, string | undefined>) {
    const fromProfile = options.step === 'activate' || options.from === 'profile'
    const fromChat = options.from === 'chat'
    const statusBarHeight = wx.getSystemInfoSync().statusBarHeight || 20
    const heroMarginTop = Math.max(40, Math.round(211 - statusBarHeight))
    this.setData({
      statusBarHeight,
      heroMarginTop,
      entryFromProfile: fromProfile && !fromChat,
      entryFromChat: fromChat,
    })
  },

  /** 退出：有上一页则返回，否则回对话首页 */
  onTapExit() {
    wx.navigateBack({
      delta: 1,
      fail: () => {
        wx.switchTab({ url: '/pages/chat-detail/index' })
      },
    })
  },

  /** 未勾选协议时拦截原生手机号能力；勾选后由 open-type=getPhoneNumber 正常拉起授权 */
  onWeChatPhoneLoginTap() {
    if (!this.data.isAgreed) {
      wx.showToast({ title: '请先阅读并勾选协议', icon: 'none' })
    }
  },

  onToggleIsAgreed() {
    this.setData({ isAgreed: !this.data.isAgreed })
  },

  /** 登录成功后：从对话 / profile 来则返回；其余根据是否已绑定设备分流 */
  async _afterLoginSuccessNavigate() {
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

  /**
   * 微信激活：`open-type="getPhoneNumber"` 回调。
   * - 客户端失败：看 `errMsg`（如用户拒绝、开发者工具限制）。
   * - 接口返回「获得手机号失败/获取手机号失败」：多为换 AppID 后后端仍用旧小程序 AppSecret，
   *   需在管理后台「社交客户端 / 微信小程序」配置与当前小程序一致的 AppId + AppSecret。
   */
  async handleGetPhoneNumber(e: WechatMiniprogram.CustomEvent) {
    const detail = e.detail as {
      errMsg?: string
      code?: string
      errno?: number
    }
    console.log('[activate] getPhoneNumber detail', detail)

    if (!this.data.isAgreed) {
      wx.showToast({ title: '请先阅读并勾选协议', icon: 'none' })
      return
    }

    const errMsg = detail.errMsg || ''
    if (errMsg && !errMsg.includes('ok')) {
      const denied =
        errMsg.includes('deny') || errMsg.includes('cancel') || errMsg.includes('拒绝')
      wx.showToast({
        title: denied ? '需要授权手机号才能完成激活' : `获取手机号失败：${errMsg}`,
        icon: 'none',
      })
      return
    }

    const phoneCode = detail.code
    if (!phoneCode) {
      wx.showToast({
        title: '未拿到手机号凭证，请用真机预览重试（开发者工具能力有限）',
        icon: 'none',
      })
      return
    }

    wx.showLoading({ title: '登录中', mask: true })

    try {
      const result = await weixinMiniAppLoginWithPhoneCode(phoneCode)

      if (result.ok) {
        wx.showToast({ title: '激活成功', icon: 'success' })
        setTimeout(() => {
          void this._afterLoginSuccessNavigate()
        }, 1600)
      } else {
        const msg = result.msg || '激活失败，请稍后重试'
        if (result.phoneCfgHint) {
          wx.showModal({
            title: '激活失败',
            content: `${msg}\n\n若刚更换小程序 AppID：请在服务端/管理后台将微信小程序的 AppId、AppSecret 更新为新小程序，与当前开发者工具一致后再试。`,
            showCancel: false,
            confirmText: '知道了',
          })
        } else {
          wx.showToast({ title: msg, icon: 'none' })
        }
      }
    } catch (err: unknown) {
      console.error('[activate] weixinMiniAppLogin 失败', err)
      wx.showModal({
        title: '微信激活失败',
        content: '激活失败，请稍后重试',
        showCancel: false,
        confirmText: '知道了',
      })
    } finally {
      wx.hideLoading()
    }
  },

  /** 其他手机号登录 → Figma 1613:2496 全屏页 */
  onPhoneActivate() {
    if (!this.data.isAgreed) {
      wx.showToast({ title: '请先阅读并勾选协议', icon: 'none' })
      return
    }
    const q: string[] = []
    if (this.data.entryFromProfile) q.push('from=profile')
    if (this.data.entryFromChat) q.push('from=chat')
    wx.navigateTo({
      url: `/pages/phone-login/index${q.length ? '?' + q.join('&') : ''}`,
    })
  },

  goAgreement() {
    wx.navigateTo({ url: '/pages/legal/index?type=agreement' })
  },

  goPrivacy() {
    wx.navigateTo({ url: '/pages/legal/index?type=privacy' })
  },
})
