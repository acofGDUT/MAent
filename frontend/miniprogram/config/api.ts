/**
 * 小程序访问 HotGo 的根地址（不含 `/api`）。
 *
 * 前端测试环境请求地址：`https://test.onrunlab.com/api/...`。
 * 对应实时连接地址：`wss://test.onrunlab.com/connection/websocket`。
 *
 * 本地开发：将 `USE_LOCAL_HOTGO` 设为 `true`，请求会发送到
 * `http://127.0.0.1:8000/api/...`。
 *
 * 远端环境：保持 `USE_LOCAL_HOTGO === false` 且 `USE_NGROK_TUNNEL === false`。
 * `HTTP_API_PATH` 会在请求时补上 `/api`，微信公众平台需配置对应的
 * request/socket/uploadFile/downloadFile 合法域名。
 *
 * 正式版切换：HTTP 改为 `https://hotgo.onrunlab.com`，实时通道改为
 * `wss://hotgo.onrunlab.com/connection/websocket`，并在微信公众平台同时配置正式域名。
 *
 * 本机 HotGo：`USE_LOCAL_HOTGO = true`（开发者工具关闭合法域名 / TLS 校验）。
 * 联调 ngrok：将 `USE_NGROK_TUNNEL` 设为 `true`，并填写隧道域名。
 */
/** 前端测试环境根地址；请求层会继续拼接 `/api` 和具体业务路径。 */
export const HTTP_BASE_URL_REMOTE = 'https://test.onrunlab.com'

/** 本地 HotGo 地址；仅开发者工具访问本机时可用，真机不能解析 127.0.0.1。 */
export const HTTP_BASE_URL_LOCAL = 'http://127.0.0.1:8000'

/** 本地联调开关；发布远端版本前改回 false。 */
export const USE_LOCAL_HOTGO = false

/** 为 true 时全局走下方 ngrok，便于本地 Java 联调（体验版/正式版一般应为 false） */
export const USE_NGROK_TUNNEL = false

/** Batch-upload app behavior events to POST /api/v1/app-events/batch. */
export const BEHAVIOR_EVENT_UPLOAD_ENABLED = true

/** 仅当 `USE_NGROK_TUNNEL === true` 时生效；onrun 线上环境请保持为 false，不必改此项 */
export const HTTP_BASE_URL_NGROK = 'https://kolby-palaeontologic-fuzzily.ngrok-free.dev'

export function resolveHttpBaseUrl(): string {
  const raw = USE_LOCAL_HOTGO
    ? HTTP_BASE_URL_LOCAL
    : USE_NGROK_TUNNEL
      ? HTTP_BASE_URL_NGROK
      : HTTP_BASE_URL_REMOTE
  return raw.replace(/\/$/, '')
}

/**
 * HotGo 用户实时消息入口。设备 MQTT 回执由 HotGo 消费后，
 * 通过此 WSS 地址推送给小程序。HotGo 将该路径代理到 Centrifuge。
 */
export const DEVICE_REALTIME_WEBSOCKET_URL =
  USE_LOCAL_HOTGO
    ? 'ws://127.0.0.1:8000/connection/websocket'
    : 'wss://test.onrunlab.com/connection/websocket'
