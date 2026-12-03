const assert = require('node:assert/strict')
const fs = require('node:fs')
const test = require('node:test')
const ts = require('typescript')

function loadViewedModule() {
  const storage = new Map()
  global.wx = {
    getStorageSync(key) {
      return storage.get(key)
    },
    setStorageSync(key, value) {
      storage.set(key, value)
    },
    removeStorageSync(key) {
      storage.delete(key)
    },
  }

  const filename = require.resolve('../miniprogram/utils/generation-progress-viewed.ts')
  const source = fs.readFileSync(filename, 'utf8')
  const output = ts.transpileModule(source, {
    compilerOptions: {
      module: ts.ModuleKind.CommonJS,
      target: ts.ScriptTarget.ES2020,
    },
  }).outputText
  const mod = { exports: {} }
  const localRequire = (specifier) => {
    if (specifier === './request') return { getAccessToken: () => 'token-1' }
    if (specifier === './user-info') return { getStoredUserId: () => 42 }
    return require(specifier)
  }
  new Function('require', 'module', 'exports', output)(localRequire, mod, mod.exports)
  return { exports: mod.exports, storage }
}

test('护肤品识别完成提示可以按任务标记为已展示，刷新后不会复活', () => {
  const { exports } = loadViewedModule()
  const keys = exports.buildCompletedProgressViewKeys(
    'skincare-cabinet',
    { taskId: 'cabinet-task-1' },
  )

  assert.deepEqual(keys, ['skincare-cabinet:cabinet-task-1'])
  assert.equal(exports.hasViewedCompletedProgress(keys), false)
  exports.markCompletedProgressViewed(keys)
  assert.equal(exports.hasViewedCompletedProgress(keys), true)
})
