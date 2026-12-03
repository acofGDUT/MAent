import jsQR from './jsqr-app'

const MAX_EDGE = 1000

/** 同层渲染 Canvas 2d 上下文（ typings 里 RenderingContext 为空占位） */
interface Canvas2dLike {
  drawImage(
    image: WechatMiniprogram.Image,
    dx: number,
    dy: number,
    dWidth: number,
    dHeight: number,
  ): void
  getImageData(sx: number, sy: number, sw: number, sh: number): WechatMiniprogram.ImageData
}

/**
 * 从本地图片路径解码首个二维码（canvas 2d + jsQR）。
 * @param page 当前页实例，用于 createSelectorQuery().in(page)
 */
export function decodeQrFromImagePath(
  page: WechatMiniprogram.Page.TrivialInstance | WechatMiniprogram.Component.TrivialInstance,
  tempFilePath: string,
): Promise<string | null> {
  return new Promise((resolve, reject) => {
    wx.getImageInfo({
      src: tempFilePath,
      success: (info) => {
        const w = info.width
        const h = info.height
        let dw = w
        let dh = h
        const maxEdge = Math.max(w, h)
        if (maxEdge > MAX_EDGE) {
          const s = MAX_EDGE / maxEdge
          dw = Math.floor(w * s)
          dh = Math.floor(h * s)
        }

        wx.createSelectorQuery()
          .in(page)
          .select('#albumQrCanvas')
          .fields({ node: true, size: true })
          .exec((res) => {
            const first = res?.[0] as
              | { node?: WechatMiniprogram.Canvas; width?: number; height?: number }
              | undefined
            const canvas = first?.node
            if (!canvas) {
              reject(new Error('albumQrCanvas not found'))
              return
            }
            const ctx = canvas.getContext('2d') as Canvas2dLike | null
            if (!ctx) {
              reject(new Error('canvas 2d context'))
              return
            }

            canvas.width = dw
            canvas.height = dh

            const img = canvas.createImage()
            img.onload = () => {
              try {
                ctx.drawImage(img, 0, 0, dw, dh)
                const imageData = ctx.getImageData(0, 0, dw, dh)
                const code = jsQR(imageData.data, imageData.width, imageData.height, {
                  inversionAttempts: 'attemptBoth',
                })
                resolve(code?.data ?? null)
              } catch (e) {
                reject(e instanceof Error ? e : new Error(String(e)))
              }
            }
            img.onerror = () => {
              reject(new Error('image load failed'))
            }
            img.src = tempFilePath
          })
      },
      fail: (e) => reject(new Error(e.errMsg || 'getImageInfo failed')),
    })
  })
}
