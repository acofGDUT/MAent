const assert = require('node:assert/strict')
const fs = require('node:fs')
const test = require('node:test')
const ts = require('typescript')

function loadModule() {
  const filename = require.resolve('../miniprogram/utils/external-task-progress.ts')
  const source = fs.readFileSync(filename, 'utf8')
  const output = ts.transpileModule(source, {
    compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020 },
  }).outputText
  const mod = { exports: {} }
  new Function('require', 'module', 'exports', output)(require, mod, mod.exports)
  return mod.exports
}

test('skin diary targets follow real external service stages', () => {
  const { externalTaskProgressTarget } = loadModule()
  assert.equal(externalTaskProgressTarget('skin-diary', '', 'accepted'), 5)
  assert.equal(externalTaskProgressTarget('skin-diary', 'preparing', 'progress'), 15)
  assert.equal(externalTaskProgressTarget('skin-diary', 'model_input', 'progress'), 35)
  assert.equal(externalTaskProgressTarget('skin-diary', 'model_output', 'progress'), 85)
  assert.equal(externalTaskProgressTarget('skin-diary', '', 'completed'), 100)
})

test('deep research and cabinet targets follow their real external stages', () => {
  const { externalTaskProgressTarget } = loadModule()
  assert.equal(externalTaskProgressTarget('deep-report', 'langgraph_attempt', 'progress'), 35)
  assert.equal(externalTaskProgressTarget('deep-report', 'langgraph_completed', 'progress'), 70)
  assert.equal(externalTaskProgressTarget('deep-report', 'result_parsed', 'progress'), 85)
  assert.equal(externalTaskProgressTarget('deep-report', 'writing_result', 'progress'), 95)
  assert.equal(externalTaskProgressTarget('skincare-cabinet', 'backend_product_written', 'progress'), 85)
})

test('failed and cancelled tasks never simulate active progress', () => {
  const { externalTaskProgressTarget } = loadModule()
  assert.equal(externalTaskProgressTarget('skin-diary', 'model_output', 'failed'), 0)
  assert.equal(externalTaskProgressTarget('deep-report', 'writing_result', 'cancelled'), 0)
})
