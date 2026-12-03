const assert = require('node:assert/strict')
const fs = require('node:fs')
const test = require('node:test')
const ts = require('typescript')

function loadChatApi() {
  const filename = require.resolve('../miniprogram/api/chat.ts')
  const source = fs.readFileSync(filename, 'utf8')
  const output = ts.transpileModule(source, {
    compilerOptions: {
      esModuleInterop: true,
      module: ts.ModuleKind.CommonJS,
      target: ts.ScriptTarget.ES2020,
    },
  }).outputText
  const request = Object.assign(() => Promise.resolve({}), {
    HTTP_API_PATH: '/api',
    HTTP_BASE_URL: 'https://example.test',
    PLATFORM_HEADER: 'X-Platform',
    TERMINAL_WECHAT_MINI_PROGRAM: 'wechat_mini_program',
    getAccessToken: () => 'token',
    getNgrokInterstitialBypassHeaders: () => ({}),
    getTenantId: () => '1',
    refreshAccessTokenForRequest: async () => false,
  })
  const mocks = {
    '../utils/request': { __esModule: true, default: request, ...request },
    '../utils/sse-diagnostics': {
      sseDiag: {
        markFirstRawChunk() {},
        recordRawChunk() {},
      },
    },
    '../utils/signed-media-upload': {
      uploadLocalFileToApi: async () => ({}),
    },
  }
  const localRequire = (id) => mocks[id] || require(id)
  const mod = { exports: {} }
  new Function('require', 'module', 'exports', output)(localRequire, mod, mod.exports)
  return mod.exports
}

function bytes(text) {
  return Uint8Array.from(Buffer.from(text, 'utf8')).buffer
}

function event(type, text, source = 'main_agent') {
  const data = type === 'chunk'
    ? { text, source }
    : { current_state: 'expert' }
  return `data: ${JSON.stringify({ type, node: 'expert', data })}\n\n`
}

test('Mojing SSE preserves newline-only Agent chunks', () => {
  const { parseAndEmitSse } = loadChatApi()
  const received = []
  let done = 0
  const raw =
    event('chunk', '第一段') +
    event('chunk', '\n') +
    event('chunk', '第二段') +
    event('done')

  const tail = parseAndEmitSse(raw, (chunk) => received.push(chunk), () => {
    done += 1
  })

  assert.equal(tail, '')
  assert.deepEqual(received, ['第一段', '\n', '第二段'])
  assert.equal(done, 1)
})

test('chunked WeChat response is not replayed from success.res.data', async () => {
  const { ChatApi } = loadChatApi()
  const received = []
  let done = 0
  let requestOptions
  let chunkHandler
  global.wx = {
    request(options) {
      requestOptions = options
      return {
        abort() {},
        onChunkReceived(handler) {
          chunkHandler = handler
        },
      }
    },
  }

  const raw = event('chunk', '只应出现一次') + event('done')
  const pending = ChatApi.sendMessageStream(
    { sessionId: 'session-1', messageType: 'text', content: 'hello' },
    {
      onData: (chunk) => received.push(chunk),
      onDone: () => {
        done += 1
      },
    },
  )

  chunkHandler({ data: bytes(raw) })
  requestOptions.success({ statusCode: 200, data: bytes(raw) })
  await pending

  assert.deepEqual(received, ['只应出现一次'])
  assert.equal(done, 1)
  delete global.wx
})

