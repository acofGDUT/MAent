const fs = require('node:fs')
const path = require('node:path')
const test = require('node:test')
const assert = require('node:assert/strict')

const entrySource = fs.readFileSync(
  path.join(__dirname, '../miniprogram/pages/skin-diary-entry/index.ts'),
  'utf8',
)
const appConfig = JSON.parse(
  fs.readFileSync(path.join(__dirname, '../miniprogram/app.json'), 'utf8'),
)
const diarySource = fs.readFileSync(
  path.join(__dirname, '../miniprogram/pages/skin-diary/index.ts'),
  'utf8',
)
const diaryTemplate = fs.readFileSync(
  path.join(__dirname, '../miniprogram/pages/skin-diary/index.wxml'),
  'utf8',
)
const calendarSource = fs.readFileSync(
  path.join(__dirname, '../miniprogram/pages/skin-diary/calendar/index.ts'),
  'utf8',
)
const calendarTemplate = fs.readFileSync(
  path.join(__dirname, '../miniprogram/pages/skin-diary/calendar/index.wxml'),
  'utf8',
)

test('肌肤日记兼容入口只跳转 Tab，不加载另一个 Page 模块', () => {
  assert.doesNotMatch(entrySource, /(?:import|require)\s*(?:\(|)\s*['"]\.\.\/skin-diary\/index/)
  assert.match(entrySource, /wx\.switchTab/)
  assert.match(entrySource, /\/pages\/skin-diary\/index/)
})

test('日期选择使用独立日历页，并把选择结果带回肌肤日记', () => {
  assert.ok(appConfig.pages.includes('pages/skin-diary/calendar/index'))
  assert.match(diarySource, /wx\.navigateTo/)
  assert.match(diarySource, /\/pages\/skin-diary\/calendar\/index\?selectedDate=/)
  assert.match(diaryTemplate, /选择日期/)
  assert.doesNotMatch(diaryTemplate, /page__calendar-mask/)
  assert.match(calendarSource, /setPendingSkinDiaryCalendarSelection/)
})

test('日历页同时展示有记录和无记录日期的简要状态', () => {
  assert.match(calendarTemplate, /wx:if="\{\{hasRecord && selectedRecord\}\}"/)
  assert.match(calendarTemplate, /wx:else/)
  assert.match(calendarTemplate, /没有肌肤检测/)
  assert.match(calendarSource, /晨间方案/)
  assert.match(calendarSource, /晚间方案/)
})

test('历史问题卡片隐藏新增和程度标签，并展示后端切片图', () => {
  assert.doesNotMatch(diaryTemplate, />新发现</)
  assert.doesNotMatch(diaryTemplate, /item\.severity/)
  assert.match(diaryTemplate, /src="\{\{item\.imageUrl\}\}"/)
  assert.match(diaryTemplate, /bind:error="onIssueImageError"/)
  assert.match(diarySource, /remainingUrls/)
})

test('深度报告和 towxml 放在分包，避免撑爆主包', () => {
  assert.ok(!appConfig.pages.includes('pages/deep-report/index'))
  const reportPkg = (appConfig.subpackages || []).find((item) => item.root === 'package-report')
  assert.ok(reportPkg)
  assert.deepEqual(reportPkg.pages, [
    'pages/deep-report/index',
    'pages/deep-report-overview/index',
    'pages/deep-report-history/index',
  ])
})
