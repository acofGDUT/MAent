import authApi from '../../../api/auth'
import { getMemberUserInfo } from '../../../api/member-user'
import { getAccessToken } from '../../../utils/request'

function rebindErrorMessage(msg?: string): string {
  const text = (msg || '').trim()
  if (text.includes('AUTH_MOBILE_OCCUPIED')) return '手机号已绑定'
  if (text.includes('AUTH_MOBILE_UNCHANGED')) return '新手机号与当前号码相同'
  if (text.includes('AUTH_OTP_EXPIRED')) return '验证码已过期'
  if (text.includes('AUTH_OTP_REPLAYED')) return '验证码已使用'
  if (text.includes('AUTH_OTP_INVALID') || text.includes('AUTH_OTP_REQUIRED')) return '验证码错误'
  if (text.includes('AUTH_TOKEN') || text.includes('未登录')) return '请先登录'
  return text || '更换失败，请稍后重试'
}

Page({
  data: {
    statusBarHeight: 0,
    currentPhone: '',
    phone: '',
    code: '',
    countdown: 0,
    sending: false,
    submitting: false,
  },

  _timer: null as number | null,

  onLoad() {
    const statusBarHeight = wx.getSystemInfoSync().statusBarHeight || 0
    this.setData({ statusBarHeight })
    if (!getAccessToken()) {
      wx.showToast({ title: '请先登录', icon: 'none' })
      setTimeout(() => this.goBack(), 600)
      return
    }
    void this.loadCurrentPhone()
  },

  onUnload() {
    if (this._timer) {
      clearInterval(this._timer)
      this._timer = null
    }
  },

  async loadCurrentPhone() {
    try {
      const res = await getMemberUserInfo()
      if (res.code !== 0) return
      this.setData({ currentPhone: (res.data?.mobile || '').trim() })
    } catch (e) {
      console.error('[phone-rebind] current mobile', e)
    }
  },

  goBack() {
    wx.navigateBack({
      fail: () => {
        wx.navigateBack()
      },
    })
  },

  onPhoneInput(e: WechatMiniprogram.Input) {
    this.setData({ phone: e.detail.value })
  },

  onCodeInput(e: WechatMiniprogram.Input) {
    this.setData({ code: e.detail.value })
  },

  _startCountdown() {
    this.setData({ countdown: 60 })
    if (this._timer) {
      clearInterval(this._timer)
      this._timer = null
    }
    this._timer = setInterval(() => {
      const next = this.data.countdown - 1
      if (next <= 0) {
        clearInterval(this._timer!)
        this._timer = null
        this.setData({ countdown: 0 })
      } else {
        this.setData({ countdown: next })
      }
    }, 1000) as unknown as number
  },

  async onSendCode() {
    const { phone, countdown, sending, currentPhone } = this.data
    if (countdown > 0 || sending) return
    if (!phone || phone.length !== 11) {
      wx.showToast({ title: '请输入正确的手机号', icon: 'none' })
      return
    }
    if (currentPhone && phone === currentPhone) {
      wx.showToast({ title: '新手机号与当前号码相同', icon: 'none' })
      return
    }
    this.setData({ sending: true })
    try {
      const res = await authApi.mojing.sendVerificationCode(phone, 'bind', {
        showError: false,
        showSuccess: false,
      })
      if (res.code !== 0) {
        wx.showToast({ title: rebindErrorMessage(res.msg), icon: 'none' })
        return
      }
      wx.showToast({ title: '验证码已发送', icon: 'none' })
      this._startCountdown()
    } catch (e) {
      console.error('[phone-rebind] send code', e)
      wx.showToast({ title: '验证码发送失败', icon: 'none' })
    } finally {
      this.setData({ sending: false })
    }
  },

  async onSubmit() {
    const { phone, code, submitting, currentPhone } = this.data
    if (submitting) return
    if (!phone || phone.length !== 11) {
      wx.showToast({ title: '请输入正确的手机号', icon: 'none' })
      return
    }
    if (currentPhone && phone === currentPhone) {
      wx.showToast({ title: '新手机号与当前号码相同', icon: 'none' })
      return
    }
    if (!code || code.length < 4) {
      wx.showToast({ title: '请输入验证码', icon: 'none' })
      return
    }
    this.setData({ submitting: true })
    wx.showLoading({ title: '更换中', mask: true })
    try {
      const res = await authApi.mojing.rebindMobile(phone, code)
      wx.hideLoading()
      if (res.code !== 0) {
        wx.showToast({ title: rebindErrorMessage(res.msg), icon: 'none' })
        return
      }
      wx.showToast({ title: '手机号已更换', icon: 'success' })
      setTimeout(() => {
        wx.navigateBack()
      }, 600)
    } catch (e) {
      wx.hideLoading()
      console.error('[phone-rebind] submit', e)
      wx.showToast({ title: '更换失败，请稍后重试', icon: 'none' })
    } finally {
      this.setData({ submitting: false })
    }
  },
})
