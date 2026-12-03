import { uploadBehaviorEvents } from '../api/behavior'
import { BEHAVIOR_EVENT_UPLOAD_ENABLED } from '../config/api'
import { getAccessToken } from './request'
import { resolveBehaviorPageId } from './behavior-page-map'
import {
  createBehaviorTracker,
  type BehaviorActionOptions,
  type BehaviorEvent,
  type BehaviorValue,
} from './behavior-tracker-core'

type PageQuery = Record<string, string | undefined>
type TrackedPage = WechatMiniprogram.Page.TrivialInstance & { route?: string }
type PageLifecycle = (this: TrackedPage, ...args: never[]) => unknown

const pageOptions = new WeakMap<object, PageQuery>()
let pageTrackingInstalled = false

const tracker = createBehaviorTracker({
  now: () => Date.now(),
  createId: (prefix) => createClientId(prefix),
  appVersion: readAppVersion,
  hasAccessToken: () => Boolean(getAccessToken()),
  readStorage: (key) => {
    try {
      return wx.getStorageSync(key)
    } catch {
      return undefined
    }
  },
  writeStorage: (key, value) => {
    try {
      wx.setStorageSync(key, value)
    } catch {
      /* Storage failure must not block the product flow. */
    }
  },
  removeStorage: (key) => {
    try {
      wx.removeStorageSync(key)
    } catch {
      /* ignore */
    }
  },
  upload: BEHAVIOR_EVENT_UPLOAD_ENABLED ? uploadBehaviorEvents : undefined,
  onEvent: logDevelopmentEvent,
  onUploadError: (error) => {
    console.warn('[behavior] upload deferred', error)
  },
})

export function installPageBehaviorTracking(): void {
  if (pageTrackingInstalled) return
  pageTrackingInstalled = true
  const root = globalThis as typeof globalThis & { Page: typeof Page }
  const originalPage = root.Page
  root.Page = ((definition: Record<string, unknown>) => {
    const originalOnLoad = asLifecycle(definition.onLoad)
    const originalOnShow = asLifecycle(definition.onShow)
    const originalOnHide = asLifecycle(definition.onHide)
    const originalOnUnload = asLifecycle(definition.onUnload)
    const wrapped = {
      ...definition,
      onLoad(this: TrackedPage, options: PageQuery = {}) {
        pageOptions.set(this, options)
        return originalOnLoad?.call(this, options as never)
      },
      onShow(this: TrackedPage) {
        const result = originalOnShow?.call(this)
        tracker.pageShown(this, resolvePageIdForInstance(this))
        return result
      },
      onHide(this: TrackedPage) {
        tracker.pageHidden(this, 'system.page_hide')
        return originalOnHide?.call(this)
      },
      onUnload(this: TrackedPage) {
        tracker.pageHidden(this, 'system.page_unload')
        pageOptions.delete(this)
        return originalOnUnload?.call(this)
      },
    }
    return originalPage(wrapped as never)
  }) as typeof Page
}

export function trackAppShown(): void {
  tracker.appShown()
}

export function trackAppHidden(): void {
  tracker.appHidden()
}

export function markBehaviorAuthenticated(): void {
  tracker.authenticated()
}

export function clearBehaviorIdentity(): void {
  tracker.loggedOut()
}

export function trackAction(triggerId: string, options: BehaviorActionOptions = {}): boolean {
  return tracker.trackAction(triggerId, options)
}

export function trackPageAction(
  page: object,
  triggerId: string,
  options: BehaviorActionOptions = {},
): boolean {
  return tracker.trackPageAction(page, triggerId, options)
}

export function trackContentReady(triggerId: string, value?: BehaviorValue): boolean {
  return tracker.trackContentReady(triggerId, value)
}

export function trackPageContentReady(
  page: object,
  triggerId: string,
  value?: BehaviorValue,
): boolean {
  return tracker.trackPageContentReady(page, triggerId, value)
}

export function setNextPageTrigger(triggerId: string, targetPageId?: string): void {
  tracker.setNextPageTrigger(triggerId, targetPageId)
}

export function flushBehaviorEvents(): Promise<void> {
  return tracker.flush()
}

function resolvePageIdForInstance(page: TrackedPage): string {
  const route = page.route || ''
  return resolveBehaviorPageId(route, pageOptions.get(page) || {})
}

function asLifecycle(value: unknown): PageLifecycle | undefined {
  return typeof value === 'function' ? value as PageLifecycle : undefined
}

function createClientId(prefix: 'evt' | 'ms' | 'pv' | 'owner'): string {
  const random = Math.random().toString(36).slice(2, 12)
  return `${prefix}_${Date.now().toString(36)}_${random}`
}

function readAppVersion(): string {
  try {
    const info = wx.getAccountInfoSync()
    return info.miniProgram.version || info.miniProgram.envVersion || 'dev'
  } catch {
    return 'dev'
  }
}

function logDevelopmentEvent(event: BehaviorEvent): void {
  try {
    const envVersion = wx.getAccountInfoSync().miniProgram.envVersion
    if (envVersion === 'develop') console.debug('[behavior]', event)
  } catch {
    /* ignore */
  }
}
