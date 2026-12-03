const assert = require('node:assert/strict')
const fs = require('node:fs')
const test = require('node:test')
const ts = require('typescript')

function loadHandoff() {
  const filename = require.resolve('../miniprogram/utils/hardware-dialogue-handoff.ts')
  const output = ts.transpileModule(fs.readFileSync(filename, 'utf8'), {
    compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020 },
  }).outputText
  const mod = { exports: {} }
  new Function('require', 'module', 'exports', output)(require, mod, mod.exports)
  return mod.exports
}

test('镜端助手已经回复时，生成带准确轮数的首屏承接摘要', () => {
  const { buildHardwareDialogueHandoff } = loadHandoff()
  const handoff = buildHardwareDialogueHandoff({
    sessionId: 'main:device:rtc:room',
    preview: '两颊泛红可以先做好保湿和防晒。',
    activityMs: new Date(2026, 8, 10, 5, 42).getTime(),
    messages: [
      { senderType: 'user', messageType: 'text', content: '给我拍张照看看泛红' },
      { senderType: 'user', messageType: 'text', content: '两颊怎么样' },
      { senderType: 'assistant', messageType: 'text', content: '两颊泛红可以先做好保湿和防晒。' },
    ],
  })
  assert.equal(handoff.title, '完成拍照并讨论肤况')
  assert.equal(handoff.roundLabel, '2轮有效语音')
  assert.equal(handoff.timeLabel, '05:42')
})

test('承接气泡使用稳定消息键，便于首屏长期保留', () => {
  const { hardwareDialogueHandoffMsgKey, isHardwareDialogueHandoffMsgKey } = loadHandoff()
  const key = hardwareDialogueHandoffMsgKey('main:device:rtc:room')
  assert.equal(key, 'hub-hardware-handoff:main:device:rtc:room')
  assert.equal(isHardwareDialogueHandoffMsgKey(key), true)
  assert.equal(isHardwareDialogueHandoffMsgKey('ai-1'), false)
})

test('镜端还未回复完成时，不显示完成态摘要', () => {
  const { buildHardwareDialogueHandoff } = loadHandoff()
  const handoff = buildHardwareDialogueHandoff({
    sessionId: 'main:device:rtc:room',
    preview: '我刚说的话',
    activityMs: Date.now(),
    messages: [{ senderType: 'user', messageType: 'text', content: '我刚说的话' }],
  })
  assert.equal(handoff, null)
})
