const assert = require('node:assert/strict')
const fs = require('node:fs')
const test = require('node:test')
const ts = require('typescript')

function loadApiConfig() {
  const filename = require.resolve('../miniprogram/config/api.ts')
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

test('手机预览使用测试 HotGo 且不携带固定验证码', () => {
  const config = loadApiConfig()
  const authSource = fs.readFileSync(
    require.resolve('../miniprogram/api/auth.ts'),
    'utf8',
  )

  assert.equal(config.resolveHttpBaseUrl(), 'https://test.onrunlab.com')
  assert.equal(config.DEVICE_REALTIME_WEBSOCKET_URL, 'wss://test.onrunlab.com/connection/websocket')
  assert.equal('ACCEPTANCE_VERIFICATION_CODE' in config, false)
  assert.doesNotMatch(authSource, /ACCEPTANCE_VERIFICATION_CODE/)
  assert.doesNotMatch(authSource, /code:\s*ACCEPTANCE_VERIFICATION_CODE/)
})
