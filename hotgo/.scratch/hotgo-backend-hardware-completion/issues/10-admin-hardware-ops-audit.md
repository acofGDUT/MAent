# Admin 硬件运维操作与审计补完

Status: ready-for-human
Type: AFK
User stories covered: 34-45, 56-60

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

补完 Admin 侧硬件运维入口，让运维人员能在 HotGo 后台查看和操作硬件闭环中的关键状态：注册、激活、绑定、MQTT、License、命令、OTA、RTC 房间和错误。高风险操作必须走领域用例并写审计，包括激活重试、License 重试、命令重放、OTA 重试、解绑、禁用、退役和审计查询。

这个切片不直接实现底层 provider 或 MQTT 入站逻辑，而是在前面领域能力完成后，为运维人员提供可用、可审计、不可绕过领域规则的后台入口。

## Acceptance criteria

- [ ] Admin 排查视图能展示设备注册、生命周期、绑定、MQTT credential、运行态、License、命令、OTA 和 RTC 房间关键状态。
- [ ] 激活重试、License 重试、命令重放、OTA 重试、解绑、禁用、退役都调用领域用例，不能直接改主表绕过规则。
- [ ] 高风险操作必须填写原因，并写入审计记录。
- [ ] 审计记录包含操作者、动作、目标、原因、前后摘要、trace id 和时间。
- [ ] Admin 能查看 MQTT publish 失败、入站处理错误、subscriber 状态、重复 DeviceKey 风险和停留在 `sent` 的命令。
- [ ] Admin 能查看 License provider 错误、重试次数、credential 引用和最近 retry 时间。
- [ ] Admin 能查看 OTA 目标版本、当前版本、最近命令、失败原因和升级结果。
- [ ] Admin 能查看 RTC room/task/device/user 映射和 StartVoiceChat/agent forward 关键错误。
- [ ] 测试覆盖权限、原因必填、审计写入、领域用例调用、禁止直接改表、各类重试和状态展示。
- [ ] live DB 验收能看到 `admin_operation_audits` 从 0 进入真实运维数据，并能通过 trace id 串起操作和领域结果。

## 实施记录 2026-07-08

- 已新增/补齐 Admin API 与 Controller：排查视图、审计列表、激活重试、固件设 latest、License 重试、OTA 重试、命令重放、Admin 解绑、禁用、退役。
- `internal/logic/mojing/adminops` 已实现高风险操作 reason 必填和 `backend.admin_operation_audits` 写入，审计包含操作者、动作、目标、原因、前后摘要、trace id。
- 排查视图已覆盖设备生命周期/注册错误、绑定、MQTT credential、运行态、License、最近命令、OTA、RTC 房间、MQTT 入站错误和 MQTT 配置状态；不输出 MQTT secret 或 License credential 内容。
- 激活重试走 `service.MojingDevice().ActivateDevice`；License/OTA/命令重放走现有领域 service；禁用/退役更新生命周期并写审计；退役会撤销设备 token；Admin 解绑会更新 active binding 并尝试下发 `user_unbind`。
- 已新增默认跳过的真实配置测试 `TestRealConfigHardwareDependencies`，可用本机真实 `config.yaml` 显式验证硬件依赖配置。

## 验证记录 2026-07-08

- `go test -count=1 ./internal/logic/mojing/adminops`
- `go test -count=1 ./internal/model/mojingconfig ./internal/cmd ./internal/router ./internal/logic/mojinginfra/devicemqtt ./internal/logic/mojing/mqttinbound ./internal/logic/mojing/rtc ./internal/logic/mojinghealth ./internal/logic/mojing/firmware ./internal/logic/mojing/adminops`
- `HOTGO_VALIDATE_REAL_CONFIG=1 GF_GCFG_PATH=/Volumes/tiancai/魔镜重构/hotgo/server/manifest/config GF_GCFG_FILE=config.yaml go test -count=1 ./internal/model/mojingconfig -run TestRealConfigHardwareDependencies`
- 还未做浏览器后台页面点击验收；live DB 中 `admin_operation_audits` 的人工操作证据需要通过真实 Admin HTTP 请求补充。

## 本轮处理状态 2026-07-08

- 本轮按人工确认暂不推进 Admin UI/live HTTP audit 验收；未新增 issue10 代码或真实 Admin 操作证据。
- 本轮只复用 `/ready` 和硬件 smoke 暴露的状态作为 06-09 的辅助证据，不把它计入 issue10 完成。

## Blocked by

- [04-device-license-provider-activation.md](./04-device-license-provider-activation.md)
- [05-device-activation-bind-gate.md](./05-device-activation-bind-gate.md)
- [07-mqtt-inbound-state-response-router.md](./07-mqtt-inbound-state-response-router.md)
- [08-real-hardware-ota-closed-loop.md](./08-real-hardware-ota-closed-loop.md)
- [09-volc-rtc-room-startvoicechat-agent-forward.md](./09-volc-rtc-room-startvoicechat-agent-forward.md)
