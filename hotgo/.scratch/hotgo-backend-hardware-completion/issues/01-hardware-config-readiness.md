# 硬件配置迁移与 readiness 校验

Status: ready-for-human
Type: AFK
User stories covered: 46-50, 55, 57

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

把旧后端硬件链路所需配置迁移到 HotGo 的 Mojing 配置链，并让 HotGo 原生启动后能通过 `/ready` 证明这些配置和依赖的启用、跳过或失败状态。完成后，后续设备注册、Baidu IoT provisioning、License、MQTT、TOS、Volc RTC、Agent 转发和公网回调都从同一套 HotGo 配置读取，不再依赖临时环境变量或旧后端配置文件。

配置迁移范围包括 MQTT 服务端身份、MQTT registry lease、Baidu IoT OpenAPI、设备注册、Device License、Volc TOS、Volc RTC、public URL、firmware 和 hardware admin 策略。密钥类配置只能通过运行时 secret 或本机未提交配置注入，不能写入 PRD、issue、示例配置或测试日志。

## Acceptance criteria

- [x] 配置结构覆盖 PRD 中列出的 HotGo 必需配置组，并通过 HotGo Mojing 配置读取入口加载。
- [x] 旧后端的 `mqtt`、`mqtt.iotcore`、`mqtt.registry`、`baidu.iot.openapi`、`yudao.device`、`yudao.firmware`、`volc.tos`、`volc.rtc`、`mojing.public` 配置来源已逐项映射到 HotGo 配置。
- [x] 配置示例只包含占位符或引用名，不包含真实 DeviceSecret、AK/SK、License secret、callback signature、API key 或数据库密码。
- [x] HotGo 原生启动时，开启的硬件依赖能在 `/ready` 中体现为 `ok` 或 `fail`；关闭的依赖体现为 `skipped`。
- [x] 缺少生产启用能力所需配置时，错误信息能明确指出缺哪个配置组或字段，而不是运行到业务流程后才失败。
- [x] 测试覆盖配置加载、默认值、缺失必填项、secret 不落日志、`/ready` 的 ok/fail/skipped 三类状态。
- [x] 真实验收使用 HotGo 原生启动和配置文件驱动，不能用 standalone helper 或临时环境变量替代正式配置链路。
- [x] 验收记录包含启动命令、配置路径、`/ready` 响应、目标测试命令和未启用外部依赖的原因。

## Implementation evidence

- 2026-07-08 已补齐 HotGo Mojing 配置结构：`deviceMqtt.registryLease`、`baiduIotOpenApi`、`deviceRegistration`、`deviceLicense`、`volcTos`、`volcRtc`、`firmware`、`public`、`hardwareAdmin`。
- 真实运行配置已写入 `server/manifest/config/config.yaml` 的 `mojing` 段；该文件为本机 ignored 配置，包含运行 secret/secret 引用，不在 issue 文档展开。
- 示例配置已写入 `server/manifest/config/config.example.yaml`，只保留占位符和 `secret://...` 引用。
- `/ready` 已扩展硬件依赖检查：`device_mqtt`、`device_registration`、`baidu_iot`、`device_license`、`volc_tos`、`volc_rtc`。
- `device_mqtt` readiness 已开启真实 MQTT connect 检查；首次真实验收暴露 TLS `ServerName` 缺失，已修复 `internal/logic/mojinginfra/devicemqtt/publisher.go`。

## Real acceptance

config:

- `server/manifest/config/config.yaml`
- `config_section: mojing`

start:

```bash
cd /Volumes/tiancai/魔镜重构/hotgo/server
go run main.go http
```

health:

```json
{"service":"hotgo","status":"ok","version":"2.18.9"}
```

ready:

```json
{"service":"hotgo","ready":true,"checks":{"baidu_iot":{"status":"ok"},"db":{"status":"ok"},"device_license":{"status":"ok"},"device_mqtt":{"status":"ok"},"device_registration":{"status":"ok"},"mq":{"status":"skipped"},"redis":{"status":"ok"},"volc_rtc":{"status":"ok"},"volc_tos":{"status":"ok"}}}
```

tests:

```bash
cd /Volumes/tiancai/魔镜重构/hotgo/server
go test -count=1 ./internal/logic/mojinginfra/devicemqtt ./internal/model/mojingconfig ./internal/logic/mojinghealth ./internal/logic/mojing/device ./internal/logic/mojing/license ./internal/router
```

known_gaps:

- `mq` 当前按 HotGo 真实配置为 disabled，因此 `/ready` 显示 `skipped`。
- Baidu/Volc 的 `/ready` 当前验证配置完整性；真实 provider HTTP 调用 smoke 归属后续 provider adapter 验收。

capacity:

- `/ready` 为部署/探活路径，不写高频业务表；`device_mqtt` 只在 readiness 请求时做短连接检查，不产生无界数据增长。

## Blocked by

None - can start immediately
