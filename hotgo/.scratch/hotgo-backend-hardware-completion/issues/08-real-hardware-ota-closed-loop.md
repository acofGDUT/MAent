# OTA 真实硬件升级闭环

Status: ready-for-human
Type: AFK
User stories covered: 16-18, 29, 43-45, 56, 59

## Parent

[HotGo 硬件生产闭环补完 PRD](../PRD.md)

## 规范要求

实施本 issue 前，必须完整阅读并遵守 `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/` 下的现行规范。不得只按本 issue 文本自行发挥；若 issue 与规范冲突，以规范为准，并在实现记录中说明冲突点。

本 issue 至少受以下规范约束：

- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/00-HotGo后端设计总纲.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/01-代码结构与分层设计规范.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/02-App接口与实时通信设计规范.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/03-领域边界与数据权属设计规范.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/05-设备与硬件链路设计规范.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/06-数据库与迁移设计规范.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/07-错误码Trace与可观测性设计规范.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/08-测试验收与配置设计规范.md`

特别要求：涉及配置、真实依赖、HTTP、MQTT、Baidu IoT、Volc、TOS、RTC、Admin 或 DB 证据时，必须按 `08-测试验收与配置设计规范.md` 留下 HotGo 原生启动、配置文件、`/ready`、接口/DB/日志证据，不能用 standalone helper 或临时环境变量替代正式验收。

## What to build

在现有 HotGo OTA 模型基础上，完成真实硬件可升级、可下载、可回包、可追踪的闭环。固件仍按 `hardware_model + firmware_channel` 选择 latest；发起 OTA 时创建 `firmware_update` 命令并通过 MQTT 下发；硬件使用公网可达下载地址获取固件，升级后通过 MQTT 回包或状态上报更新设备当前版本和 OTA 结果。

这个切片重点是“真实硬件升级成立”，不是只验证后端创建命令或单测 payload。

## 验收分层

本 issue 的 agent 工程交付范围是 01-03；04 由人工验收，不作为 agent 自动完成的前置条件。agent 完成 01-03 后可把 issue 交到 `ready-for-human`，由人工拿真实硬件补充最终 smoke 证据。

01. **后端 OTA 逻辑 TDD**：用测试替身模拟硬件 MQTT 回包或状态上报，覆盖 latest 选择、不可升级、payload、下载 URL、success、failed、timeout、状态上报完成和重复回包。
02. **真实 MQTT broker + 假硬件客户端**：用真实设备凭证连接真实 broker，订阅设备命令 topic，收到 `firmware_update` 后校验 payload、访问下载 URL，再按硬件协议回传 command response 或 state report。
03. **HotGo 入站闭环验证**：在 06/07 完成后，确认真实 broker 入站消息能进入 HotGo 的 `MQTTCommandResponse` / `MQTTState` 处理路径，并落库更新命令状态、设备 OTA 字段和固件版本字段。
04. **真实硬件人工 smoke**：由人工使用至少一台真实设备验证收到 OTA、下载固件、升级完成或明确失败，并补充 MQTT topic、command id、DB 状态、版本变化和 `/ready` 证据。

## Acceptance criteria

### Agent must deliver

- [x] 固件 latest 选择继续按硬件型号和固件渠道执行，不退回全局 latest。
- [x] OTA payload 包含硬件兼容字段：版本号、版本名、下载地址、MD5、文件大小，并带 HotGo 固件发布引用用于追踪。
- [x] 固件下载地址必须公网可达，不能把内网 TOS endpoint 下发给硬件。
- [x] 当前版本相同或更新时不应发起升级；版本比较逻辑有测试覆盖。
- [x] OTA ack success、ack failed、timeout、状态上报完成都能更新命令和设备 OTA 字段。
- [x] auto-OTA-on-status 策略可配置，默认行为与 PRD 保持一致，并且不会在真实硬件测试时意外干扰其他链路。
- [x] Admin 或 App 发起 OTA 后，API 只表示命令受理或发送，不同步等待硬件升级完成。
- [x] 测试覆盖 latest 选择、不可升级、payload、下载 URL、success、failed、timeout、状态上报完成、重复回包。
- [x] 提供真实 MQTT broker + 假硬件客户端验证方式，证明设备侧能收到 `firmware_update`，下载 URL 可访问，并能按协议回包进入 HotGo 入站处理链路。
- [x] agent 验收记录包含 fake hardware 的 MQTT topic、command id、DB 命令状态、设备 OTA 字段、固件版本变化或失败原因和 `/ready` 状态。

### Human acceptance

- [ ] 真实硬件 smoke 证明至少一台设备收到 `firmware_update`、下载固件、完成升级并回写版本或明确失败原因。
- [ ] 人工验收记录包含真实硬件的 MQTT topic、command id、DB 命令状态、设备 OTA 字段、固件版本变化和 `/ready` 状态。

## 实施记录 2026-07-08

- 现有 OTA 领域逻辑继续按 `hardware_model + firmware_channel` 选择 latest，并通过 `firmware_update` MQTT 命令下发版本号、版本名、下载 URL、MD5、文件大小和 release id。
- 已新增 `server/scripts/mojing_fake_hardware_ota`，可读取 HotGo 正式 `config.yaml`，用硬件 DeviceKey/DeviceSecret 连接真实 Baidu MQTT，订阅 `$iot/{deviceKey}/user/command`，校验 `firmware_update` payload、访问下载 URL，并回传 `response`/`status`。
- 06/07 完成后，fake hardware 回包可进入 `MojingMQTTInbound`，同步 `device_commands` 与设备 OTA 字段。
- 2026-07-08 补充新增 `server/scripts/mojing_hardware_smoke`：脚本会通过真实 Baidu IoT OpenAPI 创建模拟硬件 MQTT 凭证，写入 HotGo 设备/绑定/License 测试夹具，启动生产 `BackendSubscriber`，发布固件 release，启动本地固件下载服务，模拟硬件订阅真实 broker 并完成 `firmware_update -> download_url GET -> response -> status` 闭环。
- 本轮 fake hardware 为自动化验证使用本机临时下载 URL；真实硬件验收仍需把固件下载地址切到公网可达的 TOS/HotGo media URL 后由人工确认。

## 验证记录 2026-07-08

- `go test -count=1 ./internal/logic/mojing/firmware`
- `go run ./scripts/mojing_fake_hardware_ota -help`
- 组合验证：`go test -count=1 ./internal/logic/mojinginfra/devicemqtt ./internal/logic/mojing/mqttinbound ./internal/logic/mojing/firmware`
- 真实 broker + fake hardware OTA 闭环：`go run ./scripts/mojing_hardware_smoke -mode ota -timeout 120` 通过。证据：模拟硬件 DeviceKey `hgsmoke070809131622ba`；固件 release `1c0ffbf6-35a1-4e79-8199-c9e091ac18fa`；命令 `cmd_8208e1b5b0ca_1783501997366_14ec3a13`；下行 topic `$iot/hgsmoke070809131622ba/user/command`；`backend.device_commands.status=ack_success`；设备 `ota_status=completed`；设备固件版本更新为 `smoke-20260708091317` / `783501997`；脚本校验 `download_url` HTTP GET 成功。
- HotGo 原生 `/ready` 验收：`go run main.go http` 后 `GET http://127.0.0.1:18082/ready` 返回 `ready=true`，其中 `device_mqtt`、`device_mqtt_publisher`、`device_mqtt_subscriber`、`baidu_iot`、`volc_tos` 均为 `ok`。
- 真实硬件 OTA smoke 仍按本 issue “Human acceptance” 由人工执行；需要补真实设备的 topic、command id、下载地址、版本变化和 DB 证据。

## 验证记录 2026-07-11

- 从旧后端生产数据取得 latest `1.2.1/11` 和真实固件 `youyan_21_V1_2_1.tar`；下载文件大小 `6205440`、MD5 `2c74a1e528f91c5d03f8790f1ba409b7` 与旧库一致。
- HotGo 已把真实固件发布到火山 TOS，release `2c8fb786-d351-4e40-885b-3f2e09863327`；设备侧稳定 HTTPS 地址公网下载验证为 HTTP 200，大小和 MD5 一致。
- 使用模拟设备 `9cf074f4-eb07-47df-be2c-28b447f11f22 / MJDE028A82` 和真实百度 MQTT 完成 OTA。命令 `cmd_00d52820adc2_1783748880087_b2474b33` 经 `accepted -> executing -> ack_success`；设备表 current/target 均为 `1.2.1/11`，`ota_status=completed`。
- 公网 Centrifuge WSS 主动收到最终 `ack_success`。模拟设备持久化已安装版本后终止并重启，仍上报 `1.2.1/11`；查询 latest 返回 `upgrade_available=false`，重复发起返回 `FIRMWARE_NOT_UPGRADABLE`。
- `/ready` 为 true，`db`、`baidu_iot`、`device_mqtt`、publisher、subscriber、`volc_tos`、`centrifuge` 均为 `ok`。
- App OTA 入口不再信任客户端自报 `source`，固定使用 `app`；领域层只允许受信入口传入 `app/admin/system/vendor`。source guard v2 曾部署验证，伪造 source 不再暴露 PostgreSQL 约束错误。
- 新增厂商长期测试 Token 和指定设备、指定 release OTA 接口。使用真实旧后端 `1.2.0`、`1.2.1` 固件完成四次真实百度 MQTT 指定版本验收，命令均为 `ack_success`；Token 只存哈希，可随时 disabled，厂商操作写入 `backend.admin_operation_audits`。最终镜像 `hotgo:stage10-ota-v4-20260711-vendor-audit`，digest `sha256:3fa8e9f77f5a44d42b849342923cc1f296016caeccd132557624c086eab108f7`。
- 完整逐项证据见 `../evidence/10-ota-20260711.md`。Human acceptance 两项仍未勾选，等待真实物理硬件 smoke。

## Blocked by

- [06-mqtt-backend-identity-lease-subscriber.md](./06-mqtt-backend-identity-lease-subscriber.md)
- [07-mqtt-inbound-state-response-router.md](./07-mqtt-inbound-state-response-router.md)
