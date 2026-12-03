# MQTT 入站状态/回包路由闭环

Status: ready-for-human
Type: AFK
User stories covered: 11-15, 28, 31-32, 42, 53, 59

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

实现 HotGo 常驻 MQTT subscriber 收到硬件消息后的业务路由闭环。subscriber 收到 `$iot/{mqttDeviceKey}/user/{messageType}` 后，按设备身份解析并处理 `status`、`response`、`log`、`data`：状态上报更新运行态和设备快照，命令 response 更新 `device_commands`，拍照结果进入媒体/命令结果链路，log/data 以可排查方式记录或投影。

完成后，HotGo 不再依赖内部 HTTP 手动模拟 MQTT 回包来证明设备链路，真实 broker 入站消息可以自动驱动设备状态和命令状态。

## Acceptance criteria

- [x] 入站 topic 解析能从 MQTT DeviceKey 定位 HotGo 设备，未知设备不会导致 subscriber 崩溃。
- [x] `status` 消息更新在线状态、MQTT 状态、电量、信号、音量、亮度、色温、固件版本等设备快照。
- [x] `response` 消息按 command id 和设备身份幂等更新命令状态、错误、结果、ack 时间和 trace 信息。
- [x] `capture_photo` 等有结果命令能通过 response 路由更新结果引用，保持 Agent/App 可恢复查询。
- [x] `log` 和 `data` 消息至少具备可排查记录、计数或安全丢弃策略，未知 message type 不影响后续消息处理。
- [x] 畸形 JSON、缺少 command id、重复 response、迟到 response、跨设备 response 都有稳定处理结果。
- [x] 测试覆盖 topic 解析、四类消息、未知类型、畸形 payload、重复回包、命令不存在、设备不存在、拍照结果、运行态更新。
- [x] 真实 MQTT smoke 能通过 broker 发送一条代表性 status 和 response，并在 HotGo DB 中看到自动回写结果。
- [ ] 入站处理的高频写入策略满足百万用户推演，不因状态上报导致主设备表高频写放大。

## 实施记录 2026-07-08

- 已新增 `service.IMojingMQTTInbound` 与 `internal/logic/mojing/mqttinbound`，subscriber 入站消息按 `$iot/{mqttDeviceKey}/user/{messageType}` 路由。
- `status` 已接入 `service.MojingDevice().MQTTState`，更新在线/MQTT/电量/信号/音量/亮度/色温/固件版本。
- `response` 已接入 `service.MojingDevice().MQTTCommandResponse`，按 command id 幂等更新命令 ack、错误、结果，并复用现有拍照/OTA 同步逻辑。
- `log`/`data`、畸形 JSON、未知 topic/type、缺 command id 已落 `backend.device_mqtt_inbound_events`，不会拖垮 subscriber。
- 2026-07-08 补充修正：真实 broker smoke 暴露 `recordInboundEvent` 使用 GoFrame `Exec` 时 `$10::jsonb` 被错误替换成 `$1` + `0` 的 PostgreSQL 参数问题；已改为 `sql.DB.ExecContext`，入站审计事件可正常落 `backend.device_mqtt_inbound_events`。

## 验证记录 2026-07-08

- `go test -count=1 ./internal/logic/mojing/mqttinbound`
- 组合验证：`go test -count=1 ./internal/logic/mojinginfra/devicemqtt ./internal/logic/mojing/mqttinbound ./internal/logic/mojing/firmware`
- 真实 broker status/response smoke：`go run ./scripts/mojing_hardware_smoke -mode mqtt -timeout 90` 通过。模拟硬件先向 `$iot/hgsmoke07080913006af1/user/status` 上报 `online/connected`，HotGo DB `backend.device_state_current` 达到 `online/connected`；随后 HotGo 下发 `notification`，模拟硬件经 `$iot/hgsmoke07080913006af1/user/response` 回包，命令 `cmd_8512870a6b34_1783501982656_8c29f90b` 最终 `ack_success`。
- 修复后复跑 `go test -count=1 ./internal/logic/mojing/mqttinbound ./scripts/mojing_hardware_smoke` 通过；第二次真实 broker smoke 无入站审计落库错误。
- 2026-07-10 分阶段验收使用阶段 03 的同一台设备发布真实 `$iot/{DeviceKey}/user/status`。HotGo 自动把设备更新为 `online/connected`、电量 `88`、信号 `92`、固件 `simulator-0.3.0`，入站审计为 `status/handled`，Pairing Session `34996176-c470-4e16-ab64-6860a2b3603c` 进入 `mqtt_online`。本轮没有调用内部 HTTP 回包接口或直接写库推进状态。

## Blocked by

- [05-device-activation-bind-gate.md](./05-device-activation-bind-gate.md)
- [06-mqtt-backend-identity-lease-subscriber.md](./06-mqtt-backend-identity-lease-subscriber.md)
