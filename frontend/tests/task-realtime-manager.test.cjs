const test = require('node:test')
const assert = require('node:assert/strict')

const { createCentrifugeClient } = require('../miniprogram/utils/centrifuge-client.js')
const { createTaskRealtimeManager } = require('../miniprogram/utils/task-realtime-manager.js')
const {
  latestRawTaskForType,
  latestTaskForType,
  normalizeTaskResult,
} = require('../miniprogram/utils/task-model.js')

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
  }
}

test('subscribed user receives normalized task change from Centrifuge', async () => {
  const harness = createSocketHarness()
  const client = createCentrifugeClient({
    getToken: async () => ({
      code: 0,
      data: {
        token: 'signed-token',
        channels: ['user:user-1:tasks'],
      },
    }),
    connectSocket: () => harness.socket,
    websocketUrl: 'wss://realtime.test/connection/websocket',
  })
  const manager = createTaskRealtimeManager({ client })
  const received = []
  manager.onTaskChanged((event) => received.push(event))

  const connected = manager.connect()
  await Promise.resolve()
  harness.open()
  assert.deepEqual(harness.sent[0].connect, {
    token: 'signed-token',
    name: 'mojing-miniprogram',
  })
  harness.message({ id: harness.sent[0].id, connect: {} })
  assert.deepEqual(harness.sent[1].subscribe, { channel: 'user:user-1:tasks' })
  harness.message({ id: harness.sent[1].id, subscribe: {} })
  await connected

  harness.message({
    push: {
      channel: 'user:user-1:tasks',
      pub: {
        data: {
          event_type: 'task.changed',
          source_type: 'task',
          source_id: 'deep-task-1',
          data: {
            task_id: 'deep-task-1',
            service_domain: 'deep_research',
            status: 'progress',
            stage: 'care_plan',
          },
        },
      },
    },
  })

  assert.deepEqual(received, [{
    taskId: 'deep-task-1',
    serviceDomain: 'deep_research',
    status: 'progress',
    stage: 'care_plan',
    traceId: '',
  }])
})

test('task snapshot selects the latest skincare cabinet task only', () => {
  const task = latestTaskForType({
    tasks: [
      { task_id: 'deep-1', task_type: 'deep_report', status: 'progress' },
      {
        task_id: 'cabinet-1',
        task_type: 'skincare_cabinet',
        status: 'progress',
        stage: 'product_recognition',
        stage_label: '正在识别产品',
      },
    ],
  }, 'skincare_cabinet')

  assert.deepEqual(task, {
    taskId: 'cabinet-1',
    taskType: 'skincare_cabinet',
    status: 'progress',
    stage: 'product_recognition',
    stageLabel: '正在识别产品',
    statusLabel: '',
    title: '',
    message: '',
    failureMessage: '',
    retryable: false,
    contentId: '',
    renderViewId: '',
    detailUrl: '',
    createdAt: '',
    updatedAt: '',
  })
})

test('task snapshot selects newest matching task even when backend returns oldest first', () => {
  const task = latestRawTaskForType({
    tasks: [
      {
        task_id: 'diary-old',
        task_type: 'skin_diary',
        status: 'completed',
        content_id: '46',
        updated_at: '2026-07-13T00:27:04+08:00',
      },
      {
        task_id: 'analysis-newer',
        task_type: 'analyze_skin',
        status: 'completed',
        updated_at: '2026-07-13T01:32:43+08:00',
      },
      {
        task_id: 'diary-new',
        task_type: 'skin_diary',
        status: 'completed',
        content_id: '48',
        updated_at: '2026-07-13T01:33:12+08:00',
      },
    ],
  }, 'skin_diary')

  assert.equal(task.task_id, 'diary-new')
  assert.equal(task.content_id, '48')
})

test('completed task result keeps content and render view identities distinct', () => {
  assert.deepEqual(normalizeTaskResult({
    task_id: 'diary-task-1',
    content_id: '35',
    render_view_id: '48',
    detail_url: '/pages/skin-diary-history-detail/index?historyRecordId=48',
    title: '肌肤日记',
    summary: '今日记录已完成',
  }), {
    taskId: 'diary-task-1',
    contentId: '35',
    renderViewId: '48',
    detailUrl: '/pages/skin-diary-history-detail/index?historyRecordId=48',
    title: '肌肤日记',
    summary: '今日记录已完成',
    traceId: '',
  })
})
