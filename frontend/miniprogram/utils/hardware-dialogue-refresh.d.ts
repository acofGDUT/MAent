export interface LatestRequestGuard {
  begin(): number
  isLatest(requestId: number): boolean
  invalidate(): void
}

export function createLatestRequestGuard(): LatestRequestGuard

export interface PendingHardwareTurn {
  userText?: string
  assistantText?: string
  startedAt?: number
}

export function isTempHardwareKey(key?: string): boolean

export function upsertHardwareHistoryMessages(
  screenMessages: Array<{ role?: string; msgKey?: string }>,
  historyMessages: Array<{ role?: string; msgKey?: string }>,
  knownHardwareKeys?: Set<string> | string[],
): {
  messages: Array<{ role?: string; msgKey?: string }>
  hardwareKeys: Set<string>
}

export function historyContainsPendingTurn(
  messages: Array<{ role?: string; content?: string; sentAtMs?: number }>,
  pendingTurn?: PendingHardwareTurn | null,
): boolean

export function shouldApplyHardwareHistory(input: {
  ok: boolean
  sessionFound: boolean
  awaitingPersistence: boolean
  hasTemporaryMessages: boolean
  messageCount: number
  pendingTurnMatched?: boolean
}): boolean
