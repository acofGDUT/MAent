/**
 * 魔镜 AI 流式协议解析（与 mojing-uniapp/pages/chat/index.vue 中 createAiProtocolStream 对齐）
 *
 * 后端可能在 SSE 正文中输出控制标记，需过滤后再展示，否则界面会出现 [CHAT]、[TOOL] 等「夹杂字符」。
 *
 * - `[CHAT]`：切回首条 AI 气泡承载正文
 * - `[TOOL]`：新气泡或复用空气泡
 * - `[BREAK]`：语义分段，强制新建气泡（后端按内容逻辑插入）
 * - `[NEED_TOOL]` + 数字：丢弃不展示
 * - `[TOOL_CALLED:xxx]`：回调 onToolCalled，不展示
 * - `<redacted_thinking>…</redacted_thinking>`、`<redacted_thinking>…</redacted_thinking>`、`<reasoning>…</reasoning>`：思考块不展示（支持跨 chunk）
 * - 支持标记被拆到多个 chunk（保留末尾不完整前缀）
 */

const MARK_CHAT = '[CHAT]'
const MARK_TOOL = '[TOOL]'
const MARK_BREAK = '[BREAK]'
const MARK_NEED = '[NEED_TOOL]'
const MARK_TOOL_CALLED = '[TOOL_CALLED:'
const MARKS = [MARK_CHAT, MARK_TOOL, MARK_BREAK, MARK_NEED, MARK_TOOL_CALLED]

/** 模型思考块（与后端 n8n 流式原文一致）；若不剥离会整段出现在气泡里 */
const THINK_OPEN = '<think>'
const THINK_CLOSE = '</think>'
/** 部分网关会用反引号包裹标签 */
const THINK_OPEN_BT = '`<redacted_thinking>`'
const THINK_CLOSE_BT = '`</redacted_thinking>`'
/** 部分模型（如 DeepSeek）使用 redacted 标签 */
const REDACTED_THINK_OPEN = '<redacted_thinking>'
const REDACTED_THINK_CLOSE = '</redacted_thinking>'
const REASONING_OPEN = '<reasoning>'
const REASONING_CLOSE = '</reasoning>'
const THINK_OPEN_MARKS = [
  THINK_OPEN_BT,
  THINK_OPEN,
  REDACTED_THINK_OPEN,
  REASONING_OPEN,
].map((s) => s.toLowerCase())

function calcThinkOpenPrefixKeepLen(s: string): number {
  const low = s.toLowerCase()
  const maxCheck = Math.min(
    Math.max(...THINK_OPEN_MARKS.map((mark) => mark.length - 1)),
    low.length,
  )
  let keep = 0
  for (const mark of THINK_OPEN_MARKS) {
    const maxPrefix = Math.min(mark.length - 1, maxCheck)
    for (let l = maxPrefix; l >= 1; l--) {
      if (low.endsWith(mark.slice(0, l))) {
        keep = Math.max(keep, l)
        break
      }
    }
  }
  return keep
}

/**
 * 流式剥离 `<think>…</think>` / `<reasoning>…</reasoning>`，处理跨 chunk 切断。
 * 无标签、纯自然语言 CoT 无法可靠识别，需 n8n/提示词只输出给用户的内容。
 */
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
        const iBt = low.indexOf(THINK_OPEN_BT)
        const i1 = low.indexOf(THINK_OPEN)
        const i1b = low.indexOf(REDACTED_THINK_OPEN)
        const i2 = low.indexOf(REASONING_OPEN)
        type Cand = { idx: number; len: number; close: string }
        const cands: Cand[] = []
        if (iBt !== -1) cands.push({ idx: iBt, len: THINK_OPEN_BT.length, close: THINK_CLOSE_BT })
        if (i1 !== -1) cands.push({ idx: i1, len: THINK_OPEN.length, close: THINK_CLOSE })
        if (i1b !== -1) cands.push({ idx: i1b, len: REDACTED_THINK_OPEN.length, close: REDACTED_THINK_CLOSE })
        if (i2 !== -1) cands.push({ idx: i2, len: REASONING_OPEN.length, close: REASONING_CLOSE })
        cands.sort((a, b) => a.idx - b.idx)
        let openIdx = -1
        let openLen = 0
        let cTag = ''
        if (cands.length) {
          const pick = cands[0]
          openIdx = pick.idx
          openLen = pick.len
          cTag = pick.close
        }

        if (openIdx === -1) {
          if (!final) {
            const keepLen = calcThinkOpenPrefixKeepLen(buf)
            const emitLen = buf.length - keepLen
            if (emitLen <= 0) break
            out += buf.slice(0, emitLen)
            buf = buf.slice(emitLen)
          } else if (final) {
            out += buf
            buf = ''
          }
          break
        }

        out += buf.slice(0, openIdx)
        buf = buf.slice(openIdx + openLen)
        inside = true
        closeTag = cTag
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

/** 非流式：历史/整段清洗 */
export function stripThinkingBlocksForDisplay(s: string): string {
  if (!s) return ''
  let t = String(s)
  t = t.replace(/`<redacted_thinking>`[\s\S]*?`<\/redacted_thinking>`/gi, '')
  t = t.replace(/<think>[\s\S]*?<\/redacted_thinking>/gi, '')
  t = t.replace(/<redacted_thinking>[\s\S]*?<\/redacted_thinking>/gi, '')
  t = t.replace(/<reasoning>[\s\S]*?<\/reasoning>/gi, '')
  return t
}

/**
 * 模型常输出 Markdown 加粗/下划线，小程序气泡用纯文本不解析，用户会看到 **、__。
 * 去掉成对标记并清除残余符号。
 */
export function stripMarkdownEmphasisForDisplay(s: string): string {
  if (!s) return ''
  let t = String(s)
  let prev = ''
  while (t !== prev) {
    prev = t
    t = t.replace(/\*\*([\s\S]*?)\*\*/g, '$1')
  }
  t = t.replace(/\*\*/g, '')
  prev = ''
  while (t !== prev) {
    prev = t
    t = t.replace(/__([\s\S]*?)__/g, '$1')
  }
  t = t.replace(/__/g, '')
  return t
}

export interface AiProtocolStreamMessage {
  role: 'ai' | 'user' | 'analysis'
  msgKey: string
  content?: string
  msgType?: 'text' | 'image'
  imageUrl?: string
  /** 图片 SSE 首包前：与 bridge 文案配套，展示闪烁 loading */
  showImageSseLoading?: boolean
  showThinking?: boolean
  thinkingOpen?: boolean
  /** SSE 流中正处于 <think> 块内（实时思考中动画） */
  thinkingActive?: boolean
  cardIntro?: string
  results?: Array<{ label: string; value: string; color: string }>
  advice?: string
  sentAtMs?: number
}

export interface CreateAiProtocolStreamOptions {
  /** 已包含首条 AI 占位，且存在 firstAiMsgKey 对应项 */
  initialMessages: AiProtocolStreamMessage[]
  firstAiMsgKey: string
  onChange: (messages: AiProtocolStreamMessage[]) => void
  onToolCalled?: (toolName: string) => void
}

export interface AiProtocolStreamHandle {
  feed: (chunk: string) => void
  flush: () => void
  reset: () => void
  applyFull: (content: string) => void
  /** 清理打字机定时器；在 SSE 结束或页面卸载时调用 */
  destroy: () => void
}

let keySeq = 0
function nextAiMsgKey(): string {
  keySeq += 1
  return `ai-proto-${Date.now()}-${keySeq}`
}

function isPlaceholderContent(c: string | undefined): boolean {
  return (
    c === '正在思考中...' ||
    c === '…' ||
    c === '魔镜正在深度分析中，请稍候...' ||
    c === '正在上传照片，请稍候...' ||
    c === '收到你的照片啦！魔镜正在为你深度检测肤况...'
  )
}

function calcKeepSuffixLen(s: string): number {
  const maxCheck = Math.min(20, s.length)
  let keep = 0
  for (const mark of MARKS) {
    const maxPrefix = Math.min(mark.length - 1, maxCheck)
    for (let l = maxPrefix; l >= 1; l--) {
      const prefix = mark.slice(0, l)
      if (s.endsWith(prefix)) {
        keep = Math.max(keep, l)
        break
      }
    }
  }
  return keep
}

function countVisibleChars(s: string): number {
  return Array.from(s || '').length
}

function sliceVisibleChars(s: string, count: number): string {
  if (!s || count <= 0) return ''
  return Array.from(s).slice(0, count).join('')
}

/**
 * Treat every JavaScript/JSON line terminator as an AI bubble boundary.
 * Volcengine normally emits LF, while some gateways/model outputs use the
 * Unicode line/paragraph separators U+2028 and U+2029.
 */
const AI_BUBBLE_LINE_BREAK = /\r\n|[\n\r\u2028\u2029]/g

export function createAiProtocolStream(options: CreateAiProtocolStreamOptions): AiProtocolStreamHandle {
  const { initialMessages, firstAiMsgKey, onChange, onToolCalled } = options
  const messages: AiProtocolStreamMessage[] = initialMessages.map((m) => ({ ...m }))

  const firstMsg = messages.find((m) => m.msgKey === firstAiMsgKey && m.role === 'ai')
  if (!firstMsg) {
    console.error('[createAiProtocolStream] 未找到 firstAiMsgKey:', firstAiMsgKey)
  }

  let current: AiProtocolStreamMessage | undefined = firstMsg
  let raw = ''
  let skipNeedDigits = false
  const thinkStrip = createIncrementalThinkStripper()

  // ── 打字机动画状态 ─────────────────────────────────────────────────────
  // _typingTarget: 已累积的、完全清洗后的目标文本（最终要展示的全文）
  // _typingShown: 已通过定时器显示出来的字符数
  // _typingTimer: 打字定时器句柄
  let _typingTarget = ''
  let _typingShown = 0
  let _typingTimer: ReturnType<typeof setInterval> | null = null

  /** 每帧展示的字符数：严格一字一吐，避免把后端单字/双字 chunk 合并成一组显示。*/
  function _charsPerTick(): number {
    return 1
  }

  function _startTypingTimer() {
    if (_typingTimer !== null) return
    _typingTimer = setInterval(() => {
      if (!current) return
      const targetLen = countVisibleChars(_typingTarget)
      const pending = targetLen - _typingShown
      if (pending <= 0) {
        clearInterval(_typingTimer!)
        _typingTimer = null
        return
      }
      _typingShown = Math.min(_typingShown + _charsPerTick(), targetLen)
      current.content = sliceVisibleChars(_typingTarget, _typingShown)
      onChange(messages.map((m) => ({ ...m })))
    }, 30)
  }

  /** 立刻将全部缓冲文字写入 current.content（flush / finalize 时调用） */
  function _flushTyping() {
    if (_typingTimer !== null) {
      clearInterval(_typingTimer!)
      _typingTimer = null
    }
    if (current && _typingTarget) {
      _typingShown = countVisibleChars(_typingTarget)
      current.content = _typingTarget
    }
  }

  /** 重置打字机状态（切换消息 / reset 时调用） */
  function _resetTyping() {
    if (_typingTimer !== null) {
      clearInterval(_typingTimer!)
      _typingTimer = null
    }
    _typingTarget = ''
    _typingShown = 0
  }
  // ── 思考状态 ────────────────────────────────────────────────────────────
  let _thinkingNow = false

  function emit() {
    onChange(messages.map((m) => ({ ...m })))
  }

  function ensureFirstRole() {
    if (!current || !firstMsg) return
    if (isPlaceholderContent(current.content)) {
      current.content = ''
    }
  }

  function pushNew() {
    _flushTyping()
    _resetTyping()
    const m: AiProtocolStreamMessage = {
      role: 'ai',
      msgKey: nextAiMsgKey(),
      content: '',
      showThinking: false,
      thinkingOpen: false,
      sentAtMs: Date.now(),
    }
    messages.push(m)
    current = m
    emit()
  }

  function currentBubbleHasVisibleContent(): boolean {
    if (_typingTarget.trim()) return true
    const content = String(current?.content || '')
    return Boolean(content.trim()) && !isPlaceholderContent(content)
  }

  function appendText(t: string) {
    if (!t || !current) return
    if (isPlaceholderContent(current.content)) {
      _resetTyping()
      current.content = ''
    }
    const bubbleHasNoText = !_typingTarget && !String(current.content || '').trim()
    const visibleText = bubbleHasNoText ? t.replace(/^[\r\n]+/, '') : t
    if (!visibleText) return
    const newTarget = stripMarkdownEmphasisForDisplay(_typingTarget + visibleText)
    if (newTarget.length >= _typingTarget.length) {
      _typingTarget = newTarget
    } else {
      _typingTarget = newTarget
      _typingShown = Math.min(_typingShown, countVisibleChars(_typingTarget))
    }
    _startTypingTimer()
  }

  function appendTextWithBubbleBreaks(t: string) {
    if (!t) return
    const newline = new RegExp(AI_BUBBLE_LINE_BREAK.source, 'g')
    let start = 0
    let match: RegExpExecArray | null
    while ((match = newline.exec(t)) !== null) {
      appendText(t.slice(start, match.index))
      if (currentBubbleHasVisibleContent()) {
        pushNew()
      }
      start = match.index + match[0].length
    }
    appendText(t.slice(start))
  }

  function processChunk(str: string | undefined, final: boolean) {
    raw += thinkStrip.feed(String(str ?? ''), final)

    // 检测是否进入/离开思考块，实时更新 thinkingActive 供 UI 显示动画
    const nowInsideThinking = thinkStrip.isInside()
    if (nowInsideThinking !== _thinkingNow) {
      _thinkingNow = nowInsideThinking
      if (current) {
        current.thinkingActive = _thinkingNow
        onChange(messages.map((m) => ({ ...m })))
      }
    }

    if (skipNeedDigits) {
      raw = raw.replace(/^\d+/, '')
      if (!/^\d/.test(raw)) {
        skipNeedDigits = false
      }
    }

    const keepLen = final ? 0 : calcKeepSuffixLen(raw)
    const processable = keepLen > 0 ? raw.slice(0, raw.length - keepLen) : raw
    raw = keepLen > 0 ? raw.slice(raw.length - keepLen) : ''

    let i = 0
    while (i < processable.length) {
      if (skipNeedDigits) {
        while (i < processable.length && /\d/.test(processable[i])) i++
        if (i >= processable.length) break
        skipNeedDigits = false
        continue
      }

      if (processable.startsWith(MARK_CHAT, i)) {
        ensureFirstRole()
        if (firstMsg) current = firstMsg
        i += MARK_CHAT.length
        continue
      }

      if (processable.startsWith(MARK_TOOL, i)) {
        const cur = current
        const empty =
          !!cur &&
          (String(cur.content || '').trim() === '' || isPlaceholderContent(cur.content))
        if (empty) {
          i += MARK_TOOL.length
          continue
        }
        pushNew()
        i += MARK_TOOL.length
        continue
      }

      if (processable.startsWith(MARK_BREAK, i)) {
        if (currentBubbleHasVisibleContent()) {
          pushNew()
        }
        i += MARK_BREAK.length
        continue
      }

      if (processable.startsWith(MARK_NEED, i)) {
        i += MARK_NEED.length
        skipNeedDigits = true
        continue
      }

      if (processable.startsWith(MARK_TOOL_CALLED, i)) {
        const closeIdx = processable.indexOf(']', i + MARK_TOOL_CALLED.length)
        if (closeIdx !== -1) {
          const toolName = processable.slice(i + MARK_TOOL_CALLED.length, closeIdx)
          onToolCalled?.(toolName)
          i = closeIdx + 1
          continue
        }
        raw = processable.slice(i) + raw
        break
      }

      const next = processable.indexOf('[', i)
      const end = next === -1 ? processable.length : next
      const text = processable.slice(i, end)
      if (text) {
        appendTextWithBubbleBreaks(text)
      }
      i = end
    }
  }

  function finalize() {
    processChunk('', true)
    // The terminal SSE event is authoritative. Commit the complete target
    // before the page clears its sending state, so no final bubble snapshot
    // remains trapped in the typewriter buffer.
    _flushTyping()
    // 思考状态在 SSE 结束时立即清除，不再等打字机
    if (current && current.thinkingActive) {
      current.thinkingActive = false
      _thinkingNow = false
    }
    if (firstMsg && typeof firstMsg.content === 'string') {
      firstMsg.content = firstMsg.content.replace(/\[NEED_TOOL\]\d+/g, '')
    }
    for (let idx = messages.length - 1; idx >= 0; idx--) {
      const m = messages[idx]
      if (m?.role !== 'ai') break
      const c = String(m?.content || '').trim()
      // 当前消息还有待打字内容时不删除（_typingShown < _typingTarget.length）
      const hasPendingTyping = m === current && countVisibleChars(_typingTarget) > _typingShown
      if (c || hasPendingTyping) break
      if (m === firstMsg) break
      messages.splice(idx, 1)
    }
    emit()
    // 注意：不在此处 flush 打字机缓冲 —— 定时器会继续以打字机节奏
    // 逐步展示剩余文字，直到 _typingShown === _typingTarget.length 自动停止
  }

  function resetToEmpty() {
    raw = ''
    skipNeedDigits = false
    thinkStrip.reset()
    _resetTyping()
    _thinkingNow = false
    if (firstMsg) {
      firstMsg.content = ''
      firstMsg.thinkingActive = false
    }
    current = firstMsg
    emit()
  }

  function applyFullContent(content: string) {
    resetToEmpty()
    processChunk(content, true)
    finalize()
  }

  return {
    feed: (chunk: string) => processChunk(chunk, false),
    flush: () => finalize(),
    reset: () => resetToEmpty(),
    applyFull: (content: string) => applyFullContent(content),
    destroy: () => {
      _flushTyping()
      emit()
      _resetTyping()
    },
  }
}

/**
 * 后端 `insertAiTextMessage` 落库的是流式拼接后的原文，常带 `[CHAT]`、`[TOOL]`、`[NEED_TOOL]`、`[TOOL_CALLED:…]`
 *（Java 注释：CHAT/TOOL 保留给前端多气泡；流式时 createAiProtocolStream 会剥掉，但 GET /chat/history 若直接展示 raw，会再次像「乱码」）。
 * 与 {@link createAiProtocolStream} 展示语义一致的非流式清洗，供历史列表使用。
 */
export function stripMojingAiProtocolForDisplay(raw: string): string {
  if (!raw) return ''
  let t = String(raw)
  t = t.replace(/\[NEED_TOOL\]\d+/g, '')
  t = t.replace(/\[NEED_TO\s*OL\]\d+/gi, '')
  t = t.replace(/\[TOOL_CALLED:[^\]]+\]/g, '')
  t = t.replace(/\[(CHAT|TOOL|BREAK)\]/g, '')
  t = stripThinkingBlocksForDisplay(t)
  return stripMarkdownEmphasisForDisplay(t).trim()
}

/** 与流式 createAiProtocolStream 中 [TOOL] 分支一致：空气泡不新开 */
function historyPlaceholderBubbleContent(c: string | undefined): boolean {
  return (
    c === '正在思考中...' ||
    c === '…' ||
    c === '魔镜正在深度分析中，请稍候...' ||
    c === '正在上传照片，请稍候...' ||
    c === '收到你的照片啦！魔镜正在为你深度检测肤况...'
  )
}

/**
 * 将落库 AI 原文按 [CHAT]/[TOOL]/[BREAK] 切成多段，与流式多气泡一致（历史页曾只 strip 标记导致合成一条）。
 */
function splitProtocolStringIntoBubbles(rawIn: string): string[] {
  const raw0 = stripThinkingBlocksForDisplay(String(rawIn))
  let skipNeedDigits = false
  const pieces: string[] = ['']
  let active = 0

  function bubbleHasVisibleContent(): boolean {
    const c = pieces[active] ?? ''
    const t = c.trim()
    if (!t) return false
    return !historyPlaceholderBubbleContent(c)
  }

  function appendText(t: string) {
    if (!t) return
    const newline = new RegExp(AI_BUBBLE_LINE_BREAK.source, 'g')
    let start = 0
    let match: RegExpExecArray | null
    while ((match = newline.exec(t)) !== null) {
      const part = t.slice(start, match.index)
      if (part) {
        pieces[active] = stripMarkdownEmphasisForDisplay((pieces[active] || '') + part)
      }
      if (bubbleHasVisibleContent()) {
        pushNew()
      }
      start = match.index + match[0].length
    }
    const tail = t.slice(start)
    if (tail) {
      pieces[active] = stripMarkdownEmphasisForDisplay((pieces[active] || '') + tail)
    }
  }

  function pushNew() {
    pieces.push('')
    active = pieces.length - 1
  }

  let i = 0
  while (i < raw0.length) {
    if (skipNeedDigits) {
      while (i < raw0.length && /\d/.test(raw0[i])) i++
      if (i >= raw0.length) break
      skipNeedDigits = false
      continue
    }

    if (raw0.startsWith(MARK_CHAT, i)) {
      active = 0
      i += MARK_CHAT.length
      continue
    }

    if (raw0.startsWith(MARK_TOOL, i)) {
      if (!bubbleHasVisibleContent()) {
        i += MARK_TOOL.length
        continue
      }
      pushNew()
      i += MARK_TOOL.length
      continue
    }

    if (raw0.startsWith(MARK_BREAK, i)) {
      if (bubbleHasVisibleContent()) {
        pushNew()
      }
      i += MARK_BREAK.length
      continue
    }

    if (raw0.startsWith(MARK_NEED, i)) {
      i += MARK_NEED.length
      skipNeedDigits = true
      continue
    }

    if (raw0.startsWith(MARK_TOOL_CALLED, i)) {
      const closeIdx = raw0.indexOf(']', i + MARK_TOOL_CALLED.length)
      if (closeIdx !== -1) {
        i = closeIdx + 1
        continue
      }
      break
    }

    const next = raw0.indexOf('[', i)
    // 非协议的 `[`（例如历史中不完整的 ">["）也要当作普通文本消费。
    // 否则 next === i、end === i，循环索引不会前进，页面逻辑层会陷入死循环。
    if (next === i) {
      appendText('[')
      i += 1
      continue
    }
    const end = next === -1 ? raw0.length : next
    const text = raw0.slice(i, end)
    if (text) appendText(text)
    i = end
  }

  let result = pieces.map((p) => stripMojingAiProtocolForDisplay(p).trim())
  while (result.length > 1 && !result[result.length - 1]) result.pop()
  result = result.filter(Boolean)

  return result
}

/**
 * GET /chat/history 单条 AI：拆成与 {@link createAiProtocolStream} 相同语义的多条展示用纯文本（每元素一气泡）。
 */
export function splitChatHistoryAiToBubbleTexts(raw: string, messageType?: string): string[] {
  if (!raw) return []
  if (messageType && messageType !== 'text') {
    const t = raw.trim()
    return t ? [t] : []
  }
  const head = raw.trimStart()
  if (head.startsWith('{')) {
    try {
      const o = JSON.parse(raw) as {
        type?: string
        segments?: Array<{ type?: string; content?: string }>
      }
      if (o?.type === 'structured' && Array.isArray(o.segments)) {
        const skip = new Set(['TOOL_CALLED', 'THINKING', 'REASONING', 'THINK'])
        return o.segments
          .filter((seg) => !skip.has((seg.type || '').toUpperCase()))
          .flatMap((seg) =>
            stripMarkdownEmphasisForDisplay(
              stripThinkingBlocksForDisplay(seg.content || ''),
            )
              .split(/\r\n|[\n\r\u2028\u2029]/)
              .map((part) => part.trim())
              .filter(Boolean),
          )
          .filter(Boolean)
      }
    } catch {
      /* 非 JSON，走协议切分 */
    }
  }
  return splitProtocolStringIntoBubbles(raw)
}

/**
 * GET /chat/history 里单条 AI 文本：可能是结构化 JSON（与 uniapp loadHistoryMessages 一致）或带协议前缀的纯文本。
 * 会话列表预览等单字段展示：多气泡以换行拼接。
 */
export function formatChatHistoryAiPlainText(raw: string, messageType?: string): string {
  return splitChatHistoryAiToBubbleTexts(raw, messageType).join('\n\n').trim()
}
