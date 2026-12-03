import type { HubFunctionCardView } from './hub-function-card'

interface CachedResult {
  role: 'hub_result'
  msgKey: string
  sentAtMs?: number
  content?: string
  hubResultCard: HubFunctionCardView
}

function cacheKey(accountId: string, sessionId: string): string {
  return accountId && sessionId
    ? `hub_results_v1:${encodeURIComponent(accountId)}:${encodeURIComponent(sessionId)}` : ''
}

export function readHubResultCache(accountId: string, sessionId: string): CachedResult[] {
  const key = cacheKey(accountId, sessionId)
  if (!key) return []
  try {
    const value = wx.getStorageSync(key)
    if (!Array.isArray(value)) return []
    return value.filter((row) => row?.role === 'hub_result' && typeof row.msgKey === 'string'
      && row.hubResultCard?.cardKind === 'result' && row.hubResultCard.fromServer).slice(-80)
  } catch { return [] }
}

/** 只给时间轴上已有、却缺时间戳的结果卡补上缓存里的完成时间，不把旧卡重新贴到当前分钟。 */
export function applyHubResultCacheTimes<T extends {
  role?: string
  msgKey?: string
  sentAtMs?: number
}>(messages: T[] | undefined, cached: CachedResult[] | undefined): T[] {
  const list = messages || []
  if (!cached?.length) return list
  const times = new Map<string, number>()
  cached.forEach((row) => {
    const key = String(row.msgKey || '').trim()
    const ts = Number(row.sentAtMs) || 0
    if (key && ts > 0) times.set(key, ts)
  })
  if (!times.size) return list
  return list.map((item) => {
    if (item.role !== 'hub_result') return item
    if (Number(item.sentAtMs) > 0) return item
    const ts = times.get(String(item.msgKey || '').trim()) || 0
    return ts > 0 ? { ...item, sentAtMs: ts } : item
  })
}

export function writeHubResultCache(accountId: string, sessionId: string, messages: Array<{
  role?: string; msgKey?: string; sentAtMs?: number; content?: string; hubResultCard?: HubFunctionCardView
}>): void {
  const key = cacheKey(accountId, sessionId)
  if (!key) return
  const rows = messages.filter((row) => row.role === 'hub_result' && row.msgKey
    && row.hubResultCard?.cardKind === 'result' && row.hubResultCard.fromServer).slice(-80).map((row) => {
      const { skinAnalysisLoading, skinAnalysisExpanded, skinAnalysisDetail, actionPending, actionPendingLabel, ...card } = row.hubResultCard!
      return { role: 'hub_result', msgKey: row.msgKey, sentAtMs: row.sentAtMs, content: row.content, hubResultCard: card }
    })
  try { wx.setStorageSync(key, rows) } catch { /* 缓存不可用时仍可继续查看当前对话。 */ }
}
