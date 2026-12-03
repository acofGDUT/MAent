/**
 * 精灵服务 — 消息通知开关与后端同步
 * 对齐 ruoyi-vue-pro `AppMemberUserController#updateMessageNotifyEnabled`（`AppMemberUserMessageNotifyUpdateReqVO`）
 */
import request from '../utils/request'

export interface SyncMessageNotifyBody {
  enabled: boolean
}

/**
 * 将用户「订阅消息 / 推送通知」开关同步到服务端。
 * @returns 芋道 CommonResult；code === 0 表示成功
 */
export function syncMessageNotifyEnabled(enabled: boolean) {
  return request<unknown>({
    url: '/member/user/message-notify-enabled',
    method: 'PUT',
    data: { enabled } satisfies SyncMessageNotifyBody,
    custom: { showError: false, showLoading: false },
  })
}
