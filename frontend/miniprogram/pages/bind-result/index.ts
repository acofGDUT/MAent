import PairingApi, { type PairingSessionData } from '../../api/pairing'
import { FLOW_FAILURE_GENIE_ILLUSTRATION } from '../../constants/figma-assets'
import {
  clearBindFlowDraftState,
  loadPairingFlowContext,
  updatePairingFlowContext,
} from '../../utils/bind-flow-state'

const MIN_LOADING_MS = 3000
const PAIRING_WAIT_MAX_MS = 5 * 60 * 1000
const PAIRING_POLL_INTERVAL_MS = 2000
const TERMINAL_FAILURES: PairingSessionStatus[] = ['timeout', 'cancelled', 'failed']

let pairingRunId = 0

function delay(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms))
}

function progressCopy(session: PairingSessionData, reconfigure: boolean): { title: string; desc: string } {
  if (reconfigure) {
    if (session.mqttOnlineAt || session.status === 'success') {
      return { title: '网络已经更新...', desc: '魔镜已连上新的 WiFi，正在确认结果' }
    }
    if (session.wifiSentAt || session.status === 'wifi_sent') {
      return { title: '魔镜正在连接新网络...', desc: '请保持魔镜开机，不要关闭页面' }
    }
    return { title: '正在为魔镜更换网络...', desc: '请稍候，不要关闭魔镜' }
  }
  if (session.boundAt) {
    return { title: '正在确认最终结果...', desc: '设备已经绑定，正在完成本次配网会话' }
  }
  if (session.activatedAt) {
    return { title: '魔镜已经激活...', desc: '正在把设备绑定到当前账号' }
  }
  if (session.mqttOnlineAt) {
    return { title: '魔镜已经上线...', desc: '正在完成设备能力激活' }
  }
  if (session.deviceRegisteredAt) {
    return { title: '魔镜注册成功...', desc: '正在等待设备连接消息服务' }
  }
  if (session.wifiSentAt || session.status === 'wifi_sent') {
    return { title: '魔镜正在连接网络...', desc: '设备正在注册，请保持魔镜开机' }
  }
  return { title: '正在确认配网信息...', desc: '请稍候，不要关闭魔镜' }
}

function sessionFailureMessage(session: PairingSessionData): string {
  if (session.lastErrorMessage) return session.lastErrorMessage
  if (session.status === 'timeout') return '本次配网会话已超时，请重新添加设备。'
  if (session.status === 'cancelled') return '本次配网会话已取消，请重新添加设备。'
  return '设备未能完成本次配网，请确认魔镜保持开机后重试。'
}

Page({
  data: {
    phase: 'loading' as 'loading' | 'done' | 'failed',
    loadingTitle: '正在为魔镜编织网络...',
    loadingDesc: '设备注册、上线和激活后将自动绑定',
    resultTitle: '魔镜已就绪！',
    resultDesc: '你的 AI 护肤镜已完成所有配置\n准备好开始你的肌肤管理之旅了',
    retryingOnline: false,
    genieSrc: FLOW_FAILURE_GENIE_ILLUSTRATION,
    reconfigure: false,
  },

  onLoad() {
    void this.startBindFlow()
  },

  onUnload() {
    pairingRunId += 1
  },

  onEnter() {
    const reconfigure = this.data.reconfigure
    clearBindFlowDraftState()
    if (reconfigure) {
      wx.redirectTo({
        url: '/pages/device-manage/index',
        fail: () => wx.switchTab({ url: '/pages/profile/index' }),
      })
      return
    }
    wx.switchTab({ url: '/pages/chat-detail/index' })
  },

  async startBindFlow() {
    const runId = ++pairingRunId
    const startedAt = Date.now()
    const context = loadPairingFlowContext()
    const reconfigure = context?.operationType === 'reconfigure'
    if (!context?.sessionId || !context.pairingToken) {
      this.setData({
        phase: 'failed',
        resultDesc: '没有找到有效的配网会话，请重新添加设备。',
        retryingOnline: false,
      })
      return
    }

    this.setData({
      phase: 'loading',
      reconfigure,
      loadingTitle: reconfigure ? '正在为魔镜更换网络...' : '正在为魔镜编织网络...',
      loadingDesc: reconfigure ? 'WiFi 下发后等待设备重新上线' : '设备注册、上线和激活后将自动绑定',
      retryingOnline: false,
    })

    const deadline = Date.now() + PAIRING_WAIT_MAX_MS
    let wifiSentConfirmed = context.wifiSentConfirmed === true
    let bindSubmitted = context.status === 'bound' || context.status === 'success'

    while (Date.now() < deadline && runId === pairingRunId) {
      try {
        if (context.localWifiDelivered && !wifiSentConfirmed) {
          const confirmed = await PairingApi.confirmWifiSent(context.sessionId)
          if (confirmed.code !== 0 || !confirmed.data) {
            const current = await PairingApi.get(context.sessionId)
            if (current.code === 0 && current.data?.wifiSentAt) {
              wifiSentConfirmed = true
            } else if (current.code === 0 && current.data?.deviceRegisteredAt) {
              throw new Error('设备已经注册，但本次 Pairing Session 缺少 wifi-sent 证据，链路顺序异常。')
            } else {
              throw new Error(confirmed.msg || '无法确认 WiFi 已交付')
            }
          } else {
            wifiSentConfirmed = true
          }
          updatePairingFlowContext({
            wifiSentConfirmed: true,
            status: confirmed.data?.status || context.status,
          })
        }

        const response = await PairingApi.get(context.sessionId)
        if (response.code !== 0 || !response.data) {
          throw new Error(response.msg || '读取配网进度失败')
        }
        const session = response.data
        updatePairingFlowContext({
          status: session.status,
          deviceId: session.deviceId || undefined,
          wifiSentConfirmed: wifiSentConfirmed || !!session.wifiSentAt,
        })

        if (session.status === 'success' && session.completedAt) {
          if (!session.wifiSentAt) {
            throw new Error('Pairing Session 已完成，但缺少 wifi-sent 证据，不能作为完整配网通过。')
          }
          const rest = Math.max(0, MIN_LOADING_MS - (Date.now() - startedAt))
          if (rest > 0) await delay(rest)
          if (runId !== pairingRunId) return
          this.setData({
            phase: 'done',
            resultTitle: reconfigure ? '网络已更新！' : '魔镜已就绪！',
            resultDesc: reconfigure
              ? '魔镜已连上新的 WiFi\n可以继续使用当前绑定账号'
              : '你的 AI 护肤镜已完成所有配置\n准备好开始你的肌肤管理之旅了',
            retryingOnline: false,
          })
          clearBindFlowDraftState()
          return
        }

        if (TERMINAL_FAILURES.includes(session.status)) {
          throw new Error(sessionFailureMessage(session))
        }

        const copy = progressCopy(session, reconfigure)
        this.setData({ loadingTitle: copy.title, loadingDesc: copy.desc })

        if (!reconfigure && session.activatedAt && session.deviceId && !session.boundAt && !bindSubmitted) {
          bindSubmitted = true
          this.setData({
            loadingTitle: '魔镜已经激活...',
            loadingDesc: '正在把设备绑定到当前账号',
          })
          try {
            const bound = await PairingApi.bindDevice(session.deviceId, '我的魔镜')
            if (bound.code !== 0 || !bound.data?.bound) {
              throw new Error(bound.msg || '绑定设备失败')
            }
          } catch (error) {
            bindSubmitted = false
            throw error
          }
        }
      } catch (error) {
        const message = error instanceof Error ? error.message : '读取配网进度失败'
        if (/超时|取消|失败|不存在|失效|缺少|链路顺序异常|PAIRING_SESSION|DEVICE_BOUND_CONFLICT|DEVICE_NOT_FOUND/i.test(message)) {
          if (runId !== pairingRunId) return
          this.setData({ phase: 'failed', resultDesc: message, retryingOnline: false })
          return
        }
        this.setData({
          loadingTitle: '正在等待网络恢复...',
          loadingDesc: '手机从魔镜热点恢复互联网后会自动继续',
        })
      }
      await delay(PAIRING_POLL_INTERVAL_MS)
    }

    if (runId === pairingRunId) {
      this.setData({
        phase: 'failed',
        resultDesc: '等待设备完成注册和激活超时。可点击重试继续查询本次配网，或重新添加设备。',
        retryingOnline: false,
      })
    }
  },

  onRetryFlow() {
    if (this.data.retryingOnline) return
    this.setData({ retryingOnline: true })
    void this.startBindFlow()
  },

  async onStartOver() {
    pairingRunId += 1
    const context = loadPairingFlowContext()
    if (context && !['success', 'timeout', 'cancelled', 'failed'].includes(context.status)) {
      try {
        await PairingApi.cancel(context.sessionId)
      } catch {
        /* 新会话不会复用旧 Token，继续清理本地状态 */
      }
    }
    clearBindFlowDraftState()
    wx.redirectTo({
      url: '/pages/bind-mirror/index',
      fail: () => wx.showToast({ title: '无法重新开始添加设备', icon: 'none' }),
    })
  },
})
