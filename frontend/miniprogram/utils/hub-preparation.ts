export interface PreparationMemory {
  skin?: boolean
  product?: boolean
  seen?: boolean
  finished?: boolean
}

export interface PreparationState {
  skin: boolean
  product: boolean
  count: number
  expanded: boolean
}

const ESTABLISHED_ROLES = new Set(['user', 'ai', 'analysis', 'hub_turn', 'hub_card', 'hub_result'])

/** Hub already has real conversation content — the user is past first-time onboarding. */
export function isEstablishedHubUser(messages: Array<{ role?: string }> | null | undefined): boolean {
  if (!messages?.length) return false
  return messages.some((item) => ESTABLISHED_ROLES.has(String(item.role || '')))
}

/**
 * Show the two-step onboarding card only while the user is still a newcomer.
 * Completing both milestones on first sight, or already chatting in hub, must not
 * keep the "基础准备完成" block on screen.
 */
export function resolvePreparation(
  saved: PreparationMemory,
  skinRecord: boolean,
  productRecord: boolean,
  expanded?: boolean,
  establishedUser = false,
): PreparationState | null {
  if (saved.finished) return null
  const skin = Boolean(saved.skin || skinRecord)
  const product = Boolean(saved.product || productRecord)
  const count = Number(skin) + Number(product)
  if (count === 2 && (!saved.seen || establishedUser)) return null
  return { skin, product, count, expanded: count === 2 || (expanded ?? !saved.seen) }
}
