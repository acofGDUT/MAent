# MQTT 后端身份 registry lease 与 publisher/subscriber 启动

Status: ready-for-human
Type: AFK
User stories covered: 11-15, 41-42, 48-50, 53, 57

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

把 HotGo 的 MQTT 能力从“能 publish”补成“后端 MQTT 身份可管理、可防互踢、可启动 subscriber”的基础闭环。HotGo 支持 static 和 registry lease 两种后端服务端身份模式；registry 模式能 acquire、heartbeat、release，避免多个后端实例共用同一个 DeviceKey。HotGo 原生启动时能同时初始化 publisher 和常驻 subscriber，并通过 readiness 暴露状态。

这个切片建立 MQTT 连接和订阅入口，但不要求完成所有入站消息业务处理；具体 `status/response/log/data` 路由在下一个 MQTT 入站 issue 中完成。

## Acceptance criteria

- [x] MQTT 后端服务端身份与硬件设备 MQTT 身份分离，配置和日志表达清晰。
- [x] static 模式支持本地单实例运行，registry lease 模式支持多实例安全运行。
- [x] registry lease 支持 acquire、heartbeat、release、lease 过期、heartbeat 失败阈值和重试退避。
- [x] HotGo 启动 subscriber 时不会与已有生产/测试 MQTT 身份互踢；重复 DeviceKey 冲突必须被测试并清晰报错。
- [x] MQTT subscriber 能连接 broker、订阅硬件 user topic pattern，并在断线后按配置重连。
- [x] `/ready` 能体现 MQTT publisher、subscriber、registry lease 的启用、跳过、失败或健康状态。
- [x] 测试覆盖 static、registry acquire、heartbeat、release、lease 失效、无身份可用、重复 DeviceKey、subscriber 连接失败和重连。
- [x] 真实 MQTT smoke 覆盖 publish、duplicate DeviceKey 互踢和 subscriber 订阅启动。
- [x] 日志不得输出 MQTT DeviceSecret；只允许输出 masked key、client id、lease id、broker 和状态。

## 实施记录 2026-07-08

- 已实现 `internal/logic/mojinginfra/devicemqtt` 的 backend identity、registry lease acquire/heartbeat/release、subscriber、runtime publisher 复用和配置校验。
- HotGo 原生启动已在 `internal/cmd/http.go` 接入 `startMojingDeviceMQTTSubscriber`，subscriber 使用 `$iot/+/user/+` 并接到 `service.MojingMQTTInbound()`。
- readiness 已拆出 `device_mqtt`、`device_mqtt_publisher`、`device_mqtt_subscriber`、`device_mqtt_lease` 子项。
- 已加重复 backend DeviceKey 冲突测试，subscriber 状态输出只保留 masked key/status，不输出 DeviceSecret。
- 2026-07-08 补充修正：`/ready` 的 MQTT publisher/subscriber 检查改为复用当前 runtime publisher；HotGo 已启动 subscriber 时不会再为了 readiness 新建同一个 static backend DeviceKey 的第二条 MQTT 连接，避免把自身 subscriber 踢下线。
- 新增 `server/scripts/mojing_hardware_smoke`，用于真实 Baidu IoT + 模拟硬件 + HotGo 生产 subscriber 的可复跑 smoke；脚本只输出 DeviceKey 和状态，不输出 DeviceSecret。

## 验证记录 2026-07-08

- `go test -count=1 ./internal/logic/mojinginfra/devicemqtt`
- `go test -count=1 ./internal/cmd ./internal/router ./internal/logic/mojinghealth`
- `HOTGO_VALIDATE_REAL_CONFIG=1 GF_GCFG_PATH=/Volumes/tiancai/魔镜重构/hotgo/server/manifest/config GF_GCFG_FILE=config.yaml go test -count=1 ./internal/model/mojingconfig -run TestRealConfigHardwareDependencies`
- 真实 broker + 模拟硬件 smoke：`go run ./scripts/mojing_hardware_smoke -mode mqtt -timeout 90` 通过。证据：HotGo subscriber `connected`，backend key 日志为 masked `xz_***r01`；模拟硬件 DeviceKey `hgsmoke07080913006af1`；下行 topic `$iot/hgsmoke07080913006af1/user/command`；命令 `cmd_8512870a6b34_1783501982656_8c29f90b` 最终 `backend.device_commands.status=ack_success`。
- HotGo 原生启动 smoke：`go run main.go http` 使用当前 `server/manifest/config/config.yaml` 启动，日志显示 `Mojing device MQTT subscriber started`，`GET http://127.0.0.1:18082/ready` 返回 `ready=true`，`device_mqtt`、`device_mqtt_publisher`、`device_mqtt_subscriber` 均为 `ok`，`device_mqtt_lease` 因 static 模式为 `skipped`。
- 2026-07-10 分阶段验收使用阶段 03 注册的同一台设备，从设备自身受保护身份读取 MQTT 凭证，成功连接真实 Baidu broker 并订阅 `$iot/{DeviceKey}/user/command`。线上 `/ready` 的 `device_mqtt_subscriber=ok`，本轮没有创建直接写库的 smoke fixture。

## Blocked by

- [01-hardware-config-readiness.md](./01-hardware-config-readiness.md)
