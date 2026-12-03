const assert = require('node:assert/strict')
const fs = require('node:fs')
const path = require('node:path')
const test = require('node:test')

const root = path.resolve(__dirname, '..')

function read(relativePath) {
  return fs.readFileSync(path.join(root, relativePath), 'utf8')
}

test('添加设备主入口不再强制进入扫码页', () => {
  const manage = read('miniprogram/pages/device-manage/index.ts')
  const provisioning = read('miniprogram/pages/provisioning-choice/index.ts')
  const wifiSetup = read('miniprogram/pages/wifi-setup/index.ts')
  assert.match(manage, /url:\s*['"]\/pages\/bind-mirror\/index['"]/)
  assert.match(provisioning, /url:\s*['"]\/pages\/bind-mirror\/index['"]/)
  assert.doesNotMatch(manage, /package-scan\/pages\/scan/)
  assert.doesNotMatch(provisioning, /package-scan\/pages\/scan/)
  assert.doesNotMatch(manage, /扫码页/)
  assert.doesNotMatch(wifiSetup, /返回重新扫码/)
})

test('Pairing API 覆盖创建 查询 wifi-sent 取消和 App 绑定', () => {
  const api = read('miniprogram/api/pairing.ts')
  assert.match(api, /device-pairing\/sessions/)
  assert.match(api, /\/wifi-sent/)
  assert.match(api, /\/cancel/)
  assert.match(api, /bindDevice/)
  assert.match(api, /\/mojing\/devices\/\$\{encodeURIComponent\(deviceId\)\}\/bind/)
})

test('设备本地协议只使用 MoJing 热点 TCP 9999 和 Pairing 材料', () => {
  const hotspot = read('miniprogram/pages/bind-mirror/index.ts')
  const tcp = read('miniprogram/utils/tcp-client.ts')
  assert.match(hotspot, /MoJing_/)
  assert.match(hotspot, /192\.168\.10\.1/)
  assert.doesNotMatch(hotspot, /192\.168\.4\.1/)
  assert.match(hotspot, /DEVICE_TCP_PORT\s*=\s*9999/)
  assert.match(tcp, /pairing_session_id:\s*pairingSessionId/)
  assert.match(tcp, /pairing_token:\s*pairingToken/)
  assert.doesNotMatch(tcp, /YouYan/)
  assert.doesNotMatch(tcp, /\buserId\b/)
  assert.doesNotMatch(tcp, /\b8888\b/)
})

test('结果页以同一 Session 激活后绑定并只在完整 success 时通过', () => {
  const wifi = read('miniprogram/pages/wifi-setup/index.ts')
  const wifiView = read('miniprogram/pages/wifi-setup/index.wxml')
  const result = read('miniprogram/pages/bind-result/index.ts')
  assert.match(wifi, /await tcpClient\.setWifi/)
  assert.match(wifi, /PairingApi\.confirmWifiSent/)
  assert.doesNotMatch(wifi, /Promise\.race/)
  assert.doesNotMatch(wifi, /视为已下发/)
  assert.match(wifiView, /desc="\{\{failure\.message\}\}"/)
  assert.match(result, /PairingApi\.get\(context\.sessionId\)/)
  assert.match(result, /session\.activatedAt/)
  assert.match(result, /PairingApi\.bindDevice\(session\.deviceId/)
  assert.match(result, /session\.status === 'success'/)
  assert.match(result, /!session\.wifiSentAt/)
  assert.doesNotMatch(result, /iot-api\/device\/bind/)
})
