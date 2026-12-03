/**
 * 对话 API —— yudao-module-mojing 中与「小程序 AI 聊天」相关的 Controller 与约定
 *
 * ## 本模块内 Chat 相关 Controller（仅 app 包）
 * - {@link cn.iocoder.yudao.module.mojing.controller.app.chat.AppChatController} → `/chat`
 * - {@link cn.iocoder.yudao.module.mojing.controller.app.chat.AppGuestChatController} → `/guest/chat`
 *
 * ## 另：与「大模型聊天」转发相关（火山 → Agent，非小程序会话 VO）
 * - {@link cn.iocoder.yudao.module.mojing.controller.app.agent.AppAgentForwardController} → `/agent/forward/v1/chat/completions`（SSE）
 *
 * ## 接口清单（均再加前缀 HTTP_API_PATH，一般为 `/app-api`）
 *
 * **已登录 `/chat`**
 * - POST `/chat/message/send` — SSE 流式（见下）
 * - POST `/chat/quick-question`
 * - POST `/chat/image/upload` — multipart `file`，可选 query/form `sessionId`
 * - POST `/chat/voice/upload` — multipart `file`，可选 `duration`、`sessionId`
 * - GET `/chat/history` — query: `sessionId`, `pageNo`, `pageSize`
 * - POST `/chat/session/create`
 * - GET `/chat/session/list` — query: `pageNo`, `pageSize`, `type`
 * - DELETE `/chat/session/delete` — query: `sessionId`
 *
 * **游客 `/guest/chat`**（游客发送需请求头 `X-Guest-Id`）
 * - POST `/guest/chat/session/create`
 * - POST `/guest/chat/message/send` — SSE
 * - GET `/guest/chat/history`
 *
 * ## send（发送）接口形态说明
 * - Controller 使用 `produces = "text/event-stream"`，`HttpServletResponse` 写入流，**不是** `CommonResult` JSON。
 * - 实现类 `ChatMessageServiceImpl#sendMessageViaAgentStreaming` 直接向 `OutputStream` 写 SSE 数据；**代码库中未使用** `SseEmitter` **或** `Flux`（Reactive）。
 * - 因此：前端需按 **Server-Sent Events (SSE)** 解析，而非期待单次 JSON body。
 *
 * ## 请求封装
 * - JSON：使用 `../utils/request` 的 `request()`
 * - SSE：`wx.request` + `enableChunked` + `arraybuffer`（与旧版 uniapp 一致）
 * - 上传：`wx.uploadFile`
 */

import request, {
  HTTP_API_PATH,
  HTTP_BASE_URL,
  PLATFORM_HEADER,
  TERMINAL_WECHAT_MINI_PROGRAM,
  getAccessToken,
  getNgrokInterstitialBypassHeaders,
  getTenantId,
  refreshAccessTokenForRequest,
  type ApiResponse,
  type RequestCustom,
} from '../utils/request'
import { sseDiag } from '../utils/sse-diagnostics'
import { uploadLocalFileToApi } from '../utils/signed-media-upload'

// ---------------------------------------------------------------------------
// 路径（与后端 @RequestMapping + 方法映射一致）
// ---------------------------------------------------------------------------

/** POST /mojing/chat/sessions/{sessionId}/send — produces text/event-stream */
export const CHAT_MESSAGE_SEND_PATH = '/mojing/chat/sessions'

/** POST /guest/chat/message/send — produces text/event-stream */
export const GUEST_CHAT_MESSAGE_SEND_PATH = '/guest/chat/message/send'

/**
 * POST `/agent/forward/v1/chat/completions` — AppAgentForwardController，SSE；
 * 请求体为火山/第三方 OpenAI 形态 JSON，**非** ChatAgentMessageSendReqVO。
 */
export const AGENT_FORWARD_V1_CHAT_COMPLETIONS_PATH = '/agent/forward/v1/chat/completions'

const MOJING_CHAT_SESSIONS_PATH = '/mojing/chat/sessions'
const MOJING_MEDIA_ASSETS_PATH = '/mojing/media/assets'

/** 后端 `LocalDateTime` JSON 序列化一般为 ISO-8601 字符串 */
export type JsonLocalDateTime = string

// ---------------------------------------------------------------------------
// ReqVO / RespVO（与 `controller/app/chat/vo/*.java` 字段名一致）
// ---------------------------------------------------------------------------

/**
 * ChatAgentMessageSendReqVO —— POST `/chat/message/send`、POST `/guest/chat/message/send` 的 JSON body
 * （当前流式发送均使用该 VO；旧版 ChatMessageSendReqVO 字段更多，见下）
 */
export interface ChatAgentMessageSendReqVO {
  sessionId: string
  messageType: string
  content?: string
  mediaAssetId?: string
  imageUrl?: string
  voiceUrl?: string
  voiceDuration?: number
  analysisId?: string
  reportId?: string
  cardId?: string
  optionId?: string
  idempotencyKey?: string
  /** undefined 表示尚未尝试定位；null 表示本轮已尝试但没有取得坐标。 */
  userLocation?: UserLocationReqVO | null
}

/** 用户授权后，由微信定位返回的 WGS84 坐标。 */
export interface UserLocationReqVO {
  latitude: number
  longitude: number
  coordinateType: 'wgs84'
}

interface UserLocationWire {
  latitude: number
  longitude: number
  coordinate_type: 'wgs84'
}

/**
 * ChatMessageSendReqVO —— 早期「发送消息」VO，当前 AppChatController 流式接口已改用 ChatAgentMessageSendReqVO；
 * 保留类型供兼容或其它调用场景。
 */
export interface ChatMessageSendReqVO {
  sessionId: string
  messageType: string
  content?: string
  imageUrl?: string
  thumbnailUrl?: string
  width?: number
  height?: number
  voiceUrl?: string
  voiceDuration?: number
  voiceText?: string
}

/**
 * ChatMessageSendRespVO —— 对应非流式 JSON 返回形态；**流式 send 不使用此结构**（响应体为 SSE 文本流）。
 */
export interface ChatMessageSendRespVO {
  messageId?: string
  sessionId?: string
  senderType?: string
  messageType?: string
  content?: string
  sendTime?: JsonLocalDateTime
}

/** ChatSessionCreateReqVO */
export interface ChatSessionCreateReqVO {
  deviceId?: number | null
  type?: number
  title?: string
}

/** AppGuestChatController.GuestChatSessionCreateReqVO —— 仅 `title` 可选 */
export interface GuestChatSessionCreateReqVO {
  title?: string
}

/** ChatSessionCreateRespVO */
export interface ChatSessionCreateRespVO {
  sessionId: string
  title?: string
}

/** QuickQuestionReqVO */
export interface QuickQuestionReqVO {
  sessionId: string
  questionId: string
}

/** QuickQuestionRespVO */
export interface QuickQuestionRespVO {
  messageId?: string
  content?: string
}

/** ChatImageUploadRespVO —— 与 `AppChatController#uploadImage` / `ChatMessageServiceImpl#uploadImage` 一致 */
export interface ChatImageUploadRespVO {
  /** 对象存储上的 **http(s) 短链接**，用于 message/send 的 `imageUrl` */
  imageUrl?: string
  /** 若后端改为返回文件 ID 而非直链，需在前端拼 URL 后再传入 send（当前 Java 实现只设 imageUrl） */
  fileId?: string
  /** 创建媒体资产后返回的对象存储签名 PUT 地址，仅用于上传阶段 */
  uploadUrl?: string
  thumbnailUrl?: string
  width?: number
  height?: number
}

/** ChatVoiceUploadRespVO */
export interface ChatVoiceUploadRespVO {
  voiceUrl: string
  duration?: number
  voiceText?: string
}

/** ChatMessageVO */
export interface ChatMessageVO {
  segmentId?: string
  turnId?: string
  messageId?: string
  senderType?: string
  messageType?: string
  content?: string
  imageUrl?: string
  thumbnailUrl?: string
  voiceUrl?: string
  voiceDuration?: number
  voiceText?: string
  width?: number
  height?: number
  sendTime?: JsonLocalDateTime
  isStructured?: boolean
  card?: Record<string, unknown>
}

export interface HardwareDialogueSegment {
  segmentId: string
  sessionId: string
  startedAt: string
  endedAt: string
  roundCount: number
  messageCount: number
  preview: string
  latestTurnId: string
  idle: boolean
  previousRoundCount: number
  previousMessageCount: number
  previousEndedAt: string
  previousPreview: string
}

export interface HardwareSegmentsResponse {
  segments: HardwareDialogueSegment[]
  currentTurn: ChatMessageVO[]
  serverNow: string
  hasMore: boolean
  nextCursor: string
}

export interface HardwareSegmentMessagesResponse {
  messages: ChatMessageVO[]
  hasMore: boolean
  nextCursor: string
}

/** ChatHistoryRespVO */
export interface ChatHistoryRespVO {
  total?: number
  list?: ChatMessageVO[]
}

/** ChatSessionVO.LastMessageVO */
export interface ChatSessionLastMessageVO {
  content?: string
  messageType?: string
  sendTime?: JsonLocalDateTime
}

/** ChatSessionVO */
export interface ChatSessionVO {
  sessionId?: string
  title?: string
  type?: number
  status?: number
  deviceId?: number
  deviceName?: string
  lastMessage?: ChatSessionLastMessageVO
  createTime?: JsonLocalDateTime
  updateTime?: JsonLocalDateTime
}

/** ChatSessionListRespVO */
export interface ChatSessionListRespVO {
  total?: number
  list?: ChatSessionVO[]
}

/** GET `/chat/history`、`/guest/chat/history` query（字段名与 @RequestParam 一致） */
export interface ChatHistoryQuery {
  sessionId: string
  pageNo?: number
  pageSize?: number
}

/** GET `/chat/session/list` query */
export interface ChatSessionListQuery {
  pageNo?: number
  pageSize?: number
  type?: number
}

// ---------------------------------------------------------------------------
// 兼容旧命名（与本文件此前导出名一致）
// ---------------------------------------------------------------------------

/** @deprecated 请优先使用 ChatAgentMessageSendReqVO */
export type ChatAgentMessageSendReq = ChatAgentMessageSendReqVO
/** @deprecated 请优先使用 ChatSessionCreateReqVO */
export type ChatSessionCreateReq = ChatSessionCreateReqVO
/** @deprecated 请优先使用 QuickQuestionReqVO */
export type QuickQuestionReq = QuickQuestionReqVO
/** @deprecated 请优先使用 QuickQuestionRespVO */
export type QuickQuestionRespData = QuickQuestionRespVO
/** @deprecated 请优先使用 ChatSessionCreateRespVO */
export type ChatSessionCreateRespData = ChatSessionCreateRespVO
/** @deprecated 请优先使用 ChatImageUploadRespVO */
export type ChatImageUploadRespData = ChatImageUploadRespVO
/** @deprecated 请优先使用 ChatVoiceUploadRespVO */
export type ChatVoiceUploadRespData = ChatVoiceUploadRespVO
/** @deprecated 请优先使用 ChatHistoryRespVO */
export type ChatHistoryData = ChatHistoryRespVO
/** @deprecated 请优先使用 ChatSessionListRespVO */
export type ChatSessionListData = ChatSessionListRespVO

// ---------------------------------------------------------------------------
// 游客：X-Guest-Id（与 AppGuestChatController.HEADER_GUEST_ID 一致）
// ---------------------------------------------------------------------------

export const GUEST_ID_STORAGE_KEY = 'mojing-guest-id'

export function getOrCreateGuestId(): string {
  try {
    const existing = wx.getStorageSync(GUEST_ID_STORAGE_KEY)
    if (existing && typeof existing === 'string') return existing
  } catch {
    /* ignore */
  }
  const id = `guest_${Date.now()}_${Math.random().toString(16).slice(2)}`
  try {
    wx.setStorageSync(GUEST_ID_STORAGE_KEY, id)
  } catch {
    /* ignore */
  }
  return id
}

function buildApiUrl(path: string): string {
  const base = `${HTTP_BASE_URL.replace(/\/$/, '')}${HTTP_API_PATH}`
  const p = path.startsWith('/') ? path : `/${path}`
  return `${base}${p}`
}

function normalizeBearer(token: string): string {
  return token.startsWith('Bearer ') ? token : `Bearer ${token}`
}

/** SSE / 上传用请求头（对齐旧版 MojingChatApi.buildHeaders） */
export function buildSseOrUploadHeaders(options: { includeAuth: boolean; guestId?: string }): Record<string, string> {
  const headers: Record<string, string> = {
    ...getNgrokInterstitialBypassHeaders(),
    Accept: 'text/event-stream, */*',
    'Content-Type': 'application/json;charset=UTF-8',
    platform: PLATFORM_HEADER,
    terminal: String(TERMINAL_WECHAT_MINI_PROGRAM),
    'tenant-id': getTenantId(),
  }
  if (options.includeAuth) {
    const token = getAccessToken()
    if (token) {
      headers.Authorization = normalizeBearer(token)
    }
  }
  if (options.guestId) {
    headers['X-Guest-Id'] = options.guestId
  }
  return headers
}

// ---------------------------------------------------------------------------
// SSE 解析（精简自 mojing-uniapp/sheep/api/mojing/chat.js）
// ---------------------------------------------------------------------------

export interface SseStreamHandlers {
  onData?: (chunk: string) => void
  /** SSE 结束事件的数据；HotGo 会用 decision_replay 标记重复决策确认。 */
  onDone?: (data?: Record<string, unknown>) => void
  onError?: (err: unknown) => void
  /** 收到任意原始 SSE chunk，表示后端流式连接已经真正开始返回数据 */
  onFirstChunk?: () => void
  /** 暴露 request task，供上层在“停止思考”时调用 abort() */
  onTask?: (task: WechatMiniprogram.RequestTask) => void
  /** 登录会话流可能携带 analysisId 事件 */
  onAnalysisId?: (id: string) => void
  /** Agent/HotGo 结构化功能卡 */
  onCard?: (card: Record<string, unknown>) => void
}

/**
 * 若后端在 SSE 的某行 `data:` 里直接返回 JSON（且含 agent 相关字段），打印出来便于联调截图。
 * 当前 Java 实现多数情况只把 **文本片段** 写入 data，不含整段 JSON；此函数在无 JSON 时静默。
 */
function tryLogSseAgentFieldsFromJsonDataLine(data: string, eventName: string) {
  const s = String(data ?? '').trim()
  if (!s.startsWith('{')) return
  try {
    const o = JSON.parse(s) as Record<string, unknown>
    const keys = ['agentId', 'agent_id', 'botId', 'bot_id', 'agent', 'agentName', 'role'] as const
    const found: Record<string, unknown> = {}
    for (const k of keys) {
      if (k in o) found[k] = o[k]
    }
    if (Object.keys(found).length > 0) {
      console.log('[chat/message/send SSE] agent-related fields (JSON data line):', found, {
        eventName: eventName || '(default)',
        full: o,
      })
    }
  } catch {
    /* 非 JSON */
  }
}

function tryEmitMojingAgentJsonDataLine(
  data: string,
  onData: SseStreamHandlers['onData'],
  onDone: SseStreamHandlers['onDone'],
  onCard?: SseStreamHandlers['onCard'],
): boolean {
  const s = String(data ?? '').trim()
  if (!s.startsWith('{')) return false
  try {
    const o = JSON.parse(s) as Record<string, unknown>
    const type = String(o.type || '')
    const payload = asRecord(o.data)
    if (type === 'chunk') {
      const text = stringValue(payload.text || payload.content || o.text)
      if (text) onData?.(text)
      return true
    }
    if (type === 'card') {
      const card = payload.card || o.card
      if (card && typeof card === 'object' && !Array.isArray(card)) {
        onCard?.(card as Record<string, unknown>)
      }
      return true
    }
    if (type === 'done') {
      onDone?.(payload)
      return true
    }
    if (type === 'first_token_status' || type === 'status') {
      return true
    }
    if (type === 'error') {
      const message = stringValue(payload.error || payload.message || o.error || o.message)
      if (message) onData?.(message)
      onDone?.()
      return true
    }
    return false
  } catch {
    return false
  }
}

export function parseAndEmitSse(
  buffer: string,
  onData: SseStreamHandlers['onData'],
  onDone: SseStreamHandlers['onDone'],
  onAnalysisId: SseStreamHandlers['onAnalysisId'],
  onCard?: SseStreamHandlers['onCard'],
): string {
  let buf = String(buffer).replace(/\r\n/g, '\n')
  const parts = buf.split('\n\n')
  const tail = parts.pop() || ''
  for (const part of parts) {
    const lines = part.split('\n')
    let eventName = ''
    const dataLines: string[] = []
    for (const raw of lines) {
      const line = raw.trimEnd()
      if (!line) continue
      if (line.startsWith('event:')) {
        eventName = line.slice('event:'.length).trim()
        continue
      }
      if (line.startsWith('data:')) {
        dataLines.push(line.slice('data:'.length).trimStart())
      }
    }
    if (dataLines.length === 0) continue
    const joinedData = dataLines.join('\n')
    if (joinedData === '[DONE]') {
      onDone?.()
      continue
    }
    if (eventName === 'done') {
      try {
        const doneEnvelope = asRecord(JSON.parse(joinedData))
        const doneData = asRecord(doneEnvelope.data)
        onDone?.(Object.keys(doneData).length > 0 ? doneData : doneEnvelope)
      } catch {
        onDone?.()
      }
      continue
    }
    if (eventName === 'analysisId') {
      console.log('[chat/message/send SSE] analysisId event (for backend screenshot):', joinedData)
      onAnalysisId?.(joinedData)
      continue
    }
    if (tryEmitMojingAgentJsonDataLine(joinedData, onData, onDone, onCard)) {
      continue
    }
    tryLogSseAgentFieldsFromJsonDataLine(joinedData, eventName)
    onData?.(joinedData)
  }
  return tail
}

export function createUtf8StreamDecoder(): {
  decode: (ab: ArrayBuffer | Uint8Array | null | undefined, final?: boolean) => string
} {
  try {
    if (typeof TextDecoder !== 'undefined') {
      const decoder = new TextDecoder('utf-8')
      return {
        decode(ab, final = false) {
          if (ab == null) return decoder.decode()
          const u8 = ab instanceof Uint8Array ? ab : new Uint8Array(ab)
          return decoder.decode(u8, { stream: !final })
        },
      }
    }
  } catch {
    /* fallback below */
  }
  let pending: Uint8Array<ArrayBufferLike> = new Uint8Array(0)
  function concatBytes(a: Uint8Array, b: Uint8Array): Uint8Array<ArrayBufferLike> {
    if (!a.length) return b
    if (!b.length) return a
    const out = new Uint8Array(a.length + b.length)
    out.set(a, 0)
    out.set(b, a.length)
    return out
  }
  function utf8BytesToString(bytes: Uint8Array): string {
    let out = ''
    let i = 0
    while (i < bytes.length) {
      const c = bytes[i++]
      if (c < 0x80) {
        out += String.fromCharCode(c)
      } else if (c < 0xe0) {
        const c2 = bytes[i++] & 0x3f
        out += String.fromCharCode(((c & 0x1f) << 6) | c2)
      } else if (c < 0xf0) {
        const c2 = bytes[i++] & 0x3f
        const c3 = bytes[i++] & 0x3f
        out += String.fromCharCode(((c & 0x0f) << 12) | (c2 << 6) | c3)
      } else {
        const c2 = bytes[i++] & 0x3f
        const c3 = bytes[i++] & 0x3f
        const c4 = bytes[i++] & 0x3f
        let u = ((c & 0x07) << 18) | (c2 << 12) | (c3 << 6) | c4
        u -= 0x10000
        out += String.fromCharCode(0xd800 + (u >> 10))
        out += String.fromCharCode(0xdc00 + (u & 0x3ff))
      }
    }
    return out
  }
  function calcIncompleteTailLen(bytes: Uint8Array): number {
    const len = bytes.length
    if (len === 0) return 0
    let cont = 0
    for (let i = len - 1; i >= 0; i--) {
      const v = bytes[i]
      if ((v & 0xc0) === 0x80) cont += 1
      else break
      if (cont >= 3) break
    }
    const startIndex = len - 1 - cont
    if (startIndex < 0) return len
    const start = bytes[startIndex]
    let expected = 1
    if ((start & 0x80) === 0x00) expected = 1
    else if ((start & 0xe0) === 0xc0) expected = 2
    else if ((start & 0xf0) === 0xe0) expected = 3
    else if ((start & 0xf8) === 0xf0) expected = 4
    else return 0
    const actual = cont + 1
    if (expected > actual) return actual
    return 0
  }
  return {
    decode(ab, final = false) {
      if (ab != null) {
        const u8 = ab instanceof Uint8Array ? ab : new Uint8Array(ab)
        pending = concatBytes(pending, u8)
      }
      if (pending.length === 0) return ''
      const tailLen = final ? 0 : calcIncompleteTailLen(pending)
      const bodyLen = pending.length - tailLen
      const body = bodyLen > 0 ? pending.slice(0, bodyLen) : new Uint8Array(0)
      const tail = tailLen > 0 ? pending.slice(bodyLen) : new Uint8Array(0)
      pending = tail
      if (body.length === 0) return ''
      return utf8BytesToString(body)
    },
  }
}

function emitPlainTextFallback(
  text: string,
  onData: SseStreamHandlers['onData'],
  onDone: SseStreamHandlers['onDone'],
): boolean {
  const s = String(text ?? '')
  if (!s) return false
  if (s.includes('data:')) return false
  const t = s.trim()
  if (!t) return false
  if ((t.startsWith('{') && t.endsWith('}')) || (t.startsWith('[') && t.endsWith(']'))) {
    return false
  }
  onData?.(s)
  onDone?.()
  return true
}

function tryParseCommonResultText(text: string): ApiResponse | null {
  const trimmed = String(text || '').trim()
  if (!trimmed || !trimmed.startsWith('{') || !trimmed.endsWith('}')) return null
  try {
    const body = JSON.parse(trimmed) as ApiResponse
    return typeof body.code === 'number' ? body : null
  } catch {
    return null
  }
}

function createSseApiError(body: ApiResponse): Error {
  return new Error(body.msg || `业务错误（code=${body.code}）`)
}

type AnyRecord = Record<string, unknown>

function asRecord(value: unknown): AnyRecord {
  return value && typeof value === 'object' && !Array.isArray(value)
    ? value as AnyRecord
    : {}
}

/**
 * 历史接口在不同 HotGo 版本里可能返回 card 对象，也可能返回 card_json
 * 字符串。统一在 API 边界解码，避免消息已经落库但前端因字段形态不同丢卡。
 */
function parseCardRecord(value: unknown): AnyRecord | undefined {
  let current = value
  for (let i = 0; i < 2; i += 1) {
    const objectValue = asRecord(current)
    if (Object.keys(objectValue).length > 0) return objectValue
    if (typeof current !== 'string') return undefined
    try {
      current = JSON.parse(current)
    } catch {
      return undefined
    }
  }
  const objectValue = asRecord(current)
  return Object.keys(objectValue).length > 0 ? objectValue : undefined
}

function parseHistoryCard(item: AnyRecord): AnyRecord | undefined {
  return parseCardRecord(item.card)
    || parseCardRecord(item.card_json)
    || parseCardRecord(item.cardJson)
}

function unwrapHotGoResult(value: unknown): AnyRecord {
  const root = asRecord(value)
  const result = asRecord(root.result)
  return Object.keys(result).length > 0 ? result : root
}

function stringValue(value: unknown): string {
  if (value === undefined || value === null) return ''
  return String(value)
}

function numberValue(value: unknown): number | undefined {
  if (value === undefined || value === null || value === '') return undefined
  const n = Number(value)
  return Number.isFinite(n) ? n : undefined
}

function chatTypeToSessionType(type?: number): string {
  switch (type) {
    case 3:
      return 'skin_diary'
    case 2:
      return 'deep_report'
    case 1:
      return 'hardware_dialogue'
    default:
      return 'app_chat'
  }
}

function sessionTypeToChatType(sessionType: string): number {
  switch (sessionType) {
    case 'skin_diary':
      return 3
    case 'deep_report':
      return 2
    case 'hardware_dialogue':
      return 1
    default:
      return 0
  }
}

function normalizeChatSession(raw: unknown): ChatSessionVO {
  const item = asRecord(raw)
  const sessionType = stringValue(item.session_type || item.sessionType)
  const last = asRecord(item.lastMessage || item.last_message)
  return {
    sessionId: stringValue(item.sessionId || item.session_id),
    title: stringValue(item.title),
    type: numberValue(item.type) ?? sessionTypeToChatType(sessionType),
    status: numberValue(item.status) ?? 0,
    deviceId: numberValue(item.deviceId || item.device_id),
    lastMessage: Object.keys(last).length
      ? {
          content: stringValue(last.content),
          messageType: stringValue(last.messageType || last.message_type),
          sendTime: stringValue(last.sendTime || last.send_time || last.created_at),
        }
      : undefined,
    createTime: stringValue(item.createTime || item.created_at || item.createdAt),
    updateTime: stringValue(item.updateTime || item.updated_at || item.updatedAt),
  }
}

function normalizeChatMessage(raw: unknown): ChatMessageVO {
  const item = asRecord(raw)
  return {
    messageId: stringValue(item.messageId || item.message_id),
    segmentId: stringValue(item.segmentId || item.segment_id),
    turnId: stringValue(item.turnId || item.turn_id),
    senderType: stringValue(item.senderType || item.sender_type),
    messageType: stringValue(item.messageType || item.message_type),
    content: stringValue(item.content),
    imageUrl: stringValue(item.imageUrl || item.image_url),
    thumbnailUrl: stringValue(item.thumbnailUrl || item.thumbnail_url),
    voiceUrl: stringValue(item.voiceUrl || item.voice_url),
    voiceDuration: numberValue(item.voiceDuration || item.voice_duration),
    voiceText: stringValue(item.voiceText || item.voice_text),
    sendTime: stringValue(item.sendTime || item.created_at || item.createdAt),
    card: parseHistoryCard(item),
  }
}

function normalizeCreateSessionResponse(resp: ApiResponse<unknown>): ApiResponse<ChatSessionCreateRespVO> {
  const root = unwrapHotGoResult(resp.data)
  const session = Object.keys(asRecord(root.session)).length > 0 ? asRecord(root.session) : root
  return {
    ...resp,
    data: {
      sessionId: stringValue(session.sessionId || session.session_id),
      title: stringValue(session.title),
    },
  }
}

function normalizeSessionListResponse(resp: ApiResponse<unknown>): ApiResponse<ChatSessionListRespVO> {
  const root = unwrapHotGoResult(resp.data)
  const rawList = Array.isArray(root.list) ? root.list : []
  return {
    ...resp,
    data: {
      total: numberValue(root.total) ?? rawList.length,
      list: rawList.map(normalizeChatSession),
    },
  }
}

function normalizeHardwareSegment(value: unknown): HardwareDialogueSegment {
  const item = asRecord(value)
  return {
    segmentId: stringValue(item.segment_id), sessionId: stringValue(item.session_id),
    startedAt: stringValue(item.started_at), endedAt: stringValue(item.ended_at),
    roundCount: numberValue(item.round_count) || 0, messageCount: numberValue(item.message_count) || 0,
    preview: stringValue(item.preview), latestTurnId: stringValue(item.latest_turn_id),
    idle: item.idle === true,
    previousRoundCount: numberValue(item.previous_round_count) || 0,
    previousMessageCount: numberValue(item.previous_message_count) || 0,
    previousEndedAt: stringValue(item.previous_ended_at), previousPreview: stringValue(item.previous_preview),
  }
}

function normalizeHistoryResponse(resp: ApiResponse<unknown>): ApiResponse<ChatHistoryRespVO> {
  const root = unwrapHotGoResult(resp.data)
  const rawList = Array.isArray(root.messages)
    ? root.messages
    : Array.isArray(root.list)
      ? root.list
      : []
  return {
    ...resp,
    data: {
      total: numberValue(root.total) ?? rawList.length,
      list: rawList.map(normalizeChatMessage),
    },
  }
}

function normalizeMediaAssetResponse(resp: ApiResponse<unknown>): ApiResponse<ChatImageUploadRespVO> {
  const root = unwrapHotGoResult(resp.data)
  const asset = asRecord(root.asset)
  const imageUrl = stringValue(root.stable_url || asset.media_url || root.media_url)
  const assetId = stringValue(asset.asset_id || root.asset_id)
  const uploadUrl = stringValue(root.upload_url)
  return {
    ...resp,
    data: {
      imageUrl,
      fileId: assetId,
      uploadUrl,
    },
  }
}

function mediaObjectKey(kind: 'image' | 'voice', filePath: string, sessionId?: string): string {
  const cleanName = String(filePath || '')
    .split(/[\\/]/)
    .pop()
    ?.replace(/[^\w.-]+/g, '_') || `${Date.now()}`
  return `app-chat/${sessionId || 'sessionless'}/${kind}/${Date.now()}-${cleanName}`
}

function inferMimeType(kind: 'image' | 'voice', filePath: string): string {
  const lower = String(filePath || '').toLowerCase()
  if (kind === 'voice') {
    if (lower.endsWith('.mp3')) return 'audio/mpeg'
    if (lower.endsWith('.wav')) return 'audio/wav'
    return 'audio/mp4'
  }
  if (lower.endsWith('.png')) return 'image/png'
  if (lower.endsWith('.webp')) return 'image/webp'
  return 'image/jpeg'
}

// ---------------------------------------------------------------------------
// 已登录用户 — ChatApi
// ---------------------------------------------------------------------------

/** `request.ts` 默认 8s，ngrok/冷启动下 chat 接口易 timeout；会话类 JSON 用 60s */
const CHAT_JSON_TIMEOUT_MS = 60000
/**
 * SSE（文本/图片共用 `/chat/message/send`）：`wx.request` + `enableChunked`。
 * 图片链路后端可能长时间下载/转码无首包，易触发 `request:fail`；需显著大于默认 60s。
 * 建议不低于 **120000（120s）**；此处取 **600000（10min）** 作长空闲容忍（可按项目改为 120000～600000）。
 * 请与 `app.json` 的 `networkTimeout.request` 保持同量级。
 */
const CHAT_SSE_TIMEOUT_MS = 600000

//检查坐标
export function normalizeUserLocation(value?: UserLocationReqVO | null): UserLocationReqVO | undefined {
  if (!value) return undefined
  const latitude = Number(value.latitude)
  const longitude = Number(value.longitude)
  if (!Number.isFinite(latitude) || latitude < -90 || latitude > 90) return undefined
  if (!Number.isFinite(longitude) || longitude < -180 || longitude > 180) return undefined
  if (value.coordinateType !== 'wgs84') return undefined
  return { latitude, longitude, coordinateType: 'wgs84' }
}

/**向微信要当前位置 定位失败或用户拒绝授权时返回 undefined，聊天继续发送。 */
export function getAuthorizedUserLocation(): Promise<UserLocationReqVO | undefined> {
  if (typeof wx === 'undefined' || typeof wx.getLocation !== 'function') {
    return Promise.resolve(undefined)
  }
  return new Promise((resolve) => {
    wx.getLocation({
      type: 'wgs84',
      success(result) {
        resolve(normalizeUserLocation({
          latitude: Number(result.latitude),
          longitude: Number(result.longitude),
          coordinateType: 'wgs84',
        }))
      },
      fail() {
        resolve(undefined)
      },
    })
  })
}

export const ChatApi = {
  /** POST /chat/session/create */
  createSession(data: ChatSessionCreateReqVO, custom?: Partial<RequestCustom>) {
    return request<unknown>({
      url: MOJING_CHAT_SESSIONS_PATH,
      method: 'POST',
      data: {
        title: data.title,
        session_type: chatTypeToSessionType(data.type),
        device_id: data.deviceId === undefined || data.deviceId === null ? '' : String(data.deviceId),
      },
      timeout: CHAT_JSON_TIMEOUT_MS,
      custom: {
        showLoading: false,
        showError: false,
        auth: true,
        ...custom,
      },
    }).then(normalizeCreateSessionResponse)
  },

  /** GET /chat/session/list?pageNo=&pageSize=&type= */
  listSessions(params?: ChatSessionListQuery, custom?: Partial<RequestCustom>) {
    return request<unknown>({
      url: MOJING_CHAT_SESSIONS_PATH,
      method: 'GET',
      params: {
        pageNo: params?.pageNo,
        pageSize: params?.pageSize,
        type: params?.type,
      },
      timeout: CHAT_JSON_TIMEOUT_MS,
      custom: {
        showLoading: false,
        showError: false,
        auth: true,
        ...custom,
      },
    }).then(normalizeSessionListResponse)
  },

  /** DELETE /chat/session/delete?sessionId= */
  deleteSession(sessionId: string, custom?: Partial<RequestCustom>) {
    return request<boolean>({
      url: `${MOJING_CHAT_SESSIONS_PATH}/${encodeURIComponent(sessionId)}`,
      method: 'DELETE',
      timeout: CHAT_JSON_TIMEOUT_MS,
      custom: {
        showLoading: false,
        showError: false,
        auth: true,
        ...custom,
      },
    })
  },

  listHardwareSegments(params: { before?: string; pageSize?: number; currentSessionId?: string } = {}, custom?: Partial<RequestCustom>) {
    return request<unknown>({
      url: '/mojing/chat/hardware-segments', method: 'GET',
      params: { before: params.before, page_size: params.pageSize || 20, current_session_id: params.currentSessionId },
      timeout: CHAT_JSON_TIMEOUT_MS,
      custom: { showLoading: false, showError: false, auth: true, ...custom },
    }).then((resp): ApiResponse<HardwareSegmentsResponse> => {
      const root = unwrapHotGoResult(resp.data)
      return { ...resp, data: {
        segments: (Array.isArray(root.segments) ? root.segments : []).map(normalizeHardwareSegment),
        currentTurn: (Array.isArray(root.current_turn) ? root.current_turn : []).map(normalizeChatMessage),
        serverNow: stringValue(root.server_now), hasMore: root.has_more === true,
        nextCursor: stringValue(root.next_cursor),
      } }
    })
  },

  getHardwareSegmentMessages(params: { sessionId: string; segmentId: string; after?: string; excludeTurnId?: string; pageSize?: number }, custom?: Partial<RequestCustom>) {
    return request<unknown>({
      url: `${MOJING_CHAT_SESSIONS_PATH}/${encodeURIComponent(params.sessionId)}/hardware-segments/${encodeURIComponent(params.segmentId)}/messages`,
      method: 'GET',
      params: { after: params.after, exclude_turn_id: params.excludeTurnId, page_size: params.pageSize || 100 },
      timeout: CHAT_JSON_TIMEOUT_MS,
      custom: { showLoading: false, showError: false, auth: true, ...custom },
    }).then((resp): ApiResponse<HardwareSegmentMessagesResponse> => {
      const root = unwrapHotGoResult(resp.data)
      return { ...resp, data: {
        messages: (Array.isArray(root.messages) ? root.messages : []).map(normalizeChatMessage),
        hasMore: root.has_more === true, nextCursor: stringValue(root.next_cursor),
      } }
    })
  },

  /** GET /chat/history?sessionId=&pageNo=&pageSize= */
  getHistory(params: ChatHistoryQuery, custom?: Partial<RequestCustom>) {
    return request<unknown>({
      url: `${MOJING_CHAT_SESSIONS_PATH}/${encodeURIComponent(params.sessionId)}/messages`,
      method: 'GET',
      params: {
        pageNo: params.pageNo,
        pageSize: params.pageSize,
      },
      timeout: CHAT_JSON_TIMEOUT_MS,
      custom: {
        showLoading: false,
        showError: false,
        auth: true,
        ...custom,
      },
    }).then(normalizeHistoryResponse)
  },

  /** POST /chat/quick-question */
  sendQuickQuestion(data: QuickQuestionReqVO, custom?: Partial<RequestCustom>) {
    return request<QuickQuestionRespVO>({
      url: '/chat/quick-question',
      method: 'POST',
      data: { ...data },
      custom: { auth: true, ...custom },
    })
  },

  /**
   * POST /chat/image/upload — multipart，字段名 file；可选 sessionId
   * 返回完整 CommonResult（与 wx.uploadFile 一致，非 request 封装）
   */
  async uploadImage(options: { filePath: string; sessionId?: string }): Promise<ApiResponse<ChatImageUploadRespVO>> {
    const { filePath, sessionId } = options
    if (!filePath) {
      return Promise.reject(new Error('filePath is required'))
    }
    const uploaded = await uploadLocalFileToApi({
      wxApi: wx,
      filePath,
      url: buildApiUrl(`${MOJING_MEDIA_ASSETS_PATH}/upload`),
      header: buildSseOrUploadHeaders({ includeAuth: true }),
      formData: {
        source_type: 'app_chat_upload',
        session_id: sessionId || '',
      },
    })
    return normalizeMediaAssetResponse(uploaded as ApiResponse<unknown>)
  },

  /**
   * POST /mojing/media/assets — 为语音消息创建媒体资产，返回稳定 URL。
   */
  uploadVoice(options: {
    filePath: string
    duration?: number
    sessionId?: string
  }): Promise<ApiResponse<ChatVoiceUploadRespVO>> {
    const { filePath, duration, sessionId } = options
    if (!filePath) {
      return Promise.reject(new Error('filePath is required'))
    }
    return request<unknown>({
      url: MOJING_MEDIA_ASSETS_PATH,
      method: 'POST',
      data: {
        source_type: 'app_chat_upload',
        media_type: 'voice',
        object_key: mediaObjectKey('voice', filePath, sessionId),
        mime_type: inferMimeType('voice', filePath),
      },
      timeout: CHAT_JSON_TIMEOUT_MS,
      custom: {
        showLoading: false,
        showError: false,
        auth: true,
      },
    }).then((resp) => {
      const media = normalizeMediaAssetResponse(resp)
      return {
        ...resp,
        data: {
          voiceUrl: media.data?.imageUrl || '',
          duration,
        },
      }
    })
  },

  /**
   * POST /chat/message/send — SSE 流式（非 WebSocket）
   * 必须使用 wx.request + enableChunked；无法走 request() 的 JSON 封装
   *
   * **ngrok / 部分网关**：若出现 `net::ERR_HTTP2_PROTOCOL_ERROR` 且 payload 已是短 `imageUrl`，
   * 多为边缘 HTTP/2 与 chunked/SSE 不兼容。此处显式 `enableHttp2: false`、`enableQuic: false`，
   * 尽量走 HTTP/1.1；仍失败时请在本机反代上对 `/chat/message/send` 关闭 HTTP/2 或 `proxy_buffering off`。
   */
  sendMessageStream(payload: ChatAgentMessageSendReqVO, handlers: SseStreamHandlers = {}): Promise<void> {
    const hasCardId = Boolean(String(payload.cardId || '').trim())
    const hasOptionId = Boolean(String(payload.optionId || '').trim())
    // 决策确认不能降级成普通文字。否则页面会先显示用户气泡，
    // 但服务端不会执行卡片对应的业务动作。
    if (hasCardId !== hasOptionId) {
      const err = new Error('CARD_OPTION_INVALID')
      handlers.onError?.(err)
      return Promise.reject(err)
    }
    if (payload.userLocation === undefined && typeof wx !== 'undefined' && typeof wx.getLocation === 'function') {
      return getAuthorizedUserLocation().then((userLocation) => ChatApi.sendMessageStream(
        { ...payload, userLocation: userLocation || null },
        handlers,
      ))
    }
    const { onData, onDone, onError, onFirstChunk, onTask, onAnalysisId, onCard } = handlers
    const url = buildApiUrl(`${MOJING_CHAT_SESSIONS_PATH}/${encodeURIComponent(payload.sessionId)}/send`)
    const userLocation = normalizeUserLocation(payload.userLocation)
    const data: Record<string, string | UserLocationWire> = {
      content: payload.content || '',
      message_type: payload.messageType || 'text',
      media_asset_id: payload.mediaAssetId || '',
      image_url: payload.imageUrl || '',
      voice_url: payload.voiceUrl || '',
      analysis_id: payload.analysisId || '',
      report_id: payload.reportId || '',
    }
    if (userLocation) {
      data.user_location = {
        latitude: userLocation.latitude,
        longitude: userLocation.longitude,
        coordinate_type: userLocation.coordinateType,
      }
    }
    if (payload.cardId && payload.optionId) {
      data.card_id = payload.cardId
      data.option_id = payload.optionId
      if (payload.idempotencyKey) data.idempotency_key = payload.idempotencyKey
    }
    let firstChunkNotified = false
    let doneEmitted = false
    const notifyFirstChunk = () => {
      if (firstChunkNotified) return
      firstChunkNotified = true
      onFirstChunk?.()
    }
    const emitDoneOnce = (doneData?: Record<string, unknown>) => {
      if (doneEmitted) return
      doneEmitted = true
      onDone?.(doneData)
    }

    const requestOnce = (allowAuthRetry: boolean): Promise<void> => new Promise((resolve, reject) => {
      try {
        const utf8 = createUtf8StreamDecoder()
        let buf = ''
        let receivedChunkData = false
        const headers = buildSseOrUploadHeaders({ includeAuth: true })
        const rejectWithError = (err: unknown) => {
          onError?.(err)
          reject(err)
        }
        const refreshAndRetry = (err: unknown) => {
          refreshAccessTokenForRequest()
            .then((ok) => {
              if (!ok) {
                rejectWithError(err)
                return
              }
              requestOnce(false).then(resolve).catch(reject)
            })
            .catch(() => {
              rejectWithError(err)
            })
        }
        const handleApiErrorBody = (body: ApiResponse): boolean => {
          if (body.code === 0) return false
          const err = createSseApiError(body)
          if (body.code === 401 && allowAuthRetry) {
            refreshAndRetry(err)
            return true
          }
          rejectWithError(err)
          return true
        }
        const task = wx.request({
          url,
          method: 'POST',
          data,
          header: headers,
          enableChunked: true,
          /** 流式 SSE：避免 HTTP/2 帧与 chunked 在 ngrok 等链路上触发 PROTOCOL_ERROR */
          enableHttp2: false,
          enableQuic: false,
          responseType: 'arraybuffer',
          timeout: CHAT_SSE_TIMEOUT_MS,
          success(res) {
            try {
              if (res && typeof res.statusCode === 'number' && res.statusCode >= 400) {
                const err = new Error(`HTTP ${res.statusCode}`)
                if (res.statusCode === 401 && allowAuthRetry) {
                  refreshAndRetry(err)
                  return
                }
                rejectWithError(err)
                return
              }
              // With enableChunked, some WeChat runtimes also expose the full
              // response again in success.res.data. Do not replay it after it
              // has already been consumed by onChunkReceived.
              if (res?.data && !receivedChunkData) {
                const all =
                  typeof res.data === 'string' ? res.data : utf8.decode(res.data as ArrayBuffer, true)
                const body = tryParseCommonResultText(buf + all)
                if (body && handleApiErrorBody(body)) return
                notifyFirstChunk()
                buf += all
                const before = buf
                buf = parseAndEmitSse(buf, onData, emitDoneOnce, onAnalysisId, onCard)
                if (before === buf) {
                  emitPlainTextFallback(buf, onData, emitDoneOnce)
                }
              }
              const rest = utf8.decode(undefined, true)
              if (rest) {
                buf += rest
                buf = parseAndEmitSse(buf, onData, emitDoneOnce, onAnalysisId, onCard)
              }
              const body = tryParseCommonResultText(buf)
              if (body && handleApiErrorBody(body)) {
                return
              }
            } catch (e) {
              rejectWithError(e)
              return
            }
            emitDoneOnce()
            resolve()
          },
          fail(err) {
            rejectWithError(err)
          },
        })
        onTask?.(task)
        task.onChunkReceived((res) => {
          // TCP 层诊断：记录原始 chunk 大小和首字节到达时间
          const rawData = res.data as ArrayBuffer
          receivedChunkData = true
          notifyFirstChunk()
          sseDiag.recordRawChunk(rawData.byteLength)
          sseDiag.markFirstRawChunk()
          const chunk = utf8.decode(rawData, false)
          buf += chunk
          buf = parseAndEmitSse(buf, onData, emitDoneOnce, onAnalysisId, onCard)
        })
      } catch (e) {
        onError?.(e)
        reject(e)
      }
    })

    return requestOnce(true)
  },
}

// ---------------------------------------------------------------------------
// 游客 — GuestChatApi（X-Guest-Id）
// ---------------------------------------------------------------------------

export const GuestChatApi = {
  /** POST /guest/chat/session/create — body 仅 title 可选 */
  createGuestSession(data: GuestChatSessionCreateReqVO = {}, custom?: Partial<RequestCustom>) {
    const gid = getOrCreateGuestId()
    return request<ChatSessionCreateRespVO>({
      url: '/guest/chat/session/create',
      method: 'POST',
      data: { ...data },
      header: { 'X-Guest-Id': gid },
      custom: {
        showLoading: false,
        showError: false,
        ...custom,
      },
    })
  },

  /** GET /guest/chat/history?sessionId=&pageNo=&pageSize= */
  getGuestHistory(params: ChatHistoryQuery, custom?: Partial<RequestCustom>) {
    const gid = getOrCreateGuestId()
    return request<ChatHistoryRespVO>({
      url: '/guest/chat/history',
      method: 'GET',
      params: {
        sessionId: params.sessionId,
        pageNo: params.pageNo,
        pageSize: params.pageSize,
      },
      header: { 'X-Guest-Id': gid },
      custom: {
        showLoading: false,
        showError: false,
        ...custom,
      },
    })
  },

  /**
   * POST /guest/chat/message/send — SSE；请求头需 X-Guest-Id
   */
  sendGuestMessageStream(payload: ChatAgentMessageSendReqVO, handlers: SseStreamHandlers = {}): Promise<void> {
    const { onData, onDone, onError, onCard } = handlers
    const guestId = getOrCreateGuestId()
    const url = buildApiUrl(GUEST_CHAT_MESSAGE_SEND_PATH)
    const headers = buildSseOrUploadHeaders({ includeAuth: false, guestId })

    return new Promise((resolve, reject) => {
      try {
        const utf8 = createUtf8StreamDecoder()
        let buf = ''
        let receivedChunkData = false
        let doneEmitted = false
        const emitDoneOnce = (doneData?: Record<string, unknown>) => {
          if (doneEmitted) return
          doneEmitted = true
          onDone?.(doneData)
        }
        const rejectWithError = (err: unknown) => {
          onError?.(err)
          reject(err)
        }
        const task = wx.request({
          url,
          method: 'POST',
          data: payload,
          header: headers,
          enableChunked: true,
          enableHttp2: false,
          enableQuic: false,
          responseType: 'arraybuffer',
          timeout: CHAT_SSE_TIMEOUT_MS,
          success(res) {
            try {
              if (res && typeof res.statusCode === 'number' && res.statusCode >= 400) {
                const err = new Error(`HTTP ${res.statusCode}`)
                rejectWithError(err)
                return
              }
              if (res?.data && !receivedChunkData) {
                const all =
                  typeof res.data === 'string' ? res.data : utf8.decode(res.data as ArrayBuffer, true)
                const body = tryParseCommonResultText(buf + all)
                if (body && body.code !== 0) {
                  rejectWithError(createSseApiError(body))
                  return
                }
                buf += all
                const before = buf
                buf = parseAndEmitSse(buf, onData, emitDoneOnce, undefined, onCard)
                if (before === buf && buf) {
                  onData?.(String(buf))
                }
              }
              const body = tryParseCommonResultText(buf)
              if (body && body.code !== 0) {
                rejectWithError(createSseApiError(body))
                return
              }
            } catch (e) {
              rejectWithError(e)
              return
            }
            emitDoneOnce()
            resolve()
          },
          fail(err) {
            rejectWithError(err)
          },
        })
        task.onChunkReceived((res) => {
          receivedChunkData = true
          const chunk = utf8.decode(res.data, false)
          buf += chunk
          buf = parseAndEmitSse(buf, onData, emitDoneOnce, undefined, onCard)
        })
      } catch (e) {
        onError?.(e)
        reject(e)
      }
    })
  },
}

const chatApi = {
  chat: ChatApi,
  guest: GuestChatApi,
}

export default chatApi

export type { ApiResponse }
