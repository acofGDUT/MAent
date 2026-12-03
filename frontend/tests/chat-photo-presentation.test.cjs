const test = require('node:test')
const assert = require('node:assert/strict')
const fs = require('node:fs')
const ts = require('typescript')
const mod = { exports: {} }
new Function('exports', ts.transpileModule(fs.readFileSync(require.resolve('../miniprogram/utils/chat-photo-presentation.ts'), 'utf8'), {
  compilerOptions: { module: ts.ModuleKind.CommonJS },
}).outputText)(mod.exports)
const present = mod.exports.presentChatPhotos
const photo = { role: 'user', msgKey: 'p', imageUrl: 'photo.jpg', photoTaskId: 't' }

test('unrelated result does not collapse or complete the photo', () => {
  const result = present([photo, { role: 'hub_result', hubResultCard: { taskId: 'other' } }])[0]
  assert.equal(result.photoCompact, false)
  assert.equal(result.photoLabel, '照片已发送')
})
test('matching result completes and collapses the photo', () => {
  const result = present([photo, { role: 'hub_result', hubResultCard: { taskId: 't' } }])[0]
  assert.equal(result.photoCompact, true)
  assert.equal(result.photoLabel, '处理完成')
})
test('pending decision stays visible even when another result exists', () => {
  const result = present([{ ...photo, photoDecisionId: 'd' },
    { role: 'hub_card', hubFunctionCard: { cardId: 'd', decisionStatus: 'pending' } },
    { role: 'hub_result', hubResultCard: { taskId: 't' } }])[0]
  assert.equal(result.photoCompact, false)
  assert.equal(result.photoLabel, '等待确认')
})
test('history compacts photos but preserves explicit expansion and failures', () => {
  assert.equal(present([photo], {}, true)[0].photoCompact, true)
  assert.equal(present([photo], { p: false }, true)[0].photoCompact, false)
  assert.equal(present([{ ...photo, sendStatus: 'failed' }], {}, true)[0].photoCompact, false)
  assert.equal(photo.photoCompact, undefined)
})
