import { isDismissedTaskCard, dismissTaskCard } from '../../utils/hub-task-dismissal'
import { historyDayStart, previousHistoryDay, historyWindow } from '../../utils/hub-history-window'
import { applyHubResultCacheTimes, readHubResultCache, writeHubResultCache } from '../../utils/hub-result-cache'
import { FIGMA_FAIRY_AVATAR } from '../../constants/figma-assets'
import { setNextPageTrigger, trackAction } from '../../utils/behavior-tracker'
import {
  CHAT_DETAIL_DEVICE_IMAGE,
  CHAT_DETAIL_DEVICE_SHEET_GEAR_ICON,
  CHAT_DETAIL_DEVICE_SHEET_SPARK_ICON,
  CHAT_DETAIL_REPORT_IMAGE,
} from '../../constants/ui-assets'
import {
  ChatApi,
  type ApiResponse,
  type ChatAgentMessageSendReqVO,
  type ChatImageUploadRespVO,
  type ChatMessageVO,
  type HardwareDialogueSegment,
} from '../../api/chat'
import {
  SKINCARE_RECOGNIZE_PENDING_IMAGE_KEY,
} from '../../api/skincare-cabinet'
import {
  createAiProtocolStream,
  splitChatHistoryAiToBubbleTexts,
  stripMojingAiProtocolForDisplay,
  type AiProtocolStreamHandle,
  type AiProtocolStreamMessage,
} from '../../utils/ai-protocol-stream'
import { mapDeepReportChatHistory } from '../../utils/deep-report-chat-presentation'
import DeviceApi from '../../api/device'
import DeepReportApi, { DeepReportChatApi, type DeepReportProgressRespVO } from '../../api/deep-report'
import SkinDiaryApi, {
  toHistoryListItem,
  type HistoryListItem,
  type SkinDiaryProgressRespVO,
  type SkinDiaryRespVO,
} from '../../api/skin-diary'
import SkinAnalysisApi from '../../api/skin-analysis'
import TaskApi, { type MojingTask } from '../../api/task'
import { mapDeviceListToSheetItems } from '../../utils/device-display-names'
import { setGenieLastReadMessageId } from '../../utils/genie-read-state'
import { getStoredUserDisplayName, getStoredUserId, substituteUserPlaceholders } from '../../utils/user-info'
import { getAccessToken, isLikelyNetworkFailure, toastNetworkUnavailable, isDeviceOfflineNetworkType } from '../../utils/request'
import { loadHubBootstrap } from '../../utils/hub-entry-bootstrap'
import {
  hardwareDialogueHandoffMsgKey,
  isHardwareDialogueHandoffMsgKey,
  type HardwareDialogueHandoff,
} from '../../utils/hardware-dialogue-handoff'
import { HARDWARE_SEGMENT_KEY_PREFIX, formatHardwareSegmentTime, hardwareSegmentHistoryView, isHardwarePresentationMessage } from '../../utils/hardware-dialogue-segments'
import { presentChatPhotos } from '../../utils/chat-photo-presentation'
import {
  SkincareCabinetApi,
  SKINCARE_CABINET_FOCUS_RETURN_ROUTE_STORAGE_KEY,
  SKINCARE_PRODUCT_LIST_FOCUS_ID_STORAGE_KEY,
} from '../../api/skincare-cabinet'
import { isEstablishedHubUser, resolvePreparation } from '../../utils/hub-preparation'
import {
  HUB_DAILY_GREETING,
  HUB_DAILY_GREETING_MSG_KEY,
  HUB_DAILY_INFO_HINT,
  HUB_DAILY_SUGGESTIONS,
  HUB_RELATION_COPY,
  buildDailyInfoFromTimeline,
  hubDailyPreambleFromCopy,
  hubDeviceStatusFromList,
  hubDeviceStatusLabel,
  hubResultSourceKind,
  hubTaskSourceKind,
  isHubDailyGreetingMsgKey,
  markHubInfoDismissed,
  markHubTaskViewed,
  readHubDismissedInfoKeys,
  readHubViewedTaskIds,
  historyRecordIdFromPageUrl,
  mirrorHandoffViewKey,
  pagePathWithoutQuery,
  resolveHubResultOpenTarget,
  sliceHubEntryVisibleMessages,
  type HubDeviceStatus,
  type HubPreamble,
} from '../../utils/hub-entry-state'
import {
  setPendingSkinDiaryOpenRecordId,
  takePendingSkinDiaryOpenRecordId,
} from '../../utils/skin-diary-history-selection'
import {
  mapGenerationProgressToHubFunctionCards,
  expandHubResultCardsForHistory,
  overlayHubClientMessages,
  filterDurableHubHistoryMessages,
  splitHubFunctionCards,
  upsertHubProcessMessages,
  upsertHubResultMessages,
  collapseDuplicateHubResultMessages,
  selectHubFirstScreenMessages,
  hubResultViewKeys,
  resultMatchesUnreadTask,
  hubResultCardsMatch,
  dedupeHubResultCards,
  mapServerFunctionCard,
  markDecisionOptionSelected,
  isCompletedDecisionCard,
  isFinishedHubProcessCard,
  isDismissedHubInfoMessage,
  decisionConfirmIdempotencyKey,
  dedupeHubProcessCards,
  filterProcessCardsCoveredByResults,
  hubProcessIdentity,
  hubProcessMessageKey,
  hubProcessTaskId,
  liveTaskCoveredByResults,
  hubResultMessageKey,
  mapProgressCardToHubFunctionCard,
  type HubFunctionCardView,
} from '../../utils/hub-function-card'
import {
  consumeHubTempReturn,
  rememberHubTempReturn,
} from '../../utils/hub-temp-return'
import {
  HUB_PLACEHOLDER_OPEN,
  computeHubWindowStartIndex,
  hubPlaceholderForPhase,
  hubSuggestionsForPhase,
  hubTurnDisplayLabel,
  isTopicShiftSend,
  mergeHubConversation,
  overlayPersistedHubTurns,
  persistHubTurnsFromMessages,
  resolvePreviousRoundChrome,
  readPersistedHubTurns,
  resolveClosedTurnAnchor,
  resolveHubRoundPhase,
  resultTitlesFromCompletedProgress,
  sliceHubCurrentRound,
  stripTimeMessages,
  type HubRoundPhase,
} from '../../utils/hub-turn-state'
import { syncCustomTabBarForPage } from '../../utils/skin-diary-tab'
import { bumpChatListActivityForConversationType } from '../../utils/chat-list-activity'
import { sseDiag } from '../../utils/sse-diagnostics'
import { wsManager } from '../../utils/ws-manager'
import {
  createDeferredMessageSync,
  type DeferredMessageSync,
} from '../../utils/deferred-message-sync'
import {
  createLatestRequestGuard,
  historyContainsPendingTurn,
} from '../../utils/hardware-dialogue-refresh'
import {
  createDeferredTaskSync,
  type DeferredTaskSync,
} from '../../utils/deferred-task-sync'
import {
  taskRealtimeManager,
  type TaskChangedEvent,
  type TaskSyncSignal,
} from '../../utils/task-realtime-manager'
import {
  GENERATION_PROGRESS_DISPLAY_STAGE_CODE,
  GENERATION_PROGRESS_DISPLAY_SURFACE,
  getGenerationProgressDisplayStorageKey,
  readDeepReportDisplayProgress,
  saveDeepReportDisplayProgress,
} from '../../utils/generation-progress-display'
import {
  getGenerationProgressCardPresentation,
  resolveDeepReportDetailId,
  resolveSkinDiaryDetailIds,
  skincareCabinetCompletedPromptRemainingMs,
  uniqueDetailIds,
} from '../../utils/generation-progress-card'
import { externalTaskProgressCeiling, externalTaskProgressChaseStep, externalTaskProgressTarget } from '../../utils/external-task-progress'

/** Agent first-token 内部控制标记：历史遗留数据可能带此前缀，展示前必须剥离 */
const FIRST_TOKEN_CONTEXT_PREFIX = '【已发送给用户的第一气泡，可以延续这条消息继续输出】'

/** 硬件对话流式增量事件（来自 Centrifuge messages.chunk） */
interface MessageChunkEvent {
  sessionId: string
  messageId?: string
  text: string
  userText?: string
  final: boolean
  persisted?: boolean
  ingressId?: string
  seq?: number
}

interface PendingHardwareTurn {
  sessionId: string
  messageId: string
  ingressId: string
  userText: string
  assistantText: string
  startedAt: number
  previousTurnId?: string
}

interface HardwareHistoryFetchResult {
  ok: boolean
  sessionFound: boolean
  sessionId: string
  messages: ChatMessage[]
  msgKeys: Set<string>
  segments?: HardwareDialogueSegment[]
  currentTurn?: ChatMessageVO[]
  nextCursor?: string
  hasMore?: boolean
  serverNow?: string
}
import {
  buildCompletedProgressViewKeys,
  hasViewedCompletedProgress,
  markCompletedProgressViewed,
} from '../../utils/generation-progress-viewed'

/** 与 pages/chat/index 一致，用于 /chat/history */
const MOJING_CHAT_SESSION_STORAGE_KEY = 'mojing-chat-active-session-id'

/** 魔镜精灵页消息缓存：进入页面先渲染缓存再后台刷新，避免每次都要等接口返回 */
const GENIE_MESSAGES_CACHE_KEY = 'mojing-genie-messages-cache'

function accountStorageKey(base: string): string {
  const userId = getStoredUserId()
  return userId ? `${base}:${userId}` : `${base}:anonymous`
}

/** 与 index.scss .chat-page__nav 区域一致，用于从屏幕高度扣减 */
const CHAT_DETAIL_NAV_BAR_PX = 60
/** 有待传图时 .input-bar 上白边 12，与 wxml 仅此时非 input-bar--tight 一致 */
const INPUT_BAR_TOP_PAD_WITH_PENDING_PX = 12
/** 无待传图：上沿不留白，与 .input-bar--tight 一致 */
const INPUT_BAR_TOP_PAD_TIGHT_PX = 0
/** 单行「问问魔镜精灵」+ +/发送 行高（.input-card--single-row / .input-card__row） */
const INPUT_ROW_PX = 48
/** 魔镜精灵：输入框上方双生成进度胶囊（Figma 253:5029）高度 + 与输入框间距 */
const GENIE_GENERATION_PROGRESS_STRIP_PX = 41
/** 中枢对话区功能卡在输入条上方占用的高度（与卡片内容大致对齐） */
const HUB_FUNCTION_CARD_UNIT_PX = 100
/** 魔镜有待传图：.input-card__pending 区块高度，与 index.scss 一致 */
const PENDING_BLOCK_PX = 80
const PENDING_PREVIEW_GAP_PX = 0
/** 列表与输入条之间不再人为减高度；此前 10px 会在底栏上方露出一条页面白底 */
const MSG_LIST_STRIP_FUDGE_PX = 0

/** 最新消息与输入区/键盘间距：用列表末尾占位 height 控制（非 .msg-list 底 padding 白条） */
const MSG_LIST_TAIL_GAP_BASE_PX = 24
const MSG_LIST_TAIL_GAP_KEYBOARD_EXTRA_PX = 22
/** 底栏主体 66px（原稿 56px 上拉 10px）；输入框停在导航主体上方，外层再留稿面间距。 */
const HUB_TAB_BAR_VISUAL_PX = 66
/** Figma 36:1201 → 36:1208：输入框底到 Tab 顶约 3px。 */
const HUB_INPUT_GAP_ABOVE_TABS_PX = 3
// Figma 36:1192：建议词 29px + 到输入框的 7px 间距。
const HUB_SUGGESTION_ROW_PX = 36
const HUB_PREAMBLE_PX = 78
const HUB_HARDWARE_HANDOFF_PX = 82
const HUB_RETRY_ROW_PX = 40
const HUB_SKELETON_ROW_PX = 28
/** 键盘收起后，原生视口 / 输入栏坐标会滞后一帧；这期间不能把压缩高度写成静息基准。 */
const COMPOSER_KEYBOARD_SETTLE_MS = 400
function computeMsgListTailGapPx(keyboardBottomPx: number): number {
  const kb = keyboardBottomPx || 0
  return MSG_LIST_TAIL_GAP_BASE_PX + (kb > 0 ? MSG_LIST_TAIL_GAP_KEYBOARD_EXTRA_PX : 0)
}

function computeHubChromePx(data: {
  fromHub?: boolean
  isHubTab?: boolean
  hubPreamble?: unknown
  hubPreviousRound?: unknown
  hubHardwareHandoff?: unknown
  hubViewingHistory?: boolean
  hubBootstrapFailed?: boolean
  hubBootstrapLoading?: boolean
  hubSuggestions?: string[]
  hubBottomInsetPx?: number
}): number {
  if (!data.fromHub) return 0
  // custom-tab-bar 在不同基础库/设备上可能覆盖页面，也可能带额外安全区。
  // 使用实测的底栏占位，保证消息列表与 fixed 输入栏采用同一几何基准。
  let extra = Math.max(0, Number(data.hubBottomInsetPx) || HUB_TAB_BAR_VISUAL_PX)
  if (data.hubSuggestions && data.hubSuggestions.length) extra += HUB_SUGGESTION_ROW_PX
  if (data.hubViewingHistory) return extra
  if (data.hubHardwareHandoff) extra += HUB_HARDWARE_HANDOFF_PX
  if (data.hubPreviousRound) extra += HUB_HARDWARE_HANDOFF_PX
  if (!data.hubHardwareHandoff && data.hubPreamble) extra += HUB_PREAMBLE_PX
  else if (data.hubBootstrapFailed) extra += HUB_RETRY_ROW_PX
  else if (data.hubBootstrapLoading) extra += HUB_SKELETON_ROW_PX
  return extra
}

function hubBottomInsetForPage(fromHub?: boolean, isHubTab?: boolean): number {
  if (!fromHub) return 0
  // 首帧先按 66px 导航主体避让。Tab 根页渲染后会用真实高度
  // （含设备安全区）覆盖该值，避免固定猜高度在不同设备上漂移。
  void isHubTab
  return HUB_TAB_BAR_VISUAL_PX
}

function hubInputBottomPadPx(
  fromHub: boolean | undefined,
  safeAreaBottom: number,
  keyboardBottom = 0,
): number {
  if (keyboardBottom > 0) return 12
  if (fromHub) return HUB_INPUT_GAP_ABOVE_TABS_PX
  return Math.max(safeAreaBottom, 8)
}

/**
 * 根据底栏占用反推消息列表高度（有待传图：上 12 + 预览块 + 输入行 + safe；无上白边时 top pad=0）。
 * 列表与底栏衔接处不再预留 MSG_LIST_STRIP_FUDGE（避免露白）。
 */
function computeMsgListHeights(
  win: WechatMiniprogram.SystemInfo,
  safeAreaBottom: number,
  hasPendingPhoto: boolean,
  pageType: string,
  hasGenerationProgress: boolean,
  hubChromePx = 0,
  hubFunctionCardCount = 0,
): { msgListHeightPx: number; msgListBaseHeightPx: number } {
  const { statusBarHeight, screenHeight, windowHeight } = win
  const safeB = Math.max(safeAreaBottom, 8)
  const cardInnerPx =
    pageType === 'genie' && hasPendingPhoto
      ? PENDING_BLOCK_PX + PENDING_PREVIEW_GAP_PX + INPUT_ROW_PX
      : INPUT_ROW_PX
  const inputBarTopPadPx =
    pageType === 'genie' && hasPendingPhoto
      ? INPUT_BAR_TOP_PAD_WITH_PENDING_PX
      : INPUT_BAR_TOP_PAD_TIGHT_PX
  const generationProgressPx =
    pageType === 'genie' && hasGenerationProgress ? GENIE_GENERATION_PROGRESS_STRIP_PX : 0
  const hubCardsPx =
    pageType === 'genie' && hubFunctionCardCount > 0
      ? hubFunctionCardCount * HUB_FUNCTION_CARD_UNIT_PX
      : 0
  const inputStripPx =
    inputBarTopPadPx + generationProgressPx + hubCardsPx + cardInnerPx + safeB + MSG_LIST_STRIP_FUDGE_PX
  // windowHeight 是小程序页面真正可布局的 viewport 高度；screenHeight
  // 包含系统底部区域，在 fixed 输入栏 + 自定义 Tab 场景会把列表算高，
  // 导致滚到底部时最后一条消息被输入栏盖住。
  const screenH = windowHeight || screenHeight || 667
  const statusH = statusBarHeight || 0
  const msgListHeightPx = Math.max(
    120,
    Math.floor(screenH - statusH - CHAT_DETAIL_NAV_BAR_PX - inputStripPx - hubChromePx),
  )
  return { msgListHeightPx, msgListBaseHeightPx: msgListHeightPx }
}

/** 过短视为误触，不进入上传 / STT */
const VOICE_MIN_DURATION_MS = 500

/**
 * 麦克风授权：已拒绝则弹窗引导 `wx.openSetting`；未请求过则 `wx.authorize`
 */
function ensureRecordPermission(): Promise<boolean> {
  return new Promise((resolve) => {
    wx.getSetting({
      success: (res) => {
        const st = res.authSetting['scope.record']
        if (st === true) {
          resolve(true)
          return
        }
        if (st === false) {
          wx.showModal({
            title: '需要麦克风权限',
            content: '你此前拒绝了麦克风授权。使用语音输入需在设置中开启麦克风。',
            confirmText: '去设置',
            cancelText: '取消',
            success: (m) => {
              if (!m.confirm) {
                resolve(false)
                return
              }
              wx.openSetting({
                success: (s) => resolve(s.authSetting['scope.record'] === true),
                fail: () => resolve(false),
              })
            },
          })
          return
        }
        wx.authorize({
          scope: 'scope.record',
          success: () => resolve(true),
          fail: () => {
            wx.showModal({
              title: '需要麦克风权限',
              content: '使用语音输入需要麦克风权限，请在设置中开启。',
              confirmText: '去设置',
              cancelText: '取消',
              success: (m) => {
                if (!m.confirm) {
                  resolve(false)
                  return
                }
                wx.openSetting({
                  success: (s) => resolve(s.authSetting['scope.record'] === true),
                  fail: () => resolve(false),
                })
              },
            })
          },
        })
      },
      fail: () => resolve(false),
    })
  })
}

/** 魔镜发图 upload 目标上限，超出则继续降 `wx.compressImage` 的 quality */
const MAX_CHAT_IMAGE_UPLOAD_BYTES = 500 * 1024
/** 优先 80，仍超限则逐级降质（仅对 JPG 等生效，见微信文档） */
const CHAT_IMAGE_COMPRESS_QUALITIES: readonly number[] = [80, 65, 50, 35]

function getLocalFileSizeBytes(filePath: string): Promise<number> {
  return new Promise((resolve) => {
    try {
      wx.getFileSystemManager().getFileInfo({
        filePath,
        success: (r) => resolve(typeof r.size === 'number' ? r.size : 0),
        fail: () => resolve(0),
      })
    } catch {
      resolve(0)
    }
  })
}

function compressImageOnce(src: string, quality: number): Promise<string> {
  return new Promise((resolve) => {
    wx.compressImage({
      src,
      quality,
      success: (res) => resolve(res.tempFilePath || src),
      fail: () => resolve(src),
    })
  })
}

/**
 * `chooseMedia` 已用 compressed 后，再用 `compressImage` 压到约 80 质量；
 * 若仍大于 500KB，按 CHAT_IMAGE_COMPRESS_QUALITIES 继续降质，尽量控制上传体积。
 */
async function compressImageForChatUpload(src: string): Promise<string> {
  let path = src
  for (let i = 0; i < CHAT_IMAGE_COMPRESS_QUALITIES.length; i++) {
    const q = CHAT_IMAGE_COMPRESS_QUALITIES[i]
    path = await compressImageOnce(path, q)
    const bytes = await getLocalFileSizeBytes(path)
    if (bytes === 0 || bytes <= MAX_CHAT_IMAGE_UPLOAD_BYTES) {
      break
    }
  }
  return path
}

/** 从上传接口 JSON 取出远端图片地址（禁止把本地路径写入 send） */
function pickUploadedImageUrl(data: ChatImageUploadRespVO | undefined): string {
  if (!data) return ''
  const fromUrl = String(data.imageUrl || '').trim()
  if (fromUrl) return fromUrl
  const fid = String(data.fileId || '').trim()
  if (fid) {
    console.error(
      '[chat-detail] upload 响应仅有 fileId，缺少可请求的 http(s) imageUrl，请在后端返回直链或在前端配置 fileId→URL 规则',
      fid,
    )
  }
  return ''
}

const MAX_REASONABLE_URL_LEN = 8192
const MAX_REASONABLE_TEXT_LEN = 32000

/** 确保 send 里不会出现 wxfile / base64 / 本地路径，避免 HTTP/2 大包或网关错误 */
function assertSafeImageSendPayload(
  payload: Pick<ChatAgentMessageSendReqVO, 'content' | 'imageUrl'>,
  localTempPath: string,
): void {
  const imageUrl = String(payload.imageUrl || '').trim()
  const content = payload.content != null ? String(payload.content) : ''

  if (!imageUrl) {
    throw new Error('imageUrl 为空，请检查 upload 响应中的 imageUrl')
  }
  if (imageUrl.length > MAX_REASONABLE_URL_LEN) {
    throw new Error(`imageUrl 过长（${imageUrl.length}），疑似 Base64，应为短链接`)
  }
  if (imageUrl === localTempPath || /wxfile:\/\//i.test(imageUrl) || /^file:\/\//i.test(imageUrl)) {
    throw new Error('imageUrl 不能使用本地临时路径')
  }
  if (/^data:/i.test(imageUrl)) {
    throw new Error('imageUrl 不能为 data: Base64')
  }
  if (content.length > MAX_REASONABLE_TEXT_LEN) {
    throw new Error('content 过长，疑似误塞入图片数据')
  }
  if (/^data:/i.test(content) || /wxfile:\/\//i.test(content)) {
    throw new Error('content 不能包含本地路径或 data: 数据')
  }
}

function logSendMessageStreamPayload(payload: ChatAgentMessageSendReqVO, label: string) {
  const clip = (s: string | undefined, max: number) => {
    if (s == null) return '(undefined)'
    if (s.length <= max) return s
    return `${s.slice(0, max)}…[len=${s.length}]`
  }
  const imageUrl = payload.imageUrl || ''
  const content = payload.content ?? ''
  console.log(`[chat-detail] ${label} sendMessageStream 最终 payload（字段摘要）:`, {
    sessionId: payload.sessionId,
    messageType: payload.messageType,
    content: clip(content, 200),
    contentLength: content.length,
    imageUrl: clip(imageUrl, 240),
    imageUrlLength: imageUrl.length,
    analysisId: payload.analysisId,
    cardId: payload.cardId,
    optionId: payload.optionId,
    idempotencyKey: payload.idempotencyKey,
  })
  console.log(
    `[chat-detail] ${label} sendMessageStream 最终 payload JSON:`,
    JSON.stringify(payload),
  )
}

/** 首条 Bot 文案中的 {username}/{nickname} 等与本地昵称对齐（无昵称时用「你」） */
function applyFirstAiWelcomeNickname(messages: ChatMessage[]): ChatMessage[] {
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

function resolveHistoryRowTimes(rows: ChatMessageVO[]): number[] {
  const times = (rows || []).map((row) => parseSendTimeMs(row.sendTime))
  let cursor = 0
  while (cursor < times.length) {
    if (times[cursor] > 0) {
      cursor += 1
      continue
    }

    const start = cursor
    while (cursor < times.length && times[cursor] <= 0) cursor += 1
    const end = cursor
    const previous = start > 0 ? times[start - 1] : 0
    const next = end < times.length ? times[end] : 0
    const count = end - start

    for (let i = 0; i < count; i += 1) {
      if (previous > 0 && next > previous) {
        // 在相邻的真实时间之间均匀补齐，保持历史接口返回的顺序。
        times[start + i] = previous + Math.floor(((next - previous) * (i + 1)) / (count + 1))
      } else if (previous > 0) {
        // 缺失时间发生在历史末尾：接在上一条真实消息之后。
        times[start + i] = previous + i + 1
      } else if (next > 0) {
        // 缺失时间发生在历史开头：放在下一条真实消息之前。
        times[start + i] = next - (count - i)
      }
      // 整批历史都没有时间时保持 0；后续不会再伪造当前时间。
    }
  }
  return times
}

function mapHistoryVosToMessages(rows: ChatMessageVO[]): ChatMessage[] {
  const out: ChatMessage[] = []
  const rowTimes = resolveHistoryRowTimes(rows)
  ;(rows || []).forEach((m, i) => {
    const isUser = m.senderType === 'user'
    const sentAtMs = rowTimes[i] || 0
    let content = (m.content || '').trim()
    // 历史遗留：first-token 内部控制标记不应展示给用户
    if (!isUser && content.startsWith(FIRST_TOKEN_CONTEXT_PREFIX)) {
      content = content.slice(FIRST_TOKEN_CONTEXT_PREFIX.length).trimStart()
    }
    if (!content && m.voiceText) content = m.voiceText
    if (!content && (m.imageUrl || m.messageType === 'image')) content = '[图片]'
    if (!content && m.voiceUrl) content = '[语音]'

    const serverCard = mapServerFunctionCard(m.card)
    if (serverCard) {
      const hideCompletedDecision = isCompletedDecisionCard(serverCard)
      const hideFinishedProcess = isFinishedHubProcessCard(serverCard)
      const hideDismissedInfo = isDismissedHubInfoMessage({
        role: 'hub_card',
        msgKey: hubProcessMessageKey(serverCard),
        hubFunctionCard: serverCard,
      }, readHubDismissedInfoKeys())
      if (!hideCompletedDecision && !hideFinishedProcess && !hideDismissedInfo) {
        const isResult = serverCard.cardKind === 'result'
        const cardTime = isResult ? (serverCard.occurredAtMs || sentAtMs) : sentAtMs
        const timedCard = cardTime > 0 ? { ...serverCard, occurredAtMs: cardTime } : serverCard
        out.push({
          role: isResult ? 'hub_result' : 'hub_card',
          msgKey: isResult ? hubResultMessageKey(serverCard) : hubProcessMessageKey(serverCard),
          sentAtMs: cardTime,
          content: serverCard.body,
          hubFunctionCard: isResult ? undefined : timedCard,
          hubResultCard: isResult ? timedCard : undefined,
          hubResultCollapsed: false,
        })
        if (isUser || !content || content === '[图片]' || content === '[语音]') return
      } else if (isUser || !content || content === '[图片]' || content === '[语音]') {
        return
      }
    }

    // Agent lifecycle / tool events may legitimately have no display text.
    // Do not turn those records into a blank AI bubble just to preserve a
    // historical row; a visible reply must contain text, media, or a card.
    if (!isUser && !content) return

    const base: ChatMessage = {
      role: isUser ? 'user' : 'ai',
      msgKey: m.messageId || `hist-${i}`,
      showThinking: false,
      thinkingOpen: false,
      sentAtMs,
      hardwareTurnId: m.turnId,
      hardwareSegmentId: m.segmentId,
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
      const idBase = String(m.messageId || `hist-${i}`)
      if (!parts.length) {
        return
      }
      const visibleParts = parts.map((part) => part.trim()).filter(Boolean)
      if (!visibleParts.length) return
      visibleParts.forEach((part, j) => {
        out.push({
          ...base,
          msgType: 'text',
          msgKey: visibleParts.length > 1 ? `${idBase}~${j}` : idBase,
          content: part,
        })
      })
      return
    }

    out.push({
      ...base,
      msgType: 'text',
      content: content || ' ',
    })
  })
  return out
}

/** 仅魔镜：用户条发送失败（Figma 1613:3324 点击重试） */
type UserMessageSendStatus = 'failed'

interface ChatMessage {
  hardwareTurnId?: string
  hardwareSegmentId?: string
  hardwareSegment?: { segmentId: string; title: string; preview: string; timeLabel: string; roundLabel: string; expanded: boolean; loading: boolean; more: boolean }
  photoTaskId?: string
  photoDecisionId?: string
  photoLabel?: string
  photoCompact?: boolean
  role: 'ai' | 'user' | 'analysis' | 'time' | 'hub_turn' | 'hub_card' | 'hub_result'
  /** 列表项稳定 key */
  msgKey?: string
  /** 用户消息类型：图片 / 文本（用于 WXML 分支） */
  msgType?: 'text' | 'image'
  /** 换题开场：点击滚动到的上一轮消息 */
  scrollTargetMsgKey?: string
  content?: string
  /** 用户发送的图片（本地临时路径） */
  imageUrl?: string
  /** 魔镜 type=genie：用户气泡发送中 / 失败，用于 发送中/点击重试 UI */
  sendStatus?: UserMessageSendStatus
  /** 3.13 发图四态：识别中遮罩；失败与 sendStatus 同时出现 */
  imageProcess?: 'uploading' | 'sent' | 'recognizing' | 'failed'
  /** 对话区结果卡（可回访，不钉在输入条） */
  hubResultCard?: HubFunctionCardView
  /** 对话区过程卡（固定在消息流中，随任务进度原位更新） */
  hubFunctionCard?: HubFunctionCardView
  /** 决策确认：随用户消息重试时回传给 send */
  decisionCardId?: string
  decisionOptionId?: string
  decisionIdempotencyKey?: string
  /** 新主题开始后，上一张结果卡折叠为可回访摘要 */
  hubResultCollapsed?: boolean
  /** hub_turn 的视觉变体；默认是镜端会话摘要 */
  hubSummaryVariant?: 'conversation' | 'function-result'
  /** 分析卡片内标题下的说明文案 */
  cardIntro?: string
  showThinking?: boolean
  thinkingOpen?: boolean
  /** 图片消息：upload 完成至 SSE 首包前，展示桥接文案 + 闪烁 loading */
  showImageSseLoading?: boolean
  /** SSE 流中正处于 <think> 块内，显示思考中动画 */
  thinkingActive?: boolean
  /** genieSending 开始到首包内容到达前，展示"魔镜正在思考"气泡 */
  showThinkingBubble?: boolean
  results?: Array<{ label: string; value: string; color: string }>
  advice?: string
  /** 消息时间（ms）用于插入时间分隔；role=time 时可为空 */
  sentAtMs?: number
  /** role=time 时显示的分隔文案 */
  timeLabel?: string
  /** 魔镜流式：占位/思考块内展示「魔镜正在思考」灰气泡（Figma 1613:3964） */
  mirrorThinkingUi?: boolean
  /** 同一轮连续 AI 句只给首句带头像 */
  showAiAvatar?: boolean
}

interface GenieMessagesCache {
  accountId: string
  savedAt: number
  messages: ChatMessage[]
}

/** 读取魔镜精灵页消息缓存：只要有缓存就先渲染（新旧都行），后台始终会刷新 */
function readGenieMessagesCache(): GenieMessagesCache | null {
  try {
    const raw = wx.getStorageSync(accountStorageKey(GENIE_MESSAGES_CACHE_KEY))
    if (!raw || typeof raw !== 'object') return null
    const c = raw as GenieMessagesCache
    if (c.accountId !== String(getStoredUserId() || '') || !Array.isArray(c.messages) || !c.messages.length) return null
    return { ...c, messages: c.messages.filter((item) => !isHardwarePresentationMessage(item)) }
  } catch {
    return null
  }
}

/** 写入魔镜精灵页消息缓存（含时间分隔，恢复时可直接渲染） */
function writeGenieMessagesCache(messages: ChatMessage[]) {
  try {
    wx.setStorageSync(accountStorageKey(GENIE_MESSAGES_CACHE_KEY), {
      accountId: String(getStoredUserId() || ''),
      savedAt: Date.now(),
      messages: messages.filter((item) => !isHardwarePresentationMessage(item)),
    })
  } catch {
    /* ignore */
  }
}

type GenerationProgressKind = 'deep-report' | 'skin-diary' | 'skincare-cabinet'

interface GenerationProgressCard {
  kind: GenerationProgressKind
  title: string
  label: string
  progress: number
  tone: 'deep' | 'diary' | 'cabinet'
  status?: string
  taskId?: string
  reportId?: string
  resultId?: string
  updatedAt?: string
  interactive: boolean
}

const GENERATION_DISPLAY_INITIAL_PROGRESS = 2
const GENERATION_DISPLAY_CHASE_STEP = 3
const GENERATION_DISPLAY_CHASE_INTERVAL_MS = 1200


type GenerationProgressDisplayTarget = {
  storageKey: string
  target: number
}

function isCompletedGenerationProgressCard(card?: GenerationProgressCard | null): boolean {
  if (!card) return false
  return card.status === 'completed'
}

function isSkinAnalysisResultCard(card?: HubFunctionCardView): card is HubFunctionCardView {
  if (!card || card.cardKind !== 'result') return false
  if (card.sourceKind === 'skin-analysis') return true
  return /肤况|肤质|肌肤检测|图片分析|skin\s*analysis/i.test(card.title)
}

function completedGenerationProgressViewKeys(card?: GenerationProgressCard | null): string[] {
  if (!card) return []
  if (!isCompletedGenerationProgressCard(card)) return []
  return buildCompletedProgressViewKeys(card.kind, {
    taskId: card.taskId,
    reportId: card.reportId,
    resultId: card.resultId,
  })
}

function filterViewedCompletedProgressCards(cards: GenerationProgressCard[]): GenerationProgressCard[] {
  return cards.filter((card) => {
    const keys = completedGenerationProgressViewKeys(card)
    return !keys.length || !hasViewedCompletedProgress(keys)
  })
}

function buildGenerationProgressCards(
  deepProgress?: DeepReportProgressRespVO | null,
  deepDisplayPercent?: number,
  skinProgress?: SkinDiaryProgressRespVO | null,
  skinDisplayPercent?: number,
  cabinetTask?: MojingTask | null,
): GenerationProgressCard[] {
  const cards: GenerationProgressCard[] = []
  const deepPercent = normalizePercent(
    deepDisplayPercent ?? generationTargetPercentForProgress('deep-report', deepProgress),
  )
  const deepFailed = isGenerationProgressFailed(deepProgress?.status)
  const shouldShowDeep =
    !!deepProgress &&
    !dismissedFailureProgress(deepProgress) &&
    Boolean(deepProgress.taskId || deepProgress.reportId || deepProgress.resultId)
  if (shouldShowDeep) {
    const presentation = getGenerationProgressCardPresentation('deep-report', deepProgress.title)
    const deepCompleted = deepProgress.status === 'completed'
    const deepDisplayProgress = deepCompleted ? 100 : Math.min(deepPercent, 99)
    cards.push({
      kind: 'deep-report',
      title: presentation.title,
      label: deepCompleted
        ? `${presentation.title} · 100%`
        : deepFailed
          ? `${presentation.title} · 生成失败`
          : `${presentation.title} · ${deepDisplayProgress}%`,
      progress: deepFailed ? 0 : deepDisplayProgress,
      tone: 'deep',
      status: deepProgress.status,
      taskId: deepProgress.taskId,
      reportId: deepProgress.reportId || deepProgress.resultId,
      resultId: deepProgress.resultId,
      updatedAt: deepProgress.updatedAt,
      interactive: presentation.interactive,
    })
  }
  const skinPercent = normalizePercent(
    skinDisplayPercent ?? generationTargetPercentForProgress('skin-diary', skinProgress),
  )
  const shouldShowSkin =
    !!skinProgress &&
    !dismissedFailureProgress(skinProgress) &&
    Boolean(skinProgress.taskId || skinProgress.resultId)
  if (shouldShowSkin) {
    const presentation = getGenerationProgressCardPresentation('skin-diary', skinProgress.title)
    const skinTitle = presentation.title
    const skinCompleted = skinProgress.status === 'completed'
    const skinFailed = skinProgress.status === 'failed'
    const skinDisplayProgress = skinCompleted ? 100 : Math.min(skinPercent, 99)
    cards.push({
      kind: 'skin-diary',
      title: skinTitle,
      label: skinCompleted
        ? `${skinTitle} · 100%`
        : skinFailed
          ? `${skinTitle} · 生成失败`
          : `${skinTitle} · ${skinDisplayProgress}%`,
      progress: skinDisplayProgress,
      tone: 'diary',
      status: skinProgress.status,
      taskId: skinProgress.taskId,
      resultId: skinProgress.resultId,
      updatedAt: skinProgress.updatedAt,
      interactive: presentation.interactive,
    })
  }
  const cabinetCompleted = cabinetTask?.status === 'completed'
  const shouldShowCabinet = Boolean(
    cabinetTask &&
    !dismissedFailureProgress(cabinetTask) &&
    (!cabinetCompleted || skincareCabinetCompletedPromptRemainingMs(cabinetTask.updatedAt) > 0),
  )
  if (cabinetTask && shouldShowCabinet) {
    const presentation = getGenerationProgressCardPresentation('skincare-cabinet', cabinetTask.title)
    const progress = externalTaskProgressTarget(
      'skincare-cabinet',
      cabinetTask.stage,
      cabinetTask.status,
    )
    const statusText = cabinetTask.status === 'completed'
      ? '识别完成'
      : cabinetTask.status === 'failed' || cabinetTask.status === 'cancelled'
        ? (cabinetTask.failureMessage || '识别失败')
        : (cabinetTask.message || cabinetTask.stageLabel || '正在识别')
    cards.push({
      kind: 'skincare-cabinet',
      title: presentation.title,
      label: `护肤品识别 · ${statusText}`,
      progress,
      tone: 'cabinet',
      status: cabinetTask.status,
      taskId: cabinetTask.taskId,
      updatedAt: cabinetTask.updatedAt,
      interactive: presentation.interactive,
    })
  }
  return cards
}

function buildCompletedSkinProgressFromLatest(
  latest?: SkinDiaryRespVO | null,
): SkinDiaryProgressRespVO | null {
  if (!latest || latest.isYesterday || latest.id === undefined || latest.id === null) {
    return null
  }
  return {
    taskType: 'skin_diary',
    status: 'completed',
    stageCode: 'completed',
    stageName: '生成完成',
    resultId: String(latest.id),
    title: '今日肌肤日记',
    statusLabel: '已完成',
    currentTitle: '生成完成',
    eta: '已完成',
    updatedAt: latest.analyzedAt,
  }
}

function normalizePercent(raw: unknown): number {
  const value = typeof raw === 'number' && Number.isFinite(raw) ? raw : 0
  return Math.max(0, Math.min(100, Math.round(value)))
}

function isGenerationProgressCompleted(status?: string): boolean {
  return status === 'completed'
}

function isGenerationProgressFailed(status?: string): boolean {
  return status === 'failed' || status === 'cancelled'
}

function dismissedFailureProgress(card?: { cardDismissed?: boolean; status?: string } | null): boolean {
  return Boolean(card?.cardDismissed) && isGenerationProgressFailed(card?.status)
}

function hasAuthoritativeProgressPercent(
  progress?: { progressPercent?: number; status?: string } | null,
): boolean {
  if (!progress || typeof progress.progressPercent !== 'number' || !Number.isFinite(progress.progressPercent)) {
    return false
  }
  if (isGenerationProgressCompleted(progress.status) || isGenerationProgressFailed(progress.status)) {
    return true
  }
  // HotGo 任务表默认写入 0。进行中的 0 不是真实进度，否则进度条会停住、假动画也不会启动。
  return progress.progressPercent > 0
}

function generationTargetPercentForProgress(
  kind: GenerationProgressKind,
  progress?: DeepReportProgressRespVO | SkinDiaryProgressRespVO | null,
): number {
  if (!progress) return 0
  if (hasAuthoritativeProgressPercent(progress)) return normalizePercent(progress.progressPercent)
  return externalTaskProgressTarget(kind, progress.stageCode, progress.status)
}

function isSkinDiaryGenerationIntent(text: string): boolean {
  const normalized = String(text || '').replace(/\s+/g, '')
  if (!normalized.includes('肌肤日记')) return false
  return /(生成|制作|创建|写一份|写个|做一份|做个|刷新|更新)/.test(normalized)
}

function isDeepReportGenerationIntent(text: string): boolean {
  const normalized = String(text || '').replace(/\s+/g, '')
  if (!/(深度报告|深度研究)/.test(normalized)) return false
  return /(生成|制作|创建|提交|开始|做一份|做个)/.test(normalized)
}

/**
 * 日记任务也可能由多轮对话的最后一句触发：例如用户回答“直接沿用之前的吧”，
 * 随后 Agent 才在回复里确认“请求已提交”。这时不能只依赖用户输入判断，需从
 * Agent 的明确提交回执补一次任务投影刷新。
 */
function isSkinDiaryProgressSubmission(text: string): boolean {
  const normalized = String(text || '').replace(/\s+/g, '')
  if (!normalized.includes('肌肤日记')) return false
  return /(请求(?:已经|已)?(?:提交|受理)|(?:已经|已|正在|开始)生成|生成完成后)/.test(normalized)
}

function generationDisplayTargetPercent(target: number): number {
  return Math.max(GENERATION_DISPLAY_INITIAL_PROGRESS, Math.min(normalizePercent(target), 99))
}

function generationAnimationCeiling(
  kind: GenerationProgressKind,
  stage: string | undefined,
  status: string | undefined,
  rawTarget: number,
  completed: boolean,
): number {
  if (completed) return 100
  if (kind === 'skin-diary') return externalTaskProgressCeiling(kind, stage, status)
  return generationDisplayTargetPercent(rawTarget)
}

function generationDisplayStartPercent(current: number, target: number): number {
  if (target >= 100) return 100
  const cap = generationDisplayTargetPercent(target)
  const existing = normalizePercent(current)
  if (existing > 0) return Math.min(Math.max(existing, GENERATION_DISPLAY_INITIAL_PROGRESS), 99)
  return Math.min(GENERATION_DISPLAY_INITIAL_PROGRESS, cap)
}

/** 魔镜精灵头像：包内 PNG（见 `constants/figma-assets`） */
const FAIRY_AVATAR_SRC = FIGMA_FAIRY_AVATAR

/** 与首页对话列表 `pages/chat` 中 report / device 头像一致（包内资源） */
const REPORT_IMAGE_SRC = CHAT_DETAIL_REPORT_IMAGE
const DEVICE_IMAGE_SRC = CHAT_DETAIL_DEVICE_IMAGE
const DEVICE_SHEET_SPARK_ICON = CHAT_DETAIL_DEVICE_SHEET_SPARK_ICON
const DEVICE_SHEET_GEAR_ICON = CHAT_DETAIL_DEVICE_SHEET_GEAR_ICON

interface DeviceSheetItem {
  id: string
  name: string
  connected: boolean
}

interface ChatConfig {
  title: string
  subtitle: string
  placeholder: string
  messages: ChatMessage[]
}

function parseSendTimeMs(raw: unknown): number {
  if (raw === undefined || raw === null || raw === '') return 0

  if (typeof raw === 'number') {
    if (!Number.isFinite(raw)) return 0
    return raw < 1e12 ? raw * 1000 : raw
  }

  if (Array.isArray(raw)) {
    const parts = raw.map((item) => Number(item))
    if (parts.length >= 3 && parts.slice(0, 3).every(Number.isFinite)) {
      const [year, month, day, hour = 0, minute = 0, second = 0, millisecond = 0] = parts
      const date = new Date(year, month - 1, day, hour, minute, second, millisecond)
      const ms = date.getTime()
      return Number.isFinite(ms) ? ms : 0
    }
    return 0
  }

  const value = String(raw).trim()
  if (!value) return 0

  // 兼容部分 JSON 序列化器把 LocalDateTime 变成 [年,月,日,时,分,秒]；
  // 经过 API 的字符串兜底后可能表现为 "年,月,日,时,分,秒"。
  const arrayLike = value.replace(/^\[|\]$/g, '').split(',').map((item) => Number(item.trim()))
  if (arrayLike.length >= 3 && arrayLike.slice(0, 3).every(Number.isFinite)) {
    const [year, month, day, hour = 0, minute = 0, second = 0, millisecond = 0] = arrayLike
    const date = new Date(year, month - 1, day, hour, minute, second, millisecond)
    const arrayMs = date.getTime()
    if (Number.isFinite(arrayMs)) return arrayMs
  }

  // 兼容后端偶发返回的 Unix 秒/毫秒数字字符串。
  if (/^\d+(?:\.\d+)?$/.test(value)) {
    const numeric = Number(value)
    if (Number.isFinite(numeric)) return numeric < 1e12 ? numeric * 1000 : numeric
  }

  // iOS / 小程序基础库对「YYYY-MM-DD HH:mm:ss」的解析不一致，统一成 ISO 形式。
  const normalized = value.replace(
    /^(\d{4}-\d{2}-\d{2})\s+(\d{2}:\d{2}(?::\d{2}(?:\.\d{1,3})?)?)/,
    '$1T$2',
  )
  const ms = new Date(normalized).getTime()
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

function normalizeMessageTextForDedupe(value: unknown): string {
  return stripMojingAiProtocolForDisplay(String(value || ''))
    .replace(/\s+/g, '')
    .trim()
}

function isTempUserMessageKey(key: string | undefined): boolean {
  return String(key || '').startsWith('txt-')
}

function isTempAiMessageKey(key: string | undefined): boolean {
  const text = String(key || '')
  return text.startsWith('ai-') || text.startsWith('ai-proto-')
}

function messageKeyBase(key: string | undefined): string {
  const text = String(key || '')
  const splitAt = text.indexOf('~')
  return splitAt === -1 ? text : text.slice(0, splitAt)
}

function isVisibleAiStreamContent(value: unknown): boolean {
  const text = String(value || '').trim()
  return Boolean(text && text !== '…' && text !== '正在思考中...')
}

let localAiMsgSeq = 0

function nextLocalAiMsgKey(): string {
  localAiMsgSeq += 1
  return `ai-${Date.now()}-${localAiMsgSeq}`
}

function resetAiReplyPlaceholder(
  existing: ChatMessage | undefined,
  content: string,
  patch?: Partial<ChatMessage>,
): ChatMessage {
  return {
    ...(existing || {}),
    role: 'ai',
    msgKey: existing?.msgKey || nextLocalAiMsgKey(),
    content,
    showThinking: false,
    thinkingOpen: false,
    sentAtMs: Date.now(),
    ...patch,
  }
}

function ensureAiMessageAfterUser(
  messages: ChatMessage[],
  userMsgKey: string | undefined,
  buildAiMessage: (existing?: ChatMessage) => ChatMessage,
): { messages: ChatMessage[]; aiMsgKey: string } {
  const userIndex = messages.findIndex((m) => m.role === 'user' && m.msgKey === userMsgKey)
  if (userIndex < 0) {
    return { messages, aiMsgKey: '' }
  }
  const next = [...messages]
  const maybeAi = next[userIndex + 1]
  if (maybeAi?.role === 'ai') {
    const patched = buildAiMessage(maybeAi)
    next[userIndex + 1] = patched
    return { messages: next, aiMsgKey: String(patched.msgKey || maybeAi.msgKey || '') }
  }
  const inserted = buildAiMessage()
  next.splice(userIndex + 1, 0, inserted)
  return { messages: next, aiMsgKey: String(inserted.msgKey || '') }
}

/** 流式展示用：仅在本轮仍「等待流式 / 回复」且占位为 … 时显示「魔镜正在思考」；失败态（genieSending 已为 false 或传入 false）不显示 */
function enrichAiBubbleFlags(
  messages: ChatMessage[],
  opts?: { genieSending?: boolean; awaitingFirstVisibleToken?: boolean },
): ChatMessage[] {
  const g = opts?.genieSending ?? false
  const awaitingFirstVisibleToken = opts?.awaitingFirstVisibleToken ?? g
  return messages.map((m, i) => {
    if (m.role !== 'ai') return m
    const mm = { ...m }
    const mirrorThinkingUi =
      !mm.showImageSseLoading &&
      (!!mm.thinkingActive ||
        mm.content === '正在思考中...' ||
        (mm.content === '…' && g && awaitingFirstVisibleToken))
    let prev = i - 1
    while (prev >= 0 && messages[prev].role === 'time') prev -= 1
    const showAiAvatar = prev < 0 || messages[prev].role !== 'ai'
    return { ...mm, mirrorThinkingUi, showAiAvatar }
  })
}

function mapPatchUserByKey(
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

function withTimeDividers(messages: ChatMessage[]): ChatMessage[] {
  const out: ChatMessage[] = []
  let prevBucket = -1
  messages.forEach((msg, idx) => {
    if (msg.role === 'time') return
    const ts = msg.sentAtMs || 0
    const curBucket = ts > 0 ? minuteBucket(ts) : prevBucket
    if (ts > 0 && (idx === 0 || curBucket !== prevBucket)) {
      out.push({
        role: 'time',
        msgKey: `time-${msg.msgKey || idx}-${ts || idx}`,
        timeLabel: formatDividerTimeLabel(ts),
      })
    }
    out.push(msg)
    if (ts > 0) prevBucket = curBucket
  })
  return out
}

/**
 * 去掉时间分隔，按消息时间升序排序（旧在上、新在下）。
 * App 会话与硬件会话共用一条真实时间线：新消息永远在底部。
 */
function sortConversationByTime(messages: ChatMessage[]): ChatMessage[] {
  return messages
    .filter((m) => m.role !== 'time')
    .sort((a, b) => {
      const aTime = a.sentAtMs || 0
      const bTime = b.sentAtMs || 0
      // 无法解析时间的历史消息不能被当成 1970 年消息排到最前；
      // 保持它们在接口顺序中的相对位置，并放到有真实时间的消息之后。
      if (aTime <= 0 && bTime <= 0) return 0
      if (aTime <= 0) return 1
      if (bTime <= 0) return -1
      return aTime - bTime
    })
}

/** New hardware wakes use main:<device>:rtc:<room>; app messages do not. */
function isRtcHardwareDialogueSessionId(value: unknown): boolean {
  return /^main:[^:]+(?::rtc:[^:]+)?$/.test(String(value || '').trim())
}

const chatConfig: Record<string, ChatConfig> = {
  genie: {
    title: '魔镜精灵',
    subtitle: '内容由AI生成，请谨慎甄别',
    placeholder: '问问魔镜精灵',
    /** 首屏消息由 GET /chat/history 填充；勿在此写占位会话（会先闪假数据） */
    messages: [],
  },
  report: {
    title: '深度报告',
    subtitle: '',
    placeholder: '问问深度报告',
    messages: [
      {
        role: 'ai',
        content: '你好！我是深度报告助手，可以为你提供详细的皮肤分析报告。有什么想了解的吗？',
        showThinking: true,
        thinkingOpen: false,
      },
    ],
  },
  device: {
    title: '设备管理',
    subtitle: '',
    placeholder: '问问设备管理',
    messages: [],
  },
}

export type ChatDetailPageKind = 'hub-tab' | 'stack'

function defineChatDetailPage<T extends WechatMiniprogram.IAnyObject>(
  options: T & ThisType<T & WechatMiniprogram.Page.TrivialInstance>,
): T {
  return options
}

export function createChatDetailPage(kind: ChatDetailPageKind = 'stack') {
  const asHubTab = kind === 'hub-tab'
  return defineChatDetailPage({
  /**
   * 最近一次魔镜精灵发送开始时间（ms）。用于判断：异步 getHistory 若在本次发送之后才结束，则不应 setData，以免冲掉流式 UI。
   */
  _genieLastSendAt: 0,
  /** 防止连续点开多张图时异步 getImageInfo 乱序写回 */
  _previewOpenToken: '',
  _recorderManager: null as WechatMiniprogram.RecorderManager | null,
  _voiceFingerDown: false,
  _voiceRecordStarted: false,
  _voiceStartPending: false,
  _activeSseTask: null as WechatMiniprogram.RequestTask | null,
  _activeAiStream: null as AiProtocolStreamHandle | null,
  _serverHubCards: [] as HubFunctionCardView[],
  _chatAccountId: '',
  _chatAccountVersion: 0,
  _liveDecisionCardTimes: {} as Record<string, number>,
  _manualStopSending: false,
  _isUnloading: false,
  /** 键盘高度监听回调引用，用于 onHide 时精确注销 */
  _keyboardHeightHandler: null as ((res: WechatMiniprogram.OnKeyboardHeightChangeCallbackResult) => void) | null,
  /** 输入框是否处于焦点；收起后迟到的 height>0 不能再把占位撑回来 */
  _composerFocused: false,
  /** 键盘收起后禁止把压缩视口写进列表基准高度 */
  _composerKeyboardFrozenUntil: 0,
  /** 弹起键盘前的列表静息高度，收起后用来还原，避免空白条 */
  _preKeyboardMsgListViewportPx: 0,
  /** WebSocket 新消息监听卸载函数 */
  _unsubscribeWs: null as (() => void) | null,
  /** SSE 期间合并 messages.changed，结束后只补一次增量同步 */
  _messageSyncGate: null as DeferredMessageSync | null,
  /** SSE 期间合并 task.changed，结束后只补一次权威任务快照 */
  _taskSyncGate: null as DeferredTaskSync | null,
  /** Event Hub SSE 监听卸载函数 */
  /** 页面可见态；开发者工具/快速返回时 onShow 可能连发，用它避免重复注册监听 */
  _pageVisible: false,
  /** 中枢已经完成过一次进页引导。从其他页面返回时保留当前轮次，不再重开前置卡。 */
  _hubKeepRoundOnReturn: false,
  _onShowSetupTimer: 0,
  _lastDeviceSheetRefreshAt: 0,
  /** 当前会话 ID，用于分页加载历史 */
  _historySessionId: '',
  /** 魔镜精灵页合并展示的硬件会话 ID */
  _hardwareSegments: [] as HardwareDialogueSegment[],
  _hardwareSegmentExpanded: new Set<string>(),
  _hardwareSegmentMessages: {} as Record<string, ChatMessageVO[]>,
  _hardwareSegmentCursors: {} as Record<string, string>,
  _hardwareSegmentLoading: new Set<string>(),
  _hardwareSegmentsCursor: '',
  _hardwareSegmentsMore: false,
  _hardwareSegmentsLoadMore: false,
  _hardwareLiveTurnId: '',
  _hardwareLiveMessages: [] as ChatMessage[],
  /** 本次页面停留期间已完成的硬件轮次，离开后恢复为时段卡。 */
  _hardwareRetainedMessages: [] as ChatMessage[],
  _hardwarePageBaseline: null as Map<string, HardwareDialogueSegment> | null,
  _hardwareLiveSegmentIds: new Set<string>(),
  _hardwareAppHideHandler: null as (() => void) | null,
  _hardwareShowLatestOnRefresh: false,
  _hardwareCollapseOnConfirm: false,
  _hardwareAccountId: '',
  _hardwareSessionId: '',
  /** 当前展示的硬件消息 msgKey 集合（刷新时整体替换） */
  _hardwareMsgKeys: new Set<string>(),
  /** 正在流式生成的硬件气泡 msgKey */
  _streamingHardwareKey: '',
  /** 硬件本轮流式已累积文本（用于按换行实时切分气泡） */
  _hardwareStreamText: '',
  /** 本轮硬件用户文本；每个 chunk 重绘时都要重新放回用户气泡 */
  _hardwareUserText: '',
  /** 当前实时硬件轮次；历史明确包含该轮后才允许移除临时气泡。 */
  _hardwarePendingTurn: null as PendingHardwareTurn | null,
  /** final 已到达但尚未收到落库后的 messages.changed */
  _hardwareAwaitingPersistence: false,
  /** 最近一片硬件 chunk 到达时间，防止首屏旧请求覆盖新流式 */
  _hardwareLastChunkAt: 0,
  /** 已用权威历史换号的 ingress，重放 chunk 直接丢弃 */
  _hardwareSettledIngressIds: new Set<string>(),
  /** 同一 ingress 已处理的最大 seq，用于丢掉重放包 */
  _hardwareLastSeqByIngress: {} as Record<string, number>,
  /** 只允许最新的历史请求写回页面 */
  _hardwareRefreshGuard: createLatestRequestGuard(),
  /** 首次全量加载期间硬件流式结束触发的刷新被跳过时，标记加载结束后补刷一次 */
  _hardwareRefreshQueued: false,
  /** WebSocket chunk 监听卸载函数 */
  _unsubscribeChunk: null as (() => void) | null,
  /** 待执行的实时同步范围（按事件来源分流，避免 App 消息同步误触发硬件历史整体合并） */
  _syncAppPending: false,
  _syncHardwarePending: false,
  /** 上滑加载锁，防止并发 */
  _loadingMoreLock: false,
  _allowHistoryPullMore: false,
  /** 首次全量历史加载进行中（缓存秒开后后台并行刷新），期间跳过增量刷新避免重复请求 */
  _historyLoadInFlight: null as Promise<void> | null,
  _unsubscribeTaskRealtime: null as (() => void) | null,
  _generationProgressAnimateTimer: 0,
  _generationProgressRefreshRetryTimer: 0,
  _generationProgressPollTimer: 0,
  _generationProgressPollBusy: false,
  _cabinetCompletedProgressTimer: 0,
  _generationProgressRequestSeq: 0,
  _generationRestoreTaskIds: new Set<string>(),
  _generationProgressDisplayTargets: {} as Record<string, GenerationProgressDisplayTarget>,
  _hubNeedsRebootstrap: false,
  _preparationRequest: 0,
  _preparationAccount: '',
  /** 本次停留已开聊或点过查看后，不再把前置提示卡拉回来 */
  _hubPreambleDismissed: false,
  /** 中枢完整时间轴；data.messages 只渲染当前轮窗口或展开后的历史 */
  _hubFullTimeline: [] as ChatMessage[],
  _photoCompactOverrides: {} as Record<string, boolean>,
  _hubWindowStartKey: '',
  _hubViewingHistory: false,
  _hubHistoryStartMs: 0,
  _hubHistoryEndMs: Infinity,
  _hubAppHistoryOldestMs: Infinity,
  _hubEntryBoundaryMs: 0,
  _hubDismissedInfoKeys: new Set<string>(),
  _hubHistoryGestureReady: false,
  _hubHistoryTouching: false,
  _hubHistoryRequestId: 0,
  _hubMirrorHistory: null as { sessionId: string; page: number; more: boolean; oldest: number } | null,
  /** 用户先离开过列表顶部，才把到顶当成「继续上拉加载历史」 */
  _hubHasLeftListTop: false,
  /** 新轮/进页后的程序化滚动期间，禁止误把 scrolltoupper 当成用户上拉历史。 */
  _hubHistoryRevealBlockedUntil: 0,
  /** 中枢首屏收起的更早消息，上拉时先放出 */
  _hubDeferredHistory: [] as ChatMessage[],
  _hubHistoryTotal: 0,
  /** custom-tab-bar 渲染完成后的真实高度测量定时器 */
  _hubTabBarMeasureTimer: 0,
  /** 输入栏/消息列表真实坐标同步定时器，避免动态建议词遮住消息 */
  _messageListMeasureTimer: 0,
  /** 最近一次渲染后测得的消息列表可用高度；后续状态刷新不得退回估算值 */
  _measuredMsgListViewportPx: 0,
  /** 这份实测高度对应的页头占位；页头显隐变化后必须作废重测 */
  _measuredHubChromePx: 0,

  data: {
    hubReadyResultVisible: false,
    photoSizes: {} as Record<string, { width: number; height: number }>,
    preparation: null as { skin: boolean; product: boolean; count: number; expanded: boolean } | null,
    statusBarHeight: 0,
    safeAreaBottom: 24,
    type: 'genie' as string,
    title: '',
    subtitle: '',
    fairyAvatarSrc: FAIRY_AVATAR_SRC,
    reportImageSrc: REPORT_IMAGE_SRC,
    deviceImageSrc: DEVICE_IMAGE_SRC,
    placeholder: '',
    messages: [] as ChatMessage[],
    inputValue: '',
    inputCanSend: false,
    scrollToId: '',
    /** 消息区高度（px），避免开发者工具里 calc(100vh) 与 Skyline 导致列表高度为 0 */
    msgListHeightPx: 400,
    showAttach: false,
    /** 待发送图片（当前仅支持单张） */
    pendingPhotoPath: '',
    showMenu: false,
    showDeviceList: false,
    /** Figma 360:2866 全屏图片预览 */
    showImagePreview: false,
    previewImageSrc: '',
    /** 预览相框 / 图片显示尺寸（px，由图片真实比例在可视区内等比算出） */
    previewFrameStyle: '',
    previewImgStyle: '',
    /** 避让微信胶囊，避免导航栏右侧按钮被挡 */
    navRightPadding: 16,
    deviceSparkIcon: DEVICE_SHEET_SPARK_ICON,
    deviceGearIcon: DEVICE_SHEET_GEAR_ICON,
    deviceList: [] as DeviceSheetItem[],
    /** 魔镜精灵：正在请求 SSE，防止重复发送 */
    genieSending: false,
    /** 魔镜精灵：正在获取/恢复会话或刷新登录态，尚未进入后端 SSE 思考阶段 */
    geniePreparingRequest: false,
    /** 魔镜精灵：SSE 已发送但还没有任何可见 token 到达；只在这个阶段显示“正在思考” */
    genieAwaitingFirstVisibleToken: false,
    /** 待发图片临时路径列表（用户选图后暂存，点发送时一并发出） */
    pendingImages: [] as string[],
    /** 魔镜精灵：正在拉取 /chat/history，首屏不展示 chatConfig 占位假数据 */
    historyLoading: false,
    /** 魔镜精灵：未登录时展示登录引导，禁止发消息 */
    genieChatNeedLogin: false,
    /** 3.3：由对话 Tab 自动进入，返回时跳过一次自动打开 */
    fromHub: false,
    isHubTab: false,
    hubRelationCopy: HUB_RELATION_COPY,
    hubDeviceStatus: 'unbound' as HubDeviceStatus,
    hubDeviceLabel: '未绑定',
    hubEntryState: 'daily' as string,
    hubPreamble: null as HubPreamble | null,
    hubPreviousRound: null as { summary: string; scrollTargetMsgKey: string } | null,
    hubPreambleExpanded: false,
    /** 镜端完成对话后首次进入时的摘要卡；不复述完整逐字稿。 */
    hubHardwareHandoff: null as HardwareDialogueHandoff | null,
    hubHardwareHandoffExpanded: false,
    hardwareSegmentsMore: false,
    hardwareSegmentsLoading: false,
    hubSuggestions: [] as string[],
    hubHistoryRefreshing: false,
    hubRoundPhase: 'open' as HubRoundPhase,
    hubViewingHistory: false,
    hubBootstrapLoading: false,
    hubBootstrapFailed: false,
    hubBottomInsetPx: 0,
    /** 非中枢页面仍使用输入框上方的生成进度条；中枢页面改由消息流承载 */
    generationProgressCards: [] as GenerationProgressCard[],
    /** 兼容旧模板的过程卡数据；中枢页面实际渲染到 messages */
    hubFunctionCards: [] as HubFunctionCardView[],
    /** 精灵服务内登录弹层（保持当前页底图） */
    showLoginSheet: false,
    /** 深度报告：SSE 发送中，禁止重复提交 */
    reportSending: false,
    /** 深度报告：当前要解读的报告 ID（来自 onLoad URL 参数）；空 → Agent 读最新一份 */
    reportId: '',
    /** 魔镜精灵：长按麦克风录音中 */
    voiceRecording: false,
    /** 键盘弹起高度（px），用于将 input-bar 上移至键盘上方 */
    keyboardBottom: 0,
    /** 消息列表基准高度（键盘收起时），用于键盘弹起/收起时恢复 */
    msgListBaseHeightPx: 400,
    /** 列表底部占位高度（px），撑开最后一条与输入框/可视区底端的距离 */
    msgListTailGapPx: MSG_LIST_TAIL_GAP_BASE_PX,
    /** 历史分页：当前页码 */
    historyPageNo: 1,
    /** 是否还有更早的历史记录 */
    hasMoreHistory: false,
    /** 正在加载更早的历史 */
    loadingMoreHistory: false,
  },

  onLoad(options: Record<string, string>) {
    if (asHubTab) {
      options = { ...options, type: 'genie', from: 'hub' }
    }
    this._isUnloading = false
    this._chatAccountId = getAccessToken() ? String(getStoredUserId() || '') : ''
    this._serverHubCards = []
    this._generationRestoreTaskIds = new Set<string>()
    this._hubPreambleDismissed = false
    this._hubNeedsRebootstrap = false
    this._hubFullTimeline = []
    this._photoCompactOverrides = {}
    this._hubWindowStartKey = ''
    this._hubViewingHistory = false
    this._hubHistoryStartMs = 0
    this._hubHistoryEndMs = Infinity
    this._hubMirrorHistory = null
    this._hubAppHistoryOldestMs = Infinity
    this._hubHistoryGestureReady = false
    this._hubEntryBoundaryMs = Date.now()
    this._hubDismissedInfoKeys = new Set(readHubDismissedInfoKeys())
    this._hubHasLeftListTop = false
    this._hubHistoryRevealBlockedUntil = 0
    this._hubDeferredHistory = []
    this._hubHistoryTotal = 0
    this._resetHardwarePeriods()
    this._listenHardwareAppHide()
    this._hardwareRefreshQueued = false
    this._hardwareRefreshGuard.invalidate()
    this._hardwareAwaitingPersistence = false
    this._hardwarePendingTurn = null
    this._hardwareLastChunkAt = 0
    this._hardwareStreamText = ''
    this._hardwareUserText = ''
    this._streamingHardwareKey = ''
    this._hardwareSettledIngressIds = new Set()
    this._hardwareLastSeqByIngress = {}
    // 开发阶段开启 SSE 首 Token 延迟诊断（上线前可删除此行）
    sseDiag.enable()
    const type = (options.type || 'genie') as string
    const config = chatConfig[type] || chatConfig.genie
    const win = wx.getSystemInfoSync()
    const { statusBarHeight, safeArea, screenHeight, windowWidth: ww } = win
    const windowWidth = typeof ww === 'number' ? ww : 375
    const safeAreaBottom = safeArea ? screenHeight - safeArea.bottom : 24

    const menu = wx.getMenuButtonBoundingClientRect()
    const navRightPadding = Math.max(
      16,
      Math.round(windowWidth - menu.left + 8),
    )

    const isGenie = type === 'genie'
    const genieLoggedIn = Boolean(getAccessToken())
    const genieChatNeedLogin = isGenie && !genieLoggedIn
    const fromHub = isGenie && String(options.from || '') === 'hub'
    const generationProgressCards = isGenie && genieLoggedIn
      ? buildGenerationProgressCards(null)
      : []
    const initialHubBottomInsetPx = hubBottomInsetForPage(fromHub, asHubTab)
    const { msgListHeightPx, msgListBaseHeightPx: initialMsgListBase } = computeMsgListHeights(
      win,
      hubInputBottomPadPx(fromHub, Math.max(safeAreaBottom, 8)),
      false,
      type,
      fromHub ? false : generationProgressCards.length > 0,
      fromHub ? initialHubBottomInsetPx + HUB_SKELETON_ROW_PX : 0,
      fromHub
        ? splitHubFunctionCards(mapGenerationProgressToHubFunctionCards(generationProgressCards)).processCards.length
        : 0,
    )

    const messages = isGenie
      ? []
      : (config.messages || []).map((m, i) => ({
          ...m,
          msgKey: m.msgKey || `init-${i}`,
        }))

    // 深度报告：URL 携带 reportId 时只解读这一份；为空则保持空字符串，由 Agent 默认读最新报告
    const reportId = type === 'report' ? String(options.reportId || '').trim() : ''

    this.setData({
      statusBarHeight,
      safeAreaBottom: Math.max(safeAreaBottom, 8),
      navRightPadding,
      msgListHeightPx,
      msgListBaseHeightPx: initialMsgListBase,
      type,
      ...config,
      messages,
      genieChatNeedLogin,
      fromHub,
      ...(fromHub && isGenie
        ? {
          title: '魔镜',
          placeholder: hubPlaceholderForPhase('open'),
          hubSuggestions: hubSuggestionsForPhase('open'),
        }
        : {}),
      isHubTab: asHubTab,
      hubBootstrapLoading: fromHub && genieLoggedIn,
      hubBottomInsetPx: initialHubBottomInsetPx,
      historyLoading:
        (isGenie && genieLoggedIn) ||
        (type === 'report' && Boolean(getAccessToken())),
      generationProgressCards,
      hubFunctionCards: [],
      deviceList: [],
      inputCanSend: false,
      reportId,
    })

    // 魔镜精灵：已登录才拉历史；未登录仅展示登录引导
    if (isGenie && genieLoggedIn) {
      this.startGenerationProgressSubscription()
      void this.loadChatHistoryForGenie()
      if (fromHub) void this.refreshHubBootstrap()
    }
    // 深度报告：加载历史对话
    if (type === 'report' && getAccessToken()) {
      void this.loadDeepReportHistory()
    }

    const rm = wx.getRecorderManager()
    this._recorderManager = rm
    rm.onStart(() => {
      if (!this._voiceFingerDown) {
        try {
          rm.stop()
        } catch {
          /* 尚未就绪时 stop 可能无效，忽略 */
        }
        return
      }
      this._voiceRecordStarted = true
      this._voiceStartPending = false
      this.setData({ voiceRecording: true })
      wx.showToast({ title: '正在录音…', icon: 'none', duration: 60000 })
    })
    rm.onStop((res) => {
      this._onRecorderManagerStop(res)
    })
    rm.onError((err) => {
      console.error('[chat-detail] RecorderManager.onError', err)
      wx.hideToast()
      this._voiceRecordStarted = false
      this._voiceStartPending = false
      this.setData({ voiceRecording: false })
      const msg = err && typeof (err as WechatMiniprogram.GeneralCallbackResult).errMsg === 'string'
        ? (err as WechatMiniprogram.GeneralCallbackResult).errMsg
        : ''
      const title =
        /not support|不支持|fail system|interrupted|operate.*too\s*frequent/i.test(msg)
          ? '当前机型请尝试松手稍等再录'
          : /auth|deny|permission|authorize/i.test(msg)
            ? '请允许麦克风权限后重试'
            : '录音失败，请长按麦克风说话'
      wx.showToast({ title, icon: 'none' })
    })

  },

  onReady() {
    if (asHubTab && this.data.fromHub) {
      this._scheduleHubTabBarInsetSync(0)
    }
    this._scheduleMessageListViewportSync(0)
  },

  shouldShowGenerationProgressStrip(): boolean {
    return (
      this.data.type === 'genie' &&
      !this.data.fromHub &&
      !this.data.genieChatNeedLogin &&
      (this.data.generationProgressCards || []).length > 0
    )
  },

  _isDismissedTaskCard(card?: { cardKind?: string; taskId?: string; cardId?: string; failed?: boolean; status?: string }): boolean {
    return isDismissedTaskCard(String(getStoredUserId() || ''), this._historySessionId || '', card)
  },

  _visibleProgressCards(cards: GenerationProgressCard[]): GenerationProgressCard[] {
    cards = cards.filter((card) => !this._isDismissedTaskCard(card))
    if (!this.data.fromHub) return filterViewedCompletedProgressCards(cards)
    const existing = this._hubWorkingMessages()
    return cards.filter((card) => {
      if (card.status !== 'completed' && card.status !== 'failed') return true
      const view = mapProgressCardToHubFunctionCard(card)
      if (!view || view.cardKind !== 'result') return true
      return !existing.some((item) => (
        item.role === 'hub_result' && hubResultCardsMatch(item.hubResultCard, view)
      ))
    })
  },

  _rememberHubCardReturn(card?: GenerationProgressCard) {
    if (!this.data.fromHub || !card?.kind) return
    rememberHubTempReturn({
      sourceKind: card.kind,
      taskId: card.taskId,
      reportId: card.reportId,
    })
  },

  _forgetHubTempReturn() {
    consumeHubTempReturn()
  },

  _agentReturnQuery(): string {
    return this.data.fromHub ? '&from=agent' : ''
  },

  _progressUi(cards: GenerationProgressCard[], baseMessages?: ChatMessage[]) {
    cards = cards.filter((card) => !this._isDismissedTaskCard(card))
    if (!this.data.fromHub) {
      return {
        generationProgressCards: cards,
        hubFunctionCards: [] as HubFunctionCardView[],
      }
    }
    const views = mapGenerationProgressToHubFunctionCards(cards)
    const { processCards } = splitHubFunctionCards(views)
    const serverProcess = (this._serverHubCards || []).filter((item) => item.cardKind !== 'result' && !this._isDismissedTaskCard(item))
    const serverResults = (this._serverHubCards || []).filter((item) => item.cardKind === 'result')
    // 结果卡只来自服务端消息；完成后的任务卡退出消息流。
    const allResults = dedupeHubResultCards(serverResults)
    const visibleProcess = filterProcessCardsCoveredByResults(
      dedupeHubProcessCards([...serverProcess, ...processCards]),
      allResults,
    ).filter((card) => !isDismissedHubInfoMessage({
      role: 'hub_card',
      msgKey: hubProcessMessageKey(card),
      hubFunctionCard: card,
    }, this._hubDismissedInfoKeys))
    const processMessages = upsertHubProcessMessages(
      stripTimeMessages(baseMessages || this._hubWorkingMessages()),
      visibleProcess,
    )
    const visibleCards = cards.filter((card) => {
      if (card.status === 'completed' || card.status === 'failed' || card.status === 'cancelled') return true
      return !liveTaskCoveredByResults(card.kind, card.taskId, allResults)
    })
    return {
      generationProgressCards: visibleCards,
      // 中枢页面不再把任务卡挂在输入栏上；保留字段只是为了兼容旧的
      // 高度计算和其它调用方，真正的卡片位于 messages。
      hubFunctionCards: [] as HubFunctionCardView[],
      messages: sortConversationByTime(upsertHubResultMessages(processMessages, allResults)),
    }
  },

  _rememberServerHubCard(view: HubFunctionCardView) {
    if (this._isDismissedTaskCard(view)) return
    if (isDismissedHubInfoMessage({
      role: 'hub_card',
      msgKey: hubProcessMessageKey(view),
      hubFunctionCard: view,
    }, this._hubDismissedInfoKeys)) return
    if (isFinishedHubProcessCard(view)) {
      const next = (this._serverHubCards || []).filter((item) => {
        if (item.cardKind !== 'task' || item.failed) return true
        if (hubProcessIdentity(item) === hubProcessIdentity(view)) return false
        if (view.taskId && item.taskId === view.taskId) return false
        if (item.sourceKind === view.sourceKind && !item.failed) return false
        return true
      })
      this._serverHubCards = next
      return
    }
    const key = view.cardKind === 'result' ? hubResultMessageKey(view) : hubProcessMessageKey(view)
    const next = (this._serverHubCards || []).filter((item) => {
      if (view.cardKind === 'result' && item.cardKind === 'task' && !item.failed && item.sourceKind === view.sourceKind) {
        return !liveTaskCoveredByResults(item.sourceKind, hubProcessTaskId(item), [view])
      }
      if (view.cardKind === 'result' && view.taskId && item.taskId === view.taskId && item.cardKind === 'task') return false
      if (view.cardKind !== 'result' && item.cardKind !== 'result') {
        if (hubProcessIdentity(item) === hubProcessIdentity(view)) return false
        if (
          view.cardKind === 'task' && !view.failed
          && item.cardKind === 'task' && !item.failed
          && item.sourceKind === view.sourceKind
        ) return false
      }
      const itemKey = item.cardKind === 'result' ? hubResultMessageKey(item) : hubProcessMessageKey(item)
      if (view.cardKind === 'result' && item.cardKind === 'result' && hubResultCardsMatch(item, view)) return false
      return itemKey !== key
    })
    this._serverHubCards = [...next, view]
  },

  _resetServerHubCardsFromMessages(messages: ChatMessage[]) {
    this._serverHubCards = []
    ;(messages || []).forEach((item) => {
      const occurredAtMs = Number(item.sentAtMs) || 0
      if (item.hubFunctionCard?.fromServer) {
        this._rememberServerHubCard(occurredAtMs > 0
          ? { ...item.hubFunctionCard, occurredAtMs: item.hubFunctionCard.occurredAtMs || occurredAtMs }
          : item.hubFunctionCard)
      }
      if (item.hubResultCard?.fromServer) {
        this._rememberServerHubCard(occurredAtMs > 0
          ? { ...item.hubResultCard, occurredAtMs: item.hubResultCard.occurredAtMs || occurredAtMs }
          : item.hubResultCard)
      }
    })
  },

  _withServerHubCards(messages: ChatMessage[]): ChatMessage[] {
    const process = (this._serverHubCards || []).filter((item) => item.cardKind !== 'result')
    const results = (this._serverHubCards || []).filter((item) => item.cardKind === 'result')
    const merged = upsertHubResultMessages(
      upsertHubProcessMessages(messages, dedupeHubProcessCards(process)),
      dedupeHubResultCards(results),
    )
    const live = this._liveDecisionCardTimes || {}
    // A repeated product lookup reuses card_id. Keep this turn's decision after
    // its reply, even when the typewriter redraws from an older message snapshot.
    return [
      ...merged.filter((item) => !live[item.msgKey || '']),
      ...merged.filter((item) => Boolean(live[item.msgKey || '']))
        .map((item) => ({ ...item, sentAtMs: live[item.msgKey || ''] })),
    ]
  },

  _applyServerFunctionCard(raw: unknown, occurredAtMs = 0) {
    let view = mapServerFunctionCard(raw)
    if (!view) return
    // 查询旧任务补出的结果卡属于原完成时间，不能按本次查询时间插入首屏。
    if (view.cardKind === 'result' && occurredAtMs > 0) view = { ...view, occurredAtMs }
    if (view.cardKind === 'decision' && view.decisionStatus !== 'done') {
      const key = hubProcessMessageKey(view)
      this._liveDecisionCardTimes[key] = this._liveDecisionCardTimes[key] || Date.now()
    } else if (isCompletedDecisionCard(view)) {
      delete this._liveDecisionCardTimes[hubProcessMessageKey(view)]
    }
    this._rememberServerHubCard(view)
    if (this.data.fromHub) {
      const cards = view.cardKind === 'result'
        ? (this.data.generationProgressCards || []).filter((card) => (
          card.status === 'completed' || card.status === 'failed' || card.status === 'cancelled'
          || !liveTaskCoveredByResults(card.kind, card.taskId, [view])
        ))
        : (this.data.generationProgressCards || [])
      this._applyProgressUi(cards, this._hubWorkingMessages(), undefined, () => {
        this._scheduleMessageListViewportSync(0)
      })
      if (view.cardKind === 'result') {
        const nextTargets = { ...this._generationProgressDisplayTargets }
        delete nextTargets[view.sourceKind]
        this._generationProgressDisplayTargets = nextTargets
        if (Object.keys(nextTargets).length) this.startGenerationProgressAnimation()
        else this.stopGenerationProgressAnimation()
      }
      return
    }
    this.setData({
      messages: this._withServerHubCards(this.data.messages as ChatMessage[]),
    }, () => {
      this._scheduleMessageListViewportSync(0)
    })
  },

  _resolveProgressCardFromTap(e: WechatMiniprogram.TouchEvent): GenerationProgressCard | undefined {
    const kind = String(e.currentTarget.dataset.kind || '') as GenerationProgressKind
    if (kind !== 'deep-report' && kind !== 'skin-diary' && kind !== 'skincare-cabinet') return undefined
    const taskId = String(e.currentTarget.dataset.taskId || '').trim()
    const reportId = String(e.currentTarget.dataset.reportId || '').trim()
    const resultId = String(e.currentTarget.dataset.resultId || '').trim()
    const msgKey = String(e.currentTarget.dataset.msgKey || '').trim()
    const host = msgKey
      ? (this.data.messages || []).find((item) => item.msgKey === msgKey)
      : undefined
    const resultCard = host?.hubResultCard
    if (resultCard?.cardKind === 'result') {
      if (resultCard.sourceKind === 'skin-analysis') return undefined
      return {
        kind: resultCard.sourceKind,
        title: resultCard.title,
        label: resultCard.title,
        progress: 100,
        tone: resultCard.sourceKind === 'deep-report' ? 'deep' : resultCard.sourceKind === 'skin-diary' ? 'diary' : 'cabinet',
        status: 'completed',
        taskId: resultCard.taskId || taskId,
        reportId: resultCard.reportId || reportId,
        resultId: resultCard.resultId || resultId,
        interactive: true,
      }
    }
    const cards = this.data.generationProgressCards || []
    const byTask = taskId ? cards.find((item) => item.taskId === taskId) : undefined
    if (byTask) return byTask
    const hostTask = host?.hubFunctionCard
    if (hostTask?.cardKind === 'task' && hostTask.failed) return undefined
    const byKind = cards.find((item) => item.kind === kind)
    if (byKind && host?.role !== 'hub_result') return byKind
    if (!taskId && !reportId && !resultId && !resultCard) return undefined
    return {
      kind,
      title: kind === 'deep-report' ? '深度报告' : kind === 'skin-diary' ? '肌肤日记' : '护肤品识别',
      label: '',
      progress: 100,
      tone: kind === 'deep-report' ? 'deep' : kind === 'skin-diary' ? 'diary' : 'cabinet',
      status: 'completed',
      taskId,
      reportId,
      resultId,
      interactive: true,
    }
  },

  _withHubResultMessages(serverMessages: ChatMessage[]): ChatMessage[] {
    const previousPhotos = this._hubWorkingMessages().filter((message) => message.imageUrl)
    serverMessages = serverMessages.map((message) => {
      if (!message.imageUrl) return message
      const previous = previousPhotos.find((photo) => photo.msgKey === message.msgKey)
      return previous ? { ...message, photoTaskId: previous.photoTaskId, photoDecisionId: previous.photoDecisionId } : message
    })
    const cached = readHubResultCache(String(getStoredUserId() || ''), this._historySessionId || '')
    const overlaid = applyHubResultCacheTimes(
      overlayHubClientMessages(serverMessages, this._hubWorkingMessages()),
      cached,
    )
    const withTurns = overlayPersistedHubTurns(overlaid, readPersistedHubTurns(this._historySessionId || ''))
    this._resetServerHubCardsFromMessages(withTurns)
    const views = mapGenerationProgressToHubFunctionCards(this.data.generationProgressCards)
    const { processCards } = splitHubFunctionCards(views)
    const serverProcess = (this._serverHubCards || []).filter((item) => item.cardKind !== 'result' && !this._isDismissedTaskCard(item))
    const serverResults = (this._serverHubCards || []).filter((item) => item.cardKind === 'result')
    const allResults = dedupeHubResultCards(serverResults)
    const withProcessCards = upsertHubProcessMessages(
      withTurns.filter((item) => !isDismissedHubInfoMessage(item, this._hubDismissedInfoKeys)),
      filterProcessCardsCoveredByResults(dedupeHubProcessCards([...processCards, ...serverProcess]), allResults)
        .filter((card) => !isDismissedHubInfoMessage({
          role: 'hub_card',
          msgKey: hubProcessMessageKey(card),
          hubFunctionCard: card,
        }, this._hubDismissedInfoKeys)),
    )
    return withTimeDividers(
      enrichAiBubbleFlags(
        upsertHubResultMessages(sortConversationByTime(withProcessCards), allResults),
        { genieSending: false },
      ),
    )
  },

  _hubProcessCardCount(cards: GenerationProgressCard[]): number {
    // 中枢过程卡位于 scroll-view，不占用底部 input-bar 的高度。
    void cards
    return 0
  },

  _msgListHeightsDataForInputStrip(
    hasPendingPhoto: boolean,
    hasGenerationProgressOverride?: boolean,
    hubFunctionCardCountOverride?: number,
  ): { msgListHeightPx: number; msgListBaseHeightPx: number } {
    const hasGenerationProgress = this.data.fromHub
      ? false
      : hasGenerationProgressOverride !== undefined
        ? hasGenerationProgressOverride
        : this.shouldShowGenerationProgressStrip()
    const hubFunctionCardCount = this.data.fromHub
      ? (hubFunctionCardCountOverride !== undefined
        ? hubFunctionCardCountOverride
        : (this.data.hubFunctionCards || []).length)
      : 0
    const win = wx.getSystemInfoSync()
    const { msgListBaseHeightPx: baseH } = computeMsgListHeights(
      win,
      hubInputBottomPadPx(this.data.fromHub, this.data.safeAreaBottom),
      hasPendingPhoto,
      this.data.type,
      hasGenerationProgress,
      computeHubChromePx(this.data),
      hubFunctionCardCount,
    )
    const kb = this.data.keyboardBottom || 0
    const measuredBase = kb <= 0 && this._isComposerKeyboardSettling() && this._preKeyboardMsgListViewportPx > 0
      ? this._preKeyboardMsgListViewportPx
      : this._measuredMsgListViewportPx > 0
        ? this._measuredMsgListViewportPx
        : baseH
    return {
      msgListBaseHeightPx: measuredBase,
      msgListHeightPx: kb > 0 ? Math.max(100, measuredBase - kb) : measuredBase,
    }
  },

  _dismissHubPreamble(force = false) {
    if (!this.data.fromHub) return
    if (!force && this.data.hubPreamble?.kind === 'result_ready') return
    this._hubPreambleDismissed = true
    const hasChromeMessage = this._hubWorkingMessages().some((item) => (
      isHardwareDialogueHandoffMsgKey(item.msgKey) || isHubDailyGreetingMsgKey(item.msgKey)
    ))
    if (!this.data.hubPreamble && !this.data.hubPreambleExpanded && !this.data.hubHardwareHandoff && !hasChromeMessage) return
    this._measuredMsgListViewportPx = 0
    this._preKeyboardMsgListViewportPx = 0
    this._measuredHubChromePx = 0
    const hubPatch = {
      hubPreamble: null as HubPreamble | null,
      hubPreviousRound: null as { summary: string; scrollTargetMsgKey: string } | null,
      hubPreambleExpanded: false,
      hubHardwareHandoff: null as HardwareDialogueHandoff | null,
      hubHardwareHandoffExpanded: false,
    }
    const nextMessages = this._hubWorkingMessages().filter((item) => (
      !isHardwareDialogueHandoffMsgKey(item.msgKey) && !isHubDailyGreetingMsgKey(item.msgKey)
    ))
    if (
      isHardwareDialogueHandoffMsgKey(this._hubWindowStartKey)
      || isHubDailyGreetingMsgKey(this._hubWindowStartKey)
    ) {
      this._hubWindowStartKey = ''
    }
    this._setMessages(nextMessages, {
      ...hubPatch,
      ...this._hubLayoutFrom(hubPatch),
    }, () => {
      this._scheduleMessageListViewportSync(0)
    })
  },

  _activeHardwareHandoff(): HardwareDialogueHandoff | null {
    if (!this.data.fromHub || this._hubPreambleDismissed || this._hubViewingHistory) return null
    return null
  },

  /** 首屏只承接镜端最后一条有效回复，完整逐字稿仍留在镜端会话中。 */
  _ensureHubHardwareHandoffMessage(
    messages: ChatMessage[],
    handoff?: HardwareDialogueHandoff | null,
  ): ChatMessage[] {
    if (!this.data.fromHub || this._hubPreambleDismissed || !handoff) {
      return messages.filter((item) => !isHardwareDialogueHandoffMsgKey(item.msgKey))
    }
    const msgKey = hardwareDialogueHandoffMsgKey(handoff.sessionId)
    const timeline = messages.filter((item) => (
      !isHardwareDialogueHandoffMsgKey(item.msgKey) || item.msgKey === msgKey
    ))
    if (timeline.some((item) => item.msgKey === msgKey)) return timeline
    return [
      ...timeline,
      {
        role: 'ai',
        msgKey,
        content: handoff.preview,
        sentAtMs: handoff.activityMs,
      },
    ]
  },

  _injectHubHardwareHandoffMessage(handoff?: HardwareDialogueHandoff | null) {
    const active = handoff || this._activeHardwareHandoff()
    if (!active) return
    const msgKey = hardwareDialogueHandoffMsgKey(active.sessionId)
    this._hubWindowStartKey = msgKey
    this._setMessages(this._ensureHubHardwareHandoffMessage(this._hubWorkingMessages(), active), {
      scrollToId: '',
    })
  },

  _ensureHubDailyGreetingMessage(messages: ChatMessage[]): ChatMessage[] {
    const dailyChrome = this.data.fromHub
      && !this._hubPreambleDismissed
      && !this._hubViewingHistory
      && this.data.hubEntryState === 'daily'
      && !this._activeHardwareHandoff()
    if (!dailyChrome) {
      return messages.filter((item) => !isHubDailyGreetingMsgKey(item.msgKey))
    }
    if (messages.some((item) => isHubDailyGreetingMsgKey(item.msgKey))) return messages
    return [
      ...messages,
      {
        role: 'ai',
        msgKey: HUB_DAILY_GREETING_MSG_KEY,
        content: HUB_DAILY_GREETING,
        sentAtMs: Date.now(),
      },
    ]
  },

  _hubWorkingMessages(): ChatMessage[] {
    if (this._hubFullTimeline.length) return this._hubFullTimeline
    return stripTimeMessages(this.data.messages as ChatMessage[])
  },

  _hubPersistTurns() {
    persistHubTurnsFromMessages(this._historySessionId || '', this._hubWorkingMessages())
  },

  _publishHubMessages(
    full: ChatMessage[],
    extra?: Record<string, unknown>,
    callback?: () => void,
  ) {
    // 历史、实时同步和时间轴合并都必须经过同一关闭过滤，避免旧快照复活。
    full = full.filter((message) => !isHardwarePresentationMessage(message) && !this._isDismissedTaskCard(message.hubFunctionCard))
    const handoff = this._activeHardwareHandoff()
    const timeline = this._ensureHubDailyGreetingMessage(
      this._ensureHubHardwareHandoffMessage(
        filterDurableHubHistoryMessages(
          collapseDuplicateHubResultMessages(stripTimeMessages(full)),
          true,
          this._hubDismissedInfoKeys,
        ),
        handoff,
      ),
    )
    this._hubFullTimeline = timeline
    writeHubResultCache(String(getStoredUserId() || ''), this._historySessionId || '', timeline)
    let phase = resolveHubRoundPhase(timeline)
    const dailyChrome = !this._hubViewingHistory
      && this.data.hubEntryState === 'daily'
      && !this._hubPreambleDismissed
      && !handoff
    if (!this._hubViewingHistory) {
      if (handoff) this._hubWindowStartKey = hardwareDialogueHandoffMsgKey(handoff.sessionId)
      else if (dailyChrome) this._hubWindowStartKey = HUB_DAILY_GREETING_MSG_KEY
      const start = computeHubWindowStartIndex(timeline, this._hubWindowStartKey)
      this._hubWindowStartKey = timeline[start]?.msgKey || this._hubWindowStartKey
    }
    const viewed = readHubViewedTaskIds()
    const unreadTaskId = this.data.hubPreamble?.kind === 'result_ready' ? this.data.hubPreamble.taskId : ''
    const previousRound = !this._hubViewingHistory && this.data.hubEntryState === 'result_ready' && unreadTaskId
      ? resolvePreviousRoundChrome(timeline, unreadTaskId, this.data.hubPreamble?.title || '')
      : null
    let visibleRaw = this._hubViewingHistory
      ? historyWindow(timeline, this._hubHistoryStartMs)
      : sliceHubCurrentRound(timeline, this._hubWindowStartKey)
    visibleRaw = selectHubFirstScreenMessages({
      timeline,
      currentRound: visibleRaw,
      viewingHistory: this._hubViewingHistory,
      entryState: String(this.data.hubEntryState || 'daily'),
      unreadTaskId,
      viewedTaskIds: viewed,
      entryBoundaryMs: this._hubEntryBoundaryMs,
      dismissedInfoKeys: this._hubDismissedInfoKeys,
    })
    visibleRaw = this._composeHardwareMessages(expandHubResultCardsForHistory(visibleRaw, true))
    if (!this._hubViewingHistory && !visibleRaw.length) {
      phase = this.data.hubEntryState === 'result_ready' ? 'result_closed' : 'new_blank'
    }
    const sending = Boolean(this.data.genieSending)
    const awaiting = Boolean(this.data.genieAwaitingFirstVisibleToken)
    const visible = withTimeDividers(
      enrichAiBubbleFlags(presentChatPhotos(visibleRaw, this._photoCompactOverrides, this._hubViewingHistory), {
        genieSending: extra && Object.prototype.hasOwnProperty.call(extra, 'genieSending')
          ? Boolean(extra.genieSending)
          : sending,
        awaitingFirstVisibleToken: extra && Object.prototype.hasOwnProperty.call(extra, 'genieAwaitingFirstVisibleToken')
          ? Boolean(extra.genieAwaitingFirstVisibleToken)
          : awaiting,
      }),
    )
    let dailyPreamble = this.data.hubPreamble
    if (dailyChrome) {
      const existingCopy = dailyPreamble?.kind === 'daily' && dailyPreamble.title
        ? {
          title: dailyPreamble.title,
          body: dailyPreamble.body || '',
          hint: dailyPreamble.hint || HUB_DAILY_INFO_HINT,
          expandable: Boolean(dailyPreamble.expandable),
        }
        : null
      const copy = existingCopy || buildDailyInfoFromTimeline(timeline)
      dailyPreamble = copy ? hubDailyPreambleFromCopy(copy) : null
    }
    const chips = (
      dailyChrome ? HUB_DAILY_SUGGESTIONS : hubSuggestionsForPhase(phase)
    ).slice(0, 3)
    const pageMore = extra && Object.prototype.hasOwnProperty.call(extra, 'hasMoreHistory')
      ? Boolean(extra.hasMoreHistory)
      : this.data.historyPageNo * 40 < this._hubHistoryTotal
    const rest = { ...(extra || {}) }
    delete rest.hasMoreHistory
    delete rest.messages
    const hubPatch = {
      hubRoundPhase: phase,
      hubReadyResultVisible: Boolean(unreadTaskId && visibleRaw.some((message) =>
        message.role === 'hub_result' && resultMatchesUnreadTask(message.hubResultCard, unreadTaskId))),
      hubViewingHistory: this._hubViewingHistory,
      hubPreviousRound: previousRound,
      placeholder: dailyChrome
        ? HUB_PLACEHOLDER_OPEN
        : hubPlaceholderForPhase(phase, this._hubViewingHistory),
      hasMoreHistory: previousHistoryDay([...timeline, ...this._hardwareHistoryDayMessages()], this._hubViewingHistory ? this._hubHistoryStartMs : Infinity) > 0
        || pageMore || this._hardwareSegmentsMore || Boolean(this._hubMirrorHistory?.more),
      ...rest,
      hubSuggestions: chips,
      ...(dailyChrome ? { hubPreamble: dailyPreamble } : {}),
    }
    this.setData({
      messages: visible,
      ...hubPatch,
      ...this._hubLayoutFrom(hubPatch),
    }, () => {
      this._scheduleMessageListViewportSync(0)
      if (callback) callback()
    })
  },

  _setMessages(
    messages: ChatMessage[],
    extra?: Record<string, unknown>,
    callback?: () => void,
  ) {
    if (!(this.data.fromHub && this.data.type === 'genie')) {
      this.setData({ messages: this.data.type === 'genie' ? withTimeDividers(this._composeHardwareMessages(stripTimeMessages(messages))) : messages, ...(extra || {}) }, callback)
      return
    }
    const previousWindow = stripTimeMessages(this.data.messages as ChatMessage[]).filter((item) => !isHardwarePresentationMessage(item))
    const merged = mergeHubConversation(this._hubWorkingMessages(), messages.filter((item) => !isHardwarePresentationMessage(item)), previousWindow)
    this._publishHubMessages(merged, extra, callback)
  },

  _applyProgressUi(
    cards: GenerationProgressCard[],
    baseMessages?: ChatMessage[],
    extra?: Record<string, unknown>,
    callback?: () => void,
  ) {
    const ui = this._progressUi(cards, baseMessages)
    if (!(this.data.fromHub && this.data.type === 'genie')) {
      this.setData({ ...ui, ...(extra || {}) }, callback)
      return
    }
    const { messages, ...rest } = ui
    this._setMessages(messages || this._hubWorkingMessages(), { ...rest, ...(extra || {}) }, callback)
  },

  _presentHubEntryMessages(messages: ChatMessage[], extra?: Record<string, unknown>) {
    const full = stripTimeMessages(messages)
    const entryWindow = sliceHubEntryVisibleMessages(full)
    this._hubViewingHistory = false
    this._hubHasLeftListTop = false
    this._hubHistoryRevealBlockedUntil = Date.now() + 800
    this._hubFullTimeline = full
    this._hubEntryBoundaryMs = Date.now()
    this._hubDismissedInfoKeys = new Set(readHubDismissedInfoKeys())
    this._hubWindowStartKey = entryWindow.visible[0]?.msgKey || ''
    this._hubDeferredHistory = entryWindow.deferred
    this._publishHubMessages(full, extra, () => {
      this._scheduleMessageListViewportSync(0)
    })
  },

  _hubLayoutFrom(partial: Record<string, unknown>): {
    msgListHeightPx: number
    msgListBaseHeightPx: number
    hubBottomInsetPx: number
  } {
    const merged = { ...this.data, ...partial } as typeof this.data
    const hubBottomInsetPx = merged.fromHub
      ? Math.max(
        0,
        Number(merged.hubBottomInsetPx) || hubBottomInsetForPage(merged.fromHub, merged.isHubTab),
      )
      : 0
    const hasGenerationProgress =
      !merged.fromHub && (merged.generationProgressCards || []).length > 0
    const hubFunctionCardCount = merged.fromHub
      ? (merged.hubFunctionCards || []).length
      : 0
    const win = wx.getSystemInfoSync()
    const chromePx = computeHubChromePx({ ...merged, hubBottomInsetPx })
    if (
      this._measuredMsgListViewportPx > 0
      && Math.abs(chromePx - this._measuredHubChromePx) > 1
      && !this._isComposerKeyboardSettling()
    ) {
      this._measuredMsgListViewportPx = 0
      this._preKeyboardMsgListViewportPx = 0
    }
    const { msgListBaseHeightPx: baseH } = computeMsgListHeights(
      win,
      hubInputBottomPadPx(merged.fromHub, merged.safeAreaBottom),
      (merged.pendingImages || []).length > 0,
      merged.type,
      hasGenerationProgress,
      chromePx,
      hubFunctionCardCount,
    )
    const kb = merged.keyboardBottom || 0
    const measuredBase = kb <= 0 && this._isComposerKeyboardSettling() && this._preKeyboardMsgListViewportPx > 0
      ? this._preKeyboardMsgListViewportPx
      : this._measuredMsgListViewportPx > 0
        ? this._measuredMsgListViewportPx
        : baseH
    return {
      msgListBaseHeightPx: measuredBase,
      msgListHeightPx: kb > 0 ? Math.max(100, measuredBase - kb) : measuredBase,
      hubBottomInsetPx,
    }
  },

  _scheduleHubTabBarInsetSync(delayMs = 0) {
    if (!asHubTab || !this.data.fromHub) return
    if (this._hubTabBarMeasureTimer) {
      clearTimeout(this._hubTabBarMeasureTimer)
    }
    this._hubTabBarMeasureTimer = setTimeout(() => {
      this._hubTabBarMeasureTimer = 0
      this._syncHubTabBarInset()
    }, Math.max(0, delayMs)) as unknown as number
  },

  _syncHubTabBarInset() {
    if (!asHubTab || !this.data.fromHub || this._isUnloading) return
    const page = this as unknown as {
      getTabBar?: () => WechatMiniprogram.Component.TrivialInstance | undefined
    }
    const tabBar = typeof page.getTabBar === 'function' ? page.getTabBar() : undefined
    if (!tabBar) return
    wx.createSelectorQuery()
      .in(tabBar)
      .select('.hub-tabs--cover')
      .boundingClientRect((rect) => {
        if (!rect || this._isUnloading) return
        const measured = Math.ceil(Number(rect.height) || 0)
        if (measured <= 0) return
        const hubBottomInsetPx = Math.max(HUB_TAB_BAR_VISUAL_PX, measured)
        if (Math.abs(hubBottomInsetPx - this.data.hubBottomInsetPx) < 1) return
        this.setData(this._hubLayoutFrom({ hubBottomInsetPx }), () => {
          this._scheduleMessageListViewportSync(0)
        })
      })
      .exec()
  },

  /**
   * 用渲染后的真实坐标校正消息列表高度。
   *
   * 中枢页的建议词、输入框边框和安全区都可能受基础库/机型影响，
   * 只用 TS 常量估算时会把 scroll-view 算得过高，最后一条消息就会
   * 被 fixed input-bar 盖住。中枢页始终占满输入栏上方空间，消息仍从
   * 顶部正常排列；否则缩短 scroll-view 会裁掉消息并露出大块页面白底。
   */
  _scheduleMessageListViewportSync(delayMs = 0) {
    if (this._messageListMeasureTimer) {
      clearTimeout(this._messageListMeasureTimer)
    }
    this._messageListMeasureTimer = setTimeout(() => {
      this._messageListMeasureTimer = 0
      this._syncMessageListViewport()
    }, Math.max(0, delayMs)) as unknown as number
  },

  _syncMessageListViewport() {
    if (this._isUnloading || this.data.type === 'device' || this.data.genieChatNeedLogin) return
    wx.nextTick(() => {
      if (this._isUnloading || this.data.type === 'device' || this.data.genieChatNeedLogin) return
      wx.createSelectorQuery()
        .select('.msg-list')
        .fields({ rect: true, scrollOffset: true })
        .select('.msg-list-tail-gap')
        .boundingClientRect()
        .select('.input-bar')
        .boundingClientRect()
        .exec((rects) => {
          if (this._isUnloading) return
          const list = rects?.[0] as (WechatMiniprogram.BoundingClientRectCallbackResult & { scrollTop?: number }) | undefined
          const tail = rects?.[1] as WechatMiniprogram.BoundingClientRectCallbackResult | undefined
          const bar = rects?.[2] as WechatMiniprogram.BoundingClientRectCallbackResult | undefined
          if (!list || !bar || !Number.isFinite(list.top) || !Number.isFinite(bar.top)) return
          const availableHeight = Number(bar.top) - Number(list.top)
          // 节点短暂重排时可能拿到反向坐标；不要用兜底高度覆盖正常布局。
          if (!Number.isFinite(availableHeight) || availableHeight <= 0) return
          const scrollTop = Number(list.scrollTop) || 0
          const contentHeight = tail && Number.isFinite(tail.bottom)
            ? Number(tail.bottom) - Number(list.top) + scrollTop
            : availableHeight
          const measuredHeight = this.data.fromHub
            ? Math.max(1, Math.floor(availableHeight))
            : Math.max(
              1,
              Math.floor(Math.min(availableHeight, Math.max(1, contentHeight))),
            )
          const keyboardBottom = this.data.keyboardBottom || 0
          const keyboardSettling = this._isComposerKeyboardSettling()
          if (keyboardSettling) {
            // 键盘动画未结束时只跟着输入栏校正列表高度，绝不改静息基准。
            if (keyboardBottom > 0) {
              const nextHeight = Math.max(100, measuredHeight)
              if (Math.abs(nextHeight - this.data.msgListHeightPx) > 1) {
                this.setData({ msgListHeightPx: nextHeight })
              }
            }
            return
          }
          const restBaseline = this._preKeyboardMsgListViewportPx > 0
            ? this._preKeyboardMsgListViewportPx
            : this.data.msgListBaseHeightPx
          // 收起后视口若仍偏矮，保留弹起前的高度，否则输入栏下方会留下一条空白。
          if (restBaseline > 0 && measuredHeight + 32 < restBaseline) {
            return
          }
          if (keyboardBottom === 0) {
            this._measuredMsgListViewportPx = measuredHeight
            this._measuredHubChromePx = computeHubChromePx(this.data)
            if (this._preKeyboardMsgListViewportPx > 0) {
              this._preKeyboardMsgListViewportPx = measuredHeight
            }
          }
          const nextBase = keyboardBottom > 0
            ? this.data.msgListBaseHeightPx
            : this._measuredMsgListViewportPx
          const nextHeight = keyboardBottom > 0
            ? Math.max(100, measuredHeight)
            : measuredHeight
          const updates: Record<string, number> = {}
          if (Math.abs(nextHeight - this.data.msgListHeightPx) > 1) {
            updates.msgListHeightPx = nextHeight
          }
          if (keyboardBottom === 0 && Math.abs(nextBase - this.data.msgListBaseHeightPx) > 1) {
            updates.msgListBaseHeightPx = nextBase
          }
          if (Object.keys(updates).length) {
            this.setData(updates, () => {
              // 高度变小后 scroll-view 可能保留旧 scrollTop；重新触发尾部锚点，
              // 否则最后一张结果卡仍可能停在输入栏后面。
              if (
                keyboardBottom === 0 &&
                this.data.fromHub &&
                this.data.messages.length > 0 &&
                this.data.scrollToId === 'msg-list-tail-anchor'
              ) {
                this.setData({ scrollToId: '' }, () => {
                  this.setData({ scrollToId: 'msg-list-tail-anchor' })
                })
              }
            })
          }
        })
    })
  },

  startGenerationProgressSubscription() {
    if (this.data.type !== 'genie' || this.data.genieChatNeedLogin || !getAccessToken()) return
    if (!this._generationProgressPollTimer) {
      this._generationProgressPollTimer = setInterval(() => {
        void this._pollActiveGenerationTasks()
      }, 8000) as unknown as number
    }
    this._requestGenerationProgressSync()
    if (!this._unsubscribeTaskRealtime) {
      this._unsubscribeTaskRealtime = taskRealtimeManager.onSyncRequired((signal: TaskSyncSignal) => {
        if (!this._pageVisible || this.data.type !== 'genie') return
        if (signal.reason === 'disconnected') {
          // 实时通道断开时先补一次权威快照；Centrifuge 自己会继续重连，
          // 重连成功后再由 reconnected 信号触发完整同步。
          this._requestGenerationProgressSync()
        } else if (signal.reason === 'reconnected' || (
          signal.reason === 'task.changed' && this.shouldRefreshGenerationProgress(signal.event)
        )) {
          this._requestGenerationProgressSync(
            signal.reason === 'task.changed' ? signal.event?.taskId : undefined,
          )
        }
      })
    }
    void taskRealtimeManager.connect().catch((err: unknown) => {
      console.warn('[chat-detail][generation-progress] connect task realtime failed', err)
      // 首次连接失败不能让刚创建的任务永远停留在 SSE 初始卡片；
      // 先补一次 HTTP 权威快照，后续由共享客户端按退避策略重连。
      this._scheduleGenerationProgressRefreshRetry()
    })
  },

  shouldRefreshGenerationProgress(event: TaskChangedEvent | undefined) {
    if (!event || !event.serviceDomain) return true
    return event.serviceDomain === 'deep_research' ||
      event.serviceDomain === 'skin_diary' ||
      event.serviceDomain === 'skincare_cabinet' ||
      event.serviceDomain === 'skinvault'
  },

  stopGenerationProgressSubscription() {
    if (this._generationProgressPollTimer) {
      clearInterval(this._generationProgressPollTimer)
      this._generationProgressPollTimer = 0
    }
    if (this._unsubscribeTaskRealtime) {
      this._unsubscribeTaskRealtime()
      this._unsubscribeTaskRealtime = null
    }
    this.stopGenerationProgressAnimation()
    if (this._generationProgressRefreshRetryTimer) {
      clearTimeout(this._generationProgressRefreshRetryTimer)
      this._generationProgressRefreshRetryTimer = 0
    }
    this.clearCabinetCompletedProgressTimer()
    this._taskSyncGate?.reset()
    this._generationProgressRequestSeq += 1
  },

  _ensureTaskSyncGate(): DeferredTaskSync {
    if (!this._taskSyncGate) {
      this._taskSyncGate = createDeferredTaskSync({
        isBlocked: () => Boolean(
          this.data.genieSending || this._activeSseTask || this._activeAiStream || this._historyLoadInFlight,
        ),
        refresh: async (request) => {
          if (this._isUnloading || !this._pageVisible || this.data.type !== 'genie') return
          if (request.fullSync || !request.taskIds.length) {
            await this.refreshGenerationProgressCards()
            return
          }
          await Promise.all(request.taskIds.map((taskId) => this.refreshGenerationProgressTask(taskId)))
        },
      })
    }
    return this._taskSyncGate
  },

  _requestGenerationProgressSync(taskId?: string) {
    if (taskId) {
      // 单任务快照只合并卡片，不重拉聊天消息；流式回复中也应即时更新。
      void this.refreshGenerationProgressTask(taskId).catch((error: unknown) => {
        console.warn('[chat-detail][generation-progress] task sync failed', error)
      })
      return
    }
    void this._ensureTaskSyncGate().request(taskId).catch((error: unknown) => {
      console.warn('[chat-detail][generation-progress] deferred task sync failed', error)
    })
  },

  _flushGenerationProgressSync() {
    if (!this._taskSyncGate) return
    void this._taskSyncGate.flush().catch((error: unknown) => {
      console.warn('[chat-detail][generation-progress] deferred task sync failed', error)
    })
  },

  _scheduleGenerationProgressRefreshRetry() {
    if (this._generationProgressRefreshRetryTimer) {
      clearTimeout(this._generationProgressRefreshRetryTimer)
    }
    this._generationProgressRefreshRetryTimer = setTimeout(() => {
      this._generationProgressRefreshRetryTimer = 0
      if (this._isUnloading || this.data.type !== 'genie' || this.data.genieChatNeedLogin) return
      this._requestGenerationProgressSync()
    }, 1200) as unknown as number
  },

  startGenerationProgressAnimation() {
    if (this._generationProgressAnimateTimer) return
    this._generationProgressAnimateTimer = setInterval(() => {
      const cards = this.data.generationProgressCards || []
      let hasActiveTarget = false
      const updates: Record<string, number | string> = {}
      cards.forEach((card, idx) => {
        const target = this._generationProgressDisplayTargets[card.kind]
        if (!target || !target.storageKey || card.status === 'completed' || card.status === 'failed') return
        const current = normalizePercent(card.progress)
        if (current >= target.target) return
        const step = card.kind === 'skin-diary'
          ? externalTaskProgressChaseStep(current, target.target)
          : GENERATION_DISPLAY_CHASE_STEP
        hasActiveTarget = true
        if (step <= 0) return
        const nextProgress = saveDeepReportDisplayProgress(
          target.storageKey,
          Math.min(target.target, current + step),
          target.target,
        )
        updates[`generationProgressCards[${idx}].progress`] = nextProgress
        updates[`generationProgressCards[${idx}].label`] = `${card.title} · ${nextProgress}%`
      })
      if (!hasActiveTarget) {
        this.stopGenerationProgressAnimation()
        return
      }
      if (!Object.keys(updates).length) return
      const nextCards = cards.map((card, idx) => {
        const progress = updates[`generationProgressCards[${idx}].progress`]
        if (typeof progress !== 'number') return card
        return {
          ...card,
          progress,
          label: String(updates[`generationProgressCards[${idx}].label`] || card.label),
        }
      })
      if (this.data.fromHub) {
        this._applyProgressUi(nextCards, undefined, updates, () => {
          this._scheduleMessageListViewportSync(0)
        })
      } else {
        this.setData({ ...updates, hubFunctionCards: this.data.hubFunctionCards }, () => {
          this._scheduleMessageListViewportSync(0)
        })
      }
    }, GENERATION_DISPLAY_CHASE_INTERVAL_MS) as unknown as number
  },

  stopGenerationProgressAnimation() {
    if (this._generationProgressAnimateTimer) {
      clearInterval(this._generationProgressAnimateTimer)
      this._generationProgressAnimateTimer = 0
    }
  },

  _collectGenerationTaskIds(messages?: ChatMessage[]): Set<string> {
    const ids = new Set(this._generationRestoreTaskIds)
    for (const card of this.data.generationProgressCards || []) {
      if (card.taskId && !['completed', 'failed', 'cancelled'].includes(card.status || '')) ids.add(card.taskId)
    }
    for (const message of messages || this._hubWorkingMessages()) {
      const card = message.hubFunctionCard
      if (card?.cardKind === 'task' && !card.failed
        && ['deep-report', 'skin-diary', 'skincare-cabinet'].includes(card.sourceKind)) {
        const id = hubProcessTaskId(card)
        if (id) ids.add(id)
      }
    }
    return ids
  },

  async _restoreGenerationTaskCards(taskIds: Set<string>, snapshots: Array<{
    taskId?: string; card?: Record<string, unknown>; createdAt?: string; updatedAt?: string; status?: string
  }>) {
    const accountId = getStoredUserId()
    const seq = this._generationProgressRequestSeq
    const byId = new Map(snapshots.filter((task) => task.taskId).map((task) => [task.taskId!, task]))
    const ids = new Set([...taskIds, ...byId.keys()])
    const outcomes = await Promise.allSettled(Array.from(ids, async (id) => {
      const snapshot = byId.get(id)
      // 列表快照与原任务 ID 相同时可直接复用；否则查原任务，不用最新任务替代。
      const view = mapServerFunctionCard(snapshot?.card)
      const task = view?.taskId === id ? snapshot : await TaskApi.get(id,
        { showLoading: false, showError: false }).then((res) => res.code === 0 ? res.data : null)
      return { id, task }
    }))
    if (this._isUnloading || accountId !== getStoredUserId() || seq !== this._generationProgressRequestSeq) return
    for (const outcome of outcomes) {
      if (outcome.status !== 'fulfilled') continue
      const { id, task } = outcome.value
      if (!task || task.taskId !== id) continue
      if (dismissedFailureProgress(task)) {
        this._generationRestoreTaskIds.delete(id)
        continue
      }
      const view = mapServerFunctionCard(task.card)
      if (!view || view.taskId !== id) continue
      this._rememberServerHubCard({ ...view,
        occurredAtMs: parseSendTimeMs(task.updatedAt || task.createdAt) || view.occurredAtMs,
      })
      if (view.cardKind === 'result' || ['failed', 'cancelled'].includes(task.status || '')) {
        this._generationRestoreTaskIds.delete(id)
      } else this._generationRestoreTaskIds.add(id)
    }
  },

  async _pollActiveGenerationTasks() {
    if (this._generationProgressPollBusy || !this._pageVisible || this._isUnloading
      || this.data.type !== 'genie' || this.data.genieChatNeedLogin || !getAccessToken()) return
    const ids = this._collectGenerationTaskIds()
    if (!ids.size) return
    this._generationProgressPollBusy = true
    try {
      // 单任务合并不会覆盖正在输出的文字，不受整段流式回复的同步闸门阻塞。
      await Promise.allSettled(Array.from(ids, (id) => this.refreshGenerationProgressTask(id)))
    } finally {
      this._generationProgressPollBusy = false
    }
  },

  async refreshGenerationProgressTask(taskId: string) {
    const accountId = getStoredUserId()
    const requestSeq = this._generationProgressRequestSeq
    const response = await TaskApi.get(taskId, { showLoading: false, showError: false })
    if (this._isUnloading || !this._pageVisible || accountId !== getStoredUserId()
      || requestSeq !== this._generationProgressRequestSeq) return
    const task = response.code === 0 ? response.data : null
    if (!task) return
    if (dismissedFailureProgress(task)) {
      this._serverHubCards = (this._serverHubCards || []).filter((card) => card.taskId !== task.taskId)
      this._applyProgressUi(
        (this.data.generationProgressCards || []).filter((item) => item.taskId !== task.taskId),
        this._hubWorkingMessages().filter((message) => message.hubFunctionCard?.taskId !== task.taskId),
      )
      return
    }

    // HotGo 已保存标准卡片，直接合并可恢复没有本地进度卡的已完成任务。
    const authoritativeCard = mapServerFunctionCard(task.card)
    if (authoritativeCard && authoritativeCard.taskId === task.taskId) {
      this._applyServerFunctionCard(task.card, parseSendTimeMs(task.updatedAt || task.createdAt) || 0)
      if (authoritativeCard.cardKind === 'result' || ['failed', 'cancelled'].includes(task.status)) {
        this._generationRestoreTaskIds.delete(taskId)
      }
    }

    const kind: GenerationProgressKind | '' = task.taskType === 'skin_diary' || task.taskType === 'skin_diary_generation'
      ? 'skin-diary'
      : task.taskType === 'skincare_cabinet' || task.taskType === 'cabinet_product_research'
        ? 'skincare-cabinet'
        : task.taskType === 'deep_report' || task.taskType === 'deep_research'
          ? 'deep-report'
          : ''
    if (!kind) return

    const existingCard = (this.data.generationProgressCards || [])
      .find((item) => item.kind === kind)
    const incomingTime = Date.parse(task.updatedAt || task.createdAt || '')
    const existingTime = Date.parse(existingCard?.updatedAt || '')
    if (
      existingCard?.taskId !== task.taskId &&
      Number.isFinite(incomingTime) &&
      Number.isFinite(existingTime) &&
      incomingTime < existingTime
    ) return

    const completed = isGenerationProgressCompleted(task.status)
    const failed = isGenerationProgressFailed(task.status)
    const rawTarget = hasAuthoritativeProgressPercent({
      progressPercent: task.progressPercent,
      status: task.status,
    })
      ? normalizePercent(task.progressPercent)
      : externalTaskProgressTarget(kind, task.stage, task.status)
    const target = generationAnimationCeiling(kind, task.stage, task.status, rawTarget, completed)
    const storageKey = kind !== 'skincare-cabinet' && !completed && !failed
      ? getGenerationProgressDisplayStorageKey(kind, {
        taskId: task.taskId,
        reportId: kind === 'deep-report' ? task.taskId : undefined,
        resultId: task.renderViewId || task.contentId,
        stageCode: GENERATION_PROGRESS_DISPLAY_STAGE_CODE,
        surface: GENERATION_PROGRESS_DISPLAY_SURFACE,
      })
      : ''
    const storedProgress = readDeepReportDisplayProgress(storageKey)
    const currentProgress = existingCard?.taskId === task.taskId
      ? normalizePercent(existingCard.progress)
      : 0
    const displayProgress = completed
      ? 100
      : failed
        ? rawTarget
        : hasAuthoritativeProgressPercent({
          progressPercent: task.progressPercent,
          status: task.status,
        })
          ? rawTarget
          : saveDeepReportDisplayProgress(
            storageKey,
            generationDisplayStartPercent(Math.max(currentProgress, storedProgress), target),
            target,
          )

    const deepProgress: DeepReportProgressRespVO | null = kind === 'deep-report' ? {
      progressPercent: task.progressPercent,
      taskId: task.taskId,
      taskType: task.taskType,
      status: task.status,
      stageCode: task.stage,
      stageName: task.stageLabel,
      reportId: task.taskId,
      resultId: task.renderViewId || task.taskId,
      title: task.title,
      statusLabel: task.statusLabel,
      currentTitle: task.stageLabel || task.message,
      createdAt: task.createdAt,
      updatedAt: task.updatedAt,
    } : null
    const skinProgress: SkinDiaryProgressRespVO | null = kind === 'skin-diary' ? {
      progressPercent: task.progressPercent,
      taskId: task.taskId,
      taskType: task.taskType,
      status: task.status,
      stageCode: task.stage,
      stageName: task.stageLabel,
      resultId: task.renderViewId || task.contentId,
      contentId: task.contentId,
      renderViewId: task.renderViewId,
      title: task.title,
      statusLabel: task.statusLabel,
      currentTitle: task.stageLabel || task.message,
      createdAt: task.createdAt,
      updatedAt: task.updatedAt,
    } : null
    const incomingCards = buildGenerationProgressCards(
      deepProgress,
      kind === 'deep-report' ? displayProgress : undefined,
      skinProgress,
      kind === 'skin-diary' ? displayProgress : undefined,
      kind === 'skincare-cabinet' ? task : null,
    )
    const incomingCard = incomingCards.find((item) => item.kind === kind)
    const cards = this._visibleProgressCards([
      ...(this.data.generationProgressCards || []).filter((item) => item.kind !== kind),
      ...(incomingCard ? [incomingCard] : []),
    ])

    const displayTargets = { ...this._generationProgressDisplayTargets }
    if (
      !completed &&
      !failed &&
      storageKey &&
      incomingCard &&
      !hasAuthoritativeProgressPercent({
        progressPercent: task.progressPercent,
        status: task.status,
      })
    ) {
      displayTargets[kind] = { storageKey, target }
    } else {
      delete displayTargets[kind]
    }
    this._generationProgressDisplayTargets = displayTargets
    this._applyProgressUi(
      cards,
      undefined,
      this._msgListHeightsDataForInputStrip(
        this.data.pendingImages.length > 0,
        cards.length > 0,
        this.data.fromHub ? this._hubProcessCardCount(cards) : 0,
      ),
      () => {
        this._scheduleMessageListViewportSync(0)
      },
    )
    this.scheduleCabinetCompletedProgressDismiss()
    if (Object.keys(displayTargets).length) this.startGenerationProgressAnimation()
    else this.stopGenerationProgressAnimation()
  },

  async refreshGenerationProgressCards() {
    void this.refreshPreparation()
    if (this.data.type !== 'genie' || this.data.genieChatNeedLogin || !getAccessToken()) return
    if (this.data.genieSending || this._activeSseTask || this._activeAiStream || this._historyLoadInFlight) {
      this._requestGenerationProgressSync()
      return
    }
    const accountId = getStoredUserId()
    const seq = ++this._generationProgressRequestSeq
    try {
      const currentCards = this.data.generationProgressCards || []
      const originalTaskIds = this._collectGenerationTaskIds()
      this._generationRestoreTaskIds = originalTaskIds
      const currentDeepCard = currentCards.find((item) => item.kind === 'deep-report')
      const [deepResult, skinResult, cabinetResult, cabinetAgentResult] = await Promise.all([
        DeepReportApi.getProgress({ showLoading: false, showError: false })
          .then((res) => ({ ok: true as const, res }))
          .catch((err) => ({ ok: false as const, err })),
        SkinDiaryApi.getProgress({ showLoading: false, showError: false })
          .then((res) => ({ ok: true as const, res }))
          .catch((err) => ({ ok: false as const, err })),
        TaskApi.getLatestForType('skincare_cabinet')
          .then((res) => ({ ok: true as const, res }))
          .catch((err) => ({ ok: false as const, err })),
        TaskApi.getLatestForType('cabinet_product_research')
          .then((res) => ({ ok: true as const, res }))
          .catch((err) => ({ ok: false as const, err })),
      ])
      if (seq !== this._generationProgressRequestSeq || accountId !== getStoredUserId()) return
      if (this.data.type !== 'genie' || this.data.genieChatNeedLogin || !getAccessToken()) return
      if (!deepResult.ok) {
        console.warn('[chat-detail][generation-progress] refresh deep report failed', deepResult.err)
      }
      if (!skinResult.ok) {
        console.warn('[chat-detail][generation-progress] refresh skin diary failed', skinResult.err)
      }
      if (!cabinetResult.ok) {
        console.warn('[chat-detail][generation-progress] refresh skincare cabinet failed', cabinetResult.err)
      }
      if (!cabinetAgentResult.ok) {
        console.warn('[chat-detail][generation-progress] refresh agent cabinet research failed', cabinetAgentResult.err)
      }
      const deepProgress = deepResult.ok && deepResult.res.code === 0 ? deepResult.res.data : null
      const skinProgress = skinResult.ok && skinResult.res.code === 0 ? skinResult.res.data : null
      const cabinetCandidates = [
        cabinetResult.ok && cabinetResult.res.code === 0 ? cabinetResult.res.data : null,
        cabinetAgentResult.ok && cabinetAgentResult.res.code === 0 ? cabinetAgentResult.res.data : null,
      ].filter((task): task is NonNullable<typeof task> => Boolean(task))
      const chatTaskIds = new Set(this._hubWorkingMessages().flatMap((message) => [
        message.hubResultCard?.taskId || '',
        message.hubFunctionCard ? hubProcessTaskId(message.hubFunctionCard) : '',
      ]).filter(Boolean))
      const cabinetTask = cabinetCandidates.find((task) => originalTaskIds.has(task.taskId) || chatTaskIds.has(task.taskId))
        || cabinetCandidates.sort((left, right) => (
          Date.parse(right.updatedAt || right.createdAt || '') || 0
        ) - (Date.parse(left.updatedAt || left.createdAt || '') || 0))[0] || null
      await this._restoreGenerationTaskCards(originalTaskIds,
        [deepProgress, skinProgress, ...cabinetCandidates].filter((task): task is NonNullable<typeof task> => Boolean(task)))
      if (seq !== this._generationProgressRequestSeq || accountId !== getStoredUserId()) return
      let skinLatest: SkinDiaryRespVO | null = null
      let skinLatestFailed = false
      const skinStillRunning = Boolean(
        skinProgress &&
        !isGenerationProgressCompleted(skinProgress.status) &&
        !isGenerationProgressFailed(skinProgress.status),
      )
      if (!skinProgress || skinStillRunning) {
        try {
          const skinLatestResp = await SkinDiaryApi.getLatest({ showLoading: false, showError: false })
          if (seq !== this._generationProgressRequestSeq || accountId !== getStoredUserId()) return
          if (this.data.type !== 'genie' || this.data.genieChatNeedLogin || !getAccessToken()) return
          skinLatest = skinLatestResp.code === 0 ? skinLatestResp.data : null
        } catch (err) {
          skinLatestFailed = true
          console.warn('[chat-detail][generation-progress] refresh skin diary latest failed', err)
        }
      }
      if (seq !== this._generationProgressRequestSeq || accountId !== getStoredUserId()) return
      const completedFromLatest = buildCompletedSkinProgressFromLatest(skinLatest)
      const latestBeatTask = (() => {
        if (!completedFromLatest || !skinLatest?.analyzedAt || !skinProgress) return false
        const latestTime = Date.parse(skinLatest.analyzedAt)
        const taskTime = Date.parse(skinProgress.createdAt || skinProgress.updatedAt || '')
        return Number.isFinite(latestTime) && (!Number.isFinite(taskTime) || latestTime >= taskTime)
      })()
      const effectiveSkinProgress = (skinStillRunning && latestBeatTask && completedFromLatest)
        ? { ...completedFromLatest, taskId: skinProgress?.taskId }
        : (skinProgress || completedFromLatest)
      const rawDeepPercent = normalizePercent(
        generationTargetPercentForProgress('deep-report', deepProgress),
      )
      const rawSkinPercent = normalizePercent(
        generationTargetPercentForProgress('skin-diary', effectiveSkinProgress),
      )
      const currentSkinCard = currentCards
        .find((item) => item.kind === 'skin-diary')
      const deepDone = isGenerationProgressCompleted(deepProgress?.status)
      const deepFailed = isGenerationProgressFailed(deepProgress?.status)
      const deepTerminal = deepDone || deepFailed
      const deepStorageKey = deepProgress
        ? getGenerationProgressDisplayStorageKey('deep-report', {
          taskId: deepProgress.taskId,
          reportId: deepProgress.reportId,
          resultId: deepProgress.resultId,
          stageCode: GENERATION_PROGRESS_DISPLAY_STAGE_CODE,
          surface: GENERATION_PROGRESS_DISPLAY_SURFACE,
        })
        : ''
      const deepTargetProgress = deepDone ? 100 : generationDisplayTargetPercent(rawDeepPercent)
      const storedDeepProgress = readDeepReportDisplayProgress(deepStorageKey)
      const currentDeepProgress = this._generationProgressDisplayTargets['deep-report']?.storageKey === deepStorageKey
        ? normalizePercent(currentDeepCard?.progress)
        : 0
      const deepDisplayPercent = deepProgress
        ? generationDisplayStartPercent(Math.max(currentDeepProgress, storedDeepProgress), deepTargetProgress)
        : undefined
      const effectiveDeepDisplayPercent = deepProgress
        ? deepDone
          ? 100
          : hasAuthoritativeProgressPercent(deepProgress) ? rawDeepPercent
          : deepFailed
            ? rawDeepPercent
            : deepStorageKey
              ? saveDeepReportDisplayProgress(
                deepStorageKey,
                deepDisplayPercent || GENERATION_DISPLAY_INITIAL_PROGRESS,
                deepTargetProgress,
              )
              : rawDeepPercent
        : undefined
      const skinCompleted = isGenerationProgressCompleted(effectiveSkinProgress?.status)
      const skinFailed = isGenerationProgressFailed(effectiveSkinProgress?.status)
      const skinStorageKey = effectiveSkinProgress && !skinCompleted && !skinFailed
        ? getGenerationProgressDisplayStorageKey('skin-diary', {
          taskId: effectiveSkinProgress.taskId,
          resultId: effectiveSkinProgress.resultId,
          stageCode: GENERATION_PROGRESS_DISPLAY_STAGE_CODE,
          surface: GENERATION_PROGRESS_DISPLAY_SURFACE,
        })
        : ''
      const skinTargetProgress = generationAnimationCeiling(
        'skin-diary',
        effectiveSkinProgress?.stageCode,
        effectiveSkinProgress?.status,
        rawSkinPercent,
        skinCompleted,
      )
      const storedSkinProgress = readDeepReportDisplayProgress(skinStorageKey)
      const currentSkinProgress = this._generationProgressDisplayTargets['skin-diary']?.storageKey === skinStorageKey
        ? normalizePercent(currentSkinCard?.progress)
        : 0
      const skinDisplayPercent = effectiveSkinProgress
        ? skinCompleted
          ? 100
          : hasAuthoritativeProgressPercent(effectiveSkinProgress) ? rawSkinPercent
          : skinFailed
            ? rawSkinPercent
            : saveDeepReportDisplayProgress(
              skinStorageKey,
              generationDisplayStartPercent(Math.max(currentSkinProgress, storedSkinProgress), skinTargetProgress),
              skinTargetProgress,
            )
        : undefined
      const cards = this._visibleProgressCards(buildGenerationProgressCards(
        deepProgress || null,
        effectiveDeepDisplayPercent,
        effectiveSkinProgress || null,
        skinDisplayPercent,
        cabinetTask,
      ))
      if ((!skinResult.ok || skinLatestFailed) && !cards.some((item) => item.kind === 'skin-diary')) {
        const existingSkinCard = (this.data.generationProgressCards || [])
          .find((item) => item.kind === 'skin-diary')
        if (
          existingSkinCard &&
          !hasViewedCompletedProgress(completedGenerationProgressViewKeys(existingSkinCard))
        ) {
          cards.push(existingSkinCard)
        }
      }
      const displayTargets: Record<string, GenerationProgressDisplayTarget> = {}
      if (deepProgress && !deepTerminal && deepStorageKey && !hasAuthoritativeProgressPercent(deepProgress)) {
        displayTargets['deep-report'] = {
          storageKey: deepStorageKey,
          target: deepTargetProgress,
        }
      }
      if (effectiveSkinProgress && !skinCompleted && !skinFailed && skinStorageKey && !hasAuthoritativeProgressPercent(effectiveSkinProgress)) {
        displayTargets['skin-diary'] = {
          storageKey: skinStorageKey,
          target: skinTargetProgress,
        }
      }
      this._generationProgressDisplayTargets = displayTargets
      this._applyProgressUi(
        cards,
        undefined,
        this._msgListHeightsDataForInputStrip(
          this.data.pendingImages.length > 0,
          cards.length > 0,
          this.data.fromHub ? this._hubProcessCardCount(cards) : 0,
        ),
        () => {
          this._scheduleMessageListViewportSync(0)
        },
      )
      this.scheduleCabinetCompletedProgressDismiss()
      if (Object.keys(displayTargets).length) {
        this.startGenerationProgressAnimation()
      } else {
        this.stopGenerationProgressAnimation()
      }
    } catch (err) {
      console.warn('[chat-detail][generation-progress] refresh failed', err)
    }
  },

  onUnload() {
    this._isUnloading = true
    if (this._hardwareAppHideHandler) {
      wx.offAppHide(this._hardwareAppHideHandler)
      this._hardwareAppHideHandler = null
    }
    if (this._hubTabBarMeasureTimer) {
      clearTimeout(this._hubTabBarMeasureTimer)
      this._hubTabBarMeasureTimer = 0
    }
    if (this._messageListMeasureTimer) {
      clearTimeout(this._messageListMeasureTimer)
      this._messageListMeasureTimer = 0
    }
    this._hardwareRefreshGuard.invalidate()
    this.stopGenerationProgressSubscription()
    wx.hideToast()
    try {
      if (this._voiceRecordStarted && this._recorderManager) {
        this._recorderManager.stop()
      }
    } catch {
      /* ignore */
    }
    this._voiceRecordStarted = false
    this._voiceFingerDown = false
    this._voiceStartPending = false
    if (this._keyboardHeightHandler) {
      wx.offKeyboardHeightChange(this._keyboardHeightHandler)
      this._keyboardHeightHandler = null
    }
    this._resetComposerKeyboardInset()
    this._teardownRealtimeListeners()
  },

  _onRecorderManagerStop(res: { tempFilePath: string; duration: number; fileSize?: number }) {
    wx.hideToast()
    this.setData({ voiceRecording: false })
    this._voiceRecordStarted = false
    const durationMs = typeof res.duration === 'number' ? res.duration : 0
    if (durationMs < VOICE_MIN_DURATION_MS) {
      wx.showToast({ title: '说话时间太短', icon: 'none' })
      return
    }
    const path = res.tempFilePath
    if (!path) return
    if (this.data.type === 'genie' && !this.data.genieChatNeedLogin) {
      this.handleVoiceRecord(path, durationMs)
    }
  },

  /**
   * TODO：将本地录音交给后端 STT 或直接随会话发送。
   * - 上传：`ChatApi.uploadVoice({ filePath, duration: 秒, sessionId })` → `POST /chat/voice/upload`
   * - 发消息：`ChatApi.sendMessageStream({ sessionId, messageType: 'voice', voiceUrl, voiceDuration, content? })`
   * - 若接口返回 `voiceText`，可像文本一样展示或再发给 Agent
   */
  handleVoiceRecord(_tempFilePath: string, _durationMs: number) {
    // 对接后端前无 UI；需要联调时删除下方 void 并接入上传 / SSE
    void _tempFilePath
    void _durationMs
  },

  onVoiceTouchStart() {
    if (
      this.data.type !== 'genie' ||
      this.data.genieChatNeedLogin ||
      this.data.genieSending ||
      this.data.showAttach
    ) {
      return
    }
    this._voiceFingerDown = true
    this._voiceStartPending = true
    void this._tryStartVoiceRecord()
  },

  async _tryStartVoiceRecord() {
    if (
      this.data.type !== 'genie' ||
      this.data.genieChatNeedLogin ||
      this.data.genieSending
    ) {
      this._voiceStartPending = false
      return
    }
    const ok = await ensureRecordPermission()
    if (!this._voiceFingerDown || !this._voiceStartPending) return
    if (!ok) {
      this._voiceStartPending = false
      return
    }
    const rm = this._recorderManager
    if (!rm) return
    try {
      /**
       * 真机上 `mp3` + 自定义 sampleRate/encodeBitRate 常触发 onError；
       * `aac` + 仅 duration 兼容性最好（与微信文档推荐一致）。
       */
      rm.start({
        duration: 60000,
        format: 'aac',
      })
    } catch (e) {
      console.error('[chat-detail] recorder.start', e)
      this._voiceStartPending = false
      wx.showToast({ title: '无法启动录音', icon: 'none' })
      return
    }
    // 须等 onStart 再置 _voiceRecordStarted / 展示「正在录音」，避免未就绪就 stop 导致失败
  },

  onVoiceTouchEnd() {
    this._voiceFingerDown = false
    if (!this._voiceRecordStarted) {
      this._voiceStartPending = false
      return
    }
    wx.hideToast()
    this.setData({ voiceRecording: false })
    try {
      this._recorderManager?.stop()
    } catch {
      /* ignore */
    }
  },

  onVoiceTouchCancel() {
    this.onVoiceTouchEnd()
  },

  /**
   * GET /chat/history —— 需登录；sessionId 来自缓存或会话列表。
   * 若此前仅在 chat 首页而未写入 sessionId，会先 listSessions 再拉历史。
   */
  async loadChatHistoryForGenie() {
    this._syncChatAccount()
    console.log('开始拉取历史记录')
    const loadStartedAt = Date.now()
    const loadAccountId = String(getStoredUserId() || '')
    const accountVersion = this._chatAccountVersion
    const loadPromise = (async () => {
      try {
        // 1) 先渲染本地缓存（若有）：首屏秒开，随后后台并行刷新
        const cached = readGenieMessagesCache()
        if (cached?.messages?.length) {
          // 旧缓存里可能已经保存了由 Date.now() 兜底生成的时间分隔；
          // 先去掉分隔并按修正后的消息时间重建，避免首屏继续显示错误的当前时间。
          const cachedBaseMessages = cached.messages.filter((item) => (
            item.role !== 'time' &&
            // Old versions cached lifecycle rows as a single space.  Never
            // flash that stale blank bubble before the server refresh arrives.
            (item.role !== 'ai' || Boolean(String(item.content || '').trim()))
          ))
          const cachedMessages = this.data.fromHub
            ? this._withHubResultMessages(cachedBaseMessages)
            : withTimeDividers(sortConversationByTime(cachedBaseMessages))
          if (this.data.fromHub) {
            this._presentHubEntryMessages(cachedMessages, { historyLoading: false })
            void this.refreshPreparation()
          } else {
            this.setData({
              messages: cachedMessages,
              historyLoading: false,
              scrollToId: `msg-${cachedMessages.length - 1}`,
            }, () => {
              this._scheduleMessageListViewportSync(0)
            })
          }
        } else {
          this.setData({ historyLoading: true })
        }

        let sessionId = ''
        try {
          const s = wx.getStorageSync(accountStorageKey(MOJING_CHAT_SESSION_STORAGE_KEY))
          if (typeof s === 'string' && s) sessionId = s
        } catch {
          /* ignore */
        }

        if (!sessionId) {
          const listRes = await ChatApi.listSessions(
            { pageNo: 1, pageSize: 10, type: 0 },
            { showLoading: false, showError: false, auth: true },
          )
          if (loadAccountId !== String(getStoredUserId() || '') || accountVersion !== this._chatAccountVersion) return
          if (listRes.code === 0 && listRes.data?.list?.length) {
            const first = listRes.data.list.find((x) => x.sessionId)
            sessionId = first?.sessionId || ''
            if (sessionId) {
              try {
                wx.setStorageSync(accountStorageKey(MOJING_CHAT_SESSION_STORAGE_KEY), sessionId)
              } catch {
                /* ignore */
              }
            }
          }
        }

        if (!sessionId) {
          console.warn('[chat-detail] 无可用 sessionId，展示空会话')
          this.setData({ historyLoading: false }, () => {
            this._scheduleMessageListViewportSync(0)
          })
          this._tryConsumeSkincareRecognizePendingImage()
          return
        }

        this._historySessionId = sessionId

        // 2) 小程序端聊天历史；中枢进页不灌入镜端逐字稿
        const [histRes, hwRes] = await Promise.all([
          ChatApi.getHistory(
            { sessionId, pageNo: 1, pageSize: 40 },
            { showLoading: false, showError: false, auth: true },
          ),
          this._fetchHardwareDialogueHistory(),
        ])

        if (this._isUnloading || loadAccountId !== String(getStoredUserId() || '') || accountVersion !== this._chatAccountVersion) return

        // 若在本次拉取后开始了 App/Hardware 流式，旧历史不得覆盖实时气泡。
        if (
          this._genieLastSendAt > loadStartedAt ||
          this._hardwareLastChunkAt > loadStartedAt ||
          this._hardwareAwaitingPersistence
        ) {
          console.warn(
            '[chat-detail] 跳过本次 getHistory 的 setData（避免覆盖流式结果）；落库通知后会再拉一次',
          )
          this.setData({ historyLoading: false }, () => {
            this._scheduleMessageListViewportSync(0)
          })
          return
        }

        const list = histRes.code === 0 ? histRes.data?.list : undefined
        const total = histRes.data?.total ?? 0
        const appMessages: ChatMessage[] = []
        if (list?.length) {
          // 后端按 sendTime 倒序分页，前端按聊天时间正序展示（上旧下新）
          const chronological = [...list].reverse()
          appMessages.push(
            ...applyFirstAiWelcomeNickname(mapHistoryVosToMessages(chronological)),
          )
        }
        const newest = list?.[0]
        if (newest?.messageId) {
          setGenieLastReadMessageId(newest.messageId)
        }

        // 硬件历史请求失败时保留已渲染的本地缓存，不把「失败」当成「空历史」。
        if (!hwRes.ok && cached?.messages?.length) {
          this.setData({ historyLoading: false }, () => {
            this._scheduleMessageListViewportSync(0)
          })
          return
        }

        if (hwRes.ok) this._adoptHardwareSegments(hwRes)
        const hardwareMessages =
          hwRes.ok && hwRes.sessionFound ? hwRes.messages : []
        if (hwRes.ok && hwRes.sessionFound && hwRes.sessionId) this._hardwareSessionId = hwRes.sessionId
        const hwMsgKeys = new Set<string>()
        for (const m of hardwareMessages) {
          if (m.msgKey) hwMsgKeys.add(m.msgKey)
        }
        if (!this._hardwarePendingTurn) this._hardwareMsgKeys = hwMsgKeys
        this._hubHistoryTotal = total
        this._hubAppHistoryOldestMs = Math.min(...appMessages.map((item) => item.sentAtMs || Infinity))
        const merged = sortConversationByTime([...appMessages, ...hardwareMessages])
        this._generationRestoreTaskIds = this._collectGenerationTaskIds(merged)
        const messages = this.data.fromHub
          ? this._withHubResultMessages(merged)
          : withTimeDividers(
            enrichAiBubbleFlags(merged, { genieSending: false }),
          )

        writeGenieMessagesCache(messages)
        if (this.data.fromHub) {
          this._presentHubEntryMessages(messages, {
            historyLoading: false,
            historyPageNo: 1,
            hasMoreHistory: 1 * 40 < total,
            scrollToId: messages.length ? 'msg-list-tail-anchor' : '',
          })
          this._injectHubHardwareHandoffMessage(this.data.hubHardwareHandoff)
          void this.refreshPreparation()
        } else {
          this.setData({
            messages: withTimeDividers(this._composeHardwareMessages(stripTimeMessages(messages))),
            historyLoading: false,
            historyPageNo: 1,
            hasMoreHistory: 1 * 40 < total,
            scrollToId: messages.length ? `msg-${messages.length - 1}` : '',
          }, () => {
            this._scheduleMessageListViewportSync(0)
          })
        }
        this._allowHistoryPullMore = false
        setTimeout(() => {
          this._allowHistoryPullMore = true
        }, 600)
        this._tryConsumeSkincareRecognizePendingImage()
      } catch (e) {
        if (loadAccountId !== String(getStoredUserId() || '') || accountVersion !== this._chatAccountVersion) return
        console.error('[chat-detail] loadChatHistoryForGenie 异常', e)
        this.setData({ historyLoading: false }, () => {
          this._scheduleMessageListViewportSync(0)
        })
        if (this.data.fromHub && isLikelyNetworkFailure(e)) toastNetworkUnavailable()
        this._tryConsumeSkincareRecognizePendingImage()
      }
    })()
    this._historyLoadInFlight = loadPromise
    try {
      await loadPromise
    } finally {
      if (this._historyLoadInFlight === loadPromise) {
        this._historyLoadInFlight = null
        // 首次加载期间到达的实时消息（闸门处于 blocked）：加载完成后补一次增量同步
        this._flushRealtimeMessageSync()
        this._flushGenerationProgressSync()
        // 加载期间硬件流式结束被跳过的刷新：补刷一次，拉取最新硬件消息
        if (this._hardwareRefreshQueued) {
          this._hardwareRefreshQueued = false
          void this.refreshHardwareMessagesInGenie(true)
        }
      }
    }
  },

  onHubHistoryTouchStart() {
    this._hubHistoryTouching = true
    if (!this._composerFocused && this.data.keyboardBottom <= 0) return
    wx.hideKeyboard({ fail() {} })
    this._resetComposerKeyboardInset()
  },
  onHubHistoryTouchEnd() { this._hubHistoryTouching = false },

  onHubMsgScroll(e: { detail?: { scrollTop?: number } }) {
    if (!this.data.fromHub || this.data.type !== 'genie') return
    if (Date.now() < this._hubHistoryRevealBlockedUntil) return
    const top = e.detail ? Number(e.detail.scrollTop || 0) : 0
    if (top > 48 && this._hubHistoryTouching) {
      this._hubHasLeftListTop = true
      this._hubHistoryGestureReady = true
    }
  },

  async onHubHistoryRefresh() {
    if (!this.data.fromHub || this.data.type !== 'genie') {
      this.setData({ hubHistoryRefreshing: false })
      return
    }
    this._hubHasLeftListTop = true
    this._hubHistoryGestureReady = true
    this.setData({ hubHistoryRefreshing: true })
    try {
      await this.onScrollToUpper()
    } finally {
      this.setData({ hubHistoryRefreshing: false })
    }
  },

  async _fetchHubHistoryPage(mirror = false): Promise<boolean> {
    const requestId = this._hubHistoryRequestId
    const accountId = getStoredUserId()
    const source = mirror ? this._hubMirrorHistory : null
    const sessionId = source?.sessionId || this._historySessionId
    if (!sessionId) throw new Error('HISTORY_SESSION_MISSING')
    const page = (source?.page ?? this.data.historyPageNo) + 1
    const res = await ChatApi.getHistory({ sessionId, pageNo: page, pageSize: 40 },
      { showLoading: false, showError: false, auth: true })
    if (res.code !== 0) throw new Error('HISTORY_UNAVAILABLE')
    if (accountId !== getStoredUserId()) {
      ++this._hubHistoryRequestId
      return false
    }
    if (this._isUnloading || requestId !== this._hubHistoryRequestId) return false
    const list = res.data?.list || []
    const raw = mapHistoryVosToMessages([...list].reverse())
    const total = res.data?.total || 0
    if (source) {
      raw.forEach((item) => { if (item.msgKey) this._hardwareMsgKeys.add(item.msgKey) })
      source.page = page
      source.more = list.length > 0 && page * 40 < total
      source.oldest = Math.min(source.oldest, ...raw.map((item) => item.sentAtMs || Infinity))
    } else {
      this._hubAppHistoryOldestMs = Math.min(this._hubAppHistoryOldestMs, ...raw.map((item) => item.sentAtMs || Infinity))
      this._hubHistoryTotal = list.length ? total : 0
      this.setData({ historyPageNo: page })
    }
    const existing = new Set(this._hubWorkingMessages().map((item) => item.msgKey))
    this._hubFullTimeline = stripTimeMessages(this._withHubResultMessages(sortConversationByTime([
      ...raw.filter((item) => !existing.has(item.msgKey)), ...this._hubWorkingMessages(),
    ])))
    return list.length > 0
  },

  async _revealHubHistoryDay(target = '', requestedDay = 0) {
    if (this._loadingMoreLock || this.data.historyLoading) return
    this._loadingMoreLock = true
    // 普通上拉保留原有消息位置；指定摘要时定位对应的消息。
    const previousKeys = stripTimeMessages(this.data.messages as ChatMessage[])
      .map((item) => item.msgKey).filter(Boolean)
    const requestId = ++this._hubHistoryRequestId
    this.setData({ loadingMoreHistory: true })
    try {
      const hasAppMore = () => this.data.historyPageNo * 40 < this._hubHistoryTotal
      let day = requestedDay
      const before = this._hubViewingHistory ? this._hubHistoryStartMs : Infinity
      while (!this._isUnloading && requestId === this._hubHistoryRequestId) {
        const full = this._hubWorkingMessages()
        const found = target ? full.find((item) => item.msgKey === target) : null
        day = requestedDay || (target ? historyDayStart(found?.sentAtMs)
          : previousHistoryDay([...full, ...this._hardwareHistoryDayMessages()], before))
        const oldest = this._hubAppHistoryOldestMs
        if (hasAppMore() && (!day || oldest >= day)) {
          await this._fetchHubHistoryPage()
          continue
        }
        const hardwareOldest = Math.min(...this._hardwareSegments
          .map((segment) => Date.parse(segment.startedAt)).filter((ms) => Number.isFinite(ms) && ms > 0))
        if (this._hardwareSegmentsMore && (!day || hardwareOldest >= day)) {
          if (!await this._fetchHardwareSegmentsPage()) return
          continue
        }
        const mirror = this._hubMirrorHistory
        if (mirror?.more && (!day || mirror.oldest >= day)) {
          await this._fetchHubHistoryPage(true)
          continue
        }
        break
      }
      if (this._isUnloading || requestId !== this._hubHistoryRequestId) return
      if (!day) {
        if (target) wx.showToast({ title: '未找到对应历史对话', icon: 'none' })
        return
      }
      this._hubViewingHistory = true
      this._hubHistoryStartMs = day
      this._hubHistoryEndMs = Infinity
      this._publishHubMessages(this._hubWorkingMessages(), { scrollToId: '' }, () => {
        const visible = this.data.messages as ChatMessage[]
        let scrollIndex = -1
        if (target) {
          scrollIndex = Math.max(0, visible.findIndex((item) => item.msgKey === target))
        } else if (requestedDay) {
          const hardwareKey = visible.find((item) => this._hardwareMsgKeys.has(item.msgKey || ''))?.msgKey
          scrollIndex = Math.max(0, visible.findIndex((item) => item.msgKey === hardwareKey))
        } else {
          for (const key of previousKeys) {
            scrollIndex = visible.findIndex((item) => item.msgKey === key)
            if (scrollIndex >= 0) break
          }
        }
        if (scrollIndex >= 0) this.setData({ scrollToId: `msg-${scrollIndex}` })
      })
    } catch (error) {
      if (requestId === this._hubHistoryRequestId && !this._isUnloading) {
        wx.showToast({ title: '历史加载失败，请重试', icon: 'none' })
      }
    } finally {
      this._loadingMoreLock = false
      this._hubHistoryRevealBlockedUntil = Date.now() + 800
      this.setData({ loadingMoreHistory: false })
    }
  },

  /** 上滑到顶部时加载更早的历史消息 */
  async onScrollToUpper() {
    if (this.data.type !== 'genie') return
    if (this.data.historyLoading || !this._allowHistoryPullMore) return
    if (this.data.fromHub) {
      if (!this._hubHistoryGestureReady || Date.now() < this._hubHistoryRevealBlockedUntil) return
      this._hubHistoryGestureReady = false
      await this._revealHubHistoryDay()
      return
    }
    if (!this.data.hasMoreHistory) return
    if (this._loadingMoreLock) return
    const sessionId = this._historySessionId
    if (!sessionId) return

    this._loadingMoreLock = true
    const nextPage = this.data.historyPageNo + 1
    this.setData({ loadingMoreHistory: true })

    try {
      const histRes = await ChatApi.getHistory(
        { sessionId, pageNo: nextPage, pageSize: 40 },
        { showLoading: false, showError: false, auth: true },
      )

      if (histRes.code !== 0) {
        this.setData({ loadingMoreHistory: false, hasMoreHistory: true })
        return
      }
      if (!histRes.data?.list?.length) {
        this.setData({ hasMoreHistory: false, loadingMoreHistory: false })
        return
      }

      const list = histRes.data.list
      const total = histRes.data?.total ?? 0
      const chronological = [...list].reverse()
      const rawMessages = applyFirstAiWelcomeNickname(mapHistoryVosToMessages(chronological))
      const currentMessages = this.data.fromHub
        ? this._hubWorkingMessages()
        : (this.data.messages as ChatMessage[])
      const merged = this.data.fromHub
        ? this._withHubResultMessages([
          ...rawMessages,
          ...currentMessages,
        ])
        : [...withTimeDividers(enrichAiBubbleFlags(rawMessages, { genieSending: false })), ...currentMessages]

      const hasMore = nextPage * 40 < total
      this._hubHistoryTotal = total
      if (this.data.fromHub) {
        this._hubViewingHistory = true
        this._setMessages(merged, {
          historyPageNo: nextPage,
          hasMoreHistory: hasMore,
          loadingMoreHistory: false,
          scrollToId: currentMessages.length ? `msg-${rawMessages.length}` : '',
        }, () => {
          this._scheduleMessageListViewportSync(0)
        })
      } else {
        this.setData({
          messages: merged,
          historyPageNo: nextPage,
          hasMoreHistory: hasMore,
          loadingMoreHistory: false,
          scrollToId: currentMessages.length ? `msg-${rawMessages.length}` : '',
        }, () => {
          this._scheduleMessageListViewportSync(0)
        })
      }
    } catch (e) {
      console.error('[chat-detail] onScrollToUpper 异常', e)
      this.setData({ loadingMoreHistory: false, hasMoreHistory: true })
      if (isLikelyNetworkFailure(e)) toastNetworkUnavailable()
    } finally {
      this._loadingMoreLock = false
    }
  },

  /**
   * 护肤柜「拍照识别」redirectTo 前写入的本地图片路径：历史加载结束后自动以图片发给魔镜精灵。
   */
  _tryConsumeSkincareRecognizePendingImage() {
    if (this.data.type !== 'genie' || this.data.genieChatNeedLogin) return
    if (this.data.genieSending) return
    let path = ''
    try {
      const raw = wx.getStorageSync(SKINCARE_RECOGNIZE_PENDING_IMAGE_KEY)
      path = typeof raw === 'string' ? raw : ''
      if (!path) return
      wx.removeStorageSync(SKINCARE_RECOGNIZE_PENDING_IMAGE_KEY)
    } catch {
      return
    }
    void this.applySkinAnalysisFromImage(path, '', undefined)
  },

  /** tab 页会跨登录复用；账号改变时先清空内存，再读取新账号历史。 */
  _syncChatAccount() {
    const accountId = getAccessToken() ? String(getStoredUserId() || '') : ''
    if (accountId === this._chatAccountId) return
    this._chatAccountId = accountId
    ++this._chatAccountVersion
    ++this._hubHistoryRequestId
    this.stopGenerationProgressSubscription()
    this._teardownRealtimeListeners()
    this._activeAiStream?.destroy()
    this._activeAiStream = null
    try { this._activeSseTask?.abort() } catch { /* 请求可能已经结束。 */ }
    this._activeSseTask = null
    this._resetHardwarePeriods()
    this._historyLoadInFlight = null
    this._historySessionId = ''
    this._serverHubCards = []
    this._generationRestoreTaskIds = new Set<string>()
    this._liveDecisionCardTimes = {}
    this._generationProgressDisplayTargets = {}
    this._hubFullTimeline = []
    this._hubDeferredHistory = []
    this._hubWindowStartKey = ''
    this._hubViewingHistory = false
    this._hubHistoryStartMs = 0
    this._hubHistoryEndMs = Infinity
    this._hubHistoryTotal = 0
    this._hubMirrorHistory = null
    this._hubKeepRoundOnReturn = false
    this._hubNeedsRebootstrap = true
    this._hubPreambleDismissed = false
    this._hubDismissedInfoKeys = new Set(readHubDismissedInfoKeys())
    this._hubEntryBoundaryMs = Date.now()
    this._photoCompactOverrides = {}
    this.setData({
      messages: [], generationProgressCards: [], hubFunctionCards: [],
      hubPreamble: null, hubPreviousRound: null, hubHardwareHandoff: null,
      hubReadyResultVisible: false,
      hubViewingHistory: false, historyPageNo: 1, hasMoreHistory: false,
      loadingMoreHistory: false, genieChatNeedLogin: true, historyLoading: false,
      genieSending: false, genieAwaitingFirstVisibleToken: false,
      inputValue: '', inputCanSend: false, pendingImages: [], pendingPhotoPath: '',
    })
  },

  onShow() {
    if (this.data.type === 'genie') this._syncChatAccount()
    const alreadyVisible = this._pageVisible
    this._pageVisible = true
    this._isUnloading = false
    this._generationProgressNavigating = false
    if (this._onShowSetupTimer) {
      clearTimeout(this._onShowSetupTimer)
    }
    this._onShowSetupTimer = setTimeout(() => {
      this._onShowSetupTimer = 0
      if (!this._pageVisible || this._isUnloading) return
      this._runOnShowSetup(alreadyVisible)
    }, 250) as unknown as number
  },

  _runOnShowSetup(alreadyVisible: boolean) {
    if (this.data.type === 'genie') this._syncChatAccount()
    if (!alreadyVisible && this.data.preparation?.count !== 2) this.collapsePreparation()
    void this.refreshPreparation()
    if (asHubTab) {
      syncCustomTabBarForPage(this, 'chat')
      // syncCustomTabBarForPage 内部延迟 120ms；稍后读取最终高度（含安全区）。
      this._scheduleHubTabBarInsetSync(180)
    }
    if (this.data.type === 'genie') {
      const loggedIn = Boolean(getAccessToken())
      if (!loggedIn) {
        this._resetHardwarePeriods()
        this.stopGenerationProgressSubscription()
        this._hubFullTimeline = []
        this._hubWindowStartKey = ''
        this._applyProgressUi([], [], {
          genieChatNeedLogin: true,
          historyLoading: false,
          genieSending: false,
          genieAwaitingFirstVisibleToken: false,
          inputValue: '',
          inputCanSend: false,
          showAttach: false,
          pendingPhotoPath: '',
          pendingImages: [],
          ...this._msgListHeightsDataForInputStrip(false, false),
        })
        this._setMessages([])
      } else {
        const wasNeedLogin = this.data.genieChatNeedLogin
        const hasGenerationProgress = (this.data.generationProgressCards || []).length > 0
        this.setData({
          genieChatNeedLogin: false,
          ...this._msgListHeightsDataForInputStrip(this.data.pendingImages.length > 0, hasGenerationProgress),
        })
        this.startGenerationProgressSubscription()
        let preserveScrollOnHistoryRefresh = Boolean(this.data.fromHub && this._hubKeepRoundOnReturn)
        if (this.data.fromHub) {
          const returned = consumeHubTempReturn()
          if (returned) {
            preserveScrollOnHistoryRefresh = true
            void this.refreshGenerationProgressCards()
          }
          // 首次进入仍走进页引导。从其他页面回来时页面实例还在，
          // 不再清空历史窗口，也不再生成一张新的前置信息卡。
          if (
            !this._hubKeepRoundOnReturn
            && !alreadyVisible
            && !this.data.genieSending
            && !this._activeSseTask
            && !this._activeAiStream
          ) {
            this._hubViewingHistory = false
            this._hubHistoryStartMs = 0
            this._hubHistoryEndMs = Infinity
            void this.refreshHubBootstrap()
          }
          this._hubKeepRoundOnReturn = true
        }
        if (this.data.fromHub && (wasNeedLogin || this._hubNeedsRebootstrap)) {
          if (!this.data.genieSending && !this._activeSseTask && !this._activeAiStream) {
            this._hubViewingHistory = false
            this._hubHistoryStartMs = 0
            this._hubHistoryEndMs = Infinity
            this._hubEntryBoundaryMs = Date.now()
            this._hubDismissedInfoKeys = new Set(readHubDismissedInfoKeys())
            this._hubPreambleDismissed = false
          }
          this._hubNeedsRebootstrap = false
          void this.refreshHubBootstrap()
        }
        if (wasNeedLogin) {
          this.setData({ historyLoading: true })
          void this.loadChatHistoryForGenie()
        } else if (this.data.messages.length && !this.data.historyLoading) {
          // 从「编辑昵称」等返回时本地 userInfo 已更新，重跑首条 Bot 占位符替换
          const next = applyFirstAiWelcomeNickname(
            this.data.messages.map((m) => ({ ...m })),
          )
          const firstAiIdx = next.findIndex((m) => m.role === 'ai')
          const prevFirstAiIdx = this.data.messages.findIndex((m) => m.role === 'ai')
          if (
            firstAiIdx >= 0 &&
            prevFirstAiIdx >= 0 &&
            next[firstAiIdx].content !== this.data.messages[prevFirstAiIdx].content
          ) {
            this.setData({ messages: next })
          }
          // 后台切回/从其他页返回时增量刷新新消息（不在 SSE 活跃期）
          if (!alreadyVisible && !this.data.genieSending && !this._activeSseTask && !this._activeAiStream) {
            void this.refreshMessagesIncremental({ preserveScroll: preserveScrollOnHistoryRefresh })
          }
        } else if (!this.data.historyLoading) {
          // 空消息且未在加载中：增量刷新（可能首次进入后有新消息）
          if (!alreadyVisible && !this.data.genieSending && !this._activeSseTask && !this._activeAiStream) {
            void this.refreshMessagesIncremental({ preserveScroll: preserveScrollOnHistoryRefresh })
          }
        }
      }
    }
    const now = Date.now()
    if (now - this._lastDeviceSheetRefreshAt > 10000) {
      this._lastDeviceSheetRefreshAt = now
      void this.refreshDeviceSheetList()
    }

    // 实时监听键盘高度变化，在键盘动画过程中同步上移 input-bar，消除 bindfocus 的弹出延迟。
    // onKeyboardHeightChange 会在整个动画期间持续回调（高度从 0 → 最终值），
    // 使输入框与键盘保持同步；键盘收起时 height=0，自动归位。
    if (this._keyboardHeightHandler) {
      wx.offKeyboardHeightChange(this._keyboardHeightHandler)
      this._keyboardHeightHandler = null
    }
    this._keyboardHeightHandler = (res) => {
      if (!this._pageVisible) return
      const height = res.height || 0
      if (height > 0 && !this._composerFocused) {
        this._resetComposerKeyboardInset()
        return
      }
      this._applyComposerKeyboardHeight(height)
    }
    wx.onKeyboardHeightChange(this._keyboardHeightHandler)
    this._scheduleMessageListViewportSync(0)

    // 连接 WebSocket，监听新消息推送
    console.log('[chat-detail onShow] type=', this.data.type, 'token存在=', !!getAccessToken())
    if (getAccessToken() && this.data.type === 'genie') {
      if (!this._unsubscribeWs) {
        if (!wsManager.isActive()) {
          console.log('[chat-detail onShow] 开始连接 WebSocket')
        }
        this._unsubscribeWs = wsManager.onNewMessage((event) => {
          const scope =
            (event && isRtcHardwareDialogueSessionId(event.sessionId)) ||
            (this._hardwareSessionId &&
            event &&
            String(event.sessionId || '') === String(this._hardwareSessionId))
              ? 'hardware'
              : 'app'
          if (scope === 'hardware' && event?.sessionId) this._hardwareSessionId = String(event.sessionId)
          this._requestRealtimeMessageSync(scope)
        })
        if (!this._unsubscribeChunk) {
          this._unsubscribeChunk = wsManager.onMessageChunk((chunk: MessageChunkEvent) => {
            this._handleHardwareChunk(chunk)
          })
        }
      }
      wsManager.connect()
      this._flushRealtimeMessageSync()
      // 中枢首屏只展示镜端承接摘要，不把整段逐字稿灌进来。
      // 非中枢页，或镜端仍在说话时，才补刷硬件历史。
      void this.refreshHardwareMessagesInGenie(true)
    }
  },

  _ensureMessageSyncGate(): DeferredMessageSync {
    if (!this._messageSyncGate) {
      this._messageSyncGate = createDeferredMessageSync({
        isBlocked: () => Boolean(
          this.data.genieSending ||
          this._activeSseTask ||
          this._activeAiStream ||
          this._historyLoadInFlight,
        ),
        sync: async () => {
          if (this._isUnloading) return
          if (this.data.type === 'genie') {
            // 按事件来源分流：App 消息变化只刷新 App 历史，
            // 硬件消息变化才刷新硬件历史，避免把整段硬件历史塞进 App 对话。
            const doApp = this._syncAppPending
            const doHardware = this._syncHardwarePending
            this._syncAppPending = false
            this._syncHardwarePending = false
            if (doApp) await this.refreshMessagesIncremental()
            if (doHardware) await this.refreshHardwareMessagesInGenie(true)
          }
        },
      })
    }
    return this._messageSyncGate
  },

  _requestRealtimeMessageSync(scope: 'app' | 'hardware' = 'app') {
    if (scope === 'hardware') {
      this._syncHardwarePending = true
      this._hardwareShowLatestOnRefresh = true
    } else {
      this._syncAppPending = true
    }
    void this._ensureMessageSyncGate().request().catch((error: unknown) => {
      console.warn('[chat-detail] deferred message sync failed', error)
    })
  },

  _flushRealtimeMessageSync() {
    if (!this._messageSyncGate) return
    void this._messageSyncGate.flush().catch((error: unknown) => {
      console.warn('[chat-detail] deferred message sync failed', error)
    })
  },

  _markHardwareIngressSettled(ingressId: string) {
    const id = String(ingressId || '').trim()
    if (!id || id === 'live') return
    this._hardwareSettledIngressIds.add(id)
    if (this._hardwareSettledIngressIds.size <= 40) return
    const first = this._hardwareSettledIngressIds.values().next().value
    if (first) this._hardwareSettledIngressIds.delete(first)
  },

  /** 硬件对话流式 chunk → 在魔镜精灵页底部追加/更新 AI 气泡 */
  _handleHardwareChunk(chunk: MessageChunkEvent) {
    if (this._isUnloading || !this._pageVisible || this.data.type !== 'genie') return
    const sessionId = chunk.sessionId
    if (!sessionId) return
    this._hardwareSessionId = sessionId

    const turnId = String(chunk.ingressId || '').trim() || 'live'
    if (turnId !== 'live' && this._hardwareSettledIngressIds.has(turnId)) return
    const seq = Number(chunk.seq) || 0
    if (turnId !== 'live' && seq > 0) {
      const lastSeq = this._hardwareLastSeqByIngress[turnId] || 0
      if (seq <= lastSeq) return
      this._hardwareLastSeqByIngress[turnId] = seq
    }

    this._hardwareCollapseOnConfirm = false
    const incomingIngress = String(chunk.ingressId || '')
    if (
      this._hardwarePendingTurn &&
      incomingIngress &&
      this._hardwarePendingTurn.ingressId &&
      this._hardwarePendingTurn.ingressId !== incomingIngress
    ) {
      this._retainHardwareLiveTurn()
      this._hardwareStreamText = ''
      this._hardwareUserText = ''
      this._streamingHardwareKey = ''
      this._hardwarePendingTurn = null
      this._hardwareLiveTurnId = ''
      this._hardwareLiveMessages = []
      void this.refreshHardwareMessagesInGenie(true)
    }

    const chunkText = String(chunk.text || '')
    // Some final/status notifications carry no text.  They confirm state but
    // are not a reply, so rendering an AI placeholder here leaves a lone star
    // icon in the conversation.
    if (!chunkText.trim() && !this._hardwareStreamText.trim()) {
      if (chunk.final && chunk.persisted !== false) this._requestRealtimeMessageSync('hardware')
      return
    }

    if (!this._hardwarePendingTurn) {
      this._retainHardwareLiveTurn()
      this._hardwareLiveTurnId = ''
    }
    this._beginHardwarePageConversation()
    this._hardwareAwaitingPersistence = true
    this._hardwareLastChunkAt = Date.now()
    this._hardwareStreamText += chunkText
    if (chunk.userText && !this._hardwareUserText) {
      this._hardwareUserText = chunk.userText
    }
    const startingTurn = !this._hardwarePendingTurn
    let pendingTurn = this._hardwarePendingTurn
    if (!pendingTurn) {
      pendingTurn = {
        sessionId,
        messageId: String(chunk.messageId || ''),
        ingressId: incomingIngress,
        userText: String(chunk.userText || ''),
        assistantText: '',
        startedAt: this._hardwareLastChunkAt,
        previousTurnId: this._hardwareSegments.find((item) => item.sessionId === sessionId)?.latestTurnId,
      }
      this._hardwarePendingTurn = pendingTurn
    }
    if (incomingIngress) pendingTurn.ingressId = incomingIngress
    pendingTurn.assistantText = this._hardwareStreamText
    if (chunk.userText) pendingTurn.userText = chunk.userText

    const parts = splitChatHistoryAiToBubbleTexts(this._hardwareStreamText)
    const prefix = `hw-turn-${turnId}`
    const startedAt = pendingTurn.startedAt
    const merged: ChatMessage[] = []
    this._hardwareMsgKeys = new Set<string>()
    if (this._hardwareUserText) {
      const userKey = `${prefix}-user`
      this._hardwareMsgKeys.add(userKey)
      merged.push({
        role: 'user' as const,
        msgType: 'text' as const,
        msgKey: userKey,
        content: this._hardwareUserText,
        sentAtMs: startedAt,
      })
    }
    if (parts.length === 0) {
      const key = `${prefix}-ai`
      this._streamingHardwareKey = key
      this._hardwareMsgKeys.add(key)
      merged.push({
        role: 'ai' as const,
        msgType: 'text' as const,
        msgKey: key,
        content: '',
        sentAtMs: startedAt + 1,
        showThinking: false,
        thinkingOpen: false,
      })
    } else {
      parts.forEach((part, i) => {
        const key = parts.length > 1 ? `${prefix}-ai~${i}` : `${prefix}-ai`
        if (i === parts.length - 1) this._streamingHardwareKey = key
        this._hardwareMsgKeys.add(key)
        merged.push({
          role: 'ai' as const,
          msgType: 'text' as const,
          msgKey: key,
          content: part,
          sentAtMs: startedAt + 1 + i,
          showThinking: false,
          thinkingOpen: false,
        })
      })
    }
    this._hardwareLiveMessages = merged
    this._setMessages(this.data.fromHub ? this._hubWorkingMessages() : this.data.messages as ChatMessage[], {
      scrollToId: this.data.fromHub ? 'msg-list-tail-anchor' : '',
    })
    if (startingTurn) void this.refreshHardwareMessagesInGenie(true)
    if (chunk.final && chunk.persisted !== false) this._requestRealtimeMessageSync('hardware')
    if (chunk.final) {
      this._hardwareStreamText = ''
      this._streamingHardwareKey = ''
      this._hardwareUserText = ''
    }
  },

  /**
   * 硬件历史展示独立于 App 时间轴，退出重进恢复折叠状态。
   * 时段元数据、用户展开的原文和本次停留期间的实时轮次分别维护。
   */
  _resetHardwarePeriods() {
    this._hardwareSegments = []
    this._hardwareSegmentExpanded = new Set<string>()
    this._hardwareSegmentMessages = {}
    this._hardwareSegmentCursors = {}
    this._hardwareSegmentLoading = new Set<string>()
    this._hardwareSegmentsCursor = ''
    this._hardwareSegmentsMore = false
    this._hardwareLiveMessages = []
    this._hardwareLiveTurnId = ''
    this._hardwareRetainedMessages = []
    this._hardwarePageBaseline = null
    this._hardwareLiveSegmentIds = new Set<string>()
    this._hardwareShowLatestOnRefresh = false
    this._hardwareRefreshGuard.invalidate()
    this._hardwarePendingTurn = null
    this._hardwareAwaitingPersistence = false
    this._hardwareStreamText = ''
    this._hardwareUserText = ''
    this._hardwareLastChunkAt = 0
    this._hardwareSettledIngressIds = new Set<string>()
    this._hardwareLastSeqByIngress = {}
    this._hardwareCollapseOnConfirm = false
    this._hardwareAccountId = String(getStoredUserId() || '')
    this._hardwareSessionId = ''
    this._hardwareMsgKeys = new Set<string>()
  },

  _adoptHardwareSegments(res: HardwareHistoryFetchResult, append = false) {
    const incoming = res.segments || []
    const overlaps = incoming.some((item) => this._hardwareSegments.some((old) => old.segmentId === item.segmentId))
    const oldest = incoming[incoming.length - 1]
    const old = append ? this._hardwareSegments : res.hasMore && oldest
      ? this._hardwareSegments.filter((item) => Date.parse(item.startedAt) < Date.parse(oldest.startedAt)
        || (item.startedAt === oldest.startedAt && item.segmentId < oldest.segmentId))
      : []
    const byId = new Map(old.map((segment) => [segment.segmentId, segment]))
    incoming.forEach((segment) => byId.set(segment.segmentId, segment))
    this._hardwareSegments = Array.from(byId.values()).sort((a, b) => Date.parse(b.startedAt) - Date.parse(a.startedAt))
    if (append || !overlaps || !res.hasMore) {
      this._hardwareSegmentsCursor = res.nextCursor || ''
      this._hardwareSegmentsMore = Boolean(res.hasMore)
    } else if (!res.hasMore) {
      this._hardwareSegmentsCursor = ''
      this._hardwareSegmentsMore = false
    }
    this.setData({ hardwareSegmentsMore: this._hardwareSegmentsMore })
  },

  _beginHardwarePageConversation() {
    if (!this._hardwarePageBaseline) {
      this._hardwarePageBaseline = new Map(this._hardwareSegments.map((segment) => [segment.segmentId, { ...segment }]))
    }
  },

  _retainHardwareLiveTurn() {
    const byKey = new Map(this._hardwareRetainedMessages.map((message) => [message.msgKey, message]))
    this._hardwareLiveMessages.forEach((message) => byKey.set(message.msgKey, message))
    this._hardwareRetainedMessages = Array.from(byKey.values())
    this._hardwareLiveMessages = []
  },

  _hardwareHistoryView(segment: HardwareDialogueSegment) {
    if (this._hardwareLiveSegmentIds.has(segment.segmentId)) {
      const baseline = this._hardwarePageBaseline?.get(segment.segmentId)
      return baseline ? hardwareSegmentHistoryView(baseline)
        : { ...hardwareSegmentHistoryView(segment), messageCount: 0, roundCount: 0 }
    }
    return hardwareSegmentHistoryView(segment, this._hardwareLiveTurnId)
  },

  _hardwareHistoryDayMessages(): Array<{ sentAtMs: number }> {
    return this._hardwareSegments
      .map((segment) => this._hardwareHistoryView(segment))
      .filter((view) => view.messageCount > 0)
      .map((view) => ({ sentAtMs: Date.parse(view.startedAt) || 0 }))
  },

  _composeHardwareMessages(appMessages: ChatMessage[]): ChatMessage[] {
    const rows = stripTimeMessages(appMessages).filter((item) => !isHardwarePresentationMessage(item))
    const historyStartMs = this.data.fromHub
      ? this._hubViewingHistory ? this._hubHistoryStartMs : Infinity
      : 0
    for (const segment of this._hardwareSegments) {
      const view = this._hardwareHistoryView(segment)
      if (!view.messageCount || (Date.parse(view.startedAt) || 0) < historyStartMs) continue
      const expanded = this._hardwareSegmentExpanded.has(segment.segmentId)
      let preview = String(view.preview || '').trim()
      if (preview.startsWith(FIRST_TOKEN_CONTEXT_PREFIX)) preview = preview.slice(FIRST_TOKEN_CONTEXT_PREFIX.length).trimStart()
      const parts = splitChatHistoryAiToBubbleTexts(preview)
      preview = String(parts[parts.length - 1] || preview).trim()
      rows.push({
        role: 'hub_turn', msgKey: `${HARDWARE_SEGMENT_KEY_PREFIX}${segment.segmentId}`,
        sentAtMs: Date.parse(view.startedAt) || 0, content: preview,
        hardwareSegment: {
          segmentId: segment.segmentId, title: '硬件对话', preview: preview.slice(0, 120),
          timeLabel: formatHardwareSegmentTime(view.startedAt, view.endedAt, true),
          roundLabel: view.roundCount ? `${view.roundCount}轮对话` : '对话记录',
          expanded, loading: this._hardwareSegmentLoading.has(segment.segmentId),
          more: Boolean(this._hardwareSegmentCursors[segment.segmentId]),
        },
      })
      if (expanded) {
        const history = (this._hardwareSegmentMessages[segment.segmentId] || [])
          .filter((message) => !this._hardwareLiveTurnId || message.turnId !== this._hardwareLiveTurnId)
          .filter((message) => !this._hardwareLiveSegmentIds.has(segment.segmentId)
            || parseSendTimeMs(message.sendTime) <= Date.parse(view.endedAt))
        rows.push(...mapHistoryVosToMessages(history))
      }
    }
    rows.push(...this._hardwareRetainedMessages, ...this._hardwareLiveMessages)
    return sortConversationByTime(rows)
  },

  async onHardwareSegmentToggle(e: { currentTarget: { dataset: { segmentId: string } } }) {
    const id = String(e.currentTarget.dataset.segmentId || '')
    if (!id) return
    if (this._hardwareSegmentExpanded.has(id)) {
      this._hardwareSegmentExpanded.delete(id)
      this._setMessages(this.data.fromHub ? this._hubWorkingMessages() : this.data.messages as ChatMessage[])
      return
    }
    this._hardwareSegmentExpanded.add(id)
    this._setMessages(this.data.fromHub ? this._hubWorkingMessages() : this.data.messages as ChatMessage[])
    await this._loadHardwareSegment(id, true)
  },

  async onHardwareSegmentMore(e: { currentTarget: { dataset: { segmentId: string } } }) {
    await this._loadHardwareSegment(String(e.currentTarget.dataset.segmentId || ''))
  },

  async _loadHardwareSegment(id: string, refresh = false) {
    const segment = this._hardwareSegments.find((item) => item.segmentId === id)
    if (!segment || this._hardwareSegmentLoading.has(id)) return
    const accountId = String(getStoredUserId() || '')
    const liveId = this._hardwareLiveTurnId
    const loadingSet = this._hardwareSegmentLoading
    const expandedSet = this._hardwareSegmentExpanded
    loadingSet.add(id)
    this._setMessages(this.data.fromHub ? this._hubWorkingMessages() : this.data.messages as ChatMessage[])
    try {
      const targetCount = refresh ? Math.max(100, this._hardwareSegmentMessages[id]?.length || 0) : 0
      let cursor = refresh ? '' : this._hardwareSegmentCursors[id] || ''
      let accumulated = refresh ? [] as ChatMessageVO[] : (this._hardwareSegmentMessages[id] || []).slice()
      do {
        const res = await ChatApi.getHardwareSegmentMessages({ sessionId: segment.sessionId, segmentId: id,
          after: cursor || undefined, excludeTurnId: liveId || undefined, pageSize: 100 })
        if (res.code !== 0 || !res.data) throw new Error('HARDWARE_SEGMENT_UNAVAILABLE')
        if (this._isUnloading || !this._pageVisible || accountId !== String(getStoredUserId() || '') ||
            loadingSet !== this._hardwareSegmentLoading || expandedSet !== this._hardwareSegmentExpanded || liveId !== this._hardwareLiveTurnId) return
        const byId = new Map(accumulated.map((message) => [message.messageId, message]))
        res.data.messages.forEach((message) => byId.set(message.messageId, message))
        accumulated = Array.from(byId.values())
        const next = res.data.hasMore ? res.data.nextCursor : ''
        if (next && next === cursor) throw new Error('HARDWARE_CURSOR_STALLED')
        cursor = next
      } while (refresh && cursor && accumulated.length < targetCount)
      this._hardwareSegmentMessages[id] = accumulated
      this._hardwareSegmentCursors[id] = cursor
    } catch {
      if (this._pageVisible && accountId === String(getStoredUserId() || '')) wx.showToast({ title: '对话加载失败，请点击重试', icon: 'none' })
      // Keep the open card and enable retry without throwing away cached history.
      if (!this._hardwareSegmentMessages[id]?.length) this._hardwareSegmentExpanded.delete(id)
    } finally {
      loadingSet.delete(id)
      if (!this._isUnloading && this._pageVisible && accountId === String(getStoredUserId() || '')) {
        this._setMessages(this.data.fromHub ? this._hubWorkingMessages() : this.data.messages as ChatMessage[])
        if (liveId !== this._hardwareLiveTurnId && this._hardwareSegmentExpanded.has(id)) void this._loadHardwareSegment(id, true)
      }
    }
  },

  async _fetchHardwareSegmentsPage(): Promise<boolean> {
    const cursor = this._hardwareSegmentsCursor
    if (!cursor) return false
    const accountId = String(getStoredUserId() || '')
    const requestId = this._hubHistoryRequestId
    const res = await ChatApi.listHardwareSegments({ before: cursor, pageSize: 20 })
    if (this._isUnloading || !this._pageVisible || accountId !== String(getStoredUserId() || '')
      || requestId !== this._hubHistoryRequestId || cursor !== this._hardwareSegmentsCursor) return false
    if (res.code !== 0 || !res.data) throw new Error('HARDWARE_SEGMENTS_UNAVAILABLE')
    if (res.data.hasMore && (!res.data.segments.length || !res.data.nextCursor || res.data.nextCursor === cursor)) {
      throw new Error('HARDWARE_CURSOR_STALLED')
    }
    this._adoptHardwareSegments({ ok: true, sessionFound: true, sessionId: '', messages: [], msgKeys: new Set<string>(),
      segments: res.data.segments, nextCursor: res.data.nextCursor, hasMore: res.data.hasMore }, true)
    return true
  },

  async onHardwareSegmentsMore() {
    if (this.data.fromHub) {
      await this._revealHubHistoryDay()
      return
    }
    if (this._hardwareSegmentsLoadMore || !this._hardwareSegmentsCursor) return
    this._hardwareSegmentsLoadMore = true
    this.setData({ hardwareSegmentsLoading: true })
    try {
      if (!await this._fetchHardwareSegmentsPage()) return
      this._setMessages(this.data.fromHub ? this._hubWorkingMessages() : this.data.messages as ChatMessage[])
    } catch {
      wx.showToast({ title: '历史加载失败，请重试', icon: 'none' })
    } finally {
      this._hardwareSegmentsLoadMore = false
      if (!this._isUnloading) this.setData({ hardwareSegmentsLoading: false })
    }
  },

  async _fetchHardwareDialogueHistory(): Promise<HardwareHistoryFetchResult> {
    const res = await ChatApi.listHardwareSegments({ pageSize: 20, currentSessionId: this._hardwareSessionId || undefined })
    if (res.code !== 0 || !res.data) throw new Error('HARDWARE_HISTORY_UNAVAILABLE')
    return { ok: true, sessionFound: res.data.segments.length > 0,
      sessionId: this._hardwareSessionId, messages: [], msgKeys: new Set<string>(),
      segments: res.data.segments, currentTurn: res.data.currentTurn,
      nextCursor: res.data.nextCursor, hasMore: res.data.hasMore, serverNow: res.data.serverNow }
  },

  async refreshHardwareMessagesInGenie(force = false) {
    if (this._isUnloading || !this._pageVisible || this.data.type !== 'genie' || !getAccessToken()) return
    if (!force && !this._hardwarePendingTurn && !this._hardwareLiveTurnId) return
    if (this._historyLoadInFlight) { this._hardwareRefreshQueued = true; return }
    const accountId = String(getStoredUserId() || '')
    if (this._hardwareAccountId !== accountId) this._resetHardwarePeriods()
    const requestId = this._hardwareRefreshGuard.begin()
    const pending = this._hardwarePendingTurn
    const sessionId = this._hardwareSessionId
    try {
      const res = await this._fetchHardwareDialogueHistory()
      if (this._isUnloading || !this._pageVisible || accountId !== String(getStoredUserId() || '') ||
          !this._hardwareRefreshGuard.isLatest(requestId) || pending !== this._hardwarePendingTurn || sessionId !== this._hardwareSessionId) return
      const knownTurnId = this._hardwareSegments.find((item) => item.sessionId.split(':')[1] === sessionId.split(':')[1])?.latestTurnId || ''
      const current = mapHistoryVosToMessages(res.currentTurn || [])
      const currentId = res.currentTurn?.[0]?.turnId || ''
      const matched = pending ? currentId !== pending.previousTurnId && historyContainsPendingTurn(current, pending) : true
      const requestedLive = Boolean(pending || this._hardwareLiveTurnId ||
        (this._hardwareShowLatestOnRefresh && currentId && currentId !== knownTurnId))
      if (requestedLive && !this._hardwareCollapseOnConfirm && currentId
        && (!pending || currentId !== pending.previousTurnId)) {
        this._beginHardwarePageConversation()
        for (const segment of res.segments || []) {
          if (segment.latestTurnId === currentId) this._hardwareLiveSegmentIds.add(segment.segmentId)
        }
      }
      this._adoptHardwareSegments(res)
      if (!pending && currentId === knownTurnId) this._hardwareShowLatestOnRefresh = false
      if (matched && requestedLive && current.length) {
        if (!pending && this._hardwareLiveTurnId && this._hardwareLiveTurnId !== currentId) {
          this._retainHardwareLiveTurn()
        }
        this._hardwareLiveMessages = this._hardwareCollapseOnConfirm ? [] : current
        this._hardwareLiveTurnId = this._hardwareCollapseOnConfirm ? '' : currentId
        this._hardwareCollapseOnConfirm = false
        this._markHardwareIngressSettled(pending?.ingressId || '')
        this._hardwareAwaitingPersistence = false
        this._hardwarePendingTurn = null
        this._hardwareStreamText = ''
        this._streamingHardwareKey = ''
        this._hardwareUserText = ''
        this._hardwareShowLatestOnRefresh = false
      }
      this._setMessages(this.data.fromHub ? this._hubWorkingMessages() : this.data.messages as ChatMessage[], {
        scrollToId: pending && matched && this.data.fromHub ? 'msg-list-tail-anchor' : '',
      })
      // Reload only periods the user explicitly expanded; a new turn never opens them.
      for (const id of this._hardwareSegmentExpanded) void this._loadHardwareSegment(id, true)
    } catch (error) {
      console.error('[chat-detail] hardware periods refresh failed', error)
    }
  },

  /** 与设备管理页同源：拉取用户设备列表供底部设备条使用 */
  async refreshDeviceSheetList() {
    try {
      const res = await DeviceApi.getDeviceList({ showLoading: false, showError: false })
      if (res.code === 0 && res.data?.length) {
        this.setData({ deviceList: mapDeviceListToSheetItems(res.data) })
        if (this.data.fromHub) {
          const status = hubDeviceStatusFromList(res.data, false)
          this.setData({
            hubDeviceStatus: status,
            hubDeviceLabel: hubDeviceStatusLabel(status),
          })
        }
      } else if (res.code === 0) {
        this.setData({ deviceList: [] })
        if (this.data.fromHub) {
          this.setData({
            hubDeviceStatus: 'unbound',
            hubDeviceLabel: hubDeviceStatusLabel('unbound'),
          })
        }
      } else if (this.data.fromHub) {
        const status = this.data.hubDeviceStatus === 'online' ? 'offline' : this.data.hubDeviceStatus
        this.setData({
          hubDeviceStatus: status,
          hubDeviceLabel: hubDeviceStatusLabel(status),
        })
      }
    } catch {
      if (this.data.fromHub) {
        const status = this.data.hubDeviceStatus === 'online' ? 'offline' : this.data.hubDeviceStatus
        this.setData({
          hubDeviceStatus: status,
          hubDeviceLabel: hubDeviceStatusLabel(status),
        })
      }
    }
  },

  /**
   * 离开会话页时把「已读到最新」同步到本地，避免首页未读角标不消；
   * （进入时已在 loadChatHistoryForGenie 写入；此处覆盖用户停留期间产生的新消息。）
   */
  _teardownRealtimeListeners() {
    if (this._unsubscribeWs) {
      this._unsubscribeWs()
      this._unsubscribeWs = null
    }
    if (this._unsubscribeChunk) {
      this._unsubscribeChunk()
      this._unsubscribeChunk = null
    }
    this._hardwareRefreshGuard.invalidate()
  },

  _listenHardwareAppHide() {
    if (this._hardwareAppHideHandler) wx.offAppHide(this._hardwareAppHideHandler)
    this._hardwareAppHideHandler = () => this._collapseHardwareForAppHide()
    // 切到其他页面后仍监听，保证在其他页进入后台时也能折叠聊天页。
    wx.onAppHide(this._hardwareAppHideHandler)
  },

  _collapseHardwareForAppHide() {
    if (this._isUnloading || this.data.type !== 'genie') return
    this._pageVisible = false
    this._hardwareRefreshGuard.invalidate()
    this._hardwareSegmentExpanded.clear()
    this._hardwareSegmentMessages = {}
    this._hardwareCollapseOnConfirm = Boolean(this._hardwarePendingTurn)
    this._hardwareLiveTurnId = ''
    this._hardwareRetainedMessages = []
    this._hardwarePageBaseline = null
    this._hardwareLiveSegmentIds.clear()
    this._hardwareLiveMessages = []
    this._hardwareShowLatestOnRefresh = false
    if (this.data.fromHub) {
      ++this._hubHistoryRequestId
      this._hubViewingHistory = false
      this._hubHistoryStartMs = 0
      this._hubHistoryEndMs = Infinity
      this._hubWindowStartKey = ''
      this._hubHistoryGestureReady = false
      this._hubHasLeftListTop = false
      this._hubHistoryRevealBlockedUntil = Date.now() + 800
      this._hubEntryBoundaryMs = Date.now()
      this._hubPreambleDismissed = false
      this._hubNeedsRebootstrap = true
      this.setData({
        hubEntryState: 'daily', hubPreamble: null, hubPreambleExpanded: false,
        hubHardwareHandoff: null, hubHardwareHandoffExpanded: false, scrollToId: '',
      })
    }
    this._setMessages(this.data.fromHub ? this._hubWorkingMessages() : this.data.messages as ChatMessage[])
  },

  onHide() {
    const leavingForGenerationProgress = this._generationProgressNavigating
    this._pageVisible = false
    if (this.data.fromHub) {
      ++this._hubHistoryRequestId
      this._hubHistoryTouching = false
      // 隐藏页面不是开始新对话。保留当前轮、历史窗口和已关闭的前置提示。
      const handoff = this.data.hubHardwareHandoff
      if (handoff) markHubTaskViewed(mirrorHandoffViewKey(handoff.sessionId, handoff.activityMs))
    }
    if (this._onShowSetupTimer) {
      clearTimeout(this._onShowSetupTimer)
      this._onShowSetupTimer = 0
    }
    if (this._hubTabBarMeasureTimer) {
      clearTimeout(this._hubTabBarMeasureTimer)
      this._hubTabBarMeasureTimer = 0
    }
    if (this._messageListMeasureTimer) {
      clearTimeout(this._messageListMeasureTimer)
      this._messageListMeasureTimer = 0
    }
    this.stopGenerationProgressSubscription()
    // 页面隐藏时注销键盘监听，防止在其他页面误触发
    if (this._keyboardHeightHandler) {
      wx.offKeyboardHeightChange(this._keyboardHeightHandler)
      this._keyboardHeightHandler = null
    }
    this._resetComposerKeyboardInset()
    this._teardownRealtimeListeners()
    // 页内导航保留硬件实时轮次与展开状态；进入后台由 App Hide 监听折叠。
    // 离开页面时缓存当前消息，再次进入可先渲染缓存再后台刷新
    if (this.data.type === 'genie' && this._chatAccountId === String(getStoredUserId() || '') && getAccessToken()) {
      writeGenieMessagesCache(this.data.fromHub ? this._hubWorkingMessages() : this.data.messages as ChatMessage[])
    }
    if (!leavingForGenerationProgress && this.data.type === 'genie' && getAccessToken()) {
      void this.syncGenieLastReadFromServer()
    }
  },

  /** 跳转新版底部登录弹层入口，登录成功后返回本页 */
  goLoginForChat() {
    this.setData({ showLoginSheet: true })
  },

  onLoginSheetMaskTap() {
    this.setData({ showLoginSheet: false })
  },

  onLoginSheetSuccess() {
    this._syncChatAccount()
    const generationProgressCards = buildGenerationProgressCards(null)
    this._applyProgressUi(generationProgressCards, undefined, {
      showLoginSheet: false,
      genieChatNeedLogin: false,
      historyLoading: true,
      ...this._msgListHeightsDataForInputStrip(
        false,
        generationProgressCards.length > 0,
        this.data.fromHub ? this._hubProcessCardCount(generationProgressCards) : 0,
      ),
    })
    this.startGenerationProgressSubscription()
    void this.loadChatHistoryForGenie()
    if (this.data.fromHub) void this.refreshHubBootstrap()
  },

  goPhoneLoginFromSheet() {
    this.setData({ showLoginSheet: false })
    wx.navigateTo({ url: '/pages/phone-login/index?from=chat' })
  },

  goLoginAgreement() {
    wx.navigateTo({ url: '/pages/legal/index?type=agreement' })
  },

  goLoginPrivacy() {
    wx.navigateTo({ url: '/pages/legal/index?type=privacy' })
  },

  async syncGenieLastReadFromServer() {
    try {
      if (!getAccessToken()) return
      let sessionId = ''
      try {
        const s = wx.getStorageSync(accountStorageKey(MOJING_CHAT_SESSION_STORAGE_KEY))
        if (typeof s === 'string' && s) sessionId = s
      } catch {
        return
      }
      if (!sessionId) return
      const histRes = await ChatApi.getHistory(
        { sessionId, pageNo: 1, pageSize: 1 },
        { showLoading: false, showError: false, auth: true },
      )
      const id = histRes.data?.list?.[0]?.messageId
      if (id) setGenieLastReadMessageId(id)
    } catch {
      /* ignore */
    }
  },

  /**
   * onShow 时的增量刷新：只追加不存在的新消息，不覆盖现有消息状态。
   * 从中枢临时页返回时 preserveScroll，避免把列表拽到最新一句。
   */
  async refreshMessagesIncremental(opts?: { preserveScroll?: boolean }) {
    if (this.data.genieSending || this._activeSseTask || this._activeAiStream) return
    // 首次全量加载进行中时跳过：loadChatHistoryForGenie 已并行拉取并整体渲染
    if (this._historyLoadInFlight) return
    if (!getAccessToken()) return
    const accountId = getStoredUserId()
    const accountVersion = this._chatAccountVersion

    try {
      let sessionId = ''
      try {
        const s = wx.getStorageSync(accountStorageKey(MOJING_CHAT_SESSION_STORAGE_KEY))
        if (typeof s === 'string' && s) sessionId = s
      } catch {
        /* ignore */
      }

      if (!sessionId) {
        const listRes = await ChatApi.listSessions(
          { pageNo: 1, pageSize: 10, type: 0 },
          { showLoading: false, showError: false, auth: true },
        )
        if (accountId !== getStoredUserId() || accountVersion !== this._chatAccountVersion) return
        if (listRes.code === 0 && listRes.data?.list?.length) {
          const first = listRes.data.list.find((x) => x.sessionId)
          sessionId = first?.sessionId || ''
          if (sessionId) {
            try {
              wx.setStorageSync(accountStorageKey(MOJING_CHAT_SESSION_STORAGE_KEY), sessionId)
            } catch {
              /* ignore */
            }
          }
        }
      }

      if (!sessionId) return

      const histRes = await ChatApi.getHistory(
        { sessionId, pageNo: 1, pageSize: 100 },
        { showLoading: false, showError: false, auth: true },
      )
      if (this._isUnloading || accountId !== getStoredUserId() || accountVersion !== this._chatAccountVersion) return

      if (histRes.code !== 0 || !histRes.data?.list?.length) return

      const currentMessages = this.data.fromHub
        ? this._hubWorkingMessages()
        : this.data.messages as ChatMessage[]

      // 已有的 messageId / msgKey 集合。
      // 历史 AI 消息被 [BREAK] 拆分时 msgKey 为 msgId~0、msgId~1，
      // 因此同时记录基础 msgId。增量刷新不能靠“遇到第一条已存在消息就停止”，
      // 因为本地临时气泡没有服务端 messageId，边界一旦没有对齐就会把整页历史追加到末尾。
      const existingKeys = new Set<string>()
      // 本地临时用户消息（msgKey = txt-${timestamp}）：用内容 + 时间与服务端消息对齐。
      const tempUserMessages: Array<{ content: string; sentAtMs: number }> = []
      // SSE 临时 AI 消息（msgKey = ai-* / ai-proto-*）：用拆分后的气泡内容与历史结构化消息对齐。
      const sseAiTempContents = new Set<string>()

      currentMessages.forEach((m) => {
        if (m.role === 'time') return
        const key = m.msgKey || ''
        existingKeys.add(key)
        existingKeys.add(messageKeyBase(key))
        if (m.role === 'user' && isTempUserMessageKey(key)) {
          const content = normalizeMessageTextForDedupe(m.content)
          if (content) {
            tempUserMessages.push({ content, sentAtMs: m.sentAtMs || 0 })
          }
        }
        if (m.hubFunctionCard?.cardId) existingKeys.add(m.hubFunctionCard.cardId)
        if (m.hubResultCard?.cardId) existingKeys.add(m.hubResultCard.cardId)
        if (m.role === 'ai' && isTempAiMessageKey(key)) {
          const c = normalizeMessageTextForDedupe(m.content)
          if (c) sseAiTempContents.add(c)
        }
      })

      // 历史接口按倒序返回，但这里逐条按 messageId 合并，不再以“第一条已存在消息”
      // 作为整批历史的停止边界。这样即使本地临时气泡和服务端 ID 尚未对齐，也只会处理
      // 真正缺失的服务端消息，不会把已有历史整体复制到列表底部。
      const currentRaw = currentMessages.filter((m) => m.role !== 'time')
      const currentKeys = new Set<string>()
      const dedupedCurrentRaw = currentRaw.filter((row) => {
        const key = String(row.msgKey || '')
        if (!key || currentKeys.has(key)) return !key
        currentKeys.add(key)
        return true
      })
      const removedLocalKeys = new Set<string>()
      const appendedMessages: ChatMessage[] = []
      const appendedKeys = new Set<string>()

      const markLocalRowsForReplacement = (rows: ChatMessage[]) => {
        rows.forEach((row) => {
          if (row.msgKey) removedLocalKeys.add(row.msgKey)
        })
      }

      const tempAiRows = currentRaw.filter((row) => (
        row.role === 'ai' && isTempAiMessageKey(row.msgKey)
      ))

      const appendServerRows = (rows: ChatMessage[]) => {
        rows.forEach((row) => {
          const key = String(row.msgKey || '')
          if (!key || appendedKeys.has(key)) return
          const cardId = row.hubFunctionCard?.cardId || row.hubResultCard?.cardId
          if (cardId && existingKeys.has(cardId)) return
          appendedKeys.add(key)
          appendedMessages.push(row)
        })
      }

      // 按历史时间正序处理，最终仍由 sortConversationByTime 统一排序。
      for (const vo of [...histRes.data.list].reverse()) {
        const msgId = String(vo.messageId || '').trim()
        if (!msgId) continue
        const historyRows = mapHistoryVosToMessages([vo])
        const serverKey = messageKeyBase(msgId)
        // 即使服务端消息已经在列表里，也要先拿它清理同一轮遗留的本地临时气泡；
        // 旧逻辑曾经把两者同时留下，后续刷新不能只因为 messageId 已存在就跳过。
        const serverMessageAlreadyPresent = existingKeys.has(msgId) || existingKeys.has(serverKey)

        const sendMs = parseSendTimeMs(vo.sendTime)
        if (vo.senderType === 'user') {
          if (vo.imageUrl) {
            // Upload URL identifies the optimistic photo when its server message arrives.
            // Consume one local row per server row; repeated sends of a photo stay distinct.
            const photo = currentRaw.find((row) => row.role === 'user'
              && String(row.msgKey || '').startsWith('img-')
              && !removedLocalKeys.has(String(row.msgKey || ''))
              && row.imageUrl === vo.imageUrl
              && (!sendMs || !row.sentAtMs || Math.abs(row.sentAtMs - sendMs) <= 120000))
            if (photo) {
              const serverPhoto = historyRows.find((item) => item.role === 'user')
              if (serverPhoto) {
                serverPhoto.photoTaskId = photo.photoTaskId
                serverPhoto.photoDecisionId = photo.photoDecisionId
              }
              const override = this._photoCompactOverrides[photo.msgKey || '']
              if (override !== undefined) this._photoCompactOverrides[msgId] = override
              markLocalRowsForReplacement([photo])
            }
          }
          const content = normalizeMessageTextForDedupe(vo.content || vo.voiceText || '')
          const matched = content
            ? tempUserMessages.find((item) => (
              item.content === content &&
              (!item.sentAtMs || !sendMs || Math.abs(item.sentAtMs - sendMs) <= 2 * 60 * 1000)
            ))
            : undefined
          if (matched) {
            markLocalRowsForReplacement(currentRaw.filter((row) => (
              row.role === 'user' &&
              isTempUserMessageKey(row.msgKey) &&
              normalizeMessageTextForDedupe(row.content) === matched.content &&
              (!matched.sentAtMs || !row.sentAtMs || Math.abs(matched.sentAtMs - row.sentAtMs) <= 2 * 60 * 1000)
            )))
          }
        } else {
          const parts = splitChatHistoryAiToBubbleTexts(vo.content || '', vo.messageType)
          const normalizedParts = parts
            .map((part) => normalizeMessageTextForDedupe(part))
            .filter(Boolean)
          const normalizedServerText = normalizedParts.join('')
          const candidateRows = tempAiRows.filter((row) => {
            if (!row.content || row.content === '…') return true
            const content = normalizeMessageTextForDedupe(row.content)
            const nearServerTime = !sendMs || !row.sentAtMs || Math.abs(row.sentAtMs - sendMs) <= 10 * 60 * 1000
            return nearServerTime && (
              normalizedParts.includes(content) ||
              normalizedServerText.includes(content) ||
              content.includes(normalizedServerText)
            )
          })
          const normalizedLocalText = candidateRows
            .map((row) => normalizeMessageTextForDedupe(row.content))
            .filter(Boolean)
            .join('')
          const matchedTempAi = normalizedServerText && (
            normalizedParts.every((part) => sseAiTempContents.has(part)) ||
            normalizedLocalText === normalizedServerText ||
            (Boolean(normalizedLocalText) && (
              normalizedLocalText.includes(normalizedServerText) ||
              normalizedServerText.includes(normalizedLocalText)
            ))
          )
          if (matchedTempAi) markLocalRowsForReplacement(candidateRows)
        }

        // 已经落在当前列表中的服务端消息（包括 msgId~0/msgId~1 拆分气泡）不再追加。
        if (serverMessageAlreadyPresent) continue

        appendServerRows(applyFirstAiWelcomeNickname(historyRows))
        existingKeys.add(msgId)
        existingKeys.add(serverKey)
      }

      const removedDuplicateCurrentRows = dedupedCurrentRaw.length !== currentRaw.length
      if (!appendedMessages.length && !removedLocalKeys.size && !removedDuplicateCurrentRows) return

      const merged = sortConversationByTime([
        ...dedupedCurrentRaw.filter((row) => !removedLocalKeys.has(String(row.msgKey || ''))),
        ...appendedMessages,
      ])
      const withTime = this.data.fromHub
        ? this._withHubResultMessages(merged)
        : withTimeDividers(
          enrichAiBubbleFlags(merged, { genieSending: false }),
        )

      const newest = histRes.data.list[0]
      if (newest?.messageId) setGenieLastReadMessageId(newest.messageId)

      const lastIdx = withTime.length - 1
      // This is an authoritative reconciliation, not a visible-window patch.
      // Remove matched optimistic rows even if they are outside the current window.
      if (this.data.fromHub) this._hubFullTimeline = stripTimeMessages(withTime)
      this._setMessages(withTime, opts?.preserveScroll ? {} : {
        scrollToId: this.data.fromHub && lastIdx >= 0
          ? 'msg-list-tail-anchor'
          : lastIdx >= 0 ? `msg-${lastIdx}` : '',
      })
    } catch (e) {
      console.error('[chat-detail] refreshMessagesIncremental', e)
    }
  },

  _isComposerKeyboardSettling(): boolean {
    return this._composerFocused
      || (this.data.keyboardBottom || 0) > 0
      || Date.now() < this._composerKeyboardFrozenUntil
  },

  _snapshotComposerRestViewport() {
    if ((this.data.keyboardBottom || 0) > 0) return
    const rest = this._measuredMsgListViewportPx > 0
      ? this._measuredMsgListViewportPx
      : this.data.msgListBaseHeightPx
    if (rest > 0) this._preKeyboardMsgListViewportPx = rest
  },

  _restoreComposerRestViewport(): number {
    const restored = this._preKeyboardMsgListViewportPx > 0
      ? this._preKeyboardMsgListViewportPx
      : this.data.msgListBaseHeightPx
    if (restored > 0) this._measuredMsgListViewportPx = restored
    return restored
  },

  _applyComposerKeyboardHeight(height: number) {
    const kb = Math.max(0, Math.round(height || 0))
    if (kb <= 0) {
      this._clearComposerKeyboardGeometry()
      return
    }
    this._snapshotComposerRestViewport()
    this._composerKeyboardFrozenUntil = 0
    const nextHeight = Math.max(100, this.data.msgListBaseHeightPx - kb)
    const nextGap = computeMsgListTailGapPx(kb)
    if (
      this.data.keyboardBottom === kb &&
      this.data.msgListHeightPx === nextHeight &&
      this.data.msgListTailGapPx === nextGap
    ) {
      return
    }
    this.setData({
      keyboardBottom: kb,
      msgListHeightPx: nextHeight,
      msgListTailGapPx: nextGap,
    }, () => {
      this._scheduleMessageListViewportSync(0)
    })
  },

  _clearComposerKeyboardGeometry() {
    const restoredBase = this._restoreComposerRestViewport()
    const nextGap = computeMsgListTailGapPx(0)
    const alreadyRest =
      this.data.keyboardBottom === 0 &&
      this.data.msgListHeightPx === restoredBase &&
      this.data.msgListBaseHeightPx === restoredBase &&
      this.data.msgListTailGapPx === nextGap
    if (this._isUnloading) {
      this._composerKeyboardFrozenUntil = 0
      return
    }
    if (alreadyRest) {
      if (Date.now() < this._composerKeyboardFrozenUntil) {
        this._scheduleMessageListViewportSync(this._composerKeyboardFrozenUntil - Date.now())
      }
      return
    }
    this._composerKeyboardFrozenUntil = Date.now() + COMPOSER_KEYBOARD_SETTLE_MS
    this.setData({
      keyboardBottom: 0,
      msgListHeightPx: restoredBase,
      msgListBaseHeightPx: restoredBase,
      msgListTailGapPx: nextGap,
    }, () => {
      wx.pageScrollTo({ scrollTop: 0, duration: 0, fail() {} })
      this._scheduleMessageListViewportSync(COMPOSER_KEYBOARD_SETTLE_MS)
    })
  },

  _resetComposerKeyboardInset() {
    this._composerFocused = false
    this._clearComposerKeyboardGeometry()
  },

  /**
   * 键盘弹起：同步上移输入栏并压缩消息列，最新消息保持在键盘上方。
   */
  onInputFocus(e: WechatMiniprogram.TextareaFocus) {
    this._composerFocused = true
    const keyboardHeight = (e.detail as { height?: number }).height || 0
    if (keyboardHeight > 0) this._applyComposerKeyboardHeight(keyboardHeight)
    const msgs = this.data.messages as { role: string }[]
    if (msgs.length) {
      setTimeout(() => {
        this.setData({ scrollToId: 'msg-list-tail-anchor' })
      }, 80)
    }
  },

  /**
   * 键盘收起：立刻清掉 keyboardBottom / 列表压缩 / 尾部占位。
   * 真机上 height=0 经常晚到或不来，不能只等 onKeyboardHeightChange。
   */
  onInputBlur() {
    this._resetComposerKeyboardInset()
  },

  goBack() {
    if (this.data.fromHub) return
    wx.navigateBack({
      fail: () => {
        wx.switchTab({ url: '/pages/chat-detail/index' })
      },
    })
  },

  _ensureOnlineForHubAction(): Promise<boolean> {
    return new Promise((resolve) => {
      wx.getNetworkType({
        success: (res) => {
          if (isDeviceOfflineNetworkType(String(res.networkType || ''))) {
            toastNetworkUnavailable()
            resolve(false)
            return
          }
          resolve(true)
        },
        fail: () => resolve(true),
      })
    })
  },

  async refreshHubBootstrap(opt?: { userRetry?: boolean }) {
    void this.refreshPreparation()
    if (!this.data.fromHub || this.data.type !== 'genie') return
    if (this.data.genieChatNeedLogin) return
    const accountId = getStoredUserId()
    const accountVersion = this._chatAccountVersion
    if (opt?.userRetry) {
      const online = await this._ensureOnlineForHubAction()
      if (!online) return
    }
    const previousMessages = this.data.messages
    this.setData({ hubBootstrapLoading: true })
    try {
      const payload = await loadHubBootstrap()
      if (this._isUnloading || accountId !== getStoredUserId() || accountVersion !== this._chatAccountVersion) return
      const nextHandoff = this._hubPreambleDismissed || payload.entryState !== 'mirror_handoff'
        ? null
        : payload.hardwareHandoff
      const hubPatch = {
        hubBootstrapLoading: false,
        hubBootstrapFailed: payload.composeFailed,
        hubEntryState: payload.entryState,
        hubPreamble: this._hubPreambleDismissed || payload.entryState === 'mirror_handoff' ? null : payload.preamble,
        hubHardwareHandoff: nextHandoff,
        hubDeviceStatus: payload.deviceStatus,
        hubDeviceLabel: hubDeviceStatusLabel(payload.deviceStatus),
        hubPreambleExpanded: false,
        hubHardwareHandoffExpanded: Boolean(nextHandoff && this.data.hubHardwareHandoffExpanded),
      }
      if (nextHandoff) this.collapsePreparation()
      this.setData({
        ...hubPatch,
        ...this._hubLayoutFrom(hubPatch),
      }, () => {
        this._publishHubMessages(this._hubWorkingMessages())
        this._injectHubHardwareHandoffMessage(nextHandoff)
        void this.refreshPreparation()
      })
    } catch (e) {
      if (accountId !== getStoredUserId() || accountVersion !== this._chatAccountVersion) return
      console.error('[chat-detail] refreshHubBootstrap', e)
      if (opt?.userRetry || isLikelyNetworkFailure(e)) toastNetworkUnavailable()
      if (this._isUnloading) return
      const failedStatus: HubDeviceStatus =
        this.data.hubDeviceStatus === 'online' ? 'offline' : this.data.hubDeviceStatus
      const hubPatch = {
        hubBootstrapLoading: false,
        hubBootstrapFailed: true,
        hubPreamble: null as HubPreamble | null,
        hubPreviousRound: null as { summary: string; scrollTargetMsgKey: string } | null,
        hubHardwareHandoff: null as HardwareDialogueHandoff | null,
        hubDeviceStatus: failedStatus,
        hubDeviceLabel: hubDeviceStatusLabel(failedStatus),
      }
      this.setData({
        ...hubPatch,
        messages: previousMessages,
        ...this._hubLayoutFrom(hubPatch),
      }, () => {
        this._scheduleMessageListViewportSync(0)
      })
    }
  },

  onHubBootstrapRetry() {
    void this.refreshHubBootstrap({ userRetry: true })
  },

  async refreshPreparation() {
    if (!this.data.fromHub) return
    if (!getAccessToken()) {
      ++this._preparationRequest
      this.setData({ preparation: null })
      return
    }
    try {
    const user = getStoredUserId()
    const key = accountStorageKey('hub-preparation-v1')
    if (this._preparationAccount !== key) {
      this._preparationAccount = key
      this.setData({ preparation: null })
    }
    const seq = ++this._preparationRequest
    const saved = wx.getStorageSync(key) || {}
    if (saved.finished) { this.setData({ preparation: null }); return }
    const establishedUser = isEstablishedHubUser(this._hubWorkingMessages())
      || isEstablishedHubUser(readGenieMessagesCache()?.messages)
    if (saved.skin && saved.product && establishedUser) {
      wx.setStorageSync(key, { ...saved, seen: true, skin: true, product: true, finished: true })
      this.setData({ preparation: null })
      return
    }
    const outcomes = await Promise.allSettled([
      TaskApi.hasCompletedSkinAnalysis(),
      SkincareCabinetApi.listProducts({ scope: 'in_cabinet', pageSize: 1 }),
    ])
    if (this._isUnloading || seq !== this._preparationRequest || user !== getStoredUserId()) return
    const skinResponse = outcomes[0]
    const productResponse = outcomes[1]
    if (skinResponse.status !== 'fulfilled' || productResponse.status !== 'fulfilled'
      || skinResponse.value.code !== 0 || productResponse.value.code !== 0) return
    const establishedNow = isEstablishedHubUser(this._hubWorkingMessages())
      || isEstablishedHubUser(readGenieMessagesCache()?.messages)
    const preparation = resolvePreparation(saved, skinResponse.value.data,
      Boolean(productResponse.value.data?.list?.length), this.data.preparation?.expanded, establishedNow)
    if (!preparation) {
      const skin = Boolean(saved.skin || skinResponse.value.data)
      const product = Boolean(saved.product || productResponse.value.data?.list?.length)
      if (skin && product && !saved.finished) {
        wx.setStorageSync(key, { ...saved, seen: true, skin: true, product: true, finished: true })
      }
      if (this.data.preparation) this.setData({ preparation: null })
      return
    }
    wx.setStorageSync(key, { ...saved, seen: true, skin: preparation.skin, product: preparation.product })
    this.setData({ preparation })
    } catch (error) {
      console.warn('[hub-preparation] refresh failed', error)
    }
  },

  collapsePreparation() {
    const preparation = this.data.preparation
    if (preparation?.expanded) this.setData({ preparation: { ...preparation, expanded: false } })
  },

  togglePreparation() {
    const preparation = this.data.preparation
    if (preparation) this.setData({ preparation: { ...preparation, expanded: !preparation.expanded } })
  },

  onPreparationPrimary() {
    const preparation = this.data.preparation
    if (!preparation) return
    if (preparation.count === 2) {
      wx.setStorageSync(accountStorageKey('hub-preparation-v1'), { skin: true, product: true, seen: true, finished: true })
      this.setData({ preparation: null })
    } else if (!preparation.skin) {
      wx.navigateTo({ url: '/pages/camera/index', events: {
        cameraCapture: (data: { tempImagePath: string }) => {
          if (data.tempImagePath) void this.applySkinAnalysisFromImage(data.tempImagePath, '请帮我完成一次肌肤检测')
        },
      } })
    } else {
      this.onPreparationProduct()
    }
  },

  onPreparationProduct() {
    wx.navigateTo({ url: '/pages/skincare-cabinet/recognize/index?from=agent' })
  },

  async toggleHubPreambleExpand() {
    if (this.data.hubPreamble?.kind !== 'mirror_handoff') return
    if (!this._hardwareSegments.length) await this.refreshHardwareMessagesInGenie(true)
    await this.toggleHubHardwareHandoffExpand()
  },

  async toggleHubHardwareHandoffExpand() {
    const segment = this._hardwareSegments[0]
    if (segment) await this.onHardwareSegmentToggle({ currentTarget: { dataset: { segmentId: segment.segmentId } } })
  },

  onHubPreambleTap() {
    const preamble = this.data.hubPreamble
    if (preamble?.kind === 'result_ready') {
      this.onHubPreamblePrimary()
      return
    }
    if (preamble?.kind === 'daily' && preamble.expandable && !this.data.hubPreambleExpanded) {
      void this.toggleHubPreambleExpand()
    }
  },

  _findHubResultForPreamble(preamble: HubPreamble): ChatMessage | undefined {
    const working = this._hubWorkingMessages()
    const ids = [preamble.taskId, preamble.contentId, preamble.renderViewId]
      .map((item) => String(item || '').trim())
      .filter(Boolean)
    const matched = working.find((item) => (
      item.role === 'hub_result'
      && ids.some((id) => resultMatchesUnreadTask(item.hubResultCard, id))
    ))
    if (matched) return matched
    const kind = hubResultSourceKind(preamble.taskType)
    for (let i = working.length - 1; i >= 0; i -= 1) {
      const item = working[i]
      if (item.role === 'hub_result' && item.hubResultCard?.sourceKind === kind) return item
    }
    return undefined
  },

  onHubPreamblePrimary() {
    const preamble = this.data.hubPreamble
    if (!preamble || preamble.kind !== 'result_ready') return
    const open = resolveHubResultOpenTarget({
      taskType: preamble.taskType,
      detailUrl: preamble.detailUrl,
      contentId: preamble.contentId,
      renderViewId: preamble.renderViewId,
      taskId: preamble.taskId,
    })
    const url = String(open?.url || preamble.detailUrl || '').trim()
    const action = open?.action || preamble.openAction
    this._rememberHubCardReturn({
      kind: hubTaskSourceKind(preamble.taskType),
      title: preamble.title || '结果',
      label: preamble.title || '结果',
      progress: 100,
      tone: hubTaskSourceKind(preamble.taskType) === 'deep-report'
        ? 'deep'
        : hubTaskSourceKind(preamble.taskType) === 'skincare-cabinet'
          ? 'cabinet'
          : 'diary',
      status: 'completed',
      taskId: preamble.taskId,
      reportId: preamble.renderViewId || preamble.contentId,
      interactive: true,
    })
    const markOpened = () => {
      markHubTaskViewed(preamble.taskId, preamble.contentId, preamble.renderViewId)
    }
    if (hubResultSourceKind(preamble.taskType) === 'skin-analysis') {
      this._forgetHubTempReturn()
      const target = this._findHubResultForPreamble(preamble)
      if (target?.msgKey && target.hubResultCard) {
        this._hubViewingHistory = false
        this._hubWindowStartKey = target.msgKey
        markOpened()
        this._dismissHubPreamble(true)
        void this.openCompletedSkinAnalysis(target.hubResultCard as HubFunctionCardView, target.msgKey || '')
        return
      }
      wx.showToast({ title: '可在历史对话中查看这次分析', icon: 'none' })
      return
    }
    if (action === 'switchTab' && url) {
      const path = pagePathWithoutQuery(url)
      const recordId = historyRecordIdFromPageUrl(url)
      if (recordId && path === '/pages/skin-diary/index') {
        setPendingSkinDiaryOpenRecordId(recordId)
      }
      wx.switchTab({
        url: path,
        success: markOpened,
        fail: () => {
          if (recordId) takePendingSkinDiaryOpenRecordId()
          this._forgetHubTempReturn()
          wx.showToast({ title: '暂时无法打开', icon: 'none' })
        },
      })
      return
    }
    if (url) {
      wx.navigateTo({
        url,
        success: markOpened,
        fail: () => {
          this._forgetHubTempReturn()
          wx.showToast({ title: '暂时无法打开', icon: 'none' })
        },
      })
      return
    }
    this._forgetHubTempReturn()
    wx.showToast({ title: '暂时无法打开', icon: 'none' })
  },

  _hubDecisionSubmitting: false,

  async onHubDecisionOptionTap(e: WechatMiniprogram.TouchEvent) {
    const cardId = String(e.currentTarget.dataset.cardId || '').trim()
    const optionId = String(e.currentTarget.dataset.optionId || '').trim()
    const text = String(e.currentTarget.dataset.text || '').trim()
    if (!text || this._hubDecisionSubmitting || this.data.genieSending || this.data.genieChatNeedLogin) return
    const messages = (this.data.messages || []) as ChatMessage[]
    const host = messages.find((item) => item.hubFunctionCard?.cardId === cardId && item.hubFunctionCard?.cardKind === 'decision')
    const card = host?.hubFunctionCard
    if (card?.decisionStatus === 'done') return
    // 决策卡必须带完整的服务端身份。之前这里允许 cardId/optionId 为空，
    // 后续 sendGenieTextMessage 就会按普通文字发送；界面因此出现了用户气泡，
    // 但 HotGo 没有收到决策确认，入柜等真实动作也不会执行。
    if (!cardId || !optionId || !card || !card.options.some((option) => option.optionId === optionId)) {
      if (typeof wx !== 'undefined') {
        wx.showToast({ title: '这张决策卡已失效，请重新加载', icon: 'none' })
      }
      return
    }
    this.setData({
      inputValue: text,
      inputCanSend: this.computeInputCanSend(text, this.data.pendingImages),
    }, () => {
      this._scheduleMessageListViewportSync(0)
    })
    // 网络预检也会异步等待；先锁住重复点击，但不把未提交的选项记为已确认。
    this._hubDecisionSubmitting = true
    try {
      await this.sendGenieTextMessage(text, cardId && optionId
        ? { cardId, optionId, idempotencyKey: decisionConfirmIdempotencyKey(cardId, optionId) }
        : undefined)
    } finally {
      this._hubDecisionSubmitting = false
    }
  },

  _confirmHubDecisionAfterResponse(cardId?: string, optionId?: string) {
    if (!cardId || !optionId) return
    const messages = this._hubWorkingMessages()
    const host = messages.find((item) => item.hubFunctionCard?.cardId === cardId)
    const card = host?.hubFunctionCard
    if (!card || card.cardKind !== 'decision' || card.decisionStatus === 'done') return
    if (!card.options.some((option) => option.optionId === optionId)) return
    const confirmed = markDecisionOptionSelected(card, optionId)
    this._rememberServerHubCard(confirmed)
    if (this._liveDecisionCardTimes && host?.msgKey) delete this._liveDecisionCardTimes[host.msgKey]
    this._setMessages(messages.filter((item) => item.msgKey !== host?.msgKey))
  },

  onHubSuggestionTap(e: WechatMiniprogram.TouchEvent) {
    const text = String(e.currentTarget.dataset.text || '').trim()
    if (!text) return
    this.setData({
      inputValue: text,
      inputCanSend: this.computeInputCanSend(text, this.data.pendingImages),
    }, () => {
      this._scheduleMessageListViewportSync(0)
    })
  },

  _dismissHubInfoCard(host?: ChatMessage) {
    const card = host?.hubFunctionCard
    if (!host || card?.cardKind !== 'info') return
    const keys = [host.msgKey, card.cardId]
      .map((value) => String(value || '').trim())
      .filter(Boolean)
    if (!this._hubDismissedInfoKeys) this._hubDismissedInfoKeys = new Set<string>()
    keys.forEach((key) => this._hubDismissedInfoKeys.add(key))
    markHubInfoDismissed(...keys)
    this._serverHubCards = (this._serverHubCards || []).filter((item) => {
      if (item.cardKind !== 'info') return true
      return !keys.includes(item.cardId) && !keys.includes(hubProcessMessageKey(item))
    })
    const next = this._hubWorkingMessages().filter((item) => (
      item.msgKey !== host.msgKey && !isDismissedHubInfoMessage(item, this._hubDismissedInfoKeys)
    ))
    if (this.data.fromHub && this.data.type === 'genie') {
      this._publishHubMessages(next)
      return
    }
    this.setData({
      messages: ((this.data.messages || []) as ChatMessage[]).filter((item) => item.msgKey !== host.msgKey),
    })
  },

  onHubFunctionCardPrimary(e: WechatMiniprogram.TouchEvent) {
    const action = String(e.currentTarget.dataset.action || '')
    const msgKey = String(e.currentTarget.dataset.msgKey || '').trim()
    const host = (this.data.messages || []).find((item) => item.msgKey === msgKey)
    const hostCard = host?.hubFunctionCard
    const hostResultCard = host?.hubResultCard
    if (hostCard?.cardKind === 'info' && msgKey) {
      this._dismissHubInfoCard(host)
      return
    }
    if (isSkinAnalysisResultCard(hostResultCard)) {
      void this.openCompletedSkinAnalysis(hostResultCard, msgKey)
      return
    }
    if (action === 'retry') {
      void this._runHubTaskAction(e, 'retry')
      return
    }
    this.onGenerationProgressTap(e)
  },

  onHubFunctionCardSecondary(e: WechatMiniprogram.TouchEvent) {
    const kind = String(e.currentTarget.dataset.kind || '') as GenerationProgressKind
    const msgKey = String(e.currentTarget.dataset.msgKey || '').trim()
    const action = String(e.currentTarget.dataset.action || '')
    if (action === 'cancel') {
      void this._runHubTaskAction(e, 'cancel')
      return
    }
    if (msgKey && !kind) {
      this._setMessages((this._hubWorkingMessages()).filter((item) => item.msgKey !== msgKey))
      return
    }
    if (msgKey && action === 'dismiss') {
      const host = this._hubWorkingMessages().find((message) => message.msgKey === msgKey)
      const dismissed = host?.hubFunctionCard
      if (dismissed?.cardKind === 'task' && dismissed.failed) {
        dismissTaskCard(String(getStoredUserId() || ''), this._historySessionId || '', dismissed)
        this._serverHubCards = (this._serverHubCards || []).filter((card) => !this._isDismissedTaskCard(card))
      }
      const taskId = String(e.currentTarget.dataset.taskId || dismissed?.taskId || '').trim()
      if (taskId) void this._persistDismissedTaskCard?.(taskId)
      const reportId = String(e.currentTarget.dataset.reportId || '').trim()
      const cards = (this.data.generationProgressCards || []).filter((item) => {
        if (item.kind !== kind) return true
        if (taskId && item.taskId) return item.taskId !== taskId
        if (reportId && item.reportId) return item.reportId !== reportId
        return false
      })
      this._applyProgressUi(cards, this._hubWorkingMessages().filter((item) => item.msgKey !== msgKey))
      return
    }
    const card = (this.data.generationProgressCards || []).find((item) => item.kind === kind)
    if (!card) return
    this.hideCompletedProgressCardAfterView(card)
  },

  _hubTaskActionPending: false,
  _hubTaskActionPendingTaskId: '',
  _hubDismissTaskId: '',

  _persistDismissedTaskCard(taskId: string) {
    const id = String(taskId || '').trim()
    if (!id || this._hubDismissTaskId === id) return Promise.resolve()
    this._hubDismissTaskId = id
    return TaskApi.action(id, 'dismiss', `task:${id}:dismiss`).then((response) => {
      if (response.code !== 0 || !response.data?.task_id) throw new Error('TASK_DISMISS_FAILED')
    }).catch(() => {
      wx.showToast({ title: '关闭未同步，请稍后再试', icon: 'none' })
      this._requestGenerationProgressSync(id)
    }).finally(() => {
      if (this._hubDismissTaskId === id) this._hubDismissTaskId = ''
    })
  },

  _closeHubTaskCardAfterAction(taskId: string, action: 'retry' | 'cancel') {
    const id = String(taskId || '').trim()
    if (!id) return
    const host = this._hubWorkingMessages().find((message) => message.hubFunctionCard?.taskId === id)
    const card = host?.hubFunctionCard
    dismissTaskCard(String(getStoredUserId() || ''), this._historySessionId || '', card
      ? { ...card, failed: true, status: action === 'cancel' ? 'cancelled' : (card.status || 'failed') }
      : { cardKind: 'task', taskId: id, failed: true, status: action === 'cancel' ? 'cancelled' : 'failed' })
    this._serverHubCards = (this._serverHubCards || []).filter((item) => item.taskId !== id && !this._isDismissedTaskCard(item))
    this._generationRestoreTaskIds.delete(id)
  },

  _setHubTaskActionPending(taskId: string, action: 'retry' | 'cancel', pending: boolean) {
    const normalizedTaskId = String(taskId || '').trim()
    if (!normalizedTaskId) return
    const messages = this._hubWorkingMessages().map((message) => {
      const card = message.hubFunctionCard
      if (!card || card.taskId !== normalizedTaskId) return message
      return {
        ...message,
        hubFunctionCard: {
          ...card,
          actionPending: pending,
          actionPendingLabel: pending
            ? (action === 'cancel' ? '正在取消…' : '正在重新提交…')
            : '',
        },
      }
    })
    this._setMessages(messages)
  },

  async _runHubTaskAction(e: WechatMiniprogram.TouchEvent, action: 'retry' | 'cancel') {
    const taskId = String(e.currentTarget.dataset.taskId || '').trim()
    if (!taskId || this._hubTaskActionPending || this._hubTaskActionPendingTaskId === taskId) return
    this._hubTaskActionPending = true
    this._hubTaskActionPendingTaskId = taskId
    this._setHubTaskActionPending(taskId, action, true)
    wx.showToast({
      title: action === 'cancel' ? '正在取消任务…' : '正在重新提交…',
      icon: 'none',
      duration: 1200,
    })
    try {
      if (!await this._ensureOnlineForHubAction()) {
        this._setHubTaskActionPending(taskId, action, false)
        return
      }
      const response = await TaskApi.action(
        taskId,
        action,
        action === 'retry' ? `task:${taskId}:retry:${Date.now()}` : `task:${taskId}:${action}`,
      )
      if (response.code !== 0 || !response.data?.task_id) throw new Error('TASK_ACTION_FAILED')
      const nextTaskId = String(response.data.task_id || '').trim()
      this._closeHubTaskCardAfterAction(taskId, action)
      await this._persistDismissedTaskCard(taskId)
      const remaining = this._hubWorkingMessages().filter((message) => message.hubFunctionCard?.taskId !== taskId)
      const progressCards = (this.data.generationProgressCards || []).filter((card) => card.taskId !== taskId)
      if (action === 'cancel') {
        this._setMessages(remaining, { generationProgressCards: progressCards })
        await this.refreshGenerationProgressCards()
        wx.showToast({ title: '已取消任务', icon: 'none' })
        return
      }
      const record: ChatMessage = {
        role: 'ai',
        msgKey: `hub-task-retry-${taskId}-${Date.now()}`,
        content: '已重新提交任务。',
        sentAtMs: Date.now(),
      }
      this._setMessages([...remaining, record], { generationProgressCards: progressCards })
      if (nextTaskId && nextTaskId !== taskId) this._generationRestoreTaskIds.add(nextTaskId)
      await this.refreshGenerationProgressCards()
      if (nextTaskId) await this.refreshGenerationProgressTask(nextTaskId)
      wx.showToast({ title: '已重新提交任务', icon: 'none' })
    } catch {
      this._setHubTaskActionPending(taskId, action, false)
      this._requestGenerationProgressSync(taskId)
      wx.showToast({ title: action === 'retry' ? '重试未成功，请稍后再试' : '取消未成功，请稍后再试', icon: 'none' })
    } finally {
      this._hubTaskActionPending = false
      this._hubTaskActionPendingTaskId = ''
    }
  },

  onHubResultSummaryTap(e: WechatMiniprogram.TouchEvent) {
    const msgKey = String(e.currentTarget.dataset.msgKey || '').trim()
    if (!msgKey) return
    const messages = this._hubWorkingMessages()
    const idx = messages.findIndex((item) => item.msgKey === msgKey)
    if (idx < 0) return
    const expanded = messages.map((item) => item.msgKey === msgKey
      ? { ...item, hubResultCollapsed: false }
      : item)
    this._hubFullTimeline = expanded
    void this._revealHubHistoryDay(msgKey)
  },

  onHubTurnSummaryTap(e: WechatMiniprogram.TouchEvent) {
    const target = String(e.currentTarget.dataset.target || '').trim()
    if (target) void this._revealHubHistoryDay(target)
  },

  onHubPreviousRoundTap() {
    const target = String(this.data.hubPreviousRound?.scrollTargetMsgKey || '').trim()
    if (target) void this._revealHubHistoryDay(target)
  },

  _hubTopicShiftPrefix(raw: ChatMessage[], text: string, forceFollowUp = false): ChatMessage[] {
    if (!this.data.fromHub || this.data.type !== 'genie') return []
    const titles = resultTitlesFromCompletedProgress(this.data.generationProgressCards)
    const resultTitles = titles.length
      ? titles
      : stripTimeMessages(raw)
        .filter((item) => item.role === 'hub_result')
        .map((item) => String(item.hubResultCard?.title || item.content || '').trim())
        .filter(Boolean)
    const anchor = resolveClosedTurnAnchor(raw, resultTitles)
    if (!anchor || !isTopicShiftSend(text, anchor, { forceFollowUp })) return []
    const last = raw[raw.length - 1]
    if (last?.role === 'hub_turn') return []
    return [{
      role: 'hub_turn',
      msgKey: `hub-turn-${Date.now()}`,
      content: hubTurnDisplayLabel(anchor.summary),
      scrollTargetMsgKey: anchor.scrollTargetMsgKey,
      hubSummaryVariant: 'function-result',
      sentAtMs: Date.now(),
    }]
  },

  hideCompletedProgressCardAfterView(card?: GenerationProgressCard) {
    const viewKeys = completedGenerationProgressViewKeys(card)
    markCompletedProgressViewed(viewKeys)
    const currentCards = this.data.generationProgressCards || []
    const cards = card?.kind === 'skincare-cabinet'
      ? currentCards.filter((item) => (
        item.kind !== 'skincare-cabinet' ||
        (Boolean(card.taskId) && item.taskId !== card.taskId)
      ))
      : filterViewedCompletedProgressCards(currentCards)
    this.clearCabinetCompletedProgressTimer()
    this._applyProgressUi(
      cards,
      undefined,
      this._msgListHeightsDataForInputStrip(
        this.data.pendingImages.length > 0,
        cards.length > 0,
        this.data.fromHub ? this._hubProcessCardCount(cards) : 0,
      ),
    )
  },

  clearCabinetCompletedProgressTimer() {
    if (!this._cabinetCompletedProgressTimer) return
    clearTimeout(this._cabinetCompletedProgressTimer)
    this._cabinetCompletedProgressTimer = 0
  },

  scheduleCabinetCompletedProgressDismiss() {
    this.clearCabinetCompletedProgressTimer()
    const card = (this.data.generationProgressCards || [])
      .find((item) => item.kind === 'skincare-cabinet' && item.status === 'completed')
    if (!card) return
    const remainingMs = skincareCabinetCompletedPromptRemainingMs(card.updatedAt)
    if (remainingMs <= 0) {
      this.hideCompletedProgressCardAfterView(card)
      return
    }
    const taskId = card.taskId
    this._cabinetCompletedProgressTimer = setTimeout(() => {
      this._cabinetCompletedProgressTimer = 0
      const currentCard = (this.data.generationProgressCards || [])
        .find((item) => item.kind === 'skincare-cabinet' && item.status === 'completed')
      if (!currentCard || currentCard.taskId !== taskId) return
      this.hideCompletedProgressCardAfterView(currentCard)
    }, remainingMs) as unknown as number
  },

  async openCompletedCabinetProduct(card: GenerationProgressCard) {
    wx.showLoading({ title: '打开中', mask: false })
    try {
      let productId = String(card.resultId || card.reportId || '').trim()
      let inCabinet = false
      if (card.taskId) {
        // 任务 contentId 可能是 service_content 引用，使用既有映射接口取得真实产品 ID。
        const response = await SkincareCabinetApi.getResearchProduct(card.taskId)
        const mappedId = response.code === 0 ? String(response.data?.id || '').trim() : ''
        if (mappedId) productId = mappedId
        inCabinet = response.code === 0 && response.data?.inCabinet === true
      }
      if (!/^[1-9][0-9]*$/.test(productId)) throw new Error('产品结果暂不可用，请稍后重试')
      this._rememberHubCardReturn(card)
      if (inCabinet) {
        try {
          wx.setStorageSync(SKINCARE_PRODUCT_LIST_FOCUS_ID_STORAGE_KEY, productId)
          wx.setStorageSync(SKINCARE_CABINET_FOCUS_RETURN_ROUTE_STORAGE_KEY, '/pages/chat-detail/index')
        } catch (_) { /* 打不开详情时仍落在护肤柜首页 */ }
        wx.switchTab({
          url: '/pages/skincare-cabinet/index',
          success: () => this._markHubResultOpened(card),
          fail: () => {
            try {
              wx.removeStorageSync(SKINCARE_PRODUCT_LIST_FOCUS_ID_STORAGE_KEY)
              wx.removeStorageSync(SKINCARE_CABINET_FOCUS_RETURN_ROUTE_STORAGE_KEY)
            } catch (_) { /* ignore */ }
            this._forgetHubTempReturn()
            wx.showToast({ title: '打开失败，请重试', icon: 'none' })
          },
          complete: () => { this._generationProgressNavigating = false },
        })
        return
      }
      wx.navigateTo({
        url: `/pages/skincare-cabinet/product-entry/index?id=${encodeURIComponent(productId)}&from=agent`,
        success: () => this._markHubResultOpened(card),
        fail: () => {
          this._forgetHubTempReturn()
          wx.showToast({ title: '打开失败，请重试', icon: 'none' })
        },
        complete: () => { this._generationProgressNavigating = false },
      })
    } catch (error) {
      this._generationProgressNavigating = false
      wx.showToast({ title: error instanceof Error ? error.message : '打开失败，请重试', icon: 'none' })
    } finally {
      wx.hideLoading()
    }
  },

  async openCompletedSkinDiary(card?: GenerationProgressCard) {
    const resetNavigationLock = () => {
      this._generationProgressNavigating = false
    }
    wx.showLoading({ title: '打开中', mask: false })
    try {
      if (!card) throw new Error('SKIN_DIARY_CARD_MISSING')
      const taskResult = card.taskId
        ? await TaskApi.getResult(card.taskId, {
          showLoading: false,
          showError: false,
        }).then((res) => (res.code === 0 ? res.data : null)).catch(() => null)
        : null
      const detailId = await this._resolveCompletedSkinDiaryRecordId(card, taskResult)
      if (!detailId) {
        throw new Error('SKIN_DIARY_DETAIL_UNAVAILABLE')
      }
      setPendingSkinDiaryOpenRecordId(detailId)
      setNextPageTrigger('chat_detail.result_card_click', 'page.skin_diary_home')
      this._rememberHubCardReturn(card)
      wx.switchTab({
        url: '/pages/skin-diary/index',
        success: () => {
          wx.hideLoading()
          this._markHubResultOpened(card)
          markCompletedProgressViewed(completedGenerationProgressViewKeys(card))
        },
        fail: (err) => {
          takePendingSkinDiaryOpenRecordId()
          wx.hideLoading()
          this._forgetHubTempReturn()
          resetNavigationLock()
          console.error('[chat-detail][generation-progress] open skin diary failed', err)
          wx.showToast({ title: '暂时无法打开肌肤日记', icon: 'none' })
        },
      })
    } catch (err) {
      wx.hideLoading()
      resetNavigationLock()
      console.error('[chat-detail][generation-progress] open completed skin diary failed', err)
      wx.showToast({ title: '暂时无法打开肌肤日记', icon: 'none' })
    }
  },

  // 详情接口只认 render view id；卡片上的 result_id 是内容 id，两者数值会撞到别的记录上。
  async _resolveCompletedSkinDiaryRecordId(
    card: GenerationProgressCard,
    taskResult: { renderViewId?: string, contentId?: string } | null,
  ): Promise<string> {
    const renderViewId = String(taskResult?.renderViewId || '').trim()
    const expectedContentId = String(taskResult?.contentId || '').trim()
    if (renderViewId) {
      const detailRes = await SkinDiaryApi.getDetail(renderViewId, {
        showLoading: false,
        showError: false,
      })
      const detailContentId = String(detailRes.data?.contentId || '').trim()
      if (
        detailRes.code === 0 && detailRes.data &&
        (!expectedContentId || !detailContentId || detailContentId === expectedContentId)
      ) {
        return renderViewId
      }
    }

    const historyRes = await SkinDiaryApi.listHistory(
      { pageNo: 1, pageSize: 100 },
      { showLoading: false, showError: false },
    )
    if (historyRes.code !== 0) return ''
    const records = (historyRes.data?.list || [])
      .map((item) => toHistoryListItem(item))
      .filter((item): item is HistoryListItem => Boolean(item))
    const cardIds = resolveSkinDiaryDetailIds('', '', [card.resultId, card.reportId])
    const contentCandidates = expectedContentId ? [expectedContentId] : cardIds
    for (const contentId of contentCandidates) {
      const matched = records.find((record) => String(record.contentId || '').trim() === contentId)
      if (matched) return String(matched.historyRecordId)
    }
    if (expectedContentId) return ''
    for (const recordId of cardIds) {
      const matched = records.find((record) => String(record.historyRecordId) === recordId)
      if (matched) return String(matched.historyRecordId)
    }
    return ''
  },

  _skinAnalysisOpeningTaskIds: new Set<string>(),

  _markHubResultOpened(card?: { taskId?: string; cardId?: string; reportId?: string; resultId?: string } | null) {
    if (!card) return
    markHubTaskViewed(...hubResultViewKeys(card as HubFunctionCardView))
  },

  _updateHubResultCard(
    msgKey: string,
    update: (card: HubFunctionCardView) => HubFunctionCardView,
  ) {
    if (!msgKey) return
    const messages = this._hubWorkingMessages().map((message) => (
      message.msgKey === msgKey && message.hubResultCard
        ? { ...message, hubResultCard: update(message.hubResultCard) }
        : message
    ))
    const current = messages.find((message) => message.msgKey === msgKey)?.hubResultCard
    if (current) {
      const cardKey = hubResultMessageKey(current)
      this._serverHubCards = (this._serverHubCards || []).map((serverCard) => (
        serverCard.cardKind === 'result' && hubResultMessageKey(serverCard) === cardKey ? current : serverCard
      ))
    }
    this._hubFullTimeline = messages
    this._setMessages(messages, undefined, () => this._scheduleMessageListViewportSync(0))
  },

  async openCompletedSkinAnalysis(card: HubFunctionCardView, msgKey: string) {
    const taskId = String(card.taskId || '').trim()
    if (!taskId) {
      wx.showToast({ title: '暂时无法加载肤况分析', icon: 'none' })
      return
    }
    if (card.skinAnalysisExpanded) {
      this._updateHubResultCard(msgKey, (current) => ({
        ...current,
        skinAnalysisExpanded: false,
        primaryLabel: '查看',
      }))
      return
    }
    if (card.skinAnalysisDetail) {
      this._updateHubResultCard(msgKey, (current) => ({
        ...current,
        skinAnalysisExpanded: true,
        primaryLabel: '收起',
      }))
      this._markHubResultOpened(card)
      return
    }
    if (this._skinAnalysisOpeningTaskIds.has(taskId)) return
    this._skinAnalysisOpeningTaskIds.add(taskId)
    this._updateHubResultCard(msgKey, (current) => ({
      ...current,
      skinAnalysisLoading: true,
      primaryLabel: '加载中…',
    }))
    try {
      const response = await SkinAnalysisApi.getByTask(taskId)
      const detail = response.code === 0 ? response.data : null
      if (!detail) throw new Error('SKIN_ANALYSIS_UNAVAILABLE')
      this._updateHubResultCard(msgKey, (current) => ({
        ...current,
        skinAnalysisLoading: false,
        skinAnalysisExpanded: true,
        skinAnalysisDetail: {
          content: detail.content || current.body,
          results: detail.results,
          advice: detail.advice,
        },
        primaryLabel: '收起',
      }))
      this._markHubResultOpened(card)
    } catch (err) {
      console.error('[chat-detail][skin-analysis] open result failed', err)
      this._updateHubResultCard(msgKey, (current) => ({
        ...current,
        skinAnalysisLoading: false,
        primaryLabel: '查看',
      }))
      wx.showToast({ title: '暂时无法加载肤况分析', icon: 'none' })
    } finally {
      this._skinAnalysisOpeningTaskIds.delete(taskId)
    }
  },

  async openCompletedDeepReport(card?: GenerationProgressCard) {
    const resetNavigationLock = () => {
      this._generationProgressNavigating = false
    }
    wx.showLoading({ title: '打开中', mask: false })
    try {
      if (!card) throw new Error('DEEP_REPORT_CARD_MISSING')
      const taskResult = card.taskId
        ? await TaskApi.getResult(card.taskId, {
          showLoading: false,
          showError: false,
        }).then((res) => (res.code === 0 ? res.data : null)).catch(() => null)
        : null
      const candidates = uniqueDetailIds(
        resolveDeepReportDetailId(
          taskResult?.renderViewId || card.reportId || card.resultId,
          taskResult?.taskId || card.taskId,
        ),
        card.reportId,
        card.resultId,
        taskResult?.renderViewId,
        taskResult?.contentId,
      )
      let detailId = ''
      for (const candidateId of candidates) {
        const detailResp = await DeepReportApi.getReport(candidateId, {
          showLoading: false,
          showError: false,
        })
        if (detailResp.code === 0 && detailResp.data) {
          detailId = candidateId
          break
        }
      }
      if (!detailId) throw new Error('DEEP_REPORT_DETAIL_UNAVAILABLE')
      setNextPageTrigger('chat_detail.result_card_click', 'page.deep_report')
      this._rememberHubCardReturn(card)
      wx.navigateTo({
        url: `/package-report/pages/deep-report/index?reportId=${encodeURIComponent(detailId)}${this._agentReturnQuery()}`,
        success: () => {
          wx.hideLoading()
          this._markHubResultOpened(card)
          markCompletedProgressViewed(completedGenerationProgressViewKeys(card))
        },
        fail: () => {
          wx.hideLoading()
          this._forgetHubTempReturn()
          resetNavigationLock()
          wx.showToast({ title: '暂时无法打开报告', icon: 'none' })
        },
      })
    } catch (err) {
      wx.hideLoading()
      resetNavigationLock()
      console.error('[chat-detail][generation-progress] open completed deep report failed', err)
      wx.showToast({ title: '暂时无法打开报告', icon: 'none' })
    }
  },

  onGenerationProgressTap(e: WechatMiniprogram.TouchEvent) {
    const rawKind = String(e.currentTarget.dataset.kind || '')
    const msgKey = String(e.currentTarget.dataset.msgKey || '').trim()
    if (rawKind === 'skin-analysis') {
      const card = msgKey
        ? (this.data.messages || []).find((item) => item.msgKey === msgKey)?.hubResultCard
        : undefined
      if (card) void this.openCompletedSkinAnalysis(card, msgKey)
      return
    }
    const kind = rawKind as GenerationProgressKind
    if (kind !== 'deep-report' && kind !== 'skin-diary' && kind !== 'skincare-cabinet') return
    const card = this.data.fromHub
      ? this._resolveProgressCardFromTap(e)
      : (this.data.generationProgressCards || []).find((item) => item.kind === kind)
    if (!card?.interactive) return
    if (this._generationProgressNavigating) return
    trackAction('chat_detail.result_card_click', {
      value: kind === 'deep-report' ? 'deep_report' : kind === 'skin-diary' ? 'skin_diary' : 'skincare_cabinet',
    })
    this._generationProgressNavigating = true
    const resetNavigationLock = () => {
      this._generationProgressNavigating = false
    }
    this.setData({ showAttach: false })
    if (kind === 'skincare-cabinet') {
      this._rememberHubCardReturn(card)
      if (card?.status === 'completed') {
        void this.openCompletedCabinetProduct(card)
      } else if (card?.status === 'failed' || card?.status === 'cancelled') {
        wx.navigateTo({
          url: `/pages/skincare-cabinet/recognize/index${this.data.fromHub ? '?from=agent' : ''}`,
          fail: () => { this._forgetHubTempReturn(); resetNavigationLock() },
        })
      } else {
        resetNavigationLock()
        wx.showToast({ title: card?.label || '正在识别护肤品', icon: 'none' })
      }
      return
    }
    if (kind === 'deep-report' && card?.status === 'completed') {
      void this.openCompletedDeepReport(card)
      return
    }
    if (kind === 'skin-diary' && card?.status === 'completed') {
      void this.openCompletedSkinDiary(card)
      return
    }
    const reportIdQuery = kind === 'deep-report' && card?.reportId
      ? `&reportId=${encodeURIComponent(card.reportId)}`
      : ''
    setNextPageTrigger(
      'chat_detail.result_card_click',
      kind === 'deep-report'
        ? 'page.generation_progress.deep_report'
        : 'page.generation_progress.skin_diary',
    )
    this._rememberHubCardReturn(card)
    wx.navigateTo({
      url: `/pages/generation-progress/index?kind=${kind}${reportIdQuery}${this._agentReturnQuery()}`,
      fail: () => {
        this._forgetHubTempReturn()
        resetNavigationLock()
        wx.showToast({ title: '暂时无法打开进度页', icon: 'none' })
      },
    })
  },

  toggleThinking(e: WechatMiniprogram.TouchEvent) {
    const idx = e.currentTarget.dataset.idx as number
    const key = `messages[${idx}].thinkingOpen`
    this.setData({ [key]: !this.data.messages[idx].thinkingOpen })
  },

  /**
   * 是否可发送（有字或有待发图）。
   * 与 pendingImages / pendingPhotoPath 同次 setData 时 `this.data` 仍是旧值，需传入 snapshot。
   */
  computeInputCanSend(
    nextValue?: string,
    pendingImagesSnapshot?: string[],
    pendingPhotoPathSnapshot?: string | null,
  ): boolean {
    if (this.data.type === 'genie' && this.data.genieSending) return false
    const text = (nextValue != null ? nextValue : this.data.inputValue || '').trim()
    const imgs = pendingImagesSnapshot !== undefined ? pendingImagesSnapshot : this.data.pendingImages
    const photoPath =
      pendingPhotoPathSnapshot !== undefined
        ? pendingPhotoPathSnapshot || ''
        : this.data.pendingPhotoPath || ''
    const hasPendingPhoto = Boolean(photoPath) || imgs.length > 0
    if (!text && !hasPendingPhoto) return false
    if (this.data.type === 'genie' && this.data.genieChatNeedLogin) return false
    return true
  },

  onInput(e: WechatMiniprogram.TextareaInput) {
    const next = e.detail.value || ''
    this.setData({
      inputValue: next,
      inputCanSend: this.computeInputCanSend(next),
    }, () => {
      this._scheduleMessageListViewportSync(0)
    })
  },

  onStopThinking() {
    if (this.data.type !== 'genie' || !this.data.genieSending) return
    this._manualStopSending = true
    try {
      this._activeSseTask?.abort()
    } catch {
      /* ignore */
    }
    this._activeSseTask = null
    this._activeAiStream?.destroy()
    this._activeAiStream = null
    const msgs = (this.data.messages as ChatMessage[]).map((m) =>
      m.role === 'ai' && m.thinkingActive ? { ...m, thinkingActive: false } : m,
    )
    const lastAiIdx = [...msgs]
      .reverse()
      .findIndex((m) => m.role === 'ai')
    if (lastAiIdx >= 0) {
      const idx = msgs.length - 1 - lastAiIdx
      const target = msgs[idx]
      msgs[idx] = {
        ...target,
        content: String(target.content || '').trim() || '已停止思考',
        thinkingActive: false,
        showImageSseLoading: false,
      }
    }
    this.setData({
      messages: enrichAiBubbleFlags(msgs, { genieSending: false }),
      genieSending: false,
      geniePreparingRequest: false,
      genieAwaitingFirstVisibleToken: false,
      inputCanSend: this.computeInputCanSend(this.data.inputValue),
    }, () => {
      this._flushRealtimeMessageSync()
    })
  },

  onSend() {
    const text = this.data.inputValue.trim()
    if (text || this.data.pendingImages.length) this.collapsePreparation()

    if (this.data.type === 'genie') {
      if (this.data.genieChatNeedLogin) {
        wx.showToast({ title: '请先登录后再发送', icon: 'none' })
        return
      }
      if (this.data.genieSending) return
      // 当前接口每次支持一张，剩余照片保留待发送，不能静默丢弃。
      if (this.data.pendingImages.length > 0) {
        const imagePath = this.data.pendingImages[0]
        this.setData({
          pendingImages: this.data.pendingImages.slice(1),
          inputCanSend: this.computeInputCanSend(this.data.inputValue, this.data.pendingImages.slice(1)),
          ...this._msgListHeightsDataForInputStrip(this.data.pendingImages.length > 1),
        })
        void this.applySkinAnalysisFromImage(imagePath)
        return
      }
      if (!text) return
      void this.sendGenieTextMessage(text)
      return
    }

    if (!text) return

    if (this.data.type === 'report') {
      if (this.data.reportSending) return
      void this.sendReportTextMessage(text)
      return
    }

    const rawExisting = (this.data.messages as ChatMessage[]).filter((m) => m.role !== 'time')
    const messages = [
      ...rawExisting,
      {
        role: 'user' as const,
        msgType: 'text' as const,
        msgKey: `txt-${Date.now()}`,
        content: text,
        sentAtMs: Date.now(),
      },
    ]
    this.setData({
      messages: withTimeDividers(messages),
      inputValue: '',
      inputCanSend: false,
      scrollToId: this.data.fromHub ? 'msg-list-tail-anchor' : `msg-${messages.length - 1}`,
    })
    const t = this.data.type
    if (t === 'report' || t === 'device') {
      bumpChatListActivityForConversationType(t)
    }
  },

  onSendAction() {
    if (this.data.type === 'genie' && this.data.genieSending) {
      this.onStopThinking()
      return
    }
    this.onSend()
  },

  /**
   * 用户失败条「点击重试」→ 再发 /chat/message/send（Figma 1613:3324 红 ! + 点击重试，无「发送中」条）
   */
  onRetryUserMessage(e: WechatMiniprogram.Touch) {
    const ds = (e.currentTarget as { dataset?: { msgKey?: string } })?.dataset
    const k = ds?.msgKey
    if (!k || this.data.type !== 'genie') return
    if (this.data.genieSending || this._activeSseTask || this._activeAiStream) return
    const raw = (this.data.messages as ChatMessage[]).filter((m) => m.role !== 'time')
    const m = raw.find((x) => x.msgKey === k && x.role === 'user')
    if (!m || m.sendStatus !== 'failed') return
    if (m.msgType === 'image') {
      if (!m.imageUrl) return
      void this.applySkinAnalysisFromImage(m.imageUrl, m.content, { retryUserMsgKey: k })
      return
    }
    void this.sendGenieTextMessage(String(m.content || ''), {
      retryUserMsgKey: k,
      cardId: m.decisionCardId,
      optionId: m.decisionOptionId,
      idempotencyKey: m.decisionIdempotencyKey,
    })
  },

  /**
   * 魔镜精灵：POST /chat/message/send（SSE），终端/Network 可看到 wx.request
   */
  async sendGenieTextMessage(
    text: string,
    opt?: {
      retryUserMsgKey?: string
      cardId?: string
      optionId?: string
      idempotencyKey?: string
    },
  ) {
    if (!getAccessToken()) {
      wx.showToast({ title: '请先登录后再发送', icon: 'none' })
      this._hubFullTimeline = []
      this._hubWindowStartKey = ''
      this._applyProgressUi([], [], {
        genieChatNeedLogin: true,
        ...this._msgListHeightsDataForInputStrip(false, false),
      })
      this._setMessages([])
      return
    }
    if (this.data.fromHub) {
      const online = await this._ensureOnlineForHubAction()
      if (!online) return
      this._hubViewingHistory = false
      this._hubHasLeftListTop = false
      this._hubHistoryRevealBlockedUntil = Date.now() + 1200
    }
    const stripped = String(text || '').trim()
    // 用户开始新一轮后，三种“页面进入”提示都应退出首屏。结果仍保留在
    // 完整时间轴里；result_ready 只有点进详情时才标记为已读。
    if (stripped) this._dismissHubPreamble(true)
    if (!stripped) {
      this.setData({
        genieSending: false,
        genieAwaitingFirstVisibleToken: false,
        inputCanSend: this.computeInputCanSend(this.data.inputValue),
      })
      return
    }
    console.log('[chat-detail] 发送消息，调用 /chat/message/send', stripped)
    let shouldSyncGenerationProgress = isSkinDiaryGenerationIntent(stripped) ||
      isDeepReportGenerationIntent(stripped)
    sseDiag.markSend()
    this._genieLastSendAt = Date.now()
    this._manualStopSending = false
    this.setData({
      genieSending: true,
      geniePreparingRequest: true,
      genieAwaitingFirstVisibleToken: false,
      inputCanSend: false,
    })

    let userMsg: ChatMessage
    let withAiPlaceholder: ChatMessage[]
    let aiMsgKey = ''

    if (opt?.retryUserMsgKey) {
      const raw = this._hubWorkingMessages()
      const uidx = raw.findIndex((m) => m.msgKey === opt.retryUserMsgKey && m.role === 'user')
      if (uidx < 0) {
        this.setData({
          genieSending: false,
          geniePreparingRequest: false,
          genieAwaitingFirstVisibleToken: false,
          inputCanSend: this.computeInputCanSend(this.data.inputValue),
        })
        return
      }
      const u = raw[uidx]
      if (u.sendStatus !== 'failed' || u.msgType !== 'text') {
        this.setData({
          genieSending: false,
          geniePreparingRequest: false,
          genieAwaitingFirstVisibleToken: false,
          inputCanSend: this.computeInputCanSend(this.data.inputValue),
        })
        return
      }
      const { sendStatus: _rs, ...uRest } = u
      userMsg = {
        ...uRest,
        content: stripped,
        decisionCardId: opt?.cardId || u.decisionCardId,
        decisionOptionId: opt?.optionId || u.decisionOptionId,
        decisionIdempotencyKey: opt?.idempotencyKey || u.decisionIdempotencyKey,
      }
      const base = raw.map((m, i) => (i === uidx ? userMsg : m))
      const ensured = ensureAiMessageAfterUser(
        base,
        userMsg.msgKey,
        (existing) => resetAiReplyPlaceholder(existing, '…', {
          thinkingActive: false,
          showThinkingBubble: true,
        }),
      )
      withAiPlaceholder = ensured.messages
      aiMsgKey = ensured.aiMsgKey
      this._setMessages(withAiPlaceholder, {
        genieSending: true,
        genieAwaitingFirstVisibleToken: true,
      }, () => {
        this._scheduleMessageListViewportSync(0)
      })
    } else {
      userMsg = {
        role: 'user',
        msgType: 'text',
        msgKey: `txt-${Date.now()}`,
        content: stripped,
        sentAtMs: Date.now(),
        decisionCardId: opt?.cardId,
        decisionOptionId: opt?.optionId,
        decisionIdempotencyKey: opt?.idempotencyKey,
      }
      const withoutTime = this._hubWorkingMessages()
      const forceFollowUp = Boolean(opt?.cardId)
      const hubTurnPrefix = this._hubTopicShiftPrefix(withoutTime, stripped, forceFollowUp)
      const turnBase = withoutTime
      if (hubTurnPrefix[0]?.msgKey) {
        this._hubWindowStartKey = hubTurnPrefix[0].msgKey
        this._hubViewingHistory = false
      }
      const baseMessages = [
        ...turnBase,
        ...hubTurnPrefix,
        userMsg,
      ]
      const aiMsgKeyN = nextLocalAiMsgKey()
      aiMsgKey = aiMsgKeyN
      withAiPlaceholder = [
        ...baseMessages,
        {
          role: 'ai',
          msgKey: aiMsgKeyN,
          content: '…',
          showThinking: false,
          thinkingOpen: false,
          sentAtMs: Date.now(),
          showThinkingBubble: true,
        },
      ]
      this._setMessages(withAiPlaceholder, {
        inputValue: '',
        inputCanSend: false,
        genieSending: true,
        genieAwaitingFirstVisibleToken: true,
        scrollToId: 'msg-list-tail-anchor',
      })
      this._hubPersistTurns()
    }

    if (!aiMsgKey || !withAiPlaceholder.some((m) => m.role === 'ai' && m.msgKey === aiMsgKey)) {
      const ensured = ensureAiMessageAfterUser(
        withAiPlaceholder,
        userMsg.msgKey,
        (existing) => resetAiReplyPlaceholder(existing, '…', {
          thinkingActive: false,
          showThinkingBubble: true,
        }),
      )
      withAiPlaceholder = ensured.messages
      aiMsgKey = ensured.aiMsgKey
    }

    const userMsgKey = userMsg.msgKey as string
    /** 首包到达：去掉用户失败态（发送已成功） */
    const clearUserFailedAfterFirstChunk = () => {
      this._setMessages(mapPatchUserByKey(
        this._hubWorkingMessages(),
        userMsgKey,
        (m) => {
          const o: ChatMessage = { ...m }
          delete o.sendStatus
          return o
        },
        { genieSending: this.data.genieSending },
      ))
    }
    const markUserFailed = () => {
      this._setMessages(mapPatchUserByKey(
        this._hubWorkingMessages(),
        userMsgKey,
        (m) => ({ ...m, sendStatus: 'failed' as const }),
        { genieSending: false },
      ), {
        genieAwaitingFirstVisibleToken: false,
      })
    }

    let hasVisibleStreamOutput = false
    this._liveDecisionCardTimes = {}
    const stream = createAiProtocolStream({
      initialMessages: withAiPlaceholder as AiProtocolStreamMessage[],
      firstAiMsgKey: aiMsgKey,
      onChange: (next) => {
        const nextHasVisibleOutput =
          hasVisibleStreamOutput ||
          next.some((m) => m.role === 'ai' && isVisibleAiStreamContent(m.content))
        hasVisibleStreamOutput = nextHasVisibleOutput
        const display = next.map((m) => {
          if (m.role === 'ai' && !String(m.content || '').trim()) {
            return { ...m, content: '…', showThinkingBubble: !nextHasVisibleOutput }
          }
          return { ...m, showThinkingBubble: false }
        }).filter((m) =>
          !(m.role === 'ai' && nextHasVisibleOutput && !isVisibleAiStreamContent(m.content)),
        ) as ChatMessage[]
        this._setMessages(this._withServerHubCards(display), {
          genieSending: this.data.genieSending,
          genieAwaitingFirstVisibleToken: !nextHasVisibleOutput,
          scrollToId: this.data.fromHub ? 'msg-list-tail-anchor' : '',
        }, () => {
          this._scheduleMessageListViewportSync(0)
        })
      },
    })
    this._activeAiStream = stream
    let gotFirstData = false
    let gotServerCard = false
    let streamConnected = false
    const markStreamConnected = () => {
      if (streamConnected || this._isUnloading || this._manualStopSending) return
      streamConnected = true
      this._setMessages(this._hubWorkingMessages(), {
        geniePreparingRequest: false,
        genieAwaitingFirstVisibleToken: true,
        genieSending: true,
      })
    }

    try {
      const sessionId = await this.ensureGenieSessionId()
      if (this._manualStopSending) return
      if (!sessionId) {
        wx.showToast({ title: '无法创建或获取会话', icon: 'none' })
        stream.destroy()
        this._setMessages(mapPatchUserByKey(
          this._hubWorkingMessages(),
          userMsgKey,
          (m) => ({ ...m, sendStatus: 'failed' as const }),
          { genieSending: false },
        ), {
          genieSending: false,
          geniePreparingRequest: false,
          genieAwaitingFirstVisibleToken: false,
          inputCanSend: this.computeInputCanSend(this.data.inputValue),
        })
        this._activeAiStream = null
        return
      }

      this._setMessages(this._hubWorkingMessages(), {
        geniePreparingRequest: false,
        genieAwaitingFirstVisibleToken: true,
        genieSending: true,
      })
      sseDiag.markRequestStart()
      await ChatApi.sendMessageStream(
        {
          sessionId,
          messageType: 'text',
          content: stripped,
          cardId: opt?.cardId,
          optionId: opt?.optionId,
          idempotencyKey: opt?.idempotencyKey,
        },
        {
          onFirstChunk: () => {
            markStreamConnected()
          },
          onCard: (card) => {
            if (mapServerFunctionCard(card)) {
              gotServerCard = true
              markStreamConnected()
              clearUserFailedAfterFirstChunk()
            }
            this._applyServerFunctionCard(card)
          },
          onData: (chunk: string) => {
            markStreamConnected()
            this._confirmHubDecisionAfterResponse(opt?.cardId, opt?.optionId)
            if (!gotFirstData) {
              gotFirstData = true
              sseDiag.markFirstSseEvent()
              clearUserFailedAfterFirstChunk()
            }
            sseDiag.recordSseEvent('data')
            if (!sseDiag.hasFirstContentShown()) {
              const visible = chunk.replace(/^\[(CHAT|TOOL|BREAK|NEED_TOOL)\]\d*/g, '').trim()
              if (visible) sseDiag.markFirstContentShown()
            }
            stream.feed(chunk)
          },
          onTask: (task) => {
            this._activeSseTask = task
          },
          onDone: (doneData) => {
            sseDiag.markDone()
            stream.flush()
            const decisionReplay = doneData?.decision_replay === true || doneData?.decisionReplay === true
            // 有些选项请求只返回 done、没有正文 chunk；完成响应同样表示选项已提交。
            this._confirmHubDecisionAfterResponse(opt?.cardId, opt?.optionId)
            const recentAiText = this._hubWorkingMessages()
              .filter((message) => message.role === 'ai')
              .slice(-3)
              .map((message) => String(message.content || ''))
              .join('\n')
            if (isSkinDiaryProgressSubmission(recentAiText) || isDeepReportGenerationIntent(recentAiText)) {
              shouldSyncGenerationProgress = true
            }
            if (decisionReplay && !this._isUnloading) {
              clearUserFailedAfterFirstChunk()
              const withoutReplayPlaceholder = this._hubWorkingMessages()
                .filter((message) => !(
                  message.role === 'ai' &&
                  message.msgKey === aiMsgKey &&
                  !isVisibleAiStreamContent(message.content)
                ))
              this._setMessages(this._withServerHubCards(withoutReplayPlaceholder), {
                genieAwaitingFirstVisibleToken: false,
              })
            } else if (!gotFirstData && gotServerCard && !this._isUnloading) {
              this._setMessages(this._hubWorkingMessages().filter((message) => (
                message.msgKey !== aiMsgKey || isVisibleAiStreamContent(message.content)
              )), { genieAwaitingFirstVisibleToken: false })
            } else if (!gotFirstData && !this._isUnloading) {
              markUserFailed()
            }
            console.log('[chat-detail] SSE 结束')
          },
          onError: (err) => {
            if (this._isUnloading) return
            if (this._manualStopSending) return
            console.error('[chat-detail] SSE onError', err)
            if (gotServerCard) {
              clearUserFailedAfterFirstChunk()
              if (!gotFirstData) {
                this._setMessages(this._hubWorkingMessages().filter((message) => message.msgKey !== aiMsgKey), {
                  genieAwaitingFirstVisibleToken: false,
                })
              }
              this._requestGenerationProgressSync()
              return
            }
            markUserFailed()
            wx.showToast({ title: '回复失败，请重试', icon: 'none' })
          },
        },
      )
    } catch (e) {
      if (this._isUnloading) return
      if (this._manualStopSending) return
      console.error('[chat-detail] sendGenieTextMessage 异常', e)
      stream.destroy()  // 异常时立即停止打字机，避免显示残留内容
      if (gotServerCard) {
        clearUserFailedAfterFirstChunk()
        if (!gotFirstData) {
          this._setMessages(this._hubWorkingMessages().filter((message) => message.msgKey !== aiMsgKey), {
            genieAwaitingFirstVisibleToken: false,
          })
        }
        this._requestGenerationProgressSync()
        return
      }
      markUserFailed()
      const errorText = e instanceof Error ? e.message : String(e || '')
      const decisionCardInvalid = Boolean(opt?.cardId && opt?.optionId) &&
        /CARD_(?:NOT_FOUND|OPTION_INVALID)|CARD_DECISION/i.test(errorText)
      wx.showToast({
        title: decisionCardInvalid
          ? '这张决策卡已失效，请重新加载'
          : isLikelyNetworkFailure(e)
            ? '网络不可用'
            : (this.data.fromHub ? '发送失败，请重试' : '网络异常'),
        icon: 'none',
      })
    } finally {
      sseDiag.printReport()
      this._activeSseTask = null
      this._activeAiStream = null
      this._manualStopSending = false
      if (!this._isUnloading) {
        this._setMessages(this._hubWorkingMessages(), {
          genieSending: false,
          geniePreparingRequest: false,
          genieAwaitingFirstVisibleToken: false,
          inputCanSend: this.computeInputCanSend(this.data.inputValue),
        }, () => {
          this._flushRealtimeMessageSync()
        })
      }
      // 不要在 SSE 刚结束立刻拉历史：后端此时可能尚未把本轮 AI 回复落库，getHistory 仍是旧数据，
      // 会把界面覆盖成「最后一条还是旧乱码」。退出再进由 onLoad 拉取即可；若需对齐 msgId 可改延迟刷新。
      if (shouldSyncGenerationProgress) {
        this._requestGenerationProgressSync()
        this._scheduleGenerationProgressRefreshRetry()
      }
      this._flushGenerationProgressSync()
    }
  },

  // ── 深度报告对话 ──────────────────────────────────────────────────────────

  /** 加载深度报告历史消息（/deep-report/chat/init） */
  async loadDeepReportHistory() {
    try {
      const res = await DeepReportChatApi.init({ reportId: this.data.reportId })
      const { recentMessages } = res
      if (!recentMessages || recentMessages.length === 0) {
        this.setData({ historyLoading: false }, () => {
          this._scheduleMessageListViewportSync(0)
        })
        return
      }
      const messages = mapDeepReportChatHistory(recentMessages).map((m, i) => ({
        role: m.role,
        msgType: 'text' as const,
        msgKey: `hist-${i}`,
        content: m.content,
      }))
      this.setData({ messages, historyLoading: false, scrollToId: `msg-${messages.length - 1}` }, () => {
        this._scheduleMessageListViewportSync(0)
      })
    } catch (e) {
      console.error('[chat-detail][report] init 失败', e)
      this.setData({ historyLoading: false }, () => {
        this._scheduleMessageListViewportSync(0)
      })
    }
  },

  /** 发送深度报告消息并流式展示 AI 回复 */
  async sendReportTextMessage(text: string) {
    const userMsg = {
      role: 'user' as const,
      msgType: 'text' as const,
      msgKey: `txt-${Date.now()}`,
      content: text,
    }
    const aiMsgKey = `ai-${Date.now()}`
    const withPlaceholder = [
      ...this.data.messages,
      userMsg,
      { role: 'ai' as const, msgType: 'text' as const, msgKey: aiMsgKey, content: '' },
    ]
    this.setData({
      messages: withPlaceholder,
      inputValue: '',
      scrollToId: `msg-${withPlaceholder.length - 1}`,
      reportSending: true,
    })

    this._activeAiStream?.destroy()
    const protocolStream = createAiProtocolStream({
      initialMessages: withPlaceholder as AiProtocolStreamMessage[],
      firstAiMsgKey: aiMsgKey,
      onChange: (next) => {
        const messages = next as ChatMessage[]
        this.setData({
          messages,
          scrollToId: `msg-${messages.length - 1}`,
        })
      },
    })
    this._activeAiStream = protocolStream

    const showReportStreamError = (message: string) => {
      const currentReplyStartIndex = withPlaceholder.length - 1
      const hasVisibleAiContent = (this.data.messages as ChatMessage[])
        .slice(currentReplyStartIndex)
        .some((item) => item.role === 'ai' && String(item.content || '').trim())
      if (hasVisibleAiContent) return
      const messages = (this.data.messages as ChatMessage[]).map((item) =>
        item.msgKey === aiMsgKey ? { ...item, content: message } : item,
      )
      this.setData({ messages })
    }

    try {
      await DeepReportChatApi.sendMessageStream(text, { reportId: this.data.reportId }, {
        onData: (chunk) => {
          // 过滤 nanobot 工具调用明文（如 fetch_deep_report("get_latest")）
          if (/^[a-z_]+\(/.test(chunk.trim())) return
          protocolStream.feed(chunk)
        },
        onDone: () => {
          protocolStream.flush()
          this._activeAiStream = null
          this.setData({ reportSending: false })
        },
        onError: (err) => {
          console.error('[chat-detail][report] SSE error', err)
          protocolStream.destroy()
          this._activeAiStream = null
          showReportStreamError('回复出错，请重试')
          this.setData({ reportSending: false })
        },
      })
    } catch (e) {
      console.error('[chat-detail][report] sendReportTextMessage 异常', e)
      protocolStream.destroy()
      this._activeAiStream = null
      showReportStreamError('网络异常，请重试')
      this.setData({ reportSending: false })
    }
  },

  // ── end 深度报告对话 ───────────────────────────────────────────────────────

  /**
   * 优先：本地缓存 → 已有会话列表（避免无谓 create，减少失败与等待）
   * 最后才 createSession（api/chat 已把超时拉到 60s，避免默认 8s 被 ngrok 拖死）
   */
  async ensureGenieSessionId(): Promise<string | null> {
    try {
      const s = wx.getStorageSync(accountStorageKey(MOJING_CHAT_SESSION_STORAGE_KEY))
      if (typeof s === 'string' && s) {
        console.log('[chat-detail] 使用缓存 sessionId')
        return s
      }
    } catch {
      /* ignore */
    }

    console.log('[chat-detail] 拉取会话列表以复用 sessionId…')
    const listRes = await ChatApi.listSessions(
      { pageNo: 1, pageSize: 10, type: 0 },
      { showLoading: false, showError: true, auth: true },
    )
    if (listRes.code === 0 && listRes.data?.list?.length) {
      const hit = listRes.data.list.find((x) => x.sessionId)
      if (hit?.sessionId) {
        try {
          wx.setStorageSync(accountStorageKey(MOJING_CHAT_SESSION_STORAGE_KEY), hit.sessionId)
        } catch {
          /* ignore */
        }
        console.log('[chat-detail] 复用已有会话', hit.sessionId)
        return hit.sessionId
      }
    }

    console.log('[chat-detail] 无可用会话，创建新会话…')
    const createRes = await ChatApi.createSession(
      { type: 0, title: '魔镜精灵' },
      { showLoading: false, showError: true, auth: true },
    )
    if (createRes.code !== 0 || !createRes.data?.sessionId) {
      console.warn('[chat-detail] createSession 失败', createRes)
      return null
    }
    const sid = createRes.data.sessionId
    try {
      wx.setStorageSync(accountStorageKey(MOJING_CHAT_SESSION_STORAGE_KEY), sid)
    } catch {
      /* ignore */
    }
    console.log('[chat-detail] 已创建会话', sid)
    return sid
  },

  toggleAttach() {
    if (this.data.type === 'genie' && this.data.genieSending) {
      wx.showToast({ title: '魔镜正在思考，请稍候', icon: 'none' })
      return
    }
    if (this.data.type === 'genie' && this.data.genieChatNeedLogin) {
      wx.showToast({ title: '请先登录后再发送图片', icon: 'none' })
      return
    }
    this.setData({ showAttach: !this.data.showAttach })
  },

  closeAttach() {
    if (!this.data.showAttach) return
    this.setData({ showAttach: false })
  },

  onAttachPanelTap() {},

  setPendingPhoto(tempImagePath: string) {
    if (!tempImagePath || this.data.type !== 'genie') return
    const pendingImages = [...this.data.pendingImages, tempImagePath]
    this.setData({
      pendingImages,
      pendingPhotoPath: '',
      showAttach: false,
      inputCanSend: this.computeInputCanSend(this.data.inputValue, pendingImages, ''),
      ...this._msgListHeightsDataForInputStrip(pendingImages.length > 0),
    })
  },

  onRemovePendingPhoto() {
    if (this.data.pendingImages.length > 0) {
      this.setData({
        pendingImages: [],
        inputCanSend: this.computeInputCanSend(this.data.inputValue, []),
        ...this._msgListHeightsDataForInputStrip(false),
      })
      return
    }
    if (!this.data.pendingPhotoPath) return
    this.setData({
      pendingPhotoPath: '',
      inputCanSend: this.computeInputCanSend(this.data.inputValue, [], ''),
      ...this._msgListHeightsDataForInputStrip(false),
    })
  },

  /** 相机入口：走微信 `getSetting` / `authorize` / 系统授权，无自定义「唤醒」弹窗 */
  onCamera() {
    this.setData({ showAttach: false })
    wx.getSetting({
      success: (res) => {
        const auth = res.authSetting['scope.camera']
        if (auth === true) {
          this.navigateToCamera()
        } else if (auth === false) {
          wx.showModal({
            title: '相机权限已关闭',
            content: '拍摄照片需要相机权限，请前往系统设置中开启。',
            confirmText: '去设置',
            cancelText: '取消',
            success: (m) => {
              if (m.confirm) wx.openSetting()
            },
          })
        } else {
          wx.authorize({
            scope: 'scope.camera',
            success: () => this.navigateToCamera(),
            fail: () => {
              wx.showModal({
                title: '需要相机权限',
                content: '拍摄需要相机权限。若此前拒绝过，请在设置中开启「相机」。',
                confirmText: '去设置',
                cancelText: '取消',
                success: (m) => {
                  if (m.confirm) wx.openSetting()
                },
              })
            },
          })
        }
      },
      fail: () => {
        wx.authorize({
          scope: 'scope.camera',
          success: () => this.navigateToCamera(),
          fail: () => wx.showToast({ title: '需要相机权限', icon: 'none' }),
        })
      },
    })
  },

  /** 相册入口：直接调起系统选图（权限由系统处理） */
  onAlbum() {
    this.setData({ showAttach: false })
    this.pickFromAlbum()
  },

  /** 跳转相机拍摄页，监听拍照结果回调 */
  navigateToCamera() {
    wx.navigateTo({
      url: '/pages/camera/index',
      events: {
        cameraCapture: (data: { tempImagePath: string }) => {
          if (data?.tempImagePath) {
            this.setPendingPhoto(data.tempImagePath)
          }
        },
      },
    })
  },

  /** 调起系统相册选图 */
  pickFromAlbum() {
    wx.chooseMedia({
      count: 1,
      mediaType: ['image'],
      sourceType: ['album'],
      /** 仅 compressed，禁止 original，避免原图过大拖慢 upload */
      sizeType: ['compressed'],
      success: (res) => {
        const path = res.tempFiles[0]?.tempFilePath
        if (path) this.setPendingPhoto(path)
      },
      fail: (err) => {
        const msg = String(err?.errMsg || '')
        if (/cancel|取消/i.test(msg)) return
        console.warn('[chat-detail] chooseMedia fail', err)
        wx.showToast({ title: '无法选择图片，请检查相册权限', icon: 'none' })
      },
    })
  },

  /**
   * 收到拍照/选图临时路径：与 mojing-uniapp chat 一致 —— 先展示本地图 + AI 占位，再上传 OSS，
   * 再以 messageType=image 走 /chat/message/send SSE，把真实图片 URL 交给 Agent。
   * `retryUserMsgKey`：对失败的用户图片条点「点击重试」时，原地进入发送中（Figma 1613:3324）。
   */
  async applySkinAnalysisFromImage(
    tempImagePath: string,
    queryTextOverride?: string,
    opt?: { retryUserMsgKey?: string },
  ) {
    this.collapsePreparation()
    if (this.data.type !== 'genie') return
    if (this.data.genieSending) {
      wx.showToast({ title: '请等待上一条发送完成', icon: 'none' })
      return
    }
    if (!getAccessToken()) {
      wx.showToast({ title: '请先登录后再发送图片', icon: 'none' })
      return
    }
    if (this.data.fromHub) {
      const online = await this._ensureOnlineForHubAction()
      if (!online) return
      this._hubViewingHistory = false
      this._hubHasLeftListTop = false
      this._hubHistoryRevealBlockedUntil = Date.now() + 1200
    }
    // 图片也是一次正式发送，不能让进入态前置卡继续占据新轮首屏。
    this._dismissHubPreamble(true)

    this._genieLastSendAt = Date.now()
    this._manualStopSending = false
    this.setData({
      genieSending: true,
      geniePreparingRequest: true,
      genieAwaitingFirstVisibleToken: false,
      inputCanSend: false,
    })

    const queryText = queryTextOverride != null ? String(queryTextOverride).trim() : this.data.inputValue.trim()
    /** 压缩 + upload 完成前 */
    const IMAGE_PRE_UPLOAD = '正在上传照片，请稍候...'
    /** upload 成功且已发起 send，等待 SSE 首包 */
    const IMAGE_SSE_BRIDGE = '收到你的照片啦！魔镜正在为你深度检测肤况...'
    const MAX_IMAGE_SSE_ATTEMPTS = 2

    let fileToUpload: string
    let userMsg: ChatMessage
    let withAiPlaceholder: ChatMessage[]
    let aiMsgKey = ''

    if (opt?.retryUserMsgKey) {
      const raw0 = this._hubWorkingMessages()
      const uix = raw0.findIndex(
        (m) => m.msgKey === opt.retryUserMsgKey && m.role === 'user',
      )
      if (uix < 0) {
        this.setData({
          genieSending: false,
          geniePreparingRequest: false,
          genieAwaitingFirstVisibleToken: false,
          inputCanSend: this.computeInputCanSend(this.data.inputValue),
        })
        return
      }
      const u0 = raw0[uix]
      if (u0.sendStatus !== 'failed' || u0.msgType !== 'image' || !u0.imageUrl) {
        this.setData({
          genieSending: false,
          geniePreparingRequest: false,
          genieAwaitingFirstVisibleToken: false,
          inputCanSend: this.computeInputCanSend(this.data.inputValue),
        })
        return
      }
      fileToUpload = u0.imageUrl
      try {
        fileToUpload = await compressImageForChatUpload(u0.imageUrl)
      } catch (e) {
        console.warn('[chat-detail] 重试 compress 失败，用原图路径', e)
      }
      if (this._manualStopSending) return
      const { sendStatus: _s1, ...u0Rest } = u0
      userMsg = { ...u0Rest, imageUrl: fileToUpload, content: queryText || u0.content, imageProcess: 'recognizing' }
      const base = raw0.map((m, i) => (i === uix ? userMsg : m))
      const ensured = ensureAiMessageAfterUser(
        base,
        userMsg.msgKey,
        (existing) => resetAiReplyPlaceholder(existing, IMAGE_PRE_UPLOAD, {
          showImageSseLoading: false,
        }),
      )
      withAiPlaceholder = ensured.messages
      aiMsgKey = ensured.aiMsgKey
      this._setMessages(withAiPlaceholder, { genieSending: true })
    } else {
      fileToUpload = tempImagePath
      try {
        fileToUpload = await compressImageForChatUpload(tempImagePath)
      } catch (e) {
        console.warn('[chat-detail] compressImage 链失败，使用原临时路径', e)
      }
      if (this._manualStopSending) return

      userMsg = {
        role: 'user',
        msgType: 'image',
        msgKey: `img-${Date.now()}`,
        imageUrl: fileToUpload,
        content: queryText || '',
        sentAtMs: Date.now(),
        imageProcess: 'uploading',
      }
      const withoutTime = this._hubWorkingMessages()
      // 新图片不是对结果卡的隐式操作；若上一轮已由结果卡结束，应和文本
      // 新需求一样创建明确轮次边界。
      const hubTurnPrefix = this._hubTopicShiftPrefix(
        withoutTime,
        queryText || '上传新的照片',
      )
      const turnBase = withoutTime
      if (hubTurnPrefix[0]?.msgKey) {
        this._hubWindowStartKey = hubTurnPrefix[0].msgKey
        this._hubViewingHistory = false
      }
      const baseMessages = [
        ...turnBase,
        ...hubTurnPrefix,
        userMsg,
      ]
      const newAiKey = nextLocalAiMsgKey()
      aiMsgKey = newAiKey
      withAiPlaceholder = [
        ...baseMessages,
        {
          role: 'ai',
          msgKey: newAiKey,
          content: IMAGE_PRE_UPLOAD,
          showThinking: false,
          thinkingOpen: false,
          showImageSseLoading: false,
          sentAtMs: Date.now(),
        },
      ]
      this._setMessages(withAiPlaceholder, {
        scrollToId: 'msg-list-tail-anchor',
        genieSending: true,
        ...(queryText ? { inputValue: '', inputCanSend: false } : {}),
      })
      this._hubPersistTurns()
    }

    if (!aiMsgKey || !withAiPlaceholder.some((m) => m.role === 'ai' && m.msgKey === aiMsgKey)) {
      const ensured = ensureAiMessageAfterUser(
        withAiPlaceholder,
        userMsg.msgKey,
        (existing) => resetAiReplyPlaceholder(existing, IMAGE_PRE_UPLOAD, {
          showImageSseLoading: false,
        }),
      )
      withAiPlaceholder = ensured.messages
      aiMsgKey = ensured.aiMsgKey
    }

    const userKey = userMsg.msgKey as string
    let uploadedPhotoUrl = ''
    const markUserImageFailed = () => {
      this._setMessages(mapPatchUserByKey(
        this._hubWorkingMessages(),
        userKey,
        (m) => ({ ...m, sendStatus: 'failed' as const, imageProcess: 'failed' as const }),
        { genieSending: false },
      ))
    }
    const clearUserImageAfterSse = () => {
      this._setMessages(mapPatchUserByKey(
        this._hubWorkingMessages(),
        userKey,
        (m) => {
          const o: ChatMessage = { ...m, imageProcess: 'sent' }
          delete o.sendStatus
          return o
        },
        { genieSending: this.data.genieSending },
      ))
    }

    const stream = createAiProtocolStream({
      initialMessages: withAiPlaceholder as AiProtocolStreamMessage[],
      firstAiMsgKey: aiMsgKey,
      onChange: (next) => {
        const display = next.map((m) => {
          if (m.msgKey === userKey && uploadedPhotoUrl) {
            const current = this._hubWorkingMessages().find((item) => item.msgKey === userKey)
            return { ...m, ...current, imageUrl: uploadedPhotoUrl }
          }
          if (m.role === 'ai' && !String(m.content || '').trim()) {
            return {
              ...m,
              content: '…',
              showImageSseLoading: false,
            }
          }
          return m
        }) as ChatMessage[]
        this._setMessages(this._withServerHubCards(display), {
          genieSending: this.data.genieSending,
          scrollToId: this.data.fromHub ? 'msg-list-tail-anchor' : '',
        })
      },
    })
    this._activeAiStream = stream

    const GENERIC_BUBBLE = '发送失败，请重试'
    const UPLOAD_FAIL_TOAST = '图片上传失败，请稍后再试'

    const setAiBubble = (text: string) => {
      this._setMessages(this._hubWorkingMessages().map((m) =>
        m.msgKey === aiMsgKey
          ? { ...m, content: text, showImageSseLoading: false }
          : m,
      ) as ChatMessage[])
    }

    const patchAiImageUi = (patch: Partial<ChatMessage>) => {
      this._setMessages(this._hubWorkingMessages().map((m) =>
        m.msgKey === aiMsgKey ? { ...m, ...patch } : m,
      ) as ChatMessage[])
    }

    try {
      const sessionId = await this.ensureGenieSessionId()
      if (this._manualStopSending) return
      if (!sessionId) {
        wx.showToast({ title: '无法创建或获取会话', icon: 'none' })
        markUserImageFailed()
        setAiBubble(GENERIC_BUBBLE)
        return
      }

      let uploadRes: ApiResponse<ChatImageUploadRespVO>
      try {
        uploadRes = await ChatApi.uploadImage({ filePath: fileToUpload, sessionId })
      } catch (uploadErr) {
        console.error('[chat-detail] uploadImage 异常（多为 HTTP 非 2xx 或 HTML 响应）', uploadErr)
        const hint =
          uploadErr instanceof Error && /未登录/.test(uploadErr.message)
            ? uploadErr.message
            : UPLOAD_FAIL_TOAST
        wx.showToast({ title: hint, icon: 'none' })
        markUserImageFailed()
        setAiBubble(GENERIC_BUBBLE)
        return
      }

      const remoteImageUrl = pickUploadedImageUrl(uploadRes.data)
      if (this._manualStopSending) return
      console.log('[chat-detail] uploadImage 响应摘要', {
        code: uploadRes.code,
        msg: uploadRes.msg,
        hasData: !!uploadRes.data,
        remoteImageUrlLength: remoteImageUrl.length,
        remoteImageUrlPreview: remoteImageUrl ? `${remoteImageUrl.slice(0, 120)}${remoteImageUrl.length > 120 ? '…' : ''}` : '(empty)',
      })
      if (uploadRes.code !== 0 || !remoteImageUrl) {
        wx.showToast({ title: UPLOAD_FAIL_TOAST, icon: 'none' })
        markUserImageFailed()
        setAiBubble(GENERIC_BUBBLE)
        return
      }

      const sendPayload: ChatAgentMessageSendReqVO = {
        sessionId,
        messageType: 'image',
        content: queryText,
        mediaAssetId: uploadRes.data?.fileId,
        imageUrl: remoteImageUrl,
      }
      uploadedPhotoUrl = remoteImageUrl
      this._setMessages(this._hubWorkingMessages().map((message) => message.msgKey === userKey
        ? { ...message, imageUrl: remoteImageUrl, imageProcess: 'recognizing' as const }
        : message))
      assertSafeImageSendPayload(sendPayload, fileToUpload)
      logSendMessageStreamPayload(sendPayload, '图片多模态')

      patchAiImageUi({
        content: IMAGE_SSE_BRIDGE,
        showImageSseLoading: true,
      })
      this.setData({
        geniePreparingRequest: false,
        genieAwaitingFirstVisibleToken: true,
      })

      const delay = (ms: number) => new Promise<void>((r) => setTimeout(r, ms))

      for (let attempt = 1; attempt <= MAX_IMAGE_SSE_ATTEMPTS; attempt++) {
        let receivedChunk = false
        let sseFirstData = true
        try {
          await ChatApi.sendMessageStream(sendPayload, {
            onCard: (raw) => {
              const card = mapServerFunctionCard(raw)
              if (card) {
                receivedChunk = true
                this._setMessages(this._hubWorkingMessages().map((message) => message.msgKey === userKey
                  ? { ...message, photoTaskId: card.taskId || message.photoTaskId,
                    photoDecisionId: card.cardKind === 'decision' ? card.cardId : message.photoDecisionId }
                  : message))
              }
              this._applyServerFunctionCard(raw)
            },
            onFirstChunk: () => {
              this.setData({
                geniePreparingRequest: false,
                genieAwaitingFirstVisibleToken: true,
              })
            },
            onData: (chunk: string) => {
              receivedChunk = true
              if (sseFirstData) {
                sseFirstData = false
                this.setData({
                  geniePreparingRequest: false,
                  genieAwaitingFirstVisibleToken: false,
                })
                clearUserImageAfterSse()
                patchAiImageUi({ showImageSseLoading: false })
              }
              stream.feed(chunk)
            },
            onTask: (task) => {
              this._activeSseTask = task
            },
            onDone: () => {
              stream.flush()
              clearUserImageAfterSse()
              if (sseFirstData && receivedChunk) {
                this._setMessages(this._hubWorkingMessages().filter((message) => message.msgKey !== aiMsgKey))
              }
            },
            onError: (err) => {
              if (this._manualStopSending) return
              console.error('[chat-detail] 图片消息 SSE onError', err)
              if (receivedChunk) {
                clearUserImageAfterSse()
                if (sseFirstData) {
                  this._setMessages(this._hubWorkingMessages().filter((message) => message.msgKey !== aiMsgKey))
                }
                this._requestGenerationProgressSync()
                return
              }
              markUserImageFailed()
            },
          })
          break
        } catch (sendErr) {
          console.error('[chat-detail] sendMessageStream 异常', sendErr, 'attempt', attempt)
          if (receivedChunk) {
            clearUserImageAfterSse()
            if (sseFirstData) {
              this._setMessages(this._hubWorkingMessages().filter((message) => message.msgKey !== aiMsgKey))
            }
            this._requestGenerationProgressSync()
            break
          }
          const canRetry = attempt < MAX_IMAGE_SSE_ATTEMPTS && !receivedChunk
          if (canRetry) {
            stream.reset()
            patchAiImageUi({
              content: IMAGE_SSE_BRIDGE,
              showImageSseLoading: true,
            })
            wx.showToast({
              title: '连接不稳定，正在自动重试…',
              icon: 'none',
              duration: 2000,
            })
            await delay(1800)
            continue
          }
          wx.showToast({
            title: '分析中断，请检查网络或稍后重试',
            icon: 'none',
          })
          markUserImageFailed()
          setAiBubble(GENERIC_BUBBLE)
          return
        }
      }
    } catch (e) {
      if (this._manualStopSending) return
      console.error('[chat-detail] applySkinAnalysisFromImage', e)
      markUserImageFailed()
      stream.destroy()  // 异常时立即停止打字机
      wx.showToast({ title: '发送失败，请稍后重试', icon: 'none' })
      setAiBubble(GENERIC_BUBBLE)
    } finally {
      this._activeSseTask = null
      this._activeAiStream = null
      this._manualStopSending = false
      this._setMessages(this._hubWorkingMessages(), {
        genieSending: false,
        geniePreparingRequest: false,
        genieAwaitingFirstVisibleToken: false,
        inputCanSend: this.computeInputCanSend(this.data.inputValue),
      }, () => {
        this._flushRealtimeMessageSync()
      })
    }
  },

  onMore() {
    if (this.data.type === 'report') {
      this.setData({ showMenu: !this.data.showMenu })
    } else if (this.data.type === 'device') {
      this.setData({ showDeviceList: !this.data.showDeviceList })
    }
  },

  /** 分享（占位，图标 Figma 360:3303） */
  onShare() {},

  closeMenu() {
    this.setData({ showMenu: false })
  },

  goHistory() {
    this.setData({ showMenu: false })
    wx.navigateTo({ url: '/pages/report-history/index' })
  },

  handleOpenHistory() {
    wx.navigateTo({ url: '/package-report/pages/deep-report-history/index' })
  },

  goFullReport() {
    wx.navigateTo({ url: '/package-report/pages/deep-report/index' })
  },

  handleAddImage() {
    if (this.data.type === 'genie' && this.data.genieSending) {
      wx.showToast({ title: '魔镜正在思考，请稍候', icon: 'none' })
      return
    }
    if (this.data.genieSending || this.data.genieChatNeedLogin) return
    wx.chooseMedia({
      count: 1,
      mediaType: ['image'],
      sourceType: ['album', 'camera'],
      sizeType: ['compressed'],
      success: (res) => {
        const paths = res.tempFiles.map((f) => f.tempFilePath).filter(Boolean)
        if (paths.length) {
          const pendingImages = [...this.data.pendingImages, ...paths]
          this.setData({
            pendingImages,
            inputCanSend: this.computeInputCanSend(this.data.inputValue, pendingImages),
            ...this._msgListHeightsDataForInputStrip(pendingImages.length > 0),
          })
        }
      },
      fail: (err) => {
        const msg = String((err as { errMsg?: string })?.errMsg || '')
        if (/cancel|取消/i.test(msg)) return
        wx.showToast({ title: '无法选择图片', icon: 'none' })
      },
    })
  },

  handleRemoveImage(e: WechatMiniprogram.TouchEvent) {
    const idx = e.currentTarget.dataset.index as number
    const pendingImages = this.data.pendingImages.filter((_, i) => i !== idx)
    this.setData({
      pendingImages,
      inputCanSend: this.computeInputCanSend(this.data.inputValue, pendingImages),
      ...this._msgListHeightsDataForInputStrip(pendingImages.length > 0),
    })
  },

  onStopSend() {
    this.setData({ genieSending: false, genieAwaitingFirstVisibleToken: false })
  },

  closeDeviceList() {
    this.setData({ showDeviceList: false })
  },

  noopDeviceSheet() {},

  onDeviceConnect(e: WechatMiniprogram.TouchEvent) {
    const id = e.currentTarget.dataset.id as string
    wx.showToast({ title: id === 'newmirror' ? '连接新魔镜…' : '连接', icon: 'none' })
  },

  /** 与 pages/device-manage 一致：进入魔镜详情（name + deviceId） */
  goDeviceDetail(e: WechatMiniprogram.TouchEvent) {
    const name = e.currentTarget.dataset.name as string | undefined
    const deviceId = Number(e.currentTarget.dataset.deviceId)
    if (!name || Number.isNaN(deviceId)) {
      wx.showToast({ title: '缺少设备信息', icon: 'none' })
      return
    }
    this.setData({ showDeviceList: false })
    wx.navigateTo({
      url: `/pages/device-detail/index?name=${name}&deviceId=${deviceId}`,
    })
  },

  goReport() {
    trackAction('chat_detail.analysis_card_click', { value: 'deep_report' })
    setNextPageTrigger('chat_detail.analysis_card_click', 'page.chat_detail.report')
    wx.navigateTo({ url: '/pages/chat-session/index?type=report' })
  },

  onChatPhotoLoad(e: WechatMiniprogram.CustomEvent<{ width: number; height: number }>) {
    const src = String(e.currentTarget.dataset.src || '')
    const { width, height } = e.detail
    if (!src || !(width > 0 && height > 0) || this.data.photoSizes[src]) return
    const scale = Math.min(216 / width, 240 / height, 1)
    this.setData({ photoSizes: { ...this.data.photoSizes, [src]: {
      width: Math.max(1, Math.round(width * scale)), height: Math.max(1, Math.round(height * scale)),
    } } })
  },

  toggleChatPhoto(e: WechatMiniprogram.TouchEvent) {
    const key = String(e.currentTarget.dataset.msgKey || '')
    const message = this.data.messages.find((item) => item.msgKey === key)
    if (!key || !message?.imageUrl) return
    this._photoCompactOverrides[key] = !message.photoCompact
    this._publishHubMessages(this._hubWorkingMessages(), { scrollToId: '' })
  },

  previewImage(e: WechatMiniprogram.TouchEvent) {
    const src = e.currentTarget.dataset.src as string | undefined
    if (!src) return
    if (this.data.fromHub) {
      wx.previewImage({ current: src, urls: [src] })
      return
    }
    this._previewOpenToken = src
    wx.getImageInfo({
      src,
      success: (info) => {
        if (this._previewOpenToken !== src) return
        const w = typeof info.width === 'number' ? info.width : 0
        const h = typeof info.height === 'number' ? info.height : 0
        const layout = this.buildPreviewLayoutStyles(w, h)
        if (!layout) {
          this.setData({
            showImagePreview: true,
            previewImageSrc: src,
            previewFrameStyle: '',
            previewImgStyle: '',
          })
          return
        }
        this.setData({
          showImagePreview: true,
          previewImageSrc: src,
          previewImgStyle: layout.previewImgStyle,
          previewFrameStyle: layout.previewFrameStyle,
        })
      },
      fail: () => {
        if (this._previewOpenToken !== src) return
        this.setData({
          showImagePreview: true,
          previewImageSrc: src,
          previewFrameStyle: '',
          previewImgStyle: '',
        })
      },
    })
  },

  closeImagePreview() {
    this._previewOpenToken = ''
    this.setData({
      showImagePreview: false,
      previewImageSrc: '',
      previewFrameStyle: '',
      previewImgStyle: '',
    })
  },

  onPreviewImageLoad(e: WechatMiniprogram.CustomEvent<{ width: number; height: number }>) {
    if (!this.data.showImagePreview) return
    if (this.data.previewImgStyle) return
    const d = e.detail
    const nw = typeof d.width === 'number' ? d.width : 0
    const nh = typeof d.height === 'number' ? d.height : 0
    const layout = this.buildPreviewLayoutStyles(nw, nh)
    if (!layout) return
    this.setData(layout)
  },

  /**
   * 按图片原始宽高在可视区内等比缩放（不放大），相框紧贴内容（含 2px 内边距 + 2px 描边）。
   */
  buildPreviewLayoutStyles(
    naturalW: number,
    naturalH: number,
  ): { previewImgStyle: string; previewFrameStyle: string } | null {
    if (!naturalW || !naturalH) return null
    const win = wx.getSystemInfoSync()
    const sw = typeof win.windowWidth === 'number' && win.windowWidth > 0 ? win.windowWidth : 375
    const sh = typeof win.windowHeight === 'number' && win.windowHeight > 0 ? win.windowHeight : 667
    const maxW = Math.max(80, sw - 48)
    const closeGapPx = (28 * sw) / 750
    const closeBtn = 44
    const verticalSlack = 56
    const maxH = Math.max(80, sh - closeGapPx - closeBtn - verticalSlack)

    let rw = naturalW
    let rh = naturalH
    const scale = Math.min(maxW / rw, maxH / rh, 1)
    rw = Math.max(1, Math.floor(rw * scale))
    rh = Math.max(1, Math.floor(rh * scale))

    const FRAME_INSET = 8
    const ow = rw + FRAME_INSET
    const oh = rh + FRAME_INSET

    return {
      previewImgStyle: `width:${rw}px;height:${rh}px`,
      previewFrameStyle: `width:${ow}px;height:${oh}px`,
    }
  },

  /** 点击图片区域不穿透关闭（遮罩单独关闭） */
  onPreviewContentCatch() {},
})
}
