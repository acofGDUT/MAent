const assert = require('node:assert/strict')
const fs = require('node:fs')
const test = require('node:test')
const ts = require('typescript')

function loadHubTempReturn() {
  const filename = require.resolve('../miniprogram/utils/hub-temp-return.ts')
  const source = fs.readFileSync(filename, 'utf8')
  const output = ts.transpileModule(source, {
    compilerOptions: {
      module: ts.ModuleKind.CommonJS,
      target: ts.ScriptTarget.ES2020,
    },
  }).outputText
  const mod = { exports: {} }
  new Function('require', 'module', 'exports', output)(require, mod, mod.exports)
  return mod.exports
}

function memoryStore() {
  const data = new Map()
  return {
    getStorageSync: (key) => data.get(key),
    setStorageSync: (key, value) => { data.set(key, value) },
    removeStorageSync: (key) => { data.delete(key) },
  }
}

test('remember 后 consume 一次取到，再取为空', () => {
  const s = loadHubTempReturn()
  const store = memoryStore()
  s.rememberHubTempReturn({ sourceKind: 'skin-diary', taskId: 't1' }, store, 1000)
  const first = s.consumeHubTempReturn(store, 1000)
  assert.equal(first.sourceKind, 'skin-diary')
  assert.equal(first.taskId, 't1')
  assert.equal(s.consumeHubTempReturn(store, 1000), null)
})

test('过期 token 丢弃', () => {
  const s = loadHubTempReturn()
  const store = memoryStore()
  s.rememberHubTempReturn({ sourceKind: 'deep-report', reportId: 'r1' }, store, 1)
  assert.equal(s.consumeHubTempReturn(store, 1 + s.HUB_TEMP_RETURN_MAX_AGE_MS + 1), null)
})

test('同一业务对象才算对上', () => {
  const s = loadHubTempReturn()
  const token = { from: 'agent', sourceKind: 'skin-diary', taskId: 't1', savedAt: 1 }
  assert.equal(s.sameHubTempReturnObject(token, { kind: 'skin-diary', taskId: 't1' }), true)
  assert.equal(s.sameHubTempReturnObject(token, { kind: 'skin-diary', taskId: 't2' }), false)
  assert.equal(s.sameHubTempReturnObject(token, { kind: 'deep-report', taskId: 't1' }), false)
})
