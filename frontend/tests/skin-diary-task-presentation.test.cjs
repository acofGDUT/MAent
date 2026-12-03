const assert = require('node:assert/strict')
const fs = require('node:fs')
const test = require('node:test')
const ts = require('typescript')

function loadPage() {
  const source = fs.readFileSync(require.resolve('../miniprogram/pages/skin-diary/task/index.ts'), 'utf8')
  const output = ts.transpileModule(source, {
    compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020 },
  }).outputText
  let page
  new Function('require', 'exports', 'Page', 'wx', output)(
    () => ({}), {}, (value) => { page = value }, { showToast() {} },
  )
  page.data = structuredClone(page.data)
  page.setData = (patch) => Object.assign(page.data, patch)
  return page
}

function applySteps(page) {
  page._applyRecord({
    morningSteps: [],
    eveningSteps: [
      { order: 1, title: '清洁', usage: '清洁说明', effect: '清洁作用', focus_area: '鼻翼' },
      { order: 2, title: '保湿', usage: '保湿说明', effect: '保湿作用', focus_area: '  ' },
    ],
    chips: [{ label: '黑眼圈' }],
  }, 'evening')
}

test('切换护理步骤后不会沿用上一步重点或检测标签', () => {
  const page = loadPage()
  applySteps(page)
  assert.equal(page.data.focusText, '鼻翼')
  assert.equal(page.data.regionImage, '/assets/images/care-regions/nose-wings.png')
  assert.equal(page.data.taskHeadline, '清洁 · 重点鼻翼')
  page.onNext()
  assert.equal(page.data.focusText, '按本步说明护理')
  assert.equal(page.data.regionImage, '/assets/images/task-care-face.svg')
  assert.equal(page.data.taskHeadline, '保湿')
  assert.equal(page.data.currentStep.usage, '保湿说明')
  page.onPrevious()
  assert.equal(page.data.focusText, '鼻翼')
})

test('各区域选择静态图片，未知区域保持默认且左右脸颊不混淆', () => {
  const page = loadPage()
  const regions = {
    '额头': 'forehead', '眉心': 'glabella', '鼻子': 'nose', '鼻翼': 'nose-wings',
    '脸颊': 'cheeks', '左脸颊': 'left-cheek', '右脸颊': 'right-cheek',
    '下巴': 'chin', '唇周': 'perioral', 'T区': 't-zone', '全脸': 'full-face',
  }
  for (const [region, file] of Object.entries(regions)) {
    page._applyRecord({ morningSteps: [], eveningSteps: [
      { order: 1, title: '护理', usage: '护理说明', effect: '护理作用', focus_area: region },
    ] }, 'evening')
    assert.equal(page.data.regionImage, `/assets/images/care-regions/${file}.png`)
    assert.ok(fs.statSync(require('node:path').join(__dirname, '../miniprogram/assets/images/care-regions', `${file}.png`)).size > 0)
  }
  for (const region of ['眼下', '黑头', '额头和鼻子', '未知', '', 'constructor', '__proto__']) {
    page._applyRecord({ morningSteps: [], eveningSteps: [
      { order: 1, title: '护理', usage: '护理说明', effect: '护理作用', focus_area: region },
    ] }, 'evening')
    assert.equal(page.data.regionImage, '/assets/images/task-care-face.svg')
  }
})

test('日记 API、历史记录和任务页保留完整用法，摘要独立且兼容旧记录', async () => {
  const source = fs.readFileSync(require.resolve('../miniprogram/api/skin-diary.ts'), 'utf8')
  const output = ts.transpileModule(source, {
    compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020 },
  }).outputText
  const usage = '用温水打湿面部，取黄豆大小洁面乳起泡，鼻翼轻揉30秒，再用温水冲净。'
  let step = { order: 1, title: '洗面奶', usage, usage_summary: ' 鼻翼轻揉30秒 ', effect: '清洁表面油脂', focus_area: '鼻翼' }
  const exports = {}
  const request = async () => ({ data: { id: 'record-1', state: 'stable', analyzedAt: '2026-10-12T10:00:00+08:00', morningSteps: [], eveningSteps: [step], chips: [] } })
  new Function('require', 'exports', output)((name) => name.includes('utils/request') ? { default: request } : {}, exports)
  for (const summary of [' 鼻翼轻揉30秒 ', undefined, '', 123]) {
    step = { ...step, usage_summary: summary }
    const response = await exports.SkinDiaryApi.getDetail('record-1')
    const diary = response.data
    assert.equal(diary.eveningSteps[0].usage, usage)
    const expected = typeof summary === 'string' && summary.trim() ? summary.trim() : usage
    assert.equal(diary.eveningSteps[0].usage_summary || diary.eveningSteps[0].usage, expected)
    const record = exports.toHistoryListItem(diary)
    assert.equal(record.eveningSteps[0].usage, usage)
    const page = loadPage()
    page._applyRecord(record, 'evening')
    assert.equal(page.data.currentStep.usage, usage)
    assert.equal(page.data.regionImage, '/assets/images/care-regions/nose-wings.png')
  }
})

test('首尾步骤边界与完成态不会越界', () => {
  const page = loadPage()
  applySteps(page)
  page.onPrevious()
  assert.equal(page.data.currentStepIndex, 0)
  page.onCompleteCurrentStep()
  assert.equal(page.data.currentStepIndex, 1)
  assert.equal(page.data.isFinished, false)
  page.onNext()
  assert.equal(page.data.currentStepIndex, 1)
  page.onCompleteCurrentStep()
  assert.equal(page.data.isFinished, true)
  assert.equal(page.data.progressPercent, 100)
  page.onPrevious()
  assert.equal(page.data.currentStepIndex, 1)
})

test('任务未加载或为空时不会被误标记为已完成', () => {
  const page = loadPage()
  page.onCompleteCurrentStep()
  assert.equal(page.data.isFinished, false)
  page._applyRecord({ morningSteps: [], eveningSteps: [] }, 'evening')
  assert.equal(page.data.viewState, 'error')
  page.onCompleteCurrentStep()
  assert.equal(page.data.isFinished, false)
})

 test('用量、区域、手法取自当前步骤，切换后重置', () => {
  const page = loadPage()
  page._applyRecord({ morningSteps: [], eveningSteps: [
    { order: 1, title: '舒缓精华', usage: '取2滴，从外向内轻柔按压。', effect: '护理说明', focus_area: '两颊' },
    { order: 2, title: '保湿', usage: '参考产品说明。', effect: '护理说明', focus_area: '鼻翼' },
  ] }, 'evening')
  assert.equal(page.data.amountText, '2滴')
  assert.equal(page.data.methodText, '从外向内轻柔按压')
  assert.equal(page.data.regionImage, '/assets/images/care-regions/cheeks.png')
  page.onNext()
  assert.equal(page.data.amountText, '按产品说明')
  assert.equal(page.data.methodText, '按步骤说明操作')
  assert.equal(page.data.regionImage, '/assets/images/care-regions/nose-wings.png')
})

test('手法摘要不把禁止动作提取为护理指引', () => {
  const page = loadPage()
  page._applyRecord({ morningSteps: [], eveningSteps: [
    { order: 1, title: '护理', usage: '不要按摩不适区域。', effect: '护理说明' },
  ] }, 'evening')
  assert.equal(page.data.methodText, '按步骤说明操作')
})
