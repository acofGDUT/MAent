import { getAccessToken } from './request'
import { getStoredUserId } from './user-info'

export type GenerationProgressViewedKind = 'deep-report' | 'skin-diary' | 'skincare-cabinet'

export interface GenerationProgressViewedIds {
  taskId?: string
  reportId?: string
  resultId?: string
}

export interface PendingSkinDiaryProgressView {
  createdAt: number
  resultId?: string
  viewKeys: string[]
}

const VIEWED_STORAGE_PREFIX = 'genie_viewed_completed_progress_v1'
const PENDING_SKIN_DIARY_VIEW_STORAGE_KEY = 'skin_diary_completed_progress_view_pending_v1'
const MAX_VIEWED_ITEMS = 80
const PENDING_VIEW_MAX_AGE_MS = 10 * 60 * 1000

function normalizeId(value: unknown): string {
  return typeof value === 'string' ? value.trim() : ''
}

function hashString(input: string): string {
  let hash = 0
  for (let i = 0; i < input.length; i += 1) {
    hash = ((hash << 5) - hash + input.charCodeAt(i)) | 0
  }
  return Math.abs(hash).toString(36)
}

function viewedStorageKey(): string {
  const userId = getStoredUserId()
  if (userId !== undefined) return `${VIEWED_STORAGE_PREFIX}:uid:${userId}`
  const token = getAccessToken()
  return `${VIEWED_STORAGE_PREFIX}:token:${token ? hashString(token) : 'anonymous'}`
}

function uniqueStrings(values: string[]): string[] {
  const seen = new Set<string>()
  const result: string[] = []
  values.forEach((value) => {
    const normalized = normalizeId(value)
    if (!normalized || seen.has(normalized)) return
    seen.add(normalized)
    result.push(normalized)
  })
  return result
}

export function buildCompletedProgressViewKeys(
  kind: GenerationProgressViewedKind,
  ids: GenerationProgressViewedIds,
): string[] {
  const rawIds = kind === 'deep-report'
    ? [ids.reportId, ids.resultId, ids.taskId]
    : kind === 'skin-diary'
      ? [ids.resultId, ids.taskId]
      : [ids.taskId]
  return uniqueStrings(rawIds.map((id) => normalizeId(id)))
    .map((id) => `${kind}:${id}`)
}

function readViewedMap(): Record<string, number> {
  try {
    const raw = wx.getStorageSync(viewedStorageKey())
    if (!raw || typeof raw !== 'object' || Array.isArray(raw)) return {}
    const result: Record<string, number> = {}
    Object.entries(raw as Record<string, unknown>).forEach(([key, value]) => {
      if (!key) return
      result[key] = typeof value === 'number' && Number.isFinite(value) ? value : 1
    })
    return result
  } catch {
    return {}
  }
}

function writeViewedMap(viewed: Record<string, number>): void {
  try {
    const pruned: Record<string, number> = {}
    Object.entries(viewed)
      .sort((left, right) => right[1] - left[1])
      .slice(0, MAX_VIEWED_ITEMS)
      .forEach(([key, value]) => {
        pruned[key] = value
      })
    wx.setStorageSync(viewedStorageKey(), pruned)
  } catch {
    /* 本地 UX 状态，写入失败时保留服务端进度展示 */
  }
}

export function hasViewedCompletedProgress(keys: string[]): boolean {
  if (!keys.length) return false
  const viewed = readViewedMap()
  return keys.some((key) => Boolean(viewed[key]))
}

export function markCompletedProgressViewed(keys: string[]): void {
  const normalizedKeys = uniqueStrings(keys)
  if (!normalizedKeys.length) return
  const viewed = readViewedMap()
  const now = Date.now()
  normalizedKeys.forEach((key) => {
    viewed[key] = now
  })
  writeViewedMap(viewed)
}

export function requestPendingSkinDiaryProgressView(
  viewKeys: string[],
  resultId?: string,
): void {
  const normalizedKeys = uniqueStrings(viewKeys)
  if (!normalizedKeys.length) return
  try {
    const payload: PendingSkinDiaryProgressView = {
      createdAt: Date.now(),
      resultId: normalizeId(resultId) || undefined,
      viewKeys: normalizedKeys,
    }
    wx.setStorageSync(PENDING_SKIN_DIARY_VIEW_STORAGE_KEY, payload)
  } catch {
    /* ignore */
  }
}

export function readPendingSkinDiaryProgressView(): PendingSkinDiaryProgressView | null {
  try {
    const raw = wx.getStorageSync(PENDING_SKIN_DIARY_VIEW_STORAGE_KEY)
    if (!raw || typeof raw !== 'object' || Array.isArray(raw)) return null
    const payload = raw as Partial<PendingSkinDiaryProgressView>
    const viewKeys = Array.isArray(payload.viewKeys)
      ? uniqueStrings(payload.viewKeys.filter((key): key is string => typeof key === 'string'))
      : []
    const createdAt = typeof payload.createdAt === 'number' ? payload.createdAt : 0
    if (!viewKeys.length || Date.now() - createdAt > PENDING_VIEW_MAX_AGE_MS) {
      clearPendingSkinDiaryProgressView()
      return null
    }
    return {
      createdAt,
      resultId: normalizeId(payload.resultId) || undefined,
      viewKeys,
    }
  } catch {
    return null
  }
}

export function clearPendingSkinDiaryProgressView(): void {
  try {
    wx.removeStorageSync(PENDING_SKIN_DIARY_VIEW_STORAGE_KEY)
  } catch {
    /* ignore */
  }
}
