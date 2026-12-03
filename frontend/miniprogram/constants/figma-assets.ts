/**
 * 设计资源路径
 *
 * 魔镜精灵头像：**包内静态图**（产品提供透明底吉祥物 PNG，见仓库 `fairy_genie_avatar.png`）。
 *
 * 若需替换形象：直接覆盖 `assets/images/fairy_genie_avatar.png`（建议正方形或接近方形、单边 ≤512px、体积小于 200KB）。
 */
export const FIGMA_FAIRY_AVATAR = '/assets/images/fairy_genie_avatar.png'

/**
 * 新手引导欢迎页精灵图。
 *
 * 注意：原始 `onboard-genie.png` 体积过大，容易触发小程序主包 2MB 限制；
 * 这里暂时复用轻量头像资源，后续如需替换请使用压缩后资产（建议 < 150KB）。
 */
export const FIGMA_ONBOARD_GENIE = FIGMA_FAIRY_AVATAR

/**
 * 未登录未连接首页主视觉：魔镜精灵 + 环绕功能图标（单张透明底合成图，见 `assets/images/onboard-hero-composite.png`）。
 */
export const ONBOARD_HERO_COMPOSITE = '/assets/images/onboard-hero-composite.png'

/**
 * 流程失败弹窗中央「魔镜精灵」插画（Figma 1613:1961「FairyIllustration」）。
 * 扫码失败 / 配网失败 / 设备连接失败 / 退出登录确认弹窗 / 设备详情加载失败等共用；请保持包内静态文件，勿用 figma.com/api/mcp/asset 远程地址。
 */
export const FLOW_FAILURE_GENIE_ILLUSTRATION = '/assets/images/flow_failure_genie.png'

/** @deprecated 使用 `DEVICE_DETAIL_MIRROR_HERO`（见 `constants/ui-assets.ts`） */
export { DEVICE_DETAIL_MIRROR_HERO as FIGMA_DEVICE_MIRROR_HERO } from './ui-assets'
