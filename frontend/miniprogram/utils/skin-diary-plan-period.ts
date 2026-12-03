export type SkinDiaryPlanTab = 'morning' | 'evening'

export function currentSkinDiaryPlanTab(now = new Date()): SkinDiaryPlanTab {
  return now.getHours() < 12 ? 'morning' : 'evening'
}

export function chooseSkinDiaryPlanTab(
  morningSteps: unknown[] | null | undefined,
  eveningSteps: unknown[] | null | undefined,
  preferred = currentSkinDiaryPlanTab(),
): SkinDiaryPlanTab {
  const hasMorningSteps = Array.isArray(morningSteps) && morningSteps.length > 0
  const hasEveningSteps = Array.isArray(eveningSteps) && eveningSteps.length > 0

  if (!hasMorningSteps && !hasEveningSteps) return preferred
  if (preferred === 'morning' && hasMorningSteps) return 'morning'
  if (preferred === 'evening' && hasEveningSteps) return 'evening'
  if (hasMorningSteps) return 'morning'
  return 'evening'
}
