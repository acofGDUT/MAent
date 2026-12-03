/**
 * Cursor debug NDJSON 上报 + 调试器可读的 console 行（小程序内无法写项目 .cursor 文件，依赖 ingest 或 vConsole 复制）
 */
// #region agent log
const INGEST_PATH = 'ingest/b7460f98-7eb9-4a35-bf9b-1fe95d957405'
const DEFAULT_INGEST = `http://127.0.0.1:7598/${INGEST_PATH}`

const STORAGE_KEY = 'AGENT_DEBUG_INGEST' /** 可设为 `http://<电脑局域网IP>:7598/ingest/...` 以真机连开发机 */

function resolveIngestUrl(): string {
  try {
    const s = String(wx.getStorageSync(STORAGE_KEY) || '')
    if (s.startsWith('http')) {
      return s
    }
  } catch {
    /* ignore */
  }
  return DEFAULT_INGEST
}

type AgentLogPayload = {
  sessionId: string
  runId: string
  hypothesisId: string
  location: string
  message: string
  data: Record<string, unknown>
  timestamp: number
}

export function agentDebugLog(
  location: string,
  message: string,
  data: Record<string, unknown>,
  hypothesisId: string,
  runId: string = 'pre',
): void {
  const payload: AgentLogPayload = {
    sessionId: 'cb5454',
    runId,
    hypothesisId,
    location,
    message,
    data,
    timestamp: Date.now(),
  }
  const body = JSON.stringify(payload)
  console.log(`[agent-debug] ${body}`)
  const url = resolveIngestUrl()
  wx.request({
    url,
    method: 'POST',
    header: {
      'Content-Type': 'application/json',
      'X-Debug-Session-Id': 'cb5454',
    },
    /** 用字符串，避免被序列化成 x-www-form-urlencoded 导致服务端解析失败 */
    data: body,
    success: (res) => {
      const code = (res as WechatMiniprogram.RequestSuccessCallbackResult).statusCode
      if (typeof code === 'number' && (code < 200 || code >= 300)) {
        console.warn('[agent-debug] ingest non-2xx', code, url)
      }
    },
    fail: (err) => {
      console.warn('[agent-debug] ingest request fail; check 不校验合法域名 and 127.0.0.1 vs 真机, or setStorage AGENT_DEBUG_INGEST', err)
    },
  })
}
// #endregion
