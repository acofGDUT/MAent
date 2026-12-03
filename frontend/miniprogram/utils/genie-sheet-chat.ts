/**
 * 魔镜精灵半屏浮窗与 chat-detail 共用的会话/历史逻辑（避免与页面强耦合）。
 * 与 pages/chat-detail 中 mapHistory / SSE 前处理保持一致。
 */
import { ChatApi, type ChatMessageVO } from '../api/chat'
import { splitChatHistoryAiToBubbleTexts } from './ai-protocol-stream'
import { setGenieLastReadMessageId } from './genie-read-state'
import { getStoredUserDisplayName, substituteUserPlaceholders } from './user-info'

export const MOJING_CHAT_SESSION_STORAGE_KEY = 'mojing-chat-active-session-id'

function accountSessionStorageKey(): string {
  try {
    const raw = wx.getStorageSync('userInfo')
    const id = raw && typeof raw === 'object' ? Number((raw as Record<string, unknown>).userId || 0) : 0
    return `${MOJING_CHAT_SESSION_STORAGE_KEY}:${id > 0 ? id : 'anonymous'}`
  } catch {
    return `${MOJING_CHAT_SESSION_STORAGE_KEY}:anonymous`
  }
}

export type UserMessageSendStatus = 'failed'

export interface ChatMessage {
  role: 'ai' | 'user' | 'analysis' | 'time'
  msgKey?: string
  msgType?: 'text' | 'image'
  content?: string
  imageUrl?: string
  sendStatus?: UserMessageSendStatus
  cardIntro?: string
  showThinking?: boolean
  thinkingOpen?: boolean
  showImageSseLoading?: boolean
  thinkingActive?: boolean
  showThinkingBubble?: boolean
  results?: Array<{ label: string; value: string; color: string }>
  advice?: string
  sentAtMs?: number
  timeLabel?: string
  mirrorThinkingUi?: boolean
}

function parseSendTimeMs(raw: string | undefined): number {
  if (!raw) return 0
  const ms = new Date(raw).getTime()
  return Number.isFinite(ms) ? ms : 0
}

function pad2(n: number): string {
  return n < 10 ? `0${n}` : String(n)
}

function formatDividerTimeLabel(ts: number): string {
  const d = new Date(ts)
  const now = new Date()
  const startOf = (x: Date) => new Date(x.getFullYear(), x.getMonth(), x.getDate()).getTime()
  const todayStart = startOf(now)
  const targetStart = startOf(d)
  const diffDays = Math.floor((todayStart - targetStart) / (24 * 60 * 60 * 1000))
  const hm = `${pad2(d.getHours())}:${pad2(d.getMinutes())}`
  if (diffDays === 0) return `今天 ${hm}`
  if (diffDays === 1) return `昨天 ${hm}`
  return `${d.getMonth() + 1}月${d.getDate()}日 ${hm}`
}

function minuteBucket(ms: number): number {
  return Math.floor(ms / 60000)
}

export function applyFirstAiWelcomeNickname(messages: ChatMessage[]): ChatMessage[] {
  const idx = messages.findIndex((m) => m.role === 'ai')
  if (idx < 0) return messages
  const m = messages[idx]
  const raw = String(m.content || '')
  const next = substituteUserPlaceholders(raw, getStoredUserDisplayName())
  if (next === raw) return messages
  const copy = messages.slice()
  copy[idx] = { ...m, content: next }
  return copy
}

export function mapHistoryVosToMessages(rows: ChatMessageVO[]): ChatMessage[] {
  const out: ChatMessage[] = []
  ;(rows || []).forEach((m, i) => {
    const isUser = m.senderType === 'user'
    let content = (m.content || '').trim()
    if (!content && m.voiceText) content = m.voiceText
    if (!content && (m.imageUrl || m.messageType === 'image')) content = '[图片]'
    if (!content && m.voiceUrl) content = '[语音]'

    const base: ChatMessage = {
      role: isUser ? 'user' : 'ai',
      msgKey: m.messageId || `hist-${i}`,
      showThinking: false,
      thinkingOpen: false,
      sentAtMs: parseSendTimeMs(m.sendTime),
    }

    if (isUser && (m.imageUrl || m.messageType === 'image')) {
      out.push({
        ...base,
        msgType: 'image',
        imageUrl: m.imageUrl || '',
        content: content || '',
      })
      return
    }

    if (!isUser && content) {
      const parts = splitChatHistoryAiToBubbleTexts(m.content || '', m.messageType)
        .map((part) => part.trim())
        .filter(Boolean)
      const idBase = String(m.messageId || `hist-${i}`)
      parts.forEach((part, j) => {
        out.push({
          ...base,
          msgType: 'text',
          msgKey: parts.length > 1 ? `${idBase}~${j}` : idBase,
          content: part,
        })
      })
      return
    }

    if (!content) {
      return
    }

    out.push({
      ...base,
      msgType: 'text',
      content,
    })
  })
  return out
}

export function enrichAiBubbleFlags(
  messages: ChatMessage[],
  opts?: { genieSending?: boolean },
): ChatMessage[] {
  const g = opts?.genieSending ?? false
  return messages.map((m) => {
    if (m.role !== 'ai') return m
    const mm = { ...m }
    const mirrorThinkingUi =
      !mm.showImageSseLoading &&
      (!!mm.thinkingActive ||
        mm.content === '正在思考中...' ||
        (mm.content === '…' && g))
    return { ...mm, mirrorThinkingUi }
  })
}

export function mapPatchUserByKey(
  messages: ChatMessage[],
  key: string,
  patch: (m: ChatMessage) => ChatMessage,
  opts?: { genieSending?: boolean },
): ChatMessage[] {
  return enrichAiBubbleFlags(
    messages.map((m) => (m.msgKey === key && m.role === 'user' ? patch(m) : m)) as ChatMessage[],
    { genieSending: opts?.genieSending ?? false },
  )
}

export function withTimeDividers(messages: ChatMessage[]): ChatMessage[] {
  const out: ChatMessage[] = []
  let prevBucket = -1
  messages.forEach((msg, idx) => {
    if (msg.role === 'time') return
    const ts = msg.sentAtMs || 0
    const curBucket = ts > 0 ? minuteBucket(ts) : prevBucket
    if (idx === 0 || (ts > 0 && curBucket !== prevBucket)) {
      out.push({
        role: 'time',
        msgKey: `time-${msg.msgKey || idx}-${ts || idx}`,
        timeLabel: formatDividerTimeLabel(ts || Date.now()),
      })
    }
    out.push(msg)
    if (ts > 0) prevBucket = curBucket
  })
  return out
}

export async function ensureGenieSessionId(): Promise<string | null> {
  try {
    const s = wx.getStorageSync(accountSessionStorageKey())
    if (typeof s === 'string' && s) {
      return s
    }
  } catch {
    /* ignore */
  }

  const listRes = await ChatApi.listSessions(
    { pageNo: 1, pageSize: 10, type: 0 },
    { showLoading: false, showError: true, auth: true },
  )
  if (listRes.code === 0 && listRes.data?.list?.length) {
    const hit = listRes.data.list.find((x) => x.sessionId)
    if (hit?.sessionId) {
      try {
        wx.setStorageSync(accountSessionStorageKey(), hit.sessionId)
      } catch {
        /* ignore */
      }
      return hit.sessionId
    }
  }

  const createRes = await ChatApi.createSession(
    { type: 0, title: '魔镜精灵' },
    { showLoading: false, showError: true, auth: true },
  )
  if (createRes.code !== 0 || !createRes.data?.sessionId) {
    return null
  }
  const sid = createRes.data.sessionId
  try {
    wx.setStorageSync(accountSessionStorageKey(), sid)
  } catch {
    /* ignore */
  }
  return sid
}

/**
 * 拉取与 chat-detail loadChatHistoryForGenie 相同结构的消息（含时间分隔条），用于半屏浮窗。
 */
export async function loadGenieSheetHistoryFromApi(): Promise<ChatMessage[]> {
  let sessionId = ''
  try {
    const s = wx.getStorageSync(accountSessionStorageKey())
    if (typeof s === 'string' && s) sessionId = s
  } catch {
    /* ignore */
  }

  if (!sessionId) {
    const listRes = await ChatApi.listSessions(
      { pageNo: 1, pageSize: 10, type: 0 },
      { showLoading: false, showError: false, auth: true },
    )
    if (listRes.code === 0 && listRes.data?.list?.length) {
      const first = listRes.data.list.find((x) => x.sessionId)
      sessionId = first?.sessionId || ''
      if (sessionId) {
        try {
          wx.setStorageSync(accountSessionStorageKey(), sessionId)
        } catch {
          /* ignore */
        }
      }
    }
  }

  if (!sessionId) return []

  const histRes = await ChatApi.getHistory(
    { sessionId, pageNo: 1, pageSize: 100 },
    { showLoading: false, showError: false, auth: true },
  )

  if (histRes.code !== 0) return []

  const list = histRes.data?.list
  if (!list?.length) return []

  const chronological = [...list].reverse()
  const rawMessages = applyFirstAiWelcomeNickname(mapHistoryVosToMessages(chronological))
  const messages = withTimeDividers(enrichAiBubbleFlags(rawMessages, { genieSending: false }))
  const newest = list[0]
  if (newest?.messageId) {
    setGenieLastReadMessageId(newest.messageId)
  }
  return messages
}
