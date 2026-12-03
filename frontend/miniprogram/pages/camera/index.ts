Page({
  data: {
    statusBarHeight: 0,
    safeAreaBottom: 0,
    headerPaddingTop: 100,
    devicePosition: 'front' as 'front' | 'back',
    flash: 'auto' as 'auto' | 'on' | 'off',
  },

  onLoad() {
    const win = wx.getSystemInfoSync()
    const sb = win.statusBarHeight || 0
    const safe = win.safeArea
    const safeBottom = safe && win.screenHeight ? win.screenHeight - safe.bottom : 0
    this.setData({
      statusBarHeight: sb,
      safeAreaBottom: Math.max(safeBottom, 0),
      headerPaddingTop: sb + 56,
    })
  },

  onClose() {
    wx.navigateBack()
  },

  onCloseIconError(e: WechatMiniprogram.CoverImageError) {
    console.error('[camera] 关闭 cover-image 加载失败', e?.detail)
  },

  onFlipIconError(e: WechatMiniprogram.CoverImageError) {
    console.error('[camera] 反转镜头 cover-image 加载失败', e?.detail)
  },

  onShutterIconError(e: WechatMiniprogram.CoverImageError) {
    console.error('[camera] 快门 cover-image 加载失败', e?.detail)
  },

  onCapture() {
    const ctx = wx.createCameraContext()
    ctx.takePhoto({
      /** 适当降低体积，减轻 /chat/image/upload 压力 */
      quality: 'normal',
      success: (res) => {
        const path = res.tempImagePath
        const ec = this.getOpenerEventChannel?.()
        if (ec && path) {
          ec.emit('cameraCapture', { tempImagePath: path })
        }
        wx.navigateBack()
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

  /** 左下角：前后摄切换（Figma 1613:4635） */
  onFlipCamera() {
    const next: 'front' | 'back' = this.data.devicePosition === 'front' ? 'back' : 'front'
    this.setData({ devicePosition: next })
  },

  toggleFlash() {
    const order: Array<'auto' | 'on' | 'off'> = ['auto', 'on', 'off']
    const idx = order.indexOf(this.data.flash)
    const next = order[(idx + 1) % 3]
    const toast: Record<'auto' | 'on' | 'off', string> = {
      auto: '闪光灯：自动',
      on: '闪光灯：开',
      off: '闪光灯：关',
    }
    this.setData({ flash: next })
    wx.showToast({ title: toast[next], icon: 'none', duration: 900 })
  },

  onFlashIconError(e: WechatMiniprogram.CoverImageError) {
    console.error('[camera] 闪光灯 cover-image 加载失败', e?.detail)
  },
})
