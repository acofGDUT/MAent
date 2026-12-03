import {
  SkinDiaryApi,
  toHistoryListItem,
  type HistoryListItem,
  type StepVO,
} from '../../../api/skin-diary'
import {
  setPendingSkinDiaryCalendarSelection,
} from '../../../utils/skin-diary-history-selection'
import {
  advanceSkinDiaryCalendarHistoryProgress,
  buildCompleteSkinDiaryCalendarSnapshot,
  buildSkinDiaryCalendarMonthDays,
  calendarMonthKey,
  calendarMonthLabel,
  compareDiaryDates,
  shiftCalendarMonth,
  type SkinDiaryCalendarDay,
  type SkinDiaryCalendarSnapshot,
} from '../../../utils/skin-diary-calendar'
import { localDiaryDateKey } from '../../../utils/skin-diary-home-selection'

type ViewState = 'loading' | 'ready' | 'error'

interface PlanPreview {
  label: string
  title: string
  meta: string
}

interface PageData {
  statusBarHeight: number
  viewState: ViewState
  errorMessage: string
  selectedDate: string
  selectedDateLabel: string
  calendarMonth: string
  calendarMonthLabel: string
  calendarDays: SkinDiaryCalendarDay[]
  canGoPreviousMonth: boolean
  canGoNextMonth: boolean
  hasRecord: boolean
  selectedRecord: HistoryListItem | null
  recordMeta: string
  morningPlan: PlanPreview
  eveningPlan: PlanPreview
  referenceHint: string
  sourceImageUrl: string
  sourceImageCount: number
}

const DEFAULT_MORNING_PLAN: PlanPreview = {
  label: '晨间方案',
  title: '轻柔清洁与防晒',
  meta: '按日常节奏护理',
}

const DEFAULT_EVENING_PLAN: PlanPreview = {
  label: '晚间方案',
  title: '温和舒缓与保湿',
  meta: '按日常节奏护理',
}

function isValidDiaryDate(value: string): boolean {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) return false
  const [year, month, day] = value.split('-').map(Number)
  const date = new Date(year, month - 1, day)
  return date.getFullYear() === year
    && date.getMonth() === month - 1
    && date.getDate() === day
}

function formatDateLabel(value: string): string {
  const matched = value.match(/^(\d{4})-(\d{2})-(\d{2})$/)
  if (!matched) return value
  return `${matched[1]}年${Number(matched[2])}月${Number(matched[3])}日`
}

function formatRecordMeta(value: string): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '当日检测已完成'
  const hour = String(date.getHours()).padStart(2, '0')
  const minute = String(date.getMinutes()).padStart(2, '0')
  return `当日检测 · ${hour}:${minute}`
}

/** 往日记录里的「今日」是生成当天的说法，日历回看时改成「当日」。当天记录保持原文。 */
function displayRecordForDate(record: HistoryListItem, diaryDate: string): HistoryListItem {
  if (diaryDate === localDiaryDateKey()) return record
  return {
    ...record,
    stateLabel: record.stateLabel.replace(/今日/g, '当日'),
    summary: record.summary.replace(/今日/g, '当日'),
  }
}

function planPreview(
  label: string,
  steps: StepVO[],
  fallback: PlanPreview,
): PlanPreview {
  if (!Array.isArray(steps) || steps.length === 0) return { ...fallback, label }
  const sorted = [...steps].sort((left, right) => left.order - right.order)
  return {
    label,
    title: sorted[0]?.title || fallback.title,
    meta: `共${sorted.length}步护理`,
  }
}

Page({
  _requestGeneration: 0,
  _snapshot: null as SkinDiaryCalendarSnapshot | null,

  data: {
    statusBarHeight: 0,
    viewState: 'loading',
    errorMessage: '',
    selectedDate: '',
    selectedDateLabel: '',
    calendarMonth: '',
    calendarMonthLabel: '',
    calendarDays: [],
    canGoPreviousMonth: false,
    canGoNextMonth: false,
    hasRecord: false,
    selectedRecord: null,
    recordMeta: '',
    morningPlan: DEFAULT_MORNING_PLAN,
    eveningPlan: DEFAULT_EVENING_PLAN,
    referenceHint: '',
    sourceImageUrl: '',
    sourceImageCount: 0,
  } as PageData,

  onLoad(options) {
    const system = wx.getSystemInfoSync()
    const today = localDiaryDateKey()
    const requestedDate = String(options?.selectedDate || '').trim()
    const selectedDate = isValidDiaryDate(requestedDate)
      && compareDiaryDates(requestedDate, today) <= 0
      ? requestedDate
      : today
    this.setData({
      statusBarHeight: system.statusBarHeight || 0,
      selectedDate,
      selectedDateLabel: formatDateLabel(selectedDate),
    })
    void this._loadCalendar()
  },

  onUnload() {
    this._requestGeneration += 1
    this._snapshot = null
  },

  async _loadCalendar() {
    const generation = ++this._requestGeneration
    this.setData({ viewState: 'loading', errorMessage: '' })
    try {
      const pageSize = 100
      let pageNo = 1
      let expectedTotal: number | null = null
      let receivedCount = 0
      const records: HistoryListItem[] = []

      while (expectedTotal === null || receivedCount < expectedTotal) {
        const response = await SkinDiaryApi.listHistory(
          { pageNo, pageSize },
          { showLoading: false, showError: false },
        )
        if (generation !== this._requestGeneration) return
        const result = response.data
        if (response.code !== 0 || !result || !Array.isArray(result.list)) {
          throw new Error('skin diary calendar request failed')
        }
        const progress = advanceSkinDiaryCalendarHistoryProgress(
          expectedTotal,
          receivedCount,
          result.list.length,
          result.total,
        )
        if (!progress) throw new Error('skin diary calendar history changed')
        expectedTotal = progress.expectedTotal

        for (const item of result.list) {
          const record = toHistoryListItem(item)
          if (!record) throw new Error('skin diary calendar contains invalid record')
          records.push(record)
        }
        receivedCount = progress.receivedCount
        if (receivedCount === expectedTotal) break
        if (result.list.length === 0) throw new Error('skin diary calendar page ended early')
        pageNo += 1
      }

      const snapshot = buildCompleteSkinDiaryCalendarSnapshot(records, expectedTotal ?? 0)
      if (!snapshot) throw new Error('skin diary calendar snapshot is incomplete')
      if (generation !== this._requestGeneration) return
      this._snapshot = snapshot
      this.setData({ viewState: 'ready', errorMessage: '' })
      this._applyMonth(calendarMonthKey(this.data.selectedDate))
      this._applySelectedDate(this.data.selectedDate)
    } catch (error) {
      if (generation !== this._requestGeneration) return
      console.error('[skin-diary/calendar] 加载失败', error)
      this._snapshot = null
      this.setData({
        viewState: 'error',
        errorMessage: '日期记录暂时无法加载，请检查网络后重试。',
      })
    }
  },

  _applyMonth(monthKey: string) {
    const snapshot = this._snapshot
    if (!snapshot) return
    const todayMonth = calendarMonthKey(localDiaryDateKey())
    const firstMonth = snapshot.firstAvailableMonth || todayMonth
    const nextMonth = compareDiaryDates(`${monthKey}-01`, `${firstMonth}-01`) < 0
      ? firstMonth
      : compareDiaryDates(`${monthKey}-01`, `${todayMonth}-01`) > 0
        ? todayMonth
        : monthKey
    this.setData({
      calendarMonth: nextMonth,
      calendarMonthLabel: calendarMonthLabel(nextMonth),
      calendarDays: buildSkinDiaryCalendarMonthDays(
        nextMonth,
        this.data.selectedDate,
        localDiaryDateKey(),
        snapshot.recordsByDate,
      ),
      canGoPreviousMonth: compareDiaryDates(`${nextMonth}-01`, `${firstMonth}-01`) > 0,
      canGoNextMonth: compareDiaryDates(`${nextMonth}-01`, `${todayMonth}-01`) < 0,
    })
  },

  _applySelectedDate(diaryDate: string) {
    const snapshot = this._snapshot
    if (!snapshot) return
    const record = snapshot.recordsByDate[diaryDate] || null
    const planReference = record || snapshot.latestRecord
    const sourceImages = record?.sourceImageUrls || []
    this.setData({
      selectedDate: diaryDate,
      selectedDateLabel: formatDateLabel(diaryDate),
      calendarDays: buildSkinDiaryCalendarMonthDays(
        this.data.calendarMonth,
        diaryDate,
        localDiaryDateKey(),
        snapshot.recordsByDate,
      ),
      hasRecord: Boolean(record),
      selectedRecord: record ? displayRecordForDate(record, diaryDate) : null,
      recordMeta: record ? formatRecordMeta(record.generatedAt) : '',
      morningPlan: planPreview(
        '晨间方案',
        planReference?.morningSteps || [],
        DEFAULT_MORNING_PLAN,
      ),
      eveningPlan: planPreview(
        '晚间方案',
        planReference?.eveningSteps || [],
        DEFAULT_EVENING_PLAN,
      ),
      referenceHint: record
        ? '已保存当天的检测结果和护理方案'
        : snapshot.latestRecord
          ? '当天没有检测，护理节奏参考最近一次有效记录'
          : '当天没有检测，以下为基础护理提示',
      sourceImageUrl: sourceImages[0] || '',
      sourceImageCount: sourceImages.length,
    })
  },

  onMonthNavigate(e: WechatMiniprogram.TouchEvent) {
    if (this.data.viewState !== 'ready') return
    const direction = Number((e.currentTarget.dataset as { direction?: number | string }).direction)
    if (direction === -1 && !this.data.canGoPreviousMonth) return
    if (direction === 1 && !this.data.canGoNextMonth) return
    if (direction !== -1 && direction !== 1) return
    this._applyMonth(shiftCalendarMonth(this.data.calendarMonth, direction))
  },

  onDayTap(e: WechatMiniprogram.TouchEvent) {
    if (this.data.viewState !== 'ready') return
    const dataset = e.currentTarget.dataset as { date?: string; disabled?: boolean | string }
    if (dataset.disabled === true || dataset.disabled === 'true') return
    const diaryDate = String(dataset.date || '')
    if (!isValidDiaryDate(diaryDate)) return
    this._applySelectedDate(diaryDate)
  },

  onTodayTap() {
    if (this.data.viewState !== 'ready') return
    const today = localDiaryDateKey()
    this.setData({ selectedDate: today })
    this._applyMonth(calendarMonthKey(today))
    this._applySelectedDate(today)
  },

  _leaveWithSelection() {
    const snapshot = this._snapshot
    if (snapshot) {
      setPendingSkinDiaryCalendarSelection({
        diaryDate: this.data.selectedDate,
        records: snapshot.records,
      })
    }
    if (getCurrentPages().length > 1) {
      wx.navigateBack()
      return
    }
    wx.switchTab({ url: '/pages/skin-diary/index' })
  },

  onRecordTap() {
    if (!this.data.hasRecord) return
    this._leaveWithSelection()
  },

  onBack() {
    this._leaveWithSelection()
  },

  onRetry() {
    if (this.data.viewState === 'loading') return
    void this._loadCalendar()
  },
})
