export const HUB_TEMP_RETURN_STORAGE_KEY = 'hub_temp_return_v1'
export const HUB_TEMP_RETURN_MAX_AGE_MS = 30 * 60 * 1000

export type HubTempReturnKind = 'deep-report' | 'skin-diary' | 'skincare-cabinet'

export interface HubTempReturnState {
  from: 'agent'
  sourceKind: HubTempReturnKind
  taskId?: string
  reportId?: string
  savedAt: number
}

type KvStore = {
  getStorageSync: (key: string) => unknown
  setStorageSync: (key: string, value: unknown) => void
  removeStorageSync: (key: string) => void
}

function defaultStore(): KvStore | null {
  try {
    if (typeof wx !== 'undefined' && wx) return wx
  } catch {
    /* ignore */
  }
  return null
}

function readRaw(store: KvStore, key: string): unknown {
  try {
    return store.getStorageSync(key)
  } catch {
    return undefined
  }
}

function isValid(value: unknown, now: number): value is HubTempReturnState {
  if (!value || typeof value !== 'object' || Array.isArray(value)) return false
  const row = value as HubTempReturnState
  if (row.from !== 'agent') return false
  if (row.sourceKind !== 'deep-report' && row.sourceKind !== 'skin-diary' && row.sourceKind !== 'skincare-cabinet') {
    return false
  }
  if (typeof row.savedAt !== 'number' || !Number.isFinite(row.savedAt)) return false
  if (now - row.savedAt > HUB_TEMP_RETURN_MAX_AGE_MS) return false
  return true
}

export function rememberHubTempReturn(
  input: Pick<HubTempReturnState, 'sourceKind'> & Partial<Pick<HubTempReturnState, 'taskId' | 'reportId'>>,
  store: KvStore | null = defaultStore(),
  now = Date.now(),
): void {
  if (!store) return
  const taskId = String(input.taskId || '').trim()
  const reportId = String(input.reportId || '').trim()
  const payload: HubTempReturnState = {
    from: 'agent',
    sourceKind: input.sourceKind,
    savedAt: now,
    ...(taskId ? { taskId } : {}),
    ...(reportId ? { reportId } : {}),
  }
  try {
    store.setStorageSync(HUB_TEMP_RETURN_STORAGE_KEY, payload)
  } catch {
    /* ignore */
  }
}

export function consumeHubTempReturn(
  store: KvStore | null = defaultStore(),
  now = Date.now(),
): HubTempReturnState | null {
  if (!store) return null
  const raw = readRaw(store, HUB_TEMP_RETURN_STORAGE_KEY)
  try {
    store.removeStorageSync(HUB_TEMP_RETURN_STORAGE_KEY)
  } catch {
    /* ignore */
  }
  if (!isValid(raw, now)) return null
  return raw
}

export function sameHubTempReturnObject(
  token: HubTempReturnState,
  card: { kind?: string; taskId?: string; reportId?: string },
): boolean {
  if (!card || card.kind !== token.sourceKind) return false
  if (token.taskId && card.taskId) return token.taskId === card.taskId
  if (token.reportId && card.reportId) return token.reportId === card.reportId
  return true
}
