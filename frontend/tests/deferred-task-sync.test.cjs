const test = require('node:test')
const assert = require('node:assert/strict')

const { createDeferredTaskSync } = require('../miniprogram/utils/deferred-task-sync.js')

test('task changes received during SSE are refreshed once after SSE ends', async () => {
  let streaming = true
  let refreshCount = 0
  const gate = createDeferredTaskSync({
    isBlocked: () => streaming,
    refresh: async () => { refreshCount += 1 },
  })

  await gate.request()
  await gate.request()
  await gate.request()
  assert.equal(refreshCount, 0)
  assert.equal(gate.hasPending(), true)

  streaming = false
  await gate.flush()
  assert.equal(refreshCount, 1)
  assert.equal(gate.hasPending(), false)
})

test('task change arriving during refresh schedules one authoritative follow-up', async () => {
  let releaseFirst
  let refreshCount = 0
  const gate = createDeferredTaskSync({
    isBlocked: () => false,
    refresh: async () => {
      refreshCount += 1
      if (refreshCount === 1) await new Promise((resolve) => { releaseFirst = resolve })
    },
  })

  const first = gate.request()
  await Promise.resolve()
  const second = gate.request()
  releaseFirst()
  await Promise.all([first, second])

  assert.equal(refreshCount, 2)
  assert.equal(gate.hasPending(), false)
})

test('failed task refresh remains pending for foreground retry', async () => {
  let shouldFail = true
  let refreshCount = 0
  const gate = createDeferredTaskSync({
    isBlocked: () => false,
    refresh: async () => {
      refreshCount += 1
      if (shouldFail) throw new Error('snapshot unavailable')
    },
  })

  await assert.rejects(gate.request(), /snapshot unavailable/)
  assert.equal(gate.hasPending(), true)

  shouldFail = false
  await gate.flush()
  assert.equal(refreshCount, 2)
  assert.equal(gate.hasPending(), false)
})

test('task changes retain exact task ids while SSE is active', async () => {
  let streaming = true
  const refreshes = []
  const gate = createDeferredTaskSync({
    isBlocked: () => streaming,
    refresh: async (request) => { refreshes.push(request) },
  })

  await gate.request('skin-task-1')
  await gate.request('skin-task-1')
  await gate.request('deep-task-2')
  assert.deepEqual(refreshes, [])

  streaming = false
  await gate.flush()
  assert.deepEqual(refreshes, [{
    fullSync: false,
    taskIds: ['skin-task-1', 'deep-task-2'],
  }])
})
