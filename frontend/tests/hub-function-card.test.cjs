const assert = require('node:assert/strict')
const fs = require('node:fs')
const test = require('node:test')
const ts = require('typescript')

function loadHubFunctionCard() {
  const filename = require.resolve('../miniprogram/utils/hub-function-card.ts')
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

test('完成进度映射为结果卡', () => {
  const s = loadHubFunctionCard()
  const view = s.mapProgressCardToHubFunctionCard({
    kind: 'skin-diary',
    title: '肌肤日记',
    label: '肌肤日记 · 100%',
    progress: 100,
    status: 'completed',
  })
  assert.equal(view.cardKind, 'result')
  assert.equal(view.primaryAction, 'open')
  assert.equal(view.primaryLabel, '查看')
  assert.equal(view.showProgress, false)
})

test('护肤品资料整理完成后提示确认入柜', () => {
  const s = loadHubFunctionCard()
  const view = s.mapProgressCardToHubFunctionCard({
    kind: 'skincare-cabinet',
    title: '护肤品识别',
    status: 'completed',
    taskId: 'cabinet-task-1',
  })
  assert.equal(view.cardKind, 'result')
  assert.equal(view.body, '产品资料已整理完成，可查看产品信息和护肤柜状态。')
})

test('进行中映射为任务卡且带进度', () => {
  const s = loadHubFunctionCard()
  const view = s.mapProgressCardToHubFunctionCard({
    kind: 'deep-report',
    title: '深度报告',
    label: '深度报告 · 45%',
    progress: 45,
    status: 'running',
  })
  assert.equal(view.cardKind, 'task')
  assert.equal(view.primaryAction, 'progress')
  assert.equal(view.showProgress, true)
  assert.equal(view.progress, 45)
})

test('轮询进度的英文阶段信息在任务卡中显示为中文', () => {
  const view = loadHubFunctionCard().mapProgressCardToHubFunctionCard({
    kind: 'skin-diary',
    title: '肌肤日记',
    body: 'skin diary model input prepared',
    status: 'running',
    progress: 35,
    taskId: 'diary-progress-1',
  })
  assert.equal(view.body, '肌肤日记生成信息已准备完成。')
})

test('服务端刷新任务卡时不会回写英文阶段信息', () => {
  const view = loadHubFunctionCard().mapServerFunctionCard({
    card_kind: 'task',
    card_id: 'skin_diary:task:diary-server-1',
    source_kind: 'skin_diary',
    title: '肌肤日记',
    body: 'skin diary model input prepared',
    task: { task_id: 'diary-server-1', status: 'running', progress_percent: 35 },
  })
  assert.equal(view.body, '肌肤日记生成信息已准备完成。')
})

test('失败映射为可重试任务卡', () => {
  const s = loadHubFunctionCard()
  const view = s.mapProgressCardToHubFunctionCard({
    kind: 'deep-report',
    title: '深度报告',
    status: 'failed',
  })
  assert.equal(view.cardKind, 'task')
  assert.equal(view.failed, true)
  assert.equal(view.primaryAction, 'retry')
  assert.equal(view.secondaryAction, 'dismiss')
})

test('无标题的卡丢弃', () => {
  const s = loadHubFunctionCard()
  assert.equal(s.mapProgressCardToHubFunctionCard({ kind: 'skin-diary', status: 'running' }), null)
})

test('少于两个选项不产出决策卡', () => {
  const s = loadHubFunctionCard()
  assert.equal(s.mapDecisionCard({ title: '选一个', options: ['只要一个'] }), null)
  assert.equal(s.mapDecisionCard({ title: '选一个', options: [] }), null)
})

test('两个及以上选项产出决策卡', () => {
  const s = loadHubFunctionCard()
  const view = s.mapDecisionCard({
    title: '这是哪款',
    body: '选对的那瓶',
    options: ['精华 A', '精华 B'],
  })
  assert.equal(view.cardKind, 'decision')
  assert.deepEqual(view.options, [
    { optionId: '', label: '精华 A', sendText: '精华 A' },
    { optionId: '', label: '精华 B', sendText: '精华 B' },
  ])
  assert.equal(view.primaryLabel, '')
})

test('服务端决策卡映射选项和已确认状态', () => {
  const s = loadHubFunctionCard()
  const view = s.mapServerFunctionCard({
    card_kind: 'decision',
    source_kind: 'skincare_cabinet',
    card_id: 'card-1',
    title: '要加入护肤柜吗',
    body: '确认后继续',
    options: [
      { option_id: 'add', label: '加入', send_text: '帮我加入护肤柜' },
      { option_id: 'skip', label: '暂不', send_text: '暂时不用' },
    ],
    selected_option_id: 'add',
    decision_status: 'done',
  })

  assert.equal(view.cardKind, 'decision')
  assert.equal(view.sourceKind, 'skincare-cabinet')
  assert.equal(view.cardId, 'card-1')
  assert.deepEqual(view.options, [
    { optionId: 'add', label: '加入', sendText: '帮我加入护肤柜' },
    { optionId: 'skip', label: '暂不', sendText: '暂时不用' },
  ])
  assert.equal(view.selectedOptionId, 'add')
  assert.equal(view.decisionStatus, 'done')
  assert.equal(view.fromServer, true)
})

test('决策确认幂等键由卡和选项稳定生成', () => {
  const s = loadHubFunctionCard()
  assert.equal(
    s.decisionConfirmIdempotencyKey(' card-1 ', ' add '),
    'decision:card-1:add',
  )
})

test('选择决策选项后只更新选中项和决策状态', () => {
  const s = loadHubFunctionCard()
  const card = s.mapDecisionCard({
    cardId: 'card-1',
    title: '要加入护肤柜吗',
    options: [
      { optionId: 'add', label: '加入', sendText: '帮我加入护肤柜' },
      { optionId: 'skip', label: '暂不', sendText: '暂时不用' },
    ],
  })
  const selected = s.markDecisionOptionSelected(card, 'add')

  assert.notEqual(selected, card)
  assert.equal(card.selectedOptionId, '')
  assert.equal(card.decisionStatus, 'pending')
  assert.equal(selected.selectedOptionId, 'add')
  assert.equal(selected.decisionStatus, 'done')
  assert.deepEqual(selected.options, card.options)
})

test('完成卡从过程条拆到结果卡', () => {
  const s = loadHubFunctionCard()
  const views = s.mapGenerationProgressToHubFunctionCards([
    { kind: 'skin-diary', title: '肌肤日记', status: 'completed', taskId: 'd1' },
    { kind: 'deep-report', title: '深度报告', status: 'running', progress: 40 },
  ])
  const split = s.splitHubFunctionCards(views)
  assert.equal(split.processCards.length, 1)
  assert.equal(split.processCards[0].cardKind, 'task')
  assert.equal(split.resultCards.length, 1)
  assert.equal(split.resultCards[0].cardKind, 'result')
})

test('结果卡写入对话并可按同一 task 刷新', () => {
  const s = loadHubFunctionCard()
  const card = {
    ...s.mapProgressCardToHubFunctionCard({
      kind: 'skin-diary',
      title: '肌肤日记',
      status: 'completed',
      taskId: 'd1',
    }),
    fromServer: true,
  }
  const first = s.upsertHubResultMessages([], [card], 1000)
  assert.equal(first.length, 1)
  assert.equal(first[0].role, 'hub_result')
  assert.equal(first[0].msgKey, 'hub-result-skin-diary-d1')
  const updated = s.upsertHubResultMessages(first, [{ ...card, body: '已更新' }], 2000)
  assert.equal(updated.length, 1)
  assert.equal(updated[0].hubResultCard.body, '已更新')
  assert.equal(updated[0].sentAtMs, 1000)
})

test('进行中卡片写入消息流并在刷新时保持原位置', () => {
  const s = loadHubFunctionCard()
  const view = s.mapProgressCardToHubFunctionCard({
    kind: 'deep-report',
    title: '深度报告',
    status: 'running',
    progress: 20,
    taskId: 'r1',
  })
  const first = s.upsertHubProcessMessages([
    { role: 'user', msgKey: 'u1' },
    { role: 'ai', msgKey: 'a1' },
  ], [view], 1000)
  assert.deepEqual(first.map((m) => m.msgKey), ['u1', 'a1', 'hub-card-deep-report-r1'])
  const second = s.upsertHubProcessMessages([
    ...first,
    { role: 'user', msgKey: 'u2' },
  ], [{ ...view, progress: 55 }], 2000)
  assert.deepEqual(second.map((m) => m.msgKey), ['u1', 'a1', 'hub-card-deep-report-r1', 'u2'])
  assert.equal(second[2].hubFunctionCard.progress, 55)
  assert.equal(second[2].sentAtMs, 1000)
})

test('结果卡在切换新主题时折叠，且再次调用不会影响其他消息', () => {
  const s = loadHubFunctionCard()
  const card = {
    ...s.mapProgressCardToHubFunctionCard({
      kind: 'skin-diary',
      title: '今日肌肤日记',
      status: 'completed',
      taskId: 'd2',
    }),
    fromServer: true,
  }
  const messages = s.upsertHubResultMessages([
    { role: 'ai', msgKey: 'a1' },
  ], [card], 1000)
  const collapsed = s.collapseHubResultMessages([
    ...messages,
    { role: 'user', msgKey: 'u2' },
  ])
  assert.equal(collapsed[1].hubResultCollapsed, true)
  assert.equal(collapsed[2].role, 'user')
})

test('全量历史覆盖时不把进度投影结果卡贴回时间轴', () => {
  const s = loadHubFunctionCard()
  const previous = [
    { role: 'hub_result', msgKey: 'hub-result-skin-diary-d1', hubResultCard: { fromServer: false, sourceKind: 'skin-diary', taskId: 'd1' } },
    { role: 'hub_turn', msgKey: 'hub-turn-1' },
    { role: 'ai', msgKey: 'hub-hardware-handoff:room' },
    { role: 'ai', msgKey: 'old-ai' },
  ]
  const next = [
    { role: 'time', msgKey: 'time-1' },
    { role: 'user', msgKey: 'u1' },
    { role: 'ai', msgKey: 'a1' },
  ]
  const merged = s.overlayHubClientMessages(next, previous)
  assert.deepEqual(merged.map((m) => m.msgKey), [
    'u1',
    'a1',
    'hub-turn-1',
    'hub-hardware-handoff:room',
  ])
})

test('服务端禁止重试时不展示重试入口', () => {
  const view = loadHubFunctionCard().mapServerFunctionCard({
    card_kind: 'task', title: '日记失败', source_kind: 'skin_diary',
    task: { task_id: 't', status: 'failed', retryable: false },
    primary_action: { action_type: 'retry', label: '重试' },
  })
  assert.equal(view.primaryLabel, '')
  assert.equal(view.secondaryAction, 'dismiss')
})

test('服务端进度、取消操作和折叠样式保留', () => {
  const map = loadHubFunctionCard().mapServerFunctionCard
  const view = map({ card_kind: 'task', title: '日记', source_kind: 'skin_diary',
    task: { task_id: 't', status: 'running', progress_percent: 42 } })
  assert.equal(view.progress, 42)
  assert.equal(view.secondaryAction, 'cancel')
  const result = map({ card_kind: 'result', title: '日记', variant: 'result_collapsed',
    result: { result_id: 'r' } })
  assert.equal(result.cardKind, 'result')
  assert.equal(result.variant, 'result_collapsed')
})

test('服务端结果卡不依赖 completed_at', () => {
  const s = loadHubFunctionCard()
  const view = s.mapServerFunctionCard({
    card_kind: 'result',
    title: '肌肤日记已完成',
    source_kind: 'skin_diary',
    card_id: 'skin_diary:task:t-1',
    result: { result_id: 'r-1' },
  })
  assert.equal(view.cardKind, 'result')
  assert.equal(view.resultId, 'r-1')
  assert.equal(view.occurredAtMs, undefined)
})

test('已完成的任务卡即使没有结果卡也退出消息流', () => {
  const s = loadHubFunctionCard()
  const done = s.mapServerFunctionCard({
    card_kind: 'task',
    title: '肌肤日记',
    source_kind: 'skin_diary',
    card_id: 'skin_diary:task:t-1',
    task: { task_id: 't-1', status: 'completed', progress_percent: 100 },
  })
  assert.equal(s.isFinishedHubProcessCard(done), true)
  const messages = [
    { role: 'user', msgKey: 'u1' },
    { role: 'hub_card', msgKey: s.hubProcessMessageKey(done), hubFunctionCard: done },
  ]
  const durable = s.filterDurableHubHistoryMessages(messages, true)
  assert.equal(durable.some((m) => m.role === 'hub_card'), false)
  assert.deepEqual(s.filterProcessCardsCoveredByResults([done], []), [])
  const next = s.upsertHubProcessMessages(messages, [], 3)
  assert.equal(next.some((m) => m.role === 'hub_card'), false)
  const running = s.mapServerFunctionCard({
    card_kind: 'task',
    title: '肌肤日记',
    source_kind: 'skin_diary',
    card_id: 'skin_diary:task:t-1',
    task: { task_id: 't-1', status: 'running', progress_percent: 40 },
  })
  const stale = s.upsertHubProcessMessages([
    { role: 'user', msgKey: 'u1' },
    { role: 'hub_card', msgKey: s.hubProcessMessageKey(running), hubFunctionCard: { ...running, fromServer: true } },
  ], [], 4)
  assert.equal(stale.some((m) => m.role === 'hub_card'), false)
})

test('失败任务卡未点关掉前仍保留', () => {
  const s = loadHubFunctionCard()
  const failed = s.mapServerFunctionCard({
    card_kind: 'task',
    title: '肌肤日记',
    source_kind: 'skin_diary',
    task: { task_id: 't-fail', status: 'failed' },
  })
  assert.equal(s.isFinishedHubProcessCard(failed), false)
  assert.equal(s.filterProcessCardsCoveredByResults([failed], []).length, 1)
})

test('同一任务的实时卡和进度投影使用同一消息键', () => {
  const map = loadHubFunctionCard().mapServerFunctionCard
  const a = map({ card_kind: 'task', title: '报告', source_kind: 'deep_report', card_id: 'sse-1', task: { task_id: 'task-1', status: 'running' } })
  const b = map({ card_kind: 'task', title: '报告', source_kind: 'deep_report', card_id: 'sse-2', task: { task_id: 'task-1', status: 'running' } })
  assert.equal(loadHubFunctionCard().hubProcessMessageKey(a), loadHubFunctionCard().hubProcessMessageKey(b))
})

test('消息流中的不同任务不会因为来源不同而合并', () => {
  const s = loadHubFunctionCard()
  const live = s.mapProgressCardToHubFunctionCard({
    kind: 'deep-report', title: '深度报告', status: 'running', progress: 29, taskId: 't-live',
  })
  const sse = s.mapServerFunctionCard({
    card_kind: 'task',
    title: '深度报告',
    body: '正在生成深度报告，完成后可在这里查看。',
    source_kind: 'deep_report',
    card_id: 'deep_report:task:t-sse',
    task: { status: 'running', progress_percent: 0 },
  })
  const messages = [
    { role: 'hub_card', msgKey: s.hubProcessMessageKey(live), hubFunctionCard: live },
    { role: 'hub_card', msgKey: s.hubProcessMessageKey(sse), hubFunctionCard: { ...sse, fromServer: true } },
  ]
  const next = s.upsertHubProcessMessages(messages, [live, sse], 3)
  assert.equal(next.filter((m) => m.role === 'hub_card').length, 2)
  assert.equal(next[0].hubFunctionCard.progress, 29)
  assert.equal(next[1].hubFunctionCard.taskId || s.hubProcessTaskId(next[1].hubFunctionCard), 't-sse')
})

test('SSE 只有 card_id 时仍与进度卡合成一张', () => {
  const s = loadHubFunctionCard()
  const sse = s.mapServerFunctionCard({
    card_kind: 'task',
    title: '深度报告',
    body: '正在生成…',
    source_kind: 'deep_report',
    card_id: 'deep_report:task:8b5c449a',
    task: { status: 'running', progress_percent: 0 },
  })
  const live = s.mapProgressCardToHubFunctionCard({
    kind: 'deep-report',
    title: '深度报告',
    status: 'running',
    progress: 35,
    taskId: '8b5c449a',
  })
  const merged = s.dedupeHubProcessCards([sse, live])
  assert.equal(merged.length, 1)
  assert.equal(merged[0].progress, 35)
  assert.equal(s.hubProcessTaskId(sse), '8b5c449a')
  const next = s.upsertHubProcessMessages([
    { role: 'hub_card', msgKey: s.hubProcessMessageKey(sse), hubFunctionCard: { ...sse, fromServer: true } },
    { role: 'ai', msgKey: 'a1' },
  ], [sse, live], 9)
  assert.equal(next.filter((m) => m.role === 'hub_card').length, 1)
  assert.equal(next[0].hubFunctionCard.progress, 35)
})

test('同一种功能的两个真实任务分别保留', () => {
  const s = loadHubFunctionCard()
  const a = s.mapProgressCardToHubFunctionCard({
    kind: 'deep-report', title: '深度报告', status: 'running', progress: 0, taskId: 'a',
  })
  const b = s.mapProgressCardToHubFunctionCard({
    kind: 'deep-report', title: '深度报告', status: 'running', progress: 45, taskId: 'b',
  })
  const merged = s.dedupeHubProcessCards([a, b])
  assert.equal(merged.length, 2)
  assert.deepEqual(Array.from(merged, c => c.taskId), ['a', 'b'])
})

test('进度查询里的完成任务不会在进页时写成一张新结果卡', () => {
  const s = loadHubFunctionCard()
  const progress = s.mapProgressCardToHubFunctionCard({
    kind: 'skin-analysis',
    title: '肤况分析已完成',
    body: '年轻肌底好，重点控油疏通毛孔',
    status: 'completed',
    taskId: 't-now',
  })
  const next = s.upsertHubResultMessages([
    { role: 'user', msgKey: 'u1', sentAtMs: 1 },
    { role: 'ai', msgKey: 'a1', sentAtMs: 2 },
  ], [progress], 9000)
  assert.equal(next.filter((m) => m.role === 'hub_result').length, 0)
  assert.deepEqual(next.map((m) => m.msgKey), ['u1', 'a1'])
})

test('会话中完成的任务把过程卡换成结果卡，沿用原来的时间', () => {
  const s = loadHubFunctionCard()
  const running = s.mapProgressCardToHubFunctionCard({
    kind: 'deep-report', title: '深度报告', status: 'running', progress: 35, taskId: 't-1',
  })
  const done = s.mapProgressCardToHubFunctionCard({
    kind: 'deep-report', title: '深度报告', status: 'completed', taskId: 't-1',
  })
  const first = s.upsertHubProcessMessages([], [running], 1)
  const next = s.upsertHubResultMessages(first, [done], 9999)
  assert.equal(next.filter((m) => m.role === 'hub_card').length, 0)
  assert.equal(next.filter((m) => m.role === 'hub_result').length, 1)
  assert.equal(next[0].sentAtMs, 1)
  assert.equal(s.liveTaskCoveredByResults('deep-report', 't-1', [done]), true)
  assert.equal(s.liveTaskCoveredByResults('deep-report', 't-2', [done]), false)
})

test('进度查询卡插在结果卡后面时也会被收掉', () => {
  const s = loadHubFunctionCard()
  const running = s.mapProgressCardToHubFunctionCard({
    kind: 'deep-report', title: '深度报告', status: 'running', progress: 35, taskId: 't-9',
  })
  const done = s.mapProgressCardToHubFunctionCard({
    kind: 'deep-report', title: '深度报告', status: 'completed', taskId: 't-9',
  })
  const messages = [
    { role: 'hub_result', msgKey: s.hubResultMessageKey(done), hubResultCard: done },
    { role: 'hub_card', msgKey: 'stale', hubFunctionCard: running },
  ]
  const next = s.dropHubProcessMessagesCoveredByResults(messages)
  assert.equal(next.length, 1)
  assert.equal(next[0].role, 'hub_result')
})

test('历史回放去掉已覆盖的过程卡，保留结果卡', () => {
  const s = loadHubFunctionCard()
  const running = s.mapProgressCardToHubFunctionCard({
    kind: 'deep-report', title: '深度报告', status: 'running', taskId: 't-9',
  })
  const done = s.mapProgressCardToHubFunctionCard({
    kind: 'deep-report', title: '深度报告', status: 'completed', taskId: 't-9',
  })
  const messages = [
    { role: 'user', msgKey: 'u1' },
    { role: 'hub_card', msgKey: s.hubProcessMessageKey(running), hubFunctionCard: running },
    { role: 'hub_result', msgKey: s.hubResultMessageKey(done), hubResultCard: done },
  ]
  const durable = s.filterDurableHubHistoryMessages(messages, false)
  assert.equal(durable.some((m) => m.role === 'hub_card'), false)
  assert.equal(durable.some((m) => m.role === 'hub_result'), true)
})

test('新决策卡追加到当前轮，不被旧任务卡拉回历史位置', () => {
  const s = loadHubFunctionCard()
  const old = s.mapServerFunctionCard({ card_kind: 'task', title: '旧任务', card_id: 'old', task: { task_id: 'old-task' } })
  const decision = s.mapServerFunctionCard({
    card_kind: 'decision', title: '要继续整理这款产品吗？', card_id: 'research',
    options: [{ option_id: 'yes', label: '继续调研' }, { option_id: 'no', label: '暂时不要' }],
  })
  const messages = [
    { role: 'hub_card', msgKey: s.hubProcessMessageKey(old), sentAtMs: 1, hubFunctionCard: old },
    { role: 'user', msgKey: 'current-question', sentAtMs: 2 },
    { role: 'ai', msgKey: 'current-answer', sentAtMs: 3 },
  ]
  const next = s.upsertHubProcessMessages(messages, [old, decision], 4)
  assert.deepEqual(next.map(m => m.msgKey), [messages[0].msgKey, 'current-question', 'current-answer', s.hubProcessMessageKey(decision)])
  assert.deepEqual(s.upsertHubProcessMessages(next, [old, decision], 5), next)
})

test('同一肤况分析的 card_id 与 task_id 投影合并为一张结果卡', () => {
  const s = loadHubFunctionCard()
  const history = s.mapServerFunctionCard({
    card_kind: 'result',
    title: '肤况分析已完成',
    body: '年轻底子好，分区控油保湿',
    source_kind: 'skin_analysis',
    card_id: 'skin_analysis:task:t-9',
    task: { task_id: 't-9' },
  })
  const preamble = s.mapProgressCardToHubFunctionCard({
    kind: 'skin-analysis',
    title: '肤况分析已完成',
    body: '年轻底子好、控油疏通毛孔',
    status: 'completed',
    taskId: 't-9',
  })
  const first = s.upsertHubResultMessages([], [history], 1000)
  const next = s.upsertHubResultMessages(first, [preamble], 2000)
  assert.equal(next.filter((m) => m.role === 'hub_result').length, 1)
  assert.equal(next[0].sentAtMs, 1000)
  assert.equal(next[0].msgKey, first[0].msgKey)
})

test('历史回放不再把客户端结果卡按不同 key 贴回去', () => {
  const s = loadHubFunctionCard()
  const server = s.mapServerFunctionCard({
    card_kind: 'result',
    title: '肤况分析已完成',
    source_kind: 'skin_analysis',
    card_id: 'skin_analysis:task:t-9',
    task: { task_id: 't-9' },
  })
  const client = s.mapProgressCardToHubFunctionCard({
    kind: 'skin-analysis',
    title: '肤况分析已完成',
    status: 'completed',
    taskId: 't-9',
  })
  const previous = [{
    role: 'hub_result',
    msgKey: s.hubResultMessageKey(client),
    hubResultCard: client,
  }]
  const next = [{
    role: 'hub_result',
    msgKey: s.hubResultMessageKey(server),
    hubResultCard: server,
  }]
  const merged = s.overlayHubClientMessages(next, previous)
  assert.equal(merged.filter((m) => m.role === 'hub_result').length, 1)
})

test('无稳定 id 的进度投影不会覆盖另一种真实结果卡', () => {
  const s = loadHubFunctionCard()
  const existing = s.mapProgressCardToHubFunctionCard({
    kind: 'skin-analysis',
    title: '肤况分析已完成',
    body: '年轻底子好，分区控油保湿',
    status: 'completed',
    taskId: 't-old',
  })
  const latest = s.mapProgressCardToHubFunctionCard({
    kind: 'skin-analysis',
    title: '肤况分析已完成',
    body: '年轻肌底好，重点控油疏通毛孔',
    status: 'completed',
  })
  const first = s.upsertHubResultMessages([], [{ ...existing, fromServer: true }], 1000)
  const next = s.upsertHubResultMessages(first, [latest], 5000)
  assert.equal(next.filter((m) => m.role === 'hub_result').length, 1)
  assert.equal(next[0].sentAtMs, 1000)
  assert.equal(next[0].hubResultCard.body, '年轻底子好，分区控油保湿')
  assert.equal(next[0].hubResultCard.taskId, 't-old')
})

test('同一窗口同一种结果卡只保留内容更完整的一张', () => {
  const s = loadHubFunctionCard()
  const thin = s.mapProgressCardToHubFunctionCard({
    kind: 'skin-analysis', title: '肤况分析已完成', body: '年轻底子好，重点控油淡印修护', status: 'completed', taskId: 'a',
  })
  const rich = s.mapProgressCardToHubFunctionCard({
    kind: 'skin-analysis', title: '肤况分析已完成', body: '年轻底子好，分区控油保湿', status: 'completed', taskId: 'b',
  })
  const diary = s.mapProgressCardToHubFunctionCard({
    kind: 'skin-diary', title: '肌肤日记', status: 'completed', taskId: 'd1',
  })
  const visible = s.keepLatestHubResultPerKind([
    { role: 'hub_result', msgKey: 'hub-result-skin-analysis-a', hubResultCard: thin },
    {
      role: 'hub_result',
      msgKey: 'hub-result-skin-analysis-b',
      hubResultCard: { ...rich, skinAnalysisDetail: { content: '详', results: [], advice: '护理' } },
    },
    { role: 'hub_result', msgKey: 'hub-result-skin-diary-d1', hubResultCard: diary },
    { role: 'hub_result', msgKey: 'hub-result-skin-analysis-c', hubResultCard: thin },
  ])
  assert.deepEqual(visible.map((m) => m.msgKey), [
    'hub-result-skin-analysis-b',
    'hub-result-skin-diary-d1',
  ])
})

test('日常进页首屏不展示已读结果卡', () => {
  const s = loadHubFunctionCard()
  const done = s.mapProgressCardToHubFunctionCard({
    kind: 'deep-report', title: '深度报告已完成', status: 'completed', taskId: 't1',
  })
  const timeline = [
    { role: 'user', msgKey: 'u0', sentAtMs: 1 },
    { role: 'hub_result', msgKey: 'hub-result-deep-report-t1', sentAtMs: 2, hubResultCard: done },
    { role: 'ai', msgKey: 'hub-hardware-handoff:room', sentAtMs: 3 },
  ]
  const daily = s.selectHubFirstScreenMessages({
    timeline,
    currentRound: timeline.slice(1),
    viewingHistory: false,
    entryState: 'daily',
    unreadTaskId: '',
    viewedTaskIds: ['t1'],
    entryBoundaryMs: 10,
  })
  assert.deepEqual(daily.map((m) => m.msgKey), ['hub-hardware-handoff:room'])
  const greeting = s.selectHubFirstScreenMessages({
    timeline,
    currentRound: [
      ...timeline.slice(1),
      { role: 'ai', msgKey: 'hub-daily-greeting', sentAtMs: 1 },
    ],
    viewingHistory: false,
    entryState: 'daily',
    unreadTaskId: '',
    viewedTaskIds: ['t1'],
    entryBoundaryMs: 10,
  })
  assert.deepEqual(greeting.map((m) => m.msgKey), ['hub-hardware-handoff:room', 'hub-daily-greeting'])
})

test('未读结果完成进页不把历史结果卡放到首屏，历史查看保留全部对话', () => {
  const s = loadHubFunctionCard()
  const a = s.mapProgressCardToHubFunctionCard({
    kind: 'skin-analysis', title: '肤况分析已完成', body: '一', status: 'completed', taskId: 'a',
  })
  const b = s.mapProgressCardToHubFunctionCard({
    kind: 'skin-analysis', title: '肤况分析已完成', body: '二', status: 'completed', taskId: 'b',
  })
  const timeline = [
    { role: 'user', msgKey: 'u0', sentAtMs: 1 },
    { role: 'hub_result', msgKey: 'hub-result-skin-analysis-a', sentAtMs: 2, hubResultCard: a },
    { role: 'hub_result', msgKey: 'hub-result-skin-analysis-b', sentAtMs: 3, hubResultCard: b },
  ]
  const ready = s.selectHubFirstScreenMessages({
    timeline,
    currentRound: timeline.slice(2),
    viewingHistory: false,
    entryState: 'result_ready',
    unreadTaskId: 'b',
    viewedTaskIds: [],
    entryBoundaryMs: 10,
  })
  assert.equal(ready.length, 0)
  const history = s.selectHubFirstScreenMessages({
    timeline,
    currentRound: timeline,
    viewingHistory: true,
    entryState: 'daily',
    unreadTaskId: '',
    viewedTaskIds: ['b'],
    entryBoundaryMs: 0,
  })
  assert.equal(history.length, 3)
})

test('中枢首屏保留本轮流式续句，即使没有 sentAtMs', () => {
  const s = loadHubFunctionCard()
  const currentRound = [
    { role: 'user', msgKey: 'u-live', sentAtMs: 20 },
    { role: 'ai', msgKey: 'ai-opener', sentAtMs: 21 },
    { role: 'ai', msgKey: 'ai-follow' },
  ]
  const visible = s.selectHubFirstScreenMessages({
    timeline: currentRound,
    currentRound,
    viewingHistory: false,
    entryState: 'daily',
    unreadTaskId: '',
    viewedTaskIds: [],
    entryBoundaryMs: 10,
  })
  assert.deepEqual(visible.map((m) => m.msgKey), ['u-live', 'ai-opener', 'ai-follow'])
})

test('有revision的任务卡接收本地进度动画，原消息位置和服务端语义保留', () => {
  const s = loadHubFunctionCard()
  const server = s.mapServerFunctionCard({
    card_kind: 'task', card_id: 'task:t-animation', source_kind: 'deep_report',
    revision: 3, title: '深度报告', body: '正在生成',
    task: { task_id: 't-animation', status: 'active', progress_percent: 0 },
    secondary_action: null,
  })
  const projection = progress => s.mapProgressCardToHubFunctionCard({
    kind: 'deep-report', title: '深度报告', taskId: 't-animation', status: 'progress', progress,
  })
  let messages = s.upsertHubProcessMessages([], [server], 1000)
  for (const progress of [2, 5, 8, 35]) {
    const merged = s.dedupeHubProcessCards([server, projection(progress)])
    messages = s.upsertHubProcessMessages(messages, merged, 2000)
    assert.equal(messages.length, 1)
    assert.equal(messages[0].hubFunctionCard.progress, progress)
    assert.equal(messages[0].hubFunctionCard.revision, 3)
    assert.equal(messages[0].hubFunctionCard.secondaryLabel, '')
    assert.equal(messages[0].hubFunctionCard.body, '正在生成')
    assert.equal(messages[0].sentAtMs, 1000)
  }
})

test('旧版本进度不得覆盖新状态，失败/完成任务不被动画恢复', () => {
  const s = loadHubFunctionCard()
  const card = (revision, status, progress) => s.mapServerFunctionCard({
    card_kind: 'task', card_id: 'task:t', source_kind: 'skin_diary', title: '肌肤日记',
    revision, task: { task_id: 't', status, progress_percent: progress },
  })
  const running = card(4, 'active', 10)
  assert.equal(s.dedupeHubProcessCards([running, card(3, 'active', 80)])[0].progress, 10)
  const local = s.mapProgressCardToHubFunctionCard({ kind: 'skin-diary', taskId: 't', title: '日记', status: 'progress', progress: 90 })
  for (const status of ['failed', 'cancelled', 'completed']) {
    for (const cards of [[card(5, status, 0), local], [local, card(5, status, 0)]]) {
      const merged = s.dedupeHubProcessCards(cards)[0]
      assert.equal(merged.showProgress, false)
      assert.equal(merged.revision, 5)
      assert.equal(merged.progress, 0)
    }
  }
})
