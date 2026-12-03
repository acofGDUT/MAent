import { clearBindFlowDraftState } from '../../../utils/bind-flow-state'
import { decodeQrFromImagePath } from '../../utils/decode-qr-from-image'
import { parseQrContent } from '../../utils/qr-parser'

const app = getApp<IAppOption>()

/** 防止 camera / 系统扫码 连续触发多次 */
let scanBusy = false
/** 相册选图解码中（不能与 scanBusy 混用，否则 applyScanResult 会直接 return） */
let albumDecodeBusy = false
/** 为 true 表示已成功解析并即将进入 bind-mirror，onUnload 不清 global deviceInfo */
let scanLeavingAfterSuccessfulParse = false
/** 点击扫描框后识别动效计时器 */
let frameAnimTimer: number | null = null

Page({
  data: {
    statusBarHeight: 0,
    flashOn: false,
    /** camera 组件 flash：关 / 常亮（扫码补光） */
    cameraFlash: 'off' as 'auto' | 'on' | 'off' | 'torch',
    /** 扫描框识别动效（点击框区域触发） */
    frameAnimating: false,
  },

  onLoad() {
    scanLeavingAfterSuccessfulParse = false
    scanBusy = false
    albumDecodeBusy = false
    if (frameAnimTimer) {
      clearTimeout(frameAnimTimer)
      frameAnimTimer = null
    }
    this.setData({ statusBarHeight: wx.getSystemInfoSync().statusBarHeight })
  },

  onShow() {
    // 回到扫码页时允许重新触发扫码，避免前次成功后 scanBusy 残留导致“扫了没反应”
    scanBusy = false
    albumDecodeBusy = false
  },

  onUnload() {
    scanBusy = false
    albumDecodeBusy = false
    if (frameAnimTimer) {
      clearTimeout(frameAnimTimer)
      frameAnimTimer = null
    }
    if (!scanLeavingAfterSuccessfulParse) {
      clearBindFlowDraftState()
    }
    scanLeavingAfterSuccessfulParse = false
  },

  onClose() {
    clearBindFlowDraftState()
    wx.navigateBack({
      fail: () => {
        wx.switchTab({ url: '/pages/chat-detail/index' })
      },
    })
  },

  onScanCloseIconError(e: WechatMiniprogram.CoverImageError) {
    console.error('[scan] 关闭 cover-image 加载失败', e?.detail)
  },

  onAlbumIconError(e: WechatMiniprogram.CoverImageError) {
    console.error('[scan] 相册 cover-image 加载失败', e?.detail)
  },

  onFlashIconError(e: WechatMiniprogram.CoverImageError) {
    console.error('[scan] 闪光灯 cover-image 加载失败', e?.detail)
  },

  /**
   * 相册：直接调起系统相册选图，再用 canvas2d + jsQR 解码（避免 wx.scanCode 全屏扫一扫页）。
   */
  onAlbum() {
    if (scanBusy || albumDecodeBusy) return
    wx.chooseMedia({
      count: 1,
      mediaType: ['image'],
      sourceType: ['album'],
      success: (r) => {
        const path = r.tempFiles[0]?.tempFilePath
        if (!path) {
          wx.showToast({ title: '未选择图片', icon: 'none' })
          return
        }
        albumDecodeBusy = true
        wx.showLoading({ title: '识别中', mask: true })
        decodeQrFromImagePath(this, path)
          .then((text) => {
            if (!text) {
              wx.redirectTo({
                url: `/pages/flow-failure/index?scene=scan&desc=${encodeURIComponent('未识别到有效二维码，可换一张图或改用相机扫描。')}`,
              })
              return
            }
            this.applyScanResult(text)
          })
          .catch((e) => {
            console.error('[scan] album decode', e)
            wx.redirectTo({
              url: `/pages/flow-failure/index?scene=scan&desc=${encodeURIComponent('图片识别失败，请重试或改用相机扫描。')}`,
            })
          })
          .finally(() => {
            wx.hideLoading()
            albumDecodeBusy = false
          })
      },
      fail: (err) => {
        if (err.errMsg?.includes('cancel')) return
        wx.showToast({ title: '无法打开相册', icon: 'none' })
      },
    })
  },

  toggleFlash() {
    const flashOn = !this.data.flashOn
    this.setData({
      flashOn,
      cameraFlash: flashOn ? 'torch' : 'off',
    })
  },

  onTapScanFrame() {
    this.startFrameRecognitionAnim()
  },

  startFrameRecognitionAnim() {
    if (frameAnimTimer) {
      clearTimeout(frameAnimTimer)
      frameAnimTimer = null
    }
    this.setData({ frameAnimating: true })
    frameAnimTimer = setTimeout(() => {
      this.setData({ frameAnimating: false })
      frameAnimTimer = null
    }, 1600) as unknown as number
  },

  onCameraError(e: WechatMiniprogram.CustomEvent) {
    console.error('[Scan] camera error', e.detail)
    wx.showModal({
      title: '无法使用相机',
      content: '请在设置中允许小程序使用摄像头，以便扫码连接魔镜。',
      showCancel: false,
    })
  },

  onCameraScanCode(e: WechatMiniprogram.CustomEvent<{ result: string }>) {
    if (scanBusy) return
    const raw = e.detail?.result
    if (!raw) return
    this.startFrameRecognitionAnim()
    this.applyScanResult(raw)
  },

  applyScanResult(raw: string) {
    if (scanBusy) return
    if (!raw) return

    scanBusy = true
    console.log('[Scan] 扫码结果:', raw)

    const parsed = parseQrContent(raw)

    if (!parsed) {
      console.warn('[Scan] 非魔镜配网码，已忽略内容:', raw.length > 200 ? `${raw.slice(0, 200)}…` : raw)
      scanBusy = false
      wx.redirectTo({
        url: `/pages/flow-failure/index?scene=scan&desc=${encodeURIComponent(
          '请扫描魔镜设备上的配网二维码（需包含设备与 IP 等信息）。当前二维码不是有效的配网码。',
        )}`,
      })
      return
    }

    console.log('[Scan] 解析成功:', parsed)
    app.globalData.deviceInfo = {
      deviceCode: parsed.deviceCode,
      ip: parsed.ip,
      port: parsed.port,
    }

    scanLeavingAfterSuccessfulParse = true
    wx.navigateTo({
      url: '/pages/bind-mirror/index',
      fail: () => {
        scanLeavingAfterSuccessfulParse = false
        scanBusy = false
        clearBindFlowDraftState()
        wx.showToast({ title: '无法打开绑定页', icon: 'none' })
      },
    })
  },
})
