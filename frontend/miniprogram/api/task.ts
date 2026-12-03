import request, { type RequestCustom } from '../utils/request'
import {
  latestTaskForType,
  normalizeTask,
  normalizeTaskList,
  normalizeTaskResult,
  type MojingTask,
  type MojingTaskResult,
} from '../utils/task-model'

const silentRequest: Partial<RequestCustom> = {
  showLoading: false,
  showSuccess: false,
  showError: false,
}

export const TaskApi = {
  hasCompletedSkinAnalysis() {
    return request<unknown>({
      url: '/mojing/tasks',
      method: 'GET',
      params: { limit: 1, task_type: 'analyze_skin', status: 'completed' },
      custom: { ...silentRequest },
    }).then((resp) => ({ ...resp, data: normalizeTaskList(resp.data)
      .some((task) => task.taskType === 'analyze_skin' && task.status === 'completed') }))
  },
  action(taskId: string, action: 'retry' | 'cancel' | 'dismiss', idempotencyKey: string) {
    return request<unknown>({
      url: `/mojing/tasks/${encodeURIComponent(taskId)}/${action}`,
      method: 'POST',
      data: { idempotency_key: idempotencyKey },
      custom: { ...silentRequest },
    }).then((resp) => {
      // HotGo 的标准控制器响应可能是 data={task_id,status}，也可能是
      // data={result:{task_id,status}}；统一成页面使用的形状。
      const envelope = resp.data && typeof resp.data === 'object'
        ? resp.data as Record<string, unknown>
        : {}
      const raw = envelope.result && typeof envelope.result === 'object'
        ? envelope.result as Record<string, unknown>
        : envelope
      return {
        ...resp,
        data: {
          task_id: String(raw.task_id || raw.taskId || '').trim(),
          status: String(raw.status || '').trim(),
        },
      }
    })
  },
  get(taskId: string, custom?: Partial<RequestCustom>) {
    return request<unknown>({
      url: `/mojing/tasks/${encodeURIComponent(taskId)}`,
      method: 'GET',
      custom: { ...silentRequest, ...(custom || {}) },
    }).then((resp) => {
      const envelope = resp.data as { task?: unknown } | undefined
      return { ...resp, data: normalizeTask(envelope?.task || resp.data) }
    })
  },

  getResult(taskId: string, custom?: Partial<RequestCustom>) {
    return request<unknown>({
      url: `/mojing/tasks/${encodeURIComponent(taskId)}/result`,
      method: 'GET',
      custom: { ...silentRequest, ...(custom || {}) },
    }).then((resp) => {
      const envelope = resp.data as { result?: unknown } | undefined
      return { ...resp, data: normalizeTaskResult(envelope?.result || resp.data) }
    })
  },

  getLatestForType(taskType: string, custom?: Partial<RequestCustom>) {
    return request<unknown>({
      url: '/mojing/tasks',
      method: 'GET',
      params: { limit: 20, task_type: taskType },
      custom: { ...silentRequest, ...(custom || {}) },
    }).then((resp) => ({ ...resp, data: latestTaskForType(resp.data, taskType) }))
  },

  list(custom?: Partial<RequestCustom>) {
    return request<unknown>({
      url: '/mojing/tasks',
      method: 'GET',
      params: { limit: 20 },
      custom: { ...silentRequest, ...(custom || {}) },
    }).then((resp) => ({ ...resp, data: normalizeTaskList(resp.data) }))
  },
}

export type { MojingTask, MojingTaskResult }
export default TaskApi
