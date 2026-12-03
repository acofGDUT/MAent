const assert = require('node:assert/strict')
const fs = require('node:fs')
const path = require('node:path')
const test = require('node:test')
const ts = require('typescript')

function loadTaskApi(responseData) {
  const filename = path.resolve(__dirname, '../miniprogram/api/task.ts')
  const source = fs.readFileSync(filename, 'utf8')
  const output = ts.transpileModule(source, {
    compilerOptions: {
      module: ts.ModuleKind.CommonJS,
      target: ts.ScriptTarget.ES2020,
    },
  }).outputText
  const calls = []
  const request = (options) => {
    calls.push(options)
    return Promise.resolve({ code: 0, data: responseData })
  }
  const mod = { exports: {} }
  new Function('require', 'module', 'exports', output)(
    (id) => id === '../utils/request'
      ? { __esModule: true, default: request }
      : require(require.resolve(id, { paths: [path.dirname(filename)] })),
    mod,
    mod.exports,
  )
  return { api: mod.exports.TaskApi, calls }
}

test('任务操作兼容 HotGo 直接 data 响应', async () => {
  const { api, calls } = loadTaskApi({ task_id: 'task-1', status: 'cancelled' })
  const response = await api.action('task-1', 'cancel', 'task:task-1:cancel')

  assert.equal(response.data.task_id, 'task-1')
  assert.equal(response.data.status, 'cancelled')
  assert.equal(calls[0].url, '/mojing/tasks/task-1/cancel')
})

test('任务操作兼容 HotGo result 包装响应', async () => {
  const { api } = loadTaskApi({ result: { task_id: 'task-2', status: 'cancelled' } })
  const response = await api.action('task-2', 'cancel', 'task:task-2:cancel')

  assert.deepEqual(response.data, { task_id: 'task-2', status: 'cancelled' })
})
