/**
 * 将后端 sendTime（字符串 / 时间戳 / 少数 Jackson 数组形态）转为可解析的时间戳（ms）
 */
export function parseSendTimeToMs(input: unknown): number | null {
  if (input == null) return null
  if (typeof input === 'number' && Number.isFinite(input)) {
    return input < 1e12 ? Math.round(input * 1000) : Math.round(input)
  }
  if (typeof input === 'string') {
    const s = input.trim()
    if (!s) return null
    const d = new Date(s.includes('T') ? s : s.replace(/-/g, '/'))
    const t = d.getTime()
    return Number.isNaN(t) ? null : t
  }
  if (Array.isArray(input) && input.length >= 3) {
    const y = Number(input[0])
    const mo = Number(input[1])
    const day = Number(input[2])
    const h = Number(input[3] ?? 0)
    const mi = Number(input[4] ?? 0)
    const sec = Number(input[5] ?? 0)
    if (![y, mo, day].every((n) => Number.isFinite(n))) return null
    const d = new Date(y, mo - 1, day, h, mi, sec)
    const t = d.getTime()
    return Number.isNaN(t) ? null : t
  }
  return null
}

/**
 * 对话列表右侧时间展示（与微信类似：当天 HH:mm、昨天、本周周几、更早 M-D）
 * 支持字符串 / 数字时间戳 / 数组形态 sendTime。
 */
export function formatChatListTime(input?: unknown): string {
  const ms = parseSendTimeToMs(input)
  if (ms == null) return ''

  const d = new Date(ms)
  if (Number.isNaN(d.getTime())) return ''

  const now = new Date()
  const pad = (n: number) => (n < 10 ? `0${n}` : `${n}`)
  const sameDay = (a: Date, b: Date) =>
    a.getFullYear() === b.getFullYear() &&
    a.getMonth() === b.getMonth() &&
    a.getDate() === b.getDate()

  const yesterday = new Date(now)
  yesterday.setDate(yesterday.getDate() - 1)

  if (sameDay(d, now)) {
    return `${pad(d.getHours())}:${pad(d.getMinutes())}`
  }
  if (sameDay(d, yesterday)) {
    return '昨天'
  }
  const diffMs = now.getTime() - d.getTime()
  const diffDays = Math.floor(diffMs / 86400000)
  if (diffDays >= 0 && diffDays < 7) {
    const weeks = ['日', '一', '二', '三', '四', '五', '六']
    return `周${weeks[d.getDay()]}`
  }
  return `${d.getMonth() + 1}-${pad(d.getDate())}`
}
