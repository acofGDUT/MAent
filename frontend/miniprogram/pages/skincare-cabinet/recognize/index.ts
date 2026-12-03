/**
 * 护肤柜 · 拍照识别 — 快门与 `pages/camera/index` 一致：`/assets/icons/camera-shutter.png` + cover-image
 * 拍/选图后进入护肤柜产品识别确认页，保留 Agent 来源以便录入后返回原对话。
 */
import { getAccessToken } from '../../../utils/request'
import { clearPhotoEntrySession, getPhotoEntrySession } from '../../../services/skincare-photo-entry'

Page({
  data: {
    statusBarHeight: 0,
    safeAreaBottom: 0,
    flashOn: false,
    cameraFlash: 'off' as 'auto' | 'on' | 'off' | 'torch',
  },

  _fromAgent: false,
  onLoad(query: Record<string, string | undefined>) {
    this._fromAgent = query.from === 'agent'
    const win = wx.getSystemInfoSync()
    const sb = win.statusBarHeight || 0
    const safe = win.safeArea
    const safeBottom =
      safe && win.screenHeight ? Math.max(0, Math.round(win.screenHeight - safe.bottom)) : 0
    this.setData({
      statusBarHeight: sb,
      safeAreaBottom: Math.max(safeBottom, 16),
    })
  },

  onClose() {
    wx.navigateBack({
      fail: () => {
        wx.switchTab({ url: this._fromAgent ? '/pages/chat-detail/index' : '/pages/skincare-cabinet/index' })
      },
    })
  },

  onCameraError() {
    wx.showModal({
      title: '无法使用相机',
      content: '请在设置中允许小程序使用摄像头，以便拍摄产品。',
      showCancel: false,
    })
  },

  onShutterIconError(e: WechatMiniprogram.CoverImageError) {
    console.error('[skincare-recognize] shutter cover-image 加载失败', e?.detail)
  },

  toggleFlash() {
    const flashOn = !this.data.flashOn
    this.setData({
      flashOn,
      cameraFlash: flashOn ? 'torch' : 'off',
    })
  },

  goToGenieWithImage(tempFilePath: string) {
    if (!getAccessToken()) { wx.showToast({ title: '请先登录后再识别产品', icon: 'none' }); return }
    if (getPhotoEntrySession()?.stage === 'error') clearPhotoEntrySession()
    const url = `/pages/skincare-cabinet/product-entry/index?image=${encodeURIComponent(tempFilePath)}${this._fromAgent ? '&from=agent' : ''}`
    wx.redirectTo({
      url,
      fail: () => wx.navigateTo({
        url,
        fail: () => wx.showToast({ title: '无法打开识别页', icon: 'none' }),
      }),
    })
  },

  onCapture() {
    const ctx = wx.createCameraContext()
    ctx.takePhoto({
      quality: 'normal',
      success: (res) => {
        const path = res.tempImagePath
        if (path) this.goToGenieWithImage(path)
      },
      fail: (res) => {
        const em = (res && res.errMsg) || ''
        let title = '拍摄未成功，请重试'
        if (/auth|deny|permission|授权|authorize/i.test(em)) {
          title = '未获得相机权限，请在设置中开启后重试'
        }
        wx.showToast({ title, icon: 'none', duration: 2800 })
      },
    })
  },

  onAlbum() {
    wx.chooseMedia({
      count: 1,
      mediaType: ['image'],
      sourceType: ['album'],
      sizeType: ['compressed'],
      success: (r) => {
        const path = r.tempFiles[0]?.tempFilePath
        if (path) this.goToGenieWithImage(path)
        else wx.showToast({ title: '未选择图片', icon: 'none' })
      },
      fail: (err) => {
        const msg = String(err?.errMsg || '')
        if (/cancel|取消/i.test(msg)) return
        wx.showToast({ title: '无法打开相册', icon: 'none' })
      },
    })
  },
})
