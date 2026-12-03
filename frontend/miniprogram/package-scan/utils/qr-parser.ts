/**
 * 二维码内容解析 —— 配网扫码
 * 格式参考 docs/miniprogram-logic/old-uniapp-bind-flow.md §2
 *
 * 可识别的内容（任选其一）：
 * 1) JSON 字符串：至少含 ip，deviceCode 可选（可写 device_code）
 *    例：`{"deviceCode":"M001","ip":"192.168.1.100","port":9999}`
 * 2) 英文逗号分隔：`设备码,IP[,端口]`，端口省略时默认 9999
 *    例：`M001,192.168.1.100` 或 `M001,192.168.1.100,9000`
 *
 * 普通网址、微信文本码等无法解析，会提示「二维码内容无法解析」。
 */

import { normalizeDeviceEndpoint } from '../../utils/device-endpoint'

export interface QrResult {
  deviceCode: string
  ip: string
  port: number
}

export function parseQrContent(raw: string): QrResult | null {
  const str = (raw || '').trim()
  if (!str) return null

  try {
    const data = JSON.parse(str) as Record<string, unknown>
    const deviceCode = (data.deviceCode ?? data.device_code ?? '') as string
    const rawIp = (data.ip ?? '') as string
    const ep = normalizeDeviceEndpoint(rawIp, data.port as number | string | undefined)

    if (deviceCode && ep.ip) return { deviceCode, ip: ep.ip, port: ep.port }
    if (ep.ip) return { deviceCode: 'unknown-device', ip: ep.ip, port: ep.port }
  } catch {
    // 非 JSON，尝试逗号分隔
  }

  const parts = str.split(',')
  if (parts.length >= 2) {
    const deviceCode = parts[0].trim()
    const rawIp = parts[1].trim()
    const portPart = parts.length >= 3 ? parts[2].trim() : undefined
    const ep = normalizeDeviceEndpoint(rawIp, portPart ? parseInt(portPart, 10) : undefined)
    if (deviceCode && ep.ip) return { deviceCode, ip: ep.ip, port: ep.port }
  }

  return null
}
