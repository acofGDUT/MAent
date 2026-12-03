const assert = require('node:assert/strict')
const test = require('node:test')

const {
  normalizeDeepReport,
  hasDeepReportContent,
} = require('../miniprogram/utils/deep-report-payload')

test('深度报告兼容后端返回的 JSON 字符串分区', () => {
  const report = normalizeDeepReport({
    reportId: 'report-1',
    pageData: {
      overview: '{}',
      decode: JSON.stringify({
        signals: [{ name: '泛红' }, { name: '痘痘' }, { name: '屏障' }],
      }),
      secret: JSON.stringify({
        morningSteps: [{ name: '温和清洁' }],
      }),
      track: '{}',
    },
  })

  assert.equal(report.pageData.decode.signals.length, 3)
  assert.equal(report.pageData.decode.signals[0].name, '泛红')
  assert.equal(report.pageData.secret.morningSteps[0].name, '温和清洁')
  assert.equal(hasDeepReportContent(report), true)
})

test('深度报告兼容顶层 snake_case 与双重 JSON 编码', () => {
  const report = normalizeDeepReport({
    decode_json: JSON.stringify(JSON.stringify({
      signals: [{ name: '黑头' }],
    })),
  })

  assert.deepEqual(report.pageData.decode.signals, [{ name: '黑头' }])
})

test('只有追踪元数据时不把报告误判为有展示结果', () => {
  assert.equal(hasDeepReportContent({
    pageData: {
      overview: '{}',
      decode: '{}',
      secret: '{}',
      track: JSON.stringify({ task_id: 'task-1' }),
    },
  }), false)
})
