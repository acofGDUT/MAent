# 阶段 02 用户配网验收证据

日期：2026-07-10

## 边界

- App：黑盒验收命令，通过正式 HTTP API 登录、创建和更新 Pairing Session。
- HotGo：公网测试实例 `http://118.145.191.187/api`，`/ready` 返回 `ready=true`。
- 设备：`server/scripts/mojing_device_simulator`，真实监听回环 TCP Socket；AP 无线层本轮只模拟边界。
- 本轮不调用设备注册接口，不推进 `device_registered` 或后续状态。

## 非敏感标识

- 固定验收手机号：`19900000001`
- HotGo 用户 ID：`bced6a09-2d2d-4c70-a382-4bb0f42040d0`
- `factory_device_id`：`B20C63A8890F`
- Pairing Session ID：`656050d1-d8ca-434f-a133-a71422b6ee4d`
- 设备本地状态目录：`/tmp/mojing-hardware-lifecycle-acceptance/device-001`

Pairing Token、验证码以外的认证 Token、WiFi 密码、出厂注册密钥和设备私钥不记录在本文件。

## 结果

1. 调用正式验证码发送接口，provider 为 HotGo 验收实现；使用验证码完成正式手机号登录并取得真实 Bearer Token。
2. 调用 `POST /api/mojing/device-pairing/sessions`，初始状态为 `pending`。
3. 通过真实 TCP Socket 向模拟设备发送扩展后的 `set_wifi`；设备返回同一 `command_id`、`status=success`、`message=wifi_configuration_received`。
4. 设备本地 `provisioning-state.json` 权限为 `0600`，保存本次 WiFi 和 Pairing 材料；控制台只输出非敏感摘要。
5. 调用 `POST /api/mojing/device-pairing/sessions/{id}/wifi-sent` 后，再调用状态查询接口，得到 `status=wifi_sent` 且 `wifi_sent_at` 非空。
6. App 发往 HotGo 的创建会话和 `wifi-sent` 请求都不包含 SSID、PSK；当前 Pairing Session API 和表结构也没有网络凭据字段。

阶段结论：通过。

## 附带发现

首次用非标准 `client_platform=acceptance` 登录时，HotGo 创建用户身份后在写入 Token 时失败，并把数据库 SQL 错误直接放进 API `message`。改用产品合法平台 `mobile_app` 后登录通过。该问题不影响本轮合法 App 平台验收，但应单独修复平台参数校验和内部错误泄露。
