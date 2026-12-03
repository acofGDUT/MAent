const assert = require('node:assert/strict')
const fs = require('node:fs')
const path = require('node:path')
const test = require('node:test')
const ts = require('typescript')

function loadSkinDiaryTabModule() {
  const storage = new Map()
  global.wx = {
    getStorageSync(key) {
      return storage.get(key)
    },
    setStorageSync(key, value) {
      storage.set(key, value)
    },
    removeStorageSync(key) {
      storage.delete(key)
    },
  }
  global.getCurrentPages = () => []

  const filename = require.resolve('../miniprogram/utils/skin-diary-tab.ts')
  const source = fs.readFileSync(filename, 'utf8')
  const output = ts.transpileModule(source, {
    compilerOptions: {
      module: ts.ModuleKind.CommonJS,
      target: ts.ScriptTarget.ES2020,
    },
  }).outputText
  const mod = { exports: {} }
  const localRequire = (specifier) => {
    if (specifier === '../api/skin-diary') {
      return { default: { listHistory: async () => ({ code: 0, data: { list: [] } }) } }
    }
    if (specifier === './request') return { getAccessToken: () => 'token-1' }
    return require(specifier)
  }
  new Function('require', 'module', 'exports', output)(localRequire, mod, mod.exports)
  return { exports: mod.exports, storage }
}

test('从底部导航进入肌肤日记后可以返回原 Tab，且返回目标只消费一次', () => {
  const { exports } = loadSkinDiaryTabModule()

  exports.rememberSkinDiaryReturnTabRoute('pages/profile/index')
  assert.equal(exports.consumeSkinDiaryReturnTabRoute(), '/pages/profile/index')
  assert.equal(
    exports.consumeSkinDiaryReturnTabRoute(),
    exports.DEFAULT_SKIN_DIARY_RETURN_TAB_ROUTE,
  )

  exports.rememberSkinDiaryReturnTabRoute('pages/skincare-cabinet/product-list/index')
  assert.equal(exports.consumeSkinDiaryReturnTabRoute(), '/pages/skincare-cabinet/index')
})

test('肌肤日记返回逻辑在无页面栈时使用 switchTab 兜底', () => {
  const diaryPageSource = fs.readFileSync(
    path.join(__dirname, '../miniprogram/pages/skin-diary/index.ts'),
    'utf8',
  )
  const tabBarSource = fs.readFileSync(
    path.join(__dirname, '../miniprogram/custom-tab-bar/index.ts'),
    'utf8',
  )
  const hubTabNavSource = fs.readFileSync(
    path.join(__dirname, '../miniprogram/utils/hub-tab-nav.ts'),
    'utf8',
  )

  assert.match(tabBarSource, /switchHubTab/)
  assert.match(hubTabNavSource, /rememberSkinDiaryReturnTabRoute/)
  assert.match(diaryPageSource, /getCurrentPages\(\)\.length > 1/)
  assert.match(diaryPageSource, /consumeSkinDiaryReturnTabRoute/)
  assert.match(diaryPageSource, /wx\.switchTab/)
})
