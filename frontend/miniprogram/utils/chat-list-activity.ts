/**
 * 首页对话列表排序用：各入口「最后活跃时间」本地缓存（与 pages/chat/index 一致）。
 * 仅应在会话内产生真实互动时更新，勿在「仅点开列表项」时写入。
 */
export const CHAT_CONVERSATION_LAST_ACTIVITY_MS_KEY = 'chat_conversation_last_activity_ms'

export const CHAT_LIST_ROW_ID = {
  genie: 1,
  report: 2,
  device: 3,
  skinDiary: 4,
} as const

export function readChatConversationActivityMap(): Record<string, number> {
  try {
    const raw = wx.getStorageSync(CHAT_CONVERSATION_LAST_ACTIVITY_MS_KEY)
    return raw && typeof raw === 'object' ? (raw as Record<string, number>) : {}
  } catch {
    return {}
  }
}

export function persistChatConversationActivity(rowId: number, ms: number = Date.now()) {
  const o = readChatConversationActivityMap()
  o[String(rowId)] = ms
  try {
    wx.setStorageSync(CHAT_CONVERSATION_LAST_ACTIVITY_MS_KEY, o)
  } catch {
    /* ignore */
  }
}

/** 深度报告 / 设备管理 / 肌肤日记 在子页内发生对话后调用，用于首页排序与时间展示 */
export function bumpChatListActivityForConversationType(
  type: 'report' | 'device' | 'skin-diary',
  ms: number = Date.now(),
) {
  const rowId =
    type === 'report'
      ? CHAT_LIST_ROW_ID.report
      : type === 'device'
        ? CHAT_LIST_ROW_ID.device
        : CHAT_LIST_ROW_ID.skinDiary
  persistChatConversationActivity(rowId, ms)
}
