export type ExternalTaskProgressKind = 'deep-report' | 'skin-diary' | 'skincare-cabinet'

const STAGE_TARGETS: Record<ExternalTaskProgressKind, Record<string, number>> = {
  'skin-diary': {
    task_created: 5,
    preparing: 15,
    diary_analysis: 25,
    model_input: 35,
    focus_summary: 45,
    routine_generation: 70,
    model_output: 85,
    content_finalize: 95,
  },
  'deep-report': {
    task_created: 5,
    image_analysis: 25,
    langgraph_attempt: 35,
    kimi_fallback: 35,
    profile_merge: 45,
    langgraph_completed: 70,
    kimi_fallback_completed: 70,
    deep_content: 75,
    result_parsed: 85,
    care_plan: 90,
    formatting: 94,
    writing_result: 95,
  },
  'skincare-cabinet': {
    accepted: 10,
    product_recognition: 45,
    postgres_content_writing: 85,
    backend_product_written: 85,
  },
}

const UNKNOWN_PROGRESS_TARGETS: Record<ExternalTaskProgressKind, number> = {
  'skin-diary': 15,
  'deep-report': 35,
  'skincare-cabinet': 10,
}

/** model_input waits on the model with no further stage events, so the bar may drift past 35. */
const SKIN_DIARY_WAITING_CEILING: Record<string, number> = {
  model_input: 92,
}

let skinDiaryChasePhase = 0

export function externalTaskProgressTarget(
  kind: ExternalTaskProgressKind,
  stageCode?: string,
  status?: string,
): number {
  const normalizedStatus = String(status || '').trim()
  if (normalizedStatus === 'completed') return 100
  if (normalizedStatus === 'failed' || normalizedStatus === 'cancelled') return 0
  if (normalizedStatus === 'requested') return 2
  if (normalizedStatus === 'accepted') return kind === 'skincare-cabinet' ? 10 : 5

  const normalizedStage = String(stageCode || '').trim()
  return STAGE_TARGETS[kind][normalizedStage] || UNKNOWN_PROGRESS_TARGETS[kind]
}

export function externalTaskProgressCeiling(
  kind: ExternalTaskProgressKind,
  stageCode?: string,
  status?: string,
): number {
  const normalizedStatus = String(status || '').trim()
  if (normalizedStatus === 'completed') return 100
  if (normalizedStatus === 'failed' || normalizedStatus === 'cancelled') return 0
  const floor = externalTaskProgressTarget(kind, stageCode, status)
  if (floor >= 100 || floor <= 0) return floor
  const waiting = kind === 'skin-diary'
    ? SKIN_DIARY_WAITING_CEILING[String(stageCode || '').trim()]
    : undefined
  return Math.min(99, Math.max(floor, waiting || floor))
}

/** Larger gaps move faster. The last stretch advances on every third call so it does not freeze. */
export function externalTaskProgressChaseStep(current: number, ceiling: number): number {
  const gap = Math.round(ceiling) - Math.round(current)
  if (gap <= 0) return 0
  if (gap > 36) return 2
  if (gap > 16) return 1
  skinDiaryChasePhase += 1
  return skinDiaryChasePhase % 3 === 0 ? 1 : 0
}
