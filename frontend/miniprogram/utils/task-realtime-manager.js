/**
 * 用户任务领域适配器。
 * 物理连接、鉴权、订阅与重连全部由共享 Centrifuge 客户端负责。
 */

function asRecord(value) {
  return value && typeof value === 'object' && !Array.isArray(value) ? value : {}
}

function stringValue(value) {
  if (value === undefined || value === null) return ''
  return String(value).trim()
}

function normalizeTaskChanged(payload) {
  const envelope = asRecord(payload)
  if (stringValue(envelope.event_type || envelope.eventType) !== 'task.changed') return null
  const data = asRecord(envelope.data)
  const taskId = stringValue(data.task_id || data.taskId || envelope.source_id || envelope.sourceId)
  if (!taskId) return null
  return {
    taskId,
    serviceDomain: stringValue(data.service_domain || data.serviceDomain),
    status: stringValue(data.status),
    stage: stringValue(data.stage),
    traceId: stringValue(data.trace_id || data.traceId || envelope.trace_id || envelope.traceId),
  }
}

function createTaskRealtimeManager(dependencies) {
  const client = dependencies.client
  const listeners = new Set()
  const syncListeners = new Set()
  let unsubscribeEvents = null
  let unsubscribeSync = null

  function ensureSubscribed() {
    if (!unsubscribeEvents) {
      unsubscribeEvents = client.subscribe('tasks', (payload) => {
        const event = normalizeTaskChanged(payload)
        if (!event) return
        listeners.forEach((listener) => listener(event))
        syncListeners.forEach((listener) => listener({ reason: 'task.changed', event }))
      })
    }
    if (!unsubscribeSync) {
      unsubscribeSync = client.onSyncRequired((signal) => {
        syncListeners.forEach((listener) => listener(signal))
      })
    }
  }

  function connect() {
    ensureSubscribed()
    return client.connect()
  }

  function disconnect() {
    if (unsubscribeEvents) unsubscribeEvents()
    if (unsubscribeSync) unsubscribeSync()
    unsubscribeEvents = null
    unsubscribeSync = null
  }

  function onTaskChanged(listener) {
    ensureSubscribed()
    listeners.add(listener)
    return () => listeners.delete(listener)
  }

  function onSyncRequired(listener) {
    ensureSubscribed()
    syncListeners.add(listener)
    return () => syncListeners.delete(listener)
  }

  return {
    connect,
    disconnect,
    isConnected: () => client.isConnected(),
    onTaskChanged,
    onSyncRequired,
  }
}

let taskRealtimeManager = null
if (typeof wx !== 'undefined') {
  const { centrifugeClient } = require('./centrifuge-client')
  taskRealtimeManager = createTaskRealtimeManager({ client: centrifugeClient })
}

module.exports = {
  createTaskRealtimeManager,
  normalizeTaskChanged,
  taskRealtimeManager,
}
