import authApi from '../../api/auth'
import { getBindStatusForEntry } from '../../utils/device-binding'
import { trackPageAction } from '../../utils/behavior-tracker'

Page({
  data: {
    statusBarHeight: 44,
    phone: '',
    code: '',
    countdown: 0,
    phoneFocused: false,
    codeFocused: false,
    entryFromProfile: false,
    entryFromChat: false,
    entryFromOnboard: false,
  },

  _timer: null as number | null,

  onLoad(options: Record<string, string | undefined>) {
    const statusBarHeight = wx.getSystemInfoSync().statusBarHeight || 44
    const fromProfile = options.from === 'profile'
    const fromChat = options.from === 'chat'
    const fromOnboard = options.from === 'onboard'
    this.setData({
      statusBarHeight,
      entryFromProfile: fromProfile && !fromChat,
      entryFromChat: fromChat,
      entryFromOnboard: fromOnboard,
    })
  },

  onUnload() {
    if (this._timer) {
      clearInterval(this._timer)
      this._timer = null
    }
  },

  onBack() {
    wx.navigateBack({
      fail: () => {
        wx.switchTab({ url: '/pages/chat-detail/index' })
      },
    })
  },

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

  onPhoneInput(e: WechatMiniprogram.Input) {
    this.setData({ phone: e.detail.value })
  },

  onCodeInput(e: WechatMiniprogram.Input) {
    this.setData({ code: e.detail.value })
  },

  onPhoneFocus() {
    this.setData({ phoneFocused: true })
  },

  onPhoneBlur() {
    this.setData({ phoneFocused: false })
  },

  onCodeFocus() {
    this.setData({ codeFocused: true })
  },

  onCodeBlur() {
    this.setData({ codeFocused: false })
  },

  _startSmsCountdown() {
    this.setData({ countdown: 60 })
    if (this._timer) {
      clearInterval(this._timer)
      this._timer = null
    }
    this._timer = setInterval(() => {
      const c = this.data.countdown - 1
      if (c <= 0) {
        clearInterval(this._timer!)
        this._timer = null
        this.setData({ countdown: 0 })
      } else {
        this.setData({ countdown: c })
      }
    }, 1000) as unknown as number
  },

  async onSendCode() {
    const { phone, countdown } = this.data
    if (countdown > 0) return

    if (!phone || phone.length !== 11) {
      wx.showToast({ title: '请输入正确的手机号', icon: 'none' })
      return
    }

    try {
      const res = await authApi.mojing.sendVerificationCode(phone, 'login')
      if (res.code !== 0) return
      this._startSmsCountdown()
    } catch (e) {
      console.error('[phone-login] sendSmsCode', e)
    }
  },

  goAgreement() {
    wx.navigateTo({ url: '/pages/legal/index?type=agreement' })
  },

  goPrivacy() {
    wx.navigateTo({ url: '/pages/legal/index?type=privacy' })
  },

  async onActivate() {
    const { phone, code } = this.data

    if (!phone || phone.length !== 11) {
      wx.showToast({ title: '请输入正确的手机号', icon: 'none' })
      return
    }

    if (!code || code.length < 4) {
      wx.showToast({ title: '请输入验证码', icon: 'none' })
      return
    }

    wx.showLoading({ title: '激活中...', mask: true })

    try {
      const res = await authApi.mojing.loginBySms(
        { mobile: phone, code },
        {
          showLoading: false,
          showSuccess: false,
          showError: false,
        },
      )

      if (res.code === 0 && res.data?.accessToken) {
        trackPageAction(this, 'auth.login_success', { value: 'sms_code' })
        wx.showToast({ title: '激活成功', icon: 'success' })
        setTimeout(() => {
          void this._afterLoginSuccessNavigate()
        }, 600)
      } else {
        wx.showToast({
          title: res.msg || '激活失败，请检查验证码',
          icon: 'none',
        })
      }
    } catch (e) {
      console.error('[phone-login] loginBySms', e)
      wx.showToast({ title: '登录失败，请稍后重试', icon: 'none' })
    } finally {
      wx.hideLoading()
    }
  },
})
