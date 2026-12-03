function record(value) {
  return value && typeof value === 'object' && !Array.isArray(value) ? value : {}
}

function text(value) {
  return value === undefined || value === null ? '' : String(value).trim()
}

function normalizeTask(value) {
  const task = record(value)
  const taskId = text(task.task_id || task.taskId)
  if (!taskId) return null
  const normalized = {
    taskId,
    taskType: text(task.task_type || task.taskType),
    status: text(task.status),
    stage: text(task.stage || task.stage_code || task.stageCode),
    stageLabel: text(task.stage_label || task.stageLabel || task.stage_name || task.stageName),
    statusLabel: text(task.status_label || task.statusLabel),
    title: text(task.title),
    message: text(task.message),
    failureMessage: text(task.failure_message || task.failureMessage),
    retryable: Boolean(task.retryable),
    contentId: text(task.content_id || task.contentId),
    renderViewId: text(task.render_view_id || task.renderViewId),
    detailUrl: text(task.detail_url || task.detailUrl),
    createdAt: text(task.created_at || task.createdAt),
    updatedAt: text(task.updated_at || task.updatedAt),
  }
  const progressPercent = task.progress_percent ?? task.progressPercent
  if (task.card && typeof task.card === 'object' && !Array.isArray(task.card)) {
    normalized.card = task.card
  }
  if (task.card_dismissed || task.cardDismissed) {
    normalized.cardDismissed = true
  }
  if (typeof progressPercent === 'number' && Number.isFinite(progressPercent)) {
    normalized.progressPercent = progressPercent
  }
  return normalized
}

function normalizeTaskResult(value) {
  const result = record(value)
  const taskId = text(result.task_id || result.taskId)
  if (!taskId) return null
  return {
    taskId,
    contentId: text(result.content_id || result.contentId),
    renderViewId: text(result.render_view_id || result.renderViewId),
    detailUrl: text(result.detail_url || result.detailUrl),
    title: text(result.title),
    summary: text(result.summary),
    traceId: text(result.trace_id || result.traceId),
  }
}

function taskTimestamp(value) {
  const task = record(value)
  const raw = text(
    task.updated_at || task.updatedAt ||
    task.status_changed_at || task.statusChangedAt ||
    task.created_at || task.createdAt,
  )
  if (!raw) return Number.NEGATIVE_INFINITY
  const timestamp = Date.parse(raw)
  return Number.isFinite(timestamp) ? timestamp : Number.NEGATIVE_INFINITY
}

function isDismissedFailureRecord(value) {
  const task = record(value)
  const nested = record(task.task)
  const source = text(nested.task_id || nested.taskId) ? nested : task
  const status = text(source.status)
  return Boolean(source.card_dismissed || source.cardDismissed)
    && (status === 'failed' || status === 'cancelled')
}

function latestRawTaskForType(value, taskType) {
  const envelope = record(value)
  const tasks = Array.isArray(envelope.tasks) ? envelope.tasks : []
  let latest = null
  let latestTimestamp = Number.NEGATIVE_INFINITY
  for (const value of tasks) {
    const raw = record(value)
    if (text(raw.task_type || raw.taskType) !== taskType) continue
    if (isDismissedFailureRecord(raw)) continue
    const timestamp = taskTimestamp(raw)
    if (!latest || timestamp > latestTimestamp) {
      latest = raw
      latestTimestamp = timestamp
    }
  }
  return latest
}

function latestTaskForType(value, taskType) {
  return normalizeTask(latestRawTaskForType(value, taskType))
}

function normalizeTaskList(value) {
  const envelope = record(value)
  const rawList = Array.isArray(envelope.tasks)
    ? envelope.tasks
    : Array.isArray(value)
      ? value
      : []
  const list = []
  for (const item of rawList) {
    const task = normalizeTask(item)
    if (task) list.push(task)
  }
  return list
}

module.exports = {
  normalizeTask,
  normalizeTaskResult,
  isDismissedFailureRecord,
  latestRawTaskForType,
  latestTaskForType,
  normalizeTaskList,
}
