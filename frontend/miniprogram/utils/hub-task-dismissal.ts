/** 关闭只影响本账号、本会话内的失败/取消任务卡，不隐藏结果或新任务。 */
interface DismissibleTaskCard {
  cardKind?: string
  taskId?: string
  cardId?: string
  failed?: boolean
  status?: string
}

const memory = new Map<string, Set<string>>()

function scopeKey(accountId: string, sessionId: string): string {
  return accountId && sessionId
    ? `hub_dismissed_tasks_v1:${encodeURIComponent(accountId)}:${encodeURIComponent(sessionId)}`
    : ''
}

function identity(card?: DismissibleTaskCard): string {
  if (!card || (card.cardKind && card.cardKind !== 'task')) return ''
  if (!card.failed && card.status !== 'failed' && card.status !== 'cancelled') return ''
  const taskId = String(card.taskId || '').trim()
  const cardId = String(card.cardId || '').trim()
  return taskId ? `task:${taskId}` : cardId ? `card:${cardId}` : ''
}

function dismissedIds(scope: string): Set<string> {
  let ids = memory.get(scope)
  if (!ids) {
    ids = new Set<string>()
    memory.set(scope, ids)
  }
  try {
    const stored = wx.getStorageSync(scope)
    if (Array.isArray(stored)) stored.forEach((id) => {
      if (typeof id === 'string' && id) ids!.add(id)
    })
  } catch { /* 本轮仍使用内存记录。 */ }
  return ids
}

export function isDismissedTaskCard(accountId: string, sessionId: string, card?: DismissibleTaskCard): boolean {
  const scope = scopeKey(accountId, sessionId)
  const id = identity(card)
  return Boolean(scope && id && dismissedIds(scope).has(id))
}

export function dismissTaskCard(accountId: string, sessionId: string, card: DismissibleTaskCard): void {
  const scope = scopeKey(accountId, sessionId)
  const id = identity(card)
  if (!scope || !id) return
  const ids = dismissedIds(scope)
  ids.add(id)
  try { wx.setStorageSync(scope, [...ids]) } catch { /* 本轮关闭仍然有效。 */ }
}
