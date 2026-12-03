/**
 * 镜端会话结束后，小程序首次打开 Agent 页时展示的承接摘要。
 *
 * 这里仅归纳已有的会话记录；肤况结论仍由已完成的检测任务提供，避免
 * 把对话文本猜成检测结果。
 */
export interface HardwareDialogueHandoffMessage {
  senderType?: string
  messageType?: string
  content?: string
}

export interface HardwareDialogueHandoff {
  sessionId: string
  title: string
  preview: string
  activityMs: number
  timeLabel: string
  roundLabel: string
}

export const HUB_HARDWARE_HANDOFF_MSG_PREFIX = 'hub-hardware-handoff:'

export function hardwareDialogueHandoffMsgKey(sessionId: string): string {
  return `${HUB_HARDWARE_HANDOFF_MSG_PREFIX}${String(sessionId || '').trim()}`
}

export function isHardwareDialogueHandoffMsgKey(msgKey?: string): boolean {
  return String(msgKey || '').startsWith(HUB_HARDWARE_HANDOFF_MSG_PREFIX)
}

function formatClock(ms: number): string {
  const date = new Date(ms)
  const hour = String(date.getHours()).padStart(2, '0')
  const minute = String(date.getMinutes()).padStart(2, '0')
  return `${hour}:${minute}`
}

function hasSkinDiscussion(messages: HardwareDialogueHandoffMessage[], preview: string): boolean {
  const text = [...messages.map((item) => String(item.content || '')), preview].join(' ')
  return messages.some((item) => item.messageType === 'image')
    || /拍照|检测|分析|肤况|皮肤|泛红|痘痘|闭口/.test(text)
}

/** 只承接已经由镜端助手回复完毕的一轮，避免把仍在说话的会话误报成完成。 */
export function buildHardwareDialogueHandoff(input: {
  sessionId: string
  preview: string
  activityMs: number
  messages: HardwareDialogueHandoffMessage[]
}): HardwareDialogueHandoff | null {
  const sessionId = String(input.sessionId || '').trim()
  const preview = String(input.preview || '').trim()
  const messages = Array.isArray(input.messages) ? input.messages : []
  const last = messages[messages.length - 1]
  if (!sessionId || !preview || !Number.isFinite(input.activityMs) || input.activityMs <= 0) return null
  if (last && String(last.senderType || '').trim() !== 'assistant') return null

  const rounds = messages.filter((item) => (
    String(item.senderType || '').trim() === 'user'
      && String(item.messageType || 'text').trim() === 'text'
      && Boolean(String(item.content || '').trim())
  )).length
  const skinDiscussion = hasSkinDiscussion(messages, preview)
  return {
    sessionId,
    title: skinDiscussion ? '完成拍照并讨论肤况' : '完成一轮镜端对话',
    preview,
    activityMs: input.activityMs,
    timeLabel: formatClock(input.activityMs),
    // 镜端用户文本均来自语音识别后的转写，因此这里才使用“有效语音”。
    roundLabel: `${Math.max(1, rounds)}轮有效语音`,
  }
}
