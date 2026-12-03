const assert = require('node:assert/strict')
const fs = require('node:fs')
const test = require('node:test')
const ts = require('typescript')

function loadAuthResponse() {
  const filename = require.resolve('../miniprogram/utils/auth-response.ts')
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

test('HotGo invalid or expired token business responses trigger token refresh', () => {
  const { shouldRefreshAccessToken } = loadAuthResponse()

  assert.equal(shouldRefreshAccessToken(401, 'Unauthorized'), true)
  assert.equal(shouldRefreshAccessToken(61, 'AUTH_TOKEN_INVALID'), true)
  assert.equal(shouldRefreshAccessToken(61, 'AUTH_TOKEN_EXPIRED: access token expired'), true)
})

test('other HotGo auth and business failures do not enter a refresh loop', () => {
  const { shouldRefreshAccessToken } = loadAuthResponse()

  assert.equal(shouldRefreshAccessToken(61, 'AUTH_TOKEN_REQUIRED'), false)
  assert.equal(shouldRefreshAccessToken(61, 'AUTH_TOKEN_REVOKED'), false)
  assert.equal(shouldRefreshAccessToken(500, 'AUTH_TOKEN_INVALID'), false)
})
