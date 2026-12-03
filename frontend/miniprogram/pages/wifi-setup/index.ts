import PairingApi from '../../api/pairing'
import {
  clearBindFlowDraftState,
  loadPairingFlowContext,
  updatePairingFlowContext,
} from '../../utils/bind-flow-state'
import { agentDebugLog } from '../../utils/agent-debug-log'
import tcpClient, { type WifiItem } from '../../utils/tcp-client'

// #region agent log
const DBG_WIFI = (location: string, message: string, data: Record<string, unknown>, hypothesisId: string) => {
  agentDebugLog(location, message, data, hypothesisId, 'pre')
}
// #endregion

const app = getApp<IAppOption>()

type WifiSetupFailure = { cause: 'tcp' | 'submit'; message: string }

const WIFI_PSK_ERROR_HINT = 'WiFi密码错误，请检查后重试'

/** 设备返回的失败文案中，推断为 WiFi 密码错误时走按钮上方粉字提示，其余仍用全屏失败面板 */
function isLikelyWifiPasswordError(message: string): boolean {
  return /密码|口令|密钥错误|PSK|WPA|认证失败|鉴权失败|wrong\s*password|incorrect\s*password|invalid\s*psk|authentication\s*fail|auth\s*fail/i.test(
    message,
  )
}

/** 为 true 表示已通过 redirectTo 进入 bind-result，onUnload 不清 deviceInfo、不强制关 TCP（bind-result/onLoad 会关） */
let wifiSetupLeftViaRedirectToResult = false

let wifiSetupProgressTimer: ReturnType<typeof setInterval> | null = null
let wifiRefreshRunId = 0

function clearWifiSetupProgressTimer() {
  if (wifiSetupProgressTimer) {
    clearInterval(wifiSetupProgressTimer)
    wifiSetupProgressTimer = null
  }
}

function cancelCurrentPairingSession(): void {
  const context = loadPairingFlowContext()
  if (context && !['success', 'timeout', 'cancelled', 'failed'].includes(context.status)) {
    void PairingApi.cancel(context.sessionId).catch(() => undefined)
  }
}

function initialWifiSetupData(): {
  dropdownOpen: boolean
  selectedWifi: string
  password: string
  passwordVisible: boolean
  wifiError: string
  passwordError: string
  submitPasswordHint: string
  loading: boolean
  wifiRefreshing: boolean
  wifiRefreshError: string
  wifiList: WifiItem[]
  tcpConnecting: boolean
  tcpStatus: string
  tcpProgress: number
  failure: WifiSetupFailure | null
} {
  return {
    dropdownOpen: false,
    selectedWifi: '',
    password: '',
    passwordVisible: false,
    wifiError: '',
    passwordError: '',
    submitPasswordHint: '',
    loading: false,
    wifiRefreshing: false,
    wifiRefreshError: '',
    wifiList: [],
    tcpConnecting: true,
    tcpStatus: '建立魔法连接，请稍候...',
    tcpProgress: 0,
    failure: null,
  }
}

Page({
  data: {
    statusBarHeight: 0,
    dropdownOpen: false,
    selectedWifi: '',
    password: '',
    passwordVisible: false,
    wifiError: '',
    passwordError: '',
    submitPasswordHint: '',
    loading: false,
    wifiRefreshing: false,
    wifiRefreshError: '',
    wifiList: [] as WifiItem[],
    tcpConnecting: true,
    tcpStatus: '建立魔法连接，请稍候...',
    tcpProgress: 0,
    failure: null as WifiSetupFailure | null,
  },

  onLoad() {
    wifiSetupLeftViaRedirectToResult = false
    wifiRefreshRunId += 1
    this.setData({
      statusBarHeight: wx.getSystemInfoSync().statusBarHeight || 44,
      ...initialWifiSetupData(),
    })
    const pairing = loadPairingFlowContext()
    if (!pairing?.sessionId || !pairing.pairingToken) {
      this.setData({
        tcpConnecting: false,
        failure: { cause: 'tcp', message: '本次配网会话已丢失，请重新添加设备' },
      })
      return
    }
    this.initTcpAndScanWifi()
  },

  onUnload() {
    wifiRefreshRunId += 1
    clearWifiSetupProgressTimer()
    if (!wifiSetupLeftViaRedirectToResult) {
      cancelCurrentPairingSession()
      clearBindFlowDraftState()
      try {
        tcpClient.close()
      } catch {
        /* ignore */
      }
    }
    wifiSetupLeftViaRedirectToResult = false
  },

  /** 返回 / 取消：清草稿、断 TCP、回上一页 */
  onCancelWifiSetup() {
    wifiRefreshRunId += 1
    clearWifiSetupProgressTimer()
    cancelCurrentPairingSession()
    clearBindFlowDraftState()
    try {
      tcpClient.close()
    } catch {
      /* ignore */
    }
    wx.navigateBack()
  },

  async _withProgressWhile<T>(
    work: Promise<T>,
    opts: { max: number; intervalMs: number; step: number },
  ): Promise<T> {
    clearWifiSetupProgressTimer()
    wifiSetupProgressTimer = setInterval(() => {
      const cur = this.data.tcpProgress
      if (cur < opts.max) {
        this.setData({ tcpProgress: Math.min(opts.max, cur + opts.step) })
      }
    }, opts.intervalMs)
    try {
      return await work
    } finally {
      clearWifiSetupProgressTimer()
    }
  },

  async initTcpAndScanWifi() {
    const deviceInfo = app.globalData.deviceInfo
    if (!deviceInfo) {
      // #region agent log
      DBG_WIFI('wifi-setup/index.ts:initTcp', 'no_deviceInfo', { page: 'wifi-setup' }, 'A')
      // #endregion
      this.setData({
        tcpConnecting: false,
        failure: { cause: 'tcp', message: '未获取到设备信息，请重新添加设备' },
        tcpProgress: 0,
      })
      return
    }

    const { ip, port } = deviceInfo
    // #region agent log
    DBG_WIFI(
      'wifi-setup/index.ts:initTcp',
      'tcp_connect_start',
      { page: 'wifi-setup', hasIp: !!ip, port: port ?? null },
      'B',
    )
    // #endregion
    console.log('[WifiSetup] 开始连接设备 TCP:', ip, port)

    clearWifiSetupProgressTimer()
    this.setData({
      tcpConnecting: true,
      failure: null,
      submitPasswordHint: '',
      wifiRefreshing: false,
      wifiRefreshError: '',
      tcpProgress: 0,
      tcpStatus: '正在与安全通道握手...',
    })

    try {
      await this._withProgressWhile(tcpClient.connect(ip, port), {
        max: 34,
        intervalMs: 90,
        step: 2,
      })
      console.log('[WifiSetup] TCP 连接成功')
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err)
      // #region agent log
      DBG_WIFI('wifi-setup/index.ts:initTcp', 'tcp_connect_fail', { errMsg: msg.slice(0, 200) }, 'B')
      // #endregion
      console.error('[WifiSetup] TCP 连接失败:', msg)
      this.setData({
        tcpConnecting: false,
        failure: { cause: 'tcp', message: `连接设备失败：${msg}` },
        tcpProgress: 0,
      })
      return
    }

    this.setData({
      tcpProgress: Math.max(this.data.tcpProgress, 38),
      tcpStatus: '建立魔法连接，请稍候...',
    })

    await tcpClient.delay(1000)
    this.setData({ tcpProgress: Math.max(this.data.tcpProgress, 52) })

    this.setData({ tcpStatus: '正在同步魔镜 WiFi 列表...' })
    console.log('[WifiSetup] 开始扫描 WiFi...')

    try {
      const list = await this._withProgressWhile(tcpClient.scanWifi(), {
        max: 94,
        intervalMs: 110,
        step: 2,
      })
      console.log('[WifiSetup] WiFi 列表:', JSON.stringify(list))
      this.setData({
        tcpProgress: 100,
        tcpStatus: '魔法连接即将完成...',
      })
      await new Promise<void>((r) => setTimeout(r, 320))
      this.setData({
        tcpConnecting: false,
        wifiList: list,
        wifiRefreshError: '',
        tcpProgress: 0,
      })

      if (list.length === 0) {
        // #region agent log
        DBG_WIFI('wifi-setup/index.ts:initTcp', 'scan_empty_list', { wifiListLen: 0 }, 'C')
        // #endregion
        this.setData({
          failure: {
            cause: 'tcp',
            message: '设备返回的 WiFi 列表为空，请确认设备正常后重试',
          },
        })
      } else {
        // #region agent log
        DBG_WIFI('wifi-setup/index.ts:initTcp', 'scan_ok', { wifiListLen: list.length }, 'C')
        // #endregion
      }
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err)
      // #region agent log
      DBG_WIFI('wifi-setup/index.ts:initTcp', 'scan_fail', { errMsg: msg.slice(0, 200) }, 'C')
      // #endregion
      console.error('[WifiSetup] 扫描 WiFi 失败:', msg)
      this.setData({
        tcpConnecting: false,
        failure: { cause: 'tcp', message: `获取 WiFi 列表失败：${msg}` },
        tcpProgress: 0,
      })
    }
  },

  onRetryTcp() {
    wifiRefreshRunId += 1
    clearWifiSetupProgressTimer()
    tcpClient.close()
    this.setData({
      tcpConnecting: true,
      failure: null,
      submitPasswordHint: '',
      wifiRefreshing: false,
      wifiRefreshError: '',
      tcpStatus: '建立魔法连接，请稍候...',
      tcpProgress: 0,
    })
    this.initTcpAndScanWifi()
  },

  /** 02 配网失败弹窗 — 主按钮 */
  onWifiFailurePrimary() {
    const f = this.data.failure
    if (!f) return
    if (f.cause === 'submit') {
      this.setData({ failure: null, submitPasswordHint: '' })
      return
    }
    this.onRetryTcp()
  },

  /** 与 bind-result 一致：清草稿、断 TCP、重新开始添加设备 */
  onWifiFailureTertiary() {
    try {
      tcpClient.close()
    } catch {
      /* ignore */
    }
    this.setData({ failure: null })
    cancelCurrentPairingSession()
    clearBindFlowDraftState()
    wx.redirectTo({
      url: '/pages/bind-mirror/index',
      fail: () => {
        wx.showToast({ title: '无法重新开始添加设备', icon: 'none' })
      },
    })
  },

  toggleDropdown() {
    if (this.data.loading || this.data.tcpConnecting || this.data.wifiRefreshing) return
    this.setData({ dropdownOpen: !this.data.dropdownOpen })
  },

  /** 保持当前 TCP 连接，向魔镜重新请求一次周边 WiFi 列表。 */
  async onRefreshWifiList() {
    if (this.data.loading || this.data.tcpConnecting || this.data.wifiRefreshing) return

    const runId = ++wifiRefreshRunId
    this.setData({
      dropdownOpen: true,
      wifiRefreshing: true,
      wifiRefreshError: '',
    })

    try {
      const list = await tcpClient.scanWifi()
      if (runId !== wifiRefreshRunId) return
      this.setData({
        wifiList: list,
        // 保留用户已经选择的网络和输入的密码；一次扫描漏掉已选 SSID
        // 不应打断用户继续提交配网。
        wifiRefreshError: list.length === 0 ? '暂未发现可用网络，可再次刷新' : '',
      })
    } catch (err) {
      if (runId !== wifiRefreshRunId) return
      const msg = err instanceof Error ? err.message : String(err)
      this.setData({
        wifiRefreshError: `刷新失败：${msg}`,
      })
    } finally {
      if (runId === wifiRefreshRunId) {
        this.setData({ wifiRefreshing: false })
      }
    }
  },

  selectWifi(e: WechatMiniprogram.TouchEvent) {
    const name = e.currentTarget.dataset.name as string
    this.setData({ selectedWifi: name, dropdownOpen: false, wifiError: '', submitPasswordHint: '' })
  },

  togglePasswordVisible() {
    this.setData({ passwordVisible: !this.data.passwordVisible })
  },

  onPasswordInput(e: WechatMiniprogram.Input) {
    this.setData({
      password: e.detail.value,
      passwordError: '',
      submitPasswordHint: '',
    })
  },

  async onSubmit() {
    if (this.data.loading || this.data.wifiRefreshing) return

    let hasError = false
    if (!this.data.selectedWifi) {
      this.setData({ wifiError: '请选择一个WiFi网络', submitPasswordHint: '' })
      hasError = true
    }
    if (!this.data.password) {
      this.setData({ passwordError: '请输入WiFi密码', submitPasswordHint: '' })
      hasError = true
    }
    if (hasError) return

    const pairing = loadPairingFlowContext()
    if (!pairing?.sessionId || !pairing.pairingToken) {
      wx.showToast({ title: '配网会话已失效，请重新添加设备', icon: 'none' })
      return
    }

    this.setData({ loading: true, submitPasswordHint: '' })

    try {
      // #region agent log
      DBG_WIFI('wifi-setup/index.ts:onSubmit', 'submit_start', { hasWifi: !!this.data.selectedWifi }, 'D')
      // #endregion
      await tcpClient.setWifi(
        this.data.selectedWifi,
        this.data.password,
        pairing.sessionId,
        pairing.pairingToken,
      )
      updatePairingFlowContext({ localWifiDelivered: true })
      // #region agent log
      DBG_WIFI('wifi-setup/index.ts:onSubmit', 'setWifi_success', { sessionId: pairing.sessionId }, 'D')
      // #endregion
      console.log('[WifiSetup] set_wifi 已收到同 command_id 的明确成功回包')

      // 进入结果页后仅通过后端状态判断，无需保留 TCP 连接，提前关闭避免 30s command timeout 噪声日志。
      try {
        tcpClient.close()
      } catch {
        /* ignore */
      }

      try {
        const confirmed = await PairingApi.confirmWifiSent(pairing.sessionId)
        if (confirmed.code === 0 && confirmed.data) {
          updatePairingFlowContext({
            status: confirmed.data.status,
            wifiSentConfirmed: true,
            deviceId: confirmed.data.deviceId || undefined,
          })
        }
      } catch (error) {
        // 手机仍停留在设备 AP 时可能暂时无公网；结果页会继续确认同一 Session。
        console.warn('[WifiSetup] wifi-sent 暂未确认，进入结果页重试', error)
      }
      wifiSetupLeftViaRedirectToResult = true
      wx.redirectTo({ url: '/pages/bind-result/index' })
    } catch (err) {
      console.error('[WifiSetup] set_wifi 失败:', err)
      const msg = err instanceof Error ? err.message : String(err)
      const psk = isLikelyWifiPasswordError(msg)
      // #region agent log
      DBG_WIFI(
        'wifi-setup/index.ts:onSubmit',
        'setWifi_catch',
        { errMsg: msg.slice(0, 200), treatAsPsk: psk, willShowFailure: !psk },
        'D',
      )
      // #endregion
      if (psk) {
        this.setData({
          loading: false,
          submitPasswordHint: WIFI_PSK_ERROR_HINT,
        })
        return
      }
      this.setData({
        loading: false,
        failure: {
          cause: 'submit',
          message: `配网指令下发失败：${msg}。请检查魔镜热点连接与密码信息后，点击「重新配网」再次尝试。`,
        },
      })
    }
  },
})
