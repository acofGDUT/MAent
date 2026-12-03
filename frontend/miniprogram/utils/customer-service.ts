/**
 * 联系客服弹窗：展示号与拨号号（与 profile / 绑定流程等共用）
 * 上线前请替换为正式虚拟号 / 400 号码。
 */
export const CUSTOMER_SERVICE_PHONE_DISPLAY = '400-888-0123'
/** 实际拨号用字符串，仅数字；若为空则从 DISPLAY 中自动提取数字。 */
export const CUSTOMER_SERVICE_PHONE_DIAL = ''

export function digitsForPhoneCall(display: string, dial: string): string {
  const fromDial = (dial || '').replace(/\D/g, '')
  if (fromDial) return fromDial
  return (display || '').replace(/\D/g, '')
}
