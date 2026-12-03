const assert = require('node:assert/strict')
const fs = require('node:fs')
const path = require('node:path')
const test = require('node:test')

const componentRoot = path.resolve(
  __dirname,
  '..',
  'miniprogram',
  'components',
  'biz',
  'p5-service',
)

test('更多精灵服务不再展示大魔法师区域', () => {
  const template = fs.readFileSync(path.join(componentRoot, 'index.wxml'), 'utf8')
  const script = fs.readFileSync(path.join(componentRoot, 'index.js'), 'utf8')

  assert.doesNotMatch(template, /大魔法师|wizard-grid|wizardSectionIcon/)
  assert.doesNotMatch(script, /\bwizards\s*:|wizardSectionIcon|icon_doctor_/)
  assert.match(template, /肌肤日记/)
  assert.match(template, /showRatingCard/)
})
