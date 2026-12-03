import SkinDiaryApi, {
  toHistoryListItem,
  type HistoryListItem,
  type SkinDiaryRespVO,
} from '../../api/skin-diary'
import { setPendingSkinDiaryHistoryRecord } from '../../utils/skin-diary-history-selection'

const WEEKDAYS = ['日', '一', '二', '三', '四', '五', '六']

const STATE_THEME: Record<
  SkinDiaryRespVO['state'],
  { accent: string; cardBg: string; titleIcon: string; timeColor: string; tagBg: string; tagColor: string; thumbBg: string }
> = {
  concern: {
    accent: '#ea6b62',
    cardBg: 'linear-gradient(180deg, #fff1ef 0%, #fff8f7 100%)',
    titleIcon: '⚠️',
    timeColor: '#eb5e55',
    tagBg: '#ffe6e3',
    tagColor: '#8c4a43',
    thumbBg: '#f4c7bf',
  },
  fluctuating: {
    accent: '#d6a03a',
    cardBg: 'linear-gradient(180deg, #fff8e8 0%, #fffdf7 100%)',
    titleIcon: '📊',
    timeColor: '#c48f2f',
    tagBg: '#ffeccd',
    tagColor: '#7b6130',
    thumbBg: '#efdbaf',
  },
  stable: {
    accent: '#4eb486',
    cardBg: 'linear-gradient(180deg, #eef9f3 0%, #f9fffc 100%)',
    titleIcon: '✨',
    timeColor: '#319f70',
    tagBg: '#f6ead1',
    tagColor: '#7a6541',
    thumbBg: '#d5eadf',
  },
  improving: {
    accent: '#8a73d7',
    cardBg: 'linear-gradient(180deg, #f4f0ff 0%, #fcfbff 100%)',
    titleIcon: '🌷',
    timeColor: '#7b63ca',
    tagBg: '#efe8ff',
    tagColor: '#635091',
    thumbBg: '#dfd5fb',
  },
  excellent: {
    accent: '#7d68cf',
    cardBg: 'linear-gradient(180deg, #f3efff 0%, #fbfaff 100%)',
    titleIcon: '👑',
    timeColor: '#6e58be',
    tagBg: '#eadfff',
    tagColor: '#5f4a96',
    thumbBg: '#ddd2fb',
  },
}

interface CalendarCell {
  key: string
  day: number
  dayLabel: string
  isCurrentMonth: boolean
  isSelected: boolean
  hasRecords: boolean
  markers: string[]
}

interface HistoryCardItem extends HistoryListItem {
  titleIcon: string
  accent: string
  cardBg: string
  timeColor: string
  tagBg: string
  tagColor: string
  thumbBg: string
  thumbUrl: string
  showThumb: boolean
}

interface PageData {
  statusBarHeight: number
  loading: boolean
  error: string
  showEmpty: boolean
  weekdayLabels: string[]
  currentYear: number
  currentMonth: number
  currentMonthLabel: string
  selectedDateKey: string
  selectedDateLabel: string
  calendarWeeks: CalendarCell[][]
  selectedItems: HistoryCardItem[]
}

function pad2(value: number): string {
  return String(value).padStart(2, '0')
}

function parseDateTime(input: string): Date | null {
  if (!input) return null
  const normalized = input.includes('T') ? input : input.replace(' ', 'T')
  const date = new Date(normalized)
  return Number.isNaN(date.getTime()) ? null : date
}

function compareGeneratedAtDesc(a: HistoryListItem, b: HistoryListItem): number {
  const left = parseDateTime(a.generatedAt)?.getTime() ?? 0
  const right = parseDateTime(b.generatedAt)?.getTime() ?? 0
  return right - left
}

function monthLabel(year: number, month: number): string {
  return `${year}年 ${month}月`
}

function firstThumbUrl(item: HistoryListItem): string {
  for (const chip of item.chips) {
    if (Array.isArray(chip.image_urls) && chip.image_urls.length > 0) {
      return chip.image_urls[0]
    }
  }
  return ''
}

function shouldShowThumb(item: HistoryListItem, thumbUrl: string): boolean {
  if (!thumbUrl) return false
  return item.skinStatus === 'concern' || item.skinStatus === 'fluctuating'
}

Page({
  _historyItems: [] as HistoryListItem[],
  _itemsByDate: {} as Record<string, HistoryListItem[]>,

  data: {
    statusBarHeight: 0,
    loading: true,
    error: '',
    showEmpty: false,
    weekdayLabels: WEEKDAYS,
    currentYear: 0,
    currentMonth: 0,
    currentMonthLabel: '',
    selectedDateKey: '',
    selectedDateLabel: '',
    calendarWeeks: [],
    selectedItems: [],
  } as PageData,

  onLoad() {
    const now = new Date()
    this.setData({
      statusBarHeight: wx.getSystemInfoSync().statusBarHeight,
      currentYear: now.getFullYear(),
      currentMonth: now.getMonth() + 1,
      currentMonthLabel: monthLabel(now.getFullYear(), now.getMonth() + 1),
    })
    this._loadHistory()
  },

  async _loadHistory() {
    this.setData({ loading: true, error: '', showEmpty: false })
    try {
      const res = await SkinDiaryApi.listHistory({ pageNo: 1, pageSize: 100 })
      const rawList = Array.isArray(res.data?.list) ? res.data.list : []
      const items = rawList
        .map((item) => toHistoryListItem(item))
        .filter((item): item is HistoryListItem => Boolean(item))
        .sort(compareGeneratedAtDesc)

      this._historyItems = items
      this._itemsByDate = this._buildItemsByDate(items)

      if (items.length === 0) {
        this.setData({
          loading: false,
          showEmpty: true,
          calendarWeeks: [],
          selectedItems: [],
          selectedDateKey: '',
          selectedDateLabel: '',
        })
        return
      }

      const firstDate = parseDateTime(items[0].generatedAt) ?? new Date()
      const selectedDateKey = items[0].diaryDate
      this._setCurrentMonth(firstDate.getFullYear(), firstDate.getMonth() + 1, selectedDateKey)
      this.setData({ loading: false })
    } catch (error) {
      console.error('[report-history] load history failed', error)
      this.setData({
        loading: false,
        error: '历史记录加载失败，请稍后重试',
        showEmpty: false,
      })
    }
  },

  _buildItemsByDate(items: HistoryListItem[]): Record<string, HistoryListItem[]> {
    const grouped: Record<string, HistoryListItem[]> = {}
    items.forEach((item) => {
      if (!grouped[item.diaryDate]) {
        grouped[item.diaryDate] = []
      }
      grouped[item.diaryDate].push(item)
    })
    Object.values(grouped).forEach((list) => list.sort(compareGeneratedAtDesc))
    return grouped
  },

  _setCurrentMonth(year: number, month: number, preferredDateKey = '') {
    const selectedDateKey = this._resolveSelectedDateKey(year, month, preferredDateKey)
    const calendarWeeks = this._buildCalendarWeeks(year, month, selectedDateKey)
    const selectedItems = this._buildSelectedItems(selectedDateKey)
    this.setData({
      currentYear: year,
      currentMonth: month,
      currentMonthLabel: monthLabel(year, month),
      selectedDateKey,
      selectedDateLabel: this._buildSelectedDateLabel(selectedDateKey, selectedItems.length),
      calendarWeeks,
      selectedItems,
    })
  },

  _resolveSelectedDateKey(year: number, month: number, preferredDateKey: string): string {
    const monthPrefix = `${year}-${pad2(month)}-`
    const inMonth = this._historyItems.filter((item) => item.diaryDate.startsWith(monthPrefix))
    if (preferredDateKey && preferredDateKey.startsWith(monthPrefix)) {
      return preferredDateKey
    }
    if (inMonth.length > 0) {
      return inMonth[0].diaryDate
    }
    return `${year}-${pad2(month)}-01`
  },

  _buildCalendarWeeks(year: number, month: number, selectedDateKey: string): CalendarCell[][] {
    const firstDay = new Date(year, month - 1, 1)
    const startWeekday = firstDay.getDay()
    const daysInMonth = new Date(year, month, 0).getDate()
    const prevMonthDays = new Date(year, month - 1, 0).getDate()
    const totalSlots = startWeekday + daysInMonth <= 35 ? 35 : 42
    const cells: CalendarCell[] = []

    for (let index = 0; index < totalSlots; index += 1) {
      const offset = index - startWeekday + 1
      let cellYear = year
      let cellMonth = month
      let cellDay = offset

      if (offset <= 0) {
        cellMonth = month - 1
        if (cellMonth === 0) {
          cellMonth = 12
          cellYear -= 1
        }
        cellDay = prevMonthDays + offset
      } else if (offset > daysInMonth) {
        cellMonth = month + 1
        if (cellMonth === 13) {
          cellMonth = 1
          cellYear += 1
        }
        cellDay = offset - daysInMonth
      }

      const key = `${cellYear}-${pad2(cellMonth)}-${pad2(cellDay)}`
      const items = this._itemsByDate[key] ?? []
      const isCurrentMonth = cellMonth === month
      cells.push({
        key,
        day: cellDay,
        dayLabel: isCurrentMonth ? String(cellDay) : '',
        isCurrentMonth,
        isSelected: isCurrentMonth && key === selectedDateKey,
        hasRecords: isCurrentMonth && items.length > 0,
        markers: isCurrentMonth ? items.slice(0, 3).map((item) => STATE_THEME[item.skinStatus].accent) : [],
      })
    }

    const weeks: CalendarCell[][] = []
    for (let index = 0; index < cells.length; index += 7) {
      weeks.push(cells.slice(index, index + 7))
    }
    return weeks
  },

  _buildSelectedItems(selectedDateKey: string): HistoryCardItem[] {
    const items = this._itemsByDate[selectedDateKey] ?? []
    return items.map((item) => {
      const theme = STATE_THEME[item.skinStatus]
      const thumbUrl = firstThumbUrl(item)
      return {
        ...item,
        titleIcon: theme.titleIcon,
        accent: theme.accent,
        cardBg: theme.cardBg,
        timeColor: theme.timeColor,
        tagBg: theme.tagBg,
        tagColor: theme.tagColor,
        thumbBg: theme.thumbBg,
        thumbUrl,
        showThumb: shouldShowThumb(item, thumbUrl),
      }
    })
  },

  _buildSelectedDateLabel(selectedDateKey: string, count: number): string {
    if (!selectedDateKey) return ''
    const parsed = parseDateTime(`${selectedDateKey}T00:00:00`)
    if (!parsed) return ''
    return `${parsed.getMonth() + 1}月${parsed.getDate()}日 · ${count} 条记录`
  },

  onTapDate(e: WechatMiniprogram.TouchEvent) {
    const { dateKey } = e.currentTarget.dataset as { dateKey?: string }
    if (!dateKey) return
    const monthPrefix = `${this.data.currentYear}-${pad2(this.data.currentMonth)}-`
    if (!dateKey.startsWith(monthPrefix)) return
    const parsed = parseDateTime(`${dateKey}T00:00:00`)
    if (!parsed) return
    this._setCurrentMonth(parsed.getFullYear(), parsed.getMonth() + 1, dateKey)
  },

  onPrevMonth() {
    const base = new Date(this.data.currentYear, this.data.currentMonth - 2, 1)
    this._setCurrentMonth(base.getFullYear(), base.getMonth() + 1)
  },

  onNextMonth() {
    const base = new Date(this.data.currentYear, this.data.currentMonth, 1)
    this._setCurrentMonth(base.getFullYear(), base.getMonth() + 1)
  },

  onPrevYear() {
    this._setCurrentMonth(this.data.currentYear - 1, this.data.currentMonth)
  },

  onNextYear() {
    this._setCurrentMonth(this.data.currentYear + 1, this.data.currentMonth)
  },

  onRetry() {
    if (this.data.loading) return
    this._loadHistory()
  },

  onHistoryItemTap(e: WechatMiniprogram.TouchEvent) {
    const { historyRecordId } = e.currentTarget.dataset as { historyRecordId?: string | number }
    if (!historyRecordId) {
      wx.showToast({ title: '这条历史记录暂时无法打开，请稍后重试', icon: 'none' })
      return
    }

    const record = this._historyItems.find((item) => String(item.historyRecordId) === String(historyRecordId))
    setPendingSkinDiaryHistoryRecord(record ?? null)
    wx.navigateTo({
      url: `/pages/skin-diary/detail/index?historyRecordId=${encodeURIComponent(String(historyRecordId))}`,
      success: (res) => {
        if (record) {
          res.eventChannel.emit('history-record:selected', { record })
        }
      },
      fail: (error) => {
        console.error('[report-history] open detail failed', error)
        wx.showToast({ title: '历史详情暂时不可用，请稍后重试', icon: 'none' })
      },
    })
  },

  goBack() {
    wx.navigateBack({
      fail: () => {
        wx.switchTab({ url: '/pages/skin-diary/index' })
      },
    })
  },
})
