const assert = require('node:assert/strict')
const fs = require('node:fs')
const test = require('node:test')
const ts = require('typescript')

function loadTsModule(relativePath, stubs = {}) {
  const filename = require.resolve(relativePath)
  const source = fs.readFileSync(filename, 'utf8')
  const output = ts.transpileModule(source, {
    compilerOptions: {
      module: ts.ModuleKind.CommonJS,
      target: ts.ScriptTarget.ES2020,
    },
  }).outputText
  const mod = { exports: {} }
  const localRequire = (id) => stubs[id] || require(id)
  new Function('require', 'module', 'exports', output)(localRequire, mod, mod.exports)
  return mod.exports
}

test('deep report history converts newest-first rows into chronological protocol bubbles', () => {
  const protocol = loadTsModule('../miniprogram/utils/ai-protocol-stream.ts')
  const { mapDeepReportChatHistory } = loadTsModule(
    '../miniprogram/utils/deep-report-chat-presentation.ts',
    { './ai-protocol-stream': protocol },
  )

  assert.deepEqual(mapDeepReportChatHistory([
    { role: 'user', content: '在吗' },
    { role: 'assistant', content: '你好呀。[BREAK]\n有什么事想跟我聊聊呀？' },
  ]), [
    { role: 'ai', content: '你好呀。' },
    { role: 'ai', content: '有什么事想跟我聊聊呀？' },
    { role: 'user', content: '在吗' },
  ])
})
