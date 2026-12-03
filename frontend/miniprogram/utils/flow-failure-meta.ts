/**
 * 流程失败弹窗（扫码 / 配网 / 上传 / 分析 / 设备连接）— 与 Figma 1613:4002 系列一致。
 *
 * 编号与按钮（主按钮 / 联系客服 / 第三按钮）：
 * - 01 scan：重新扫码；联系客服
 * - 02 provisioning：与 05 同文案（Figma 1613:1280）— 独立失败页 scene=provisioning；WiFi 配网页失败现与 bind-result 一样用 05
 * - 03 upload：重新上传；联系客服；稍后再试 — 跳转：`/pages/flow-failure/index?scene=upload&desc=...`
 * - 04 analysis：重新分析；联系客服；稍后再试 — `scene=analysis`
 * - 05 device_connect：我再试一次；联系客服；重新添加 — bind-result、WiFi 配网失败弹窗 / 与 02 同一套文字稿
 *
 * 中央插画：Figma 1613:1961，包内 `FLOW_FAILURE_GENIE_ILLUSTRATION`（`flow-failure-panel` 默认）。
 */

export type FlowFailureScenario =
  | 'scan'
  | 'provisioning'
  | 'upload'
  | 'analysis'
  | 'device_connect'

export type FlowFailureMeta = {
  title: string
  primary: string
  showTertiary: boolean
  tertiaryLabel: string
  defaultDesc: string
}

/** Figma 1613:1280「尚未与魔镜建立连接」— 配网失败与设备连接失败共用 */
const META_MIRROR_CONNECTION_FAIL: FlowFailureMeta = {
  title: '尚未与魔镜建立连接',
  primary: '我再试一次',
  showTertiary: true,
  tertiaryLabel: '重新添加',
  /** 缺少设备码等需整段说明时由页面传入 desc；正常失败用组件内两行排版 */
  defaultDesc:
    '当前未能确认魔镜联网状态，请前往手机【设置】→ WiFi 检查连接后返回重试。',
}

export const FLOW_FAILURE_META: Record<FlowFailureScenario, FlowFailureMeta> = {
  scan: {
    title: '扫码未成功',
    primary: '重新扫码',
    showTertiary: false,
    tertiaryLabel: '',
    defaultDesc: '请扫描魔镜设备上的配网二维码，确保光线充足、二维码清晰完整。',
  },
  provisioning: META_MIRROR_CONNECTION_FAIL,
  upload: {
    title: '上传未成功',
    primary: '重新上传',
    showTertiary: true,
    tertiaryLabel: '稍后再试',
    defaultDesc: '网络不稳定或文件异常，请检查网络后重试上传。',
  },
  analysis: {
    title: '分析未成功',
    primary: '重新分析',
    showTertiary: true,
    tertiaryLabel: '稍后再试',
    defaultDesc: '分析服务暂不可用，请稍后重试。',
  },
  device_connect: META_MIRROR_CONNECTION_FAIL,
}

/** Figma 1613:1280 说明第二行（与画板 1661:1236 一致） */
export const DEVICE_CONNECT_DESC_LINE2 = '连接魔镜热点后返回此页重试'

export function normalizeFlowFailureScenario(v: string): FlowFailureScenario {
  if (v === 'scan' || v === 'provisioning' || v === 'upload' || v === 'analysis' || v === 'device_connect') {
    return v
  }
  return 'scan'
}
