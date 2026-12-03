import { getAccessToken } from '../../utils/request'
import { getBindStatusForEntry } from '../../utils/device-binding'

/** Figma SplashScreen 1:78874 设计稿尺寸（px），小程序按屏宽 750rpx 等比换算 */
const FIGMA_W = 392.999
const FIGMA_H = 851.994

/** 设计稿水平 px → rpx（点、图标宽度与稿一致且正圆不虚胖） */
function pxWRpx(px: number) {
  return (px / FIGMA_W) * 750
}

/** 设计稿垂直 px → rpx（图标高度） */
function pxHRpx(px: number) {
  return (px / FIGMA_H) * 750
}

function figStar(id: number, left: number, top: number, size: number, opacity: number, soft = false) {
  return {
    id,
    l: (left / FIGMA_W) * 100,
    t: (top / FIGMA_H) * 100,
    sr: pxWRpx(size),
    o: opacity,
    soft,
  }
}

function figGold(id: number, left: number, top: number, size: number, opacity: number, lg = false) {
  return {
    id,
    l: (left / FIGMA_W) * 100,
    t: (top / FIGMA_H) * 100,
    sr: pxWRpx(size),
    o: opacity,
    lg,
  }
}

function figIcon(
  id: number,
  src: string,
  left: number,
  top: number,
  w: number,
  h: number,
  opacity: number,
) {
  return {
    id,
    src,
    l: (left / FIGMA_W) * 100,
    t: (top / FIGMA_H) * 100,
    wr: pxWRpx(w),
    hr: pxHRpx(h),
    o: opacity,
  }
}

/** 稿中散点星 + 微光星（白点，1:78881–1:78909、1:78914–1:78916） */
const FIGMA_WHITE_STARS = [
  figStar(78881, 64.29, 711.71, 5.03, 0.95),
  figStar(78882, 385.53, 329.72, 3.799, 0.11),
  figStar(78883, 13.36, 302.45, 2.894, 0.09),
  figStar(78884, 15.97, 333.44, 5.184, 1),
  figStar(78885, 374.13, 217.25, 1.79, 0.17),
  figStar(78886, 209.65, 750.79, 1.697, 0.47),
  figStar(78887, 38.28, 25.78, 7.269, 0.9),
  figStar(78888, 119.2, 811.22, 5.742, 0.6),
  figStar(78889, 287.04, 82.86, 5.146, 0.98),
  figStar(78890, 189.42, 638.99, 4.197, 0.14),
  figStar(78891, 41.43, 435.14, 5.412, 0.75),
  figStar(78892, 173.3, 317.73, 4.345, 0.33),
  figStar(78893, 113.21, 21.72, 2.116, 0.31),
  figStar(78894, 285.7, 690.96, 3.391, 0.27),
  figStar(78895, 243.27, 306.72, 3.799, 0.19),
  figStar(78896, 54.7, 184.56, 3.651, 0.9),
  figStar(78897, 22.78, 402.14, 5.5, 0.27),
  figStar(78898, 140.65, 177.57, 1.407, 0.3),
  figStar(78899, 316.8, 301.71, 7.477, 0.94),
  figStar(78900, 65.23, 512.9, 2.695, 0.17),
  figStar(78901, 121.64, 529.69, 2.801, 0.3),
  figStar(78902, 89.21, 624.51, 4.197, 0.23),
  figStar(78903, 355.98, 667.03, 6.147, 0.68),
  figStar(78904, 4.82, 37.52, 4.224, 0.31),
  figStar(78905, 330.5, 21.29, 1.691, 0.14),
  figStar(78906, 127, 217.7, 5.091, 0.47),
  figStar(78907, 349.05, 411.12, 2.195, 0.34),
  figStar(78908, 212.14, 313.45, 3.129, 0.7),
  figStar(78909, 177.63, 446.44, 2.098, 0.19),
  figStar(78914, 342.85, 49.84, 2.303, 0.83, true),
  figStar(78915, 306.65, 38.12, 0.824, 0.45, true),
  figStar(78916, 353.17, 64.94, 2.109, 0.71, true),
]

/** 金粉微粒（1:78921–1:78933）与稍大金点（1:78984–1:78987） */
const FIGMA_GOLD_DOTS = [
  figGold(78921, 59.58, 626.17, 0.727, 0.07),
  figGold(78922, 137.54, 780.74, 0.994, 0.79),
  figGold(78923, 216.45, 687.11, 1.517, 0.52),
  figGold(78924, 295.17, 670.18, 1.035, 0.25),
  figGold(78925, 98.67, 660.42, 1.147, 0.31),
  figGold(78926, 255.81, 619.23, 0.517, 0.25),
  figGold(78927, 177.12, 736.63, 1.504, 0.52),
  figGold(78928, 322.67, 642.01, 1.016, 0.24),
  figGold(78929, 39.38, 731.31, 1.825, 0.7),
  figGold(78930, 275.58, 622.22, 0.348, 0.06),
  figGold(78931, 149.52, 736.51, 1.683, 0.62),
  figGold(78932, 353.85, 700.51, 1.606, 0.57),
  figGold(78933, 78.7, 778.2, 1.796, 0.68),
  figGold(78984, 35.76, 324.53, 2.458, 0.43, true),
  figGold(78985, 335.36, 355.18, 2.409, 0.4, true),
  figGold(78986, 68.29, 430.32, 2.782, 0.59, true),
  figGold(78987, 309.75, 410.28, 2.968, 0.59, true),
]

const FIGMA_CORNER_ICONS = [
  figIcon(1, '../../assets/images/splash-figma-deco-1.svg', 55.8, 146.79, 10.397, 10.392, 1),
  figIcon(2, '../../assets/images/splash-figma-deco-2.svg', 338.1, 149.1, 5.791, 5.788, 0.33),
  figIcon(3, '../../assets/images/splash-figma-deco-3.svg', 46.13, 311.13, 5.725, 5.722, 0.32),
  figIcon(4, '../../assets/images/splash-figma-deco-4.svg', 344.85, 309.85, 8.289, 8.285, 0.69),
]

Page({
  data: {
    figmaWhiteStars: FIGMA_WHITE_STARS,
    figmaGoldDots: FIGMA_GOLD_DOTS,
    figmaCornerIcons: FIGMA_CORNER_ICONS,
    isDoorAnimating: false,
  },
  _enterTimer: 0 as number,
  async _routeAfterLoginCheck() {
    const bindStatus = await getBindStatusForEntry()
    if (bindStatus === 'unbound') {
      wx.redirectTo({ url: '/pages/provisioning-choice/index' })
      return
    }
    wx.switchTab({ url: '/pages/chat-detail/index' })
  },

  /**
   * 兼容旧链接：`?step=activate` / `?from=profile` 已迁至 `pages/activate/index`
   */
  onLoad(options: Record<string, string | undefined>) {
    if (options.step === 'activate' || options.from === 'profile') {
      const parts: string[] = []
      if (options.from) parts.push(`from=${encodeURIComponent(options.from)}`)
      if (options.step) parts.push(`step=${encodeURIComponent(options.step)}`)
      wx.redirectTo({
        url: `/pages/activate/index${parts.length ? '?' + parts.join('&') : ''}`,
      })
      return
    }
  },

  onUnload() {
    if (this._enterTimer) {
      clearTimeout(this._enterTimer)
      this._enterTimer = 0
    }
  },

  /**
   * 「轻触进入」
   * - 已登录：根据是否已绑定设备分流（已绑定→chat，未绑定→绑定引导）
   * - 未登录：欢迎引导 / 开启肌肤之旅（onboard）
   */
  onTapActivateIntro() {
    if (this.data.isDoorAnimating) return

    this.setData({ isDoorAnimating: true })

    this._enterTimer = setTimeout(() => {
      this._enterTimer = 0
      if (getAccessToken()) {
        void this._routeAfterLoginCheck()
        return
      }
      wx.navigateTo({ url: '/pages/onboard/index' })
    }, 1200)
  },
})
