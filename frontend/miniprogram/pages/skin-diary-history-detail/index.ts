import SkinDiaryApi, {
  extractZoneLabel,
  toHistoryListItem,
  type ChipVO,
  type HistoryListItem,
  type StepVO,
} from '../../api/skin-diary'
import {
  SKIN_DIARY_ICON_CONCERN,
  SKIN_DIARY_ICON_FLUCTUATING,
  SKIN_DIARY_ICON_STABLE,
  SKIN_DIARY_CHAR_IMPROVING,
  SKIN_DIARY_CHAR_EXCELLENT,
  SKIN_DIARY_SPRITE_ELF,
} from '../../constants/ui-assets'
import {
  takePendingSkinDiaryHistoryRecord,
} from '../../utils/skin-diary-history-selection'

const STATE_CONFIG = {
  concern: {
    pillBg: '#f5d9d5',
    cardBg: '#fff6f4',
    innerCardBg: 'linear-gradient(177.97deg, rgb(255,214,214) 22.7%, rgb(255,237,237) 50.6%, #fff 70%)',
    pageBg: '#fff0f0',
    stateIconUrl: SKIN_DIARY_ICON_CONCERN,
    characterImageUrl: '',
  },
  fluctuating: {
    pillBg: '#ffecc0',
    cardBg: '#fffbf0',
    innerCardBg: 'linear-gradient(178deg, rgb(255,236,192) 11.9%, #fff 71.3%)',
    pageBg: '#fffbf0',
    stateIconUrl: SKIN_DIARY_ICON_FLUCTUATING,
    characterImageUrl: '',
  },
  stable: {
    pillBg: '#d2f3e5',
    cardBg: '#edfff5',
    innerCardBg: 'linear-gradient(178deg, rgb(211,243,229) 11.9%, #fff 71.3%)',
    pageBg: '#f0fff4',
    stateIconUrl: SKIN_DIARY_ICON_STABLE,
    characterImageUrl: '',
  },
  improving: {
    pillBg: 'linear-gradient(135deg, #e8d5f5, #d5c0f0)',
    cardBg: 'rgba(246,244,255,0.86)',
    innerCardBg: 'linear-gradient(178deg, rgba(230,220,255,0.8) 11.9%, rgba(246,244,255,0.5) 71.3%)',
    pageBg: 'rgba(246,244,255,0.86)',
    stateIconUrl: '',
    characterImageUrl: SKIN_DIARY_CHAR_IMPROVING,
  },
  excellent: {
    pillBg: '#ddd0f5',
    cardBg: '#eee6f9',
    innerCardBg: 'linear-gradient(178deg, rgb(221,208,245) 11.9%, #fff 71.3%)',
    pageBg: '#eee6f9',
    stateIconUrl: '',
    characterImageUrl: SKIN_DIARY_CHAR_EXCELLENT,
  },
} as const

type StateKey = keyof typeof STATE_CONFIG
type TabKey = 'morning' | 'evening'
type ViewState = 'loading' | 'success' | 'missing-params' | 'missing-record' | 'invalid-record'

interface FocusChipView {
  label: string
  isNew: boolean
  severity: string
}

interface PageData {
  viewState: ViewState
  statusBarHeight: number
  headerOffset: number
  historyRecordId: string
  record: HistoryListItem | null
  stateTitle: string
  stateDesc: string
  previewImages: string[]
  previewCurrent: number
  previewCaptions: string[]
  previewCaptionTexts: string[]
  showImagePreview: boolean
  cardBg: string
  innerCardBg: string
  pillBg: string
  pageBg: string
  stateIconUrl: string
  characterImageUrl: string
  spriteElfUrl: string
  thumbUrl: string
  thumbImages: string[]
  thumbZoneLabels: string[]
  thumbCaptionTexts: string[]
  thumbBadgeCount: number
  displayChips: FocusChipView[]
  timestampLabel: string
  activeTab: TabKey
  activeSteps: StepVO[]
  hasSteps: boolean
}

function hasText(value: unknown): value is string {
  return typeof value === 'string' && value.trim().length > 0
}

function pad2(value: number): string {
  return String(value).padStart(2, '0')
}

function parseDateTime(input: string): Date | null {
  if (!hasText(input)) return null
  const normalized = input.includes('T') ? input : input.replace(' ', 'T')
  const parsed = new Date(normalized)
  return Number.isNaN(parsed.getTime()) ? null : parsed
}

function isValidChip(chip: ChipVO): boolean {
  if (!chip || !hasText(chip.label) || typeof chip.isNew !== 'boolean') {
    return false
  }
  if (chip.image_urls !== undefined && !Array.isArray(chip.image_urls)) {
    return false
  }
  if (chip.image_urls?.some((image) => !hasText(image))) {
    return false
  }
  if (chip.analysis !== undefined && typeof chip.analysis !== 'string') {
    return false
  }
  if (chip.suggestion !== undefined && typeof chip.suggestion !== 'string') {
    return false
  }
  return true
}

function isValidStep(step: StepVO): boolean {
  if (!step || typeof step.order !== 'number') {
    return false
  }
  if (!hasText(step.title) || !hasText(step.usage) || !hasText(step.effect)) {
    return false
  }
  if (step.focus_area !== undefined && typeof step.focus_area !== 'string') {
    return false
  }
  return true
}

function isValidHistoryRecord(
  record: HistoryListItem | null | undefined,
  historyRecordId: string,
): record is HistoryListItem {
  if (!record) return false
  if (!historyRecordId || String(record.historyRecordId) !== String(historyRecordId)) {
    return false
  }
  if (!hasText(record.diaryDate) || !hasText(record.generatedAt) || !hasText(record.generatedTimeLabel)) {
    return false
  }
  if (!hasText(record.stateLabel) || !hasText(record.summary)) {
    return false
  }
  if (!(record.skinStatus in STATE_CONFIG)) {
    return false
  }
  if (!Array.isArray(record.chips) || !record.chips.every(isValidChip)) {
    return false
  }
  if (!Array.isArray(record.morningSteps) || !record.morningSteps.every(isValidStep)) {
    return false
  }
  if (!Array.isArray(record.eveningSteps) || !record.eveningSteps.every(isValidStep)) {
    return false
  }
  return true
}

function buildTimestampLabel(record: HistoryListItem): string {
  const parsed = parseDateTime(record.generatedAt)
  if (!parsed) {
    return `${record.diaryDate} ${record.generatedTimeLabel}`
  }
  return `${parsed.getFullYear()}.${parsed.getMonth() + 1}.${parsed.getDate()} ${pad2(parsed.getHours())}:${pad2(parsed.getMinutes())}`
}

function buildThumbData(record: HistoryListItem): {
  images: string[]
  zoneLabels: string[]
  captionTexts: string[]
} {
  const zoneMap = new Map<string, { url: string; labels: string[] }>()

  for (const chip of record.chips) {
    if (!Array.isArray(chip.image_urls)) continue
    for (const url of chip.image_urls) {
      if (!hasText(url)) continue
      const zone = extractZoneLabel(url)
      if (!zone) continue

      const existing = zoneMap.get(zone)
      if (existing) {
        if (!existing.labels.includes(chip.label)) {
          existing.labels.push(chip.label)
        }
      } else {
        zoneMap.set(zone, { url, labels: [chip.label] })
      }
    }
  }

  const images: string[] = []
  const zoneLabels: string[] = []
  const captionTexts: string[] = []

  for (const [zone, item] of zoneMap) {
    images.push(item.url)
    zoneLabels.push(zone)
    captionTexts.push(item.labels.join('、'))
  }

  return { images, zoneLabels, captionTexts }
}

function buildDisplayChips(record: HistoryListItem): FocusChipView[] {
  return record.chips
    .map((chip) => ({
      label: chip.label,
      isNew: chip.isNew,
      severity: chip.severity || '',
    }))
    .sort((left, right) => Number(right.isNew) - Number(left.isNew))
}

function resolveActiveTab(record: HistoryListItem, preferred?: TabKey): TabKey {
  const hasMorning = record.morningSteps.length > 0
  const hasEvening = record.eveningSteps.length > 0
  if (preferred === 'morning' && hasMorning) return 'morning'
  if (preferred === 'evening' && hasEvening) return 'evening'
  if (hasMorning) return 'morning'
  if (hasEvening) return 'evening'
  return 'morning'
}

Page({
  _missingRecordTimer: 0 as number,

  data: {
    viewState: 'loading',
    statusBarHeight: 0,
    headerOffset: 0,
    historyRecordId: '',
    record: null,
    stateTitle: '',
    stateDesc: '',
    previewImages: [],
    previewCurrent: 0,
    previewCaptions: [],
    previewCaptionTexts: [],
    showImagePreview: false,
    cardBg: STATE_CONFIG.concern.cardBg,
    innerCardBg: STATE_CONFIG.concern.innerCardBg,
    pillBg: STATE_CONFIG.concern.pillBg,
    pageBg: STATE_CONFIG.concern.pageBg,
    stateIconUrl: STATE_CONFIG.concern.stateIconUrl,
    characterImageUrl: '',
    spriteElfUrl: SKIN_DIARY_SPRITE_ELF,
    thumbUrl: '',
    thumbImages: [],
    thumbZoneLabels: [],
    thumbCaptionTexts: [],
    thumbBadgeCount: 0,
    displayChips: [],
    timestampLabel: '',
    activeTab: 'morning',
    activeSteps: [],
    hasSteps: false,
  } as PageData,

  onLoad(options) {
    const sys = wx.getSystemInfoSync()
    const statusBarHeight = sys.statusBarHeight
    const navBarHeight = Math.round((88 * sys.windowWidth) / 750)
    const historyRecordId = String(options?.historyRecordId ?? '')

    this.setData({
      statusBarHeight,
      headerOffset: statusBarHeight + navBarHeight,
      historyRecordId,
      viewState: 'loading',
    })

    const eventChannel = this.getOpenerEventChannel?.()
    eventChannel?.on?.('history-record:selected', ({ record }: { record?: HistoryListItem }) => {
      this._applyRecord(record ?? null)
    })

    const pendingRecord = takePendingSkinDiaryHistoryRecord(historyRecordId)
    if (pendingRecord) {
      this._applyRecord(pendingRecord)
      return
    }

    if (!historyRecordId) {
      this._setViewState('missing-params')
      return
    }

    void this._fetchRecord(historyRecordId)
  },

  onUnload() {
    this._clearMissingRecordTimer()
  },

  _clearMissingRecordTimer() {
    if (this._missingRecordTimer) {
      clearTimeout(this._missingRecordTimer)
      this._missingRecordTimer = 0
    }
  },

  _setViewState(nextState: Exclude<ViewState, 'success'>) {
    this._clearMissingRecordTimer()
    const messages = {
      loading: {
        title: '',
        desc: '',
      },
      'missing-params': {
        title: '缺少历史记录信息，请返回历史记录后重新进入。',
        desc: '',
      },
      'missing-record': {
        title: '未拿到这条历史日记的数据，请返回历史记录后重新进入。',
        desc: '',
      },
      'invalid-record': {
        title: '历史日记数据异常，请稍后重试。',
        desc: '',
      },
    } as const
    const message = messages[nextState]

    this.setData({
      viewState: nextState,
      record: null,
      stateTitle: message.title,
      stateDesc: message.desc,
      thumbUrl: '',
      thumbImages: [],
      thumbZoneLabels: [],
      thumbCaptionTexts: [],
      thumbBadgeCount: 0,
      displayChips: [],
      timestampLabel: '',
      activeSteps: [],
      hasSteps: false,
      showImagePreview: false,
      previewImages: [],
      previewCurrent: 0,
      previewCaptions: [],
      previewCaptionTexts: [],
    })
  },

  async _fetchRecord(historyRecordId: string) {
    try {
      const res = await SkinDiaryApi.getDetail(historyRecordId, {
        showLoading: false,
        showError: false,
      })
      if (res.code !== 0 || !res.data) {
        this._setViewState('missing-record')
        return
      }
      const record = toHistoryListItem({
        id: res.data.id || historyRecordId,
        analyzedAt: res.data.analyzedAt,
        state: res.data.state,
        stateLabel: res.data.stateLabel,
        summary: res.data.summary,
        chips: res.data.chips,
        morningSteps: res.data.morningSteps,
        eveningSteps: res.data.eveningSteps,
      })
      this._applyRecord(record)
    } catch (err) {
      console.error('[skin-diary-history-detail] fetch detail failed', err)
      this._setViewState('missing-record')
    }
  },

  _applyRecord(record: HistoryListItem | null) {
    const historyRecordId = this.data.historyRecordId
    if (!historyRecordId) {
      this._setViewState('missing-params')
      return
    }
    if (!record) {
      this._setViewState('missing-record')
      return
    }
    if (!isValidHistoryRecord(record, historyRecordId)) {
      this._setViewState('invalid-record')
      return
    }

    this._clearMissingRecordTimer()

    const stateKey = record.skinStatus as StateKey
    const config = STATE_CONFIG[stateKey]
    const activeTab = resolveActiveTab(record)
    const activeSteps = activeTab === 'morning' ? record.morningSteps : record.eveningSteps
    const thumbData = buildThumbData(record)
    const thumbImages = thumbData.images
    const thumbUrl = thumbImages[0] ?? ''
    const displayChips = buildDisplayChips(record)

    this.setData({
      viewState: 'success',
      record,
      stateTitle: '',
      stateDesc: '',
      cardBg: config.cardBg,
      innerCardBg: config.innerCardBg,
      pillBg: config.pillBg,
      pageBg: config.pageBg,
      stateIconUrl: config.stateIconUrl,
      characterImageUrl: config.characterImageUrl,
      thumbUrl,
      thumbImages,
      thumbZoneLabels: thumbData.zoneLabels,
      thumbCaptionTexts: thumbData.captionTexts,
      thumbBadgeCount: thumbImages.length > 1 ? thumbImages.length : 0,
      displayChips,
      timestampLabel: buildTimestampLabel(record),
      activeTab,
      activeSteps,
      hasSteps: record.morningSteps.length > 0 || record.eveningSteps.length > 0,
    })
  },

  onTabSwitch(e: WechatMiniprogram.CustomEvent<{ direction: 'left' | 'right' }>) {
    const record = this.data.record
    if (!record) return

    const nextDirection = e?.detail?.direction
    const preferredTab: TabKey =
      nextDirection === 'left' ? 'morning'
      : nextDirection === 'right' ? 'evening'
      : this.data.activeTab === 'morning' ? 'evening' : 'morning'

    const activeTab = resolveActiveTab(record, preferredTab)
    const activeSteps = activeTab === 'morning' ? record.morningSteps : record.eveningSteps
    this.setData({ activeTab, activeSteps })
  },

  onImageTap(e: WechatMiniprogram.TouchEvent) {
    const ds = e.currentTarget.dataset as {
      images: string[]
      index: number
      captions?: string[]
      captionTexts?: string[]
    }
    if (!Array.isArray(ds.images) || ds.images.length === 0) return
    this.setData({
      previewImages: ds.images,
      previewCurrent: Number(ds.index) || 0,
      previewCaptions: ds.captions ?? [],
      previewCaptionTexts: ds.captionTexts ?? [],
      showImagePreview: true,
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

  goBack() {
    wx.navigateBack({
      fail: () => {
        wx.redirectTo({ url: '/pages/report-history/index' })
      },
    })
  },
})
