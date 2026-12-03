/**
 * jsQR 1.4.0（Apache-2.0）UMD 构建，见 ./jsqr.js
 */
export type JsQrResult = { data: string } | null

export type JsQrFn = (
  data: Uint8ClampedArray,
  width: number,
  height: number,
  options?: { inversionAttempts?: 'dontInvert' | 'onlyInvert' | 'attemptBoth' | 'invertFirst' },
) => JsQrResult

// eslint-disable-next-line @typescript-eslint/no-require-imports
const mod = require('./jsqr.js') as JsQrFn | { default: JsQrFn }

const jsQR: JsQrFn = typeof mod === 'function' ? mod : mod.default

export default jsQR
