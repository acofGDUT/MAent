import request, { type RequestCustom } from '../utils/request'

export interface SkinAnalysisResultItem {
  label: string
  value: string
  color: string
}

export interface SkinAnalysisDetailRespVO {
  analysisId: string
  content: string
  cardIntro: string
  results: SkinAnalysisResultItem[]
  advice: string
}

function record(value: unknown): Record<string, unknown> {
  return value && typeof value === 'object' && !Array.isArray(value)
    ? value as Record<string, unknown>
    : {}
}

function text(value: unknown): string {
  return String(value || '').trim()
}

function normalizeDetail(value: unknown): SkinAnalysisDetailRespVO | null {
  if (!value || typeof value !== 'object') return null
  const raw = record(value)
  const results = Array.isArray(raw.results)
    ? raw.results.map((item) => {
      const row = record(item)
      return {
        label: text(row.label),
        value: text(row.value),
        color: text(row.color),
      }
    }).filter((item) => item.label || item.value)
    : []
  return {
    analysisId: text(raw.analysisId || raw.analysis_id),
    content: text(raw.content || raw.summary),
    cardIntro: text(raw.cardIntro || raw.card_intro),
    results,
    advice: text(raw.advice || raw.suggestion),
  }
}

const silentRequest: Partial<RequestCustom> = {
  showLoading: false,
  showSuccess: false,
  showError: false,
}

export const SkinAnalysisApi = {
  /** GET /mojing/skin-analyses/by-task/{taskId} */
  getByTask(taskId: string, custom?: Partial<RequestCustom>) {
    return request<unknown>({
      url: `/mojing/skin-analyses/by-task/${encodeURIComponent(taskId)}`,
      method: 'GET',
      custom: { ...silentRequest, ...(custom || {}) },
    }).then((resp) => ({
      ...resp,
      data: normalizeDetail(resp.data),
    }))
  },
}

export default SkinAnalysisApi
