// 最佳实践：百分比定位
// 容器用 padding-bottom: 121.7% 锁定 SVG 宽高比（392.328/322.401）
// 所有 overlay 坐标均以百分比表示，随容器自动等比缩放，彻底告别 rpx 硬编码错位
import type { StepVO } from '../../../api/skin-diary'
import { SKIN_DIARY_WINDING_PATH, SKIN_DIARY_CROWN_ICON } from '../../../constants/ui-assets'

interface StepPosition {
  left: number
  top: number
}

interface StepLayoutPreset {
  paddingBottom: number
  nodes: StepPosition[]
  crown: StepPosition
}

// 基于 weapp-dev 实机截图回归后的相对坐标。
// left / top 都表示真实落点：
// - step-node: 立柱底部中心
// - crown: 皇冠底部中心
const STEP_LAYOUTS: Record<number, StepLayoutPreset> = {
  1: {
    paddingBottom: 118,
    nodes: [
      { left: 65.88, top: 19.62 },
    ],
    crown: { left: 86.8, top: 72.0 },
  },
  2: {
    paddingBottom: 118,
    nodes: [
      { left: 65.88, top: 19.62 },
      { left: 37.29, top: 47.24 },
    ],
    crown: { left: 86.8, top: 72.0 },
  },
  3: {
    paddingBottom: 124,
    nodes: [
      { left: 74.64, top: 18.68 },
      { left: 38.78, top: 33.28 },
      { left: 57.92, top: 56.02 },
    ],
    crown: { left: 87.8, top: 73.5 },
  },
  4: {
    paddingBottom: 133,
    nodes: [
      { left: 55.02, top: 10.71 },
      { left: 72.31, top: 29.34 },
      { left: 33.01, top: 41.04 },
      { left: 58.69, top: 60.32 },
    ],
    crown: { left: 88.8, top: 74.0 },
  },
  5: {
    paddingBottom: 138,
    nodes: [
      { left: 54.09, top: 10.34 },
      { left: 78.67, top: 23.35 },
      { left: 47.77, top: 31.9 },
      { left: 31.46, top: 45.31 },
      { left: 57.99, top: 60.07 },
    ],
    crown: { left: 89.2, top: 75.0 },
  },
  6: {
    paddingBottom: 138,
    nodes: [
      { left: 49.59, top: 10.3 },
      { left: 74.69, top: 19.03 },
      { left: 69.53, top: 32.58 },
      { left: 41.07, top: 35.61 },
      { left: 33.9, top: 48.8 },
      { left: 54.97, top: 58.07 },
    ],
    crown: { left: 89.8, top: 76.5 },
  },
  7: {
    paddingBottom: 136,
    nodes: [
      { left: 57.28, top: 10.46 },
      { left: 78.74, top: 19.92 },
      { left: 64.01, top: 32.36 },
      { left: 38.62, top: 37.26 },
      { left: 43.82, top: 52.51 },
      { left: 66.18, top: 61.62 },
      { left: 78.53, top: 75.11 },
    ],
    crown: { left: 89.8, top: 83.0 },
  },
}

const FALLBACK_LAYOUT = STEP_LAYOUTS[3]


interface DisplayStep extends StepVO {
  _posLeft: number
  _posTop: number
}

Component({
  options: {
    addGlobalClass: true,
  },

  properties: {
    steps: { type: Array, value: [] as StepVO[] },
    activeTab: { type: String, value: 'morning' as 'morning' | 'evening' },
  },

  data: {
    windingPathUrl: SKIN_DIARY_WINDING_PATH,
    crownUrl: SKIN_DIARY_CROWN_ICON,
    displaySteps: [] as DisplayStep[],
    showCrown: false,
    crownLeft: 70,
    crownTop: 60,
    pathPaddingBottom: FALLBACK_LAYOUT.paddingBottom,
  },

  observers: {
    'steps, activeTab'(steps: StepVO[]) {
      const list = Array.isArray(steps) ? steps.slice(0, 7) : []
      const layoutCount = Math.min(Math.max(list.length, 1), 7)
      const preset = STEP_LAYOUTS[layoutCount] ?? FALLBACK_LAYOUT

      const displaySteps: DisplayStep[] = list.map((s, i) => {
        const pos = preset.nodes[i] ?? preset.nodes[preset.nodes.length - 1]
        return {
          ...s,
          _posLeft: pos.left,
          _posTop: pos.top,
        }
      })

      this.setData({
        displaySteps,
        showCrown: list.length > 0,
        crownLeft: preset.crown.left,
        crownTop: preset.crown.top,
        pathPaddingBottom: preset.paddingBottom,
      })
    },
  },

  methods: {
    onSwitchLeft() {
      this.triggerEvent('tabswitch', { direction: 'left' })
    },

    onSwitchRight() {
      this.triggerEvent('tabswitch', { direction: 'right' })
    },

    onStepTap(e: WechatMiniprogram.CustomEvent<{ step: StepVO; index: number; activeTab: 'morning' | 'evening' }>) {
      this.triggerEvent('steptap', e.detail)
    },
  },
})
