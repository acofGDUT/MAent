const assert = require('node:assert/strict')
const fs = require('node:fs')
const test = require('node:test')
const ts = require('typescript')
const compile = source => ts.transpileModule(source, { compilerOptions: { target: ts.ScriptTarget.ES2020, module: ts.ModuleKind.CommonJS } }).outputText
const moduleObj = { exports: {} }
new Function('exports', compile(fs.readFileSync(require.resolve('../miniprogram/utils/hub-history-window.ts'), 'utf8')))(moduleObj.exports)
const { historyDayStart, previousHistoryDay, historyWindow } = moduleObj.exports
const day = n => new Date(2026, 8, n).getTime()
const msg = (n, key) => ({ msgKey: key, role: 'ai', sentAtMs: day(n) + 1000 })
function harness(pages = []) {
  const file = require.resolve('../miniprogram/pages/chat-detail/session-page.ts')
  const ast = ts.createSourceFile(file, fs.readFileSync(file, 'utf8'), ts.ScriptTarget.Latest, true)
  const names = new Set(['_revealHubHistoryDay', '_fetchHubHistoryPage', 'onScrollToUpper'])
  const methods = []
  function visit(node) {
    if (ts.isMethodDeclaration(node) && names.has(node.name.getText(ast))) methods.push(node.getText(ast))
    ts.forEachChild(node, visit)
  }
  visit(ast)
  const calls = []
  const api = { async getHistory(params) { calls.push(params); const res = pages.shift(); if (res instanceof Error) throw res; return res || { code: 0, data: { list: [], total: 0 } } } }
  const page = new Function('historyDayStart', 'previousHistoryDay', 'ChatApi', 'mapHistoryVosToMessages', 'stripTimeMessages', 'sortConversationByTime', 'wx', 'getStoredUserId', compile(`const page = {${methods.join(',')}}`) + '; return page')(
    historyDayStart, previousHistoryDay, api, x => x, x => x, x => x.sort((a, b) => a.sentAtMs - b.sentAtMs), { showToast() {} }, () => 1,
  )
  Object.assign(page, {
    calls, data: { type: 'genie', fromHub: true, messages: [msg(14, 'latest')], historyPageNo: 1 },
    _hubFullTimeline: [msg(12, 'old'), msg(13, 'yesterday'), msg(14, 'latest')],
    _hubHistoryTotal: 3, _hubAppHistoryOldestMs: day(12), _hubHistoryEndMs: Infinity,
    _allowHistoryPullMore: true, _hubHistoryGestureReady: true, _hubHistoryRevealBlockedUntil: 0,
    _hubHistoryRequestId: 0, _historySessionId: 'app', _hardwareMsgKeys: new Set(),
    _hubWorkingMessages() { return this._hubFullTimeline },
    _withHubResultMessages(x) { return x },
    setData(patch, cb) { Object.assign(this.data, patch); cb?.() },
    _publishHubMessages(full, extra, cb) {
      this.setData({ messages: historyWindow(full, this._hubHistoryStartMs), ...extra }, cb)
    },
  })
  return page
}
test('calendar days skip empty dates and respect local midnight', () => {
  assert.equal(historyDayStart(day(14) - 1), day(13))
  assert.equal(previousHistoryDay([msg(10, 'a'), msg(14, 'b')], day(14)), day(10))
})
test('each pull reveals one day; programmatic upper events do not reveal another', async () => {
  const page = harness()
  await page.onScrollToUpper()
  assert.deepEqual(page.data.messages.map(x => x.msgKey), ['latest'])
  await page.onScrollToUpper()
  assert.deepEqual(page.data.messages.map(x => x.msgKey), ['latest'])
  page._hubHistoryGestureReady = true
  page._hubHistoryRevealBlockedUntil = 0
  await page.onScrollToUpper()
  assert.deepEqual(page.data.messages.map(x => x.msgKey), ['yesterday', 'latest'])
  assert.equal(page.calls.length, 0)
})
test('same day spanning pages is completed; older fetched day stays hidden', async () => {
  const page = harness([{ code: 0, data: { list: [msg(14, 'morning'), msg(13, 'older')], total: 42 } }])
  page._hubFullTimeline = [msg(14, 'latest')]
  page._hubAppHistoryOldestMs = day(14) + 1000
  page._hubHistoryTotal = 42
  await page._revealHubHistoryDay()
  assert.deepEqual(page.data.messages.map(x => x.msgKey), ['morning', 'latest'])
  await page._revealHubHistoryDay()
  assert.deepEqual(page.data.messages.map(x => x.msgKey), ['older', 'morning', 'latest'])
  assert.equal(page.calls.length, 1)
})
test('expand fetches missing target and displays from that day onward, without older cached history', async () => {
  const page = harness([{ code: 0, data: { list: [msg(10, 'target'), msg(9, 'too-old')], total: 42 } }])
  page._hubHistoryTotal = 42
  await page._revealHubHistoryDay('target')
  assert.deepEqual(page.data.messages.map(x => x.msgKey), ['target', 'old', 'yesterday', 'latest'])
  assert.equal(page.data.scrollToId, 'msg-0')
})
test('mirror expand uses the selected session and keeps later conversation', async () => {
  const page = harness([{ code: 0, data: { list: [msg(13, 'mirror'), msg(12, 'older')], total: 2 } }])
  page._hubMirrorHistory = { sessionId: 'mirror-session', page: 0, more: true, oldest: Infinity }
  await page._revealHubHistoryDay('', day(13))
  assert.equal(page.calls[0].sessionId, 'mirror-session')
  assert.deepEqual(page.data.messages.map(x => x.msgKey), ['mirror', 'yesterday', 'latest'])
})
test('上拉历史停在新窗口开头，不把首屏最后几条顶上来留下空白', async () => {
  const page = harness()
  page._hubFullTimeline = [msg(14, 'a'), msg(14, 'b'), msg(14, 'c')]
  page.data.messages = [msg(14, 'c')]
  page._hubHistoryTotal = 3
  page._hubAppHistoryOldestMs = day(14)
  await page._revealHubHistoryDay()
  assert.deepEqual(page.data.messages.map(x => x.msgKey), ['a', 'b', 'c'])
  assert.equal(page.data.scrollToId, 'msg-0')
})
test('failed page preserves window and cursor and unlocks retry', async () => {
  const page = harness([new Error('offline')])
  page._hubHistoryTotal = 42
  page._hubAppHistoryOldestMs = day(14) + 1000
  const before = page.data.messages
  await page._revealHubHistoryDay()
  assert.equal(page.data.messages, before)
  assert.equal(page.data.historyPageNo, 1)
  assert.equal(page._loadingMoreLock, false)
})
