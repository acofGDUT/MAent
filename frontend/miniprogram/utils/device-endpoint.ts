/**
 * 扫码 / 配网里的设备 TCP 端点。
 * 规范端点为 `192.168.10.1:9999`；兼容工具把端口写在 ip 字段的输入。
 */

export function normalizeDeviceEndpoint(
  ip: string,
  port: number | string | undefined,
): { ip: string; port: number } {
  let host = String(ip ?? '').trim()
  let p = Number(port)

  if (!Number.isFinite(p) || p <= 0 || p > 65535) {
    p = 9999
  }

  // IPv4:port 写在同一字段
  const m = /^(\d{1,3}(?:\.\d{1,3}){3}):(\d{1,5})$/.exec(host)
  if (m) {
    host = m[1]
    const fromHost = parseInt(m[2], 10)
    if (fromHost > 0 && fromHost < 65536) {
      p = fromHost
    }
  }

  return { ip: host, port: p }
}
