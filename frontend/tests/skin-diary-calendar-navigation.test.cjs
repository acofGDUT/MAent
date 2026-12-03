const assert = require('node:assert/strict')
const fs = require('node:fs')
const path = require('node:path')
const test = require('node:test')
const ts = require('typescript')

function loadTs(relativePath) {
  const filename = path.resolve(__dirname, relativePath)
  const source = fs.readFileSync(filename, 'utf8')
  const output = ts.transpileModule(source, {
    compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020 },
  }).outputText
  const mod = { exports: {} }
  const localRequire = (specifier) => {
    if (specifier.startsWith('.')) {
      const resolved = path.resolve(path.dirname(filename), specifier)
      const tsPath = resolved.endsWith('.ts') ? resolved : `${resolved}.ts`
      if (fs.existsSync(tsPath)) return loadTs(path.relative(__dirname, tsPath))
    }
    return require(specifier)
  }
  new Function('require', 'module', 'exports', output)(localRequire, mod, mod.exports)
  return mod.exports
}

function record(diaryDate, id = diaryDate) {
  return {
    historyRecordId: id,
    diaryDate,
    generatedAt: `${diaryDate}T10:00:00.000Z`,
    state: 'stable',
    stateLabel: '当日状态稳定',
    summary: '摘要',
    chips: [],
    morningSteps: [],
    eveningSteps: [],
    sourceImageUrls: [],
  }
}

test('左右箭头跳到最近一次有记录的日期，跳过空档日', () => {
  const { findAdjacentSkinDiaryRecord } = loadTs('../miniprogram/utils/skin-diary-calendar.ts')
  const records = [record('2026-09-15'), record('2026-09-10')]
  assert.equal(findAdjacentSkinDiaryRecord(records, '2026-09-17', 'previous').diaryDate, '2026-09-15')
  assert.equal(findAdjacentSkinDiaryRecord(records, '2026-09-15', 'previous').diaryDate, '2026-09-10')
  assert.equal(findAdjacentSkinDiaryRecord(records, '2026-09-15', 'next'), null)
  assert.equal(findAdjacentSkinDiaryRecord(records, '2026-09-10', 'next').diaryDate, '2026-09-15')
})

test('肌肤日记首页左右箭头按最近记录切换', () => {
  const diarySource = fs.readFileSync(
    path.join(__dirname, '../miniprogram/pages/skin-diary/index.ts'),
    'utf8',
  )
  assert.match(diarySource, /findAdjacentSkinDiaryRecord\(/)
  assert.doesNotMatch(diarySource, /shiftDiaryDate\(/)
  assert.doesNotMatch(
    diarySource,
    /diaryDate === localDiaryDateKey\(\) && snapshot\.latestRecord/,
  )
})
