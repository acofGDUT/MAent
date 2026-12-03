import SkinDiaryApi, {
  toHistoryListItem,
  type ChipVO,
  type HistoryListItem,
} from '../../../api/skin-diary'
import {
  setPendingSkinDiaryHistoryRecord,
  takePendingSkinDiaryHistoryRecord,
} from '../../../utils/skin-diary-history-selection'
import {
  chooseSkinDiaryPlanTab,
  type SkinDiaryPlanTab,
} from '../../../utils/skin-diary-plan-period'

type TabKey = SkinDiaryPlanTab
type ViewState = 'loading' | 'success' | 'error'

interface DetailMetric {
  label: string
  description: string
}

interface DetailInsight {
  order: string
  title: string
  description: string
}

interface DetailIssue {
  label: string
  analysis: string
  suggestion: string
  imageUrl: string
  imageUrls: string[]
}

interface DetailTheme {
  accent: string
  soft: string
}

interface PageData {
  statusBarHeight: number
  viewState: ViewState
  errorMessage: string
  historyRecordId: string
  record: HistoryListItem | null
  activeTab: TabKey
  primaryTaskLabel: string
  detectionMeta: string
  metrics: DetailMetric[]
  insights: DetailInsight[]
  issues: DetailIssue[]
  hasSteps: boolean
  showImagePreview: boolean
  previewImages: string[]
  previewCurrent: number
  previewCaptions: string[]
  previewCaptionTexts: string[]
  accent: string
  soft: string
}

const DETAIL_THEMES: Record<HistoryListItem['skinStatus'], DetailTheme> = {
  concern: { accent: '#ac5f78', soft: '#f6e6ee' },
  fluctuating: { accent: '#b27b45', soft: '#f9ecd9' },
  stable: { accent: '#7e9889', soft: '#ecf1ee' },
  improving: { accent: '#826aa6', soft: '#eee8f7' },
  excellent: { accent: '#745c96', soft: '#eee9f6' },
}

function hasText(value: unknown): value is string {
  return typeof value === 'string' && value.trim().length > 0
}

function formatDetectionMeta(value: string): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '本次检测已完成'
  const now = new Date()
  const pad2 = (part: number) => String(part).padStart(2, '0')
  const isToday = date.getFullYear() === now.getFullYear()
    && date.getMonth() === now.getMonth()
    && date.getDate() === now.getDate()
  const dateLabel = isToday ? '今天' : `${date.getMonth() + 1}月${date.getDate()}日`
  return `${dateLabel} ${pad2(date.getHours())}:${pad2(date.getMinutes())} · 本次检测已完成`
}

function chipSuggestion(chip: ChipVO): string {
  if (hasText(chip.suggestion)) return chip.suggestion
  if (Array.isArray(chip.care_suggestions)) {
    const text = chip.care_suggestions.filter(hasText).join('；')
    if (text) return text
  }
  return `围绕${chip.label}继续使用当前护理方案，并留意后续变化。`
}

function toMetrics(chips: ChipVO[]): DetailMetric[] {
  return chips.slice(0, 3).map((chip) => ({
    label: chip.label,
    description: chip.severity || (chip.isNew ? '新发现' : '持续观察'),
  }))
}

function toInsights(record: HistoryListItem): DetailInsight[] {
  const chipInsights = record.chips.slice(0, 3).map((chip, index) => ({
    order: `0${index + 1}`,
    title: chip.isNew ? `${chip.label}是本次新增关注` : `${chip.label}需要继续关注`,
    description: hasText(chip.analysis) ? chip.analysis : chipSuggestion(chip),
  }))
  const fallback: DetailInsight[] = [
    { order: '01', title: '整体状态已为你整理', description: record.summary || '本次检测结果已同步到肌肤日记。' },
    { order: '02', title: '护理建议会随检测更新', description: '后续可结合每天的肌肤状态，持续观察变化。' },
    { order: '03', title: '今晚宜保持温和护理', description: '避免同时叠加过多新品，让皮肤有稳定恢复的空间。' },
  ]
  return [...chipInsights, ...fallback].slice(0, 3).map((item, index) => ({
    ...item,
    order: `0${index + 1}`,
  }))
}

function toIssues(chips: ChipVO[]): DetailIssue[] {
  return chips.slice(0, 3).map((chip) => {
    const imageUrls = Array.isArray(chip.image_urls) ? chip.image_urls.filter(hasText) : []
    return {
      label: chip.label,
      analysis: hasText(chip.analysis) ? chip.analysis : `本次检测中发现${chip.label}，建议结合近期状态持续观察。`,
      suggestion: chipSuggestion(chip),
      imageUrl: imageUrls[0] || '',
      imageUrls,
    }
  })
}

Page({
  data: {
    statusBarHeight: 0,
    viewState: 'loading',
    errorMessage: '',
    historyRecordId: '',
    record: null,
    activeTab: 'evening',
    primaryTaskLabel: '查看晚间方案',
    detectionMeta: '',
    metrics: [],
    insights: [],
    issues: [],
    hasSteps: false,
    showImagePreview: false,
    previewImages: [],
    previewCurrent: 0,
    previewCaptions: [],
    previewCaptionTexts: [],
    accent: DETAIL_THEMES.stable.accent,
    soft: DETAIL_THEMES.stable.soft,
  } as PageData,

  onLoad(options) {
    const system = wx.getSystemInfoSync()
    const historyRecordId = String(options?.historyRecordId || '').trim()
    this.setData({ statusBarHeight: system.statusBarHeight || 0, historyRecordId })

    const pendingRecord = takePendingSkinDiaryHistoryRecord(historyRecordId)
    if (pendingRecord) {
      this._applyRecord(pendingRecord)
      return
    }
    if (!historyRecordId) {
      this._showError('缺少这条肌肤日记的信息，请返回后重试。')
      return
    }
    void this._fetchRecord(historyRecordId)
  },

  onShow() {
    const record = this.data.record
    if (!record) return
    const activeTab = chooseSkinDiaryPlanTab(record.morningSteps, record.eveningSteps)
    if (activeTab === this.data.activeTab) return
    this.setData({
      activeTab,
      primaryTaskLabel: activeTab === 'morning' ? '查看晨间方案' : '查看晚间方案',
    })
  },

  async _fetchRecord(historyRecordId: string) {
    this.setData({ viewState: 'loading', errorMessage: '' })
    try {
      const response = await SkinDiaryApi.getDetail(historyRecordId, { showLoading: false, showError: false })
      if (response.code !== 0 || !response.data) throw new Error('skin diary record is unavailable')
      const record = toHistoryListItem({
        id: response.data.id || historyRecordId,
        analyzedAt: response.data.analyzedAt,
        state: response.data.state,
        stateLabel: response.data.stateLabel,
        summary: response.data.summary,
        chips: response.data.chips,
        morningSteps: response.data.morningSteps,
        eveningSteps: response.data.eveningSteps,
      })
      if (!record) throw new Error('skin diary record is invalid')
      this._applyRecord(record)
    } catch (error) {
      console.error('[skin-diary/detail] 加载失败', error)
      this._showError('这条肌肤日记暂时无法加载，请稍后重试。')
    }
  },

  _applyRecord(record: HistoryListItem) {
    const activeTab = chooseSkinDiaryPlanTab(record.morningSteps, record.eveningSteps)
    const theme = DETAIL_THEMES[record.skinStatus] || DETAIL_THEMES.stable
    this.setData({
      viewState: 'success',
      errorMessage: '',
      record,
      historyRecordId: String(record.historyRecordId),
      activeTab,
      primaryTaskLabel: activeTab === 'evening' ? '查看晚间方案' : '查看晨间方案',
      detectionMeta: formatDetectionMeta(record.generatedAt),
      metrics: toMetrics(record.chips),
      insights: toInsights(record),
      issues: toIssues(record.chips),
      hasSteps: record.morningSteps.length > 0 || record.eveningSteps.length > 0,
      accent: theme.accent,
      soft: theme.soft,
    })
  },

  onBack() {
    if (getCurrentPages().length > 1) {
      wx.navigateBack()
      return
    }
    wx.switchTab({ url: '/pages/skin-diary/index' })
  },

  onPrimaryTaskTap() {
    if (this.data.record) setPendingSkinDiaryHistoryRecord(this.data.record)
    const params = [`tab=${encodeURIComponent(this.data.activeTab)}`]
    if (this.data.historyRecordId) params.push(`historyRecordId=${encodeURIComponent(this.data.historyRecordId)}`)
    wx.navigateTo({
      url: `/pages/skin-diary/task/index?${params.join('&')}`,
      fail: (error) => {
        console.error('[skin-diary/detail] 打开任务页失败', error)
        wx.showToast({ title: '暂时无法打开今日任务', icon: 'none' })
      },
    })
  },

  onIssueImageTap(e: WechatMiniprogram.TouchEvent) {
    const dataset = e.currentTarget.dataset as { images?: string[]; label?: string }
    if (!Array.isArray(dataset.images) || dataset.images.length === 0) return
    const label = dataset.label || ''
    this.setData({
      showImagePreview: true,
      previewImages: dataset.images,
      previewCurrent: 0,
      previewCaptions: dataset.images.map(() => label),
      previewCaptionTexts: dataset.images.map(() => ''),
    })
  },

  onPreviewClose() {
    this.setData({
      showImagePreview: false,
      previewImages: [],
      previewCurrent: 0,
      previewCaptions: [],
      previewCaptionTexts: [],
    })
  },

  onPreviewChange(e: WechatMiniprogram.CustomEvent<{ current: number }>) {
    this.setData({ previewCurrent: e.detail.current })
  },

  onRetry() {
    if (this.data.historyRecordId) void this._fetchRecord(this.data.historyRecordId)
  },

  _showError(errorMessage: string) {
    this.setData({ viewState: 'error', errorMessage, record: null, metrics: [], insights: [], issues: [] })
  },
})
