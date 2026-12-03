const test = require('node:test')
const assert = require('node:assert/strict')
const fs = require('node:fs')
const path = require('node:path')
const Module = require('node:module')
const ts = require('typescript')

const projectRoot = path.resolve(__dirname, '..')
const core = loadTypeScriptModule('miniprogram/utils/behavior-tracker-core.ts')
const pageMap = loadTypeScriptModule('miniprogram/utils/behavior-page-map.ts')
const QUEUE_KEY = 'mojing_behavior_event_queue_v1'

function loadTypeScriptModule(relativePath) {
  const filename = path.join(projectRoot, relativePath)
  const source = fs.readFileSync(filename, 'utf8')
  const output = ts.transpileModule(source, {
    compilerOptions: {
      module: ts.ModuleKind.CommonJS,
      target: ts.ScriptTarget.ES2020,
      esModuleInterop: true,
    },
    fileName: filename,
  }).outputText
  const loaded = new Module(filename, module)
  loaded.filename = filename
  loaded.paths = Module._nodeModulePaths(path.dirname(filename))
  loaded._compile(output, filename)
  return loaded.exports
}

function createFixture({ loggedIn = false, upload } = {}) {
  let now = 1_000
  let id = 0
  let hasToken = loggedIn
  const storage = new Map()
  const tracker = core.createBehaviorTracker({
    now: () => {
      now += 10
      return now
    },
    createId: (prefix) => `${prefix}_${++id}`,
    appVersion: () => 'test',
    hasAccessToken: () => hasToken,
    readStorage: (key) => storage.get(key),
    writeStorage: (key, value) => storage.set(key, structuredClone(value)),
    removeStorage: (key) => storage.delete(key),
    upload,
  })
  return {
    tracker,
    storage,
    login() {
      hasToken = true
      tracker.authenticated()
    },
    logout() {
      tracker.loggedOut()
      hasToken = false
    },
  }
}

function queuedEvents(storage) {
  return (storage.get(QUEUE_KEY)?.records || []).map((record) => record.event)
}

test('page enter and leave share one page_view_id and close only once', () => {
  const fixture = createFixture()
  const page = {}
  fixture.tracker.appShown()
  fixture.tracker.pageShown(page, 'page.chat_home')
  fixture.tracker.pageHidden(page)
  fixture.tracker.pageHidden(page, 'system.page_unload')

  const events = queuedEvents(fixture.storage)
  assert.deepEqual(events.map((event) => `${event.page_id}:${event.event_type}`), [
    'app:enter',
    'page.chat_home:enter',
    'page.chat_home:leave',
  ])
  assert.equal(events[1].page_view_id, events[2].page_view_id)
  assert.equal(events[1].mini_session_id, events[2].mini_session_id)
})

test('an unidentified session is deleted when the app leaves', () => {
  const fixture = createFixture()
  fixture.tracker.appShown()
  fixture.tracker.pageShown({}, 'page.splash')
  assert.equal(queuedEvents(fixture.storage).length, 2)

  fixture.tracker.appHidden()
  assert.equal(fixture.storage.has(QUEUE_KEY), false)
})

test('login assigns the current pre-login path and uploads without a client user_id', async () => {
  const batches = []
  const fixture = createFixture({
    upload: async (events) => {
      batches.push(events)
      return { accepted_count: events.length, duplicate_count: 0 }
    },
  })
  fixture.tracker.appShown()
  fixture.tracker.pageShown({}, 'page.activate')
  fixture.login()
  await fixture.tracker.flush()

  assert.equal(batches.length, 1)
  assert.deepEqual(batches[0].map((event) => event.page_id), ['app', 'page.activate'])
  assert.equal('user_id' in batches[0][0], false)
  assert.equal(fixture.storage.has(QUEUE_KEY), false)
})

test('a failed batch remains queued and succeeds on a later retry', async () => {
  let shouldFail = true
  let attempts = 0
  const fixture = createFixture({
    loggedIn: true,
    upload: async (events) => {
      attempts += 1
      if (shouldFail) throw new Error('offline')
      return { accepted_count: events.length, duplicate_count: 0 }
    },
  })
  fixture.tracker.appShown()
  await fixture.tracker.flush()
  assert.equal(queuedEvents(fixture.storage).length, 1)

  shouldFail = false
  await fixture.tracker.flush()
  assert.equal(attempts, 2)
  assert.equal(fixture.storage.has(QUEUE_KEY), false)
})

test('content ready is deduplicated per page view and allowed after returning', () => {
  const fixture = createFixture({ loggedIn: true })
  const page = {}
  fixture.tracker.appShown()
  fixture.tracker.pageShown(page, 'page.deep_report')
  assert.equal(fixture.tracker.trackContentReady('deep_report.content_ready'), true)
  assert.equal(fixture.tracker.trackContentReady('deep_report.content_ready'), false)
  fixture.tracker.pageHidden(page)
  fixture.tracker.pageShown(page, 'page.deep_report')
  assert.equal(fixture.tracker.trackContentReady('deep_report.content_ready'), true)
})

test('logout ends the current session before another user authenticates', async () => {
  const batches = []
  const fixture = createFixture({
    loggedIn: true,
    upload: async (events) => {
      batches.push(events)
      return { accepted_count: events.length, duplicate_count: 0 }
    },
  })
  const oldPage = {}
  fixture.tracker.appShown()
  fixture.tracker.pageShown(oldPage, 'page.profile')
  await fixture.tracker.flush()
  const oldEvents = batches.flat()
  const oldSessionId = oldEvents[0].mini_session_id
  const completedBatchCount = batches.length

  fixture.logout()
  fixture.tracker.pageHidden(oldPage)
  const loginPage = {}
  fixture.tracker.pageShown(loginPage, 'page.activate')
  fixture.login()
  await fixture.tracker.flush()

  const secondUserEvents = batches.slice(completedBatchCount).flat()
  assert.deepEqual(secondUserEvents.map((event) => `${event.page_id}:${event.event_type}`), [
    'app:enter',
    'page.activate:enter',
  ])
  assert.notEqual(secondUserEvents[0].mini_session_id, oldSessionId)
})

test('logout isolates a pending upload so the next account can flush immediately', async () => {
  const batches = []
  let finishFirstUpload
  const fixture = createFixture({
    upload: async (events) => {
      batches.push(events)
      if (batches.length === 1) {
        return new Promise((resolve) => {
          finishFirstUpload = () => resolve({
            accepted_count: events.length,
            duplicate_count: 0,
          })
        })
      }
      return { accepted_count: events.length, duplicate_count: 0 }
    },
  })

  fixture.tracker.appShown()
  fixture.tracker.pageShown({}, 'page.profile')
  fixture.login()
  const firstAccountFlush = fixture.tracker.flush()
  assert.equal(batches.length, 1)

  fixture.logout()
  fixture.tracker.pageShown({}, 'page.activate')
  fixture.login()
  await fixture.tracker.flush()

  assert.equal(batches.length, 2)
  assert.deepEqual(batches[1].map((event) => event.page_id), ['app', 'page.activate'])

  finishFirstUpload()
  await firstAccountFlush
  assert.equal(fixture.storage.has(QUEUE_KEY), false)
})

test('page-scoped async actions keep the initiating page view after navigation', () => {
  const fixture = createFixture({ loggedIn: true })
  const devicePage = {}
  const profilePage = {}
  fixture.tracker.appShown()
  fixture.tracker.pageShown(devicePage, 'page.device_detail')
  const originalPageViewId = queuedEvents(fixture.storage).at(-1).page_view_id
  fixture.tracker.pageHidden(devicePage)
  fixture.tracker.pageShown(profilePage, 'page.profile')

  assert.equal(fixture.tracker.trackPageAction(devicePage, 'device_detail.volume_change', {
    value: 25,
    deviceId: 'device-1',
  }), true)

  const action = queuedEvents(fixture.storage).at(-1)
  assert.equal(action.page_id, 'page.device_detail')
  assert.equal(action.page_view_id, originalPageViewId)
})

test('page-scoped content ready is ignored after its page is hidden', () => {
  const fixture = createFixture({ loggedIn: true })
  const reportPage = {}
  const profilePage = {}
  fixture.tracker.appShown()
  fixture.tracker.pageShown(reportPage, 'page.deep_report')
  fixture.tracker.pageHidden(reportPage)
  fixture.tracker.pageShown(profilePage, 'page.profile')

  assert.equal(
    fixture.tracker.trackPageContentReady(reportPage, 'deep_report.content_ready'),
    false,
  )
  assert.equal(
    queuedEvents(fixture.storage).some((event) => event.trigger_id === 'deep_report.content_ready'),
    false,
  )
})

test('dynamic routes resolve to separate stable page ids', () => {
  assert.equal(
    pageMap.resolveBehaviorPageId('pages/chat-detail/index', { type: 'genie' }),
    'page.chat_detail.genie',
  )
  assert.equal(
    pageMap.resolveBehaviorPageId('pages/chat-detail/index', { type: 'report' }),
    'page.chat_detail.report',
  )
  assert.equal(
    pageMap.resolveBehaviorPageId('pages/generation-progress/index', { kind: 'deep-report' }),
    'page.generation_progress.deep_report',
  )
})

test('the real profile logout path uses behavior-aware session cleanup', () => {
  const source = fs.readFileSync(
    path.join(projectRoot, 'miniprogram/pages/profile/index.ts'),
    'utf8',
  )
  assert.match(source, /clearAuthSessionStorage\(\)/)
  assert.match(source, /wx\.clearStorageSync\(\)/)
  assert.match(source, /reLaunchToSplashAfterLogout\(\)/)
  assert.ok(
    source.indexOf('clearAuthSessionStorage()') < source.indexOf('wx.clearStorageSync()'),
    'behavior state must be reset before all persistent account data is cleared',
  )
})

test('behavior uploads never refresh and replay with a different account token', () => {
  const source = fs.readFileSync(
    path.join(projectRoot, 'miniprogram/api/behavior.ts'),
    'utf8',
  )
  assert.match(source, /refreshOnAuthFailure:\s*false/)
})
