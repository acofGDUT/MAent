const assert = require('node:assert/strict')
const fs = require('node:fs')
const test = require('node:test')
const ts = require('typescript')

function loadPageMethods() {
  const file = require.resolve('../miniprogram/pages/chat-detail/session-page.ts')
  const source = ts.createSourceFile(file, fs.readFileSync(file, 'utf8'), ts.ScriptTarget.Latest, true)
  const names = new Set(['onHubDecisionOptionTap', '_confirmHubDecisionAfterResponse'])
  const methods = []
  function visit(node) {
    if (ts.isMethodDeclaration(node) && names.has(node.name.getText(source))) methods.push(node.getText(source))
    ts.forEachChild(node, visit)
  }
  visit(source)
  const js = ts.transpileModule(`const page = {${methods.join(',')}}`, {
    compilerOptions: { target: ts.ScriptTarget.ES2020 },
  }).outputText
  return new Function('decisionConfirmIdempotencyKey', 'markDecisionOptionSelected', `${js}; return page`)(
    (card, option) => `decision:${card}:${option}`,
    (card, option) => ({ ...card, selectedOptionId: option, decisionStatus: 'done' }),
  )
}

function harness(send) {
  return {
    ...loadPageMethods(),
    data: { messages: [{ msgKey: 'm1', hubFunctionCard: {
      cardKind: 'decision', cardId: 'c1', decisionStatus: 'pending',
      options: [{ optionId: 'skip' }, { optionId: 'add' }],
    } }] },
    setData(patch) { Object.assign(this.data, patch) },
    computeInputCanSend: () => true,
    _hubWorkingMessages() { return this.data.messages },
    _setMessages(messages) { this.data.messages = messages },
    _rememberServerHubCard(card) { this.remembered = card },
    sendGenieTextMessage: send,
  }
}
const event = { currentTarget: { dataset: { cardId: 'c1', optionId: 'skip', text: '先不用' } } }

test('离线预检返回后保持待选择，能够再次提交相同幂等键', async () => {
  const sent = []
  const page = harness(async (_text, options) => { sent.push(options) })
  await page.onHubDecisionOptionTap(event)
  assert.equal(page.data.messages[0].hubFunctionCard.decisionStatus, 'pending')
  assert.equal(page.remembered, undefined)
  await page.onHubDecisionOptionTap(event)
  assert.equal(sent.length, 2)
  assert.equal(sent[0].idempotencyKey, sent[1].idempotencyKey)
})

test('等待网络预检期间重复点击只提交一次，异常后解锁', async () => {
  let rejectSend
  let calls = 0
  const page = harness(() => { calls++; return new Promise((_resolve, reject) => { rejectSend = reject }) })
  const first = page.onHubDecisionOptionTap(event)
  await page.onHubDecisionOptionTap(event)
  assert.equal(calls, 1)
  rejectSend(new Error('offline'))
  await assert.rejects(first, /offline/)
  assert.equal(page._hubDecisionSubmitting, false)
  assert.equal(page.data.messages[0].hubFunctionCard.decisionStatus, 'pending')
})

test('收到响应才确认，已确认的卡不再触发请求', async () => {
  let calls = 0
  const page = harness(async () => { calls++ })
  page._confirmHubDecisionAfterResponse('c1', 'skip')
  assert.equal(page.remembered.selectedOptionId, 'skip')
  assert.equal(page.data.messages.some((m) => m.hubFunctionCard?.cardId === 'c1'), false)
  await page.onHubDecisionOptionTap(event)
  assert.equal(calls, 0)
})

test('非法选项不会发请求或确认', async () => {
  let calls = 0
  const page = harness(async () => { calls++ })
  await page.onHubDecisionOptionTap({ currentTarget: { dataset: { ...event.currentTarget.dataset, optionId: 'invalid' } } })
  page._confirmHubDecisionAfterResponse('c1', 'invalid')
  assert.equal(calls, 0)
  assert.equal(page.remembered, undefined)
})

test('缺少卡片或选项身份时不降级成普通文字发送', async () => {
  let calls = 0
  const page = harness(async () => { calls++ })
  await page.onHubDecisionOptionTap({
    currentTarget: { dataset: { cardId: '', optionId: '', text: '加入护肤柜' } },
  })
  assert.equal(calls, 0)
})
