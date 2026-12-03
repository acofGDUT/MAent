const test = require('node:test')
const assert = require('node:assert/strict')

const { createDeferredMessageSync } = require('../miniprogram/utils/deferred-message-sync.js')

test('message changes during SSE are coalesced and synced once after SSE ends', async () => {
  let streaming = true
  let syncCount = 0
  const gate = createDeferredMessageSync({
    isBlocked: () => streaming,
    sync: async () => { syncCount += 1 },
  })

  await gate.request()
  await gate.request()
  await gate.request()
  assert.equal(syncCount, 0)
  assert.equal(gate.hasPending(), true)

  streaming = false
  await gate.flush()
  assert.equal(syncCount, 1)
  assert.equal(gate.hasPending(), false)
})

test('a change arriving during an active sync is fetched by one follow-up sync', async () => {
  let releaseFirst
  let syncCount = 0
  const gate = createDeferredMessageSync({
    isBlocked: () => false,
    sync: async () => {
      syncCount += 1
      if (syncCount === 1) await new Promise((resolve) => { releaseFirst = resolve })
    },
  })

  const first = gate.request()
  await Promise.resolve()
  const second = gate.request()
  releaseFirst()
  await Promise.all([first, second])

  assert.equal(syncCount, 2)
  assert.equal(gate.hasPending(), false)
})

test('a failed sync keeps pending state for a later foreground retry', async () => {
  let shouldFail = true
  let syncCount = 0
  const gate = createDeferredMessageSync({
    isBlocked: () => false,
    sync: async () => {
      syncCount += 1
      if (shouldFail) throw new Error('network unavailable')
    },
  })

  await assert.rejects(gate.request(), /network unavailable/)
  assert.equal(gate.hasPending(), true)

  shouldFail = false
  await gate.flush()
  assert.equal(syncCount, 2)
  assert.equal(gate.hasPending(), false)
})
