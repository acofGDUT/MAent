import request, { type ApiResponse } from '../utils/request'

type AnyRecord = Record<string, unknown>

export interface RealtimeTokenData {
  token: string
  userId: string
  channels: string[]
  expiresAt: string
}

function asRecord(value: unknown): AnyRecord {
  return value && typeof value === 'object' && !Array.isArray(value)
    ? value as AnyRecord
    : {}
}

function stringValue(value: unknown): string {
  if (value === undefined || value === null) return ''
  return String(value).trim()
}

function normalizeTokenResponse(resp: ApiResponse<unknown>): ApiResponse<RealtimeTokenData> {
  const root = asRecord(resp.data)
  const result = Object.keys(asRecord(root.result)).length > 0 ? asRecord(root.result) : root
  return {
    ...resp,
    data: {
      token: stringValue(result.token),
      userId: stringValue(result.user_id || result.userId),
      channels: Array.isArray(result.channels)
        ? result.channels.map(stringValue).filter(Boolean)
        : [],
      expiresAt: stringValue(result.expires_at || result.expiresAt),
    },
  }
}

export const RealtimeApi = {
  getToken(customChannels: string[] = []) {
    return request<unknown>({
      url: '/mojing/realtime/token',
      method: 'POST',
      data: { channels: customChannels },
      custom: { showLoading: false, showError: false, auth: true },
    }).then(normalizeTokenResponse)
  },
}

export default RealtimeApi
