/**
 * 设备管理页与聊天内设备列表共用的展示名覆盖（本地存储，按后端 deviceId）
 * 服务端返回的 deviceName 可被本地覆盖键替换，便于用户自定义名称。
 */
import type { DeviceListItem } from '../api/device'

export const DEVICE_NAMES_STORAGE_KEY = 'device_manage_display_names'

function readMap(): Record<string, string> {
  try {
    const raw = wx.getStorageSync(DEVICE_NAMES_STORAGE_KEY)
    return raw && typeof raw === 'object' ? (raw as Record<string, string>) : {}
  } catch {
    return {}
  }
}

/** 读取用户对某台设备的自定义名称（若有） */
export function getStoredDisplayNameForDeviceId(deviceId: number): string | undefined {
  const v = readMap()[String(deviceId)]
  return typeof v === 'string' && v.trim() ? v.trim() : undefined
}

/**
 * 展示名：本地覆盖 > 服务端名称 > 占位
 */
export function resolveDeviceDisplayName(deviceId: number, serverName?: string): string {
  const override = getStoredDisplayNameForDeviceId(deviceId)
  if (override) return override
  const n = (serverName || '').trim()
  if (n) return n
  return `魔镜 ${deviceId}`
}

function parseDeviceTimestamp(raw?: string): number {
  const value = (raw || '').trim()
  if (!value) return NaN
  const normalized = value.includes('T') ? value : value.replace(' ', 'T')
  const timestamp = Date.parse(normalized)
  return Number.isNaN(timestamp) ? Date.parse(value) : timestamp
}

/** 陪伴天数：绑定当天算第 1 天，我的页与设备管理共用。 */
export function formatDeviceCompanionDuration(bindAt?: string): string {
  const timestamp = parseDeviceTimestamp(bindAt)
  if (Number.isNaN(timestamp)) return '--'
  const days = Math.max(1, Math.floor((Date.now() - timestamp) / 86400000) + 1)
  return `${days}天`
}

/** 设备管理页列表行（与页面 data 一致） */
export interface DeviceManageRow {
  /** wx:key，与 deviceId 字符串一致 */
  id: string
  deviceId: number
  /** HotGo 真实 UUID，用于解绑路径。 */
  backendDeviceId: string
  deviceCode: string
  name: string
  connected: boolean
  compact: boolean
  /** 设备管理卡片的状态文案与摘要数值，均由列表接口转换而来。 */
  statusText: string
  batteryText: string
  companionText: string
  /** 断开/连接请求中 */
  actionBusy?: boolean
}

export function persistDeviceNameForDeviceId(deviceId: number, name: string): void {
  const map = readMap()
  map[String(deviceId)] = name.trim()
  try {
    wx.setStorageSync(DEVICE_NAMES_STORAGE_KEY, map)
  } catch {
    /* ignore */
  }
}

export function removeStoredDisplayNameForDeviceId(deviceId: number): void {
  const map = readMap()
  delete map[String(deviceId)]
  try {
    wx.setStorageSync(DEVICE_NAMES_STORAGE_KEY, map)
  } catch {
    /* ignore */
  }
}

/** 批量写入（编辑名称后保存多行时） */
export function persistDeviceNamesFromRows(rows: DeviceManageRow[]) {
  const map = readMap()
  rows.forEach((r) => {
    map[String(r.deviceId)] = r.name
  })
  try {
    wx.setStorageSync(DEVICE_NAMES_STORAGE_KEY, map)
  } catch {
    /* ignore */
  }
}

/** 后端列表 → 聊天页底部设备条数据 */
export function mapDeviceListToSheetItems(
  items: DeviceListItem[],
): Array<{ id: string; name: string; connected: boolean }> {
  return items.map((it) => ({
    id: String(it.deviceId),
    name: resolveDeviceDisplayName(it.deviceId, it.deviceName),
    connected: it.status === 1 || it.mqttStatus === 1,
  }))
}

/**
 * @deprecated 请使用 mapDeviceListToSheetItems(DeviceApi.getDeviceList 结果) 或页面内拉取列表
 */
export function loadDeviceSheetItems(): Array<{ id: string; name: string; connected: boolean }> {
  return []
}
