import type { ChatMessageVO } from '../api/chat'
import { splitChatHistoryAiToBubbleTexts } from './ai-protocol-stream'

function isUserMessage(m: ChatMessageVO): boolean {
  return (m.senderType || '') === 'user'
}

export const MOJING_GENIE_LAST_READ_MESSAGE_ID_KEY = 'mojing-genie-last-read-message-id'

export function getGenieLastReadMessageId(): string {
  try {
    const s = wx.getStorageSync(MOJING_GENIE_LAST_READ_MESSAGE_ID_KEY)
    return typeof s === 'string' && s ? s : ''
  } catch {
    return ''
  }
}

export function setGenieLastReadMessageId(messageId: string) {
  if (!messageId) return
  try {
    wx.setStorageSync(MOJING_GENIE_LAST_READ_MESSAGE_ID_KEY, messageId)
  } catch {
    /* ignore */
  }
}

/**
 * rawDesc：GET /chat/history 返回的列表，sendTime 倒序，[0] 为最新一条。
 * lastReadId：用户上次在魔镜精灵会话页已读到的最新消息 messageId。
 *
 * 未读只统计 **精灵（非 user）** 的新消息：自己刚发出去的用户消息不应算未读、也不应驱动角标。
 */
export function computeGenieUnread(
  rawDesc: ChatMessageVO[],
  lastReadId: string,
): { unread: boolean; unreadCount: number } {
  const list = rawDesc || []
  if (!list.length) {
    return { unread: false, unreadCount: 0 }
  }

  const countAiBubbles = (rows: ChatMessageVO[]) => {
    let total = 0
    for (const m of rows) {
      if (isUserMessage(m)) continue
      const bubbles = splitChatHistoryAiToBubbleTexts(m.content || '', m.messageType)
      total += bubbles.length || 1
    }
    return Math.min(99, total)
  }

  if (!lastReadId) {
    const n = countAiBubbles(list)
    return { unread: n > 0, unreadCount: n }
  }

  const k = list.findIndex((m) => m.messageId === lastReadId)
  if (k < 0) {
    const n = countAiBubbles(list)
    return { unread: n > 0, unreadCount: n }
  }
  const newerThanRead = list.slice(0, k)
  const unreadCount = countAiBubbles(newerThanRead)
  return { unread: unreadCount > 0, unreadCount }
}
