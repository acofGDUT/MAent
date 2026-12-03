/**
 * 小程序唯一 Centrifuge 连接。
 * Centrifuge 只发送变化提醒；业务适配器收到事件后再读取 HTTP 权威数据。
 */

function asRecord(value) {
  return value && typeof value === 'object' && !Array.isArray(value) ? value : {}
}

function stringValue(value) {
  if (value === undefined || value === null) return ''
  return String(value).trim()
}

function channelKind(channel) {
  const parts = stringValue(channel).split(':')
  return parts.length >= 3 ? parts[parts.length - 1] : ''
}

function createCentrifugeClient(dependencies) {
  const getToken = dependencies.getToken
  const connectSocket = dependencies.connectSocket
  const websocketUrl = dependencies.websocketUrl
  const setTimer = dependencies.setTimer || setTimeout
  const clearTimer = dependencies.clearTimer || clearTimeout
  const now = dependencies.now || Date.now
  const listeners = new Map()
  const syncListeners = new Set()

  let socket = null
  let connected = false
  let connectingPromise = null
  let reconnectTimer = null
  let refreshTimer = null
  let reconnectAttempts = 0
  let manuallyClosed = false
  let desiredConnection = false
  let hasConnectedBefore = false
  let nextCommandId = 1
  let connectCommandId = 0
  let channels = []
  let commandChannels = new Map()
  let subscribedChannels = new Set()

  function send(command) {
    if (socket) socket.send({ data: JSON.stringify(command) })
  }

  function emitSync(reason) {
    syncListeners.forEach((listener) => listener({ reason }))
  }

  function dispatch(channel, payload) {
    const group = listeners.get(channelKind(channel))
    if (!group) return
    group.forEach((listener) => listener(payload))
  }

  function cleanupSocket(closeSocket) {
    connected = false
    if (refreshTimer) {
      clearTimer(refreshTimer)
      refreshTimer = null
    }
    subscribedChannels = new Set()
    commandChannels = new Map()
    if (!socket) return
    const current = socket
    socket = null
    if (closeSocket) {
      try { current.close({}) } catch (_) { /* ignore */ }
    }
  }

  function scheduleReconnect() {
    if (reconnectTimer || manuallyClosed || !desiredConnection) return
    const delay = Math.min(1000 * Math.pow(2, reconnectAttempts), 30000)
    reconnectAttempts += 1
    reconnectTimer = setTimer(() => {
      reconnectTimer = null
      connect().catch(() => scheduleReconnect())
    }, delay)
  }

  function scheduleTokenRefresh(expiresAt) {
    const expiresAtMs = Date.parse(stringValue(expiresAt))
    if (!Number.isFinite(expiresAtMs)) return
    const delay = Math.max(expiresAtMs - now() - 60000, 1000)
    refreshTimer = setTimer(() => {
      refreshTimer = null
      cleanupSocket(true)
      connect().catch(() => scheduleReconnect())
    }, delay)
  }

  function markConnected(resolve, expiresAt) {
    if (subscribedChannels.size !== channels.length) return
    connected = true
    reconnectAttempts = 0
    const reason = hasConnectedBefore ? 'reconnected' : 'connected'
    hasConnectedBefore = true
    scheduleTokenRefresh(expiresAt)
    emitSync(reason)
    resolve()
  }

  function handleIncoming(raw, resolve, reject, expiresAt) {
    const text = typeof raw === 'string' ? raw : ''
    if (!text) return
    text.split('\n').map((item) => item.trim()).filter(Boolean).forEach((packet) => {
      let reply
      try { reply = JSON.parse(packet) } catch (_) { return }
      if (Object.keys(reply).length === 0) {
        send({})
        return
      }
      if (reply.error) {
        reject(new Error(reply.error.message || `Centrifuge错误 ${reply.error.code || ''}`))
        return
      }
      if (reply.id === connectCommandId && reply.connect) {
        const serverSubscriptions = asRecord(reply.connect.subs)
        channels.forEach((channel) => {
          if (Object.prototype.hasOwnProperty.call(serverSubscriptions, channel)) {
            subscribedChannels.add(channel)
            return
          }
          const commandId = nextCommandId++
          commandChannels.set(commandId, channel)
          send({ id: commandId, subscribe: { channel } })
        })
        markConnected(resolve, expiresAt)
        return
      }
      const subscribedChannel = commandChannels.get(reply.id)
      if (subscribedChannel && reply.subscribe) {
        commandChannels.delete(reply.id)
        subscribedChannels.add(subscribedChannel)
        markConnected(resolve, expiresAt)
        return
      }
      if (reply.push && reply.push.channel) {
        dispatch(reply.push.channel, reply.push.pub && reply.push.pub.data)
      }
    })
  }

  async function openConnection() {
    const tokenResponse = await getToken()
    const data = tokenResponse && tokenResponse.data ? tokenResponse.data : {}
    channels = Array.isArray(data.channels) ? data.channels.map(stringValue).filter(Boolean) : []
    if (tokenResponse.code !== 0 || !data.token || channels.length === 0) {
      throw new Error(tokenResponse.msg || '获取实时连接凭证失败')
    }
    cleanupSocket(true)

    await new Promise((resolve, reject) => {
      let settled = false
      const succeed = () => {
        if (settled) return
        settled = true
        resolve()
      }
      const fail = (error) => {
        if (settled) return
        settled = true
        reject(error)
      }
      const current = connectSocket({ url: websocketUrl })
      socket = current
      current.onOpen(() => {
        connectCommandId = nextCommandId++
        send({ id: connectCommandId, connect: { token: data.token, name: 'mojing-miniprogram' } })
      })
      current.onMessage((message) => handleIncoming(message.data, succeed, fail, data.expiresAt))
      current.onError((error) => fail(new Error(stringValue(asRecord(error).errMsg) || '实时连接失败')))
      current.onClose(() => {
        const wasConnected = connected
        connected = false
        if (socket === current) socket = null
        if (!settled) fail(new Error('实时连接已关闭'))
        if (!manuallyClosed && wasConnected) {
          emitSync('disconnected')
          scheduleReconnect()
        }
      })
    })
  }

  function connect() {
    desiredConnection = true
    if (connected) return Promise.resolve()
    if (connectingPromise) return connectingPromise
    manuallyClosed = false
    connectingPromise = openConnection()
      .catch((error) => {
        cleanupSocket(true)
        scheduleReconnect()
        throw error
      })
      .finally(() => { connectingPromise = null })
    return connectingPromise
  }

  function disconnect() {
    desiredConnection = false
    manuallyClosed = true
    if (reconnectTimer) {
      clearTimer(reconnectTimer)
      reconnectTimer = null
    }
    cleanupSocket(true)
  }

  function subscribe(kind, listener) {
    const group = listeners.get(kind) || new Set()
    group.add(listener)
    listeners.set(kind, group)
    return () => {
      group.delete(listener)
      if (group.size === 0) listeners.delete(kind)
    }
  }

  function onSyncRequired(listener) {
    syncListeners.add(listener)
    return () => syncListeners.delete(listener)
  }

  return {
    connect,
    disconnect,
    isConnected: () => connected,
    subscribe,
    onSyncRequired,
  }
}

let centrifugeClient = null
if (typeof wx !== 'undefined') {
  const RealtimeApi = require('../api/realtime').default
  const { DEVICE_REALTIME_WEBSOCKET_URL } = require('../config/api')
  centrifugeClient = createCentrifugeClient({
    getToken: () => RealtimeApi.getToken(),
    connectSocket: (options) => wx.connectSocket(options),
    websocketUrl: DEVICE_REALTIME_WEBSOCKET_URL,
  })
}

module.exports = {
  createCentrifugeClient,
  centrifugeClient,
}
