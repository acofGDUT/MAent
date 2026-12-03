import { splitChatHistoryAiToBubbleTexts } from './ai-protocol-stream'

export interface DeepReportChatHistoryItem {
  role: string
  content: string
}

export interface DeepReportChatBubble {
  role: 'user' | 'ai'
  content: string
}

/**
 * HotGo 历史消息按最新优先返回；深度报告页面按时间正序展示。
 * AI 消息继续遵守主对话的协议边界，把 [BREAK]/[TOOL] 拆成独立气泡。
 */
export function mapDeepReportChatHistory(
  messages: DeepReportChatHistoryItem[],
): DeepReportChatBubble[] {
  return [...messages].reverse().reduce<DeepReportChatBubble[]>((bubbles, message) => {
    if (message.role === 'user') {
      const content = String(message.content || '').trim()
      if (content) bubbles.push({ role: 'user', content })
      return bubbles
    }
    splitChatHistoryAiToBubbleTexts(message.content || '', 'text')
      .forEach((content) => bubbles.push({ role: 'ai', content }))
    return bubbles
  }, [])
}
