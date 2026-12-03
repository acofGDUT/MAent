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

function loadWifiSetupPage(scanWifi) {
  const storage = new Map()
  const app = { globalData: {} }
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
    navigateBack: () => {},
  }

  const tcpPath = path.join(root, 'miniprogram/utils/tcp-client.ts')
  const pagePath = path.join(root, 'miniprogram/pages/wifi-setup/index.ts')
  delete require.cache[require.resolve(tcpPath)]
  delete require.cache[require.resolve(pagePath)]

  const tcpClient = require(tcpPath).default
  tcpClient.scanWifi = scanWifi
  require(pagePath)

  return Object.assign(
    {
      setData(patch) {
        Object.assign(this.data, patch)
      },
    },
    pageDefinition,
    {
      data: {
        ...pageDefinition.data,
        tcpConnecting: false,
        loading: false,
        wifiRefreshing: false,
        wifiRefreshError: '',
        dropdownOpen: false,
        selectedWifi: 'HomeWiFi',
        password: 'password123',
        wifiList: [{ ssid: 'HomeWiFi', rssi: -46, encrypted: true }],
      },
    },
  )
}

test('刷新 WiFi 列表复用 TCP 扫描，并保留已选网络和密码', async () => {
  let scanCalls = 0
  const page = loadWifiSetupPage(async () => {
    scanCalls += 1
    return [
      { ssid: 'HomeWiFi', rssi: -42, encrypted: true },
      { ssid: 'GuestWiFi', rssi: -71, encrypted: true },
    ]
  })

  await page.onRefreshWifiList.call(page)

  assert.equal(scanCalls, 1)
  assert.equal(page.data.wifiRefreshing, false)
  assert.equal(page.data.dropdownOpen, true)
  assert.equal(page.data.selectedWifi, 'HomeWiFi')
  assert.equal(page.data.password, 'password123')
  assert.deepEqual(page.data.wifiList, [
    { ssid: 'HomeWiFi', rssi: -42, encrypted: true },
    { ssid: 'GuestWiFi', rssi: -71, encrypted: true },
  ])
})

test('刷新中重复点击不会并发发起第二次 scan_wifi', async () => {
  const scan = deferred()
  let scanCalls = 0
  const page = loadWifiSetupPage(() => {
    scanCalls += 1
    return scan.promise
  })

  const first = page.onRefreshWifiList.call(page)
  const second = page.onRefreshWifiList.call(page)
  assert.equal(scanCalls, 1)
  assert.equal(page.data.wifiRefreshing, true)

  scan.resolve([{ ssid: 'HomeWiFi', rssi: -42, encrypted: true }])
  await Promise.all([first, second])
  assert.equal(page.data.wifiRefreshing, false)
})

test('刷新失败保留旧列表和用户正在填写的配网信息', async () => {
  const page = loadWifiSetupPage(async () => {
    throw new Error('指令超时（scan_wifi，45秒）')
  })

  await page.onRefreshWifiList.call(page)

  assert.equal(page.data.wifiRefreshing, false)
  assert.equal(page.data.selectedWifi, 'HomeWiFi')
  assert.equal(page.data.password, 'password123')
  assert.deepEqual(page.data.wifiList, [{ ssid: 'HomeWiFi', rssi: -46, encrypted: true }])
  assert.match(page.data.wifiRefreshError, /刷新失败.*scan_wifi/)
})

test('刷新时不允许提交 set_wifi', async () => {
  const page = loadWifiSetupPage(async () => [])
  page.data.wifiRefreshing = true

  await page.onSubmit.call(page)

  assert.equal(page.data.loading, false)
})

function createSocket() {
  let connectHandler = () => {}
  return {
    onConnect(handler) {
      connectHandler = handler
    },
    onMessage() {},
    onError() {},
    onClose() {},
    connect() {
      setImmediate(connectHandler)
    },
    close() {},
    write() {},
  }
}

test('关闭 TCP 会拒绝等待中的扫描命令', async () => {
  const socket = createSocket()
  global.wx = {
    getSystemInfoSync: () => ({ platform: 'ios' }),
    createTCPSocket: () => socket,
  }

  const tcpPath = path.join(root, 'miniprogram/utils/tcp-client.ts')
  delete require.cache[require.resolve(tcpPath)]
  const tcpClient = require(tcpPath).default
  await tcpClient.connect('192.168.10.1', 9999)

  const pendingScan = tcpClient.scanWifi()
  tcpClient.close()

  await assert.rejects(pendingScan, /TCP连接已关闭/)
})
