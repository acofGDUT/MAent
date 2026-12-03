/**
 * 对话被动消息兼容适配器。
 * 名称保留以兼容现有页面；底层已统一为共享 Centrifuge `messages` 频道。
 * 用户主动发起的 AI token 流仍走 HTTP SSE。
 */

function asRecord(value) {
  return value && typeof value === 'object' && !Array.isArray(value) ? value : {}
}

function stringValue(value) {
  if (value === undefined || value === null) return ''
  return String(value).trim()
}

function normalizeMessageChanged(payload) {
  const envelope = asRecord(payload)
  if (stringValue(envelope.event_type || envelope.eventType) !== 'messages.changed') return null
  const data = asRecord(envelope.data)
  const sessionId = stringValue(data.session_id || data.sessionId || envelope.source_id || envelope.sourceId)
  if (!sessionId) return null
  return {
    type: 'NEW_MESSAGE',
    sessionId,
    messageId: stringValue(
      data.assistant_message_id || data.assistantMessageId ||
      data.user_message_id || data.userMessageId,
    ),
    senderType: 'ai',
    action: stringValue(data.action),
    syncPath: stringValue(data.sync_path || data.syncPath),
    traceId: stringValue(envelope.trace_id || envelope.traceId || data.trace_id || data.traceId),
  }
}

function normalizeMessageChunk(payload) {
  const envelope = asRecord(payload)
  if (stringValue(envelope.event_type || envelope.eventType) !== 'messages.chunk') return null
  const data = asRecord(envelope.data)
  const sessionId = stringValue(data.session_id || data.sessionId || envelope.source_id || envelope.sourceId)
  if (!sessionId) return null
  return {
    type: 'MESSAGE_CHUNK',
    sessionId,
    messageId: stringValue(data.message_id || data.messageId),
    text: stringValue(data.text),
    userText: stringValue(data.user_text || data.userText),
    final: Boolean(data.final),
    persisted: typeof data.persisted === 'boolean' ? data.persisted : undefined,
    ingressId: stringValue(data.ingress_id || data.ingressId),
    seq: Number(data.seq) || 0,
    action: stringValue(data.action),
    syncPath: stringValue(data.sync_path || data.syncPath),
    traceId: stringValue(envelope.trace_id || envelope.traceId || data.trace_id || data.traceId),
  }
}

function createWsManager(dependencies) {
  const client = dependencies.client
  const listeners = new Set()
  const chunkListeners = new Set()
  let unsubscribeEvents = null

  function ensureSubscribed() {
    if (unsubscribeEvents) return
    unsubscribeEvents = client.subscribe('messages', (payload) => {
      const changed = normalizeMessageChanged(payload)
      if (changed) {
        listeners.forEach((listener) => {
          try { listener(changed) } catch (error) {
            if (typeof console !== 'undefined') console.error('[WsManager] listener error', error)
          }
        })
        return
      }
      const chunk = normalizeMessageChunk(payload)
      if (chunk) {
        chunkListeners.forEach((listener) => {
          try { listener(chunk) } catch (error) {
            if (typeof console !== 'undefined') console.error('[WsManager] chunk listener error', error)
          }
        })
      }
    })
  }

  function connect() {
    ensureSubscribed()
    void client.connect().catch((error) => {
      if (typeof console !== 'undefined') console.error('[WsManager] 共享实时连接失败', error)
    })
  }

  function disconnect() {
    if (unsubscribeEvents) unsubscribeEvents()
    unsubscribeEvents = null
  }

  function onNewMessage(listener) {
    ensureSubscribed()
    listeners.add(listener)
    return () => listeners.delete(listener)
  }

  function onMessageChunk(listener) {
    ensureSubscribed()
    chunkListeners.add(listener)
    return () => chunkListeners.delete(listener)
  }

  return {
    connect,
    disconnect,
    onNewMessage,
    onMessageChunk,
    isActive: () => client.isConnected(),
  }
}

let wsManager = null
if (typeof wx !== 'undefined') {
  const { centrifugeClient } = require('./centrifuge-client')
  wsManager = createWsManager({ client: centrifugeClient })
}

module.exports = {
  createWsManager,
  normalizeMessageChanged,
  normalizeMessageChunk,
  wsManager,
}
