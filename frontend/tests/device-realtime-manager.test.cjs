const test = require('node:test')
const assert = require('node:assert/strict')

const { createDeviceRealtimeManager } = require('../miniprogram/utils/device-realtime-manager.js')

function createClientHarness() {
  let listener = null
  return {
    client: {
      connect: async () => {},
      isConnected: () => true,
      subscribe(kind, next) {
        assert.equal(kind, 'devices')
        listener = next
        return () => { listener = null }
      },
    },
    emit(payload) { listener(payload) },
  }
}

test('device command waiter resolves from the shared devices channel', async () => {
  const harness = createClientHarness()
  const manager = createDeviceRealtimeManager({ client: harness.client })

  const waiting = manager.waitForCommand('command-1', 1000)
  harness.emit({
    event_type: 'device.command_changed',
    data: {
      command_id: 'command-1',
      device_id: 'device-1',
      status: 'ack_success',
      result_ready: true,
      photo_url: 'https://example.test/photo.jpg',
    },
  })

  assert.deepEqual(await waiting, {
    action: '',
    commandId: 'command-1',
    deviceId: 'device-1',
    command: '',
    status: 'ack_success',
    result: {},
    errorCode: '',
    errorMessage: '',
    message: '',
    resultReady: true,
    photoUrl: 'https://example.test/photo.jpg',
    updatedAt: '',
  })
})
