export type HubTurnMessageRole = 'hub_turn'
export type HubRoundPhase = 'open' | 'task_running' | 'result_closed' | 'new_blank'

export const HUB_TURN_SUMMARY_FALLBACK = '上一轮对话'
export const HUB_TURN_SUMMARY_MAX_CHARS = 36
export const HUB_TURN_STORAGE_KEY = 'mojing-hub-turn-rows'

export const HUB_PLACEHOLDER_OPEN = '和魔镜说点什么…'
export const HUB_PLACEHOLDER_FOLLOW_RESULT = '继续问结果…'
export const HUB_PLACEHOLDER_CURRENT = '补充当前问题…'

const SUGGESTIONS_OPEN = ['用现有产品', '控制在5分钟', '不要用酸']
const SUGGESTIONS_RESULT = ['解释两颊变化', '和上月对比', '调整护理']
const SUGGESTIONS_CURRENT = ['补充细节', '先按这个来', '稍后再说']

export interface HubTurnAnchor {
  summary: string
  scrollTargetMsgKey: string
}

export interface HubTurnListItem {
  imageUrl?: string
  role?: string
  msgKey?: string
  content?: string
  hubResultCard?: {
    title?: string
  }
  hubFunctionCard?: {
    cardKind?: string
    failed?: boolean
  }
}

export interface HubTurnPersistRow {
  msgKey: string
  content: string
  scrollTargetMsgKey?: string
  hubSummaryVariant?: 'conversation' | 'function-result'
  sentAtMs?: number
}

export function clipTurnSummary(text: string, max = HUB_TURN_SUMMARY_MAX_CHARS): string {
  const clipped = String(text || '').replace(/\s+/g, ' ').trim()
  if (!clipped) return HUB_TURN_SUMMARY_FALLBACK
  if (clipped.length <= max) return clipped
  return `${clipped.slice(0, max)}…`
}

export function isPlaceholderAiContent(content: string | undefined): boolean {
  const c = String(content || '').trim()
  return !c || c === '…' || c === '正在思考中...'
}

export function stripTimeMessages<T extends { role?: string }>(messages: T[] | undefined): T[] {
  return (messages || []).filter((item) => item.role !== 'time')
}

function isHardwareDialogueHandoffMsgKey(msgKey?: string): boolean {
  return String(msgKey || '').startsWith('hub-hardware-handoff:')
}

function isHubDailyGreetingMsgKey(msgKey?: string): boolean {
  return String(msgKey || '') === 'hub-daily-greeting'
}

function isEphemeralHubChromeMsgKey(msgKey?: string): boolean {
  return isHardwareDialogueHandoffMsgKey(msgKey) || isHubDailyGreetingMsgKey(msgKey)
}

function hubResultKeyParts(msgKey?: string): { kind: string; id: string } | null {
  const raw = String(msgKey || '')
  if (!raw.startsWith('hub-result-')) return null
  const rest = raw.slice('hub-result-'.length)
  const kinds = ['skin-analysis', 'deep-report', 'skin-diary', 'skincare-cabinet']
  const kind = kinds.find((item) => rest === item || rest.startsWith(`${item}-`))
  if (!kind) return null
  return { kind, id: rest.slice(kind.length).replace(/^-/, '') }
}

function hubResultKeysOverlap(left?: string, right?: string): boolean {
  if (left && right && left === right) return true
  const a = hubResultKeyParts(left)
  const b = hubResultKeyParts(right)
  if (!a || !b || a.kind !== b.kind) return false
  if (!a.id || !b.id || a.id === 'latest' || b.id === 'latest') return true
  return a.id === b.id || a.id.includes(b.id) || b.id.includes(a.id)
}

export function isTopicShiftSend(
  userText: string,
  anchor: HubTurnAnchor | null,
  opts?: { forceFollowUp?: boolean },
): boolean {
  if (opts?.forceFollowUp) return false
  if (!anchor) return false
  // 结果卡已经明确结束上一轮，因此后续普通发送一律开启新轮。不要在前端
  // 用关键词猜测语义，否则“再做一个护肤方案”等共享旧主题词的新需求会
  // 被错误追加到已结束轮次。forceFollowUp 仅留给同一决策卡的结构化操作。
  return Boolean(String(userText || '').trim())
}

export function resultTitlesFromCompletedProgress(
  cards: Array<{ status?: string; title?: string }> | undefined,
): string[] {
  return (cards || [])
    .filter((card) => card && card.status === 'completed')
    .map((card) => String(card.title || '').trim())
    .filter(Boolean)
}

export function resolveClosedTurnAnchor(
  messages: HubTurnListItem[],
  resultTitles: string[],
): HubTurnAnchor | null {
  const list = stripTimeMessages(messages)
  /**
   * 结果卡是轮次的结束边界。它后面的追问并不会抹掉这个边界；否则用户
   * 先追问一句、再提出新需求时，前端会因为找不到锚点而继续把消息追加到
   * 已结束轮次。只有已经插入新的 hub_turn 边界，才说明本次结果已被承接。
   *
   * 3.13 已将完成结果投影为 `hub_result`。以这张卡作为明确边界，避免仅
   * 因 generationProgressCards 里还保留着一张旧完成卡，就反复插入“上一轮”。
   */
  const lastResultIndex = (() => {
    for (let i = list.length - 1; i >= 0; i -= 1) {
      if (list[i].role === 'hub_result' && list[i].msgKey) return i
    }
    return -1
  })()
  if (lastResultIndex < 0) return null
  const hasNewRoundAfterResult = list
    .slice(lastResultIndex + 1)
    .some((m) => m.role === 'hub_turn')
  if (hasNewRoundAfterResult) return null

  let lastAi: HubTurnListItem | null = null
  for (let i = lastResultIndex - 1; i >= 0; i -= 1) {
    const m = list[i]
    if (m.role === 'hub_turn') continue
    if (m.role === 'ai' && !isPlaceholderAiContent(m.content) && m.msgKey) {
      lastAi = m
      break
    }
  }
  const lastResult = list[lastResultIndex]
  const title = String(lastResult?.hubResultCard?.title || '').trim()
    || resultTitles[resultTitles.length - 1]
    || String(lastResult?.content || '').trim()
  const summary = clipTurnSummary(title || lastAi?.content || '')
  const scrollTargetMsgKey =
    lastResult?.msgKey ||
    lastAi?.msgKey ||
    [...list].reverse().find((m) => m.msgKey && m.role !== 'hub_turn')?.msgKey ||
    ''
  if (!scrollTargetMsgKey) return null
  return { summary, scrollTargetMsgKey }
}

export function hubTurnDisplayLabel(summary: string): string {
  return `上一轮：${clipTurnSummary(summary)}`
}

function messageMatchesUnreadTask<T extends {
  role?: string
  msgKey?: string
  hubResultCard?: {
    taskId?: string
    cardId?: string
    reportId?: string
    resultId?: string
  }
}>(item: T, unreadTaskId: string): boolean {
  const id = String(unreadTaskId || '').trim()
  if (!id || item.role !== 'hub_result') return false
  const card = item.hubResultCard
  const keys = [
    card?.taskId,
    card?.cardId,
    card?.reportId,
    card?.resultId,
    item.msgKey,
  ]
  return keys.some((key) => {
    const text = String(key || '').trim()
    return Boolean(text) && (text === id || text.endsWith(id) || text.includes(`:${id}`))
  })
}

/** 结果完成后进入：上一轮入口是页头 chrome，不写进时间轴。 */
export function resolvePreviousRoundChrome<T extends {
  role?: string
  msgKey?: string
  content?: string
  hubResultCard?: {
    title?: string
    taskId?: string
    cardId?: string
    reportId?: string
    resultId?: string
  }
}>(
  timeline: T[] | undefined,
  unreadTaskId: string,
  resultTitle: string,
): HubTurnAnchor | null {
  const full = stripTimeMessages(timeline)
  let resultIndex = full.findIndex((item) => messageMatchesUnreadTask(item, unreadTaskId))
  if (resultIndex < 0) {
    for (let i = full.length - 1; i >= 0; i -= 1) {
      if (full[i].role === 'hub_result') {
        resultIndex = i
        break
      }
    }
  }
  const search = resultIndex >= 0 ? full.slice(0, resultIndex) : full
  const prior = [...search].reverse().find((item) => (
    (item.role === 'user' || item.role === 'ai') && item.msgKey && !isEphemeralHubChromeMsgKey(item.msgKey)
  ))
  const target = prior?.msgKey || (resultIndex >= 0 ? full[resultIndex].msgKey : '') || ''
  if (!target) return null
  const title = String(resultTitle || '').trim()
    || String(resultIndex >= 0 ? full[resultIndex].hubResultCard?.title : '')
    || String(prior?.content || '').trim()
  return {
    summary: hubTurnDisplayLabel(title),
    scrollTargetMsgKey: target,
  }
}

function lastIndexOfRole(list: HubTurnListItem[], role: string): number {
  for (let i = list.length - 1; i >= 0; i -= 1) {
    if (list[i].role === role) return i
  }
  return -1
}

function hasLiveProcessAfter(list: HubTurnListItem[], startIndex: number): boolean {
  return list.slice(Math.max(0, startIndex)).some((item) => {
    if (item.role !== 'hub_card') return false
    return item.hubFunctionCard?.cardKind === 'task' && !item.hubFunctionCard?.failed
  })
}

export function resolveHubRoundPhase(messages: HubTurnListItem[] | undefined): HubRoundPhase {
  const list = stripTimeMessages(messages)
  const lastResult = lastIndexOfRole(list, 'hub_result')
  const lastTurn = lastIndexOfRole(list, 'hub_turn')
  if (lastTurn >= 0 && lastTurn > lastResult) {
    return hasLiveProcessAfter(list, lastTurn) ? 'task_running' : 'new_blank'
  }
  if (lastResult >= 0) {
    if (hasLiveProcessAfter(list, lastResult + 1)) return 'task_running'
    return 'result_closed'
  }
  if (hasLiveProcessAfter(list, 0)) return 'task_running'
  return 'open'
}

/** 当前轮的自然起点：结果卡/换题条是边界，边界本身只在完整历史中展示。 */
export function naturalHubWindowStartIndex(messages: HubTurnListItem[] | undefined): number {
  const list = stripTimeMessages(messages)
  if (!list.length) return 0
  const phase = resolveHubRoundPhase(list)
  const lastResult = lastIndexOfRole(list, 'hub_result')
  const lastTurn = lastIndexOfRole(list, 'hub_turn')
  if (phase === 'new_blank' || (phase === 'task_running' && lastTurn > lastResult)) {
    return Math.min(list.length, Math.max(0, lastTurn + 1))
  }
  if (lastResult >= 0) return lastResult
  for (let i = list.length - 1; i >= 0; i -= 1) {
    if (list[i].role === 'user') return i
  }
  let count = 0
  let start = list.length
  for (let i = list.length - 1; i >= 0; i -= 1) {
    start = i
    count += 1
    if (count >= 2) break
  }
  return Math.max(0, start)
}

export function computeHubWindowStartIndex(
  messages: HubTurnListItem[] | undefined,
  stickyMsgKey?: string,
): number {
  const list = stripTimeMessages(messages)
  if (!list.length) return 0
  const natural = naturalHubWindowStartIndex(list)
  const lastResult = lastIndexOfRole(list, 'hub_result')
  const lastTurn = lastIndexOfRole(list, 'hub_turn')
  // A result closes the round but must not hide its in-view photo and explanation.
  // Only an explicit new-round boundary invalidates the current window anchor.
  const roundFloor = lastTurn >= 0 ? lastTurn + 1 : 0
  const sticky = String(stickyMsgKey || '').trim()
  if (!sticky) return natural
  const idx = list.findIndex((item) => item.msgKey === sticky)
  if (idx < 0) return natural
  // 镜端承接气泡要一直留在首屏，不能被稍后插入的结果卡把窗口推走。
  if (isHubDailyGreetingMsgKey(sticky)) {
    // 问候气泡贴在时间轴末尾。若本轮结果卡还在问候前面，首屏要一起露出，
    // 否则上拉历史时用户会觉得结果卡“根本没进对话”。
    if (lastResult >= 0 && lastResult < idx && lastResult >= roundFloor) return lastResult
    return idx
  }
  if (isHardwareDialogueHandoffMsgKey(sticky)) {
    let start = idx
    for (let i = idx - 1; i >= 0; i -= 1) {
      if (list[i].role === 'hub_turn') break
      if (list[i].role === 'user') {
        start = i
        break
      }
    }
    return start
  }
  if (roundFloor > 0 && idx < roundFloor) return natural
  // Preserve the active photo exchange, not an unrelated stale text anchor.
  if (idx < lastResult && !list.slice(idx, lastResult).some((item) => item.role === 'user' && item.imageUrl)) return natural
  if (idx > natural) return natural
  return idx
}

export function sliceHubCurrentRound<T extends HubTurnListItem>(
  messages: T[] | undefined,
  stickyMsgKey?: string,
  viewingHistory = false,
): T[] {
  const list = stripTimeMessages(messages)
  if (viewingHistory || !list.length) return list
  const start = computeHubWindowStartIndex(list, stickyMsgKey)
  // 普通问答仍按当前轮收起；结果卡是可回看的产物，换题后也留在对话时间轴。
  return list.filter((item, index) => index >= start || item.role === 'hub_result')
}

export function hubPlaceholderForPhase(phase: HubRoundPhase, viewingHistory = false): string {
  if (viewingHistory) return HUB_PLACEHOLDER_OPEN
  if (phase === 'result_closed') return HUB_PLACEHOLDER_FOLLOW_RESULT
  if (phase === 'task_running' || phase === 'new_blank') return HUB_PLACEHOLDER_CURRENT
  return HUB_PLACEHOLDER_OPEN
}

export function hubSuggestionsForPhase(phase: HubRoundPhase, _viewingHistory = false): string[] {
  void _viewingHistory
  if (phase === 'result_closed') return SUGGESTIONS_RESULT.slice(0, 3)
  if (phase === 'task_running' || phase === 'new_blank') return SUGGESTIONS_CURRENT.slice(0, 3)
  return SUGGESTIONS_OPEN.slice(0, 3)
}

export function mergeHubConversation<T extends { role?: string; msgKey?: string }>(
  full: T[] | undefined,
  incoming: T[] | undefined,
  previousWindow: T[] | undefined = [],
): T[] {
  const fullList = stripTimeMessages(full)
  const next = stripTimeMessages(incoming)
  if (!next.length) return fullList
  if (!fullList.length) return next

  const fullKeys = new Set(fullList.map((item) => item.msgKey).filter(Boolean) as string[])
  const nextKeys = new Set(next.map((item) => item.msgKey).filter(Boolean) as string[])
  const oldestFullKey = fullList.find((item) => item.msgKey)?.msgKey
  const incomingContainsOldest = Boolean(oldestFullKey && nextKeys.has(oldestFullKey))
  const shared = [...nextKeys].filter((key) => fullKeys.has(key)).length
  const looksLikeFullReplace = incomingContainsOldest
    || (next.length >= fullList.length && shared >= Math.max(1, Math.floor(fullList.length * 0.5)))

  const removed = new Set(
    stripTimeMessages(previousWindow)
      .map((item) => item.msgKey)
      .filter((key): key is string => Boolean(key) && !nextKeys.has(String(key))),
  )

  const byKey = new Map<string, T>()
  fullList.forEach((item) => {
    if (item.msgKey) byKey.set(item.msgKey, item)
  })
  next.forEach((item) => {
    if (item.msgKey) byKey.set(item.msgKey, item)
  })

  if (looksLikeFullReplace) {
    const extras = fullList.filter((item) => {
      const key = item.msgKey
      if (!key || nextKeys.has(key) || removed.has(key)) return false
      if (item.role === 'hub_turn' || isEphemeralHubChromeMsgKey(item.msgKey)) return true
      if (item.role !== 'hub_result') return false
      const card = (item as {
        hubResultCard?: { fromServer?: boolean; revision?: number; cardId?: string }
      }).hubResultCard
      if (!card?.fromServer || !(card.revision || card.cardId)) return false
      return !next.some((row) => row.role === 'hub_result' && hubResultKeysOverlap(row.msgKey, key))
    })
    return [...next, ...extras]
      .filter((item) => !item.msgKey || !removed.has(item.msgKey))
      .map((item) => (item.msgKey && byKey.get(item.msgKey)) || item)
  }

  const order = fullList.filter((item) => !item.msgKey || !removed.has(item.msgKey))
  const seen = new Set(order.map((item) => item.msgKey).filter(Boolean) as string[])
  next.forEach((item) => {
    if (item.msgKey && !seen.has(item.msgKey) && !removed.has(item.msgKey)) {
      order.push(item)
      seen.add(item.msgKey)
    }
  })
  return order.map((item) => (item.msgKey && byKey.get(item.msgKey)) || item)
}

function readTurnStore(): Record<string, HubTurnPersistRow[]> {
  try {
    const raw = wx.getStorageSync(HUB_TURN_STORAGE_KEY)
    if (raw && typeof raw === 'object' && !Array.isArray(raw)) {
      return raw as Record<string, HubTurnPersistRow[]>
    }
  } catch {
    /* ignore */
  }
  return {}
}

export function readPersistedHubTurns(sessionId: string): HubTurnPersistRow[] {
  const id = String(sessionId || '').trim()
  if (!id) return []
  const rows = readTurnStore()[id]
  return Array.isArray(rows) ? rows.filter((row) => row && row.msgKey) : []
}

export function persistHubTurnsFromMessages(
  sessionId: string,
  messages: Array<{
    role?: string
    msgKey?: string
    content?: string
    scrollTargetMsgKey?: string
    hubSummaryVariant?: 'conversation' | 'function-result'
    sentAtMs?: number
  }>,
): void {
  const id = String(sessionId || '').trim()
  if (!id) return
  const rows = stripTimeMessages(messages)
    .filter((item) => item.role === 'hub_turn' && item.msgKey)
    .map((item) => ({
      msgKey: String(item.msgKey),
      content: String(item.content || ''),
      scrollTargetMsgKey: item.scrollTargetMsgKey,
      hubSummaryVariant: item.hubSummaryVariant,
      sentAtMs: item.sentAtMs,
    }))
    .slice(-40)
  const store = readTurnStore()
  store[id] = rows
  try {
    wx.setStorageSync(HUB_TURN_STORAGE_KEY, store)
  } catch {
    /* ignore */
  }
}

export function overlayPersistedHubTurns<T extends {
  role?: string
  msgKey?: string
  content?: string
  scrollTargetMsgKey?: string
  hubSummaryVariant?: 'conversation' | 'function-result'
  sentAtMs?: number
}>(messages: T[] | undefined, rows: HubTurnPersistRow[] | undefined): T[] {
  const list = stripTimeMessages(messages)
  const keys = new Set(list.map((item) => item.msgKey).filter(Boolean) as string[])
  const extra = (rows || []).filter((row) => row.msgKey && !keys.has(row.msgKey)).map((row) => ({
    role: 'hub_turn' as const,
    msgKey: row.msgKey,
    content: row.content,
    scrollTargetMsgKey: row.scrollTargetMsgKey,
    hubSummaryVariant: row.hubSummaryVariant || 'conversation',
    sentAtMs: row.sentAtMs,
  }) as T)
  if (!extra.length) return list
  return [...extra, ...list]
}
