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

function loadDeviceManagePage(cleanupStatus, connected = true) {
  const storage = new Map([
    ['mojing_pairing_flow_context', { sessionId: 'old-session', pairingToken: 'old-token' }],
    ['mojing_hotgo_device_id_aliases', { 123: 'device-uuid-001' }],
    ['mojing_hotgo_device_code_aliases', { SN001: 'device-uuid-001' }],
    ['device_manage_display_names', { 123: '旧名字' }],
  ])
  const app = { globalData: { pairingFlow: { sessionId: 'old-session' } } }
  const modals = []
  const unbindCalls = []
  let pageDefinition

  global.getApp = () => app
  global.Page = (definition) => {
    pageDefinition = definition
  }
  global.wx = {
    getStorageSync: (key) => storage.get(key),
    setStorageSync: (key, value) => storage.set(key, value),
    removeStorageSync: (key) => storage.delete(key),
    showModal: (options) => {
      modals.push(options)
      if (modals.length === 1) options.success?.({ confirm: true, cancel: false })
    },
    showToast: () => {},
    showLoading: () => {},
    hideLoading: () => {},
  }

  const apiPath = path.join(root, 'miniprogram/api/device.ts')
  const pagePath = path.join(root, 'miniprogram/pages/device-manage/index.ts')
  delete require.cache[require.resolve(pagePath)]
  const deviceApi = require(apiPath).default
  deviceApi.unbindDevice = async (backendDeviceId) => {
    unbindCalls.push(backendDeviceId)
    return {
      code: 0,
      data: {
        deviceId: 'device-uuid-001',
        bound: false,
        hardwareCleanupStatus: cleanupStatus,
      },
    }
  }
  require(pagePath)

  const page = Object.assign({}, pageDefinition)
  page.data = {
    ...pageDefinition.data,
    devices: [{
      id: '123',
      deviceId: 123,
      backendDeviceId: 'device-uuid-001',
      deviceCode: 'SN001',
      name: '测试魔镜',
      connected,
      compact: false,
      actionBusy: false,
    }],
  }
  page.setData = function setData(patch) {
    Object.assign(this.data, patch)
  }
  page.loadInitialDevices = async () => {
    page.data.devices = []
  }

  return { app, modals, page, storage, unbindCalls }
}

test('在线设备收到 ack_success 后显示完整解绑成功并清理旧配网状态', async () => {
  const env = loadDeviceManagePage('ack_success')

  await env.page.onUnbind.call(env.page, { currentTarget: { dataset: { deviceId: 123 } } })

  assert.equal(env.modals[0].title, '确认解绑设备')
  assert.equal(env.modals[1].title, '解绑成功')
  assert.match(env.modals[1].content, /魔镜已确认清除/)
  assert.deepEqual(env.unbindCalls, ['device-uuid-001'])
  assert.equal(env.storage.has('mojing_pairing_flow_context'), false)
  assert.equal(env.app.globalData.pairingFlow, undefined)
  assert.deepEqual(env.storage.get('mojing_hotgo_device_id_aliases'), {})
  assert.deepEqual(env.storage.get('device_manage_display_names'), {})
})

test('设备未回成功时只显示云端已解绑，不冒充硬件清理成功', async () => {
  const env = loadDeviceManagePage('timeout', false)

  await env.page.onUnbind.call(env.page, { currentTarget: { dataset: { deviceId: 123 } } })

  assert.match(env.modals[0].content, /当前离线/)
  assert.equal(env.modals[1].title, '云端已解绑')
  assert.match(env.modals[1].content, /没有收到设备清理成功回执/)
  assert.doesNotMatch(env.modals[1].content, /魔镜已确认/)
})

test('设备管理页在线和离线状态都提供明确的解绑入口', () => {
  const view = fs.readFileSync(path.join(root, 'miniprogram/pages/device-manage/index.wxml'), 'utf8')
  const api = fs.readFileSync(path.join(root, 'miniprogram/api/device.ts'), 'utf8')

  assert.match(view, /catchtap="onUnbind"/)
  assert.match(view, /解绑设备/)
  assert.doesNotMatch(view, /catchtap="onDisconnect"/)
  assert.doesNotMatch(view, /catchtap="onConnect"/)
  assert.match(api, /hardware_cleanup_status/)
  assert.match(api, /\.then\(normalizeDeviceUnbindResponse\)/)
})
