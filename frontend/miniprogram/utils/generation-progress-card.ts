export type GenerationProgressCardKind = 'deep-report' | 'skin-diary' | 'skincare-cabinet'

export const SKINCARE_CABINET_COMPLETED_PROMPT_VISIBLE_MS = 8 * 1000

export function skincareCabinetCompletedPromptRemainingMs(
  updatedAt?: string,
  now = Date.now(),
): number {
  const updatedAtMs = Date.parse(String(updatedAt || ''))
  if (!Number.isFinite(updatedAtMs)) return SKINCARE_CABINET_COMPLETED_PROMPT_VISIBLE_MS
  const ageMs = Math.max(0, now - updatedAtMs)
  return Math.max(0, SKINCARE_CABINET_COMPLETED_PROMPT_VISIBLE_MS - ageMs)
}

interface GenerationProgressCardPresentation {
  title: string
  interactive: boolean
}

const DEFAULT_TITLES: Record<GenerationProgressCardKind, string> = {
  'deep-report': '深度报告',
  'skin-diary': '肌肤日记',
  'skincare-cabinet': '护肤品识别',
}

type GenerationProgressPageKind = 'deep-report' | 'skin-diary'

const DEFAULT_PROGRESS_PAGE_TITLES: Record<GenerationProgressPageKind, string> = {
  'deep-report': '深度报告',
  'skin-diary': '今日肌肤日记',
}

const PROGRESS_MESSAGE_TRANSLATIONS: Array<[RegExp, Record<GenerationProgressPageKind, string> | string]> = [
  [/^task (?:created|requested)$/i, '任务已创建'],
  [/^task accepted$/i, '任务已受理'],
  [/^skin diary model input prepared$/i, '肌肤日记生成信息已准备完成'],
  [/^deep research model input prepared$/i, '深度报告生成信息已准备完成'],
  [/^model input prepared$/i, {
    'deep-report': '深度报告生成信息已准备完成',
    'skin-diary': '肌肤日记生成信息已准备完成',
  }],
  [/^image analysis(?: completed| complete)?$/i, '肌肤图片分析'],
  [/^profile (?:merge|integration)(?: completed| complete)?$/i, '用户画像整合'],
  [/^deep content generation$/i, '深层内容生成'],
  [/^care plan generation$/i, '护理方案生成'],
  [/^(?:report )?formatting$/i, '报告排版'],
  [/^(?:daily )?(?:skin )?status analysis$/i, '当日状态分析'],
  [/^focus (?:summary|整理)$/i, '关注点整理'],
  [/^(?:skin care|skincare) routine generation$/i, '护肤路径生成'],
  [/^(?:diary )?content finali[sz](?:e|ation)$/i, '日记内容整理'],
]

function hasChineseText(value: string): boolean {
  return /[\u3400-\u9fff]/.test(value)
}

function hasEnglishText(value: string): boolean {
  return /[A-Za-z]/.test(value)
}

export function localizeGenerationProgressTitle(
  kind: GenerationProgressPageKind,
  rawTitle?: string,
): string {
  const title = String(rawTitle || '').trim()
  if (!title || hasEnglishText(title)) return DEFAULT_PROGRESS_PAGE_TITLES[kind]
  return title
}

export function localizeGenerationProgressStatus(
  rawStatusLabel: string | undefined,
  fallback: string,
): string {
  const status = String(rawStatusLabel || '').trim()
  if (!status) return fallback
  if (hasChineseText(status) || !hasEnglishText(status)) return status

  const normalized = status.toLowerCase().replace(/[\s-]+/g, '_')
  const translations: Record<string, string> = {
    requested: '等待生成',
    pending: '等待生成',
    queued: '等待生成',
    accepted: '已受理',
    progress: '生成中',
    in_progress: '生成中',
    processing: '生成中',
    running: '生成中',
    generating: '生成中',
    completed: '已完成',
    complete: '已完成',
    done: '已完成',
    success: '已完成',
    succeeded: '已完成',
    failed: '生成失败',
    failure: '生成失败',
    error: '生成失败',
    cancelled: '已取消',
    canceled: '已取消',
  }
  return translations[normalized] || fallback
}

export function localizeGenerationProgressMessage(
  kind: GenerationProgressPageKind,
  rawMessage: string | undefined,
  fallback: string,
): string {
  const message = String(rawMessage || '').trim()
  if (!message) return fallback
  if (hasChineseText(message) || !hasEnglishText(message)) return message

  for (const [pattern, translation] of PROGRESS_MESSAGE_TRANSLATIONS) {
    if (!pattern.test(message)) continue
    return typeof translation === 'string' ? translation : translation[kind]
  }
  return fallback
}

export function getGenerationProgressCardPresentation(
  kind: GenerationProgressCardKind,
  rawTitle?: string,
): GenerationProgressCardPresentation {
  const title = String(rawTitle || '').trim()
  const isServiceTechnicalTitle =
    (kind === 'deep-report' && /^DeepResearch task$/i.test(title)) ||
    (kind === 'skincare-cabinet' && /^SkinVault task$/i.test(title))

  if (kind === 'skin-diary' || isServiceTechnicalTitle) {
    return { title: DEFAULT_TITLES[kind], interactive: true }
  }

  return {
    title: title || DEFAULT_TITLES[kind],
    interactive: true,
  }
}

export function uniqueDetailIds(...values: Array<string | number | null | undefined>): string[] {
  const out: string[] = []
  const seen = new Set<string>()
  for (const value of values) {
    const id = String(value || '').trim()
    if (!id || seen.has(id)) continue
    seen.add(id)
    out.push(id)
  }
  return out
}

export function resolveSkinDiaryDetailId(
  renderViewId?: string,
  contentId?: string,
): string {
  return resolveSkinDiaryDetailIds(renderViewId, contentId)[0] || ''
}

export function resolveSkinDiaryDetailIds(
  renderViewId?: string,
  contentId?: string,
  extraIds?: Array<string | number | null | undefined>,
): string[] {
  // Current diary pages are render-view based. Keep contentId as a fallback for
  // older clusters and mixed-version rollouts where only service contents exist.
  return uniqueDetailIds(renderViewId, contentId, ...(extraIds || []))
}

export function resolveDeepReportDetailId(
  renderViewId?: string,
  taskId?: string,
): string {
  return String(taskId || '').trim() ||
    String(renderViewId || '').trim()
}
