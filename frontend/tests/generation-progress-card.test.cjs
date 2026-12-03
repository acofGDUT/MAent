const assert = require('node:assert/strict')
const fs = require('node:fs')
const test = require('node:test')
const ts = require('typescript')

function loadGenerationProgressCard() {
  const filename = require.resolve('../miniprogram/utils/generation-progress-card.ts')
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

test('skin diary progress card always uses Chinese and opens its existing detail page', () => {
  const {
    getGenerationProgressCardPresentation,
    resolveSkinDiaryDetailId,
    resolveSkinDiaryDetailIds,
  } = loadGenerationProgressCard()

  assert.deepEqual(
    getGenerationProgressCardPresentation('skin-diary', 'SkinDiary task'),
    { title: '肌肤日记', interactive: true },
  )
  assert.equal(resolveSkinDiaryDetailId('48', '35'), '48')
  assert.equal(resolveSkinDiaryDetailId('', '35'), '35')
  assert.equal(resolveSkinDiaryDetailId('48', ''), '48')
  assert.equal(resolveSkinDiaryDetailId('', '', '34'), '')
  assert.deepEqual(resolveSkinDiaryDetailIds('104', '87'), ['104', '87'])
  assert.deepEqual(resolveSkinDiaryDetailIds('104', '104'), ['104'])
  assert.deepEqual(resolveSkinDiaryDetailIds('', '87'), ['87'])
  assert.deepEqual(resolveSkinDiaryDetailIds('', '', ['91', '87']), ['91', '87'])
  assert.deepEqual(resolveSkinDiaryDetailIds('104', '87', ['104', '91']), ['104', '87', '91'])
})

test('existing deep report and skincare cabinet cards remain interactive', () => {
  const {
    getGenerationProgressCardPresentation,
    resolveDeepReportDetailId,
    uniqueDetailIds,
  } = loadGenerationProgressCard()

  assert.deepEqual(
    getGenerationProgressCardPresentation('deep-report', '专属深度报告'),
    { title: '专属深度报告', interactive: true },
  )
  assert.deepEqual(
    getGenerationProgressCardPresentation('skincare-cabinet', ''),
    { title: '护肤品识别', interactive: true },
  )
  assert.deepEqual(
    getGenerationProgressCardPresentation('deep-report', 'DeepResearch task'),
    { title: '深度报告', interactive: true },
  )
  assert.deepEqual(
    getGenerationProgressCardPresentation('skincare-cabinet', 'SkinVault task'),
    { title: '护肤品识别', interactive: true },
  )
  assert.equal(resolveDeepReportDetailId('46', 'deep-task-1'), 'deep-task-1')
  assert.equal(resolveDeepReportDetailId('', 'deep-task-1'), 'deep-task-1')
  assert.deepEqual(uniqueDetailIds('deep-task-1', '46', 'deep-task-1', ''), ['deep-task-1', '46'])
})

test('completed skincare cabinet prompt only remains visible briefly', () => {
  const {
    SKINCARE_CABINET_COMPLETED_PROMPT_VISIBLE_MS,
    skincareCabinetCompletedPromptRemainingMs,
  } = loadGenerationProgressCard()
  const now = Date.parse('2026-07-30T17:20:08.000Z')

  assert.equal(
    skincareCabinetCompletedPromptRemainingMs('2026-07-30T17:20:05.000Z', now),
    5000,
  )
  assert.equal(
    skincareCabinetCompletedPromptRemainingMs('2026-07-30T17:19:00.000Z', now),
    0,
  )
  assert.equal(
    skincareCabinetCompletedPromptRemainingMs('', now),
    SKINCARE_CABINET_COMPLETED_PROMPT_VISIBLE_MS,
  )
})

test('generation progress page localizes task service fields before rendering', () => {
  const {
    localizeGenerationProgressMessage,
    localizeGenerationProgressStatus,
    localizeGenerationProgressTitle,
  } = loadGenerationProgressCard()

  assert.equal(localizeGenerationProgressTitle('skin-diary', 'SkinDiary task'), '今日肌肤日记')
  assert.equal(localizeGenerationProgressTitle('deep-report', 'DeepResearch task'), '深度报告')
  assert.equal(localizeGenerationProgressTitle('deep-report', '我的深度报告'), '我的深度报告')

  assert.equal(localizeGenerationProgressStatus('progress', '生成中'), '生成中')
  assert.equal(localizeGenerationProgressStatus('completed', '生成中'), '已完成')
  assert.equal(localizeGenerationProgressStatus('未知状态', '生成中'), '未知状态')

  assert.equal(
    localizeGenerationProgressMessage(
      'skin-diary',
      'skin diary model input prepared',
      '当日状态分析',
    ),
    '肌肤日记生成信息已准备完成',
  )
  assert.equal(
    localizeGenerationProgressMessage('deep-report', 'unmapped service message', '深层内容生成'),
    '深层内容生成',
  )
  assert.equal(
    localizeGenerationProgressMessage('skin-diary', '关注点整理', '当日状态分析'),
    '关注点整理',
  )
})
