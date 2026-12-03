export interface MojingTask {
  card?: Record<string, unknown>
  cardDismissed?: boolean
  progressPercent?: number
  taskId: string
  taskType: string
  status: string
  stage: string
  stageLabel: string
  statusLabel: string
  title: string
  message: string
  failureMessage: string
  retryable: boolean
  contentId: string
  renderViewId: string
  detailUrl: string
  createdAt: string
  updatedAt: string
}

export interface MojingTaskResult {
  taskId: string
  contentId: string
  renderViewId: string
  detailUrl: string
  title: string
  summary: string
  traceId: string
}

export function normalizeTask(value: unknown): MojingTask | null
export function normalizeTaskResult(value: unknown): MojingTaskResult | null
export function isDismissedFailureRecord(value: unknown): boolean
export function latestRawTaskForType(value: unknown, taskType: string): Record<string, unknown> | null
export function latestTaskForType(value: unknown, taskType: string): MojingTask | null
export function normalizeTaskList(value: unknown): MojingTask[]
