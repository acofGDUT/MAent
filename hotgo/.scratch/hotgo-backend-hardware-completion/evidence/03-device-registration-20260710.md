# 阶段 03 设备注册验收证据

日期：2026-07-10

## 验收对象

- HotGo：公网实例 `http://118.145.191.187`
- 正式设备接口：`POST /internal/devices/register`
- 模拟设备：`factory_device_id=B20C63A8890F`
- Pairing Session：`13dc487b-276c-4467-9d22-cd1f3ba68354`

Pairing Token、出厂注册密钥、设备私钥、App Token 和 WiFi 凭据不记录在本文件。

## 请求边界

设备模拟器从自身受保护状态读取并提交：

- `hardware_fingerprint`
- `hardware_public_key`
- `registration_secret`
- `pairing_session_id`
- `pairing_token`
- 设备类型和固件版本

请求不包含 SSID、PSK、用户 ID、App Token，也没有显式提交 MQTT DeviceKey/Secret 绕过 provider。

## 结果

- `/ready`：`ready=true`，`baidu_iot.status=ok`。
- 注册 HTTP：`400`。
- 注册业务错误：`BAIDU_IOT_PROVISION_FAILED`。
- Pairing Session：`status=wifi_sent`、`device_id=""`、`device_registered_at=null`。
- 模拟设备：没有生成 `backend-identity.json`。
- HotGo 数据库半成品设备：`8f345c2f-4998-4224-93da-1c8c571d60f5` / `MJ14B8A0EB`。
- 半成品状态：`lifecycle_status=registered`、`last_registration_error_code=BAIDU_IOT_PROVISION_FAILED`、`last_registration_error_message=BAIDU_IOT_PROVIDER_NOT_CONFIGURED`、MQTT credential 数量 `0`。

本次为修复前首轮结果，当时阶段结论为未通过。

## 根因证据

- `server/internal/logic/mojing/device/ports.go` 的 `baiduProvisioner()` 只读取测试 override。
- 仓库没有生产 Baidu IoT Provisioner 注册实现。
- `server/internal/logic/mojing/device/registration.go` 在配置启用、provider 为空时返回 `BAIDU_IOT_PROVIDER_NOT_CONFIGURED`，外层注册接口统一转换成 `BAIDU_IOT_PROVISION_FAILED`。
- 修复前 `/ready` 只验证 Baidu 配置存在和可解析，没有验证生产 provider 已装配，因而出现 readiness 为 `ok`、真实注册仍失败的矛盾。
- `RegisterDevice` 在调用 Baidu provider 前先用 `lifecycle_status=registered` 写入设备，因此失败后留下无 MQTT 身份、未关联 Pairing Session 的名义已注册设备；它可供同一指纹重试复用，但当前状态名称不准确。

## 修复实施

- 新增生产 `internal/adapter/baiduiot` adapter，用 BCE Auth v1 调用 IoT Core 创建设备，同名设备通过重置 Secret 完成可重试交付。
- HotGo 启动时根据 `config.yaml` 装配真实 provider；`/ready` 新增 provider 已装配断言。
- 注册设备首先进入 `provisioning`；只有 provider、MQTT 凭证、当前状态和错误清理全部成功后才进入 `registered`。
- 去除注册请求显式提交 MQTT credential 的绕过路径，生产注册必须经过 provider。
- 修正模拟器对 HotGo 内部路由 `code="OK"` + `data` 直接结果的解析，同时保留历史 `code=0` + `data.result` 兼容。

## 真实 provider 预检

`HOTGO_VALIDATE_REAL_BAIDU_IOT=1 go test -count=1 -run '^TestRealBaiduIotProviderSmoke$' -v ./internal/adapter/baiduiot` 已使用现行 `config.yaml` 成功创建并删除一台临时 Baidu IoT 设备。这证明当前 AK/SK、IoTCore ID、设备模板和 BCE 签名链路可用。

## 部署证据

- 镜像：`agentv1n8nworkflow-cn-guangzhou.cr.volces.com/mojing2.0/hotgo:baidu-provider-20260710-1323`
- digest：`sha256:001111e3c8a74349bfcfa3ba9170768b318daa46d4ad13f6f37228b32fb2fdfe`
- Pod：`test/hotgo-api-68db98487d-4srbh`，`2/2 Running`，重启次数 `0`
- 公网 `/ready`：`ready=true`，`checks.baidu_iot.status=ok`

## 干净重跑

- 模拟设备：`factory_device_id=E627B2AF1206`
- Pairing Session：`7af3fa4a-342b-4ba7-a8d1-eeb6adb00f54`
- 真实 TCP `set_wifi`：`status=success`，HotGo 会话随后为 `wifi_sent`
- 注册接口：公网 `POST /internal/devices/register`，请求不带 SSID、PSK、用户 ID、App Token 或自造 MQTT credential
- 设备：`7630866d-f723-4f4f-bd2f-dd7147632333` / `MJ010AA3D4`
- 设备公开结果：`stage=device_registered`、`lifecycle_state=registered`、`mqtt_assigned=true`、`device_auth_present=true`
- Pairing Session：`status=device_registered`、`device_id` 与注册结果一致，`device_registered_at` 非空
- DB：设备 `lifecycle_status=registered`、注册错误为空；一条有效 `provider=baidu-iot`、`region=gz`、`broker_port=1884` MQTT 凭证；一枚有效设备 Token
- DB schema：`devices_lifecycle_status_check` 已包含 `provisioning`，并保留 `registered`、`activated`、`disabled`、`retired`
- 模拟设备：`backend-identity.json` 权限 `0600`，MQTT Secret 和设备 Token 存在，但未在控制台或本证据中输出原值

## 验证命令

```bash
cd /Volumes/tiancai/魔镜重构/hotgo/server
go test -count=1 ./internal/adapter/baiduiot ./internal/logic/mojing/device ./internal/logic/mojinghealth ./scripts/mojing_device_simulator
go vet ./internal/adapter/baiduiot ./internal/logic/mojing/device ./internal/logic/mojinghealth ./internal/cmd ./scripts/mojing_device_simulator
go test -run '^$' ./...
```

结果：全部通过。

## 最终结论

阶段 03“设备注册”通过。本结论只证明设备身份和 Baidu MQTT 凭证分配完成；实际 MQTT broker 连接和 `status` 上报属于阶段 04，尚未在本阶段验收。
