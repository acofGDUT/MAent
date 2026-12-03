# 设备命令状态闭环

Status: ready-for-human
Type: AFK
User stories covered: 18

## 测试验收规范

- [x] 本 issue 已按 [08-测试验收与配置设计规范.md](/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/08-测试验收与配置设计规范.md) 完成配置驱动真实验收。
- [x] 已通过 HotGo 原生命令 `go run main.go http` 启动，运行配置来自 `server/manifest/config/config.yaml`，`/ready` 返回 PostgreSQL 和 Redis 均为 `ok`。
- [x] 已通过 `./scripts/acceptance_01_07_real.sh`，证据文件：[01-07-config-driven-acceptance-20260706165856.md](../acceptance/01-07-config-driven-acceptance-20260706165856.md)。

## What to build

实现设备命令从 App/内部入口接收、创建 `command_id`、异步下发、状态推进、ack/失败/超时和状态查询的完整路径。实现前必须对齐当前生产硬件使用的 MQTT 指令、下发 topic、payload 和回包契约，不能只做抽象状态机。完成后，设备命令不会同步等待硬件结果，App 和后台都可以通过命令读模型查询当前状态。

## Implementation and real acceptance

2026-07-06 已对照现有生产链路代码和文档实现并真实验收设备命令链路。

旧合同参考：

- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/enums/DeviceCommandEnum.java`
- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/service/device/DeviceCommandValidator.java`
- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/service/device/DeviceControlServiceImpl.java`
- `/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/service/mqtt/MqttMessageHandlerImpl.java`

证据文件：[01-07-config-driven-acceptance-20260706165856.md](../acceptance/01-07-config-driven-acceptance-20260706165856.md)

验收命令：

- `app_command_id`: `cmd_e10a4fa464a5_1783328339995_7917d914`
- `agent_command_id`: `cmd_e10a4fa464a5_1783328341227_26b515b7`
- `mqtt_topic`: `$iot/acc-mqtt-20260706165856-22895/user/command`
- `mqtt_qos`: `1`
- DB 状态：`ack_success`

真实验收覆盖：

- App 创建命令立即返回 `command_id` 和 accepted，不同步等待硬件。
- MQTT 下发壳对齐当前硬件生产契约：`cmd/data/timestamp/command_id`。
- MQTT 回包 topic 和壳对齐当前硬件生产契约：`$iot/{mqttDeviceKey}/user/response`，顶层 `command_id/command/status/message/result/timestamp`。
- `success` 映射 `ack_success`；`failed` 映射 `ack_failed`。
- 重复 ack 返回 `duplicate=true`，不会重复推进结果。
- 无 `command_id` 回包返回 `DEVICE_COMMAND_RESPONSE_INVALID`。
- 超时入口映射 `timeout`。
- 未绑定用户下发命令返回 `DEVICE_NOT_BOUND`。
- 命令目录保留旧枚举，并补入旧实际下发但枚举未覆盖的 `user_unbind`、`firmware_update`。

2026-07-07 规范更新：

- App 命令入口已迁为 `/api/mojing/devices/{device_id}/commands` 和 `/api/mojing/devices/{device_id}/commands/{command_id}`。
- MQTT 回包和超时入口由 `/internal/mqtt/command-responses`、`/internal/commands/{command_id}/timeout` 原生注册，不再走 runtime wrapper。
- 命令创建仍立即返回 `command_id`、accepted/downlink，不同步等待硬件 ack。
- Verification: `go test ./internal/logic/mojing/device ./internal/router -count=1`。

## Acceptance criteria

- [x] 实现必须符合 HotGo 后端规范 `00-HotGo后端设计总纲.md`、`01-代码结构与分层设计规范.md`、`03-领域边界与数据权属设计规范.md`、`05-设备与硬件链路设计规范.md`、`07-错误码Trace与可观测性设计规范.md`、`06-数据库与迁移设计规范.md`，不得同步等待硬件 ack 作为 API 成功条件。
- [x] 设备命令创建后返回 `command_id` 和 accepted 状态。
- [x] 命令状态支持 `accepted`、`sent`、`ack_success`、`ack_failed`、`timeout`、`cancelled`。
- [x] 实现必须先盘点并对齐当前硬件生产指令目录和参数校验，至少参考 `ruoyi-vue-pro/docs/后端-MQTT指令参数设计.md`、`DeviceCommandEnum`、`DeviceCommandValidator`、`DeviceControlServiceImpl` 和 `MqttMessageHandlerImpl`，不得随意改名或丢失硬件已支持的 `cmd`。
- [x] MQTT 下发必须对齐当前硬件生产主题和消息壳：`$iot/{mqttDeviceKey}/user/command`、QoS 1、UTF-8 JSON，payload 包含 `cmd`、`data`、`timestamp`、`command_id`，其中 `command_id` 是硬件回包关联键。
- [x] 命令目录至少覆盖既有普通指令：`volume_up`、`volume_down`、`volume_set`、`capture_photo`、`light_color_temp`、`light_brightness_up`、`light_brightness_down`、`light_brightness_set`、`light_preset_mode`、`set_idle_timeout`、`leaveRoom`、`refreshCredential`、`notification`。
- [x] 实际会下发但旧枚举未覆盖的 `user_unbind`、`firmware_update` 必须作为设备命令专题处理，不能因为不在旧 `DeviceCommandEnum` 中被遗漏；具体 OTA 和解绑业务可由对应 issue 承接。
- [x] MQTT 回包必须对齐当前硬件生产 `response` 契约：`$iot/{mqttDeviceKey}/user/response`，顶层包含 `command_id`、可选 `command`、`status`、`message`、`result`、`timestamp`；`status=success` 映射为 `ack_success`，失败、异常、空状态或无效结果映射为 `ack_failed`，到截止时间仍无有效回包映射为 `timeout`。
- [x] 多实例或多 worker 部署下必须有命令归属或幂等处理机制，避免多个实例重复消费同一硬件回包；可参考现有生产链路 `{env}:cmd:owner:{commandId}` 的设计。
- [x] 命令下发前校验当前用户或内部调用方对设备的合法访问。
- [x] 命令状态可按 `command_id` 和设备维度查询。
- [x] 超时和失败返回稳定错误码与 `trace_id`。
- [x] 测试覆盖旧 MQTT 下发壳、旧 response 回包映射、状态机、超时、重复 ack、失败 ack、无 `command_id` 回包、迟到回包和权限校验。

## Blocked by

- [04-device-runtime-mqtt-identity.md](./04-device-runtime-mqtt-identity.md)
