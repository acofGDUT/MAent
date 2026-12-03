/**
 * Agent Journey API —— 上报"成长里程碑事件"到 Agent 后端,
 * 由 Agent 侧根据事件触发用户阶段(novice / explore / mature)切换。
 *
 * 后端路径: POST /app-api/agent/journey/event
 * 后端 Controller: AppAgentJourneyController
 *
 * 已知事件:
 * - skin_diary_entered           —— 深度报告页"唤醒肌肤日记"按钮点击;若当前 stage=novice 将升级到 explore
 * - first_deep_analysis_completed —— 首次深度分析完成(预留)
 *
 * 注意: 该接口幂等,前端可放心多次调用。
 */

import request, { type RequestCustom } from '../utils/request'

export interface JourneyEventResp {
  ok: boolean
  /** 升级前阶段 (Agent 返回) */
  stage_before?: string
  /** 升级后阶段 (Agent 返回) */
  stage_after?: string
  /** 本次是否真的发生了升级 */
  promoted?: boolean
  /** 错误信息(ok=false 时) */
  error?: string
}

export const AgentJourneyApi = {
  /**
   * 上报 Journey 事件。失败不会抛 toast,前端可忽略错误继续后续 UI 动作。
   */
  recordEvent(event: string, custom?: Partial<RequestCustom>) {
    return request<JourneyEventResp>({
      url: '/agent/journey/event',
      method: 'POST',
      data: { event },
      custom: {
        showLoading: false,
        showError: false,
        ...custom,
      },
    })
  },
}
