import request from '../utils/request'
import type { BehaviorBatchResult, BehaviorEvent } from '../utils/behavior-tracker-core'

interface BehaviorBatchResponse {
  result?: BehaviorBatchResult
  accepted_count?: number
  duplicate_count?: number
  rejected?: BehaviorBatchResult['rejected']
}

export async function uploadBehaviorEvents(events: BehaviorEvent[]): Promise<BehaviorBatchResult> {
  const response = await request<BehaviorBatchResponse>({
    url: '/v1/app-events/batch',
    method: 'POST',
    data: { events },
    custom: {
      auth: true,
      isToken: true,
      showLoading: false,
      showError: false,
      showSuccess: false,
      refreshOnAuthFailure: false,
    },
  })
  if (response.code !== 0) {
    throw new Error(response.msg || response.message || 'BEHAVIOR_EVENT_UPLOAD_FAILED')
  }
  const data = response.data?.result || response.data || {}
  return {
    accepted_count: Number(data.accepted_count || 0),
    duplicate_count: Number(data.duplicate_count || 0),
    rejected: data.rejected,
  }
}
