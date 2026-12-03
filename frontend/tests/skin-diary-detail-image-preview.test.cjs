const assert = require('node:assert/strict')
const fs = require('node:fs')
const test = require('node:test')
const ts = require('typescript')

function loadPage() {
  const source = fs.readFileSync(require.resolve('../miniprogram/pages/skin-diary/detail/index.ts'), 'utf8')
  const output = ts.transpileModule(source, {
    compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020 },
  }).outputText
  let page
  new Function('require', 'exports', 'Page', 'wx', output)(
    () => ({}), {}, (value) => { page = value }, {},
  )
  page.data = structuredClone(page.data)
  page.setData = (patch) => Object.assign(page.data, patch)
  return page
}

test('点击问题切片图打开大图预览，关闭后清理预览状态', () => {
  const page = loadPage()
  const images = ['https://example.com/nose-1.jpg', 'https://example.com/nose-2.jpg']

  page.onIssueImageTap({ currentTarget: { dataset: { images, label: '黑头' } } })

  assert.equal(page.data.showImagePreview, true)
  assert.deepEqual(page.data.previewImages, images)
  assert.deepEqual(page.data.previewCaptions, ['黑头', '黑头'])
  assert.equal(page.data.previewCurrent, 0)

  page.onPreviewChange({ detail: { current: 1 } })
  assert.equal(page.data.previewCurrent, 1)

  page.onPreviewClose()
  assert.equal(page.data.showImagePreview, false)
  assert.deepEqual(page.data.previewImages, [])
  assert.deepEqual(page.data.previewCaptions, [])
})

test('没有有效切片图时不打开预览', () => {
  const page = loadPage()

  page.onIssueImageTap({ currentTarget: { dataset: { images: [], label: '闭口' } } })

  assert.equal(page.data.showImagePreview, false)
  assert.deepEqual(page.data.previewImages, [])
})
