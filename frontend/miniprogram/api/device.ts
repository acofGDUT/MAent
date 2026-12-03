/**
 * 设备 API —— 对齐 AppDeviceController（@RequestMapping("/device")）
 * 完整路径：HTTP_BASE_URL + HTTP_API_PATH + /device/...
 * 使用 miniprogram/utils/request.ts
 */

import request, { type ApiResponse, type RequestCustom } from '../utils/request'

type AnyRecord = Record<string, unknown>

const DEVICE_ID_ALIAS_STORAGE_KEY = 'mojing_hotgo_device_id_aliases'
const DEVICE_CODE_ALIAS_STORAGE_KEY = 'mojing_hotgo_device_code_aliases'
const COMMAND_DEVICE_ALIAS_STORAGE_KEY = 'mojing_hotgo_command_device_aliases'

function asRecord(value: unknown): AnyRecord {
  return value && typeof value === 'object' && !Array.isArray(value)
    ? value as AnyRecord
    : {}
}

function unwrapHotGoResult(value: unknown): AnyRecord {
  const root = asRecord(value)
  const result = asRecord(root.result)
  return Object.keys(result).length > 0 ? result : root
}

function readStorageMap(key: string): Record<string, string> {
  try {
    const raw = wx.getStorageSync(key)
    return raw && typeof raw === 'object' && !Array.isArray(raw)
      ? raw as Record<string, string>
      : {}
  } catch {
    return {}
  }
}

function writeStorageMap(key: string, map: Record<string, string>): void {
  try {
    wx.setStorageSync(key, map)
  } catch {
    /* ignore */
  }
}

function stringValue(value: unknown): string {
  if (value === undefined || value === null) return ''
  return String(value).trim()
}

function numberValue(value: unknown): number | undefined {
  if (value === undefined || value === null || value === '') return undefined
  const n = Number(value)
  return Number.isFinite(n) ? n : undefined
}

function booleanValue(value: unknown): boolean {
  if (value === true || value === 1) return true
  const normalized = stringValue(value).toLowerCase()
  return normalized === 'true' || normalized === '1' || normalized === 'yes'
}

function hashDeviceId(raw: string): number {
  let h = 2166136261
  for (let i = 0; i < raw.length; i++) {
    h ^= raw.charCodeAt(i)
    h = Math.imul(h, 16777619)
  }
  return Math.abs(h >>> 0) || 1
}

function rememberDeviceAliases(frontendId: number, backendId: string, deviceCode?: string): void {
  const idMap = readStorageMap(DEVICE_ID_ALIAS_STORAGE_KEY)
  idMap[String(frontendId)] = backendId
  writeStorageMap(DEVICE_ID_ALIAS_STORAGE_KEY, idMap)
  if (deviceCode) {
    const codeMap = readStorageMap(DEVICE_CODE_ALIAS_STORAGE_KEY)
    codeMap[deviceCode] = backendId
    writeStorageMap(DEVICE_CODE_ALIAS_STORAGE_KEY, codeMap)
  }
}

function frontendDeviceId(raw: unknown, deviceCode?: string): number {
  const backendId = stringValue(raw)
  const numeric = numberValue(backendId)
  const id = numeric && numeric > 0 ? numeric : hashDeviceId(backendId)
  if (backendId) {
    rememberDeviceAliases(id, backendId, deviceCode)
  }
  return id
}

function backendDeviceId(deviceId: number | string): string {
  const id = stringValue(deviceId)
  const idMap = readStorageMap(DEVICE_ID_ALIAS_STORAGE_KEY)
  return idMap[id] || id
}

function rememberCommandDevice(commandId: string, deviceId: number | string): void {
  if (!commandId) return
  const map = readStorageMap(COMMAND_DEVICE_ALIAS_STORAGE_KEY)
  map[commandId] = String(deviceId)
  writeStorageMap(COMMAND_DEVICE_ALIAS_STORAGE_KEY, map)
}

function commandDeviceId(commandId: string): string {
  const map = readStorageMap(COMMAND_DEVICE_ALIAS_STORAGE_KEY)
  return map[commandId] || ''
}

// ---------------------------------------------------------------------------
// Request VO（与后端 Java 字段名一致）
// ---------------------------------------------------------------------------

export interface DeviceControlReq {
  deviceId: number
  command: string
  params?: Record<string, unknown>
}

export interface VolumeControlReq {
  deviceId: number
  /** 音量百分比 0–100（/volume/set） */
  percentage?: number
  /** 调整步长 1–100（/volume/up、/volume/down），默认由调用方传，旧前端默认 10 */
  step?: number
}

export interface CapturePhotoReq {
  deviceId: number
  uploadUrl: string
  quality?: string
}

export interface LightControlReq {
  deviceId: number
  /** /light/color-temp */
  colorTempMode?: string
  /** /light/preset */
  presetMode?: string
  /** /light/brightness/set */
  brightness?: number
  /** /light/brightness/up|down */
  step?: number
}

export interface TestDeviceControlReq {
  deviceCode: string
  command: string
  params?: Record<string, unknown>
}

// ---------------------------------------------------------------------------
// Response（节选常用字段，与 VO 对齐）
// ---------------------------------------------------------------------------

export interface DeviceListItem {
  /** HotGo 真实 UUID；解绑等路径参数必须直接使用它。 */
  backendDeviceId: string
  deviceId: number
  deviceName?: string
  deviceCode?: string
  status?: number
  batteryLevel?: number
  signalStrength?: number
  firmwareVersion?: string
  lastConnectTime?: string
  mqttStatus?: number
  lastMqttMessageTime?: string
  bindAt?: string
  isPrimary?: boolean
}

export interface DeviceStatusData {
  deviceId: number
  deviceName?: string
  status?: number
  batteryLevel?: number
  signalStrength?: number
  firmwareVersion?: string
  lastConnectTime?: string
  mqttStatus?: number
  lastMqttMessageTime?: string
}

export type DeviceUnbindHardwareCleanupStatus =
  | 'ack_success'
  | 'completed'
  | 'pending'
  | 'ack_failed'
  | 'timeout'
  | 'publish_failed'
  | 'not_sent'
  | 'interrupted'
  | 'unknown'

export interface DeviceUnbindData {
  deviceId: string
  bound: boolean
  unbindCommandId: string
  hardwareCleanupStatus: DeviceUnbindHardwareCleanupStatus
  deviceTokensRevoked: number
  mqttCredentialsRevoked: number
  mqttProviderRevoked: boolean
}

export interface DeviceCommandSubmitData {
  accepted: boolean
  commandId: string
  status: 'sent'
}

export interface DeviceCommandStatusData {
  commandId: string
  deviceId: number
  command: string
  status: 'created' | 'accepted' | 'published' | 'sent' | 'executing' | 'publish_failed' | 'ack_success' | 'ack_failed' | 'timeout' | 'unknown'
  errorMsg?: string
  /** 兼容后端未来扩展：命令参数快照（可能是对象或 JSON 字符串） */
  paramsJson?: Record<string, unknown> | string
  /** 兼容部分网关字段命名 */
  params?: Record<string, unknown> | string
  /** 兼容其他返回命名 */
  payload?: Record<string, unknown> | string
  sentAt?: string
  ackedAt?: string
}

const defaultDeviceCustom: Partial<RequestCustom> = {
  showLoading: true,
  loadingMsg: '加载中',
}

function normalizeOnlineStatus(value: unknown): number {
  const s = stringValue(value)
  return s === 'online' || s === 'connected' ? 1 : 0
}

function normalizeMqttStatus(value: unknown): number {
  const s = stringValue(value)
  return s === 'connected' || s === 'online' ? 1 : 0
}

function normalizeDeviceListItem(raw: unknown): DeviceListItem {
  const item = asRecord(raw)
  const runtime = asRecord(item.runtime)
  const deviceCode = stringValue(item.device_code || item.deviceCode)
  const backendId = stringValue(item.device_id || item.deviceId)
  return {
    backendDeviceId: backendId,
    deviceId: frontendDeviceId(backendId, deviceCode),
    deviceCode,
    deviceName: stringValue(item.display_name || item.deviceName || item.device_name),
    status: normalizeOnlineStatus(item.online_state || runtime.online_state),
    batteryLevel: numberValue(item.battery_percent || runtime.battery_percent),
    signalStrength: numberValue(item.signal_percent || runtime.signal_percent),
    firmwareVersion: stringValue(item.firmware || item.firmware_version),
    lastConnectTime: stringValue(item.last_connected_at || runtime.last_connected_at),
    mqttStatus: normalizeMqttStatus(item.mqtt_state || runtime.mqtt_state),
    lastMqttMessageTime: stringValue(item.last_message_at || runtime.last_message_at),
    bindAt: stringValue(item.bound_at),
    isPrimary: booleanValue(item.is_primary || item.isPrimary),
  }
}

function normalizeDeviceUnbindResponse(resp: ApiResponse<unknown>): ApiResponse<DeviceUnbindData> {
  const result = unwrapHotGoResult(resp.data)
  const status = stringValue(result.hardware_cleanup_status) || 'unknown'
  return {
    ...resp,
    data: {
      deviceId: stringValue(result.device_id),
      bound: result.bound === false ? false : Boolean(result.bound),
      unbindCommandId: stringValue(result.unbind_command_id),
      hardwareCleanupStatus: status as DeviceUnbindHardwareCleanupStatus,
      deviceTokensRevoked: numberValue(result.device_tokens_revoked) ?? 0,
      mqttCredentialsRevoked: numberValue(result.mqtt_credentials_revoked) ?? 0,
      mqttProviderRevoked: result.mqtt_provider_revoked === true,
    },
  }
}

/** 解绑后移除该设备在小程序里的 UUID/编码/历史命令映射。 */
export function forgetDeviceLocalAliases(
  deviceId: number,
  backendId: string,
  deviceCode?: string,
): void {
  const idMap = readStorageMap(DEVICE_ID_ALIAS_STORAGE_KEY)
  delete idMap[String(deviceId)]
  for (const [key, value] of Object.entries(idMap)) {
    if (value === backendId) delete idMap[key]
  }
  writeStorageMap(DEVICE_ID_ALIAS_STORAGE_KEY, idMap)

  const codeMap = readStorageMap(DEVICE_CODE_ALIAS_STORAGE_KEY)
  if (deviceCode) delete codeMap[deviceCode]
  for (const [key, value] of Object.entries(codeMap)) {
    if (value === backendId) delete codeMap[key]
  }
  writeStorageMap(DEVICE_CODE_ALIAS_STORAGE_KEY, codeMap)

  const commandMap = readStorageMap(COMMAND_DEVICE_ALIAS_STORAGE_KEY)
  for (const [key, value] of Object.entries(commandMap)) {
    if (value === String(deviceId) || value === backendId) delete commandMap[key]
  }
  writeStorageMap(COMMAND_DEVICE_ALIAS_STORAGE_KEY, commandMap)
}

function normalizeDeviceListResponse(resp: ApiResponse<unknown>): ApiResponse<DeviceListItem[]> {
  const result = unwrapHotGoResult(resp.data)
  const list = Array.isArray(result.devices) ? result.devices : []
  return {
    ...resp,
    data: list.map(normalizeDeviceListItem),
  }
}

function normalizeDeviceStatusResponse(resp: ApiResponse<unknown>): ApiResponse<DeviceStatusData> {
  const item = unwrapHotGoResult(resp.data)
  const runtime = asRecord(item.runtime)
  const normalized = normalizeDeviceListItem({
    ...item,
    online_state: runtime.online_state,
    mqtt_state: runtime.mqtt_state,
    battery_percent: runtime.battery_percent,
    signal_percent: runtime.signal_percent,
    last_connected_at: runtime.last_connected_at,
    last_message_at: runtime.last_message_at,
  })
  return {
    ...resp,
    data: {
      deviceId: normalized.deviceId,
      deviceName: normalized.deviceName,
      status: normalized.status,
      batteryLevel: normalized.batteryLevel,
      signalStrength: normalized.signalStrength,
      firmwareVersion: normalized.firmwareVersion,
      lastConnectTime: normalized.lastConnectTime,
      mqttStatus: normalized.mqttStatus,
      lastMqttMessageTime: normalized.lastMqttMessageTime,
    },
  }
}

function normalizeCommandSubmitResponse(
  resp: ApiResponse<unknown>,
  deviceId: number | string,
  requestedCommandId: string,
): ApiResponse<DeviceCommandSubmitData> {
  const result = unwrapHotGoResult(resp.data)
  const commandId = stringValue(result.command_id || result.commandId || requestedCommandId)
  rememberCommandDevice(commandId, deviceId)
  return {
    ...resp,
    data: {
      accepted: resp.code === 0,
      commandId,
      status: 'sent',
    },
  }
}

function normalizeCommandStatusResponse(resp: ApiResponse<unknown>): ApiResponse<DeviceCommandStatusData> {
  const result = unwrapHotGoResult(resp.data)
  const response = asRecord(result.response)
  return {
    ...resp,
    data: {
      commandId: stringValue(result.command_id || result.commandId),
      deviceId: frontendDeviceId(result.device_id || result.deviceId),
      command: stringValue(result.command),
      status: stringValue(result.status) as DeviceCommandStatusData['status'],
      errorMsg: stringValue(result.error_message || result.errorMsg),
      paramsJson: response,
      params: response,
      payload: response,
      sentAt: stringValue(result.created_at),
      ackedAt: stringValue(result.updated_at),
    },
  }
}

function createDeviceCommand(
  deviceId: number | string,
  command: string,
  data: Record<string, unknown>,
  custom?: Partial<RequestCustom>,
) {
  const backendId = backendDeviceId(deviceId)
  const commandId = `app_${Date.now()}_${Math.random().toString(36).slice(2, 10)}`
  rememberCommandDevice(commandId, deviceId)
  return request<unknown>({
    url: `/mojing/devices/${encodeURIComponent(backendId)}/commands`,
    method: 'POST',
    data: { command_id: commandId, command, data },
    custom: {
      showLoading: true,
      loadingMsg: '发送指令中',
      showSuccess: true,
      successMsg: '指令发送成功',
      ...custom,
    },
  }).then((resp) => normalizeCommandSubmitResponse(resp, deviceId, commandId))
}

/** 与 mojing-uniapp/sheep/api/mojing/device.js 一致 */
export const DeviceApi = {
  /** GET /mojing/devices/my */
  getDeviceList(custom?: Partial<RequestCustom>) {
    return request<unknown>({
      url: '/mojing/devices/my',
      method: 'GET',
      custom: { ...defaultDeviceCustom, ...custom },
    }).then(normalizeDeviceListResponse)
  },

  /** 硬解绑：后端 MQTT 通知硬件并返回硬件清理状态，同时撤销云端旧身份。 */
  unbindDevice(backendId: string, custom?: Partial<RequestCustom>) {
    return request<unknown>({
      url: `/mojing/devices/${encodeURIComponent(backendId)}/bind`,
      method: 'DELETE',
      timeout: 30000,
      custom: {
        showLoading: true,
        loadingMsg: '正在解绑设备',
        showSuccess: false,
        ...custom,
      },
    }).then(normalizeDeviceUnbindResponse)
  },

  /** GET /mojing/devices/{deviceId}/snapshot */
  getDeviceStatus(deviceId: number, custom?: Partial<RequestCustom>) {
    return request<unknown>({
      url: `/mojing/devices/${encodeURIComponent(backendDeviceId(deviceId))}/snapshot`,
      method: 'GET',
      custom: {
        showLoading: false,
        ...custom,
      },
    }).then(normalizeDeviceStatusResponse)
  },

  /** POST /mojing/devices/{deviceId}/commands */
  controlDevice(data: DeviceControlReq, custom?: Partial<RequestCustom>) {
    return createDeviceCommand(data.deviceId, data.command, data.params || {}, custom)
  },

  /** POST /device/volume/up */
  volumeUp(data: VolumeControlReq, custom?: Partial<RequestCustom>) {
    return createDeviceCommand(data.deviceId, 'volume_up', { step: data.step ?? 10 }, { showLoading: false, showSuccess: false, ...custom })
  },

  /** POST /device/volume/down */
  volumeDown(data: VolumeControlReq, custom?: Partial<RequestCustom>) {
    return createDeviceCommand(data.deviceId, 'volume_down', { step: data.step ?? 10 }, { showLoading: false, showSuccess: false, ...custom })
  },

  /** POST /device/volume/set */
  volumeSet(data: VolumeControlReq, custom?: Partial<RequestCustom>) {
    return createDeviceCommand(data.deviceId, 'volume_set', { percentage: data.percentage }, { showLoading: false, showSuccess: false, ...custom })
  },

  /** POST /device/photo/capture */
  capturePhoto(data: CapturePhotoReq, custom?: Partial<RequestCustom>) {
    return createDeviceCommand(data.deviceId, 'capture_photo', {
      upload_url: data.uploadUrl,
      quality: data.quality,
    }, { showLoading: true, loadingMsg: '发送指令中', ...custom })
  },

  /** POST /device/light/color-temp */
  lightColorTemp(data: LightControlReq, custom?: Partial<RequestCustom>) {
    return createDeviceCommand(data.deviceId, 'light_color_temp', { mode: data.colorTempMode }, { showLoading: false, showSuccess: false, ...custom })
  },

  /** POST /device/light/brightness/up */
  lightBrightnessUp(data: LightControlReq, custom?: Partial<RequestCustom>) {
    return createDeviceCommand(data.deviceId, 'light_brightness_up', { step: data.step ?? 10 }, { showLoading: false, showSuccess: false, ...custom })
  },

  /** POST /device/light/brightness/down */
  lightBrightnessDown(data: LightControlReq, custom?: Partial<RequestCustom>) {
    return createDeviceCommand(data.deviceId, 'light_brightness_down', { step: data.step ?? 10 }, { showLoading: false, showSuccess: false, ...custom })
  },

  /** POST /device/light/brightness/set */
  lightBrightnessSet(data: LightControlReq, custom?: Partial<RequestCustom>) {
    return createDeviceCommand(data.deviceId, 'light_brightness_set', { percentage: data.brightness }, { showLoading: false, showSuccess: false, ...custom })
  },

  /** POST /device/light/preset */
  lightPresetMode(data: LightControlReq, custom?: Partial<RequestCustom>) {
    return createDeviceCommand(data.deviceId, 'light_preset_mode', { mode: data.presetMode }, { showLoading: false, showSuccess: false, ...custom })
  },

  /** POST /device/test/control — @PermitAll，按 deviceCode */
  testControlDevice(data: TestDeviceControlReq, custom?: Partial<RequestCustom>) {
    return request<boolean>({
      url: '/device/test/control',
      method: 'POST',
      data: { ...data },
      custom: { showLoading: false, showError: true, ...custom },
    })
  },

  /** GET /device/test/status?deviceId= — @PermitAll */
  testGetDeviceStatus(deviceId: number, custom?: Partial<RequestCustom>) {
    return request<DeviceStatusData | null>({
      url: '/device/test/status',
      method: 'GET',
      params: { deviceId },
      custom: { showLoading: false, ...custom },
    })
  },

  /** GET /device/command/status?commandId= */
  getCommandStatus(commandId: string, custom?: Partial<RequestCustom>) {
    const deviceId = commandDeviceId(commandId)
    if (!deviceId) {
      return Promise.resolve({
        code: 0,
        msg: '操作成功',
        data: {
          commandId,
          deviceId: 0,
          command: '',
          status: 'timeout',
        },
      } as ApiResponse<DeviceCommandStatusData>)
    }
    return request<unknown>({
      url: `/mojing/devices/${encodeURIComponent(backendDeviceId(deviceId))}/commands/${encodeURIComponent(commandId)}`,
      method: 'GET',
      custom: { showLoading: false, showError: false, ...custom },
    }).then(normalizeCommandStatusResponse)
  },

  /** HotGo 当前没有 latest-command 列表；前端仅用它恢复滑块，缺失时返回空列表。 */
  getLatestCommandStatus(deviceId: number, limit = 20, custom?: Partial<RequestCustom>) {
    void deviceId
    void limit
    void custom
    return Promise.resolve({ code: 0, msg: '操作成功', data: [] } as ApiResponse<DeviceCommandStatusData[]>)
  },
}

export default DeviceApi

export type { ApiResponse }
