const assert = require('node:assert/strict')
const fs = require('node:fs')
const test = require('node:test')
const ts = require('typescript')

function loadHomeSelection() {
  const filename = require.resolve('../miniprogram/utils/skin-diary-home-selection.ts')
  const source = fs.readFileSync(filename, 'utf8')
  const output = ts.transpileModule(source, {
    compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020 },
  }).outputText
  const mod = { exports: {} }
  new Function('require', 'module', 'exports', output)(require, mod, mod.exports)
  return mod.exports
}

function record(overrides = {}) {
  return {
    historyRecordId: '1',
    diaryDate: '2026-09-15',
    generatedAt: '2026-09-15T10:00:00.000Z',
    state: 'stable',
    stateLabel: '当日状态稳定',
    summary: '摘要',
    chips: [],
    morningSteps: [],
    eveningSteps: [],
    sourceImageUrls: [],
    ...overrides,
  }
}

test('今天有记录时选中今天', () => {
  const { pickInitialSkinDiaryRecord } = loadHomeSelection()
  const selection = pickInitialSkinDiaryRecord([
    record({ historyRecordId: 'today', diaryDate: '2026-09-17', generatedAt: '2026-09-17T08:00:00.000Z' }),
    record({ historyRecordId: 'older', diaryDate: '2026-09-15', generatedAt: '2026-09-15T08:00:00.000Z' }),
  ], '2026-09-17')
  assert.equal(selection.context, 'today')
  assert.equal(selection.selectedDate, '2026-09-17')
  assert.equal(selection.record.historyRecordId, 'today')
})

test('今天没有记录时日期控件停在最近一次检测日', () => {
  const { pickInitialSkinDiaryRecord } = loadHomeSelection()
  const selection = pickInitialSkinDiaryRecord([
    record({ historyRecordId: 'latest', diaryDate: '2026-09-15', generatedAt: '2026-09-15T12:00:00.000Z' }),
    record({ historyRecordId: 'older', diaryDate: '2026-09-10', generatedAt: '2026-09-10T12:00:00.000Z' }),
  ], '2026-09-17')
  assert.equal(selection.context, 'latest_fallback')
  assert.equal(selection.selectedDate, '2026-09-15')
  assert.equal(selection.record.historyRecordId, 'latest')
})
