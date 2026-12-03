const test = require('node:test')
const assert = require('node:assert/strict')
const fs = require('node:fs')
const ts = require('typescript')

function load(tasks, code = 0) {
  let request
  const mod = { exports: {} }
  const source = ts.transpileModule(fs.readFileSync(require.resolve('../miniprogram/api/task.ts'), 'utf8'), {
    compilerOptions: { module: ts.ModuleKind.CommonJS, esModuleInterop: true },
  }).outputText
  new Function('require', 'exports', source)((name) => {
    if (name === '../utils/request') return async (options) => {
      request = options
      return { code, data: { tasks } }
    }
    return require('../miniprogram/utils/task-model.js')
  }, mod.exports)
  return { api: mod.exports.TaskApi, request: () => request }
}

test('onboarding queries successful detections, not diaries', async () => {
  const s = load([{ task_id: '1', task_type: 'analyze_skin', status: 'completed' }])
  assert.equal((await s.api.hasCompletedSkinAnalysis()).data, true)
  assert.deepEqual(s.request().params, { limit: 1, task_type: 'analyze_skin', status: 'completed' })
})
test('failed detections and completed diaries do not count', async () => {
  const s = load([{ task_id: '1', task_type: 'analyze_skin', status: 'failed' },
    { task_id: '2', task_type: 'skin_diary', status: 'completed' }])
  assert.equal((await s.api.hasCompletedSkinAnalysis()).data, false)
})
test('API errors remain distinguishable from zero progress', async () => {
  assert.equal((await load([], 500).api.hasCompletedSkinAnalysis()).code, 500)
})
