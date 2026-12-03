import { SKIN_DIARY_SPRITE_ELF } from '../../constants/ui-assets'
import DeepReportApi, {
  type DeepReportProgressRespVO,
  type DeepReportProgressStepVO,
} from '../../api/deep-report'
import SkinDiaryApi, {
  type SkinDiaryProgressRespVO,
  type SkinDiaryProgressStepVO,
} from '../../api/skin-diary'
import {
  GENERATION_PROGRESS_DISPLAY_STAGE_CODE,
  GENERATION_PROGRESS_DISPLAY_SURFACE,
  getGenerationProgressDisplayStorageKey,
  readDeepReportDisplayProgress,
  saveDeepReportDisplayProgress,
} from '../../utils/generation-progress-display'
import {
  taskRealtimeManager,
  type TaskChangedEvent,
  type TaskSyncSignal,
} from '../../utils/task-realtime-manager'
import { externalTaskProgressCeiling, externalTaskProgressChaseStep, externalTaskProgressTarget } from '../../utils/external-task-progress'
import {
  localizeGenerationProgressMessage,
  localizeGenerationProgressStatus,
  localizeGenerationProgressTitle,
} from '../../utils/generation-progress-card'

type GenerationKind = 'deep-report' | 'skin-diary'
type GenerationStatus = 'progress' | 'done'
type StepState = 'done' | 'active' | 'pending'
type ThemeTone = 'deep' | 'diary'

interface GenerationStep {
  label: string
  state: StepState
  statusText: string
}

interface ProgressConfig {
  kind: GenerationKind
  theme: ThemeTone
  title: string
  progress: number
  statusLabel: string
  currentTitle: string
  eta: string
  tipLines: string[]
  steps: GenerationStep[]
  doneTitle: string
}

interface PageData extends ProgressConfig {
  statusBarHeight: number
  isDone: boolean
  isLoading: boolean
  doneImageSrc: string
  reportId: string
}

interface ProgressStageBounds {
  label: string
  min: number
  max: number
}

const DISPLAY_INITIAL_PROGRESS = 2
const DISPLAY_CHASE_INTERVAL_MS = 1000
const DISPLAY_CHASE_STEP = 3

const DEEP_PROGRESS_BOUNDS: Record<string, ProgressStageBounds> = {
  task_created: { label: '任务创建', min: 0, max: 5 },
  image_analysis: { label: '肌肤图片分析', min: 5, max: 25 },
  profile_merge: { label: '用户画像整合', min: 25, max: 45 },
  deep_content: { label: '深层内容生成', min: 45, max: 75 },
  care_plan: { label: '护理方案生成', min: 75, max: 90 },
  formatting: { label: '报告排版完成', min: 90, max: 94 },
}

const SKIN_PROGRESS_BOUNDS: Record<string, ProgressStageBounds> = {
  task_created: { label: '任务创建', min: 0, max: 5 },
  diary_analysis: { label: '当日状态分析', min: 5, max: 25 },
  focus_summary: { label: '关注点整理', min: 25, max: 45 },
  routine_generation: { label: '护肤路径生成', min: 45, max: 70 },
  content_finalize: { label: '日记内容整理', min: 70, max: 99 },
}

const DEEP_REPORT_STEPS: GenerationStep[] = [
  { label: '任务创建', state: 'done', statusText: '已完成' },
  { label: '肌肤图片分析', state: 'done', statusText: '已完成' },
  { label: '用户画像整合', state: 'done', statusText: '已完成' },
  { label: '深层内容生成', state: 'active', statusText: '进行中' },
  { label: '护理方案生成', state: 'pending', statusText: '' },
  { label: '报告排版完成', state: 'pending', statusText: '' },
]

const SKIN_DIARY_STEPS: GenerationStep[] = [
  { label: '任务创建', state: 'done', statusText: '已完成' },
  { label: '当日状态分析', state: 'done', statusText: '已完成' },
  { label: '关注点整理', state: 'active', statusText: '进行中' },
  { label: '护肤路径生成', state: 'pending', statusText: '' },
  { label: '日记内容整理', state: 'pending', statusText: '' },
]

const DEEP_REPORT_PROGRESS_TIP_LINES = ['报告生成大约需要18-20分钟，随时可以回来查看~']

const DEFAULT_PROGRESS_CONFIG: Record<GenerationKind, ProgressConfig> = {
  'deep-report': {
    kind: 'deep-report',
    theme: 'deep',
    title: '深度报告',
    progress: 0,
    statusLabel: '生成中',
    currentTitle: '加载中',
    eta: '',
    tipLines: DEEP_REPORT_PROGRESS_TIP_LINES,
    steps: DEEP_REPORT_STEPS.map((step) => ({ ...step, state: 'pending', statusText: '' })),
    doneTitle: '深度报告已生成完成',
  },
  'skin-diary': {
    kind: 'skin-diary',
    theme: 'diary',
    title: '今日肌肤日记',
    progress: 0,
    statusLabel: '生成中',
    currentTitle: '加载中',
    eta: '',
    tipLines: [
      '完成后可以随时回来查看',
      '今天的肌肤记录会继续帮你保留',
    ],
    steps: SKIN_DIARY_STEPS,
    doneTitle: '今日肌肤日记已生成完成',
  },
}

function normalizeKind(raw: string | undefined): GenerationKind {
  return raw === 'deep-report' ? 'deep-report' : 'skin-diary'
}

function normalizeStatus(raw: string | undefined): GenerationStatus {
  return raw === 'done' ? 'done' : 'progress'
}

function cloneSteps(steps: GenerationStep[]): GenerationStep[] {
  return steps.map((step) => ({ ...step }))
}

function markAllStepsDone(steps: GenerationStep[]): GenerationStep[] {
  return steps.map((step) => ({
    ...step,
    state: 'done',
    statusText: '已完成',
  }))
}

function normalizePercent(raw: unknown): number {
  const value = typeof raw === 'number' && Number.isFinite(raw) ? raw : 0
  return Math.max(0, Math.min(100, Math.round(value)))
}

function progressBoundsList(kind: GenerationKind): ProgressStageBounds[] {
  const source = kind === 'deep-report' ? DEEP_PROGRESS_BOUNDS : SKIN_PROGRESS_BOUNDS
  return Object.keys(source).map((key) => source[key])
}

function progressTargetForStage(kind: GenerationKind, stageCode: string | undefined, status: string | undefined): number {
  return externalTaskProgressTarget(kind, stageCode, status)
}

function stageIndexForDisplay(kind: GenerationKind, progress: number): number {
  const stages = progressBoundsList(kind)
  const value = normalizePercent(progress)
  for (let i = stages.length - 1; i >= 0; i -= 1) {
    if (value >= stages[i].min) return i
  }
  return 0
}

function stageForDisplay(kind: GenerationKind, progress: number): ProgressStageBounds {
  const stages = progressBoundsList(kind)
  return stages[stageIndexForDisplay(kind, progress)] || stages[0]
}

function stepsForDisplayProgress(
  kind: GenerationKind,
  steps: GenerationStep[],
  progress: number,
): GenerationStep[] {
  const currentIndex = stageIndexForDisplay(kind, progress)
  return cloneSteps(steps).map((step, index) => {
    if (index < currentIndex) {
      return { ...step, state: 'done', statusText: '已完成' }
    }
    if (index === currentIndex) {
      return { ...step, state: 'active', statusText: '进行中' }
    }
    return { ...step, state: 'pending', statusText: '' }
  })
}

function displayConfigForProgress(config: ProgressConfig, displayProgress: number): ProgressConfig {
  if (config.statusLabel === '生成失败') return config
  const progress = normalizePercent(displayProgress)
  const stage = stageForDisplay(config.kind, progress)
  return {
    ...config,
    progress,
    currentTitle: stage.label,
    steps: stepsForDisplayProgress(config.kind, config.steps, progress),
  }
}

function displayStartPercent(current: number, target: number): number {
  if (target >= 100) return 100
  const cap = Math.max(DISPLAY_INITIAL_PROGRESS, Math.min(normalizePercent(target), 99))
  const existing = normalizePercent(current)
  if (existing > 0) return Math.min(Math.max(existing, DISPLAY_INITIAL_PROGRESS), 99)
  return Math.min(DISPLAY_INITIAL_PROGRESS, cap)
}

function displayTargetPercent(target: number): number {
  return Math.max(DISPLAY_INITIAL_PROGRESS, Math.min(normalizePercent(target), 99))
}

function isTimeHintLine(line: string): boolean {
  return /(约\s*\d+\s*分钟|大约|预计|只需|几分钟|\d+\s*分钟)/.test(line)
}

function sanitizeTipLines(
  kind: GenerationKind,
  raw: string[] | undefined,
  fallback: string[],
): string[] {
  const source = raw && raw.length ? raw : fallback
  const sanitized = source
    .map((line) => String(line || '').trim())
    .filter((line) => line && !isTimeHintLine(line))
    .map((line) => localizeGenerationProgressMessage(kind, line, ''))
    .filter(Boolean)
  return sanitized.length ? sanitized : fallback
}

function normalizeSteps(raw: DeepReportProgressStepVO[] | undefined): GenerationStep[] {
  if (!raw || !raw.length) return cloneSteps(DEEP_REPORT_STEPS)
  return raw.map((step, index) => ({
    label: localizeGenerationProgressMessage(
      'deep-report',
      step.label,
      DEEP_REPORT_STEPS[index]?.label || '报告生成',
    ),
    state: step.state === 'done' || step.state === 'active' || step.state === 'pending'
      ? step.state
      : 'pending',
    statusText: localizeGenerationProgressStatus(step.statusText, ''),
  }))
}

function normalizeSkinSteps(raw: SkinDiaryProgressStepVO[] | undefined): GenerationStep[] {
  if (!raw || !raw.length) return cloneSteps(SKIN_DIARY_STEPS)
  return raw.map((step, index) => ({
    label: localizeGenerationProgressMessage(
      'skin-diary',
      step.label,
      SKIN_DIARY_STEPS[index]?.label || '日记生成',
    ),
    state: step.state === 'done' || step.state === 'active' || step.state === 'pending'
      ? step.state
      : 'pending',
    statusText: localizeGenerationProgressStatus(step.statusText, ''),
  }))
}

function configFromDeepProgress(progress: DeepReportProgressRespVO): ProgressConfig {
  const percent = progressTargetForStage('deep-report', progress.stageCode, progress.status)
  const isDone = progress.status === 'completed'
  const isFailed = progress.status === 'failed' || progress.status === 'cancelled'
  const steps = normalizeSteps(progress.steps)
  const fallbackStatus = isDone ? '已完成' : isFailed ? '生成失败' : '生成中'
  const fallbackCurrentTitle = isFailed
    ? '生成失败'
    : stageForDisplay('deep-report', percent).label
  return {
    kind: 'deep-report',
    theme: 'deep',
    title: localizeGenerationProgressTitle('deep-report', progress.title),
    progress: isDone ? 100 : percent,
    statusLabel: localizeGenerationProgressStatus(progress.statusLabel || progress.status, fallbackStatus),
    currentTitle: localizeGenerationProgressMessage(
      'deep-report',
      progress.currentTitle || progress.stageName,
      fallbackCurrentTitle,
    ),
    eta: '',
    tipLines: DEEP_REPORT_PROGRESS_TIP_LINES,
    steps: isDone ? markAllStepsDone(steps) : isFailed ? steps : stepsForDisplayProgress('deep-report', steps, percent),
    doneTitle: '深度报告已生成完成',
  }
}

function configFromSkinProgress(progress: SkinDiaryProgressRespVO): ProgressConfig {
  const percent = progressTargetForStage('skin-diary', progress.stageCode, progress.status)
  const isDone = progress.status === 'completed'
  const isFailed = progress.status === 'failed' || progress.status === 'cancelled'
  const steps = normalizeSkinSteps(progress.steps)
  const fallbackStatus = isDone ? '已完成' : isFailed ? '生成失败' : '生成中'
  const fallbackCurrentTitle = isFailed
    ? '生成失败'
    : stageForDisplay('skin-diary', percent).label
  return {
    kind: 'skin-diary',
    theme: 'diary',
    title: localizeGenerationProgressTitle('skin-diary', progress.title),
    progress: isDone ? 100 : Math.min(percent, 99),
    statusLabel: localizeGenerationProgressStatus(progress.statusLabel || progress.status, fallbackStatus),
    currentTitle: localizeGenerationProgressMessage(
      'skin-diary',
      progress.currentTitle || progress.stageName,
      fallbackCurrentTitle,
    ),
    eta: '',
    tipLines: sanitizeTipLines(
      'skin-diary',
      progress.tipLines,
      DEFAULT_PROGRESS_CONFIG['skin-diary'].tipLines,
    ),
    steps: isDone ? markAllStepsDone(steps) : isFailed ? steps : stepsForDisplayProgress('skin-diary', steps, percent),
    doneTitle: '今日肌肤日记已生成完成',
  }
}

Page({
  _displayProgressTimer: 0,
  _kind: 'skin-diary' as GenerationKind,
  _reportId: '',
  _displayTargetProgress: 0,
  _displayStorageKey: '',
  _unsubscribeTaskRealtime: null as (() => void) | null,
  _hasShownOnce: false,
  _isPageActive: false,

  data: {
    statusBarHeight: 0,
    isDone: false,
    isLoading: false,
    doneImageSrc: SKIN_DIARY_SPRITE_ELF,
    reportId: '',
    ...DEFAULT_PROGRESS_CONFIG['skin-diary'],
    steps: cloneSteps(DEFAULT_PROGRESS_CONFIG['skin-diary'].steps),
  } as PageData,

  onLoad(options: Record<string, string | undefined>) {
    const sys = wx.getSystemInfoSync()
    const kind = normalizeKind(options.kind)
    const status = normalizeStatus(options.status)
    this._isPageActive = true
    this._kind = kind
    this._reportId = String(options.reportId || '').trim()
    const config = DEFAULT_PROGRESS_CONFIG[kind]
    const isDone = status === 'done' || config.progress >= 100
    this.setData({
      statusBarHeight: sys.statusBarHeight || 0,
      isDone,
      isLoading: !isDone,
      ...config,
      steps: isDone ? markAllStepsDone(config.steps) : cloneSteps(config.steps),
      doneImageSrc: SKIN_DIARY_SPRITE_ELF,
      reportId: this._reportId,
    })
    this.bindTaskRealtime()
    void this.refreshProgressSnapshot()
  },

  onShow() {
    this._isPageActive = true
    if (!this._hasShownOnce) {
      this._hasShownOnce = true
      return
    }
    this.bindTaskRealtime()
    void this.refreshProgressSnapshot()
  },

  onHide() {
    this._isPageActive = false
    this.unbindTaskRealtime()
    this.stopDeepReportDisplayTicker()
  },

  onUnload() {
    this._isPageActive = false
    this.unbindTaskRealtime()
    this.stopDeepReportDisplayTicker()
  },

  refreshProgressSnapshot() {
    if (this.data.isDone) return Promise.resolve()
    return this._kind === 'deep-report'
      ? this.refreshDeepReportProgress()
      : this.refreshSkinDiaryProgress()
  },

  shouldHandleTaskChanged(event: TaskChangedEvent | undefined) {
    if (!event) return false
    if (this._reportId && event.taskId === this._reportId) return true
    const expectedDomain = this._kind === 'deep-report' ? 'deep_research' : 'skin_diary'
    return !event.serviceDomain || event.serviceDomain === expectedDomain
  },

  bindTaskRealtime() {
    if (!this._unsubscribeTaskRealtime) {
      this._unsubscribeTaskRealtime = taskRealtimeManager.onSyncRequired((signal: TaskSyncSignal) => {
        if (!this._isPageActive) return
        if (signal.reason === 'reconnected' || (
          signal.reason === 'task.changed' && this.shouldHandleTaskChanged(signal.event)
        )) {
          void this.refreshProgressSnapshot()
        }
      })
    }
    void taskRealtimeManager.connect().catch((err: unknown) => {
      console.warn('[generation-progress] connect task realtime failed', err)
    })
  },

  unbindTaskRealtime() {
    if (!this._unsubscribeTaskRealtime) return
    this._unsubscribeTaskRealtime()
    this._unsubscribeTaskRealtime = null
  },

  startDeepReportDisplayTicker() {
    if (this._displayProgressTimer) return
    this._displayProgressTimer = setInterval(() => {
      if (!this._isPageActive || this.data.isDone) {
        this.stopDeepReportDisplayTicker()
        return
      }
      const cap = this._displayTargetProgress || 99
      if (!this._displayStorageKey) {
        this.stopDeepReportDisplayTicker()
        return
      }
      const current = normalizePercent(this.data.progress)
      if (current >= cap) return
      const step = this._kind === 'skin-diary'
        ? externalTaskProgressChaseStep(current, cap)
        : DISPLAY_CHASE_STEP
      if (step <= 0) return
      const nextProgress = saveDeepReportDisplayProgress(
        this._displayStorageKey,
        Math.min(cap, current + step),
        cap,
      )
      const displayConfig = displayConfigForProgress(this.data, nextProgress)
      this.setData({
        progress: nextProgress,
        currentTitle: displayConfig.currentTitle,
        steps: displayConfig.steps,
      })
    }, DISPLAY_CHASE_INTERVAL_MS) as unknown as number
  },

  stopDeepReportDisplayTicker() {
    if (this._displayProgressTimer) {
      clearInterval(this._displayProgressTimer)
      this._displayProgressTimer = 0
    }
  },

  async refreshDeepReportProgress() {
    if (this._kind !== 'deep-report' || !this._isPageActive) return
    try {
      const res = await DeepReportApi.getProgress(this._reportId, { showLoading: false, showError: false })
      if (!this._isPageActive) return
      if (res.code !== 0 || !res.data) {
        this.stopDeepReportDisplayTicker()
        this._displayTargetProgress = 0
        this._displayStorageKey = ''
        this.setData({
          progress: 0,
          statusLabel: '暂无任务',
          currentTitle: '暂无生成任务',
          eta: '',
          steps: cloneSteps(DEEP_REPORT_STEPS).map((step) => ({
            ...step,
            state: 'pending',
            statusText: '',
          })),
          tipLines: ['当前没有正在生成的深度报告', '你可以回到魔镜精灵继续触发生成'],
          isDone: false,
          isLoading: false,
        })
        return
      }
      if (this._reportId && res.data.reportId && res.data.reportId !== this._reportId) {
        this.stopDeepReportDisplayTicker()
        this._displayTargetProgress = 0
        this._displayStorageKey = ''
        this.setData({
          progress: 0,
          statusLabel: '暂无任务',
          currentTitle: '暂无生成任务',
          eta: '',
          steps: cloneSteps(DEEP_REPORT_STEPS).map((step) => ({
            ...step,
            state: 'pending',
            statusText: '',
          })),
          tipLines: ['当前报告暂无生成进度', '你可以回到魔镜精灵查看最新任务'],
          isDone: false,
          isLoading: false,
        })
        return
      }
      const config = configFromDeepProgress(res.data)
      const isDone = res.data.status === 'completed' || config.progress >= 100
      const isFailed = res.data.status === 'failed'
      if (isDone || isFailed) {
        this._displayTargetProgress = 0
        this._displayStorageKey = ''
        this.setData({
          ...config,
          isDone,
          isLoading: false,
          steps: isDone ? markAllStepsDone(config.steps) : config.steps,
          reportId: res.data.reportId || res.data.resultId || this._reportId,
        })
        this.stopDeepReportDisplayTicker()
        return
      }
      const displayStorageKey = getGenerationProgressDisplayStorageKey('deep-report', {
        taskId: res.data.taskId,
        reportId: res.data.reportId || this._reportId,
        resultId: res.data.resultId,
        stageCode: GENERATION_PROGRESS_DISPLAY_STAGE_CODE,
        surface: GENERATION_PROGRESS_DISPLAY_SURFACE,
      })
      if (!displayStorageKey) {
        this._displayTargetProgress = 0
        this._displayStorageKey = ''
        this.setData({
          ...config,
          isDone: false,
          isLoading: false,
          steps: config.steps,
          reportId: res.data.reportId || res.data.resultId || this._reportId,
        })
        this.stopDeepReportDisplayTicker()
        return
      }
      const targetProgress = isDone ? 100 : displayTargetPercent(config.progress)
      const storedProgress = readDeepReportDisplayProgress(displayStorageKey)
      const currentProgress = this._displayStorageKey === displayStorageKey
        ? normalizePercent(this.data.progress)
        : 0
      const displayProgress = isDone
        ? 100
        : displayStartPercent(Math.max(currentProgress, storedProgress), targetProgress)
      const persistedDisplayProgress = saveDeepReportDisplayProgress(displayStorageKey, displayProgress, targetProgress)
      const displayConfig = isDone ? config : displayConfigForProgress(config, persistedDisplayProgress)
      this._displayTargetProgress = targetProgress
      this._displayStorageKey = displayStorageKey
      this.setData({
        ...displayConfig,
        progress: persistedDisplayProgress,
        isDone,
        isLoading: false,
        steps: isDone ? markAllStepsDone(displayConfig.steps) : displayConfig.steps,
        reportId: res.data.reportId || res.data.resultId || this._reportId,
      })
      this.startDeepReportDisplayTicker()
    } catch (err) {
      if (!this._isPageActive) return
      console.warn('[generation-progress] refresh deep report failed', err)
      this.stopDeepReportDisplayTicker()
      this._displayTargetProgress = 0
      this._displayStorageKey = ''
      this.setData({
        progress: 0,
        statusLabel: '暂时无法获取',
        currentTitle: '进度加载失败',
        eta: '',
        steps: cloneSteps(DEEP_REPORT_STEPS).map((step) => ({
          ...step,
          state: 'pending',
          statusText: '',
        })),
        tipLines: ['当前网络不稳定，稍后回来会继续同步结果'],
        isDone: false,
        isLoading: false,
      })
    }
  },

  async refreshSkinDiaryProgress() {
    if (this._kind !== 'skin-diary' || !this._isPageActive) return
    try {
      const res = await SkinDiaryApi.getProgress({ showLoading: false, showError: false })
      if (!this._isPageActive) return
      if (res.code !== 0 || !res.data) {
        this.stopDeepReportDisplayTicker()
        this._displayTargetProgress = 0
        this._displayStorageKey = ''
        this.setData({
          progress: 0,
          statusLabel: '暂无任务',
          currentTitle: '暂无生成任务',
          eta: '',
          steps: cloneSteps(SKIN_DIARY_STEPS).map((step) => ({
            ...step,
            state: 'pending',
            statusText: '',
          })),
          tipLines: ['当前没有正在生成的肌肤日记', '你可以回到魔镜精灵继续触发生成'],
          isDone: false,
          isLoading: false,
        })
        return
      }

      const config = configFromSkinProgress(res.data)
      const isDone = res.data.status === 'completed'
      const isFailed = res.data.status === 'failed'
      if (isDone || isFailed) {
        this._displayTargetProgress = 0
        this._displayStorageKey = ''
        this.setData({
          ...config,
          isDone,
          isLoading: false,
          steps: isDone ? markAllStepsDone(config.steps) : config.steps,
        })
        this.stopDeepReportDisplayTicker()
        return
      }
      const displayStorageKey = getGenerationProgressDisplayStorageKey('skin-diary', {
        taskId: res.data.taskId,
        resultId: res.data.resultId,
        stageCode: GENERATION_PROGRESS_DISPLAY_STAGE_CODE,
        surface: GENERATION_PROGRESS_DISPLAY_SURFACE,
      })
      if (!displayStorageKey) {
        this._displayTargetProgress = 0
        this._displayStorageKey = ''
        this.setData({
          ...config,
          isDone: false,
          isLoading: false,
          steps: config.steps,
        })
        this.stopDeepReportDisplayTicker()
        return
      }
      const targetProgress = externalTaskProgressCeiling('skin-diary', res.data.stageCode, res.data.status)
      const storedProgress = readDeepReportDisplayProgress(displayStorageKey)
      const currentProgress = this._displayStorageKey === displayStorageKey
        ? normalizePercent(this.data.progress)
        : 0
      const displayProgress = displayStartPercent(Math.max(currentProgress, storedProgress), targetProgress)
      const persistedDisplayProgress = saveDeepReportDisplayProgress(displayStorageKey, displayProgress, targetProgress)
      const displayConfig = displayConfigForProgress(config, persistedDisplayProgress)
      this._displayTargetProgress = targetProgress
      this._displayStorageKey = displayStorageKey
      this.setData({
        ...displayConfig,
        progress: persistedDisplayProgress,
        isDone,
        isLoading: false,
        steps: isDone ? markAllStepsDone(displayConfig.steps) : displayConfig.steps,
      })
      this.startDeepReportDisplayTicker()
    } catch (err) {
      if (!this._isPageActive) return
      console.warn('[generation-progress] refresh skin diary failed', err)
      this.stopDeepReportDisplayTicker()
      this._displayTargetProgress = 0
      this._displayStorageKey = ''
      this.setData({
        progress: 0,
        statusLabel: '暂时无法获取',
        currentTitle: '进度加载失败',
        eta: '',
        steps: cloneSteps(SKIN_DIARY_STEPS).map((step) => ({
          ...step,
          state: 'pending',
          statusText: '',
        })),
        tipLines: ['当前网络不稳定，稍后回来会继续同步结果'],
        isDone: false,
        isLoading: false,
      })
    }
  },

  goBack() {
    wx.navigateBack({
      fail: () => {
        wx.switchTab({ url: '/pages/chat-detail/index' })
      },
    })
  },
})
