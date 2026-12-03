function asRecord(value) {
  return value && typeof value === 'object' && !Array.isArray(value) ? value : {}
}

function stringValue(value) {
  if (value === undefined || value === null) return ''
  return String(value).trim()
}

function booleanValue(value) {
  return value === true || value === 1 || value === '1' || value === 'true'
}

function isTerminalStatus(status) {
  return status === 'ack_success' || status === 'ack_failed' || status === 'timeout' || status === 'publish_failed'
}

function normalizeCommandEvent(payload) {
  const envelope = asRecord(payload)
  if (stringValue(envelope.event_type || envelope.eventType) !== 'device.command_changed') return null
  const data = asRecord(envelope.data)
  const commandId = stringValue(data.command_id || data.commandId)
  const status = stringValue(data.status)
  if (!commandId || !status) return null
  return {
    action: stringValue(data.action),
    commandId,
    deviceId: stringValue(data.device_id || data.deviceId),
    command: stringValue(data.command),
    status,
    result: asRecord(data.result),
    errorCode: stringValue(data.error_code || data.errorCode),
    errorMessage: stringValue(data.error_message || data.errorMessage),
    message: stringValue(data.message),
    resultReady: booleanValue(data.result_ready || data.resultReady),
    photoUrl: stringValue(data.photo_url || data.photoUrl),
    updatedAt: stringValue(data.updated_at || data.updatedAt),
  }
}

function createDeviceRealtimeManager(dependencies) {
  const client = dependencies.client
  const setTimer = dependencies.setTimer || setTimeout
  const clearTimer = dependencies.clearTimer || clearTimeout
  const waiters = new Map()
  const recentTerminal = new Map()
  let unsubscribeEvents = null

  function removeWaiter(commandId, waiter) {
    const group = waiters.get(commandId)
    if (!group) return
    group.delete(waiter)
    if (group.size === 0) waiters.delete(commandId)
  }

  function dispatchCommandEvent(event) {
    if (!isTerminalStatus(event.status)) return
    recentTerminal.set(event.commandId, event)
    if (recentTerminal.size > 200) {
      const oldest = recentTerminal.keys().next().value
      if (typeof oldest === 'string') recentTerminal.delete(oldest)
    }
    const group = waiters.get(event.commandId)
    if (!group) return
    waiters.delete(event.commandId)
    group.forEach((waiter) => {
      clearTimer(waiter.timer)
      waiter.resolve(event)
    })
  }

  function ensureSubscribed() {
    if (unsubscribeEvents) return
    unsubscribeEvents = client.subscribe('devices', (payload) => {
      const event = normalizeCommandEvent(payload)
      if (event) dispatchCommandEvent(event)
    })
  }

  function connect() {
    ensureSubscribed()
    return client.connect()
  }

  function waitForCommand(commandId, timeoutMs = 16500) {
    const cached = recentTerminal.get(commandId)
    if (cached) return Promise.resolve(cached)
    ensureSubscribed()
    void client.connect().catch(() => {
      /* 连接失败由超时后的单次 GET 恢复 */
    })
    return new Promise((resolve, reject) => {
      const waiter = {
        resolve,
        reject,
        timer: setTimer(() => {
          removeWaiter(commandId, waiter)
          reject(new Error('DEVICE_REALTIME_WAIT_TIMEOUT'))
        }, timeoutMs),
      }
      const group = waiters.get(commandId) || new Set()
      group.add(waiter)
      waiters.set(commandId, group)
    })
  }

  function disconnect() {
    if (unsubscribeEvents) unsubscribeEvents()
    unsubscribeEvents = null
  }

  return {
    connect,
    waitForCommand,
    disconnect,
    isConnected: () => client.isConnected(),
  }
}

let deviceRealtimeManager = null
if (typeof wx !== 'undefined') {
  const { centrifugeClient } = require('./centrifuge-client')
  deviceRealtimeManager = createDeviceRealtimeManager({ client: centrifugeClient })
}

module.exports = {
  createDeviceRealtimeManager,
  normalizeCommandEvent,
  deviceRealtimeManager,
}
