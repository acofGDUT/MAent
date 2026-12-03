import type { MojingTask } from './task-model'

export type HubEntryState = 'daily' | 'mirror_handoff' | 'result_ready'
export type HubDeviceStatus = 'online' | 'offline' | 'unbound'

export const MIRROR_HANDOFF_MAX_AGE_MS = 24 * 60 * 60 * 1000
export const HUB_VIEWED_TASK_IDS_KEY = 'mojing-hub-viewed-task-ids'
export const HUB_DISMISSED_INFO_KEYS_KEY = 'mojing-hub-dismissed-info-keys'
export const HUB_RELATION_COPY = '一直在这里 · 与卧室魔镜已同步'
export const HUB_DAILY_GREETING = '你好，今天想从哪件事聊起？'
export const HUB_DAILY_GREETING_MSG_KEY = 'hub-daily-greeting'
export const HUB_DAILY_INFO_HINT = '当前页面即可读完，不跳转。'
export const HUB_DAILY_SUGGESTIONS = ['继续方案', '我想调整', '先不处理']

const DEFAULT_SUGGESTIONS = [
  '用现有产品',
  '控制在5分钟',
  '不要用酸',
]

export interface HubPreamble {
  kind: HubEntryState
  title: string
  body: string
  hint?: string
  primaryLabel: string
  taskId: string
  taskType: string
  contentId: string
  renderViewId: string
  detailUrl: string
  openAction: 'navigate' | 'switchTab' | ''
  expandable: boolean
}

export interface HubResultOpenTarget {
  action: 'navigate' | 'switchTab'
  url: string
}

export type HubResultSourceKind = 'deep-report' | 'skin-diary' | 'skin-analysis' | 'skincare-cabinet'

export interface HubEntryResolveInput {
  tasksOk: boolean
  tasks: MojingTask[]
  viewedTaskIds: string[]
  mirrorOk: boolean
  mirrorPreview: string
  mirrorActivityMs: number
  nowMs: number
  dailyGreeting: string
}

export interface HubEntryResolveResult {
  entryState: HubEntryState
  preamble: HubPreamble | null
  suggestions: string[]
  composeFailed: boolean
}

export function taskTimestampMs(task: MojingTask): number {
  const raw = task.updatedAt || task.createdAt
  const ms = Date.parse(raw)
  return Number.isFinite(ms) ? ms : Number.NEGATIVE_INFINITY
}

export function hasDisplayableResult(task: MojingTask): boolean {
  return Boolean(task.title || task.message || task.contentId || task.detailUrl)
}

export function pickLatestCompletedTask(tasks: MojingTask[]): MojingTask | null {
  let latest: MojingTask | null = null
  let latestTs = Number.NEGATIVE_INFINITY
  for (const task of tasks) {
    if (task.status !== 'completed') continue
    if (!hasDisplayableResult(task)) continue
    const ts = taskTimestampMs(task)
    if (!latest || ts >= latestTs) {
      latest = task
      latestTs = ts
    }
  }
  return latest
}

/**
 * 进页只认「最新一条完成结果」。
 * 已查看后不得再翻出更早的完成任务，否则每次点「查看」再进页都会换成另一张旧卡。
 */
export function pickUnreadCompletedTask(
  tasks: MojingTask[],
  viewedTaskIds: string[],
): MojingTask | null {
  const viewed = new Set(viewedTaskIds.filter(Boolean))
  const latest = pickLatestCompletedTask(tasks)
  if (!latest) return null
  if (hubCompletedTaskViewKeys(latest).some((key) => viewed.has(key))) return null
  return latest
}

export function isHubDailyGreetingMsgKey(msgKey?: string): boolean {
  return String(msgKey || '').trim() === HUB_DAILY_GREETING_MSG_KEY
}

export function isWeakDailyInsight(text: string): boolean {
  const value = String(text || '').replace(/\s+/g, ' ').trim()
  if (!value || value.length < 4 || !hasChineseText(value)) return true
  if (/^(结果已经准备好|可以查看结果|深度报告已生成，可查看完整内容。)$/.test(value)) return true
  if (/已完成$/.test(value) && value.length <= 12) return true
  return value === '今日肌肤日记'
}

export function buildDailyInfoCopy(text: string): { title: string; body: string; hint: string; expandable: boolean } | null {
  if (isWeakDailyInsight(text)) return null
  const source = String(text || '').replace(/\s+/g, ' ').trim()
  const sentence = source.match(/^[\s\S]+?[。！？!?]/)
  let title = (sentence ? sentence[0] : source).replace(/[。！？!?]+$/g, '').trim()
  if (title.length > 22) title = title.slice(0, 22).replace(/[，、,.\s]+$/g, '')
  if (!title || isWeakDailyInsight(title)) return null
  const rest = sentence ? source.slice(sentence[0].length).trim() : ''
  return {
    title,
    body: rest,
    hint: HUB_DAILY_INFO_HINT,
    expandable: rest.length > 36,
  }
}

export function buildDailyInfoFromTask(task: Pick<MojingTask, 'message' | 'taskType'>): ReturnType<typeof buildDailyInfoCopy> {
  const type = normalizeTaskType(String(task.taskType || ''))
  const message = String(task.message || '').trim()
  if (RESULT_READY_BODY_BY_TYPE[type] && (isWeakDailyInsight(message) || message === RESULT_READY_BODY_BY_TYPE[type])) {
    return null
  }
  return buildDailyInfoCopy(message)
}

export function buildDailyInfoFromTimeline<T extends {
  role?: string
  hubResultCard?: { title?: string; body?: string }
}>(messages: T[] | undefined): ReturnType<typeof buildDailyInfoCopy> {
  const list = messages || []
  for (let i = list.length - 1; i >= 0; i -= 1) {
    if (list[i].role !== 'hub_result') continue
    const card = list[i].hubResultCard
    const copy = buildDailyInfoCopy(String(card?.body || '').trim())
    if (copy) return copy
  }
  return null
}

export function hubDailyPreambleFromCopy(copy: {
  title: string
  body: string
  hint: string
  expandable: boolean
}): HubPreamble {
  return {
    kind: 'daily',
    title: copy.title,
    body: copy.body,
    hint: copy.hint,
    primaryLabel: '',
    taskId: '',
    taskType: '',
    contentId: '',
    renderViewId: '',
    detailUrl: '',
    openAction: '',
    expandable: copy.expandable,
  }
}

export function hubCompletedTaskViewKeys(task: {
  taskId?: string
  contentId?: string
  renderViewId?: string
}): string[] {
  return uniqueViewKeys([task.taskId, task.contentId, task.renderViewId])
}

export function isFreshMirrorHandoff(
  preview: string,
  activityMs: number,
  nowMs: number,
  maxAgeMs: number = MIRROR_HANDOFF_MAX_AGE_MS,
): boolean {
  if (!preview.trim()) return false
  if (!Number.isFinite(activityMs) || activityMs <= 0) return false
  return nowMs - activityMs <= maxAgeMs
}

export function hubDeviceStatusFromList(
  devices: Array<{ status?: number }> | null | undefined,
  fetchFailed: boolean,
): HubDeviceStatus {
  if (fetchFailed) return 'unbound'
  const list = Array.isArray(devices) ? devices : []
  if (!list.length) return 'unbound'
  if (list.some((item) => Number(item.status) === 1)) return 'online'
  return 'offline'
}

export function hubDeviceStatusLabel(status: HubDeviceStatus): string {
  if (status === 'online') return '魔镜在线'
  if (status === 'offline') return '魔镜离线'
  return '未绑定'
}

export function isMiniProgramPagePath(url: string): boolean {
  const trimmed = String(url || '').trim()
  return trimmed.startsWith('/pages/') || trimmed.startsWith('/package-')
}

/** 深度报告页已迁到分包；兼容任务详情里仍返回的旧主包路径。 */
export function rewriteLegacyDeepReportPagePath(url: string): string {
  return String(url || '').replace(
    /^\/pages\/(deep-report(?:-overview|-history)?)\b/,
    '/package-report/pages/$1',
  )
}

export function isLegacySkinDiaryDetailPath(url: string): boolean {
  return /^\/pages\/skin-diary-history-detail(?:\/index)?(?:\?|$)/.test(String(url || '').trim())
}

export function historyRecordIdFromPageUrl(url: string): string {
  const query = String(url || '').split('?')[1] || ''
  const matched = query.match(/(?:^|&)historyRecordId=([^&]*)/)
  if (!matched) return ''
  try {
    return decodeURIComponent(matched[1])
  } catch {
    return matched[1]
  }
}

export function pagePathWithoutQuery(url: string): string {
  return String(url || '').split('?')[0]
}

/** 肌肤日记结果进入当前日记页，并带上这次记录。 */
export function skinDiaryHomeOpenTarget(recordId: string): HubResultOpenTarget {
  const id = String(recordId || '').trim()
  const query = id ? `?historyRecordId=${encodeURIComponent(id)}` : ''
  return { action: 'switchTab', url: `/pages/skin-diary/index${query}` }
}

export function formatHubRelativeTime(activityMs: number, nowMs: number): string {
  if (!Number.isFinite(activityMs) || activityMs <= 0) return ''
  const delta = Math.max(0, nowMs - activityMs)
  const minutes = Math.round(delta / 60000)
  if (minutes < 1) return '刚刚'
  if (minutes < 60) return `${minutes}分钟前`
  const hours = Math.round(minutes / 60)
  if (hours < 24) return `${hours}小时前`
  return '今天早些时候'
}

export function hubMirrorHandoffTitle(preview: string): string {
  const text = String(preview || '').trim()
  if (/\[图片\]/.test(text) || /检测|分析|拍照/.test(text)) return '镜端刚做过检测'
  return '镜端刚聊过'
}

export function resolveHubResultOpenTarget(task: {
  taskType?: string
  detailUrl?: string
  contentId?: string
  renderViewId?: string
  taskId?: string
}): HubResultOpenTarget | null {
  const type = normalizeTaskType(String(task.taskType || ''))
  const rawDetail = String(task.detailUrl || '').trim()
  const legacyDiary = isLegacySkinDiaryDetailPath(rawDetail)
  const detail = rewriteLegacyDeepReportPagePath(legacyDiary ? '' : rawDetail)
  const id = String(
    task.renderViewId || task.contentId || historyRecordIdFromPageUrl(rawDetail) || task.taskId || '',
  ).trim()
  if (type === 'skincare_cabinet') {
    return { action: 'switchTab', url: '/pages/skincare-cabinet/index' }
  }
  if (type === 'skin_analysis' || type === 'image_analysis' || type === 'analyze_skin') {
    return null
  }
  if (type === 'skin_diary' || legacyDiary) {
    if (!id) return null
    // 日记详情只认 render view id，contentId/taskId 会撞到别的记录上。
    return skinDiaryHomeOpenTarget(
      String(task.renderViewId || historyRecordIdFromPageUrl(rawDetail) || '').trim(),
    )
  }
  if (isMiniProgramPagePath(detail)) {
    if (detail.includes('?') || !id) return { action: 'navigate', url: detail }
    if (detail.includes('deep-report')) {
      return { action: 'navigate', url: `${detail.split('?')[0]}?reportId=${encodeURIComponent(id)}` }
    }
    if (detail.includes('skin-diary')) {
      return { action: 'navigate', url: `${detail.split('?')[0]}?historyRecordId=${encodeURIComponent(id)}` }
    }
    return { action: 'navigate', url: detail }
  }
  if (type === 'deep_report' || type === 'deep_research') {
    if (!id) return null
    return { action: 'navigate', url: `/package-report/pages/deep-report/index?reportId=${encodeURIComponent(id)}` }
  }
  return null
}

export function hubTaskSourceKind(
  taskType: string,
): 'deep-report' | 'skin-diary' | 'skincare-cabinet' {
  const type = normalizeTaskType(taskType)
  if (type === 'skincare_cabinet') return 'skincare-cabinet'
  if (type === 'deep_report' || type === 'deep_research') return 'deep-report'
  return 'skin-diary'
}

/** 结果卡需要保留肤况分析语义；常规进度条仍沿用三种既有类型。 */
export function hubResultSourceKind(taskType: string): HubResultSourceKind {
  const type = normalizeTaskType(taskType)
  if (type === 'skin_analysis' || type === 'image_analysis' || type === 'analyze_skin') {
    return 'skin-analysis'
  }
  return hubTaskSourceKind(taskType)
}

/** 中枢首屏只露出最近一轮；更早的留给上拉。 */
export function sliceHubEntryVisibleMessages<T extends { role?: string }>(
  messages: T[] | undefined,
): { visible: T[]; deferred: T[] } {
  const list = [...(messages || [])]
  if (!list.length) return { visible: list, deferred: [] }
  let lastResult = -1
  let lastTurn = -1
  let lastUser = -1
  for (let i = list.length - 1; i >= 0; i -= 1) {
    const role = list[i].role
    if (lastTurn < 0 && role === 'hub_turn') lastTurn = i
    if (lastResult < 0 && role === 'hub_result') lastResult = i
    if (lastUser < 0 && role === 'user') lastUser = i
    if (lastTurn >= 0 && lastResult >= 0 && lastUser >= 0) break
  }
  // 进入页和对话中的窗口必须使用同一套边界：新轮优先，其次是已完成
  // 结果，最后才退回“最近一条用户消息”。
  let start = lastTurn > lastResult
    ? Math.min(list.length, lastTurn + 1)
    : lastResult >= 0
      ? lastResult
      : lastUser
  if (start < 0) {
    let count = 0
    start = list.length
    for (let i = list.length - 1; i >= 0; i -= 1) {
      if (list[i].role === 'time') continue
      start = i
      count += 1
      if (count >= 2) break
    }
  }
  if (start > 0 && list[start - 1].role === 'time') start -= 1
  if (start <= 0) return { visible: list, deferred: [] }
  return { visible: list.slice(start), deferred: list.slice(0, start) }
}

export function buildHubSuggestions(primaryLabel: string): string[] {
  const skip = primaryLabel.trim()
  return DEFAULT_SUGGESTIONS.filter((item) => item !== skip).slice(0, 3)
}

const RESULT_READY_TITLE_BY_TYPE: Record<string, string> = {
  skin_analysis: '肤况分析已完成',
  skin_diary: '今日肌肤日记',
  deep_report: '深度报告已完成',
  deep_research: '深度报告已完成',
  skincare_cabinet: '护肤品识别已完成',
}

const RESULT_READY_BODY_BY_TYPE: Record<string, string> = {
  deep_report: '深度报告已生成，可查看完整内容。',
  deep_research: '深度报告已生成，可查看完整内容。',
}

function hasChineseText(value: string): boolean {
  return /[\u3400-\u9fff]/.test(value)
}

function hasEnglishText(value: string): boolean {
  return /[A-Za-z]/.test(value)
}

function normalizeTaskType(taskType: string): string {
  return String(taskType || '').trim().toLowerCase().replace(/-/g, '_')
}

/** 接口常把工人内部名（如 Skin analysis task）写进 title，中枢前置改成中文结果说明。 */
export function hubResultReadyTitle(task: Pick<MojingTask, 'title' | 'taskType'>): string {
  const raw = String(task.title || '').trim()
  if (raw && hasChineseText(raw) && !hasEnglishText(raw)) return raw
  const mapped = RESULT_READY_TITLE_BY_TYPE[normalizeTaskType(task.taskType)]
  if (mapped) return mapped
  if (/skin analysis/i.test(raw)) return RESULT_READY_TITLE_BY_TYPE.skin_analysis
  if (/deep\s*research/i.test(raw)) return RESULT_READY_TITLE_BY_TYPE.deep_research
  if (raw && hasChineseText(raw)) return raw
  return '有新的结果可以查看'
}

export function hubResultReadyBody(task: Pick<MojingTask, 'title' | 'message' | 'taskType'>): string {
  const mapped = RESULT_READY_BODY_BY_TYPE[normalizeTaskType(task.taskType)]
  if (mapped) return mapped
  if (/深度报告|deep\s*(?:report|research)/i.test(String(task.title || ''))) {
    return RESULT_READY_BODY_BY_TYPE.deep_report
  }
  const message = String(task.message || '').trim()
  if (message && hasChineseText(message)) return message
  const rawTitle = String(task.title || '').trim()
  if (rawTitle && hasChineseText(rawTitle) && !hasEnglishText(rawTitle)) return rawTitle
  return '结果已经准备好'
}

export function resolveHubEntry(input: HubEntryResolveInput): HubEntryResolveResult {
  const composeFailed = !input.tasksOk && !input.mirrorOk
  if (composeFailed) {
    return {
      entryState: 'daily',
      preamble: null,
      suggestions: buildHubSuggestions(''),
      composeFailed: true,
    }
  }

  if (input.tasksOk) {
    const unread = pickUnreadCompletedTask(input.tasks, input.viewedTaskIds)
    if (unread) {
      const open = resolveHubResultOpenTarget(unread)
      const preamble: HubPreamble = {
        kind: 'result_ready',
        title: hubResultReadyTitle(unread),
        body: hubResultReadyBody(unread),
        primaryLabel: '查看',
        taskId: unread.taskId,
        taskType: unread.taskType || '',
        contentId: unread.contentId || '',
        renderViewId: unread.renderViewId || '',
        detailUrl: open?.url || unread.detailUrl || '',
        openAction: open?.action || '',
        expandable: false,
      }
      return {
        entryState: 'result_ready',
        preamble,
        suggestions: buildHubSuggestions(preamble.primaryLabel),
        composeFailed: false,
      }
    }
  }

  if (
    input.mirrorOk &&
    isFreshMirrorHandoff(input.mirrorPreview, input.mirrorActivityMs, input.nowMs)
  ) {
    const body = input.mirrorPreview.trim()
    const preamble: HubPreamble = {
      kind: 'mirror_handoff',
      title: hubMirrorHandoffTitle(body),
      body,
      hint: formatHubRelativeTime(input.mirrorActivityMs, input.nowMs),
      primaryLabel: '',
      taskId: '',
      taskType: '',
      contentId: '',
      renderViewId: '',
      detailUrl: '',
      openAction: '',
      expandable: body.length > 36,
    }
    return {
      entryState: 'mirror_handoff',
      preamble,
      suggestions: buildHubSuggestions(''),
      composeFailed: false,
    }
  }

  const latest = input.tasksOk ? pickLatestCompletedTask(input.tasks) : null
  const copy = latest ? buildDailyInfoFromTask(latest) : null
  return {
    entryState: 'daily',
    preamble: copy ? hubDailyPreambleFromCopy(copy) : null,
    suggestions: HUB_DAILY_SUGGESTIONS.slice(0, 3),
    composeFailed: false,
  }
}

function readViewedIdsRaw(): string[] {
  try {
    const raw = wx.getStorageSync(hubViewedStorageKey())
    if (Array.isArray(raw)) {
      return raw.map((item) => String(item || '').trim()).filter(Boolean)
    }
    if (typeof raw === 'string' && raw) {
      return raw.split(',').map((item) => item.trim()).filter(Boolean)
    }
  } catch {
    /* ignore */
  }
  return []
}

export function readHubViewedTaskIds(): string[] {
  return readViewedIdsRaw()
}

export function markHubTaskViewed(...taskIds: string[]): void {
  const ids = uniqueViewKeys(taskIds)
  if (!ids.length) return
  const next = [...ids, ...readViewedIdsRaw().filter((item) => !ids.includes(item))]
  try {
    wx.setStorageSync(hubViewedStorageKey(), next)
  } catch {
    /* ignore */
  }
}

function readDismissedInfoRaw(): string[] {
  try {
    const raw = wx.getStorageSync(hubDismissedInfoStorageKey())
    if (Array.isArray(raw)) {
      return raw.map((item) => String(item || '').trim()).filter(Boolean)
    }
    if (typeof raw === 'string' && raw) {
      return raw.split(',').map((item) => item.trim()).filter(Boolean)
    }
  } catch {
    /* ignore */
  }
  return []
}

export function readHubDismissedInfoKeys(): string[] {
  return readDismissedInfoRaw()
}

export function markHubInfoDismissed(...keys: string[]): void {
  const ids = uniqueViewKeys(keys)
  if (!ids.length) return
  const next = [...ids, ...readDismissedInfoRaw().filter((item) => !ids.includes(item))]
  try {
    wx.setStorageSync(hubDismissedInfoStorageKey(), next)
  } catch {
    /* ignore */
  }
}

function uniqueViewKeys(values: Array<string | undefined | null>): string[] {
  const out: string[] = []
  const seen = new Set<string>()
  values.forEach((value) => {
    const key = String(value || '').trim()
    if (!key || seen.has(key)) return
    seen.add(key)
    out.push(key)
  })
  return out
}

function hubUserStorageKey(base: string): string {
  const user = wx.getStorageSync('userInfo')
  const id = user && (user.userId || user.id)
  return id ? `${base}:${id}` : base
}

function hubViewedStorageKey(): string {
  return hubUserStorageKey(HUB_VIEWED_TASK_IDS_KEY)
}

function hubDismissedInfoStorageKey(): string {
  return hubUserStorageKey(HUB_DISMISSED_INFO_KEYS_KEY)
}

export function mirrorHandoffViewKey(sessionId: string, activityMs: number): string {
  return `mirror:${sessionId}:${activityMs}`
}
