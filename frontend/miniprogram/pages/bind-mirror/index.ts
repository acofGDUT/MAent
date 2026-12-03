import PairingApi from '../../api/pairing'
import {
  clearBindFlowDraftState,
  loadPairingFlowContext,
  savePairingFlowContext,
  updatePairingFlowContext,
} from '../../utils/bind-flow-state'

const DEVICE_AP_IP = '192.168.10.1'
const DEVICE_TCP_PORT = 9999
const MIRROR_HOTSPOT_RE = /^MoJing_([A-Za-z0-9_-]+)_AP$/
const TERMINAL_PAIRING_STATUSES: PairingSessionStatus[] = ['success', 'timeout', 'cancelled', 'failed']

const app = getApp<IAppOption>()

let bindMirrorLeavingToWifiSetup = false
let wifiListHandler: WechatMiniprogram.OnGetWifiListCallback | null = null
let pairingSessionCreation: Promise<IPairingFlowContext> | null = null

function mirrorDeviceSN(ssid: string): string {
  return MIRROR_HOTSPOT_RE.exec((ssid || '').trim())?.[1] || ''
}

function isUsablePairing(context: IPairingFlowContext | null): context is IPairingFlowContext {
  if (!context || TERMINAL_PAIRING_STATUSES.includes(context.status)) return false
  const expiresAt = Date.parse(context.expiresAt)
  return !Number.isFinite(expiresAt) || expiresAt > Date.now()
}

function requestErrorMessage(error: unknown, fallback: string): string {
  if (error instanceof Error && error.message) return error.message
  if (error && typeof error === 'object') {
    const row = error as Record<string, unknown>
    const message = String(row.errMsg || row.message || '').trim()
    if (message) return message
  }
  return fallback
}

function createPairingSessionOnce(): Promise<IPairingFlowContext> {
  if (pairingSessionCreation) return pairingSessionCreation
  pairingSessionCreation = (async () => {
    try {
      const res = await PairingApi.create()
      if (res.code !== 0 || !res.data?.pairingSessionId || !res.data.pairingToken) {
        throw new Error(res.msg || res.message || '创建配网会话失败')
      }
      return {
        sessionId: res.data.pairingSessionId,
        pairingToken: res.data.pairingToken,
        status: res.data.status,
        expiresAt: res.data.expiresAt,
      }
    } finally {
      pairingSessionCreation = null
    }
  })()
  return pairingSessionCreation
}

function leaveBindMirrorPage(): void {
  const pages = getCurrentPages()
  if (pages.length > 1) {
    wx.navigateBack({
      fail: () => wx.switchTab({ url: '/pages/chat-detail/index' }),
    })
    return
  }
  // 登录后未绑定：splash/登录页 redirect 到配网选择再进本页，栈里没有上一页
  wx.switchTab({ url: '/pages/chat-detail/index' })
}

function cancelCurrentPairingSession(): void {
  const context = loadPairingFlowContext()
  if (!isUsablePairing(context)) return
  void PairingApi.cancel(context.sessionId).catch(() => undefined)
}

function removeWifiListHandler(): void {
  if (!wifiListHandler) return
  try {
    wx.offGetWifiList(wifiListHandler)
  } catch {
    /* ignore */
  }
  wifiListHandler = null
}

function readConnectedMirrorHotspot(): Promise<{ ssid: string; deviceSN: string } | null> {
  return new Promise((resolve) => {
    wx.startWifi({
      fail: () => resolve(null),
      success: () => {
        wx.getConnectedWifi({
          partialInfo: false,
          success: (res) => {
            const ssid = res.wifi?.SSID || ''
            const deviceSN = mirrorDeviceSN(ssid)
            resolve(deviceSN ? { ssid, deviceSN } : null)
          },
          fail: () => resolve(null),
        })
      },
    })
  })
}

Page({
  data: {
    statusBarHeight: 0,
    mirrorHotspotConnected: false,
    connectedSsid: '',
    hotspotSsid: 'MoJing_xxx_AP',
    hotspotConnecting: false,
    pairingReady: false,
    pairingCreating: false,
    pairingError: '',
  },

  onLoad() {
    bindMirrorLeavingToWifiSetup = false
    this.setData({
      statusBarHeight: wx.getSystemInfoSync().statusBarHeight || 44,
    })
    const existing = loadPairingFlowContext()
    if (isUsablePairing(existing)) {
      this.setData({ pairingReady: true, pairingError: '' })
    } else if (existing) {
      clearBindFlowDraftState()
    }
  },

  onShow() {
    // navigateTo 到 WiFi 配网页时本页只会 onHide；返回后恢复正常退出清理语义。
    bindMirrorLeavingToWifiSetup = false
    void this.refreshHotspotStatus()
  },

  onUnload() {
    removeWifiListHandler()
    if (!bindMirrorLeavingToWifiSetup) {
      const context = loadPairingFlowContext()
      if (isUsablePairing(context)) {
        void PairingApi.cancel(context.sessionId).catch(() => undefined)
      }
      clearBindFlowDraftState()
    }
    bindMirrorLeavingToWifiSetup = false
  },

  async onCreatePairingSession(): Promise<IPairingFlowContext | null> {
    const existing = loadPairingFlowContext()
    if (isUsablePairing(existing)) {
      this.setData({ pairingReady: true, pairingError: '' })
      return existing
    }

    const connected = await readConnectedMirrorHotspot()
    if (connected) {
      const message = '请先切回可上网网络，创建配网会话成功后再连接魔镜热点。'
      this.setData({ pairingReady: false, pairingError: message })
      wx.showModal({
        title: '需要先连接互联网',
        content: message,
        showCancel: false,
      })
      return null
    }

    clearBindFlowDraftState()
    this.setData({ pairingReady: false, pairingCreating: true, pairingError: '' })
    try {
      const context = await createPairingSessionOnce()
      savePairingFlowContext(context)
      this.setData({ pairingReady: true, pairingError: '' })
      wx.showToast({ title: '配网会话已创建', icon: 'success' })
      return context
    } catch (error) {
      const message = requestErrorMessage(error, '创建配网会话失败')
      this.setData({ pairingReady: false, pairingError: message })
      return null
    } finally {
      this.setData({ pairingCreating: false })
    }
  },

  async refreshHotspotStatus() {
    const connected = await readConnectedMirrorHotspot()
    if (!connected) {
      this.setData({ mirrorHotspotConnected: false, connectedSsid: '', hotspotSsid: 'MoJing_xxx_AP' })
      return
    }
    app.globalData.deviceInfo = {
      deviceSN: connected.deviceSN,
      ip: DEVICE_AP_IP,
      port: DEVICE_TCP_PORT,
    }
    updatePairingFlowContext({ deviceSN: connected.deviceSN })
    this.setData({
      mirrorHotspotConnected: true,
      connectedSsid: connected.ssid,
      hotspotSsid: connected.ssid,
      hotspotConnecting: false,
    })
  },

  async onConnectHotspot() {
    if (this.data.hotspotConnecting || this.data.pairingCreating) return
    const context = loadPairingFlowContext()
    if (!isUsablePairing(context)) {
      this.setData({ pairingReady: false })
      wx.showToast({ title: '请先创建配网会话', icon: 'none' })
      return
    }

    this.setData({ hotspotConnecting: true })
    wx.authorize({
      scope: 'scope.userLocation',
      success: () => this.discoverMirrorHotspots(),
      fail: () => {
        this.setData({ hotspotConnecting: false })
        wx.showModal({
          title: '需要位置权限',
          content: '搜索附近 WiFi 需要位置权限，请在小程序设置中允许位置信息。',
          confirmText: '去设置',
          success: (res) => {
            if (res.confirm) wx.openSetting()
          },
        })
      },
    })
  },

  discoverMirrorHotspots() {
    removeWifiListHandler()
    wx.startWifi({
      fail: () => {
        this.setData({ hotspotConnecting: false })
        wx.showToast({ title: 'WiFi 模块初始化失败', icon: 'none' })
      },
      success: () => {
        wifiListHandler = (res) => {
          removeWifiListHandler()
          const candidates = (res.wifiList || []).filter((wifi) => mirrorDeviceSN(wifi.SSID) !== '')
          if (candidates.length === 0) {
            this.setData({ hotspotConnecting: false })
            wx.showModal({
              title: '未发现魔镜热点',
              content: '请确认魔镜已进入配网模式，或前往手机 WiFi 设置连接 MoJing_ 开头的热点后返回。',
              showCancel: false,
            })
            return
          }
          if (candidates.length === 1) {
            this.connectMirrorHotspot(candidates[0])
            return
          }
          wx.showActionSheet({
            itemList: candidates.map((wifi) => wifi.SSID),
            success: (choice) => this.connectMirrorHotspot(candidates[choice.tapIndex]),
            fail: () => this.setData({ hotspotConnecting: false }),
          })
        }
        wx.onGetWifiList(wifiListHandler)
        wx.getWifiList({
          fail: () => {
            removeWifiListHandler()
            this.setData({ hotspotConnecting: false })
            wx.showToast({ title: '无法获取 WiFi 列表，请手动连接魔镜热点', icon: 'none' })
          },
        })
      },
    })
  },

  connectMirrorHotspot(wifi: WechatMiniprogram.WifiInfo) {
    wx.connectWifi({
      SSID: wifi.SSID,
      BSSID: wifi.BSSID,
      password: '',
      success: () => {
        wx.showToast({ title: '已连接魔镜热点', icon: 'success' })
        setTimeout(() => void this.refreshHotspotStatus(), 500)
      },
      fail: (error) => {
        console.warn('[BindMirror] connectWifi 失败:', error.errMsg)
        this.setData({ hotspotConnecting: false })
        wx.showToast({ title: '自动连接失败，请在系统 WiFi 中手动连接', icon: 'none' })
      },
    })
  },

  onBack() {
    cancelCurrentPairingSession()
    clearBindFlowDraftState()
    leaveBindMirrorPage()
  },

  async onConfirm() {
    const context = loadPairingFlowContext()
    if (!isUsablePairing(context)) {
      this.setData({ pairingReady: false })
      wx.showToast({ title: '请先使用可上网网络创建配网会话', icon: 'none' })
      return
    }
    const connected = await readConnectedMirrorHotspot()
    if (!connected) {
      this.setData({ mirrorHotspotConnected: false, connectedSsid: '' })
      wx.showToast({ title: '请先连接 MoJing_ 开头的魔镜热点', icon: 'none' })
      return
    }

    app.globalData.deviceInfo = {
      deviceSN: connected.deviceSN,
      ip: DEVICE_AP_IP,
      port: DEVICE_TCP_PORT,
    }
    updatePairingFlowContext({ deviceSN: connected.deviceSN })
    bindMirrorLeavingToWifiSetup = true
    wx.navigateTo({
      url: '/pages/wifi-setup/index',
      fail: () => {
        bindMirrorLeavingToWifiSetup = false
        wx.showToast({ title: '无法打开配网页', icon: 'none' })
      },
    })
  },
})
