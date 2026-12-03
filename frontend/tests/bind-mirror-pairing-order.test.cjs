const assert = require('node:assert/strict')
const fs = require('node:fs')
const Module = require('node:module')
const path = require('node:path')
const test = require('node:test')
const ts = require('typescript')

const root = path.resolve(__dirname, '..')
const originalTsLoader = Module._extensions['.ts']

Module._extensions['.ts'] = function compileTypeScript(module, filename) {
  const source = fs.readFileSync(filename, 'utf8')
  const output = ts.transpileModule(source, {
    compilerOptions: {
      module: ts.ModuleKind.CommonJS,
      target: ts.ScriptTarget.ES2020,
      esModuleInterop: true,
    },
    fileName: filename,
  }).outputText
  module._compile(output, filename)
}

test.after(() => {
  Module._extensions['.ts'] = originalTsLoader
})

function deferred() {
  let resolve
  let reject
  const promise = new Promise((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

function loadBindMirrorPage() {
  const storage = new Map()
  const app = { globalData: {} }
  const uiCalls = { toast: [], modal: [], navigate: [] }
  let connectedSsid = ''
  let pageDefinition

  global.getApp = () => app
  global.Page = (definition) => {
    pageDefinition = definition
  }
  global.wx = {
    getSystemInfoSync: () => ({ statusBarHeight: 44 }),
    getStorageSync: (key) => storage.get(key),
    setStorageSync: (key, value) => storage.set(key, value),
    removeStorageSync: (key) => storage.delete(key),
    startWifi: ({ success }) => success?.(),
    getConnectedWifi: ({ success, fail }) => {
      if (connectedSsid) success?.({ wifi: { SSID: connectedSsid } })
      else fail?.({ errMsg: 'not connected' })
    },
    showToast: (options) => uiCalls.toast.push(options),
    showModal: (options) => uiCalls.modal.push(options),
    navigateTo: (options) => {
      uiCalls.navigate.push(options)
      options.success?.()
    },
    authorize: ({ fail }) => fail?.({ errMsg: 'permission not needed in test' }),
    openSetting: () => {},
    offGetWifiList: () => {},
  }

  const pairingPath = path.join(root, 'miniprogram/api/pairing.ts')
  const pagePath = path.join(root, 'miniprogram/pages/bind-mirror/index.ts')
  delete require.cache[require.resolve(pairingPath)]
  delete require.cache[require.resolve(pagePath)]
  const pairingApi = require(pairingPath).default
  require(pagePath)

  const page = Object.assign(
    {
      data: {
        pairingReady: false,
        pairingCreating: false,
        pairingError: '',
        hotspotConnecting: false,
        mirrorHotspotConnected: false,
      },
      setData(patch) {
        Object.assign(this.data, patch)
      },
    },
    pageDefinition,
  )

  return {
    app,
    page,
    pairingApi,
    storage,
    uiCalls,
    setConnectedSsid(value) {
      connectedSsid = value
    },
  }
}

test('页面先由用户显式创建 Pairing Session，连续点击只发送一次请求', async () => {
  const env = loadBindMirrorPage()
  const creation = deferred()
  let createCalls = 0
  env.pairingApi.create = () => {
    createCalls += 1
    return creation.promise
  }

  env.page.onLoad.call(env.page)
  assert.equal(createCalls, 0, '进入页面时不应自动创建 Session')
  assert.equal(env.page.data.pairingReady, false)

  const first = env.page.onCreatePairingSession.call(env.page)
  const second = env.page.onCreatePairingSession.call(env.page)
  await new Promise((resolve) => setImmediate(resolve))
  assert.equal(createCalls, 1, '创建中的重复点击必须复用同一个请求')

  creation.resolve({
    code: 0,
    data: {
      pairingSessionId: 'session-001',
      pairingToken: 'pairing-token-001',
      status: 'pending',
      expiresAt: '2026-08-01T12:00:00+08:00',
    },
  })
  await Promise.all([first, second])

  assert.equal(env.page.data.pairingReady, true)
  assert.equal(env.page.data.pairingCreating, false)
  assert.equal(env.app.globalData.pairingFlow.sessionId, 'session-001')
})

test('没有 Session 时已连接魔镜热点，必须先切回可上网网络', async () => {
  const env = loadBindMirrorPage()
  let createCalls = 0
  env.pairingApi.create = async () => {
    createCalls += 1
    throw new Error('不应请求')
  }
  env.setConnectedSsid('MoJing_68B9D3C42D99_AP')

  env.page.onLoad.call(env.page)
  await env.page.onCreatePairingSession.call(env.page)

  assert.equal(createCalls, 0)
  assert.match(env.page.data.pairingError, /可上网网络/)
  assert.equal(env.page.data.pairingReady, false)
})
