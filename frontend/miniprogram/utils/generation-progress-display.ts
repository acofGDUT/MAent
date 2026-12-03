interface StoredProgressDisplay {
  progress?: unknown
  updatedAt?: unknown
}

export interface DeepReportDisplayIdentity {
  taskId?: string
  reportId?: string
  resultId?: string
  stageCode?: string
  surface?: string
}

export type GenerationProgressDisplayKind = 'deep-report' | 'skin-diary'

export const GENERATION_PROGRESS_DISPLAY_STAGE_CODE = 'overall'
export const GENERATION_PROGRESS_DISPLAY_SURFACE = 'shared'

const DEEP_REPORT_DISPLAY_STORAGE_PREFIX = 'generation_progress_display:deep-report'
const SKIN_DIARY_DISPLAY_STORAGE_PREFIX = 'generation_progress_display:skin-diary'
const DISPLAY_PROGRESS_MAX_AGE_MS = 24 * 60 * 60 * 1000

function normalizePercent(raw: unknown): number {
  const value = typeof raw === 'number' && Number.isFinite(raw) ? raw : 0
  return Math.max(0, Math.min(100, Math.round(value)))
}

function normalizeKeyPart(raw: unknown): string {
  const value = typeof raw === 'string' ? raw.trim() : ''
  return value ? encodeURIComponent(value) : ''
}

function storagePrefix(kind: GenerationProgressDisplayKind): string {
  return kind === 'skin-diary'
    ? SKIN_DIARY_DISPLAY_STORAGE_PREFIX
    : DEEP_REPORT_DISPLAY_STORAGE_PREFIX
}

function buildStorageKey(
  kind: GenerationProgressDisplayKind,
  taskKey: string,
  stageKey: string,
  surfaceKey: string,
): string {
  if (!taskKey) return ''
  return `${storagePrefix(kind)}:${surfaceKey}:${taskKey}:${stageKey}`
}

function writeStoredProgress(storageKey: string, progress: number): void {
  try {
    wx.setStorageSync(storageKey, {
      progress,
      updatedAt: Date.now(),
    })
  } catch (err) {
    console.warn('[generation-progress-display] save failed', err)
  }
}

export function getDeepReportDisplayStorageKey(identity: DeepReportDisplayIdentity): string {
  return getGenerationProgressDisplayStorageKey('deep-report', identity)
}

export function getGenerationProgressDisplayStorageKey(
  kind: GenerationProgressDisplayKind,
  identity: DeepReportDisplayIdentity,
): string {
  const taskKey = normalizeKeyPart(identity.reportId || identity.resultId || identity.taskId)
  if (!taskKey) return ''
  const stageKey = normalizeKeyPart(identity.stageCode) || 'unknown'
  const surfaceKey = normalizeKeyPart(identity.surface) || 'default'
  const storageKey = buildStorageKey(kind, taskKey, stageKey, surfaceKey)
  const legacyTaskKey = normalizeKeyPart(identity.taskId)
  if (legacyTaskKey && legacyTaskKey !== taskKey) {
    migrateStoredProgress(storageKey, buildStorageKey(kind, legacyTaskKey, stageKey, surfaceKey))
  }
  return storageKey
}

function readStoredProgress(storageKey: string): number {
  try {
    const stored = wx.getStorageSync(storageKey) as StoredProgressDisplay | undefined
    if (!stored || typeof stored !== 'object') return 0
    const updatedAt = typeof stored.updatedAt === 'number' ? stored.updatedAt : 0
    if (updatedAt > 0 && Date.now() - updatedAt > DISPLAY_PROGRESS_MAX_AGE_MS) {
      wx.removeStorageSync(storageKey)
      return 0
    }
    return normalizePercent(stored.progress)
  } catch (err) {
    console.warn('[generation-progress-display] read failed', err)
    return 0
  }
}

function legacySurfaceStorageKeys(storageKey: string): string[] {
  if (!storageKey.includes(`:${GENERATION_PROGRESS_DISPLAY_SURFACE}:`)) return []
  return [
    storageKey.replace(`:${GENERATION_PROGRESS_DISPLAY_SURFACE}:`, ':capsule:'),
    storageKey.replace(`:${GENERATION_PROGRESS_DISPLAY_SURFACE}:`, ':page:'),
  ]
}

function migrateStoredProgress(storageKey: string, legacyStorageKey: string): void {
  if (!storageKey || !legacyStorageKey || storageKey === legacyStorageKey) return
  const legacyKeys = [legacyStorageKey, ...legacySurfaceStorageKeys(legacyStorageKey)]
  const currentProgress = readStoredProgress(storageKey)
  const legacyProgress = legacyKeys.map(readStoredProgress)
  const nextProgress = Math.max(currentProgress, ...legacyProgress)
  if (nextProgress > currentProgress) {
    writeStoredProgress(storageKey, nextProgress)
  }
  legacyKeys.forEach((key) => {
    try {
      wx.removeStorageSync(key)
    } catch {
      /* ignore */
    }
  })
}

export function readDeepReportDisplayProgress(storageKey: string): number {
  if (!storageKey) return 0
  const legacyKeys = legacySurfaceStorageKeys(storageKey)
  const currentProgress = readStoredProgress(storageKey)
  const legacyProgress = legacyKeys.map(readStoredProgress)
  const nextProgress = Math.max(currentProgress, ...legacyProgress)
  if (nextProgress > currentProgress) {
    writeStoredProgress(storageKey, nextProgress)
  }
  legacyKeys.forEach((key) => {
    try {
      wx.removeStorageSync(key)
    } catch {
      /* ignore */
    }
  })
  return nextProgress
}

export function saveDeepReportDisplayProgress(
  storageKey: string,
  progress: number,
  maxProgress = 100,
): number {
  const cappedMax = normalizePercent(maxProgress)
  const boundedProgress = Math.min(cappedMax, normalizePercent(progress))
  if (!storageKey) return boundedProgress
  const storedProgress = readDeepReportDisplayProgress(storageKey)
  const nextProgress = Math.min(
    100,
    Math.max(storedProgress, boundedProgress),
  )
  writeStoredProgress(storageKey, nextProgress)
  return nextProgress
}
