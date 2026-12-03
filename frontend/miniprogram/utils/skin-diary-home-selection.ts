import type { HistoryListItem } from '../api/skin-diary'

export type SkinDiaryHomeRecordContext = 'today' | 'latest_fallback' | 'history' | 'no_record'
export type SkinDiaryDisplayRecordContext = Exclude<SkinDiaryHomeRecordContext, 'no_record'>

export interface SkinDiaryHomeSelection {
  record: HistoryListItem
  context: 'today' | 'latest_fallback'
  selectedDate: string
}

function pad2(value: number): string {
  return String(value).padStart(2, '0')
}

/** 以设备本地日期生成肌肤日记页面使用的日期键。 */
export function localDiaryDateKey(value = new Date()): string {
  return `${value.getFullYear()}-${pad2(value.getMonth() + 1)}-${pad2(value.getDate())}`
}

/**
 * 页面入口可能是“查看最近一次”，但展示记录与所选日期均为今天时，仍应按今天方案渲染。
 * 不能仅根据入口上下文判定，否则会把今天的可执行方案错误降级为历史结论卡。
 */
export function resolveSkinDiaryDisplayRecordContext(
  context: SkinDiaryDisplayRecordContext,
  recordDate: string,
  selectedDate: string,
  todayKey = localDiaryDateKey(),
): SkinDiaryDisplayRecordContext {
  if (recordDate === todayKey && selectedDate === todayKey) return 'today'
  return context
}

function recordedAt(record: HistoryListItem): number {
  const timestamp = new Date(record.generatedAt).getTime()
  return Number.isNaN(timestamp) ? Number.NEGATIVE_INFINITY : timestamp
}

/** 按生成时间从新到旧排列，无法解析的时间放在末尾。 */
export function sortSkinDiaryRecords(records: HistoryListItem[]): HistoryListItem[] {
  return [...records].sort((left, right) => recordedAt(right) - recordedAt(left))
}

/**
 * 合并 latest 与历史列表。latest 优先保留，避免同一条记录被历史分页结果覆盖。
 */
export function mergeSkinDiaryRecords(
  latest: HistoryListItem | null,
  history: HistoryListItem[],
): HistoryListItem[] {
  const recordById = new Map<string, HistoryListItem>()
  for (const record of latest ? [latest, ...history] : history) {
    const key = String(record.historyRecordId)
    if (!recordById.has(key)) {
      recordById.set(key, record)
    }
  }
  return sortSkinDiaryRecords([...recordById.values()])
}

/**
 * 同一天可能存在多次检测。日期控件只保留当日最新的一条，避免同一日期产生歧义。
 */
export function collapseSkinDiaryRecordsByDate(records: HistoryListItem[]): HistoryListItem[] {
  const recordByDate = new Map<string, HistoryListItem>()
  for (const record of sortSkinDiaryRecords(records)) {
    if (!recordByDate.has(record.diaryDate)) {
      recordByDate.set(record.diaryDate, record)
    }
  }
  return sortSkinDiaryRecords([...recordByDate.values()])
}

/**
 * 首次进入优先选择本地当天的最新检测；当天没有记录时，从完整历史中选择真正最新的一条，
 * 并把日期控件停在该记录自己的日期。不能把“今天”设成选中日后再混入最近一次正文，
 * 否则日期标题与左右切换都会和正在展示的记录错位。
 *
 * `/latest` 只应作为历史记录的补充来源，不能覆盖已加载历史中的时间排序；否则服务端
 * latest 投影滞后时，首页会固定展示旧记录。
 */
export function pickInitialSkinDiaryRecord(
  records: HistoryListItem[],
  todayKey: string,
): SkinDiaryHomeSelection | null {
  const ordered = sortSkinDiaryRecords(records)
  if (ordered.length === 0) return null

  const todayRecord = ordered.find((record) => record.diaryDate === todayKey)
  if (todayRecord) {
    return { record: todayRecord, context: 'today', selectedDate: todayKey }
  }

  return {
    record: ordered[0],
    context: 'latest_fallback',
    selectedDate: ordered[0].diaryDate,
  }
}
