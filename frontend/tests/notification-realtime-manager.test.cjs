const test = require('node:test')
const assert = require('node:assert/strict')

const { createNotificationRealtimeManager } = require('../miniprogram/utils/notification-realtime-manager.js')

test('notification.created is exposed through the notifications adapter', () => {
  let channelListener = null
  const manager = createNotificationRealtimeManager({
    client: {
      connect: async () => {},
      isConnected: () => true,
      subscribe(kind, listener) {
        assert.equal(kind, 'notifications')
        channelListener = listener
        return () => { channelListener = null }
      },
    },
  })
  const received = []
  manager.onNotificationCreated((event) => received.push(event))

  channelListener({
    event_type: 'notification.created',
    source_id: 'deep_research:task-1:completed',
    trace_id: 'trace-1',
    data: {
      task_id: 'task-1',
      service_domain: 'deep_research',
      status: 'completed',
      level: 'info',
      title: '深度报告已完成',
      sync_path: '/api/mojing/notifications/sync',
    },
  })

  assert.deepEqual(received, [{
    notificationId: 'deep_research:task-1:completed',
    taskId: 'task-1',
    serviceDomain: 'deep_research',
    status: 'completed',
    level: 'info',
    title: '深度报告已完成',
    syncPath: '/api/mojing/notifications/sync',
    traceId: 'trace-1',
  }])
})
