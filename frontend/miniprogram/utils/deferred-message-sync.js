/**
 * `messages.changed` 的页面级同步闸门。
 * SSE 活跃时只记录一次 pending；SSE 结束后由页面调用 flush 补一次权威增量同步。
 */
function createDeferredMessageSync(dependencies) {
  const isBlocked = dependencies.isBlocked
  const sync = dependencies.sync
  let pending = false
  let syncingPromise = null

  function hasPending() {
    return pending
  }

  async function flush() {
    if (!pending || isBlocked()) return
    if (syncingPromise) return syncingPromise

    pending = false
    let succeeded = false
    syncingPromise = Promise.resolve()
      .then(sync)
      .then(() => { succeeded = true })
      .catch((error) => {
        pending = true
        throw error
      })
      .finally(() => { syncingPromise = null })
    await syncingPromise

    // 同步执行期间又到达新事件时，再补一次；失败时保留 pending，等待下次事件/onShow 重试。
    if (succeeded && pending && !isBlocked()) return flush()
  }

  function request() {
    pending = true
    return flush()
  }

  function reset() {
    pending = false
  }

  return { request, flush, hasPending, reset }
}

module.exports = { createDeferredMessageSync }
