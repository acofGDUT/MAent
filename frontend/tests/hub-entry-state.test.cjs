const assert = require('node:assert/strict')
const fs = require('node:fs')
const test = require('node:test')
const ts = require('typescript')

function loadHubEntryState() {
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
  const filename = require.resolve('../miniprogram/utils/hub-entry-state.ts')
  const source = fs.readFileSync(filename, 'utf8')
  const output = ts.transpileModule(source, {
    compilerOptions: {
      module: ts.ModuleKind.CommonJS,
      target: ts.ScriptTarget.ES2020,
    },
  }).outputText
  const mod = { exports: {} }
  const localRequire = (specifier) => {
    if (specifier === './task-model') return {}
    return require(specifier)
  }
  new Function('require', 'module', 'exports', output)(localRequire, mod, mod.exports)
  return { exports: mod.exports, storage }
}

function completedTask(overrides = {}) {
  return {
    taskId: 't1',
    taskType: 'deep-report',
    status: 'completed',
    stage: '',
    stageLabel: '',
    statusLabel: '',
    title: '深度报告已完成',
    message: '可以查看结果',
    failureMessage: '',
    retryable: false,
    contentId: 'c1',
    renderViewId: '',
    detailUrl: '/pages/deep-report/index',
    createdAt: '2026-08-28T00:00:00.000Z',
    updatedAt: '2026-08-28T12:00:00.000Z',
    ...overrides,
  }
}

test('进入态优先级：未读完成结果压过镜端与日常', () => {
  const { exports } = loadHubEntryState()
  const now = Date.parse('2026-08-28T12:30:00.000Z')
  const result = exports.resolveHubEntry({
    tasksOk: true,
    tasks: [completedTask()],
    viewedTaskIds: [],
    mirrorOk: true,
    mirrorPreview: '刚才在镜子上聊了防晒',
    mirrorActivityMs: now - 60 * 1000,
    nowMs: now,
    dailyGreeting: '你好',
  })
  assert.equal(result.entryState, 'result_ready')
  assert.equal(result.preamble.kind, 'result_ready')
  assert.equal(result.preamble.title, '深度报告已完成')
  assert.equal(result.composeFailed, false)
  assert.ok(!result.suggestions.includes('查看'))
})

test('英文任务 title 按类型显示中文结果说明，正文仍用中文 message', () => {
  const { exports } = loadHubEntryState()
  const result = exports.resolveHubEntry({
    tasksOk: true,
    tasks: [completedTask({
      taskType: 'skin_analysis',
      title: 'Skin analysis task',
      message: '年轻底子好，重点控油防黑头',
    })],
    viewedTaskIds: [],
    mirrorOk: false,
    mirrorPreview: '',
    mirrorActivityMs: 0,
    nowMs: Date.now(),
    dailyGreeting: '你好',
  })
  assert.equal(result.preamble.title, '肤况分析已完成')
  assert.equal(result.preamble.body, '年轻底子好，重点控油防黑头')
})

test('深度报告前置卡隐藏原始 Markdown，仅展示结果摘要', () => {
  const { exports } = loadHubEntryState()
  const result = exports.resolveHubEntry({
    tasksOk: true,
    tasks: [completedTask({
      message: '# 护肤方案报告 ## 一、肤况总览 ||:- --| 肤质 | 混合性皮肤',
    })],
    viewedTaskIds: [],
    mirrorOk: false,
    mirrorPreview: '',
    mirrorActivityMs: 0,
    nowMs: Date.now(),
    dailyGreeting: '你好',
  })
  assert.equal(result.preamble.body, '深度报告已生成，可查看完整内容。')
})

test('已读完成任务不进入 result_ready，改为镜端承接', () => {
  const { exports } = loadHubEntryState()
  const now = Date.parse('2026-08-28T12:30:00.000Z')
  const result = exports.resolveHubEntry({
    tasksOk: true,
    tasks: [completedTask()],
    viewedTaskIds: ['t1'],
    mirrorOk: true,
    mirrorPreview: '刚才在镜子上聊了防晒',
    mirrorActivityMs: now - 60 * 1000,
    nowMs: now,
    dailyGreeting: '你好',
  })
  assert.equal(result.entryState, 'mirror_handoff')
  assert.match(result.preamble.body, /防晒/)
  assert.equal(result.preamble.title, '镜端刚聊过')
  assert.equal(result.preamble.hint, '1分钟前')
})

test('最新完成结果已读后，不再翻出更早的旧结果卡', () => {
  const { exports } = loadHubEntryState()
  const result = exports.resolveHubEntry({
    tasksOk: true,
    tasks: [
      completedTask({
        taskId: 'newer',
        contentId: 'c-new',
        title: '肤况分析已完成',
        taskType: 'skin_analysis',
        updatedAt: '2026-08-28T18:00:00.000Z',
      }),
      completedTask({
        taskId: 'older',
        contentId: 'c-old',
        title: '今日肌肤日记',
        taskType: 'skin_diary',
        updatedAt: '2026-08-27T12:00:00.000Z',
      }),
    ],
    viewedTaskIds: ['newer'],
    mirrorOk: false,
    mirrorPreview: '',
    mirrorActivityMs: 0,
    nowMs: Date.parse('2026-08-28T19:00:00.000Z'),
    dailyGreeting: '你好，今天想从哪件事聊起？',
  })
  assert.equal(result.entryState, 'daily')
  assert.equal(result.preamble, null)
})

test('用 contentId 标记已读后不再进入 result_ready，回落到日常', () => {
  const { exports } = loadHubEntryState()
  const result = exports.resolveHubEntry({
    tasksOk: true,
    tasks: [completedTask()],
    viewedTaskIds: ['c1'],
    mirrorOk: false,
    mirrorPreview: '',
    mirrorActivityMs: 0,
    nowMs: Date.now(),
    dailyGreeting: '你好，今天想从哪件事聊起？',
  })
  assert.equal(result.entryState, 'daily')
  assert.equal(result.preamble, null)
})

test('镜端超过 24h 降级日常问候', () => {
  const { exports } = loadHubEntryState()
  const now = Date.parse('2026-08-28T12:30:00.000Z')
  const result = exports.resolveHubEntry({
    tasksOk: true,
    tasks: [],
    viewedTaskIds: [],
    mirrorOk: true,
    mirrorPreview: '过期摘要',
    mirrorActivityMs: now - 25 * 60 * 60 * 1000,
    nowMs: now,
    dailyGreeting: '你好，今天想从哪件事聊起？',
  })
  assert.equal(result.entryState, 'daily')
  assert.equal(result.preamble, null)
})

test('任务与镜端都失败则 daily 且前置为空可重试', () => {
  const { exports } = loadHubEntryState()
  const result = exports.resolveHubEntry({
    tasksOk: false,
    tasks: [],
    viewedTaskIds: [],
    mirrorOk: false,
    mirrorPreview: '',
    mirrorActivityMs: 0,
    nowMs: Date.now(),
    dailyGreeting: '你好',
  })
  assert.equal(result.entryState, 'daily')
  assert.equal(result.preamble, null)
  assert.equal(result.composeFailed, true)
})

test('设备列表失败不得判为在线', () => {
  const { exports } = loadHubEntryState()
  assert.equal(exports.hubDeviceStatusFromList([{ status: 1 }], true), 'unbound')
  assert.equal(exports.hubDeviceStatusFromList([], false), 'unbound')
  assert.equal(exports.hubDeviceStatusFromList([{ status: 0 }], false), 'offline')
  assert.equal(exports.hubDeviceStatusFromList([{ status: 0 }, { status: 1 }], false), 'online')
})

test('结果卡无 detailUrl 时按任务类型拼跳转', () => {
  const { exports } = loadHubEntryState()
  const diary = exports.resolveHubResultOpenTarget({
    taskType: 'skin_diary',
    contentId: '265',
    renderViewId: '282',
  })
  assert.equal(diary.action, 'switchTab')
  assert.equal(diary.url, '/pages/skin-diary/index?historyRecordId=282')
  const diaryContentOnly = exports.resolveHubResultOpenTarget({
    taskType: 'skin_diary',
    contentId: '265',
  })
  assert.equal(diaryContentOnly.url, '/pages/skin-diary/index')
  const analysis = exports.resolveHubResultOpenTarget({
    taskType: 'skin_analysis',
    contentId: 'd-9',
  })
  assert.equal(analysis, null)
  const report = exports.resolveHubResultOpenTarget({
    taskType: 'deep_research',
    renderViewId: 'r-2',
  })
  assert.equal(report.url, '/package-report/pages/deep-report/index?reportId=r-2')
  const fromLegacy = exports.resolveHubResultOpenTarget({
    taskType: 'deep_research',
    detailUrl: '/pages/deep-report/index',
    renderViewId: 'r-9',
  })
  assert.equal(fromLegacy.url, '/package-report/pages/deep-report/index?reportId=r-9')
})

test('中枢首屏只露出最近一轮用户消息', () => {
  const { exports } = loadHubEntryState()
  const sliced = exports.sliceHubEntryVisibleMessages([
    { role: 'ai', msgKey: 'old-ai' },
    { role: 'user', msgKey: 'old-user' },
    { role: 'ai', msgKey: 'old-ai-2' },
    { role: 'user', msgKey: 'new-user' },
    { role: 'ai', msgKey: 'new-ai' },
  ])
  assert.deepEqual(sliced.visible.map((item) => item.msgKey), ['new-user', 'new-ai'])
  assert.equal(sliced.deferred.length, 3)
})

test('中枢进页按结果卡和新轮边界裁剪，而不是回退到旧用户消息', () => {
  const { exports } = loadHubEntryState()
  const resultReady = exports.sliceHubEntryVisibleMessages([
    { role: 'user', msgKey: 'old-user' },
    { role: 'ai', msgKey: 'old-ai' },
    { role: 'hub_result', msgKey: 'result-1' },
  ])
  assert.deepEqual(resultReady.visible.map((item) => item.msgKey), ['result-1'])

  const newRound = exports.sliceHubEntryVisibleMessages([
    { role: 'user', msgKey: 'old-user' },
    { role: 'hub_result', msgKey: 'result-1' },
    { role: 'hub_turn', msgKey: 'turn-2' },
    { role: 'user', msgKey: 'new-user' },
    { role: 'ai', msgKey: 'new-ai' },
  ])
  assert.deepEqual(newRound.visible.map((item) => item.msgKey), ['new-user', 'new-ai'])
})

test('已读肤况结论日常进页变成信息卡，不跳转', () => {
  const { exports } = loadHubEntryState()
  const result = exports.resolveHubEntry({
    tasksOk: true,
    tasks: [completedTask({
      taskType: 'skin_analysis',
      title: '肤况分析已完成',
      message: '两颊泛红仍值得留意。夜间先做舒缓，先别上酸。',
    })],
    viewedTaskIds: ['t1'],
    mirrorOk: false,
    mirrorPreview: '',
    mirrorActivityMs: 0,
    nowMs: Date.now(),
    dailyGreeting: '你好，今天想从哪件事聊起？',
  })
  assert.equal(result.entryState, 'daily')
  assert.equal(result.preamble.kind, 'daily')
  assert.equal(result.preamble.title, '两颊泛红仍值得留意')
  assert.match(result.preamble.body, /夜间先做舒缓/)
  assert.equal(result.preamble.hint, '当前页面即可读完，不跳转。')
  assert.equal(result.preamble.primaryLabel, '')
  assert.deepEqual(result.suggestions, ['继续方案', '我想调整', '先不处理'])
})

test('时间轴结果正文可补日常信息卡', () => {
  const { exports } = loadHubEntryState()
  const copy = exports.buildDailyInfoFromTimeline([
    { role: 'user', content: '看看脸' },
    {
      role: 'hub_result',
      hubResultCard: { title: '肤况分析已完成', body: '两颊泛红仍值得留意。夜间先做舒缓。' },
    },
  ])
  assert.equal(copy.title, '两颊泛红仍值得留意')
  assert.match(copy.body, /夜间先做舒缓/)
})
