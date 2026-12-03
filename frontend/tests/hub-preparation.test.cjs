const test = require('node:test')
const assert = require('node:assert/strict')
const fs = require('node:fs')
const ts = require('typescript')
const output = {}
new Function('exports', ts.transpileModule(fs.readFileSync(require.resolve('../miniprogram/utils/hub-preparation.ts'), 'utf8'), {
  compilerOptions: { module: ts.ModuleKind.CommonJS },
}).outputText)(output)
const resolve = output.resolvePreparation

test('first entry expands two incomplete tasks', () => {
  assert.deepEqual(resolve({}, false, false), { skin: false, product: false, count: 0, expanded: true })
})
test('returning incomplete users receive lightweight guidance', () => {
  assert.equal(resolve({ seen: true }, false, false).expanded, false)
})
test('either milestone can be completed first', () => {
  assert.equal(resolve({}, true, false).count, 1)
  assert.equal(resolve({}, false, true).count, 1)
})
test('confirmed milestones never regress after deleting a product', () => {
  assert.equal(resolve({ product: true }, false, false).count, 1)
})
test('completion expands once until acknowledged', () => {
  assert.deepEqual(resolve({ seen: true, skin: true }, false, true, false), {
    skin: true, product: true, count: 2, expanded: true,
  })
  assert.equal(resolve({ finished: true }, true, true), null)
})
test('explicit expansion is preserved while records refresh', () => {
  assert.equal(resolve({ seen: true }, false, true, true).expanded, true)
})
test('existing users who already completed both milestones skip the card', () => {
  assert.equal(resolve({}, true, true), null)
})
test('users already chatting in hub skip the completed card', () => {
  assert.equal(resolve({ seen: true, skin: true, product: true }, true, true, true, true), null)
})
test('durable hub messages mark an established user', () => {
  assert.equal(output.isEstablishedHubUser([{ role: 'time' }]), false)
  assert.equal(output.isEstablishedHubUser([{ role: 'hub_result' }]), true)
  assert.equal(output.isEstablishedHubUser([{ role: 'user' }]), true)
})
