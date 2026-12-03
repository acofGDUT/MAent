export type HubFunctionCardKind = 'info' | 'decision' | 'task' | 'result'

export type HubFunctionPrimaryAction = 'open' | 'retry' | 'progress'
export type HubFunctionSecondaryAction = 'dismiss' | 'cancel'

export interface HubDecisionOptionView {
  optionId: string
  label: string
  sendText: string
}

export interface HubFunctionCardSource {
  kind: 'deep-report' | 'skin-diary' | 'skin-analysis' | 'skincare-cabinet'
  /** Optional server-projected card type. Progress cards fall back to task/result. */
  cardKind?: HubFunctionCardKind
  /** Stable id for a card that is not backed by an external task. */
  cardId?: string
  title?: string
  label?: string
  body?: string
  options?: Array<string | HubDecisionOptionView>
  primaryLabel?: string
  primaryAction?: HubFunctionPrimaryAction
  secondaryLabel?: string
  secondaryAction?: HubFunctionSecondaryAction | ''
  progress?: number
  status?: string
  taskId?: string
  reportId?: string
  resultId?: string
}

export interface HubFunctionCardView {
  revision?: number
  variant?: 'default' | 'summary_collapsed' | 'result_collapsed'
  cardKind: HubFunctionCardKind
  sourceKind: HubFunctionCardSource['kind']
  cardId: string
  title: string
  body: string
  progress: number
  showProgress: boolean
  primaryLabel: string
  primaryAction: HubFunctionPrimaryAction
  secondaryLabel: string
  secondaryAction: HubFunctionSecondaryAction | ''
  failed: boolean
  options: HubDecisionOptionView[]
  selectedOptionId: string
  decisionStatus: '' | 'pending' | 'done'
  /** 用户已触发重试/取消，等待服务端确认时只展示忙碌态。 */
  actionPending?: boolean
  actionPendingLabel?: string
  fromServer: boolean
  /** 结果真正完成的时间；写入对话时优先生效，避免被进页这一刻覆盖。 */
  occurredAtMs?: number
  taskId: string
  reportId: string
  resultId: string
  /** 肤况分析不跳转独立页面，加载后直接在结果卡中展开。 */
  skinAnalysisLoading?: boolean
  skinAnalysisExpanded?: boolean
  skinAnalysisDetail?: {
    content: string
    results: Array<{ label: string; value: string; color: string }>
    advice: string
  }
}

function sourceKindFromServer(value: unknown): HubFunctionCardSource['kind'] {
  const raw = String(value || '').trim()
  if (raw === 'deep_report' || raw === 'deep-report' || raw === 'deep_research') return 'deep-report'
  if (raw === 'skin_analysis' || raw === 'skin-analysis') return 'skin-analysis'
  if (raw === 'skincare_cabinet' || raw === 'skincare-cabinet') return 'skincare-cabinet'
  return 'skin-diary'
}

function record(value: unknown): Record<string, unknown> {
  return value && typeof value === 'object' && !Array.isArray(value)
    ? value as Record<string, unknown>
    : {}
}

function textField(value: Record<string, unknown>, ...keys: string[]): string {
  for (const key of keys) {
    const raw = value[key]
    if (raw !== undefined && raw !== null && String(raw).trim()) return String(raw).trim()
  }
  return ''
}

function resultCompletedAtMs(card: Record<string, unknown>): number {
  const raw = card.completed_at ?? card.completedAt
  if (typeof raw === 'number') return Number.isFinite(raw) && raw > 0 ? raw : 0
  if (typeof raw !== 'string' || !raw.trim()) return 0
  const parsed = Date.parse(raw)
  return Number.isFinite(parsed) && parsed > 0 ? parsed : 0
}

function localizeTechnicalCardBody(kind: HubFunctionCardSource['kind'], raw: string): string {
  const phrases: Partial<Record<HubFunctionCardSource['kind'], Record<string, string>>> = {
    'deep-report': {
      'deep research accepted': '深度报告任务已受理，正在生成。',
      'deep research progress': '正在生成深度报告。',
      'deep research model input prepared': '深度报告生成信息已准备完成。',
      'deep research model output received': '深度报告生成结果已返回，正在整理。',
      'deep research completed': '深度报告已生成，可查看完整内容。',
      'deep research failed': '深度报告生成失败，请稍后重试。',
      'deep research cancelled': '深度报告任务已取消。',
    },
    'skin-diary': {
      'skin diary accepted': '肌肤日记任务已受理，正在生成。',
      'skin diary progress': '正在生成肌肤日记。',
      'skin diary model input prepared': '肌肤日记生成信息已准备完成。',
      'skin diary model output received': '肌肤日记生成结果已返回，正在整理。',
      'skin diary completed': '肌肤日记已生成，可查看护肤安排。',
      'skin diary failed': '肌肤日记生成失败，请稍后重试。',
      'skin diary cancelled': '肌肤日记任务已取消。',
    },
    'skincare-cabinet': {
      'skincare cabinet accepted': '护肤品资料整理任务已受理。',
      'skincare cabinet progress': '正在整理护肤品资料。',
      'skincare cabinet completed': '护肤品资料已整理完成，可查看产品信息。',
      'skincare cabinet failed': '护肤品资料整理失败，请稍后重试。',
      'skincare cabinet cancelled': '护肤品资料整理任务已取消。',
    },
  }
  return phrases[kind]?.[raw.toLowerCase()] || raw
}

export function normalizeDecisionOptions(raw: unknown): HubDecisionOptionView[] {
  if (!Array.isArray(raw)) return []
  const out: HubDecisionOptionView[] = []
  raw.forEach((item) => {
    if (typeof item === 'string') {
      const label = item.trim()
      if (label) out.push({ optionId: '', label, sendText: label })
      return
    }
    const option = record(item)
    const label = textField(option, 'label', 'option_id', 'optionId')
    if (!label) return
    const optionId = textField(option, 'option_id', 'optionId')
    const sendText = textField(option, 'send_text', 'sendText') || label
    out.push({ optionId, label, sendText })
  })
  return out
}

export function decisionConfirmIdempotencyKey(cardId: string, optionId: string): string {
  return `decision:${String(cardId || '').trim()}:${String(optionId || '').trim()}`
}

function isFailedStatus(status?: string): boolean {
  return status === 'failed' || status === 'cancelled'
}

function defaultBody(kind: HubFunctionCardSource['kind'], cardKind: HubFunctionCardKind): string {
  if (cardKind === 'result') {
    if (kind === 'deep-report') return '深度报告生成完毕，点击查看'
    if (kind === 'skin-diary') return '今日肌肤日记已生成，可查看肤况总结和护肤安排。'
    if (kind === 'skin-analysis') return '本次肤况分析已完成，可查看肤况总结和护理建议。'
    return '产品资料已整理完成，可查看产品信息和护肤柜状态。'
  }
  if (kind === 'deep-report') return '正在生成深度报告，完成后可在这里查看。'
  if (kind === 'skin-diary') return '正在生成肌肤日记，完成后可在这里查看。'
  if (kind === 'skin-analysis') return '正在分析肤况，完成后可在这里查看。'
  return '正在识别护肤品。'
}

export function mapProgressCardToHubFunctionCard(
  card: HubFunctionCardSource,
): HubFunctionCardView | null {
  if (!card || !card.kind) return null
  const title = String(card.title || '').trim() || String(card.label || '').trim()
  if (!title) return null
  const failed = isFailedStatus(card.status)
  const completed = card.status === 'completed'
  const progress = Math.max(0, Math.min(100, Math.round(Number(card.progress) || 0)))
  const body = localizeTechnicalCardBody(card.kind, String(card.body || '').trim())

  if (completed) {
    return {
      cardKind: 'result',
      sourceKind: card.kind,
      cardId: String(card.cardId || '').trim(),
      title,
      body: card.kind === 'deep-report' ? defaultBody(card.kind, 'result') : body || defaultBody(card.kind, 'result'),
      progress: 100,
      showProgress: false,
      primaryLabel: '查看',
      primaryAction: 'open',
      secondaryLabel: '',
      secondaryAction: '',
      failed: false,
      options: normalizeDecisionOptions(card.options),
      selectedOptionId: '',
      decisionStatus: '',
      fromServer: false,
      taskId: String(card.taskId || '').trim(),
      reportId: String(card.reportId || '').trim(),
      resultId: String(card.resultId || '').trim(),
    }
  }

  if (failed) {
    return {
      cardKind: 'task',
      sourceKind: card.kind,
      cardId: String(card.cardId || '').trim(),
      title,
      body: '这次没有生成成功。可以重试，或先关掉这张卡。',
      progress: 0,
      showProgress: false,
      primaryLabel: '重试',
      primaryAction: 'retry',
      secondaryLabel: '关掉',
      secondaryAction: 'dismiss',
      failed: true,
      options: [],
      selectedOptionId: '',
      decisionStatus: '',
      fromServer: false,
      taskId: String(card.taskId || '').trim(),
      reportId: String(card.reportId || '').trim(),
      resultId: String(card.resultId || '').trim(),
    }
  }

  const cardKind = card.cardKind || 'task'
  return {
    cardKind,
    sourceKind: card.kind,
    cardId: String(card.cardId || '').trim(),
    title,
    body: body || defaultBody(card.kind, cardKind),
    progress: Math.min(progress, 99),
    showProgress: cardKind === 'task',
    primaryLabel: String(card.primaryLabel || '').trim() || (cardKind === 'info' ? '知道了' : '查看进度'),
    primaryAction: card.primaryAction || (cardKind === 'info' ? 'open' : 'progress'),
    secondaryLabel: String(card.secondaryLabel || '').trim() || (cardKind === 'task' && card.taskId ? '取消' : ''),
    secondaryAction: card.secondaryAction || (cardKind === 'task' && card.taskId ? 'cancel' : ''),
    failed: false,
    options: normalizeDecisionOptions(card.options),
    selectedOptionId: '',
    decisionStatus: '',
    fromServer: false,
    taskId: String(card.taskId || '').trim(),
    reportId: String(card.reportId || '').trim(),
    resultId: String(card.resultId || '').trim(),
  }
}

/** 仅在已有 ≥2 个选项时产出决策卡。选项需 HotGo/Agent 投影后由页面传入，本函数不发明契约。 */
export function mapDecisionCard(input: {
  cardId?: string
  title?: string
  body?: string
  options?: Array<string | HubDecisionOptionView>
  sourceKind?: HubFunctionCardSource['kind']
}): HubFunctionCardView | null {
  const options = normalizeDecisionOptions(input.options)
  if (options.length < 2) return null
  const title = String(input.title || '').trim() || '请选择'
  const body = String(input.body || '').trim() || '选一项后继续。'
  return {
    cardKind: 'decision',
    sourceKind: input.sourceKind || 'skin-diary',
    cardId: String(input.cardId || '').trim(),
    title,
    body,
    progress: 0,
    showProgress: false,
    primaryLabel: '',
    primaryAction: 'open',
    secondaryLabel: '',
    secondaryAction: '',
    failed: false,
    options,
    selectedOptionId: '',
    decisionStatus: 'pending',
    fromServer: false,
    taskId: '',
    reportId: '',
    resultId: '',
  }
}

function mapServerAction(
  raw: unknown,
  fallbackType: HubFunctionPrimaryAction,
  fallbackLabel: string,
): { action: HubFunctionPrimaryAction; label: string } {
  const action = record(raw)
  const type = textField(action, 'action_type', 'actionType')
  const label = textField(action, 'label') || fallbackLabel
  if (type === 'retry') return { action: 'retry', label }
  if (type === 'view_progress') return { action: 'progress', label }
  if (type === 'view_result' || type === 'acknowledge' || type === 'select') {
    return { action: 'open', label }
  }
  return { action: fallbackType, label }
}

/** 把 HotGo/Agent 的 snake_case card envelope 归一成中枢卡视图。 */
export function mapServerFunctionCard(raw: unknown): HubFunctionCardView | null {
  const card = record(raw)
  if (card.dismissed === true) return null
  const cardKind = textField(card, 'card_kind', 'cardKind') as HubFunctionCardKind
  if (cardKind !== 'info' && cardKind !== 'decision' && cardKind !== 'task' && cardKind !== 'result') {
    return null
  }
  const rawTitle = textField(card, 'title')
  if (!rawTitle) return null
  const completedAtMs = cardKind === 'result' ? resultCompletedAtMs(card) : 0
  const sourceKind = sourceKindFromServer(textField(card, 'source_kind', 'sourceKind'))
  const title = sourceKind === 'skin-diary' && /^SkinDiary task$/i.test(rawTitle)
    ? '肌肤日记'
    : sourceKind === 'deep-report' && /^DeepResearch task$/i.test(rawTitle)
      ? '深度报告'
      : sourceKind === 'skincare-cabinet' && /^SkinVault task$/i.test(rawTitle)
        ? '护肤品资料'
        : rawTitle
  const task = record(card.task)
  const result = record(card.result)
  const taskStatus = textField(task, 'status')
  const failed = cardKind === 'task' && (taskStatus === 'failed' || taskStatus === 'cancelled')
  const progress = Math.max(0, Math.min(100, Math.round(Number(task.progress_percent ?? task.progressPercent) || 0)))
  const options = normalizeDecisionOptions(card.options)
  if (cardKind === 'decision' && options.length < 2) return null
  const fallbackPrimary = cardKind === 'result'
    ? { action: 'open' as const, label: '查看' }
    : cardKind === 'task'
      ? (failed
        ? { action: 'retry' as const, label: '重试' }
        : { action: 'progress' as const, label: '查看进度' })
      : { action: 'open' as const, label: '知道了' }
  const primary = mapServerAction(card.primary_action || card.primaryAction, fallbackPrimary.action, fallbackPrimary.label)
  const secondaryRaw = card.secondary_action ?? card.secondaryAction
  const secondary = secondaryRaw
    ? {
      label: textField(record(secondaryRaw), 'label') || (failed ? '关掉' : ''),
      action: (['dismiss', 'cancel'].includes(textField(record(secondaryRaw), 'action_type', 'actionType')) ? textField(record(secondaryRaw), 'action_type', 'actionType') : '') as HubFunctionSecondaryAction | '',
    }
    : ('secondary_action' in card || 'secondaryAction' in card)
      ? { label: '', action: '' as const }
      : { label: failed ? '关掉' : cardKind === 'task' ? '取消' : '', action: failed ? 'dismiss' as const : cardKind === 'task' ? 'cancel' as const : '' as const }
  const decisionStatusRaw = textField(card, 'decision_status', 'decisionStatus')
  const decisionStatus = decisionStatusRaw === 'done' || decisionStatusRaw === 'pending'
    ? decisionStatusRaw
    : (cardKind === 'decision' ? 'pending' : '')
  return {
    revision: Number(card.revision) || 0,
    cardKind,
    sourceKind,
    variant: card.variant === 'summary_collapsed' || card.variant === 'result_collapsed' ? card.variant : 'default',
    cardId: textField(card, 'card_id', 'cardId'),
    title,
    body: sourceKind === 'deep-report' && cardKind === 'result'
      ? defaultBody(sourceKind, 'result')
      : localizeTechnicalCardBody(sourceKind, textField(card, 'body')) || (failed ? '这次没有生成成功。可以重试，或先关掉这张卡。' : defaultBody(sourceKind, cardKind)),
    progress: cardKind === 'result' ? 100 : Math.min(progress, 99),
    showProgress: cardKind === 'task' && !failed && taskStatus !== 'completed',
    primaryLabel: card.primary_action === null || cardKind === 'decision' || (failed && task.retryable === false) ? '' : primary.label,
    primaryAction: primary.action,
    secondaryLabel: cardKind === 'decision' ? '' : secondary.label,
    secondaryAction: cardKind === 'decision' ? '' : secondary.action,
    failed,
    options,
    selectedOptionId: textField(card, 'selected_option_id', 'selectedOptionId'),
    decisionStatus,
    fromServer: true,
    occurredAtMs: completedAtMs || undefined,
    taskId: textField(task, 'task_id', 'taskId') || textField(card, 'task_id', 'taskId'),
    reportId: textField(result, 'result_id', 'resultId', 'content_id', 'contentId'),
    resultId: textField(result, 'result_id', 'resultId', 'content_id', 'contentId'),
  }
}

export function markDecisionOptionSelected(
  card: HubFunctionCardView,
  optionId: string,
): HubFunctionCardView {
  return {
    ...card,
    selectedOptionId: optionId,
    decisionStatus: 'done',
  }
}

/** 已确认的决策卡不再进入对话展示；服务端仍保留 card_json 供幂等回放。 */
export function isCompletedDecisionCard(card?: {
  cardKind?: string
  decisionStatus?: string
} | null): boolean {
  return Boolean(card && card.cardKind === 'decision' && card.decisionStatus === 'done')
}

/** 已完成的任务卡退出界面；结果只来自服务端 result 消息。失败卡仍留给用户关掉。 */
export function isFinishedHubProcessCard(card?: {
  cardKind?: string
  failed?: boolean
  showProgress?: boolean
} | null): boolean {
  return Boolean(card && card.cardKind === 'task' && !card.failed && card.showProgress === false)
}

function dismissedInfoKeySet(raw?: Iterable<string>): Set<string> {
  const out = new Set<string>()
  if (!raw) return out
  for (const key of raw) {
    const value = String(key || '').trim()
    if (value) out.add(value)
  }
  return out
}

export function isDismissedHubInfoMessage<T extends {
  role?: string
  msgKey?: string
  hubFunctionCard?: { cardKind?: string; cardId?: string }
}>(item: T | undefined, dismissedKeys?: Iterable<string>): boolean {
  const card = item?.hubFunctionCard
  if (item?.role !== 'hub_card' || card?.cardKind !== 'info') return false
  const dismissed = dismissedInfoKeySet(dismissedKeys)
  return dismissed.has(String(item.msgKey || '').trim())
    || dismissed.has(String(card.cardId || '').trim())
}

export function splitHubFunctionCards(views: HubFunctionCardView[] | undefined): {
  processCards: HubFunctionCardView[]
  resultCards: HubFunctionCardView[]
} {
  const processCards: HubFunctionCardView[] = []
  const resultCards: HubFunctionCardView[] = []
  for (const view of views || []) {
    if (view.cardKind === 'result') resultCards.push(view)
    else processCards.push(view)
  }
  return { processCards, resultCards }
}

export function hubResultMessageKey(card: HubFunctionCardView): string {
  const id = card.cardId || card.taskId || card.reportId || card.resultId || 'latest'
  return `hub-result-${card.sourceKind}-${id}`
}

const HUB_RESULT_SOURCE_KINDS: HubFunctionCardView['sourceKind'][] = [
  'skin-analysis',
  'deep-report',
  'skin-diary',
  'skincare-cabinet',
]

function addHubResultToken(tokens: Set<string>, value: unknown) {
  const text = String(value || '').trim()
  if (!text || text === 'latest') return
  tokens.add(text)
  const taskMatch = text.match(/(?:^|:)task:(.+)$/)
  if (taskMatch?.[1]) tokens.add(String(taskMatch[1]).trim())
}

export function hubResultIdentityTokens(card?: HubFunctionCardView | null): Set<string> {
  const tokens = new Set<string>()
  if (!card) return tokens
  addHubResultToken(tokens, card.cardId)
  addHubResultToken(tokens, card.taskId)
  addHubResultToken(tokens, hubProcessTaskId(card))
  addHubResultToken(tokens, card.reportId)
  addHubResultToken(tokens, card.resultId)
  return tokens
}

export function parseHubResultMessageKey(msgKey?: string): {
  sourceKind: HubFunctionCardView['sourceKind']
  id: string
} | null {
  const raw = String(msgKey || '')
  if (!raw.startsWith('hub-result-')) return null
  const rest = raw.slice('hub-result-'.length)
  const sourceKind = HUB_RESULT_SOURCE_KINDS.find((kind) => rest === kind || rest.startsWith(`${kind}-`))
  if (!sourceKind) return null
  const id = rest.slice(sourceKind.length).replace(/^-/, '')
  return { sourceKind, id }
}

function hubResultSourceKindOf(item: {
  role?: string
  msgKey?: string
  hubResultCard?: HubFunctionCardView
}): HubFunctionCardView['sourceKind'] | '' {
  const fromCard = item.hubResultCard?.sourceKind
  if (fromCard) return fromCard
  return parseHubResultMessageKey(item.msgKey)?.sourceKind || ''
}

export function hubResultCardsMatch(
  left?: HubFunctionCardView | null,
  right?: HubFunctionCardView | null,
): boolean {
  if (!left || !right || left.sourceKind !== right.sourceKind) return false
  const leftTokens = hubResultIdentityTokens(left)
  const rightTokens = hubResultIdentityTokens(right)
  if (!leftTokens.size || !rightTokens.size) return false
  for (const token of leftTokens) {
    if (rightTokens.has(token)) return true
  }
  return false
}

function hubResultRowsMatch(
  left: { role?: string; msgKey?: string; hubResultCard?: HubFunctionCardView },
  right: { role?: string; msgKey?: string; hubResultCard?: HubFunctionCardView },
): boolean {
  if (left.role !== 'hub_result' || right.role !== 'hub_result') return false
  if (left.msgKey && right.msgKey && left.msgKey === right.msgKey) return true
  if (left.hubResultCard && right.hubResultCard && hubResultCardsMatch(left.hubResultCard, right.hubResultCard)) {
    return true
  }
  const leftParsed = parseHubResultMessageKey(left.msgKey)
  const rightParsed = parseHubResultMessageKey(right.msgKey)
  if (leftParsed && right.hubResultCard) {
    const tokens = hubResultIdentityTokens(right.hubResultCard)
    if (leftParsed.sourceKind === right.hubResultCard.sourceKind && leftParsed.id && tokens.has(leftParsed.id)) {
      return true
    }
  }
  if (rightParsed && left.hubResultCard) {
    const tokens = hubResultIdentityTokens(left.hubResultCard)
    if (rightParsed.sourceKind === left.hubResultCard.sourceKind && rightParsed.id && tokens.has(rightParsed.id)) {
      return true
    }
  }
  return false
}

function isGenericResultBody(kind: HubFunctionCardView['sourceKind'], body: string): boolean {
  const text = String(body || '').trim()
  return !text || text === defaultBody(kind, 'result')
}

function preferHubResultCard(
  current: HubFunctionCardView,
  incoming: HubFunctionCardView,
): HubFunctionCardView {
  if ((incoming.revision || 0) > (current.revision || 0)) {
    return {
      ...incoming,
      cardId: incoming.cardId || current.cardId,
      taskId: incoming.taskId || current.taskId,
      reportId: incoming.reportId || current.reportId,
      resultId: incoming.resultId || current.resultId,
    }
  }
  const currentBody = String(current.body || '').trim()
  const incomingBody = String(incoming.body || '').trim()
  const currentGeneric = isGenericResultBody(current.sourceKind, currentBody)
  const incomingGeneric = isGenericResultBody(incoming.sourceKind, incomingBody)
  const body = (!incomingGeneric && (currentGeneric || incomingBody.length > currentBody.length))
    ? incomingBody
    : (currentBody || incomingBody)
  const winner = current.fromServer && !incoming.fromServer ? current : (incoming.fromServer && !current.fromServer ? incoming : current)
  return {
    ...winner,
    body,
    title: String(winner.title || '').trim() || String((winner === current ? incoming : current).title || '').trim(),
    cardId: current.cardId || incoming.cardId,
    taskId: current.taskId || incoming.taskId,
    reportId: current.reportId || incoming.reportId,
    resultId: current.resultId || incoming.resultId,
    fromServer: Boolean(current.fromServer || incoming.fromServer),
    revision: Math.max(current.revision || 0, incoming.revision || 0),
    occurredAtMs: incoming.occurredAtMs || current.occurredAtMs,
  }
}

export function dedupeHubResultCards(cards: HubFunctionCardView[] | undefined): HubFunctionCardView[] {
  const list: HubFunctionCardView[] = []
  for (const card of cards || []) {
    if (card.cardKind !== 'result') continue
    const idx = list.findIndex((item) => hubResultCardsMatch(item, card))
    if (idx < 0) list.push(card)
    else list[idx] = preferHubResultCard(list[idx], card)
  }
  return list
}

function findHubResultMessageIndex<T extends {
  role?: string
  msgKey?: string
  hubResultCard?: HubFunctionCardView
}>(list: T[], card: HubFunctionCardView): number {
  const key = hubResultMessageKey(card)
  const byKey = list.findIndex((item) => item.msgKey === key)
  if (byKey >= 0) return byKey
  return list.findIndex((item) => (
    item.role === 'hub_result' && hubResultRowsMatch(item, {
      role: 'hub_result',
      msgKey: key,
      hubResultCard: card,
    })
  ))
}

function findCoveredProcessMessageIndex<T extends {
  role?: string
  hubFunctionCard?: HubFunctionCardView
}>(list: T[], card: HubFunctionCardView): number {
  return list.findIndex((item) => (
    item.role === 'hub_card'
    && item.hubFunctionCard
    && hubResultCoversProcess(card, item.hubFunctionCard)
  ))
}

function mergeHubResultRows<T extends {
  role?: string
  msgKey?: string
  sentAtMs?: number
  content?: string
  hubResultCard?: HubFunctionCardView
  hubResultCollapsed?: boolean
}>(current: T, incoming: T): T {
  const currentCard = current.hubResultCard
  const incomingCard = incoming.hubResultCard
  const card = currentCard && incomingCard
    ? preferHubResultCard(currentCard, incomingCard)
    : (incomingCard || currentCard)
  const currentMs = Number(current.sentAtMs) || 0
  const incomingMs = Number(incoming.sentAtMs) || 0
  const sentAtMs = currentMs > 0 && incomingMs > 0
    ? Math.min(currentMs, incomingMs)
    : (currentMs || incomingMs)
  return {
    ...current,
    ...incoming,
    ...current,
    role: 'hub_result',
    msgKey: current.msgKey || incoming.msgKey,
    sentAtMs,
    content: card?.body || current.content || incoming.content,
    hubResultCard: card,
    hubResultCollapsed: current.hubResultCollapsed ?? incoming.hubResultCollapsed,
  }
}

export function collapseDuplicateHubResultMessages<T extends {
  role?: string
  msgKey?: string
  sentAtMs?: number
  content?: string
  hubResultCard?: HubFunctionCardView
  hubResultCollapsed?: boolean
}>(messages: T[] | undefined): T[] {
  const kept: T[] = []
  for (const item of messages || []) {
    if (item.role !== 'hub_result') {
      kept.push(item)
      continue
    }
    const idx = kept.findIndex((row) => hubResultRowsMatch(row, item))
    if (idx < 0) kept.push(item)
    else kept[idx] = mergeHubResultRows(kept[idx], item)
  }
  return kept
}

function hubResultDisplayQuality<T extends {
  hubResultCard?: HubFunctionCardView & {
    skinAnalysisDetail?: unknown
    skinAnalysisExpanded?: boolean
  }
  content?: string
}>(item: T): number {
  const card = item.hubResultCard
  if (!card) return 0
  let score = 0
  if (card.skinAnalysisDetail) score += 100
  if (card.skinAnalysisExpanded) score += 20
  if (card.fromServer) score += 8
  score += String(card.body || item.content || '').trim().length
  return score
}

/**
 * 同一功能（肤况分析/日记/报告）在当前窗口只展示一张。
 * 多条投影、未读前置卡、查看后回灌都会把同一种结果叠在一起。
 */
export function keepLatestHubResultPerKind<T extends {
  role?: string
  msgKey?: string
  sentAtMs?: number
  content?: string
  hubResultCard?: HubFunctionCardView
}>(messages: T[] | undefined): T[] {
  const list = [...(messages || [])]
  const chosen = new Map<string, number>()
  list.forEach((item, index) => {
    if (item.role !== 'hub_result') return
    const kind = hubResultSourceKindOf(item)
    if (!kind) return
    const prev = chosen.get(kind)
    if (prev == null) {
      chosen.set(kind, index)
      return
    }
    const prevScore = hubResultDisplayQuality(list[prev])
    const nextScore = hubResultDisplayQuality(item)
    if (nextScore > prevScore) chosen.set(kind, index)
  })
  const keep = new Set(chosen.values())
  return list.filter((item, index) => item.role !== 'hub_result' || keep.has(index))
}

export function hubResultViewKeys(card?: HubFunctionCardView | null): string[] {
  if (!card) return []
  const keys: string[] = []
  const seen = new Set<string>()
  const add = (value: unknown) => {
    const key = String(value || '').trim()
    if (!key || key === 'latest' || seen.has(key)) return
    seen.add(key)
    keys.push(key)
  }
  add(card.taskId)
  add(card.cardId)
  add(card.reportId)
  add(card.resultId)
  hubResultIdentityTokens(card).forEach(add)
  return keys
}

export function isHubResultViewed(
  card: HubFunctionCardView | null | undefined,
  viewed: Iterable<string>,
): boolean {
  const viewedSet = viewed instanceof Set ? viewed : new Set(Array.from(viewed).filter(Boolean))
  return hubResultViewKeys(card).some((key) => viewedSet.has(key))
}

export function resultMatchesUnreadTask(
  card: HubFunctionCardView | null | undefined,
  unreadTaskId: string,
): boolean {
  const id = String(unreadTaskId || '').trim()
  if (!id || !card) return false
  return hubResultViewKeys(card).includes(id)
}

/**
 * 当前轮对话按窗口裁剪。结果卡按它自己的完成时间留在时间轴里，
 * 上拉历史时仍显示「结果卡 · 已完成」，不会改写成进页这一刻。
 */
export function selectHubFirstScreenMessages<T extends {
  role?: string
  msgKey?: string
  sentAtMs?: number
  hubResultCard?: HubFunctionCardView
  hubFunctionCard?: { cardKind?: string; cardId?: string; decisionStatus?: string }
}>(input: {
  timeline: T[]
  currentRound: T[]
  viewingHistory: boolean
  entryState: string
  unreadTaskId: string
  viewedTaskIds: string[]
  entryBoundaryMs: number
  dismissedInfoKeys?: Iterable<string>
}): T[] {
  const round = input.currentRound.filter((item) => {
    if (item.role === 'hub_card' && isCompletedDecisionCard(item.hubFunctionCard)) return false
    if (item.role === 'hub_card' && isFinishedHubProcessCard(item.hubFunctionCard)) return false
    if (isDismissedHubInfoMessage(item, input.dismissedInfoKeys)) return false
    return true
  })
  if (input.viewingHistory) return round
  const visible = round.filter((item) => {
    if (item.role === 'hub_turn') return false
    if (item.role === 'hub_card' && item.hubFunctionCard?.cardKind === 'task') return true
    if (item.role === 'hub_card' && item.hubFunctionCard?.cardKind === 'info') return true
    if (String(item.msgKey || '').startsWith('hub-hardware-handoff:')) return true
    if (String(item.msgKey || '') === 'hub-daily-greeting') return true
    const ts = Number(item.sentAtMs) || 0
    // 流式换行会新开一条 AI，没有 sentAtMs；不能按进页时间切掉，否则只剩开场白。
    if (!ts) return item.role === 'ai' || item.role === 'user'
    return ts > input.entryBoundaryMs
  })
  // 离线完成的最新未读任务仍要可见，其余旧结果保留在历史。
  const readyReport = input.entryState === 'result_ready' && input.unreadTaskId
    ? input.timeline.find((item) => item.role === 'hub_result'
      && ['deep-report', 'skin-diary', 'skincare-cabinet'].includes(item.hubResultCard?.sourceKind || '')
      && resultMatchesUnreadTask(item.hubResultCard, input.unreadTaskId)
      && !isHubResultViewed(item.hubResultCard, input.viewedTaskIds))
    : undefined
  if (readyReport && !visible.some((item) => item === readyReport || item.msgKey === readyReport.msgKey)) {
    return [readyReport, ...visible]
  }
  return visible
}

export function hubProcessTaskId(card: HubFunctionCardView): string {
  const direct = String(card.taskId || '').trim()
  if (direct) return direct
  const cardId = String(card.cardId || '').trim()
  const match = cardId.match(/(?:^|:)task:(.+)$/)
  return match ? String(match[1] || '').trim() : ''
}

export function hubProcessIdentity(card: HubFunctionCardView): string {
  if (card.cardKind === 'decision' || card.cardKind === 'info') {
    return `key:${hubProcessMessageKey(card)}`
  }
  const taskId = hubProcessTaskId(card)
  if (card.cardKind === 'task' && taskId) {
    return `task:${card.sourceKind}:${taskId}`
  }
  if (card.cardKind === 'task') {
    return `task-kind:${card.sourceKind}`
  }
  return `key:${hubProcessMessageKey(card)}`
}

export function hubProcessMessageKey(card: HubFunctionCardView): string {
  // 任务卡同时可能来自 SSE card 和 task progress 查询；task_id 是两条
  // 投影的共同业务身份，优先使用它避免同一任务在消息流中出现两次。
  const taskId = hubProcessTaskId(card)
  const id = card.cardKind === 'task'
    ? (taskId || card.cardId || card.reportId || card.resultId || 'latest')
    : (card.cardId || card.taskId || card.reportId || card.resultId || 'latest')
  return `hub-card-${card.sourceKind}-${id}`
}

function preferHubProcessCard(current: HubFunctionCardView, incoming: HubFunctionCardView): HubFunctionCardView {
  if ((current.revision || 0) || (incoming.revision || 0)) {
    const currentRevision = current.revision || 0
    const incomingRevision = incoming.revision || 0
    const winner = incomingRevision > currentRevision ? incoming : current
    const sameTask = hubProcessTaskId(current)
      && hubProcessTaskId(current) === hubProcessTaskId(incoming)
      && current.sourceKind === incoming.sourceKind
    // revision 管业务状态与操作；本地阶段进度没有 revision，不能因此始终被
    // 服务端的初始 0% 覆盖。同版本再次写入时间轴时也要保留动画的新进度。
    // 两个不同服务端版本仍严格选择新版；失败/完成状态不允许被动画复活。
    const canMergeProgress = sameTask
      && current.cardKind === 'task' && incoming.cardKind === 'task'
      && current.showProgress && incoming.showProgress
      && !current.failed && !incoming.failed
      && (currentRevision === incomingRevision
        || (!currentRevision && !current.fromServer)
        || (!incomingRevision && !incoming.fromServer))
    return canMergeProgress
      ? { ...winner, progress: Math.min(99, Math.max(Number(current.progress) || 0, Number(incoming.progress) || 0)) }
      : winner
  }
  const failedWinner = current.failed !== incoming.failed
    ? (current.failed ? incoming : current)
    : null
  const currentProgress = Number(current.progress) || 0
  const incomingProgress = Number(incoming.progress) || 0
  const progressWinner = incomingProgress !== currentProgress
    ? (incomingProgress > currentProgress ? incoming : current)
    : null
  const sourceWinner = current.fromServer !== incoming.fromServer
    ? (current.fromServer ? incoming : current)
    : null
  const idWinner = Boolean(hubProcessTaskId(current)) !== Boolean(hubProcessTaskId(incoming))
    ? (hubProcessTaskId(current) ? current : incoming)
    : null
  const winner = failedWinner || progressWinner || sourceWinner || idWinner || incoming
  const other = winner === current ? incoming : current
  const winnerBody = String(winner.body || '').trim()
  const otherBody = String(other.body || '').trim()
  const looksLikePercentLabel = /·\s*\d+%$/.test(winnerBody)
  return {
    ...winner,
    progress: Math.max(currentProgress, incomingProgress),
    taskId: hubProcessTaskId(winner) || hubProcessTaskId(other) || winner.taskId,
    cardId: winner.cardId || other.cardId,
    reportId: winner.reportId || other.reportId,
    resultId: winner.resultId || other.resultId,
    body: looksLikePercentLabel && otherBody ? otherBody : (winnerBody || otherBody),
  }
}

/** SSE 任务卡和进度查询卡可能 task_id / card_id 不同；同一业务只留一张。 */
export function dedupeHubProcessCards(cards: HubFunctionCardView[] | undefined): HubFunctionCardView[] {
  const byIdentity = new Map<string, HubFunctionCardView>()
  for (const card of cards || []) {
    const identity = hubProcessIdentity(card)
    const existing = byIdentity.get(identity)
    byIdentity.set(identity, existing ? preferHubProcessCard(existing, card) : card)
  }
  const identityDeduped = [...byIdentity.values()]
  const activeByKind = new Map<string, HubFunctionCardView>()
  const rest: HubFunctionCardView[] = []
  for (const card of identityDeduped) {
    if (card.cardKind === 'task' && !card.failed) {
      const identity = hubProcessIdentity(card)
      const existing = activeByKind.get(identity)
      activeByKind.set(identity, existing ? preferHubProcessCard(existing, card) : card)
      continue
    }
    rest.push(card)
  }
  return [...rest, ...activeByKind.values()]
}

/** 消息流里同一种进行中任务只保留一张，进度高的覆盖占位卡。 */
export function collapseInProgressHubProcessMessages<T extends {
  role?: string
  msgKey?: string
  content?: string
  hubFunctionCard?: HubFunctionCardView
}>(messages: T[] | undefined): T[] {
  const list = [...(messages || [])]
  const bestByKind = new Map<string, { index: number; card: HubFunctionCardView }>()
  list.forEach((item, index) => {
    const card = item.role === 'hub_card' ? item.hubFunctionCard : undefined
    if (!card || card.cardKind !== 'task' || card.failed) return
    const identity = hubProcessIdentity(card)
    const prev = bestByKind.get(identity)
    if (!prev) {
      bestByKind.set(identity, { index, card })
      return
    }
    bestByKind.set(identity, {
      index: prev.index,
      card: preferHubProcessCard(prev.card, card),
    })
  })
  return list.flatMap((item, index) => {
    const card = item.role === 'hub_card' ? item.hubFunctionCard : undefined
    if (!card || card.cardKind !== 'task' || card.failed) return [item]
    const best = bestByKind.get(hubProcessIdentity(card))
    if (!best || index !== best.index) return []
    if (best.card === card) return [item]
    return [{
      ...item,
      msgKey: hubProcessMessageKey(best.card),
      content: best.card.body,
      hubFunctionCard: best.card,
    }]
  })
}

export interface HubProcessMessagePatch {
  role: 'hub_card'
  msgKey: string
  sentAtMs: number
  content: string
  hubFunctionCard: HubFunctionCardView
}

/**
 * 将尚未完成的功能卡固定在消息流中的原位置。
 *
 * 进度刷新时不能简单 push 到列表尾部，否则用户继续聊天后，任务卡会
 * 被重新挪到新一轮消息下面，看起来像输入栏的浮层。没有过程卡时会清理
 * 客户端临时卡，但不会触碰服务端历史消息。
 */
export function upsertHubProcessMessages<T extends {
  role?: string
  msgKey?: string
  sentAtMs?: number
  content?: string
  hubFunctionCard?: HubFunctionCardView
}>(
  messages: T[] | undefined,
  processCards: HubFunctionCardView[],
  now = Date.now(),
): T[] {
  const list = [...(messages || [])]
  const pending = new Map(
    dedupeHubProcessCards(processCards).map((card) => [hubProcessIdentity(card), card]),
  )
  const rows: T[] = []

  const takePendingFor = (existing?: HubFunctionCardView): HubFunctionCardView | undefined => {
    if (!existing) return undefined
    const identity = hubProcessIdentity(existing)
    const direct = pending.get(identity)
    if (direct) {
      pending.delete(identity)
      return (existing.revision || direct.revision) ? preferHubProcessCard(existing, direct) : direct
    }
    if (hubProcessTaskId(existing)) return undefined
    if (existing.cardKind !== 'task' || existing.failed) return undefined
    for (const [id, card] of pending) {
      if (card.cardKind === 'task' && !card.failed && !hubProcessTaskId(card) && card.sourceKind === existing.sourceKind) {
        pending.delete(id)
        return card
      }
    }
    return undefined
  }

  for (const item of list) {
    if (item.role !== 'hub_card') {
      rows.push(item)
      continue
    }
    if (isCompletedDecisionCard(item.hubFunctionCard) || isFinishedHubProcessCard(item.hubFunctionCard)) {
      takePendingFor(item.hubFunctionCard)
      continue
    }
    const card = takePendingFor(item.hubFunctionCard)
    if (isCompletedDecisionCard(card) || isFinishedHubProcessCard(card)) continue
    if (card) {
      rows.push({
        ...item,
        msgKey: hubProcessMessageKey(card),
        content: card.body,
        hubFunctionCard: card,
      })
    } else if (item.hubFunctionCard?.fromServer) {
      const existing = item.hubFunctionCard
      if (existing.cardKind === 'task' && !existing.failed) continue
      const colliding = existing.cardKind === 'task' && !existing.failed
        && [...pending.values()].some((card) => (
          card.cardKind === 'task' && !card.failed && card.sourceKind === existing.sourceKind
        ))
      if (!colliding) rows.push(item)
    }
  }
  // Each existing card keeps its own position. A new card belongs to the
  // current turn, never to the position of the first historical card.
  for (const card of pending.values()) {
    if (isCompletedDecisionCard(card) || isFinishedHubProcessCard(card)) continue
    rows.push({
      role: 'hub_card',
      msgKey: hubProcessMessageKey(card),
      sentAtMs: now,
      content: card.body,
      hubFunctionCard: card,
    } as T)
  }
  return collapseInProgressHubProcessMessages(rows)
}

export interface HubResultMessagePatch {
  role: 'hub_result'
  msgKey: string
  sentAtMs: number
  content: string
  hubResultCard: HubFunctionCardView
}

export function collapseHubResultMessages<T extends {
  role?: string
  hubResultCollapsed?: boolean
}>(messages: T[] | undefined): T[] {
  const list = [...(messages || [])]
  let lastResultIndex = -1
  for (let i = list.length - 1; i >= 0; i -= 1) {
    if (list[i].role === 'hub_result') {
      lastResultIndex = i
      break
    }
  }
  if (lastResultIndex < 0) return list
  return list.map((item, index) => index === lastResultIndex
    ? { ...item, hubResultCollapsed: true }
    : item)
}

/** 查看历史或当前轮时都展开结果卡，显示「结果卡 · 已完成」。 */
export function expandHubResultCardsForHistory<T extends {
  role?: string
  hubResultCollapsed?: boolean
}>(messages: T[] | undefined, viewingHistory = false): T[] {
  if (!viewingHistory) return [...(messages || [])]
  return (messages || []).map((item) => item.role === 'hub_result' && item.hubResultCollapsed
    ? { ...item, hubResultCollapsed: false }
    : item)
}

export function upsertHubResultMessages<T extends {
  role?: string
  msgKey?: string
  sentAtMs?: number
  content?: string
  hubResultCard?: HubFunctionCardView
  hubFunctionCard?: HubFunctionCardView
  hubResultCollapsed?: boolean
}>(
  messages: T[] | undefined,
  resultCards: HubFunctionCardView[],
  now = Date.now(),
): T[] {
  const list = collapseDuplicateHubResultMessages(messages)
  for (const card of dedupeHubResultCards(resultCards)) {
    const idx = findHubResultMessageIndex(list, card)
    const previous = idx >= 0 ? list[idx].hubResultCard : undefined
    if (previous?.revision && previous.revision >= (card.revision || 0)
      && (!card.occurredAtMs || card.occurredAtMs === previous.occurredAtMs)) continue
    if (idx >= 0) {
      if (previous?.fromServer && !card.fromServer) {
        list[idx] = {
          ...list[idx],
          hubResultCard: {
            ...previous,
            cardId: previous.cardId || card.cardId,
            taskId: previous.taskId || card.taskId,
            reportId: previous.reportId || card.reportId,
            resultId: previous.resultId || card.resultId,
          },
        }
        continue
      }
      const mergedCard = previous ? preferHubResultCard(previous, card) : card
      list[idx] = {
        ...list[idx],
        role: 'hub_result',
        msgKey: list[idx].msgKey || hubResultMessageKey(mergedCard),
        sentAtMs: mergedCard.occurredAtMs || list[idx].sentAtMs,
        content: mergedCard.body,
        hubResultCard: mergedCard,
        hubResultCollapsed: list[idx].hubResultCollapsed,
      } as T
      continue
    }
    const processIdx = findCoveredProcessMessageIndex(list, card)
    if (processIdx >= 0) {
      const processRow = list[processIdx]
      list[processIdx] = {
        ...processRow,
        role: 'hub_result',
        msgKey: hubResultMessageKey(card),
        sentAtMs: card.occurredAtMs || processRow.sentAtMs,
        content: card.body,
        hubResultCard: card,
        hubFunctionCard: undefined,
        hubResultCollapsed: false,
      } as T
      continue
    }
    if (!card.fromServer) continue
    list.push({
      role: 'hub_result',
      msgKey: hubResultMessageKey(card),
      sentAtMs: card.occurredAtMs || now,
      content: card.body,
      hubResultCard: card,
      hubResultCollapsed: false,
    } as T)
  }
  return dropHubProcessMessagesCoveredByResults(list)
}

export function hubResultCoversProcess(
  result: HubFunctionCardView,
  process: HubFunctionCardView,
): boolean {
  if (result.cardKind !== 'result' || process.cardKind !== 'task' || process.failed) return false
  if (result.sourceKind !== process.sourceKind) return false
  const processId = hubProcessTaskId(process)
  const resultId = hubProcessTaskId(result)
  if (processId && resultId) return processId === resultId
  return !processId && !resultId
}

/** 同一任务已有结果卡时，去掉进行中的过程卡（含进度查询卡插在结果后面的情况）。 */
export function dropHubProcessMessagesCoveredByResults<T extends {
  role?: string
  hubFunctionCard?: HubFunctionCardView
  hubResultCard?: HubFunctionCardView
}>(messages: T[] | undefined): T[] {
  const list = [...(messages || [])]
  const lastResultIndexByKind = new Map<string, number>()
  const resultTaskIdsByKind = new Map<string, Set<string>>()
  list.forEach((item, index) => {
    const result = item.role === 'hub_result' ? item.hubResultCard : undefined
    if (!result || result.cardKind !== 'result') return
    lastResultIndexByKind.set(result.sourceKind, index)
    const taskId = hubProcessTaskId(result)
    if (!taskId) return
    const ids = resultTaskIdsByKind.get(result.sourceKind) || new Set<string>()
    ids.add(taskId)
    resultTaskIdsByKind.set(result.sourceKind, ids)
  })
  return list.filter((item, index) => {
    const process = item.role === 'hub_card' ? item.hubFunctionCard : undefined
    if (!process || process.cardKind !== 'task' || process.failed) return true
    const lastResultIndex = lastResultIndexByKind.get(process.sourceKind)
    if (lastResultIndex == null) return true
    const taskId = hubProcessTaskId(process)
    const completedIds = resultTaskIdsByKind.get(process.sourceKind)
    if (taskId && completedIds?.has(taskId)) return false
    if (index <= lastResultIndex) return false
    if (taskId && completedIds && !completedIds.has(taskId)) return true
    return false
  })
}

export function liveTaskCoveredByResults(
  sourceKind: HubFunctionCardView['sourceKind'],
  taskId: string | undefined,
  resultCards: HubFunctionCardView[] | undefined,
): boolean {
  const id = String(taskId || '').trim()
  const results = (resultCards || []).filter((result) => result.cardKind === 'result' && result.sourceKind === sourceKind)
  if (!results.length) return false
  const resultIds = results.map((result) => hubProcessTaskId(result)).filter(Boolean)
  if (id && resultIds.length > 0) return resultIds.includes(id)
  return true
}

export function filterProcessCardsCoveredByResults(
  processCards: HubFunctionCardView[] | undefined,
  resultCards: HubFunctionCardView[] | undefined,
): HubFunctionCardView[] {
  return (processCards || []).filter((card) => {
    if (isFinishedHubProcessCard(card)) return false
    return card.cardKind !== 'task'
      || card.failed
      || !liveTaskCoveredByResults(card.sourceKind, hubProcessTaskId(card), resultCards)
  })
}

export function isEphemeralHubProcessMessage<T extends {
  role?: string
  hubFunctionCard?: HubFunctionCardView
}>(item: T | undefined): boolean {
  const card = item?.role === 'hub_card' ? item.hubFunctionCard : undefined
  return Boolean(card && card.cardKind === 'task' && !card.failed)
}

/** 长期历史去掉已结束的过程卡；进行中的过程卡仍留在当前轮。点过「知道了」的信息卡不再回放。 */
export function filterDurableHubHistoryMessages<T extends {
  role?: string
  msgKey?: string
  hubFunctionCard?: HubFunctionCardView
  hubResultCard?: HubFunctionCardView
}>(messages: T[] | undefined, keepLiveProcess = true, dismissedInfoKeys?: Iterable<string>): T[] {
  const list = dropHubProcessMessagesCoveredByResults(messages).filter(
    (item) => !isCompletedDecisionCard(item.hubFunctionCard)
      && !isFinishedHubProcessCard(item.hubFunctionCard)
      && !isDismissedHubInfoMessage(item, dismissedInfoKeys),
  )
  if (keepLiveProcess) return list
  return list.filter((item) => !isEphemeralHubProcessMessage(item))
}

function isRecoverableHubResult<T extends {
  role?: string
  hubResultCard?: HubFunctionCardView
}>(item: T): boolean {
  const card = item.hubResultCard
  if (item.role !== 'hub_result' || !card?.fromServer) return false
  return Boolean(card.taskId || card.reportId || card.resultId || card.cardId)
}

/**
 * 历史接口不含换题条。结果卡只回放服务端消息；客户端进度投影不会贴回时间轴。
 */
export function overlayHubClientMessages<T extends {
  role?: string
  msgKey?: string
  hubResultCard?: HubFunctionCardView
}>(
  nextMessages: T[] | undefined,
  previousMessages: T[] | undefined,
): T[] {
  const next = collapseDuplicateHubResultMessages((nextMessages || []).filter((item) => item.role !== 'time'))
  const keys = new Set(next.map((item) => item.msgKey).filter(Boolean) as string[])
  const extra = (previousMessages || []).filter((item) => {
    if (
      item.role === 'hub_turn'
      || String(item.msgKey || '').startsWith('hub-hardware-handoff:')
      || String(item.msgKey || '') === 'hub-daily-greeting'
    ) {
      return Boolean(item.msgKey) && !keys.has(String(item.msgKey))
    }
    if (!isRecoverableHubResult(item)) return false
    if (!item.msgKey || keys.has(String(item.msgKey))) return false
    return !next.some((row) => hubResultRowsMatch(row, item))
  })
  return collapseDuplicateHubResultMessages([...next, ...extra])
}

export function mapGenerationProgressToHubFunctionCards(
  cards: HubFunctionCardSource[] | undefined,
): HubFunctionCardView[] {
  return (cards || [])
    .map((card) => mapProgressCardToHubFunctionCard(card))
    .filter((item): item is HubFunctionCardView => Boolean(item))
}
