/**
 * SSE 解析器独立测试脚本
 *
 * 用途：在 Node.js 环境验证 parseAndEmitSse + createAiProtocolStream 的正确性，
 *       排查 SSE 解析层是否有导致首 token 延迟的 bug。
 *
 * 运行方式（已移出 miniprogram，避免打进小程序包）：
 *   在仓库根目录：npx ts-node --project tsconfig.json scripts/sse-parser-test.ts
 *
 * 若无 ts-node，可直接复制关键函数到浏览器 console 中测试。
 */

declare const process: {
  exit(code?: number): void
}

// ══════════════════════════════════════════════════════════════════════
// 从 api/chat.ts 复制的 parseAndEmitSse（去除外部依赖）
// ══════════════════════════════════════════════════════════════════════

function parseAndEmitSse(
  buffer: string,
  onData: (chunk: string) => void,
  onDone: () => void,
): string {
  let buf = String(buffer).replace(/\r\n/g, '\n')
  const parts = buf.split('\n\n')
  const tail = parts.pop() || ''
  for (const part of parts) {
    const lines = part.split('\n')
    let eventName = ''
    for (const raw of lines) {
      const line = raw.trimEnd()
      if (!line) continue
      if (line.startsWith('event:')) {
        eventName = line.slice('event:'.length).trim()
        continue
      }
      if (line.startsWith('data:')) {
        const data = line.slice('data:'.length).trimStart()
        if (data === '[DONE]' || eventName === 'done') {
          onDone()
          continue
        }
        onData(data)
      }
    }
  }
  return tail
}

// ══════════════════════════════════════════════════════════════════════
// 从 utils/ai-protocol-stream.ts 复制的 Think 剥离器
// ══════════════════════════════════════════════════════════════════════

const THINK_OPEN = '<think>'
const THINK_CLOSE = '</think>'
const REDACTED_THINK_OPEN = '<redacted_thinking>'
const REDACTED_THINK_CLOSE = '</redacted_thinking>'
const REASONING_OPEN = '<reasoning>'
const REASONING_CLOSE = '</reasoning>'
const THINK_TAIL_KEEP = 24

function createIncrementalThinkStripper() {
  let buf = ''
  let inside = false
  let closeTag = ''

  function feed(chunk: string, final: boolean): string {
    buf += chunk
    let out = ''

    while (buf.length) {
      if (!inside) {
        const low = buf.toLowerCase()
        const i1 = low.indexOf(THINK_OPEN)
        const i1b = low.indexOf(REDACTED_THINK_OPEN)
        const i2 = low.indexOf(REASONING_OPEN)
        type Cand = { idx: number; len: number; close: string }
        const cands: Cand[] = []
        if (i1 !== -1) cands.push({ idx: i1, len: THINK_OPEN.length, close: THINK_CLOSE })
        if (i1b !== -1) cands.push({ idx: i1b, len: REDACTED_THINK_OPEN.length, close: REDACTED_THINK_CLOSE })
        if (i2 !== -1) cands.push({ idx: i2, len: REASONING_OPEN.length, close: REASONING_CLOSE })
        cands.sort((a, b) => a.idx - b.idx)

        if (cands.length === 0) {
          if (!final && buf.length > THINK_TAIL_KEEP) {
            const emitLen = buf.length - THINK_TAIL_KEEP
            out += buf.slice(0, emitLen)
            buf = buf.slice(emitLen)
          } else if (final) {
            out += buf
            buf = ''
          }
          break
        }

        const pick = cands[0]
        out += buf.slice(0, pick.idx)
        buf = buf.slice(pick.idx + pick.len)
        inside = true
        closeTag = pick.close
        continue
      }

      const low = buf.toLowerCase()
      const cIdx = low.indexOf(closeTag.toLowerCase())
      if (cIdx === -1) {
        if (final) {
          buf = ''
          inside = false
          closeTag = ''
        }
        break
      }
      buf = buf.slice(cIdx + closeTag.length)
      inside = false
      closeTag = ''
    }

    return out
  }

  function reset() {
    buf = ''
    inside = false
    closeTag = ''
  }

  return { feed, reset, isInside: () => inside }
}

// ══════════════════════════════════════════════════════════════════════
// Markdown 清洗（简化版）
// ══════════════════════════════════════════════════════════════════════

function stripMarkdownEmphasisForDisplay(s: string): string {
  if (!s) return ''
  let t = String(s)
  let prev = ''
  while (t !== prev) { prev = t; t = t.replace(/\*\*([\s\S]*?)\*\*/g, '$1') }
  t = t.replace(/\*\*/g, '')
  return t
}

// ══════════════════════════════════════════════════════════════════════
// 简化的 AI Protocol Stream（仅核心流程，无打字机）
// ══════════════════════════════════════════════════════════════════════

const MARK_CHAT = '[CHAT]'
const MARK_TOOL = '[TOOL]'
const MARK_NEED = '[NEED_TOOL]'
const MARKS = [MARK_CHAT, MARK_TOOL, MARK_NEED]

function calcKeepSuffixLen(s: string): number {
  const maxCheck = Math.min(20, s.length)
  let keep = 0
  for (const mark of MARKS) {
    const maxPrefix = Math.min(mark.length - 1, maxCheck)
    for (let l = maxPrefix; l >= 1; l--) {
      if (s.endsWith(mark.slice(0, l))) { keep = Math.max(keep, l); break }
    }
  }
  return keep
}

interface StreamMessage {
  role: string
  msgKey: string
  content: string
}

function simulateAiProtocolStream() {
  const messages: StreamMessage[] = [{ role: 'ai', msgKey: 'ai-1', content: '' }]
  let current = messages[0]
  let raw = ''
  let skipNeedDigits = false
  const thinkStrip = createIncrementalThinkStripper()
  let outputContent = ''
  let thinkEvents: string[] = []

  function processChunk(str: string, final: boolean) {
    raw += thinkStrip.feed(String(str ?? ''), final)

    if (thinkStrip.isInside() && thinkEvents[thinkEvents.length - 1] !== 'enter') {
      thinkEvents.push('enter')
    } else if (!thinkStrip.isInside() && thinkEvents[thinkEvents.length - 1] === 'enter') {
      thinkEvents.push('exit')
    }

    if (skipNeedDigits) {
      raw = raw.replace(/^\d+/, '')
      if (!/^\d/.test(raw)) skipNeedDigits = false
    }

    const keepLen = final ? 0 : calcKeepSuffixLen(raw)
    const processable = keepLen > 0 ? raw.slice(0, raw.length - keepLen) : raw
    raw = keepLen > 0 ? raw.slice(raw.length - keepLen) : ''

    let i = 0
    while (i < processable.length) {
      if (processable.startsWith(MARK_CHAT, i)) {
        if (messages[0]) current = messages[0]
        i += MARK_CHAT.length
        continue
      }
      if (processable.startsWith(MARK_TOOL, i)) {
        if (!current.content.trim()) { i += MARK_TOOL.length; continue }
        const m: StreamMessage = { role: 'ai', msgKey: `ai-${messages.length + 1}`, content: '' }
        messages.push(m)
        current = m
        i += MARK_TOOL.length
        continue
      }
      if (processable.startsWith(MARK_NEED, i)) {
        i += MARK_NEED.length
        skipNeedDigits = true
        continue
      }
      const next = processable.indexOf('[', i)
      const end = next === -1 ? processable.length : next
      const text = processable.slice(i, end)
      if (text) {
        outputContent += stripMarkdownEmphasisForDisplay(text)
        current.content += stripMarkdownEmphasisForDisplay(text)
      }
      i = end
    }
  }

  function finalize() {
    processChunk('', true)
  }

  return {
    feed: (chunk: string) => processChunk(chunk, false),
    flush: () => finalize(),
    getOutput: () => outputContent,
    getMessages: () => messages,
    getThinkEvents: () => thinkEvents,
  }
}

// ══════════════════════════════════════════════════════════════════════
// 测试用例
// ══════════════════════════════════════════════════════════════════════

let passed = 0
let failed = 0

function test(name: string, fn: () => void) {
  try {
    fn()
    passed++
    console.log(`  ✅ ${name}`)
  } catch (e) {
    failed++
    console.log(`  ❌ ${name}`)
    console.log(`     ${e}`)
  }
}

function assert(cond: boolean, msg: string) {
  if (!cond) throw new Error(msg)
}

function assertEq<T>(a: T, b: T, msg: string) {
  if (a !== b) throw new Error(`${msg}: expected "${b}", got "${a}"`)
}

// ── parseAndEmitSse 测试 ──────────────────────────────────────────────

console.log('\n📋 parseAndEmitSse 测试')
console.log('────────────────────────')

test('标准 SSE event 解析', () => {
  const events: string[] = []
  const tail = parseAndEmitSse(
    'data: hello\n\n',
    (d) => events.push(d),
    () => {},
  )
  assertEq(events.length, 1, '事件数')
  assertEq(events[0], 'hello', '事件内容')
  assertEq(tail, '', '剩余 buffer')
})

test('多个 SSE event', () => {
  const events: string[] = []
  const tail = parseAndEmitSse(
    'data: first\n\ndata: second\n\ndata: third\n\n',
    (d) => events.push(d),
    () => {},
  )
  assertEq(events.length, 3, '事件数')
  assertEq(events.join(','), 'first,second,third', '事件内容')
  assertEq(tail, '', '剩余 buffer')
})

test('不完整 SSE event — 无 \\n\\n 结尾', () => {
  const events: string[] = []
  const tail = parseAndEmitSse(
    'data: partial\n',
    (d) => events.push(d),
    () => {},
  )
  assertEq(events.length, 0, '不应触发事件')
  assertEq(tail, 'data: partial\n', '应保留在原 buffer')
})

test('分 chunk 到达 — 模拟 TCP 拆包', () => {
  const events: string[] = []
  // 第 1 个 chunk: 不完整
  let buf = parseAndEmitSse('data: hell', (d) => events.push(d), () => {})
  assertEq(events.length, 0, '第 1 chunk 无事件')
  // 第 2 个 chunk: 补全
  buf = parseAndEmitSse(buf + 'o world\n\n', (d) => events.push(d), () => {})
  assertEq(events.length, 1, '第 2 chunk 触发事件')
  assertEq(events[0], 'hello world', '事件内容')
  assertEq(buf, '', 'buffer 清空')
})

test('[DONE] 结束标记', () => {
  let doneCalled = false
  const events: string[] = []
  parseAndEmitSse(
    'data: some text\n\ndata: [DONE]\n\n',
    (d) => events.push(d),
    () => { doneCalled = true },
  )
  assertEq(events.length, 1, '只触发 1 个 data 事件')
  assertEq(events[0], 'some text', '[DONE] 不应出现在事件中')
  assert(doneCalled, '应触发 done 回调')
})

test('event: done 结束标记', () => {
  let doneCalled = false
  const events: string[] = []
  parseAndEmitSse(
    'data: msg1\n\nevent: done\ndata: [DONE]\n\n',
    (d) => events.push(d),
    () => { doneCalled = true },
  )
  assertEq(events.length, 1, '只触发 1 个 data 事件')
  assert(doneCalled, '应触发 done 回调')
})

test('\\r\\n 换行符标准化', () => {
  const events: string[] = []
  parseAndEmitSse(
    'data: hello\r\n\r\n',
    (d) => events.push(d),
    () => {},
  )
  assertEq(events.length, 1, '事件数')
  assertEq(events[0], 'hello', '事件内容')
})

test('空 chunk', () => {
  const events: string[] = []
  const tail = parseAndEmitSse('', (d) => events.push(d), () => {})
  assertEq(events.length, 0, '无事件')
  assertEq(tail, '', 'buffer 为空')
})

test('event: analysisId — 在 parseAndEmitSse 层会触发 onData', () => {
  // 注意：parseAndEmitSse 本身不区分 event 类型，
  // analysisId 的过滤是在 sendMessageStream 的 onAnalysisId 回调中处理的，
  // 不在 parseAndEmitSse 函数内
  const events: string[] = []
  parseAndEmitSse(
    'event: analysisId\ndata: abc123\n\n',
    (d) => events.push(d),
    () => {},
  )
  assertEq(events.length, 1, 'parseAndEmitSse 层会将 analysisId 也传给 onData')
  assertEq(events[0], 'abc123', '数据内容正确')
})

// ── createIncrementalThinkStripper 测试 ───────────────────────────────

console.log('\n📋 createIncrementalThinkStripper 测试')
console.log('─────────────────────────────────────')

test('无 think 标签的纯文本直接通过', () => {
  const s = createIncrementalThinkStripper()
  assertEq(s.feed('hello world', true), 'hello world', '全部输出')
  assertEq(s.feed('', true), '', '无剩余')
})

test('<think> 块被完全剥离', () => {
  const s = createIncrementalThinkStripper()
  const out = s.feed('before <think>internal reasoning</think> after', true)
  assertEq(out, 'before  after', 'think 块被移除')
  assert(!s.isInside(), '不处于 think 内')
})

test('<think> 跨 chunk 正确剥离', () => {
  const s = createIncrementalThinkStripper()
  // THINK_TAIL_KEEP=24：为防止 <think> 跨 chunk 切断，任一 chunk 若 <24 字节
  // 且未发现 think 标签，会被整体暂存。这是刻意设计，但也意味着短 chunk 会被缓冲。
  let out = s.feed('start <thin', false)
  // 'start <thin' 只有 11 字节 < 24，且不以 <think> 开头，整段被暂存
  assertEq(out, '', '短 chunk 被 THINK_TAIL_KEEP 暂存（11 < 24）')
  assert(!s.isInside(), '尚未进入 think')

  out = s.feed('k>hidden content</think> visible end of test padding to exceed 24 bytes', true)
  assert(!s.isInside(), '已退出 think')
  assert(!out.includes('hidden content'), '思考内容被移除')
  assert(out.includes('start'), '起始文本最终出现')
  assert(out.includes('visible'), '后续文本出现')
})

test('<reasoning> 标签也被剥离', () => {
  const s = createIncrementalThinkStripper()
  const out = s.feed('text <reasoning>step by step</reasoning> more text', true)
  assert(!out.includes('step by step'), '推理内容被移除')
  assert(out.includes('text'), '保留前文')
  assert(out.includes('more text'), '保留后文')
})

test('<redacted_thinking> 标签也被剥离', () => {
  const s = createIncrementalThinkStripper()
  const out = s.feed('x <redacted_thinking>secret</redacted_thinking> y', true)
  assert(!out.includes('secret'), 'redacted 内容被移除')
  assert(out.includes('x'), '保留前文')
  assert(out.includes('y'), '保留后文')
})

test('isInside() 正确反映状态', () => {
  const s = createIncrementalThinkStripper()
  assert(!s.isInside(), '初始状态为 false')
  s.feed('<think>', false)
  assert(s.isInside(), '进入 think 后为 true')
  s.feed('content', false)
  assert(s.isInside(), '思考中持续为 true')
  s.feed('</think>', false)
  assert(!s.isInside(), '退出 think 后为 false')
})

// ── AI Protocol Stream 集成测试 ───────────────────────────────────────

console.log('\n📋 AI Protocol Stream 集成测试')
console.log('──────────────────────────────')

test('[CHAT] 标记切换到首气泡', () => {
  const stream = simulateAiProtocolStream()
  stream.feed('[CHAT]你好，我是魔镜')
  stream.flush()
  const msgs = stream.getMessages()
  assertEq(msgs.length, 1, '只有 1 条消息')
  assertEq(msgs[0].content, '你好，我是魔镜', '内容正确')
})

test('think 块内内容不输出到最终结果', () => {
  const stream = simulateAiProtocolStream()
  stream.feed('[CHAT]')
  stream.feed('<think>让我想想...</think>')
  stream.feed('这是给你的回复')
  stream.flush()
  const output = stream.getOutput()
  assert(!output.includes('让我想想'), '思考内容不出现在输出中')
  assert(output.includes('这是给你的回复'), '正文出现在输出中')
})

test('Markdown 粗体被清洗', () => {
  const stream = simulateAiProtocolStream()
  stream.feed('[CHAT]这是**重点**内容')
  stream.flush()
  const output = stream.getOutput()
  assert(!output.includes('**'), '粗体标记被移除')
  assert(output.includes('重点'), '内容保留')
})

test('模拟真实后端 SSE 流：先 think 后正文', () => {
  const stream = simulateAiProtocolStream()

  // 第1个 SSE event: [CHAT] + <think>开始
  stream.feed('[CHAT]<think>')

  // 第2个 SSE event: think 内容 (被抑制)
  stream.feed('用户问的是肤质问题，需要分析...')

  // 第3个 SSE event: think 结束 + 正文开始
  stream.feed('</think>您好！根据')

  // 第4个 SSE event: 正文继续
  stream.feed('您的肤质检测结果')
  stream.flush()

  const output = stream.getOutput()
  assert(!output.includes('用户问的是肤质问题'), 'think 内容被剥离')
  assert(output.includes('您好！根据您的肤质检测结果'), '正文完整输出')
  assertEq(stream.getThinkEvents().length, 2, '有 enter 和 exit 事件')
  assertEq(stream.getThinkEvents()[0], 'enter', '先 enter')
  assertEq(stream.getThinkEvents()[1], 'exit', '后 exit')
})

test('⚠️ THINK_TAIL_KEEP 缓冲效应：短 chunk 会被暂存直到累计 > 24 字节', () => {
  // 这是一个重要发现：createIncrementalThinkStripper 的 THINK_TAIL_KEEP=24
  // 机制会暂存所有 <24 字节的非 think 内容，直到累计超过阈值或流结束。
  //
  // 数据以 24 字符为窗口逐批释放：每次超过阈值时，仅释放超出部分，
  // 末尾 24 字符继续保留作为"安全缓冲"防止 <think> 标签被切断。
  // 在真实场景中，SSE chunk 通常远超 24 字节，影响很小；
  // 但如果后端分片极小（如逐字发送），内容会阶段性延迟。
  const stream = simulateAiProtocolStream()

  // 首 chunk: '[CHAT]' (6 字节) — think stripper 暂存（6 < 24）
  stream.feed('[CHAT]')
  assertEq(stream.getOutput(), '', '6 字节被 THINK_TAIL_KEEP 暂存')

  // 第二 chunk: '你好' (6 字节) — 累计 8 字节 < 24，继续暂存
  stream.feed('你好')
  assertEq(stream.getOutput(), '', '累计 8 字节仍 < 24，继续暂存')

  // 第三 chunk: 加上后累计 30 字节 > 24，释放前 6 字节 ([CHAT])，保留后 24 字节
  stream.feed('，我是魔镜精灵！很高兴为您服务，请稍等片刻。')
  // 只释放了 [CHAT]（被协议层消耗），正文 24 字节仍在 think stripper 暂存中
  assertEq(stream.getOutput(), '', '仅 [CHAT] 被释放并被协议层消耗，正文仍在缓冲区')

  // 第四 chunk: 继续填充以推动下一批 24 字节释放
  stream.feed('继续填充文本以推动缓冲区释放更多内容1234567890')
  // 正文（你好...）终于被释放
  assert(stream.getOutput().includes('你好'), '正文在第四 chunk 后被释放')

  stream.flush()
  assert(stream.getOutput().includes('你好'), '最终输出包含所有正文')
  assertEq(stream.getOutput().includes('[CHAT]'), false, '[CHAT] 标记不出现')
})

test('THINK_TAIL_KEEP 在 final=true 时立刻释放所有内容', () => {
  const stream = simulateAiProtocolStream()
  stream.feed('[CHAT]')
  stream.feed('你好')
  // 目前累计 12 字节 < 24，内容暂存中
  assertEq(stream.getOutput(), '', 'flush 前暂无输出')
  // flush() 调用 processChunk('', true)，final=true 强制释放
  stream.flush()
  assertEq(stream.getOutput(), '你好', 'flush 时强制释放所有缓冲')
})

test('模拟首包延迟场景：首 chunk 全是 <think>', () => {
  // 另一个常见延迟场景：模型先输出 CoT 思考
  const stream = simulateAiProtocolStream()
  stream.feed('[CHAT]<think>这是一个复杂的问题，我需要从以下几个方面分析：')
  stream.feed('1. 肤质类型判断...')
  stream.feed('2. 产品适配...')
  stream.feed('3. 季节因素...</think>')
  stream.feed('根据综合分析，建议您使用...')
  stream.flush()

  const output = stream.getOutput()
  assert(!output.includes('复杂的问题'), 'think 内容被剥离')
  assert(output.includes('根据综合分析'), '正文在 think 结束后才出现')
})

// ══════════════════════════════════════════════════════════════════════
// 结果
// ══════════════════════════════════════════════════════════════════════

console.log('\n══════════════════════════════════════════════')
console.log(`测试结果: ${passed} 通过, ${failed} 失败, ${passed + failed} 总计`)
console.log('══════════════════════════════════════════════')

if (failed > 0) {
  console.log('\n⚠️  有测试失败，请检查 SSE 解析逻辑！')
  process.exit(1)
} else {
  console.log('✅ 所有 SSE 解析测试通过 — 前端解析层无误\n')
}

export {}
