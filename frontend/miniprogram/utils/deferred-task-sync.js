/**
 * `task.changed` 的页面级同步闸门。
 * SSE 活跃时合并任务事件，SSE 结束后补拉一次权威任务快照。
 */
function createDeferredTaskSync(dependencies) {
  const isBlocked = dependencies.isBlocked
  const refresh = dependencies.refresh
  let pending = false
  let pendingFullSync = false
  const pendingTaskIds = new Set()
  let refreshingPromise = null

  function hasPending() {
    return pending
  }

  async function flush() {
    if (!pending || isBlocked()) return
    if (refreshingPromise) return refreshingPromise

    const request = {
      fullSync: pendingFullSync,
      taskIds: pendingFullSync ? [] : Array.from(pendingTaskIds),
    }
    pending = false
    pendingFullSync = false
    pendingTaskIds.clear()
    let succeeded = false
    refreshingPromise = Promise.resolve()
      .then(() => refresh(request))
      .then(() => { succeeded = true })
      .catch((error) => {
        pending = true
        if (request.fullSync) {
          pendingFullSync = true
          pendingTaskIds.clear()
        } else if (!pendingFullSync) {
          request.taskIds.forEach((taskId) => pendingTaskIds.add(taskId))
        }
        throw error
      })
      .finally(() => { refreshingPromise = null })
    await refreshingPromise

    if (succeeded && pending && !isBlocked()) return flush()
  }

  function request(taskId) {
    pending = true
    const normalizedTaskId = typeof taskId === 'string' ? taskId.trim() : ''
    if (!normalizedTaskId) {
      pendingFullSync = true
      pendingTaskIds.clear()
    } else if (!pendingFullSync) {
      pendingTaskIds.add(normalizedTaskId)
    }
    return flush()
  }

  function reset() {
    pending = false
    pendingFullSync = false
    pendingTaskIds.clear()
  }

  return { request, flush, hasPending, reset }
}

module.exports = { createDeferredTaskSync }
