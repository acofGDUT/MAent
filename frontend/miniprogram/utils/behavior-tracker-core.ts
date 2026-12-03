export const BEHAVIOR_SCHEMA_VERSION = 1
export const BEHAVIOR_BATCH_SIZE = 100

const QUEUE_STORAGE_KEY = 'mojing_behavior_event_queue_v1'
const IDENTITY_STORAGE_KEY = 'mojing_behavior_identity_v1'
const MAX_QUEUE_SIZE = 2000
const NAVIGATION_TRIGGER_TTL_MS = 10_000

export type BehaviorEventType = 'enter' | 'leave' | 'action'
export type BehaviorValue = string | number | boolean

export interface BehaviorEvent {
  schema_version: 1
  event_id: string
  mini_session_id: string
  page_view_id?: string
  page_id: string
  event_type: BehaviorEventType
  trigger_id: string
  source_page_id?: string
  occurred_at: number
  device_id?: string
  value?: BehaviorValue
  app_version: string
}

export interface BehaviorBatchResult {
  accepted_count: number
  duplicate_count: number
  rejected?: Array<{ event_id?: string; reason?: string }>
}

interface QueueRecord {
  owner_id: string | null
  event: BehaviorEvent
}

interface StoredQueue {
  schema_version: 1
  records: QueueRecord[]
}

interface PageViewState {
  key: object
  pageId: string
  pageViewId: string
  miniSessionId: string
  open: boolean
  contentReadyKeys: Set<string>
}

interface PendingNavigation {
  triggerId: string
  sourcePageId: string
  targetPageId?: string
  createdAt: number
}

export interface BehaviorTrackerDependencies {
  now: () => number
  createId: (prefix: 'evt' | 'ms' | 'pv' | 'owner') => string
  appVersion: () => string
  hasAccessToken: () => boolean
  readStorage: (key: string) => unknown
  writeStorage: (key: string, value: unknown) => void
  removeStorage: (key: string) => void
  upload?: (events: BehaviorEvent[]) => Promise<BehaviorBatchResult>
  onEvent?: (event: BehaviorEvent) => void
  onUploadError?: (error: unknown) => void
}

export interface BehaviorActionOptions {
  value?: BehaviorValue
  deviceId?: string | number
}

export interface BehaviorTracker {
  appShown(): void
  appHidden(): void
  authenticated(): void
  loggedOut(): void
  pageShown(key: object, pageId: string): void
  pageHidden(key: object, triggerId?: string): void
  trackAction(triggerId: string, options?: BehaviorActionOptions): boolean
  trackPageAction(key: object, triggerId: string, options?: BehaviorActionOptions): boolean
  trackContentReady(triggerId: string, value?: BehaviorValue): boolean
  trackPageContentReady(key: object, triggerId: string, value?: BehaviorValue): boolean
  setNextPageTrigger(triggerId: string, targetPageId?: string): void
  flush(): Promise<void>
}

export function createBehaviorTracker(deps: BehaviorTrackerDependencies): BehaviorTracker {
  let miniSessionId = ''
  let appShownOnce = false
  let activePage: PageViewState | null = null
  let lastPageId = ''
  let pendingNavigation: PendingNavigation | null = null
  let flushPromise: Promise<void> | null = null
  let flushGeneration = 0
  const pageStates = new WeakMap<object, PageViewState>()

  function readQueue(): QueueRecord[] {
    const raw = deps.readStorage(QUEUE_STORAGE_KEY)
    if (!raw || typeof raw !== 'object' || Array.isArray(raw)) return []
    const records = (raw as Partial<StoredQueue>).records
    if (!Array.isArray(records)) return []
    return records.filter(isQueueRecord)
  }

  function saveQueue(records: QueueRecord[]): void {
    if (records.length === 0) {
      deps.removeStorage(QUEUE_STORAGE_KEY)
      return
    }
    const value: StoredQueue = {
      schema_version: BEHAVIOR_SCHEMA_VERSION,
      records: records.slice(-MAX_QUEUE_SIZE),
    }
    deps.writeStorage(QUEUE_STORAGE_KEY, value)
  }

  function readIdentityId(): string {
    const raw = deps.readStorage(IDENTITY_STORAGE_KEY)
    return typeof raw === 'string' ? raw.trim() : ''
  }

  function ensureIdentityId(): string | null {
    if (!deps.hasAccessToken()) return null
    const existing = readIdentityId()
    if (existing) return existing
    const created = deps.createId('owner')
    deps.writeStorage(IDENTITY_STORAGE_KEY, created)
    return created
  }

  function appendEvent(event: BehaviorEvent): void {
    const records = readQueue()
    records.push({ owner_id: ensureIdentityId(), event })
    saveQueue(records)
    deps.onEvent?.(event)
  }

  function newEvent(
    pageId: string,
    eventType: BehaviorEventType,
    triggerId: string,
    occurredAt: number,
    extra: Partial<Pick<BehaviorEvent, 'page_view_id' | 'source_page_id' | 'device_id' | 'value'>> = {},
  ): BehaviorEvent {
    return {
      schema_version: BEHAVIOR_SCHEMA_VERSION,
      event_id: deps.createId('evt'),
      mini_session_id: miniSessionId,
      page_id: pageId,
      event_type: eventType,
      trigger_id: triggerId,
      occurred_at: occurredAt,
      app_version: deps.appVersion(),
      ...extra,
    }
  }

  function assignCurrentSessionTo(ownerId: string): void {
    if (!miniSessionId) return
    const records = readQueue()
    let changed = false
    for (const record of records) {
      if (record.owner_id === null && record.event.mini_session_id === miniSessionId) {
        record.owner_id = ownerId
        changed = true
      }
    }
    if (changed) saveQueue(records)
  }

  function discardPendingEvents(sessionId?: string): void {
    const records = readQueue().filter((record) => {
      if (record.owner_id !== null) return true
      return Boolean(sessionId && record.event.mini_session_id !== sessionId)
    })
    saveQueue(records)
  }

  function closePage(state: PageViewState, triggerId: string, occurredAt: number): void {
    if (!state.open) return
    state.open = false
    appendEvent(newEvent(state.pageId, 'leave', triggerId, occurredAt, {
      page_view_id: state.pageViewId,
    }))
    lastPageId = state.pageId
    if (activePage === state) activePage = null
  }

  function appShown(): void {
    if (miniSessionId) return
    discardPendingEvents()
    miniSessionId = deps.createId('ms')
    const triggerId = appShownOnce ? 'system.app_foreground' : 'system.app_launch'
    appShownOnce = true
    pendingNavigation = {
      triggerId,
      sourcePageId: '',
      createdAt: deps.now(),
    }
    appendEvent(newEvent('app', 'enter', triggerId, deps.now()))
    if (deps.hasAccessToken()) void flush()
  }

  function appHidden(): void {
    if (!miniSessionId) return
    const occurredAt = deps.now()
    if (activePage) closePage(activePage, 'system.app_background', occurredAt)
    appendEvent(newEvent('app', 'leave', 'system.app_background', occurredAt))
    const ownerId = ensureIdentityId()
    if (ownerId) {
      assignCurrentSessionTo(ownerId)
      void flush()
    } else {
      discardPendingEvents(miniSessionId)
    }
    miniSessionId = ''
    pendingNavigation = null
  }

  function authenticated(): void {
    const ownerId = ensureIdentityId()
    if (!ownerId) return
    assignCurrentSessionTo(ownerId)
    void flush()
  }

  function loggedOut(): void {
    flushGeneration += 1
    flushPromise = null
    deps.removeStorage(QUEUE_STORAGE_KEY)
    deps.removeStorage(IDENTITY_STORAGE_KEY)
    if (activePage) activePage.open = false
    activePage = null
    miniSessionId = ''
    lastPageId = ''
    pendingNavigation = null
  }

  function pageShown(key: object, pageId: string): void {
    if (!miniSessionId) appShown()
    const existing = pageStates.get(key)
    if (existing?.open) return
    const occurredAt = deps.now()
    if (activePage?.open) closePage(activePage, 'system.page_replaced', occurredAt)

    let triggerId = 'navigation.page_show'
    let sourcePageId = lastPageId
    if (pendingNavigation) {
      const fresh = occurredAt - pendingNavigation.createdAt <= NAVIGATION_TRIGGER_TTL_MS
      const targetMatches = !pendingNavigation.targetPageId || pendingNavigation.targetPageId === pageId
      if (fresh && targetMatches) {
        triggerId = pendingNavigation.triggerId
        sourcePageId = pendingNavigation.sourcePageId
      }
      pendingNavigation = null
    }

    const state: PageViewState = {
      key,
      pageId,
      pageViewId: deps.createId('pv'),
      miniSessionId,
      open: true,
      contentReadyKeys: new Set<string>(),
    }
    pageStates.set(key, state)
    activePage = state
    appendEvent(newEvent(pageId, 'enter', triggerId, occurredAt, {
      page_view_id: state.pageViewId,
      ...(sourcePageId ? { source_page_id: sourcePageId } : {}),
    }))
  }

  function pageHidden(key: object, triggerId = 'system.page_hide'): void {
    const state = pageStates.get(key)
    if (!state) return
    closePage(state, triggerId, deps.now())
  }

  function appendAction(
    state: PageViewState | null | undefined,
    triggerId: string,
    options: BehaviorActionOptions,
    requireOpen: boolean,
  ): boolean {
    if (!state || (requireOpen && !state.open) || !miniSessionId || state.miniSessionId !== miniSessionId || !triggerId.trim()) {
      return false
    }
    const deviceId = options.deviceId === undefined ? '' : String(options.deviceId).trim()
    appendEvent(newEvent(state.pageId, 'action', triggerId.trim(), deps.now(), {
      page_view_id: state.pageViewId,
      ...(deviceId ? { device_id: deviceId } : {}),
      ...(options.value !== undefined ? { value: options.value } : {}),
    }))
    return true
  }

  function trackAction(triggerId: string, options: BehaviorActionOptions = {}): boolean {
    return appendAction(activePage, triggerId, options, true)
  }

  function trackPageAction(key: object, triggerId: string, options: BehaviorActionOptions = {}): boolean {
    return appendAction(pageStates.get(key), triggerId, options, false)
  }

  function trackContentReady(triggerId: string, value?: BehaviorValue): boolean {
    const state = activePage
    if (!state?.open) return false
    const dedupeKey = `${triggerId}:${value === undefined ? '' : String(value)}`
    if (state.contentReadyKeys.has(dedupeKey)) return false
    const tracked = trackAction(triggerId, value === undefined ? {} : { value })
    if (tracked) state.contentReadyKeys.add(dedupeKey)
    return tracked
  }

  function trackPageContentReady(key: object, triggerId: string, value?: BehaviorValue): boolean {
    const state = pageStates.get(key)
    if (!state?.open || state.miniSessionId !== miniSessionId) return false
    const dedupeKey = `${triggerId}:${value === undefined ? '' : String(value)}`
    if (state.contentReadyKeys.has(dedupeKey)) return false
    const tracked = appendAction(
      state,
      triggerId,
      value === undefined ? {} : { value },
      true,
    )
    if (tracked) state.contentReadyKeys.add(dedupeKey)
    return tracked
  }

  function setNextPageTrigger(triggerId: string, targetPageId?: string): void {
    if (!triggerId.trim()) return
    pendingNavigation = {
      triggerId: triggerId.trim(),
      sourcePageId: activePage?.open ? activePage.pageId : lastPageId,
      targetPageId: targetPageId?.trim() || undefined,
      createdAt: deps.now(),
    }
  }

  async function performFlush(generation: number): Promise<void> {
    if (generation !== flushGeneration) return
    if (!deps.upload || !deps.hasAccessToken()) return
    const ownerId = ensureIdentityId()
    if (!ownerId) return
    assignCurrentSessionTo(ownerId)

    while (true) {
      if (generation !== flushGeneration) return
      const records = readQueue()
      const batch = records
        .filter((record) => record.owner_id === ownerId)
        .slice(0, BEHAVIOR_BATCH_SIZE)
      if (batch.length === 0) return
      const ids = new Set(batch.map((record) => record.event.event_id))
      try {
        await deps.upload(batch.map((record) => record.event))
      } catch (error) {
        if (generation === flushGeneration) deps.onUploadError?.(error)
        return
      }
      if (generation !== flushGeneration) return
      saveQueue(readQueue().filter((record) => !ids.has(record.event.event_id)))
    }
  }

  function flush(): Promise<void> {
    if (flushPromise) return flushPromise
    const generation = flushGeneration
    let currentFlush: Promise<void>
    currentFlush = performFlush(generation).finally(() => {
      if (flushPromise === currentFlush) flushPromise = null
    })
    flushPromise = currentFlush
    return currentFlush
  }

  return {
    appShown,
    appHidden,
    authenticated,
    loggedOut,
    pageShown,
    pageHidden,
    trackAction,
    trackPageAction,
    trackContentReady,
    trackPageContentReady,
    setNextPageTrigger,
    flush,
  }
}

function isQueueRecord(value: unknown): value is QueueRecord {
  if (!value || typeof value !== 'object' || Array.isArray(value)) return false
  const record = value as Partial<QueueRecord>
  if (record.owner_id !== null && typeof record.owner_id !== 'string') return false
  const event = record.event
  return Boolean(
    event &&
    typeof event === 'object' &&
    typeof event.event_id === 'string' &&
    typeof event.mini_session_id === 'string' &&
    typeof event.page_id === 'string' &&
    typeof event.trigger_id === 'string',
  )
}
