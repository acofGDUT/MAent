import { clearBindFlowDraftState } from '../../utils/bind-flow-state'
import { normalizeFlowFailureScenario, type FlowFailureScenario } from '../../utils/flow-failure-meta'

/**
 * 独立失败页：用于扫一扫等不便嵌套自定义组件的页面（camera 上层需 cover-view）。
 * 其它流程也可 navigateTo 并带 scene / desc 复用同一套弹窗样式。
 *
 * scene: scan | provisioning | upload | analysis | device_connect
 */
Page({
  data: {
    scenario: 'scan' as FlowFailureScenario,
    desc: '',
  },

  onLoad(query: Record<string, string | undefined>) {
    const raw = query.scene || query.scenario || 'scan'
    const scenario = normalizeFlowFailureScenario(String(raw))
    let desc = ''
    if (query.desc) {
      try {
        desc = decodeURIComponent(query.desc)
      } catch {
        desc = query.desc
      }
    }
    this.setData({ scenario, desc })
  },

  onFlowPrimary() {
    const { scenario } = this.data
    if (scenario === 'scan') {
      wx.redirectTo({
        url: '/package-scan/pages/scan/index',
        fail: () => wx.showToast({ title: '无法打开扫一扫', icon: 'none' }),
      })
      return
    }
    if (scenario === 'device_connect' || scenario === 'provisioning') {
      wx.navigateTo({
        url: '/pages/bind-mirror/index',
        fail: () => wx.showToast({ title: '无法打开页面', icon: 'none' }),
      })
      return
    }
    wx.navigateBack({
      fail: () => {
        wx.switchTab({ url: '/pages/chat-detail/index' })
      },
    })
  },

  onFlowTertiary() {
    const { scenario } = this.data
    if (scenario === 'device_connect' || scenario === 'provisioning') {
      clearBindFlowDraftState()
      wx.redirectTo({
        url: '/pages/bind-mirror/index',
        fail: () => wx.showToast({ title: '无法重新开始添加设备', icon: 'none' }),
      })
      return
    }
    wx.navigateBack({
      fail: () => {
        wx.switchTab({ url: '/pages/chat-detail/index' })
      },
    })
  },
})
