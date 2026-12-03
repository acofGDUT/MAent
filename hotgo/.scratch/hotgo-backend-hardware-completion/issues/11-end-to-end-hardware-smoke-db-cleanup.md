# 端到端真实硬件 smoke gate 与 live DB 清理

Status: ready-for-agent
Type: AFK
User stories covered: 56-65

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

建立硬件生产闭环的最终验收 gate：用 HotGo 原生启动和真实配置，跑通一台真实硬件从 App 创建配网会话、本地下发 WiFi 和 pairing token、硬件联网注册，到对话、命令、OTA、Admin 审计的完整路径，并清理或隔离 live DB 中的 `tdd-*` 测试数据。完成后，团队可以用一个明确的 smoke 证据包判断硬件后端是否真的达到生产闭环，而不是只看到单测或 MQTT publish 成功。

## Acceptance criteria

- [ ] smoke 从 HotGo 原生启动开始，配置来自 HotGo 配置链，不使用旧后端或 standalone helper 作为主运行时。
- [ ] `/ready` 证明 PostgreSQL、Redis、MQTT publisher、MQTT subscriber、Baidu IoT、License provider、TOS、Volc RTC/Agent 相关依赖处于预期状态。
- [ ] 真实硬件完成 App 创建配网会话、本地下发 WiFi 和 pairing token、联网注册、Baidu IoT 凭证分配、License 绑定激活、设备激活、App 用户绑定和配网状态 success。
- [ ] smoke 证据证明 HotGo 没有接收、保存或打印 WiFi SSID、WiFi 密码。
- [ ] 真实硬件完成 MQTT online/status 上报，HotGo 自动更新运行态和快照。
- [ ] App、Admin 或 Agent 发起代表性命令，硬件通过 MQTT 回包，HotGo 自动更新 `device_commands`。
- [ ] 真实硬件完成火山 RTC 凭证获取、StartVoiceChat、Agent forward 和至少一个可观测回调。
- [ ] 真实硬件完成一次 OTA 成功或可解释失败，DB 中有 command、device OTA 字段和固件版本证据。
- [ ] Admin 完成至少一次高风险操作或重试，并产生可查询审计记录。
- [ ] smoke 证据包包含命令、HTTP 响应、MQTT topic、command id、roomId/taskId、DB 查询、日志关键行和 known gaps。
- [ ] live DB 中历史 `tdd-*` 固件、命令、设备或 credential 数据被清理、隔离或明确标记，真实验收数据不与测试数据混淆。
- [ ] smoke gate 文档说明百万用户量级下的高频写、索引、命令表增长、审计保留、MQTT reconnect 和推送风暴风险。

## Blocked by

- [01-hardware-config-readiness.md](./01-hardware-config-readiness.md)
- [02-device-registration-baidu-iot-provisioning.md](./02-device-registration-baidu-iot-provisioning.md)
- [02a-device-network-provisioning-session.md](./02a-device-network-provisioning-session.md)
- [03-device-token-hardware-api-auth.md](./03-device-token-hardware-api-auth.md)
- [04-device-license-provider-activation.md](./04-device-license-provider-activation.md)
- [05-device-activation-bind-gate.md](./05-device-activation-bind-gate.md)
- [06-mqtt-backend-identity-lease-subscriber.md](./06-mqtt-backend-identity-lease-subscriber.md)
- [07-mqtt-inbound-state-response-router.md](./07-mqtt-inbound-state-response-router.md)
- [08-real-hardware-ota-closed-loop.md](./08-real-hardware-ota-closed-loop.md)
- [09-volc-rtc-room-startvoicechat-agent-forward.md](./09-volc-rtc-room-startvoicechat-agent-forward.md)
- [10-admin-hardware-ops-audit.md](./10-admin-hardware-ops-audit.md)
