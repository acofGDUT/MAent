import type { HardwareDialogueSegment } from '../api/chat'

export const HARDWARE_IDLE_MS = 2 * 60 * 60 * 1000
export const HARDWARE_SEGMENT_KEY_PREFIX = 'hardware-segment:'

export function isHardwarePresentationMessage(message: { msgKey?: string }): boolean {
  const key = String(message.msgKey || '')
  return /^(agent-message:|agent-media:|hw-turn-|hw-stream-|hw-bubble-|hw-user-|hub-hardware-handoff:|hardware-segment:)/.test(key)
}

/** Visible live turn and hidden history are disjoint, even inside an open segment. */
export function hardwareSegmentHistoryView(segment: HardwareDialogueSegment, liveTurnId = '') {
  const excludeLive = Boolean(liveTurnId && segment.latestTurnId === liveTurnId)
  return {
    segmentId: segment.segmentId,
    sessionId: segment.sessionId,
    startedAt: segment.startedAt,
    endedAt: excludeLive ? segment.previousEndedAt : segment.endedAt,
    roundCount: excludeLive ? segment.previousRoundCount : segment.roundCount,
    messageCount: excludeLive ? segment.previousMessageCount : segment.messageCount,
    preview: excludeLive ? segment.previousPreview : segment.preview,
  }
}

export function formatHardwareSegmentTime(start: string, end: string, compact = false): string {
  const a = new Date(start), b = new Date(end)
  if (!Number.isFinite(a.getTime()) || !Number.isFinite(b.getTime())) return ''
  const clock = (d: Date) => `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
  if (compact) return clock(a)
  const day = (d: Date) => `${d.getMonth() + 1}月${d.getDate()}日`
  return `${day(a)} ${clock(a)}—${a.toDateString() === b.toDateString() ? '' : `${day(b)} `}${clock(b)}`
}

/** Collapse the live turn at the idle deadline; reopening already starts collapsed. */
export function shouldCollapseHardwareLive(lastActivityMs: number, nowMs: number, streaming: boolean): boolean {
  return !streaming && lastActivityMs > 0 && nowMs - lastActivityMs >= HARDWARE_IDLE_MS
}
