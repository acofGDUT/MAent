/**
 * 包内静态 UI 资源（对话 / Tab / 会话顶栏等）
 *
 * 勿使用 `https://www.figma.com/api/mcp/asset/...`：该地址为 Figma MCP 临时资源，易过期，
 * 且微信真机预览常无法加载，导致 `<image>` 空白。
 */

/** 自定义 Tab：对话（Figma 870:15415 气泡线框） */
export const TAB_BAR_CHAT_ICON = '/assets/images/tab_bar_chat_87015415.svg'
/** 自定义 Tab：秘典（文档感，与「深度报告」行图标同源） */
export const TAB_BAR_WIKI_ICON = '/assets/images/profile_menu_report.svg'
/** 自定义 Tab：精灵服务 / 我的（设置入口同 profile） */
export const TAB_BAR_PROFILE_ICON = '/assets/images/profile_menu_settings.svg'

/** 对话列表：深度报告 / 设备管理 方形头像 */
export const CHAT_LIST_REPORT_IMAGE = '/assets/images/profile_menu_report.svg'
export const CHAT_LIST_DEVICE_IMAGE = '/assets/images/profile_menu_device.svg'
export const CHAT_LIST_CHEVRON = '/assets/images/profile_menu_chevron.svg'
export const CHAT_LIST_REPORT_LOCK_ICON = '/assets/images/chat_report_lock_16133042.svg'
/** 左滑置顶 */
export const CHAT_LIST_PIN_ICON = '/assets/images/device_detail_stat_magic.svg'
/** 左滑删除 */
export const CHAT_LIST_DELETE_ICON = '/assets/icons/camera-close.svg'

/** 对话页顶栏标题两侧星芒（Figma 新手期 UI 870:9824） */
export const CHAT_NAV_SPARKLE_LEFT_8709824 = '/assets/images/chat_nav_sparkle_left_8709824.svg'
export const CHAT_NAV_SPARKLE_RIGHT_8709824 = '/assets/images/chat_nav_sparkle_right_8709824.svg'

/** chat-detail 顶栏与设备弹层（与列表一致） */
export const CHAT_DETAIL_REPORT_IMAGE = CHAT_LIST_REPORT_IMAGE
export const CHAT_DETAIL_DEVICE_IMAGE = CHAT_LIST_DEVICE_IMAGE
export const CHAT_DETAIL_DEVICE_SHEET_SPARK_ICON = '/assets/images/device_detail_stat_magic.svg'
export const CHAT_DETAIL_DEVICE_SHEET_GEAR_ICON = '/assets/images/profile_menu_settings.svg'

/** 设备详情页中部主图（Figma 新手期 UI 1365:5613 智能魔镜产品图，包内 PNG） */
export const DEVICE_DETAIL_MIRROR_HERO = '/assets/images/device_detail_mirror_hero.png'

// ─── Skin Diary 静态资源 ───
// 状态图标（本地 SVG，Figma 节点 104-266 对齐）
export const SKIN_DIARY_ICON_CONCERN = '/assets/images/skin-diary/icon_concern.svg'
export const SKIN_DIARY_ICON_FLUCTUATING = '/assets/images/skin-diary/icon_fluctuating.svg'
export const SKIN_DIARY_ICON_STABLE = '/assets/images/skin-diary/icon_stable.svg'
export const SKIN_DIARY_CHAR_IMPROVING = 'https://mojing-photo-cat.tos-cn-guangzhou.volces.com/skin-diary/char_improving.png'
export const SKIN_DIARY_CHAR_EXCELLENT = 'https://mojing-photo-cat.tos-cn-guangzhou.volces.com/skin-diary/char_excellent.png'
/** 对话列表 / 肌肤日记对话顶栏 / Tab「肌肤日记」— Figma 护肤柜1.0 node 49:8822 BookIcon */
export const SKIN_DIARY_ICON_DIARY = '/assets/images/skin_diary_icon_diary.svg'

/** 护肤柜 Tab 图标 — Figma 护肤柜1.0 node 49:8826 CabinetIcon */
export const SKINCARE_CABINET_ICON = '/assets/images/tab_bar_skincare_cabinet_49_8826.svg'

// Story 2.2：蜿蜒路径背景图（S 形曲线 + 驿站圆圈 + 皇冠，Figma 节点 104-266 导出）
export const SKIN_DIARY_WINDING_PATH = '/assets/images/skin-diary/winding_path.svg'
// Story 2.2：终点皇冠图标
export const SKIN_DIARY_CROWN_ICON = '/assets/images/skin-diary/crown.svg'
export const SKIN_DIARY_SPRITE_ELF = '/assets/images/skin-diary/sprite_elf.png'
