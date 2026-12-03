import { DeviceApi } from '../api/device'

export type BindStatus = 'bound' | 'unbound' | 'unknown'

/**
 * 仅用于登录后分流：
 * - bound：已有绑定设备，直接进对话
 * - unbound：无设备，进入绑定引导
 * - unknown：网络异常等无法确认（默认按已绑定处理，避免误导已绑定用户重复绑定）
 */
export async function getBindStatusForEntry(): Promise<BindStatus> {
  try {
    const res = await DeviceApi.getDeviceList({
      showLoading: false,
      showError: false,
    })
    if (res.code !== 0 || !Array.isArray(res.data)) return 'unknown'
    return res.data.length > 0 ? 'bound' : 'unbound'
  } catch {
    return 'unknown'
  }
}
