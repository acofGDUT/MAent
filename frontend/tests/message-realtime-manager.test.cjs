const test = require('node:test')
const assert = require('node:assert/strict')

const { createWsManager } = require('../miniprogram/utils/ws-manager.js')

function createClientHarness() {
  let listener = null
  return {
    client: {
      connect: async () => {},
      isConnected: () => true,
      subscribe(kind, next) {
        assert.equal(kind, 'messages')
        listener = next
        return () => { listener = null }
      },
    },
    emit(payload) { listener(payload) },
  }
}

test('messages.changed wakes chat pages through the compatibility interface', async () => {
  const harness = createClientHarness()
  const manager = createWsManager({ client: harness.client })
  const received = []
  manager.onNewMessage((event) => received.push(event))

  manager.connect()
  harness.emit({
    event_type: 'messages.changed',
    trace_id: 'trace-1',
    data: {
      action: 'chat_messages_changed',
      session_id: 'session-1',
      assistant_message_id: 'message-2',
      sync_path: '/api/mojing/messages/sync',
    },
  })

  assert.deepEqual(received, [{
    type: 'NEW_MESSAGE',
    sessionId: 'session-1',
    messageId: 'message-2',
    senderType: 'ai',
    action: 'chat_messages_changed',
    syncPath: '/api/mojing/messages/sync',
    traceId: 'trace-1',
  }])
})
