import {
  SkinDiaryApi,
  toHistoryListItem,
  type ChipVO,
  type HistoryListItem,
  type SkinDiaryRespVO,
  type StepVO,
} from '../../api/skin-diary'
import {
  consumeSkinDiaryReturnTabRoute,
  DEFAULT_SKIN_DIARY_RETURN_TAB_ROUTE,
  syncCustomTabBarForPage,
} from '../../utils/skin-diary-tab'
import { trackPageContentReady } from '../../utils/behavior-tracker'
import {
  clearPendingSkinDiaryProgressView,
  markCompletedProgressViewed,
  readPendingSkinDiaryProgressView,
} from '../../utils/generation-progress-viewed'
import {
  setPendingSkinDiaryHistoryRecord,
  takePendingSkinDiaryCalendarSelection,
  takePendingSkinDiaryOpenRecordId,
  type SkinDiaryCalendarSelection,
} from '../../utils/skin-diary-history-selection'
import {
  collapseSkinDiaryRecordsByDate,
  localDiaryDateKey,
  mergeSkinDiaryRecords,
  pickInitialSkinDiaryRecord,
  resolveSkinDiaryDisplayRecordContext,
  type SkinDiaryHomeRecordContext,
} from '../../utils/skin-diary-home-selection'
import {
  advanceSkinDiaryCalendarHistoryProgress,
  buildCompleteSkinDiaryCalendarSnapshot,
  compareDiaryDates,
  findAdjacentSkinDiaryRecord,
  type SkinDiaryCalendarSnapshot,
} from '../../utils/skin-diary-calendar'
import {
  chooseSkinDiaryPlanTab,
  type SkinDiaryPlanTab,
} from '../../utils/skin-diary-plan-period'

type StateKey = SkinDiaryRespVO['state']
type TabKey = SkinDiaryPlanTab
type RecordContext = Exclude<SkinDiaryHomeRecordContext, 'no_record'>
type SelectedMode = 'record' | 'no_record'

interface StateConfig {
  cardStyle: string
  accentColor: string
  softColor: string
}

const STATE_CONFIG: Record<StateKey, StateConfig> = {
  concern: {
    cardStyle: 'background: linear-gradient(135deg, #ffeef3 0%, #f8edf8 100%);',
    accentColor: '#944b66',
    softColor: '#f6dce6',
  },
  fluctuating: {
    cardStyle: 'background: linear-gradient(135deg, #fff2e8 0%, #f9edf7 100%);',
    accentColor: '#935340',
    softColor: '#f8e2d5',
  },
  stable: {
    cardStyle: 'background: linear-gradient(135deg, #fff0f5 0%, #f8eef8 100%);',
    accentColor: '#a45270',
    softColor: '#f6dfe9',
  },
  improving: {
    cardStyle: 'background: linear-gradient(135deg, #f3edff 0%, #fbeef5 100%);',
    accentColor: '#74518c',
    softColor: '#e8dcf4',
  },
  excellent: {
    cardStyle: 'background: linear-gradient(135deg, #f3edff 0%, #f7eefb 100%);',
    accentColor: '#65517e',
    softColor: '#e7dcf2',
  },
}

interface DiaryChipView {
  label: string
  imageUrl: string
  imageUrls: string[]
  analysis: string
  careText: string
}

interface DailyAdviceItem {
  type: 'sleep' | 'sun'
  icon: string
  title: string
  description: string
}

interface PageData {
  diary: SkinDiaryRespVO | null
  loading: boolean
  error: string
  statusBarHeight: number
  recordContext: SkinDiaryHomeRecordContext
  contextHint: string
  planSectionTitle: string
  chipsSectionTitle: string
  selectedDisplayDate: string
  selectedMode: SelectedMode
  hasDateSelection: boolean
  canGoPrevious: boolean
  canGoNext: boolean
  activeTab: TabKey
  activeTabLabel: string
  activeSteps: StepVO[]
  visibleSteps: StepVO[]
  showPlanDetails: boolean
  hasSteps: boolean
  hasMoreSteps: boolean
  planSwitchLabel: string
  detectionTimeLabel: string
  planCardStyle: string
  accentColor: string
  softColor: string
  displayChips: DiaryChipView[]
  sourceImageUrls: string[]
  sourceImageUrl: string
  dailyAdviceItems: DailyAdviceItem[]
  skeletonSteps: number[]
  previewImages: string[]
  previewCurrent: number
  showImagePreview: boolean
  previewCaptions: string[]
  previewCaptionTexts: string[]
}

function hasText(value: unknown): value is string {
  return typeof value === 'string' && value.trim().length > 0
}

function pad2(value: number): string {
  return String(value).padStart(2, '0')
}

function parseDateTime(input: string | number | null | undefined): Date | null {
  if (input === null || input === undefined || input === '') return null
  if (typeof input === 'number') {
    const parsed = new Date(input)
    return Number.isNaN(parsed.getTime()) ? null : parsed
  }
  const normalized = input.includes('T') ? input : input.replace(' ', 'T')
  const parsed = new Date(normalized)
  if (!Number.isNaN(parsed.getTime())) return parsed
  if (/^\d+$/.test(input)) {
    const timestamp = new Date(Number(input))
    return Number.isNaN(timestamp.getTime()) ? null : timestamp
  }
  return null
}

function formatDateLabel(diaryDate: string): string {
  const matched = diaryDate.match(/^(\d{4})-(\d{2})-(\d{2})$/)
  if (!matched) return diaryDate
  return `${matched[1]}年${Number(matched[2])}月${Number(matched[3])}日`
}

function formatDetectionTime(value: string | number | null | undefined): string {
  const date = parseDateTime(value)
  if (!date) return ''
  return `检测于 ${date.getMonth() + 1}月${date.getDate()}日 ${pad2(date.getHours())}:${pad2(date.getMinutes())}`
}

function diaryCopyForContext(diary: SkinDiaryRespVO, context: RecordContext): SkinDiaryRespVO {
  if (context === 'today') return diary
  return {
    ...diary,
    stateLabel: diary.stateLabel.replace(/今日/g, '当日'),
    summary: diary.summary.replace(/今日/g, '当日'),
  }
}

function toRecord(
  diary: SkinDiaryRespVO | null | undefined,
  fallbackId?: string | number,
): HistoryListItem | null {
  const recordId = diary?.id ?? fallbackId
  if (!diary || recordId === undefined || recordId === null) return null
  return toHistoryListItem({
    id: recordId,
    contentId: diary.contentId,
    analyzedAt: diary.analyzedAt,
    state: diary.state,
    stateLabel: diary.stateLabel,
    summary: diary.summary,
    chips: diary.chips,
    morningSteps: diary.morningSteps,
    eveningSteps: diary.eveningSteps,
    sourceImageUrls: diary.sourceImageUrls,
  })
}

function sortSteps(steps: StepVO[]): StepVO[] {
  return [...steps].sort((left, right) => left.order - right.order)
}

function buildChipViews(chips: ChipVO[]): DiaryChipView[] {
  return chips.map((chip) => {
    const imageUrls = Array.isArray(chip.image_urls) ? chip.image_urls.filter(hasText) : []
    const careText = hasText(chip.suggestion)
      ? chip.suggestion
      : Array.isArray(chip.care_suggestions)
        ? chip.care_suggestions.filter(hasText).join('；')
        : ''
    return {
      label: chip.label,
      imageUrl: imageUrls[0] || '',
      imageUrls,
      analysis: hasText(chip.analysis) ? chip.analysis : '',
      careText,
    }
  })
}

function copyForContext(context: SkinDiaryHomeRecordContext, displayDate: string): {
  contextHint: string
  planSectionTitle: string
  chipsSectionTitle: string
} {
  if (context === 'today') {
    return {
      contextHint: '今天已有肌肤日记，为你整理当次护理建议',
      planSectionTitle: '今日方案',
      chipsSectionTitle: '本次具体问题',
    }
  }
  if (context === 'latest_fallback') {
    return {
      contextHint: `今天暂无肌肤日记，以下为${displayDate}的检测结果`,
      planSectionTitle: '当日方案',
      chipsSectionTitle: '当日具体问题',
    }
  }
  if (context === 'no_record') {
    return {
      contextHint: `${displayDate} 暂无肌肤日记`,
      planSectionTitle: '',
      chipsSectionTitle: '',
    }
  }
  return {
    contextHint: `查看 ${displayDate} 的检测结果`,
    planSectionTitle: '当日方案',
    chipsSectionTitle: '当日具体问题',
  }
}

Page({
  _openedFromProgressCapsule: false,
  _loadGeneration: 0,
  _currentRecord: null as HistoryListItem | null,
  _availableRecords: [] as HistoryListItem[],
  _calendarRequestGeneration: 0,
  _calendarSnapshot: null as SkinDiaryCalendarSnapshot | null,
  _calendarLoadPromise: null as Promise<SkinDiaryCalendarSnapshot | null> | null,
  _selectedDateKey: '',

  data: {
    diary: null,
    loading: false,
    error: '',
    statusBarHeight: 0,
    recordContext: 'today',
    contextHint: '正在整理你的肌肤日记',
    planSectionTitle: '今日方案',
    chipsSectionTitle: '本次具体问题',
    selectedDisplayDate: '',
    selectedMode: 'record',
    hasDateSelection: false,
    canGoPrevious: false,
    canGoNext: false,
    activeTab: 'morning',
    activeTabLabel: '晨间护理',
    activeSteps: [],
    visibleSteps: [],
    showPlanDetails: true,
    hasSteps: false,
    hasMoreSteps: false,
    planSwitchLabel: '',
    detectionTimeLabel: '',
    planCardStyle: STATE_CONFIG.concern.cardStyle,
    accentColor: STATE_CONFIG.concern.accentColor,
    softColor: STATE_CONFIG.concern.softColor,
    displayChips: [],
    sourceImageUrls: [],
    sourceImageUrl: '',
    // 临时前端占位：dailyAdvice 接口接入后，以按日记录返回的数据替换此列表。
    dailyAdviceItems: [
      {
        type: 'sleep',
        icon: '☾',
        title: '今晚尽量在23:30前休息',
        description: '近几次泛红波动与晚睡时间重合。',
      },
      {
        type: 'sun',
        icon: '☀',
        title: '明天外出记得补涂防晒',
        description: '预计紫外线较强，建议中午补涂一次。',
      },
    ],
    skeletonSteps: [0, 1, 2, 3],
    previewImages: [],
    previewCurrent: 0,
    showImagePreview: false,
    previewCaptions: [],
    previewCaptionTexts: [],
  } as PageData,

  onLoad() {
    const sys = wx.getSystemInfoSync()
    this.setData({ statusBarHeight: sys.statusBarHeight || 0, loading: true })
    void this._loadDiary()
  },

  onShow() {
    syncCustomTabBarForPage(this, 'skindiary')
    const pendingRecordId = takePendingSkinDiaryOpenRecordId()
    if (pendingRecordId) {
      void this._openRecordById(pendingRecordId)
      return
    }
    this._syncTodayPlanTab()
    const calendarSelection = takePendingSkinDiaryCalendarSelection()
    if (calendarSelection) {
      this._applyCalendarPageSelection(calendarSelection)
      return
    }
    const pendingProgressView = readPendingSkinDiaryProgressView()
    if (pendingProgressView && !this.data.loading) {
      this._openedFromProgressCapsule = true
      this.setData({ loading: true, error: '' })
      void this._loadDiary()
      return
    }
    if (!this.data.diary && !this.data.loading && !this.data.error) {
      this.setData({ loading: true })
      void this._loadDiary()
      return
    }
    void this._reloadIfLatestChanged()
  },

  async _reloadIfLatestChanged() {
    const current = this._currentRecord
    const context = this.data.recordContext
    if (!current || this.data.loading) return
    // 用户手动选中的历史日期不被新记录打断。
    if (context !== 'today' && context !== 'latest_fallback') return
    const generation = this._loadGeneration
    try {
      const response = await SkinDiaryApi.getLatest({ showLoading: false, showError: false })
      if (generation !== this._loadGeneration || this.data.loading) return
      if (response.code !== 0 || !response.data) return
      const latest = toRecord(response.data)
      if (!latest) return
      const sameRecord = String(latest.historyRecordId) === String(current.historyRecordId)
        || (hasText(latest.contentId) && latest.contentId === current.contentId)
      if (sameRecord) return
      this.setData({ loading: true, error: '' })
      void this._loadDiary()
    } catch (error) {
      console.warn('[skin-diary] 检查最新日记失败', error)
    }
  },

  _syncTodayPlanTab() {
    const diary = this.data.diary
    if (this.data.recordContext !== 'today' || !diary) return

    const morningSteps = Array.isArray(diary.morningSteps) ? sortSteps(diary.morningSteps) : []
    const eveningSteps = Array.isArray(diary.eveningSteps) ? sortSteps(diary.eveningSteps) : []
    const activeTab = chooseSkinDiaryPlanTab(morningSteps, eveningSteps)
    if (activeTab === this.data.activeTab) return

    const activeSteps = activeTab === 'morning' ? morningSteps : eveningSteps
    const hasPlanSteps = morningSteps.length > 0 || eveningSteps.length > 0
    this.setData({
      activeTab,
      activeTabLabel: activeTab === 'morning' ? '晨间护理' : '晚间护理',
      activeSteps,
      visibleSteps: activeSteps.slice(0, 5),
      hasMoreSteps: activeSteps.length > 5,
      planSwitchLabel: hasPlanSteps
        ? activeTab === 'morning' ? '查看晨间方案' : '查看晚间方案'
        : '',
    })
  },

  async _openRecordById(historyRecordId: string) {
    const generation = ++this._loadGeneration
    this._currentRecord = null
    this._selectedDateKey = ''
    this.setData({ loading: true, error: '', diary: null })
    try {
      const response = await SkinDiaryApi.getDetail(historyRecordId, {
        showLoading: false,
        showError: false,
      })
      if (generation !== this._loadGeneration) return
      if (response.code !== 0 || !response.data) {
        throw new Error('skin diary open record failed')
      }
      const record = toRecord(response.data, historyRecordId)
      if (!record) throw new Error('skin diary open record is invalid')
      const context: RecordContext = record.diaryDate === localDiaryDateKey() ? 'today' : 'history'
      this._applyDiary(response.data, record, context, [record], record.diaryDate)
    } catch (error) {
      if (generation !== this._loadGeneration) return
      console.error('[skin-diary] 打开指定记录失败', error)
      this.setData({ loading: false, error: '加载失败，请重试', diary: null })
    }
  },

  onUnload() {
    this._loadGeneration += 1
    this._calendarRequestGeneration += 1
    this._calendarSnapshot = null
    this._calendarLoadPromise = null
    this._currentRecord = null
    this._availableRecords = []
    this._selectedDateKey = ''
  },

  _confirmPendingProgressView(diary: SkinDiaryRespVO | null) {
    if (!diary) return
    const pendingProgressView = readPendingSkinDiaryProgressView()
    if (!pendingProgressView) return
    this._openedFromProgressCapsule = true
    const diaryId = diary.id === undefined || diary.id === null ? '' : String(diary.id)
    if (pendingProgressView.resultId && pendingProgressView.resultId !== diaryId) return
    markCompletedProgressViewed(pendingProgressView.viewKeys)
    clearPendingSkinDiaryProgressView()
  },

  async _loadDiary() {
    const generation = ++this._loadGeneration
    this._currentRecord = null
    this._availableRecords = []
    this._calendarRequestGeneration += 1
    this._calendarSnapshot = null
    this._calendarLoadPromise = null
    this._selectedDateKey = ''
    this.setData({
      selectedMode: 'record',
      hasDateSelection: false,
    })

    try {
      const [latestResponse, historyResponse] = await Promise.all([
        SkinDiaryApi.getLatest({ showLoading: false, showError: false }),
        SkinDiaryApi.listHistory({ pageNo: 1, pageSize: 100 }, { showLoading: false, showError: false }),
      ])
      if (generation !== this._loadGeneration) return
      if (latestResponse.code !== 0 || historyResponse.code !== 0) {
        throw new Error('skin diary initial request failed')
      }

      const latestDiary = latestResponse.data ?? null
      const latestRecord = toRecord(latestDiary)
      const historyRecords = (historyResponse.data?.list || [])
        .map((item) => toHistoryListItem(item))
        .filter((item): item is HistoryListItem => Boolean(item))
      const allRecords = mergeSkinDiaryRecords(latestRecord, historyRecords)
      const todayDate = localDiaryDateKey()
      const selection = pickInitialSkinDiaryRecord(allRecords, todayDate)

      let availableRecords = collapseSkinDiaryRecordsByDate(allRecords)
      if (selection) {
        const sameDayIndex = availableRecords.findIndex((record) => record.diaryDate === selection.record.diaryDate)
        if (sameDayIndex >= 0 && String(availableRecords[sameDayIndex].historyRecordId) !== String(selection.record.historyRecordId)) {
          availableRecords = availableRecords.map((record, index) => index === sameDayIndex ? selection.record : record)
        }
      }

      if (!selection) {
        this.setData({
          loading: false,
          error: '',
          diary: null,
          selectedMode: 'record',
          hasDateSelection: false,
        })
        return
      }

      this._availableRecords = availableRecords
      const selectedDate = selection.selectedDate
      if (latestDiary && latestRecord && String(latestRecord.historyRecordId) === String(selection.record.historyRecordId)) {
        this._applyDiary(latestDiary, selection.record, selection.context, availableRecords, selectedDate)
        return
      }
      await this._fetchRecordForDisplay(
        selection.record,
        selection.context,
        availableRecords,
        generation,
        selectedDate,
      )
    } catch (error) {
      if (generation !== this._loadGeneration) return
      console.error('[skin-diary] 加载失败', error)
      this.setData({ loading: false, error: '加载失败，请重试', diary: null })
    }
  },

  _buildDateNavigationState(selectedDate: string) {
    const snapshot = this._calendarSnapshot
    if (snapshot) {
      return {
        canGoPrevious: Boolean(findAdjacentSkinDiaryRecord(snapshot.records, selectedDate, 'previous')),
        canGoNext: Boolean(findAdjacentSkinDiaryRecord(snapshot.records, selectedDate, 'next')),
      }
    }
    return {
      // 完整历史尚未加载时，上一天先保持可点；后一天只在当前列表里已有更近记录时点亮。
      canGoPrevious: Boolean(selectedDate),
      canGoNext: Boolean(findAdjacentSkinDiaryRecord(this._availableRecords, selectedDate, 'next')),
    }
  },

  async _fetchRecordForDisplay(
    selectedRecord: HistoryListItem,
    context: RecordContext,
    availableRecords: HistoryListItem[],
    requestGeneration?: number,
    selectedDate = selectedRecord.diaryDate,
  ) {
    const generation = requestGeneration ?? ++this._loadGeneration
    this._currentRecord = null
    this._selectedDateKey = selectedDate
    const resolvedContext = resolveSkinDiaryDisplayRecordContext(
      context,
      selectedRecord.diaryDate,
      selectedDate,
    )
    const copy = copyForContext(resolvedContext, formatDateLabel(selectedRecord.diaryDate))
    this.setData({
      loading: true,
      error: '',
      diary: null,
      recordContext: resolvedContext,
      selectedMode: 'record',
      hasDateSelection: true,
      selectedDisplayDate: formatDateLabel(selectedDate),
      contextHint: copy.contextHint,
      planSectionTitle: copy.planSectionTitle,
      chipsSectionTitle: copy.chipsSectionTitle,
      displayChips: [],
      sourceImageUrls: [],
      sourceImageUrl: '',
      activeSteps: [],
      visibleSteps: [],
      previewImages: [],
      previewCurrent: 0,
      showImagePreview: false,
      previewCaptions: [],
      previewCaptionTexts: [],
      ...this._buildDateNavigationState(selectedDate),
    })
    try {
      const response = await SkinDiaryApi.getDetail(selectedRecord.historyRecordId, {
        showLoading: false,
        showError: false,
      })
      if (generation !== this._loadGeneration) return
      if (response.code !== 0 || !response.data) {
        throw new Error('skin diary detail request failed')
      }
      const detailRecord = toRecord(response.data, selectedRecord.historyRecordId) || selectedRecord
      const nextAvailableRecords = collapseSkinDiaryRecordsByDate(
        availableRecords.map((record) => (
          String(record.historyRecordId) === String(selectedRecord.historyRecordId) ? detailRecord : record
        )),
      )
      this._availableRecords = nextAvailableRecords
      this._applyDiary(response.data, detailRecord, resolvedContext, nextAvailableRecords, selectedDate)
    } catch (error) {
      if (generation !== this._loadGeneration) return
      console.error('[skin-diary] 加载指定记录失败', error)
      this.setData({ loading: false, error: '加载失败，请重试', diary: null })
    }
  },

  _applyDiary(
    diary: SkinDiaryRespVO,
    record: HistoryListItem,
    context: RecordContext,
    availableRecords: HistoryListItem[],
    selectedDate = record.diaryDate,
  ) {
    const resolvedContext = resolveSkinDiaryDisplayRecordContext(
      context,
      record.diaryDate,
      selectedDate,
    )
    const stateConfig = STATE_CONFIG[diary.state] || STATE_CONFIG.concern
    const morningSteps = Array.isArray(diary.morningSteps) ? sortSteps(diary.morningSteps) : []
    const eveningSteps = Array.isArray(diary.eveningSteps) ? sortSteps(diary.eveningSteps) : []
    const activeTab = chooseSkinDiaryPlanTab(morningSteps, eveningSteps)
    const activeSteps = activeTab === 'morning' ? morningSteps : eveningSteps
    const sourceDisplayDate = formatDateLabel(record.diaryDate)
    const selectedDisplayDate = formatDateLabel(selectedDate)
    const copy = copyForContext(resolvedContext, sourceDisplayDate)
    const hasPlanSteps = morningSteps.length > 0 || eveningSteps.length > 0
    // 只有今天实际生成的方案才可执行；历史记录只用于回顾检测结果。
    const planSwitchLabel = resolvedContext === 'today' && hasPlanSteps
      ? activeTab === 'evening' ? '查看晚间方案' : '查看晨间方案'
      : ''
    const sourceImageUrls = Array.isArray(diary.sourceImageUrls)
      ? diary.sourceImageUrls.filter(hasText)
      : []

    this._currentRecord = record
    this._availableRecords = availableRecords
    this._selectedDateKey = selectedDate
    this.setData({
      diary: diaryCopyForContext(diary, resolvedContext),
      loading: false,
      error: '',
      recordContext: resolvedContext,
      selectedMode: 'record',
      hasDateSelection: true,
      contextHint: copy.contextHint,
      planSectionTitle: copy.planSectionTitle,
      chipsSectionTitle: copy.chipsSectionTitle,
      selectedDisplayDate,
      activeTab,
      activeTabLabel: activeTab === 'morning' ? '晨间护理' : '晚间护理',
      activeSteps,
      visibleSteps: activeSteps.slice(0, 5),
      showPlanDetails: resolvedContext === 'today',
      hasSteps: hasPlanSteps,
      hasMoreSteps: activeSteps.length > 5,
      planSwitchLabel,
      detectionTimeLabel: formatDetectionTime(diary.analyzedAt),
      planCardStyle: stateConfig.cardStyle,
      accentColor: stateConfig.accentColor,
      softColor: stateConfig.softColor,
      displayChips: buildChipViews(Array.isArray(diary.chips) ? diary.chips : []),
      sourceImageUrls,
      sourceImageUrl: sourceImageUrls[0] || '',
      ...this._buildDateNavigationState(selectedDate),
    })
    trackPageContentReady(this, 'skin_diary_home.content_ready')
    this._confirmPendingProgressView(diary)
  },

  onRetry() {
    if (this.data.loading) return
    this.setData({ loading: true, error: '' })
    void this._loadDiary()
  },

  onDatePickerToggle() {
    if (this.data.loading || !this.data.hasDateSelection) return
    const selectedDate = this._selectedDateKey || localDiaryDateKey()
    wx.navigateTo({
      url: `/pages/skin-diary/calendar/index?selectedDate=${encodeURIComponent(selectedDate)}`,
      fail: (error) => {
        console.error('[skin-diary] 打开日期选择页失败', error)
        wx.showToast({ title: '暂时无法打开日历', icon: 'none' })
      },
    })
  },

  async _loadCalendarSnapshot(): Promise<SkinDiaryCalendarSnapshot | null> {
    if (this._calendarSnapshot) return this._calendarSnapshot
    if (this._calendarLoadPromise) return this._calendarLoadPromise

    const generation = ++this._calendarRequestGeneration
    const request = (async (): Promise<SkinDiaryCalendarSnapshot | null> => {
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
          if (generation !== this._calendarRequestGeneration) return null
          const result = response.data
          if (response.code !== 0 || !result || !Array.isArray(result.list)) {
            throw new Error('skin diary calendar request failed')
          }
          const pageProgress = advanceSkinDiaryCalendarHistoryProgress(
            expectedTotal,
            receivedCount,
            result.list.length,
            result.total,
          )
          if (!pageProgress) throw new Error('skin diary calendar total changed or invalid')
          expectedTotal = pageProgress.expectedTotal

          for (const item of result.list) {
            const record = toHistoryListItem(item)
            if (!record) throw new Error('skin diary calendar contains invalid record')
            records.push(record)
          }
          receivedCount = pageProgress.receivedCount
          if (receivedCount === expectedTotal) break
          if (result.list.length === 0) {
            throw new Error('skin diary calendar page ended early')
          }
          pageNo += 1
        }

        const snapshot = buildCompleteSkinDiaryCalendarSnapshot(records, expectedTotal ?? 0)
        if (!snapshot) throw new Error('skin diary calendar snapshot is incomplete')
        if (generation !== this._calendarRequestGeneration) return null
        if (
          this._currentRecord
          && !snapshot.records.some(
            (record) => String(record.historyRecordId) === String(this._currentRecord?.historyRecordId),
          )
        ) {
          throw new Error('skin diary calendar is missing the current record')
        }

        this._calendarSnapshot = snapshot
        this._availableRecords = snapshot.records
        this.setData(this._buildDateNavigationState(this._selectedDateKey))
        return snapshot
      } catch (error) {
        if (generation !== this._calendarRequestGeneration) return null
        console.error('[skin-diary] 日历历史加载失败', error)
        this._calendarSnapshot = null
        return null
      }
    })()

    this._calendarLoadPromise = request
    try {
      return await request
    } finally {
      if (this._calendarLoadPromise === request) this._calendarLoadPromise = null
    }
  },

  _applyNoRecord(diaryDate: string) {
    const snapshot = this._calendarSnapshot
    if (!snapshot) return
    const firstAvailableDate = snapshot.firstAvailableMonth
      ? `${snapshot.firstAvailableMonth}-01`
      : ''
    if (
      (firstAvailableDate && compareDiaryDates(diaryDate, firstAvailableDate) < 0)
      || compareDiaryDates(diaryDate, localDiaryDateKey()) > 0
    ) {
      return
    }

    this._loadGeneration += 1
    this._currentRecord = null
    this._selectedDateKey = diaryDate
    const displayDate = formatDateLabel(diaryDate)
    const latestDate = snapshot.latestRecord ? formatDateLabel(snapshot.latestRecord.diaryDate) : ''
    const copy = copyForContext('no_record', displayDate)
    this.setData({
      diary: null,
      loading: false,
      error: '',
      recordContext: 'no_record',
      selectedMode: 'no_record',
      hasDateSelection: true,
      contextHint: copy.contextHint,
      planSectionTitle: copy.planSectionTitle,
      chipsSectionTitle: copy.chipsSectionTitle,
      selectedDisplayDate: displayDate,
      activeSteps: [],
      visibleSteps: [],
      hasSteps: false,
      hasMoreSteps: false,
      planSwitchLabel: '',
      detectionTimeLabel: '',
      displayChips: [],
      sourceImageUrls: [],
      sourceImageUrl: '',
      previewImages: [],
      previewCurrent: 0,
      showImagePreview: false,
      previewCaptions: [],
      previewCaptionTexts: [],
      ...this._buildDateNavigationState(diaryDate),
    })
    if (latestDate) {
      this.setData({ contextHint: `${displayDate} 暂无肌肤日记，最近一次检测为 ${latestDate}` })
    }
  },

  _selectCalendarDate(diaryDate: string) {
    const snapshot = this._calendarSnapshot
    if (!snapshot || !diaryDate || compareDiaryDates(diaryDate, localDiaryDateKey()) > 0) return
    const selectedRecord = snapshot.recordsByDate[diaryDate]
    if (selectedRecord) {
      if (
        this.data.selectedMode === 'record'
        && this._selectedDateKey === diaryDate
        && String(selectedRecord.historyRecordId) === String(this._currentRecord?.historyRecordId)
      ) {
        return
      }
      void this._fetchRecordForDisplay(selectedRecord, 'history', snapshot.records, undefined, diaryDate)
      return
    }
    this._applyNoRecord(diaryDate)
  },

  _applyCalendarPageSelection(selection: SkinDiaryCalendarSelection) {
    const snapshot = buildCompleteSkinDiaryCalendarSnapshot(
      selection.records,
      selection.records.length,
    )
    if (!snapshot) {
      wx.showToast({ title: '日期记录发生变化，请重试', icon: 'none' })
      return
    }
    this._calendarSnapshot = snapshot
    this._availableRecords = snapshot.records
    const selectedRecord = snapshot.recordsByDate[selection.diaryDate]
    if (selectedRecord) {
      void this._fetchRecordForDisplay(selectedRecord, 'history', snapshot.records, undefined, selection.diaryDate)
      return
    }
    this._applyNoRecord(selection.diaryDate)
  },

  async onDateNavigate(e: WechatMiniprogram.TouchEvent) {
    if (this.data.loading || !this._selectedDateKey) return
    const direction = (e.currentTarget.dataset as { direction?: 'previous' | 'next' }).direction
    if (direction !== 'previous' && direction !== 'next') return
    if (direction === 'previous' && !this.data.canGoPrevious) return
    if (direction === 'next' && !this.data.canGoNext) return
    const snapshot = await this._loadCalendarSnapshot()
    if (!snapshot || !snapshot.firstAvailableMonth) {
      wx.showToast({ title: '暂时无法读取历史记录', icon: 'none' })
      return
    }
    const adjacentRecord = findAdjacentSkinDiaryRecord(
      snapshot.records,
      this._selectedDateKey,
      direction,
    )
    if (!adjacentRecord) {
      this.setData(this._buildDateNavigationState(this._selectedDateKey))
      return
    }
    this._selectCalendarDate(adjacentRecord.diaryDate)
  },

  onViewLatestRecord() {
    const snapshot = this._calendarSnapshot
    const latestRecord = snapshot?.latestRecord || this._availableRecords[0]
    if (!latestRecord) return
    void this._fetchRecordForDisplay(
      latestRecord,
      'latest_fallback',
      snapshot?.records || this._availableRecords,
    )
  },

  onPlanCardTap() {
    if (this.data.recordContext !== 'today') return
    const record = this._currentRecord || toRecord(this.data.diary)
    if (!record) return

    setPendingSkinDiaryHistoryRecord(record)
    wx.navigateTo({
      url: `/pages/skin-diary/detail/index?historyRecordId=${encodeURIComponent(String(record.historyRecordId))}`,
      fail: (error) => {
        console.error('[skin-diary] 打开肌肤日记详情失败', error)
        wx.showToast({ title: '暂时无法打开检测详情', icon: 'none' })
      },
    })
  },

  onPlanSwitch() {
    if (!this.data.planSwitchLabel) return
    this._openCurrentSkinDiaryTask()
  },

  _openCurrentSkinDiaryTask() {
    const record = this._currentRecord || toRecord(this.data.diary)
    if (!record) return
    setPendingSkinDiaryHistoryRecord(record)
    wx.navigateTo({
      url: `/pages/skin-diary/task/index?historyRecordId=${encodeURIComponent(String(record.historyRecordId))}&tab=${encodeURIComponent(this.data.activeTab)}`,
      fail: (error) => {
        console.error('[skin-diary] 打开护理任务失败', error)
        wx.showToast({ title: '暂时无法打开护理任务', icon: 'none' })
      },
    })
  },

  onStepTap() {
    this._openCurrentSkinDiaryTask()
  },

  onImageTap(e: WechatMiniprogram.TouchEvent) {
    const dataset = e.currentTarget.dataset as { images?: string[]; index?: number; label?: string }
    if (!Array.isArray(dataset.images) || dataset.images.length === 0) return
    const label = dataset.label || ''
    this.setData({
      previewImages: dataset.images,
      previewCurrent: Number(dataset.index) || 0,
      previewCaptions: dataset.images.map(() => label),
      previewCaptionTexts: dataset.images.map(() => label),
      showImagePreview: true,
    })
  },

  onIssueImageError(e: WechatMiniprogram.CustomEvent) {
    const dataset = e.currentTarget.dataset as { chipIndex?: number | string }
    const chipIndex = Number(dataset.chipIndex)
    if (!Number.isInteger(chipIndex) || chipIndex < 0) return
    const chip = this.data.displayChips[chipIndex]
    if (!chip) return

    const remainingUrls = chip.imageUrls.filter((url) => url !== chip.imageUrl)
    this.setData({
      [`displayChips[${chipIndex}].imageUrl`]: remainingUrls[0] || '',
      [`displayChips[${chipIndex}].imageUrls`]: remainingUrls,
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

  _returnToGenieChatAfterProgress() {
    wx.switchTab({
      url: '/pages/chat-detail/index',
      fail: () => {
        wx.reLaunch({
          url: '/pages/chat-detail/index',
        })
      },
    })
  },

  _returnToPreviousTab(returnRoute: string) {
    wx.switchTab({
      url: returnRoute,
      fail: () => {
        if (returnRoute !== DEFAULT_SKIN_DIARY_RETURN_TAB_ROUTE) {
          wx.switchTab({ url: DEFAULT_SKIN_DIARY_RETURN_TAB_ROUTE })
        }
      },
    })
  },

  onBack() {
    const pendingProgressView = readPendingSkinDiaryProgressView()
    if (this._openedFromProgressCapsule || pendingProgressView) {
      if (pendingProgressView) markCompletedProgressViewed(pendingProgressView.viewKeys)
      clearPendingSkinDiaryProgressView()
      this._openedFromProgressCapsule = false
      this._returnToGenieChatAfterProgress()
      return
    }
    const returnRoute = consumeSkinDiaryReturnTabRoute()
    if (getCurrentPages().length > 1) {
      wx.navigateBack({ fail: () => this._returnToPreviousTab(returnRoute) })
      return
    }
    this._returnToPreviousTab(returnRoute)
  },
})
