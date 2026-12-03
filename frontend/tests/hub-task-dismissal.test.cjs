const assert = require('node:assert/strict')
const fs = require('node:fs')
const test = require('node:test')
const ts = require('typescript')

function load(name, wx) {
  const source = fs.readFileSync(require.resolve(`../miniprogram/utils/${name}.ts`), 'utf8')
  const js = ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020 } }).outputText
  const mod = { exports: {} }
  new Function('module', 'exports', 'require', 'wx', js)(mod, mod.exports, require, wx)
  return mod.exports
}
function storage() {
  const rows = new Map()
  return { getStorageSync: key => rows.get(key), setStorageSync: (key, value) => rows.set(key, value) }
}
const failed = { cardKind: 'task', taskId: 't1', cardId: 'task:t1', failed: true }

test('关闭后历史重放、不同card_id的任务投影、重新加载均保持隐藏；账号会话隔离', () => {
  const wx = storage()
  const api = load('hub-task-dismissal', wx)
  api.dismissTaskCard('a', 's', failed)
  assert.equal(api.isDismissedTaskCard('a', 's', { ...failed, cardId: 'deep_report:task:t1' }), true)
  assert.equal(api.isDismissedTaskCard('a', 's', { taskId: 't1', status: 'cancelled' }), true)
  assert.equal(load('hub-task-dismissal', wx).isDismissedTaskCard('a', 's', failed), true)
  assert.equal(api.isDismissedTaskCard('b', 's', failed), false)
  assert.equal(api.isDismissedTaskCard('a', 'other', failed), false)
  assert.equal(api.isDismissedTaskCard('', '', failed), false)
})
test('关闭失败卡不隐藏新任务、原任务恢复运行或成功结果', () => {
  const api = load('hub-task-dismissal', storage())
  api.dismissTaskCard('a', 's', failed)
  for (const card of [
    { ...failed, taskId: 't2' },
    { ...failed, failed: false, status: 'active' },
    { ...failed, cardKind: 'result' },
  ]) assert.equal(api.isDismissedTaskCard('a', 's', card), false)
})
test('存储不可用时本轮关闭仍生效', () => {
  const api = load('hub-task-dismissal', { getStorageSync() { throw Error() }, setStorageSync() { throw Error() } })
  api.dismissTaskCard('a', 's', failed)
  assert.equal(api.isDismissedTaskCard('a', 's', failed), true)
})

function pageMethods(api) {
  const source = ts.createSourceFile('page.ts', fs.readFileSync(require.resolve('../miniprogram/pages/chat-detail/session-page.ts'), 'utf8'), ts.ScriptTarget.Latest, true)
  const names = new Set(['_isDismissedTaskCard', 'onHubFunctionCardSecondary', '_progressUi', '_rememberServerHubCard', '_publishHubMessages'])
  const methods = []
  function visit(node) {
    if (ts.isMethodDeclaration(node) && names.has(node.name.getText(source))) methods.push(node.getText(source))
    ts.forEachChild(node, visit)
  }
  visit(source)
  const helpers = load('hub-function-card', {})
  const bindings = {
    ...helpers,
    ...api,
    getStoredUserId: () => 'a',
    stripTimeMessages: x => x,
    sortConversationByTime: x => x,
    isHardwarePresentationMessage: () => false,
    filterDurableHubHistoryMessages: x => x,
    collapseDuplicateHubResultMessages: x => x,
  }
  const js = ts.transpileModule(`const page = {${methods.join(',')}}`, { compilerOptions: { target: ts.ScriptTarget.ES2020 } }).outputText
  return new Function(...Object.keys(bindings), `${js}; return page`)(...Object.values(bindings))
}

test('点击关掉清理服务端内存卡，随后进度刷新与重复SSE不会恢复', () => {
  const api = load('hub-task-dismissal', storage())
  const card = { ...failed, sourceKind: 'deep-report', title: '深度报告', body: '失败' }
  const message = { role: 'hub_card', msgKey: 'm1', hubFunctionCard: card }
  const progress = { kind: 'deep-report', title: '深度报告', status: 'failed', taskId: 't1' }
  const page = {
    ...pageMethods(api), _historySessionId: 's', _serverHubCards: [card],
    data: { fromHub: true, generationProgressCards: [progress] },
    _hubWorkingMessages: () => [message],
    _applyProgressUi(cards, messages) { this.afterClick = this._progressUi(cards, messages) },
  }
  page.onHubFunctionCardSecondary({ currentTarget: { dataset: { kind: 'deep-report', action: 'dismiss', msgKey: 'm1', taskId: 't1' } } })
  assert.equal(page._serverHubCards.length, 0)
  assert.equal(page.afterClick.messages.length, 0)
  const refreshed = page._progressUi([progress], [])
  assert.equal(refreshed.generationProgressCards.length, 0)
  assert.equal(refreshed.messages.length, 0)
  page._rememberServerHubCard(card)
  assert.equal(page._serverHubCards.length, 0)
})

test('历史与时间轴重新合并后，最终发布入口仍过滤已关闭卡', () => {
  const api = load('hub-task-dismissal', storage())
  api.dismissTaskCard('a', 's', failed)
  let filtered
  const page = {
    ...pageMethods(api), _historySessionId: 's',
    _activeHardwareHandoff() { return null },
    _ensureHubDailyGreetingMessage(messages) { return messages },
    _ensureHubHardwareHandoffMessage(messages) { filtered = messages; throw new Error('captured') },
  }
  const retained = { role: 'ai', msgKey: 'keep', content: '其他对话' }
  assert.throws(() => page._publishHubMessages([
    { role: 'hub_card', msgKey: 'old', hubFunctionCard: failed }, retained,
  ]), /captured/)
  assert.deepEqual(filtered, [retained])
})
