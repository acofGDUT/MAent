import { weixinMiniAppLoginWithPhoneCode } from '../../utils/weixin-mini-login'

Component({
  properties: {
    visible: {
      type: Boolean,
      value: false,
    },
  },

  data: {
    isAgreed: false,
  },

  observers: {
    visible(v: boolean) {
      if (!v) this.setData({ isAgreed: false })
    },
  },

  methods: {
    onMaskTap() {
      this.triggerEvent('close')
    },

    onToggleAgreed() {
      this.setData({ isAgreed: !this.data.isAgreed })
    },

    onQuickLoginTap() {
      if (!this.data.isAgreed) {
        wx.showToast({ title: '请先阅读并勾选协议', icon: 'none' })
      }
    },

    async handleGetPhoneNumber(e: WechatMiniprogram.CustomEvent) {
      if (!this.data.isAgreed) {
        wx.showToast({ title: '请先阅读并勾选协议', icon: 'none' })
        return
      }
      const detail = e.detail as { errMsg?: string; code?: string }
      const errMsg = String(detail.errMsg || '')
      if (errMsg && !errMsg.includes('ok')) {
        const denied =
          errMsg.includes('deny') || errMsg.includes('cancel') || errMsg.includes('拒绝')
        wx.showToast({
          title: denied ? '需要授权手机号才能完成登录' : `获取手机号失败：${errMsg}`,
          icon: 'none',
        })
        return
      }
      const phoneCode = detail.code
      if (!phoneCode) {
        wx.showToast({
          title: '未拿到手机号凭证，请用真机预览重试',
          icon: 'none',
        })
        return
      }
      wx.showLoading({ title: '登录中', mask: true })
      try {
        const result = await weixinMiniAppLoginWithPhoneCode(phoneCode)
        if (!result.ok) {
          const msg = result.msg || '登录失败，请稍后重试'
          if (result.phoneCfgHint) {
            wx.showModal({
              title: '登录失败',
              content: `${msg}\n\n若刚更换小程序 AppID：请在服务端将微信小程序的 AppId、AppSecret 与当前小程序一致后再试。`,
              showCancel: false,
              confirmText: '知道了',
            })
          } else {
            wx.showToast({ title: msg, icon: 'none' })
          }
          return
        }
        wx.showToast({ title: '登录成功', icon: 'success' })
        this.setData({ isAgreed: false })
        this.triggerEvent('success')
      } catch {
        wx.showToast({ title: '登录失败，请稍后重试', icon: 'none' })
      } finally {
        wx.hideLoading()
      }
    },

    onPhoneLoginTap() {
      if (!this.data.isAgreed) {
        wx.showToast({ title: '请先阅读并勾选协议', icon: 'none' })
        return
      }
      this.triggerEvent('phonelogin')
    },

    onAgreementTap() {
      this.triggerEvent('agreement')
    },

    onPrivacyTap() {
      this.triggerEvent('privacy')
    },

    stopTap() {},
  },
})
