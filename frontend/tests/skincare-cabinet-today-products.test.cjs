const assert = require('node:assert/strict')
const fs = require('node:fs')
const test = require('node:test')
const ts = require('typescript')

function loadPage() {
  const source = fs.readFileSync(require.resolve('../miniprogram/pages/skincare-cabinet/index.ts'), 'utf8')
  const output = ts.transpileModule(source, {
    compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020 },
  }).outputText
  let page
  new Function('require', 'exports', 'Page', output)((name) => {
    if (String(name).includes('skincare-photo-entry')) {
      return {
        photoEntryActionLabel: () => '查看识别进度',
        photoEntryResumeUrl: () => null,
        restorePhotoEntrySessionFromCabinet: async () => null,
        subscribePhotoEntrySession: (listener) => { listener(null); return () => {} },
      }
    }
    return {}
  }, {}, value => { page = value })
  page.data = structuredClone(page.data)
  page.setData = patch => Object.assign(page.data, patch)
  return page
}
const product = (id, usageStatus = 'using') => ({ id, brand: '品牌', productName: id, category: '面霜', usageStatus, usageStatusSource: 'user_confirmed' })
const row = (p, availability = 'available') => ({ cabinetProductId: p.id, product: p, availability })

test('首页只展示今日可用关联产品，同一产品早晚使用时合并说明', () => {
  const page = loadPage()
  const a = product('a'), b = product('b'), c = product('c', 'paused'), d = product('d')
  page.data.inlineAllProducts = [a, b, c, d]
  page.data.todayData = { planStatus: 'ready', morning: [row(a), row(c), row(d, 'expired')], evening: [row(a)] }
  page.refreshDisplay()
  assert.deepEqual(page.data.visibleProducts.map(p => p.id), ['a'])
  assert.equal(page.data.visibleProducts[0].subtitle, '品牌 · 早间 · 晚间')
  page.onAllProductsTap()
  assert.deepEqual(page.data.visibleProducts.map(p => p.id), ['a', 'b', 'c', 'd'])
  page.onAllProductsTap()
  assert.deepEqual(page.data.visibleProducts.map(p => p.id), ['a'])
})

test('没有今日方案或关联不可用时不回退展示全部在用产品', () => {
  const page = loadPage()
  const a = product('a')
  page.data.inlineAllProducts = [a]
  for (const todayData of [null, { planStatus: 'no_plan' }, { planStatus: 'legacy_unlinked' }, { planStatus: 'ready', morning: [row(a, 'missing')], evening: [] }]) {
    page.data.todayData = todayData
    page.refreshDisplay()
    assert.deepEqual(page.data.visibleProducts, [])
  }
})
