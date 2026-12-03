const test = require('node:test')
const assert = require('node:assert/strict')

const {
  createLatestRequestGuard,
  historyContainsPendingTurn,
  shouldApplyHardwareHistory,
} = require('../miniprogram/utils/hardware-dialogue-refresh.js')

test('only the latest hardware history request may update the page', () => {
  const guard = createLatestRequestGuard()
  const first = guard.begin()
  const second = guard.begin()

  assert.equal(guard.isLatest(first), false)
  assert.equal(guard.isLatest(second), true)

  guard.invalidate()
  assert.equal(guard.isLatest(second), false)
})

test('failed or missing history never replaces visible hardware bubbles', () => {
  assert.equal(shouldApplyHardwareHistory({
    ok: false,
    sessionFound: false,
    awaitingPersistence: false,
    hasTemporaryMessages: true,
    messageCount: 0,
    pendingTurnMatched: false,
  }), false)
  assert.equal(shouldApplyHardwareHistory({
    ok: true,
    sessionFound: false,
    awaitingPersistence: false,
    hasTemporaryMessages: true,
    messageCount: 0,
    pendingTurnMatched: false,
  }), false)
})

test('temporary bubbles remain until persistence is confirmed', () => {
  assert.equal(shouldApplyHardwareHistory({
    ok: true,
    sessionFound: true,
    awaitingPersistence: true,
    hasTemporaryMessages: true,
    messageCount: 4,
    pendingTurnMatched: false,
  }), false)
  assert.equal(shouldApplyHardwareHistory({
    ok: true,
    sessionFound: true,
    awaitingPersistence: false,
    hasTemporaryMessages: true,
    messageCount: 0,
    pendingTurnMatched: false,
  }), false)
  assert.equal(shouldApplyHardwareHistory({
    ok: true,
    sessionFound: true,
    awaitingPersistence: false,
    hasTemporaryMessages: true,
    messageCount: 4,
    pendingTurnMatched: true,
  }), true)
})

test('temporary hardware bubbles are replaced only when the current turn is in history', () => {
  const pending = {
    userText: '帮我看看今天的皮肤',
    assistantText: '好的，我看到下巴有轻微泛红。',
    startedAt: 1_000_000,
  }
  const stale = [
    { role: 'user', content: '旧问题', sentAtMs: 999_500 },
    { role: 'ai', content: '旧回复', sentAtMs: 999_600 },
  ]
  assert.equal(historyContainsPendingTurn(stale, pending), false)

  const current = [
    ...stale,
    { role: 'user', content: '帮我看看今天的皮肤', sentAtMs: 1_000_100 },
    { role: 'ai', content: '好的，我看到下巴有轻微', sentAtMs: 1_000_200 },
    { role: 'ai', content: '泛红。', sentAtMs: 1_000_300 },
  ]
  assert.equal(historyContainsPendingTurn(current, pending), true)
})
