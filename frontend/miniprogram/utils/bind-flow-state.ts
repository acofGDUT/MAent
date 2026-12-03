/**
 * 添加设备流程（Pairing Session → 连接热点 → WiFi 配网 → 绑定结果）中的临时状态。
 * Pairing Token 只返回一次，因此需要跨页面和短暂切后台恢复；流程结束后必须清理。
 */

/** 预留：手动输入设备码 / 名称等草稿（与业务扩展对齐） */
export const PAIRING_FLOW_STORAGE_KEY = 'mojing_pairing_flow_context'
export const BIND_FLOW_STORAGE_KEYS = [
  'mojing_bind_draft_device_code',
  'mojing_bind_draft_device_name',
  PAIRING_FLOW_STORAGE_KEY,
] as const

function isPairingFlowContext(value: unknown): value is IPairingFlowContext {
  if (!value || typeof value !== 'object' || Array.isArray(value)) return false
  const row = value as Record<string, unknown>
  return (
    typeof row.sessionId === 'string' &&
    row.sessionId.length > 0 &&
    typeof row.pairingToken === 'string' &&
    row.pairingToken.length > 0 &&
    typeof row.status === 'string' &&
    typeof row.expiresAt === 'string'
  )
}

export function savePairingFlowContext(context: IPairingFlowContext): void {
  try {
    const app = getApp<IAppOption>()
    app.globalData.pairingFlow = { ...context }
  } catch {
    /* ignore */
  }
  try {
    wx.setStorageSync(PAIRING_FLOW_STORAGE_KEY, context)
  } catch {
    /* ignore */
  }
}

export function loadPairingFlowContext(): IPairingFlowContext | null {
  try {
    const app = getApp<IAppOption>()
    if (isPairingFlowContext(app.globalData.pairingFlow)) {
      return { ...app.globalData.pairingFlow }
    }
  } catch {
    /* ignore */
  }
  try {
    const stored = wx.getStorageSync(PAIRING_FLOW_STORAGE_KEY)
    if (isPairingFlowContext(stored)) {
      const context = { ...stored }
      try {
        getApp<IAppOption>().globalData.pairingFlow = context
      } catch {
        /* ignore */
      }
      return context
    }
  } catch {
    /* ignore */
  }
  return null
}

export function updatePairingFlowContext(
  patch: Partial<IPairingFlowContext>,
): IPairingFlowContext | null {
  const current = loadPairingFlowContext()
  if (!current) return null
  const next = { ...current, ...patch }
  savePairingFlowContext(next)
  return next
}

/**
 * 清空 globalData.deviceInfo、本地草稿 Storage。
 * 在流程未完成、用户取消或页面卸载时调用；不要在已成功提交 bind 且需保留上下文时误清。
 */
export function clearBindFlowDraftState(): void {
  try {
    const app = getApp<IAppOption>()
    delete app.globalData.deviceInfo
    delete app.globalData.pairingFlow
    delete app.globalData.bindFlowBaseDevices
  } catch {
    /* ignore */
  }
  for (const k of BIND_FLOW_STORAGE_KEYS) {
    try {
      wx.removeStorageSync(k)
    } catch {
      /* ignore */
    }
  }
}
