const assert = require('node:assert/strict')
const fs = require('node:fs')
const test = require('node:test')
const ts = require('typescript')

function loadAiProtocolStream() {
  const filename = require.resolve('../miniprogram/utils/ai-protocol-stream.ts')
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

const { createAiProtocolStream, splitChatHistoryAiToBubbleTexts } = loadAiProtocolStream()

const wait = (milliseconds) => new Promise((resolve) => setTimeout(resolve, milliseconds))

function createLiveStream() {
  const snapshots = []
  const stream = createAiProtocolStream({
    initialMessages: [
      { role: 'user', msgKey: 'user-1', content: 'question' },
      { role: 'ai', msgKey: 'ai-1', content: '' },
    ],
    firstAiMsgKey: 'ai-1',
    onChange(messages) {
      snapshots.push(
        messages
          .filter((message) => message.role === 'ai')
          .map((message) => message.content || ''),
      )
    },
  })
  return { snapshots, stream }
}

test('live response creates one bubble for every newline-delimited line', async () => {
  const { snapshots, stream } = createLiveStream()

  stream.feed('first line\nsecond line\r\n\r\nthird line')
  stream.flush()
  stream.destroy()

  assert.deepEqual(snapshots.at(-1), ['first line', 'second line', 'third line'])
})

test('image analysis reply matching the Agent SSE shape creates four bubbles', () => {
  const { snapshots, stream } = createLiveStream()

  stream.feed('收到啦。')
  stream.feed('[BREAK]')
  stream.feed('\n我看到下巴和脸颊有几颗泛红的小痘痘。')
  stream.feed('\n基础分析已经提交啦。')
  stream.feed('\n结果出来后会自动生成护肤建议。')
  stream.flush()

  assert.deepEqual(snapshots.at(-1), [
    '收到啦。',
    '我看到下巴和脸颊有几颗泛红的小痘痘。',
    '基础分析已经提交啦。',
    '结果出来后会自动生成护肤建议。',
  ])
  stream.destroy()
})

test('Unicode line and paragraph separators also create live bubbles', () => {
  const { snapshots, stream } = createLiveStream()

  stream.feed('first\u2028second\u2029third')
  stream.flush()

  assert.deepEqual(snapshots.at(-1), ['first', 'second', 'third'])
  stream.destroy()
})

test('live response handles CRLF split across SSE chunks without an empty bubble', async () => {
  const { snapshots, stream } = createLiveStream()

  stream.feed('first line\r')
  stream.feed('\nsecond line')
  await wait(450)
  stream.destroy()

  assert.deepEqual(snapshots.at(-1), ['first line', 'second line'])
})

test('explicit protocol boundary and its following newline do not create an empty bubble', () => {
  assert.deepEqual(
    splitChatHistoryAiToBubbleTexts('intro[BREAK]\nbody', 'text'),
    ['intro', 'body'],
  )
})

test('history response preserves an unknown or incomplete opening bracket without blocking', () => {
  assert.deepEqual(
    splitChatHistoryAiToBubbleTexts('>[', 'text'),
    ['>['],
  )
})

test('history response splits every newline and ignores repeated blank lines', () => {
  assert.deepEqual(
    splitChatHistoryAiToBubbleTexts('first\nsecond\r\n\r\nthird', 'text'),
    ['first', 'second', 'third'],
  )
})

test('history response splits Unicode line and paragraph separators', () => {
  assert.deepEqual(
    splitChatHistoryAiToBubbleTexts('first\u2028second\u2029third', 'text'),
    ['first', 'second', 'third'],
  )
})

test('structured history segments also split on newlines', () => {
  const raw = JSON.stringify({
    type: 'structured',
    segments: [
      { type: 'CHAT', content: 'first\nsecond' },
      { type: 'THINKING', content: 'hidden' },
      { type: 'CHAT', content: 'third' },
    ],
  })

  assert.deepEqual(
    splitChatHistoryAiToBubbleTexts(raw, 'text'),
    ['first', 'second', 'third'],
  )
})
