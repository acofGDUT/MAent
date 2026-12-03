const assert = require('node:assert/strict')
const fs = require('node:fs')
const test = require('node:test')
const ts = require('typescript')

function loadHubTurnState() {
  const filename = require.resolve('../miniprogram/utils/hub-turn-state.ts')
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

test('result arriving in the current round keeps its photo and analysis visible', () => {
  const s = loadHubTurnState()
  const rows = [
    { role: 'user', msgKey: 'photo', imageUrl: 'face.jpg' },
    { role: 'ai', msgKey: 'analysis', content: '肤况分析' },
    { role: 'hub_result', msgKey: 'result', content: '日记完成' },
  ]
  assert.deepEqual(s.sliceHubCurrentRound(rows, 'photo'), rows)
  // Fresh entry still defaults to the latest result; full history is not erased.
  assert.deepEqual(s.sliceHubCurrentRound(rows), [rows[2]])
  const next = [...rows, { role: 'hub_turn', msgKey: 'boundary' }, { role: 'user', msgKey: 'weather' }]
  assert.deepEqual(s.sliceHubCurrentRound(next, 'photo'), [next[4]])
})

test('没有完成结果时不换题', () => {
  const s = loadHubTurnState()
  const anchor = s.resolveClosedTurnAnchor(
    [{ role: 'ai', msgKey: 'a1', content: '你好' }],
    [],
  )
  assert.equal(anchor, null)
  assert.equal(s.isTopicShiftSend('镜子现在方便连线吗？', null), false)
})

test('结果卡结束轮次，后续普通发送即使指代结果也进入新轮', () => {
  const s = loadHubTurnState()
  const anchor = s.resolveClosedTurnAnchor(
    [
      { role: 'ai', msgKey: 'a1', content: '日记已经写好' },
      { role: 'hub_result', msgKey: 'hub-result-skin-diary-d1', content: '今日肌肤日记已生成' },
    ],
    ['肌肤日记'],
  )
  assert.ok(anchor)
  assert.equal(s.isTopicShiftSend('这个怎么看', anchor), true)
  assert.equal(s.isTopicShiftSend('日记里这个指标什么意思', anchor), true)
})

test('完成结果后改问另一主题才换题', () => {
  const s = loadHubTurnState()
  const anchor = s.resolveClosedTurnAnchor(
    [
      { role: 'user', msgKey: 'u1', content: '写日记' },
      { role: 'ai', msgKey: 'a1', content: '日记已经写好' },
      { role: 'hub_result', msgKey: 'hub-result-skin-diary-d1', content: '今日肌肤日记已生成' },
    ],
    ['肌肤日记'],
  )
  assert.equal(anchor.scrollTargetMsgKey, 'hub-result-skin-diary-d1')
  assert.equal(anchor.summary, '肌肤日记')
  assert.equal(s.isTopicShiftSend('镜子现在方便连线吗？', anchor), true)
})

test('有结果卡时换题摘要定位结果卡', () => {
  const s = loadHubTurnState()
  const anchor = s.resolveClosedTurnAnchor(
    [
      { role: 'ai', msgKey: 'a1', content: '日记已经写好' },
      { role: 'hub_result', msgKey: 'hub-result-skin-diary-d1', content: '今日肌肤日记已生成' },
    ],
    ['肌肤日记'],
  )
  assert.equal(anchor.scrollTargetMsgKey, 'hub-result-skin-diary-d1')
})

test('结果轮已经切换到新主题后，不重复插入换题摘要', () => {
  const s = loadHubTurnState()
  const anchor = s.resolveClosedTurnAnchor(
    [
      { role: 'ai', msgKey: 'a1', content: '日记已经写好' },
      { role: 'hub_result', msgKey: 'hub-result-skin-diary-d1', content: '今日肌肤日记已生成' },
      { role: 'hub_turn', msgKey: 'hub-turn-1', content: '上一轮：肌肤日记' },
      { role: 'user', msgKey: 'u2', content: '今天天气怎么样' },
      { role: 'ai', msgKey: 'a2', content: '广州今天有雷阵雨。' },
    ],
    ['肌肤日记'],
  )
  assert.equal(anchor, null)
})

test('结果后先追问再提出新需求，仍能找到已结束轮次锚点', () => {
  const s = loadHubTurnState()
  const anchor = s.resolveClosedTurnAnchor(
    [
      { role: 'ai', msgKey: 'a1', content: '日记已经写好' },
      {
        role: 'hub_result',
        msgKey: 'hub-result-skin-diary-d1',
        content: '今日肌肤日记已生成',
        hubResultCard: { title: '肌肤日记' },
      },
      { role: 'user', msgKey: 'u2', content: '这个怎么看' },
      { role: 'ai', msgKey: 'a2', content: '两颊状态比较稳定。' },
    ],
    [],
  )
  assert.ok(anchor)
  assert.equal(anchor.summary, '肌肤日记')
  assert.equal(s.isTopicShiftSend('帮我整理一款新产品', anchor), true)
})

test('只有旧完成进度标题、没有结果卡时不生成换题摘要', () => {
  const s = loadHubTurnState()
  const anchor = s.resolveClosedTurnAnchor(
    [{ role: 'ai', msgKey: 'a1', content: '日记已经写好' }],
    ['肌肤日记'],
  )
  assert.equal(anchor, null)
})

test('摘要缺失时用兜底文案', () => {
  const s = loadHubTurnState()
  assert.equal(s.clipTurnSummary(''), '上一轮对话')
  assert.equal(s.hubTurnDisplayLabel('肌肤日记'), '上一轮：肌肤日记')
})

test('结果结束后下一次发送进入 new_blank', () => {
  const s = loadHubTurnState()
  const closed = [
    { role: 'user', msgKey: 'u1', content: '写日记' },
    { role: 'hub_result', msgKey: 'hub-result-skin-diary-d1', content: '今日肌肤日记已生成' },
  ]
  assert.equal(s.resolveHubRoundPhase(closed), 'result_closed')
  assert.equal(s.hubPlaceholderForPhase('result_closed'), '继续问结果…')
  const shifted = [
    ...closed,
    { role: 'hub_turn', msgKey: 'hub-turn-1', content: '上一轮：肌肤日记' },
    { role: 'user', msgKey: 'u2', content: '我还有一瓶新面霜，可以加进今晚方案吗？' },
    { role: 'ai', msgKey: 'a2', content: '…' },
  ]
  assert.equal(s.resolveHubRoundPhase(shifted), 'new_blank')
  const window = s.sliceHubCurrentRound(shifted)
  assert.deepEqual(window.map((m) => m.msgKey), ['u2', 'a2'])
})

test('结果后的普通发送开启新轮，结构化卡片操作可留在原上下文', () => {
  const s = loadHubTurnState()
  const anchor = s.resolveClosedTurnAnchor(
    [
      { role: 'ai', msgKey: 'a1', content: '日记已经写好' },
      { role: 'hub_result', msgKey: 'hub-result-skin-diary-d1', content: '今日肌肤日记已生成' },
    ],
    ['肌肤日记'],
  )
  assert.equal(s.isTopicShiftSend('帮我生成这个月的深度报告', anchor), true)
  assert.equal(s.isTopicShiftSend('解释两颊变化', anchor), true)
  assert.equal(s.isTopicShiftSend('确认当前决策', anchor, { forceFollowUp: true }), false)
})

test('窗口粘性 key 让普通问答连续展示', () => {
  const s = loadHubTurnState()
  const messages = [
    { role: 'user', msgKey: 'u1', content: '今天怎么护理' },
    { role: 'ai', msgKey: 'a1', content: '先从清洁开始' },
    { role: 'user', msgKey: 'u2', content: '我想简单一点' },
    { role: 'ai', msgKey: 'a2', content: '那就三步' },
  ]
  assert.equal(s.resolveHubRoundPhase(messages), 'open')
  const window = s.sliceHubCurrentRound(messages, 'u1')
  assert.equal(window.length, 4)
})

test('结果轮首屏只露出最后一张结果卡，不带回更早问答', () => {
  const s = loadHubTurnState()
  const messages = [
    { role: 'user', msgKey: 'u1', content: '要继续整理这款产品吗' },
    { role: 'ai', msgKey: 'a1', content: '👉 继续调研兰蔻 小黑瓶' },
    { role: 'ai', msgKey: 'a2', content: '你选一个就好啦' },
    { role: 'hub_result', msgKey: 'r-report', content: '深度报告已完成' },
    { role: 'hub_result', msgKey: 'r-diary', content: '今日肌肤日记已生成' },
  ]
  assert.equal(s.resolveHubRoundPhase(messages), 'result_closed')
  assert.equal(s.naturalHubWindowStartIndex(messages), 4)
  const window = s.sliceHubCurrentRound(messages)
  assert.deepEqual(window.map((m) => m.msgKey), ['r-diary'])
  const staleSticky = s.sliceHubCurrentRound(messages, 'u1')
  assert.deepEqual(staleSticky.map((m) => m.msgKey), ['r-diary'])
})

test('查看历史时仍保留最多三条快捷建议', () => {
  const s = loadHubTurnState()
  assert.equal(s.hubSuggestionsForPhase('open', true).length, 3)
  assert.equal(s.hubSuggestionsForPhase('result_closed').length, 3)
})

test('无结果时进页只露出最后一轮用户问答', () => {
  const s = loadHubTurnState()
  const messages = [
    { role: 'user', msgKey: 'u0', content: '昨天呢' },
    { role: 'ai', msgKey: 'a0', content: '昨天还行' },
    { role: 'user', msgKey: 'u1', content: '今天怎么护理' },
    { role: 'ai', msgKey: 'a1', content: '先从清洁开始' },
  ]
  assert.deepEqual(s.sliceHubCurrentRound(messages).map((m) => m.msgKey), ['u1', 'a1'])
})

test('过程卡开始后进入 task_running', () => {
  const s = loadHubTurnState()
  const phase = s.resolveHubRoundPhase([
    { role: 'user', msgKey: 'u1' },
    { role: 'hub_card', msgKey: 'p1', hubFunctionCard: { cardKind: 'task', failed: false } },
  ])
  assert.equal(phase, 'task_running')
  assert.equal(s.hubPlaceholderForPhase('task_running'), '补充当前问题…')
})

test('镜端承接气泡不会被后到的结果卡挤出首屏', () => {
  const s = loadHubTurnState()
  const rows = [
    { role: 'user', msgKey: 'u1', content: '两颊外侧变化更明显' },
    { role: 'ai', msgKey: 'hub-hardware-handoff:room', content: '两颊泛红可以先做好保湿。' },
    { role: 'hub_result', msgKey: 'result', content: '检测结果卡' },
  ]
  assert.deepEqual(
    s.sliceHubCurrentRound(rows, 'hub-hardware-handoff:room').map((m) => m.msgKey),
    ['u1', 'hub-hardware-handoff:room', 'result'],
  )
})

test('全量替换时保留镜端承接气泡', () => {
  const s = loadHubTurnState()
  const full = [
    { role: 'ai', msgKey: 'hub-hardware-handoff:room', content: '两颊泛红可以先做好保湿。' },
    { role: 'user', msgKey: 'u1' },
  ]
  const incoming = [
    { role: 'user', msgKey: 'u1' },
    { role: 'ai', msgKey: 'a1' },
  ]
  const merged = s.mergeHubConversation(full, incoming)
  assert.ok(merged.some((item) => item.msgKey === 'hub-hardware-handoff:room'))
})

test('全量替换时不把同一结果卡按不同 key 再贴回去', () => {
  const s = loadHubTurnState()
  const full = [
    { role: 'hub_result', msgKey: 'hub-result-skin-analysis-t-9' },
    { role: 'user', msgKey: 'u1' },
  ]
  const incoming = [
    { role: 'hub_result', msgKey: 'hub-result-skin-analysis-skin_analysis:task:t-9' },
    { role: 'user', msgKey: 'u1' },
    { role: 'ai', msgKey: 'a1' },
  ]
  const merged = s.mergeHubConversation(full, incoming)
  assert.equal(merged.filter((item) => item.role === 'hub_result').length, 1)
  assert.equal(merged[0].msgKey, 'hub-result-skin-analysis-skin_analysis:task:t-9')
})

test('后缀补丁只更新当前窗，不丢完整时间轴', () => {
  const s = loadHubTurnState()
  const full = [
    { role: 'user', msgKey: 'u0' },
    { role: 'ai', msgKey: 'a0' },
    { role: 'hub_result', msgKey: 'r1' },
    { role: 'user', msgKey: 'u1' },
  ]
  const window = [
    { role: 'user', msgKey: 'u1', content: '追问' },
    { role: 'ai', msgKey: 'a1', content: '答' },
  ]
  const merged = s.mergeHubConversation(full, window, [{ role: 'user', msgKey: 'u1' }])
  assert.deepEqual(merged.map((m) => m.msgKey), ['u0', 'a0', 'r1', 'u1', 'a1'])
  assert.equal(merged[3].content, '追问')
})

test('结果完成进页的上一轮入口指向结果前的对话，不写进时间轴', () => {
  const s = loadHubTurnState()
  const timeline = [
    { role: 'user', msgKey: 'ask-report', sentAtMs: 1, content: '生成报告' },
    { role: 'ai', msgKey: 'ack', sentAtMs: 2, content: '好的' },
    { role: 'hub_result', msgKey: 'result-1', sentAtMs: 3, content: '报告好了', hubResultCard: { taskId: 't1', title: '7月深度报告已生成' } },
  ]
  const chrome = s.resolvePreviousRoundChrome(timeline, 't1', '7月深度报告已生成')
  assert.equal(chrome.scrollTargetMsgKey, 'ack')
  assert.equal(chrome.summary, '上一轮：7月深度报告已生成')
})
