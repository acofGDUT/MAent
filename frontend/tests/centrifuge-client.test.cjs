const test = require('node:test')
const assert = require('node:assert/strict')

const { createCentrifugeClient } = require('../miniprogram/utils/centrifuge-client.js')

function createSocketHarness() {
  const sent = []
  const handlers = {}
  const socket = {
    onOpen(handler) { handlers.open = handler },
    onMessage(handler) { handlers.message = handler },
    onError(handler) { handlers.error = handler },
    onClose(handler) { handlers.close = handler },
    send({ data }) { sent.push(JSON.parse(data)) },
    close() {},
  }
  return {
    socket,
    sent,
    open() { handlers.open() },
    message(packet) { handlers.message({ data: JSON.stringify(packet) }) },
    close() { handlers.close() },
    error(message = 'network error') { handlers.error({ errMsg: message }) },
  }
}

test('one connection subscribes every active user channel', async () => {
  const harness = createSocketHarness()
  let socketCount = 0
  const client = createCentrifugeClient({
    getToken: async () => ({
      code: 0,
      data: {
        token: 'signed-token',
        channels: ['user:user-1:tasks', 'user:user-1:messages'],
      },
    }),
    connectSocket: () => {
      socketCount += 1
      return harness.socket
    },
    websocketUrl: 'wss://realtime.test/connection/websocket',
  })
  client.subscribe('tasks', () => {})
  client.subscribe('messages', () => {})

  const connected = client.connect()
  await Promise.resolve()
  harness.open()
  harness.message({ id: harness.sent[0].id, connect: {} })
  const subscriptions = harness.sent.slice(1)
  subscriptions.forEach((command) => {
    harness.message({ id: command.id, subscribe: {} })
  })
  await connected

  assert.equal(socketCount, 1)
  assert.deepEqual(
    subscriptions.map((command) => command.subscribe.channel).sort(),
    ['user:user-1:messages', 'user:user-1:tasks'],
  )
})

test('the shared connection renews its token before expiry', async () => {
  const harnesses = [createSocketHarness(), createSocketHarness()]
  const timers = []
  let socketCount = 0
  const client = createCentrifugeClient({
    getToken: async () => ({
      code: 0,
      data: {
        token: `signed-token-${socketCount + 1}`,
        channels: ['user:user-1:tasks'],
        expiresAt: '2026-07-12T02:02:00.000Z',
      },
    }),
    connectSocket: () => harnesses[socketCount++].socket,
    websocketUrl: 'wss://realtime.test/connection/websocket',
    now: () => Date.parse('2026-07-12T02:00:00.000Z'),
    setTimer(callback, delay) {
      timers.push({ callback, delay })
      return timers.length
    },
    clearTimer() {},
  })
  client.subscribe('tasks', () => {})

  const connected = client.connect()
  await Promise.resolve()
  harnesses[0].open()
  harnesses[0].message({ id: harnesses[0].sent[0].id, connect: {} })
  harnesses[0].message({ id: harnesses[0].sent[1].id, subscribe: {} })
  await connected

  assert.equal(timers[0].delay, 60000)
  timers[0].callback()
  await Promise.resolve()
  await Promise.resolve()
  assert.equal(socketCount, 2)
})

test('an authenticated shared connection reconnects without page listeners', async () => {
  const harnesses = [createSocketHarness(), createSocketHarness()]
  const timers = []
  let socketCount = 0
  const client = createCentrifugeClient({
    getToken: async () => ({
      code: 0,
      data: { token: 'signed-token', channels: ['user:user-1:notifications'] },
    }),
    connectSocket: () => harnesses[socketCount++].socket,
    websocketUrl: 'wss://realtime.test/connection/websocket',
    setTimer(callback, delay) {
      timers.push({ callback, delay })
      return timers.length
    },
    clearTimer() {},
  })

  const connected = client.connect()
  await Promise.resolve()
  harnesses[0].open()
  harnesses[0].message({ id: harnesses[0].sent[0].id, connect: {} })
  harnesses[0].message({ id: harnesses[0].sent[1].id, subscribe: {} })
  await connected
  harnesses[0].close()

  assert.equal(timers[0].delay, 1000)
  timers[0].callback()
  await Promise.resolve()
  await Promise.resolve()
  assert.equal(socketCount, 2)
})

test('an initial socket failure enters the shared reconnect policy', async () => {
  const harness = createSocketHarness()
  const timers = []
  const client = createCentrifugeClient({
    getToken: async () => ({
      code: 0,
      data: { token: 'signed-token', channels: ['user:user-1:tasks'] },
    }),
    connectSocket: () => harness.socket,
    websocketUrl: 'wss://realtime.test/connection/websocket',
    setTimer(callback, delay) {
      timers.push({ callback, delay })
      return timers.length
    },
    clearTimer() {},
  })

  const connecting = client.connect()
  await Promise.resolve()
  harness.error('handshake failed')
  await assert.rejects(connecting, /handshake failed/)

  assert.equal(timers[0].delay, 1000)
})
