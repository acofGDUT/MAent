function asRecord(value) {
  return value && typeof value === 'object' && !Array.isArray(value) ? value : {}
}

function stringValue(value) {
  if (value === undefined || value === null) return ''
  return String(value).trim()
}

function normalizeNotificationCreated(payload) {
  const envelope = asRecord(payload)
  if (stringValue(envelope.event_type || envelope.eventType) !== 'notification.created') return null
  const data = asRecord(envelope.data)
  const notificationId = stringValue(
    data.notification_key || data.notificationKey || envelope.source_id || envelope.sourceId,
  )
  if (!notificationId) return null
  return {
    notificationId,
    taskId: stringValue(data.task_id || data.taskId),
    serviceDomain: stringValue(data.service_domain || data.serviceDomain),
    status: stringValue(data.status),
    level: stringValue(data.level),
    title: stringValue(data.title),
    syncPath: stringValue(data.sync_path || data.syncPath),
    traceId: stringValue(envelope.trace_id || envelope.traceId || data.trace_id || data.traceId),
  }
}

function createNotificationRealtimeManager(dependencies) {
  const client = dependencies.client
  const listeners = new Set()
  let unsubscribeEvents = null

  function ensureSubscribed() {
    if (unsubscribeEvents) return
    unsubscribeEvents = client.subscribe('notifications', (payload) => {
      const event = normalizeNotificationCreated(payload)
      if (!event) return
      listeners.forEach((listener) => listener(event))
    })
  }

  function connect() {
    ensureSubscribed()
    return client.connect()
  }

  function disconnect() {
    if (unsubscribeEvents) unsubscribeEvents()
    unsubscribeEvents = null
  }

  function onNotificationCreated(listener) {
    ensureSubscribed()
    listeners.add(listener)
    return () => listeners.delete(listener)
  }

  return {
    connect,
    disconnect,
    isConnected: () => client.isConnected(),
    onNotificationCreated,
  }
}

let notificationRealtimeManager = null
if (typeof wx !== 'undefined') {
  const { centrifugeClient } = require('./centrifuge-client')
  notificationRealtimeManager = createNotificationRealtimeManager({ client: centrifugeClient })
}

module.exports = {
  createNotificationRealtimeManager,
  normalizeNotificationCreated,
  notificationRealtimeManager,
}
