# 旧版 uni-app（mojing-uniapp）设备绑定 / 配网 / 扫码流程

> 本文从 `mojing-project/mojing-uniapp` 源码中提炼，供当前小程序迁移参考。  
> **不可照搬 Vue 模板或 uni-app API**；仅复用协议格式与业务顺序。

---

## 1. 路由与用户动线

### 配网主路径（扫码 → 连热点 → TCP → 选网 → 输密码 → 成功）

1. **`scan-qr`** — 扫码，解析得 `deviceCode` / `deviceIp` / `devicePort`
2. **`wifi-guide`** — 图文说明如何连热点
3. **`connect-hotspot`** — 展示热点名 `YouYan_{deviceCode}_AP`，用户手动连后点按钮 → TCP 连接 + `scanWifi`
4. **`select-network`** — 展示 WiFi 列表（来自设备 TCP 响应），选 SSID
5. **`input-password`** — 输入密码 → `tcpClient.setWifi(ssid, psk)`
6. **`config-success`** — 动画进度 → 关闭 TCP → 跳转设备列表

### 仅 HTTP 绑定（另一入口，不涉及 TCP）

`bind/index.vue`：`uni.scanCode` → 解析 `deviceCode` → `POST /device/bind` → 成功跳设备列表。

---

## 2. 二维码内容格式

解析函数：`scan-qr.vue > parseQrContent`

| 格式 | 示例 | 说明 |
|------|------|------|
| **JSON（首选）** | `{"deviceCode":"ABC123","ip":"192.168.10.1","port":8888}` | 字段名也兼容 `device_code` |
| **JSON 仅 IP** | `{"ip":"192.168.10.1"}` | `deviceCode` 降级为 `mock-device`，`port` 默认 8888 |
| **逗号分隔（旧）** | `ABC123,192.168.10.1` 或 `ABC123,192.168.10.1,8888` | 兼容 |

**关键字段**：`deviceCode`（设备编码）、`ip`（TCP 地址）、`port`（TCP 端口，默认 8888）。

---

## 3. TCP 连接

### 创建

- 微信端：`wx.createTCPSocket()` → `connect({ address: host, port })`
- 当前硬件 AP 网关：`192.168.10.1`（手机接入后由 DHCP 分配 `192.168.10.x/24`）
- 默认端口：扫码给 8888，Store 默认 9000，`setWifi` 内回连 9999 — **需与固件统一**

### 消息分帧

- 收到 `ArrayBuffer` → `TextDecoder('utf-8')` → 追加到 `messageBuffer` → 按 `\n` 分行 → 每行 `JSON.parse`
- 发送：`JSON.stringify(msg)` → `TextEncoder` → `Uint8Array` → `socket.write`

---

## 4. TCP 协议格式

### 请求（客户端 → 设备）

```json
{
  "cmd": "scan_wifi",
  "timestamp": 1711872000000,
  "command_id": "cmd_1711872000000_12345"
}
```

带参数时多一个 `data` 字段：

```json
{
  "cmd": "set_wifi",
  "timestamp": 1711872000000,
  "command_id": "cmd_1711872000000_67890",
  "data": { "ssid": "MyWiFi", "psk": "password123" }
}
```

### 响应（设备 → 客户端）

```json
{
  "command_id": "cmd_1711872000000_12345",
  "status": "success",
  "message": "",
  "result": { ... },
  "timestamp": 1711872001000
}
```

- `status === 'success'` → resolve
- 其他 → reject，错误信息取 `message`
- 特殊：`type === 'heartbeat'` 走独立分支

### 已知 cmd 列表

| cmd | data | 超时 | 说明 |
|-----|------|------|------|
| `scan_wifi` | 无 | 30s | 返回 WiFi 列表 |
| `set_wifi` | `{ ssid, psk }` | 30s | 下发配网凭据 |
| `heartbeat` | 无 | 10s（默认） | 心跳 |

---

## 5. WiFi 列表格式

`scan_wifi` 响应的 `result` 含 `wifi_hot_list` 数组：

```json
{
  "wifi_hot_list": [
    { "ssid": "MyWiFi", "rssi": -45, "flags": "[WPA2-PSK]", "bssid": "...", "frequency": 2437 },
    { "ssid": "OpenNet", "rssi": -70, "flags": "", "bssid": "...", "frequency": 5180 }
  ]
}
```

规范化后：`{ ssid, rssi, encrypted }`
- `encrypted = flags && flags.length > 0 && flags !== '[]' && flags !== '[ESS]'`
- 过滤空 SSID、过滤设备自身热点（正则 `YouYan_.+_AP`）

---

## 6. 热点检测

**旧版无自动检测**。仅 UI 提示用户手动连接 `YouYan_{deviceCode}_AP`，点按钮后直接建 TCP。

---

## 7. 超时与错误

| 场景 | 超时 | 错误信息 |
|------|------|---------|
| `sendCommand` 默认 | 10s | `指令超时` |
| `scan_wifi` / `set_wifi` | 30s | `指令超时` |
| TCP 未连接时调用 | — | `TCP连接未建立` |
| 响应 `status !== 'success'` | — | `message || '指令执行失败'` |
| `input-password` race | 3s | 超时仍视为"可能已下发"，走成功路径 |

**端口注意**：微信小程序 8000–8100 端口可能被禁止，建议改端口。

---

## 8. 迁移要点

1. **不用 `uni.scanCode`**，用 `wx.scanCode`
2. **TCP 用 `wx.createTCPSocket`**（旧版也是，可直接参考）
3. **Pinia → 小程序页面 data / getApp()**，或本地存储传参
4. **路由用 `wx.navigateTo` / `wx.redirectTo`**，不用 `sheep.$router`
5. **二维码解析逻辑可直接复用**（纯 JS，无框架依赖）
6. **TCP 客户端核心逻辑可直接复用**（纯 JS），需去掉 `#ifdef MP-WEIXIN` 条件编译
