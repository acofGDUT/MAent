# 硬件相关全流程现状盘点

盘点时间：2026-07-07 18:06 +08:00

范围：

- 旧后端：`/Volumes/tiancai/魔镜重构/mojing-project`
- 新后端：`/Volumes/tiancai/魔镜重构/hotgo`
- 当前数据库：PostgreSQL `Mojing.backend`
- 重点：MQTT license/凭证、设备注册、激活、绑定、OTA、硬件回包、Admin 运维入口

结论先说：

- Issue 19-21 已经实现了 HotGo 侧的 **OTA 服务切片、License 状态模型、Admin 审计入口、真实 MQTT 下发能力**。
- 但它们不是完整硬件生产闭环。现在最缺的是 **硬件注册安全、Baidu IoT 设备/凭证分配、License provider 真实绑定激活、激活门禁、绑定门禁、MQTT 常驻订阅回包、真实硬件端到端验收**。
- 现在 HotGo 能“向 broker 下发命令”，但还没有旧后端那种常驻 MQTT client 订阅 `$iot/+/user/+` 并自动处理 `status/response/log/data` 的入口。
- 当前 live DB 已有设备、MQTT credential、命令、固件字段；但 `device_licenses` 和 `admin_operation_audits` 现在是 0 条，说明 License/Admin 的真实数据闭环还没跑起来。
- live DB 里还有明显 `tdd-*` 测试数据，后续真实验收前需要隔离或清理测试数据。

## 1. 规范口径

必须按 HotGo 规范理解这些词：

- 生命周期和运行态分开。`registered/activated/disabled/retired` 是生命周期；`online/offline/unknown` 是运行态。
- `registered` 只表示设备身份已建档。
- `activated` 应表示 MQTT 凭证、License、基本可达性已准备好，才有资格绑定。
- 设备命令必须先落库，再异步等待硬件回包；API 成功不代表硬件已执行完成。
- 固件不能是全局唯一 latest，必须按 `hardware_model + firmware_channel` 选择。
- Device License 是 Mojing 设备领域能力，不能复用 HotGo 系统服务 license 表。

对应规范：

- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/00-HotGo后端设计总纲.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/05-设备与硬件链路设计规范.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/06-数据库与迁移设计规范.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/08-测试验收与配置设计规范.md`

## 2. 旧后端真实流程

### 2.1 硬件注册

旧后端入口：

- `POST /device/register`
- 代码：`DeviceRegisterServiceImpl.register`

旧后端做的事：

1. 校验 `registrationSecret`。
2. 规范化硬件指纹。
3. 已注册则返回原有 `deviceCode + mqttDeviceKey + mqttDeviceSecret + licenseCredentialUrl`。
4. 新设备生成 `deviceCode`，插入设备表。
5. 调 `DeviceLicenseService.bindLicense`。
6. 调 `DeviceLicenseService.activateLicense`，拿到 license 文件并上传对象存储。
7. 如果 Baidu IoT OpenAPI 配置完整，则创建 Baidu IoT 设备，拿回 `mqttDeviceKey/mqttDeviceSecret` 并回写本地。

注意：旧后端注册时 license / IoT 分配失败会 warn 后继续注册，所以旧实现不是严格激活门禁模型。

证据：

- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/service/device/DeviceRegisterServiceImpl.java:57`
- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/service/device/DeviceRegisterServiceImpl.java:99`
- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/service/device/DeviceRegisterServiceImpl.java:114`

### 2.2 Baidu IoT 设备/凭证分配

旧后端有 Baidu IoT OpenAPI 设备管理：

- 创建：`/v1/iotcore/{iotcoreId}/device/new`
- 回写本地：`mqttDeviceKey`、`mqttDeviceSecret`、`iotcoreId`、`region`、`mqttBroker`、`mqttPort`

证据：

- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/service/iot/BaiduIotDeviceServiceImpl.java:49`
- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/service/iot/BaiduIotDeviceServiceImpl.java:84`

### 2.3 MQTT 连接、订阅、回包处理

旧后端有常驻 MQTT client：

- 连接 broker：`ssl://{broker}:{port}`
- Auth：Baidu IoT Core `thingidp@{iotcoreId}|{DeviceKey}|0|MD5`
- 订阅：`$iot/+/user/+`
- 收到消息后解析 topic：`$iot/{deviceKey}/user/{messageType}`
- 处理 `status/data/log/response`

证据：

- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/service/mqtt/MqttClientServiceImpl.java:39`
- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/service/mqtt/MqttClientServiceImpl.java:74`
- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/service/mqtt/MqttMessageHandlerImpl.java:102`

旧后端还做了多实例 MQTT key lease：

- `mqtt.key-source = static | registry`
- registry 模式下 acquire/heartbeat/release，避免多实例共用同一个 MQTT DeviceKey。

证据：

- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/service/mqtt/MqttRegistryLeaseManager.java:38`
- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/service/mqtt/MqttKeyRegistryClient.java:23`

### 2.4 设备绑定/解绑

旧后端有两类绑定：

- App 用户绑定：查设备、保证一个设备只有一个 active 绑定。
- 硬件绑定：硬件携带 `userId/deviceCode/deviceSecret`，服务端用 `mqttDeviceSecret` 或 fallback secret 校验。

解绑有两条：

- 普通 DB 解绑。
- `unbindDeviceWithMqtt`：先发 `user_unbind` MQTT，等待硬件 ack，成功后解绑；超时会降级 DB 解绑。

证据：

- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/service/device/DeviceBindingServiceImpl.java:75`
- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/service/device/DeviceBindingServiceImpl.java:237`
- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/service/device/DeviceBindingServiceImpl.java:281`

### 2.5 License

旧后端 License 是真实 provider 调用：

- `BatchBindProductNo`
- `ActivateLicenseV2`
- 激活成功后返回 `License` base64 文件，解码后上传对象存储。
- 硬件可通过 `/device-license/activate` 补激活。

证据：

- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/service/license/DeviceLicenseServiceImpl.java:44`
- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/service/license/DeviceLicenseServiceImpl.java:125`
- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/service/license/DeviceLicenseServiceImpl.java:187`
- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/controller/app/license/AppDeviceLicenseController.java:36`

### 2.6 OTA

旧后端 OTA 的关键点：

- 固件表/配置里有 latest。
- 硬件 status 上报进 MQTT handler。
- 后端比较设备当前版本和 latest。
- 需要升级时直接下发 MQTT `firmware_update`。
- payload 字段包含：
  - `version_code`
  - `version_name`
  - `description`
  - `download_url`
  - `file_md5`
  - `file_size`

证据：

- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/service/mqtt/MqttMessageHandlerImpl.java:305`
- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/service/mqtt/MqttMessageHandlerImpl.java:364`
- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/service/firmware/FirmwareServiceImpl.java:245`

### 2.7 硬件鉴权和 RTC 凭证

旧后端有设备 token：

- 注册保存 public key。
- 硬件用私钥加密 `deviceCode` 得到 token。
- 服务端用 public key 解密校验。
- 保护 `/app-api/device-license/**`、`/app-api/volc/credential/**`、`/app-api/device/unbind/**`。

旧后端还有火山 RTC/Agent 凭证：

- `/volc/credential/get`
- `/volc/credential/refresh`
- token 快过期时通过 MQTT 下发 `refreshCredential`。

证据：

- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/service/device/DeviceTokenServiceImpl.java:17`
- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/framework/security/filter/DeviceTokenAuthenticationFilter.java:20`
- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/controller/app/volc/VolcCredentialController.java:99`
- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/service/volc/credential/VolcCredentialServiceImpl.java:80`
- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/service/volc/credential/VolcCredentialServiceImpl.java:384`

## 3. HotGo 当前实现

### 3.1 已实现：设备表、绑定表、运行态表、命令表

HotGo 现在有：

- `backend.devices`
- `backend.user_device_bindings`
- `backend.device_state_current`
- `backend.device_mqtt_credentials`
- `backend.device_commands`

当前代码能力：

- `/internal/devices/register`：落设备、MQTT credential、状态行。
- `/internal/devices/{device_id}/activate`：更新生命周期为 `activated`。
- `/api/mojing/devices/my`：我的设备。
- `/api/mojing/devices/{device_id}/bind`：用户绑定设备。
- `/api/mojing/devices/{device_id}/bind` DELETE：解绑，并尝试发送 `user_unbind`。
- `/api/mojing/devices/{device_id}/commands`：创建设备命令。
- `/internal/mqtt/presence/state/command-responses`：内部 HTTP 入口接收运行态和命令回包。

证据：

- `/Volumes/tiancai/魔镜重构/hotgo/server/internal/logic/mojing/device/device.go:47`
- `/Volumes/tiancai/魔镜重构/hotgo/server/internal/logic/mojing/device/device.go:83`
- `/Volumes/tiancai/魔镜重构/hotgo/server/internal/logic/mojing/device/device.go:140`
- `/Volumes/tiancai/魔镜重构/hotgo/server/internal/logic/mojing/device/device.go:180`
- `/Volumes/tiancai/魔镜重构/hotgo/server/internal/router/mojing.go:20`
- `/Volumes/tiancai/魔镜重构/hotgo/server/api/api/mojing/device/v1/device.go:9`

### 3.2 已实现：真实 MQTT 下发 publisher

HotGo 已有 Baidu IoT Core MQTT publisher：

- 配置读取：`mojing.deviceMqtt`
- Auth 生成：兼容旧后端 `thingidp@...|0|MD5`
- broker：按 `iotcoreId + region` 或显式 `broker`
- publish 时真实连 broker，下发 JSON payload
- `/ready` 支持 `device_mqtt` 检查

已做过真实验收：

- 真实 publish 到 broker：通过。
- 重复 DeviceKey 连接互踢：已验证，后连成功，先连 EOF。
- HotGo 业务路径 `CreateInternalCommand -> backend.device_commands -> devicemqtt.Publish -> status=sent/published_at`：通过。

证据：

- `/Volumes/tiancai/魔镜重构/hotgo/server/internal/logic/mojinginfra/devicemqtt/auth.go:19`
- `/Volumes/tiancai/魔镜重构/hotgo/server/internal/logic/mojinginfra/devicemqtt/publisher.go:111`
- `/Volumes/tiancai/魔镜重构/hotgo/server/internal/logic/mojing/device/device.go:688`
- `/Volumes/tiancai/魔镜重构/hotgo/.scratch/hotgo-backend-core-refactor/acceptance/19-21-mqtt-ota-license-admin-20260707175345.md:93`

注意：本地配置里已有测试 MQTT 参数；secret 不写入本文档。

### 3.3 已实现：OTA 服务切片

HotGo 已有：

- 发布固件 release。
- 按 `hardware_model + firmware_channel` 设置唯一 latest。
- 设备查 latest。
- 发起 OTA 时创建 `firmware_update` 设备命令并走 MQTT 下发。
- ack 成功、失败、timeout、状态上报回写 `devices` OTA 字段。

HotGo `firmware_update` payload：

```json
{
  "cmd": "firmware_update",
  "data": {
    "firmware_release_id": "...",
    "version_code": 102,
    "version_name": "1.0.2",
    "download_url": "/api/mojing/firmware/releases/.../download",
    "file_md5": "...",
    "file_size": 123456
  },
  "timestamp": 0,
  "command_id": "cmd_..."
}
```

证据：

- `/Volumes/tiancai/魔镜重构/hotgo/server/internal/logic/mojing/firmware/firmware.go:27`
- `/Volumes/tiancai/魔镜重构/hotgo/server/internal/logic/mojing/firmware/firmware.go:157`
- `/Volumes/tiancai/魔镜重构/hotgo/server/internal/logic/mojing/firmware/firmware.go:213`
- `/Volumes/tiancai/魔镜重构/hotgo/server/internal/logic/mojing/device/device.go:873`
- `/Volumes/tiancai/魔镜重构/hotgo/server/internal/logic/mojing/device/device.go:921`

### 3.4 已实现：License 状态模型

HotGo 已有 `backend.device_licenses` 和服务能力：

- bind
- activate
- fail
- retry
- status
- provider、product number、provider device hash、credential object/media reference、错误码、retry count、trace_id

但这只是状态模型和本地记录能力，不是 provider 真实调用。

证据：

- `/Volumes/tiancai/魔镜重构/hotgo/server/internal/logic/mojing/license/license.go:26`
- `/Volumes/tiancai/魔镜重构/hotgo/server/internal/logic/mojing/license/license.go:87`
- `/Volumes/tiancai/魔镜重构/hotgo/server/api/api/mojing/license/v1/license.go:9`

### 3.5 已实现：Admin 最小入口

HotGo 现在 AdminOps 有：

- overview 计数
- firmware set latest
- license retry
- audit 表写入

证据：

- `/Volumes/tiancai/魔镜重构/hotgo/server/internal/logic/mojing/adminops/adminops.go:27`
- `/Volumes/tiancai/魔镜重构/hotgo/server/internal/logic/mojing/adminops/adminops.go:48`
- `/Volumes/tiancai/魔镜重构/hotgo/server/internal/logic/mojing/adminops/adminops.go:82`
- `/Volumes/tiancai/魔镜重构/hotgo/server/api/admin/mojing/adminops/adminops.go:9`

注意：Issue 21 文档写了“设备解绑/禁用、任务重放/补偿”等验收项，但当前代码没有这些 Admin 写入口。当前实现是最小运维入口，不是完整 Admin 运维台。

## 4. live DB 现状

只读检查时间：2026-07-07 18:00 左右。

表和字段已经存在：

- `devices` 有 `hardware_model`、`firmware_channel`、`current_firmware_version_code`、`target_firmware_*`、`ota_status`、`last_ota_*`
- `firmware_releases` 有 `hardware_model`、`firmware_channel`、`artifact_media_asset_id`、`checksum_md5`、`is_latest`
- `device_licenses` 有 `credential_media_asset_id`、`trace_id`、`retry_count`、`provider_payload`
- `admin_operation_audits` 已建表

约束/索引已经存在：

- `devices.lifecycle_status` 枚举：`registered/activated/disabled/retired`
- `device_state_current.online_state` 枚举：`online/offline/unknown`
- `device_commands.status` 枚举含 `sent/ack_success/ack_failed/timeout/publish_failed`
- active 绑定唯一：一个设备只能有一个 active owner。
- active MQTT key 唯一。
- 每个 `(hardware_model, firmware_channel)` 只能有一个 released latest。

当前计数：

| 对象 | 数量 |
| --- | ---: |
| devices | 53 |
| active_bindings | 27 |
| active mqtt_credentials | 33 |
| device_commands | 39 |
| firmware_releases | 6 |
| latest_firmware | 2 |
| device_licenses | 0 |
| admin_operation_audits | 0 |

当前状态分布：

- 所有 53 台设备都是 `activated`。
- OTA：19 台 `completed`，34 台 `idle`。
- 设备命令：`capture_photo ack_success` 7、`volume_set ack_success` 14、`volume_set ack_failed` 6、`volume_set timeout` 6、`user_unbind sent` 5。

重要观察：

- `device_licenses = 0`：License provider/credential 的真实数据还没有跑起来。
- `admin_operation_audits = 0`：Admin 审计入口还没有真实操作记录。
- `firmware_releases` 里存在明显 `tdd-fw-*` 测试产物，说明当前库混入了测试数据，后续真实验收需要隔离或清理。
- 部分 active MQTT credential 使用 `example.iot`，不是生产 broker。

## 5. 当前缺口

### P0-1：激活语义没有真正实现

规范语义：`activated` 应表示 MQTT 凭证、License、基本可达性都准备好，设备可绑定。

HotGo 当前：

- `ActivateDevice` 只是把 `devices.lifecycle_status` 更新为 `activated`。
- 不检查 active MQTT credential。
- 不检查 License 是否已 activated。
- 不检查 `device_state_current` 是否最近可达。
- `BindDevice` 只检查设备存在和绑定冲突，不要求 `lifecycle_status = activated`。

风险：

- 设备可以在未完成 license/MQTT/可达性时被绑定。
- live DB 里所有设备都是 activated，但 `device_licenses` 为 0，说明现在的 activated 已经不是规范含义。

需要开发：

- `ActivateDevice` 改成激活编排或状态门禁。
- `BindDevice` 增加 `DEVICE_NOT_ACTIVATED` 校验。
- 定义 `activated` 的最小条件：active MQTT credential + License activated + 最近一次 MQTT/presence 可达，或明确允许离线激活但必须有 credential/license。

### P0-2：没有真实 MQTT inbound subscriber

旧后端有常驻 MQTT client，订阅 `$iot/+/user/+` 并处理 `status/response/log/data`。

HotGo 当前：

- 有 `devicemqtt.Publish`。
- 有 `/internal/mqtt/presence/state/command-responses` HTTP 入口。
- 没有常驻 MQTT subscribe/handler 把 broker 消息自动接入这些入口。

风险：

- 下发是真实的，但硬件回包不会自动进 HotGo。
- OTA ack、命令 ack、状态上报、照片回包都只能通过测试或外部转发手工进入。

需要开发：

- 新增 HotGo MQTT subscriber worker。
- 订阅 `$iot/+/user/+`。
- 解析 `status/response/log/data`。
- 写入 `device_state_current/device_commands`。
- 处理多实例 owner/lease，避免重复消费和同 key 互踢。

### P0-3：Baidu IoT 设备创建/凭证分配未迁移

旧后端注册时可以调用 Baidu IoT OpenAPI 创建设备并拿回 secret。

HotGo 当前：

- `RegisterDevice` 接受外部传入 `mqtt_device_key`，默认用 `device_code`。
- 只保存 `mqtt_secret_ref`，不创建 Baidu IoT device，不返回真实 secret。
- 没有 `baidu.iot.openapi` 配置和签名请求。

风险：

- 新硬件无法通过 HotGo 自动拿到真实 MQTT DeviceKey/Secret。
- 如果继续手工预置，会缺少发放、轮换、吊销、追踪能力。

需要开发：

- Baidu IoT OpenAPI adapter。
- 设备注册时创建/绑定 IoT device。
- Secret 只在首次注册/安全重发时返回，DB 存 secret ref 或密文，不明文散落。
- 支持 revoke/rotate。

### P0-4：硬件注册和内部入口缺少正式鉴权

旧后端注册校验 `registrationSecret`，后续设备路径可用 device token 校验。

HotGo 当前：

- `/internal/devices/register` 没看到注册密钥校验。
- `/internal/mqtt/*` 是内部 HTTP 入口，但需要明确网关/内网/签名保护。
- 没有旧后端等价的 `X-Device-Code + Bearer device token` 验证。

风险：

- 如果这些入口暴露到公网或被误配，设备状态、命令回包、注册数据可被伪造。

需要开发：

- 硬件注册 secret / 设备签名 / device token 方案定稿。
- 内部 MQTT ingress 增加签名或仅内网网关可达。
- 旧测试匿名接口不直接迁移为正式入口。

### P0-5：License provider 真实绑定/激活未迁移

旧后端调用火山：

- `BatchBindProductNo`
- `ActivateLicenseV2`
- 取回 base64 License 文件，上传对象存储，返回凭证。

HotGo 当前：

- 只有 `device_licenses` 状态模型。
- `ActivateLicense` 只是把状态改为 `activated`。
- 没有火山 License API 调用、签名、错误映射、credential 文件生成/归档。
- App 侧只有 status 查询入口。

风险：

- 新后端无法给真实硬件发 license 文件。
- `activated` 可能被手工标记，和真实 provider 状态不一致。

需要开发：

- Volc license provider adapter。
- bind/activate provider 调用。
- credential 文件存入 `media_assets` 或受控 object storage。
- 激活失败/重试/审计真实可见。
- 与设备生命周期激活门禁打通。

### P1-1：MQTT backend identity/lease 还没有生产策略

已经验证同一 DeviceKey 两个客户端同时连会互踢。

HotGo 当前：

- 本地配置是 static DeviceKey。
- 无 registry lease。
- publisher 每次 publish 短连接；未来 subscriber 会常驻，更需要唯一 identity。

需要开发或明确部署规则：

- 每个环境/实例一个独立 MQTT backend identity；或
- 引入旧后端 registry lease；或
- 只允许一个 active subscriber 实例，其他实例不连 MQTT。

### P1-2：OTA 还缺真实硬件端到端

HotGo 已经有服务内闭环和真实 broker publish，但还没完成：

- 真实硬件收到 `firmware_update`。
- 硬件下载 `download_url`。
- 硬件校验 `file_md5/file_size`。
- 硬件升级后回 `response`。
- subscriber 自动接收 ack。
- 设备固件版本真实变更。

另外，旧后端是状态上报时自动比对 latest 并下发 OTA；HotGo 当前主要是 App/Admin 显式发起 OTA。需要产品上确认是否仍需要“状态上报自动 OTA”。

### P1-3：硬件 RTC/Agent 凭证链路未迁移

旧后端硬件会调用：

- `/volc/credential/get`
- `/volc/credential/refresh`

并且 token 快过期时会 MQTT 下发 `refreshCredential`。

HotGo 当前没有看到等价入口。这不完全属于 issue19-21，但属于硬件全流程。

### P1-4：Admin 运维入口比 issue 文档窄

Issue 21 文档写了设备解绑/禁用、任务重放/补偿等，但当前代码只有：

- overview
- firmware set latest
- license retry

需要二选一：

- 收窄 issue 21 文档，只承认最小入口完成；或
- 补齐 Admin 设备禁用/解绑、命令重放/超时补偿、任务重放/补偿等真实入口。

### P1-5：测试数据污染 live DB

live DB 里已有 `tdd-fw-*` 等测试产物。

需要：

- 后续测试使用专用 test schema / test database / 自动清理。
- 清理当前 TDD 残留前先确认它不是其他验收依赖。

## 6. 建议下一步 issue 切片

### Issue A：硬件注册与 Baidu IoT 凭证发放

目标：

- `/internal/devices/register` 改成正式硬件注册入口。
- 校验 registration secret 或设备签名。
- 调 Baidu IoT OpenAPI 创建设备。
- 返回 `device_code + mqtt_device_key + device_secret + license credential 状态`。
- secret 不明文长期保存。

验收：

- 真实 Baidu IoT sandbox/prod 创建一台测试设备。
- DB 有 device + active credential。
- 硬件可用返回 credential 连上 broker。

### Issue B：License provider 绑定/激活/凭证文件

目标：

- 实现 Volc License provider adapter。
- `device_licenses` 写真实 provider 状态。
- credential 文件写入 media/file storage。
- 激活失败可 retry，Admin 审计可查。

验收：

- 用真实 provider 测试产品号/硬件指纹激活。
- credential 可下载。
- 失败路径有稳定错误码和 DB 事实。

### Issue C：设备激活门禁与绑定保护

目标：

- 定义 `activated` 最小条件。
- `ActivateDevice` 不再裸更新状态。
- `BindDevice` 必须校验 activated。
- 未激活返回 `DEVICE_NOT_ACTIVATED`。

验收：

- 无 MQTT credential / 无 license / 未达门禁时绑定失败。
- 达门禁后绑定成功。

### Issue D：HotGo MQTT 常驻 subscriber

目标：

- 常驻连接 Baidu IoT broker。
- 订阅 `$iot/+/user/+`。
- 处理 status/response/log/data。
- 回包写 `device_commands`，状态写 `device_state_current`。
- 支持 owner_instance 或 lease 防多实例重复处理。

验收：

- 真实硬件或模拟器发 status/response，HotGo 自动落库。
- OTA ack 不需要手工 HTTP 调用。
- 重复 DeviceKey 不互踢。

### Issue E：OTA 真实硬件验收

目标：

- 固件 artifact 使用真实可下载 URL。
- `firmware_update` 下发到真实设备。
- 设备下载、升级、回包。
- HotGo 自动更新 `ota_status/current_firmware_version`。

验收：

- 真实设备从旧版本升级到目标版本。
- DB 命令从 `sent -> ack_success`。
- `devices.ota_status = completed`。

### Issue F：硬件 RTC/Agent credential 迁移

目标：

- 迁移 `/volc/credential/get/refresh` 或定义新 HotGo API。
- 设备鉴权接入。
- 处理 `refreshCredential` MQTT 下发。

验收：

- 真实硬件拿 RTC token。
- Agent voice chat 能启动。
- token 刷新链路可观测。

### Issue G：Admin 运维入口补齐或文档收窄

目标：

- 补齐设备禁用/解绑、命令重放/补偿、任务补偿，或修改 issue 21 文档承认当前只完成最小入口。

验收：

- 每个高风险操作必须有 reason、audit、before/after summary、trace。

## 7. 当前最小可用链路图

```text
HotGo register device
  -> backend.devices registered
  -> backend.device_mqtt_credentials active
  -> backend.device_state_current unknown

HotGo activate device
  -> 当前只是 set lifecycle_status=activated
  -> 缺少 MQTT/license/reachability 门禁

App bind
  -> backend.user_device_bindings active
  -> 当前未校验 activated

App/Admin/Agent command
  -> backend.device_commands accepted
  -> devicemqtt.Publish to $iot/{mqttDeviceKey}/user/command
  -> success: status=sent/published_at
  -> failure: status=publish_failed

Hardware response
  -> 现在需要外部手工 POST /internal/mqtt/command-responses
  -> 缺少 MQTT subscriber 自动接入

OTA
  -> firmware_releases latest
  -> StartOTA creates firmware_update command
  -> MQTT downlink sent
  -> response/state report updates OTA fields
  -> 缺真实硬件自动回包验收
```

## 8. 一句话判断

Issue 19-21 做完的是 **HotGo 设备命令/OTA/License/Admin 的后端骨架和 MQTT 下发能力**；还没做完的是 **硬件从出厂注册、真实凭证发放、License 真激活、设备真激活、用户绑定门禁、MQTT 回包自动接入、真实 OTA 升级** 这一整条生产闭环。
