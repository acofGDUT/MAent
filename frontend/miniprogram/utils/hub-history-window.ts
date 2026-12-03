/** Display windows use local calendar days, independently of API page sizes. */
export function historyDayStart(ms?: number): number {
  if (!ms || !Number.isFinite(ms)) return 0
  const date = new Date(ms)
  return new Date(date.getFullYear(), date.getMonth(), date.getDate()).getTime()
}

export function previousHistoryDay(messages: Array<{ sentAtMs?: number }>, before: number): number {
  return messages.reduce((latest, message) => {
    const day = historyDayStart(message.sentAtMs)
    return day && day < before ? Math.max(latest, day) : latest
  }, 0)
}

/** 从已展开的那天起到现在。只藏更早的，不裁掉后面的对话。无时间的结果卡不跟进每一屏。 */
export function historyWindow<T extends { sentAtMs?: number; role?: string }>(messages: T[], start: number): T[] {
  return messages.filter((message) => {
    const ts = Number(message.sentAtMs) || 0
    if (ts >= start) return true
    if (!ts && message.role !== 'hub_result') return true
    return false
  })
}
