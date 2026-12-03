import request, { type ApiResponse, type RequestCustom } from '../utils/request'

type AnyRecord = Record<string, unknown>

export interface PairingSessionData {
  pairingSessionId: string
  pairingToken?: string
  userId: string
  deviceId: string
  status: PairingSessionStatus
  expiresAt: string
  startedAt: string
  wifiSentAt: string
  deviceRegisteredAt: string
  mqttOnlineAt: string
  activatedAt: string
  boundAt: string
  completedAt: string
  cancelledAt: string
  failedAt: string
  lastErrorCode: string
  lastErrorMessage: string
}

export interface DeviceBindData {
  bindingId: string
  deviceId: string
  bound: boolean
  isPrimary: boolean
  boundAt: string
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

function booleanValue(value: unknown): boolean {
  return value === true || value === 1 || value === '1' || value === 'true'
}

function unwrapResult(value: unknown): AnyRecord {
  const root = asRecord(value)
  const result = asRecord(root.result)
  return Object.keys(result).length > 0 ? result : root
}

function normalizePairingSession(resp: ApiResponse<unknown>): ApiResponse<PairingSessionData> {
  const result = unwrapResult(resp.data)
  return {
    ...resp,
    data: {
      pairingSessionId: stringValue(result.pairing_session_id),
      pairingToken: stringValue(result.pairing_token) || undefined,
      userId: stringValue(result.user_id),
      deviceId: stringValue(result.device_id),
      status: stringValue(result.status) as PairingSessionStatus,
      expiresAt: stringValue(result.expires_at),
      startedAt: stringValue(result.started_at),
      wifiSentAt: stringValue(result.wifi_sent_at),
      deviceRegisteredAt: stringValue(result.device_registered_at),
      mqttOnlineAt: stringValue(result.mqtt_online_at),
      activatedAt: stringValue(result.activated_at),
      boundAt: stringValue(result.bound_at),
      completedAt: stringValue(result.completed_at),
      cancelledAt: stringValue(result.cancelled_at),
      failedAt: stringValue(result.failed_at),
      lastErrorCode: stringValue(result.last_error_code),
      lastErrorMessage: stringValue(result.last_error_message),
    },
  }
}

function normalizeBind(resp: ApiResponse<unknown>): ApiResponse<DeviceBindData> {
  const result = unwrapResult(resp.data)
  return {
    ...resp,
    data: {
      bindingId: stringValue(result.binding_id),
      deviceId: stringValue(result.device_id),
      bound: booleanValue(result.bound),
      isPrimary: booleanValue(result.is_primary),
      boundAt: stringValue(result.bound_at),
    },
  }
}

const quietCustom: Partial<RequestCustom> = {
  showLoading: false,
  showError: false,
  showSuccess: false,
}

export const PairingApi = {
  create(
    input: string | { deviceHint?: string; operationType?: 'initial' | 'reconfigure'; deviceId?: string } = '',
    custom?: Partial<RequestCustom>,
  ) {
    const payload = typeof input === 'string'
      ? (input ? { device_hint: input } : {})
      : {
        ...(input.deviceHint ? { device_hint: input.deviceHint } : {}),
        ...(input.operationType ? { operation_type: input.operationType } : {}),
        ...(input.deviceId ? { device_id: input.deviceId } : {}),
      }
    return request<unknown>({
      url: '/mojing/device-pairing/sessions',
      method: 'POST',
      data: payload,
      custom: { ...quietCustom, ...custom },
    }).then(normalizePairingSession)
  },

  get(sessionId: string, custom?: Partial<RequestCustom>) {
    return request<unknown>({
      url: `/mojing/device-pairing/sessions/${encodeURIComponent(sessionId)}`,
      method: 'GET',
      custom: { ...quietCustom, ...custom },
    }).then(normalizePairingSession)
  },

  confirmWifiSent(sessionId: string, custom?: Partial<RequestCustom>) {
    return request<unknown>({
      url: `/mojing/device-pairing/sessions/${encodeURIComponent(sessionId)}/wifi-sent`,
      method: 'POST',
      data: {},
      custom: { ...quietCustom, ...custom },
    }).then(normalizePairingSession)
  },

  cancel(sessionId: string, custom?: Partial<RequestCustom>) {
    return request<unknown>({
      url: `/mojing/device-pairing/sessions/${encodeURIComponent(sessionId)}/cancel`,
      method: 'POST',
      data: {},
      custom: { ...quietCustom, ...custom },
    }).then(normalizePairingSession)
  },

  bindDevice(deviceId: string, alias = '', custom?: Partial<RequestCustom>) {
    return request<unknown>({
      url: `/mojing/devices/${encodeURIComponent(deviceId)}/bind`,
      method: 'POST',
      data: alias ? { alias } : {},
      custom: { ...quietCustom, ...custom },
    }).then(normalizeBind)
  },
}

export default PairingApi
