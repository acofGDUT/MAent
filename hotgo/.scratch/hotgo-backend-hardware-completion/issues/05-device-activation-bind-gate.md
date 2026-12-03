# 设备激活策略与绑定门禁

Status: ready-for-human
Type: AFK
User stories covered: 21-30, 54, 59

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

把 `registered -> activated` 的语义做实，并让 App 绑定链路只接受满足激活策略的设备。设备只有在 HotGo 确认设备身份、可用 MQTT 凭证、策略要求的 License 状态和基础可达性满足后，才能进入 `activated`；未激活、禁用、退役、被他人绑定或缺少关键前置条件的设备必须被绑定门禁拒绝。

完成后，`activated` 不再只是本地 update，而是一个可解释、可测试、可审计的设备生命周期状态。

## Acceptance criteria

- [x] 激活策略集中在设备领域用例中，明确检查 MQTT credential、License 状态和基础可达性要求。
- [x] 设备注册成功但 provider 未完成时保持 `registered` 或明确的中间/失败状态，不得直接进入 `activated`。
- [x] App 用户绑定设备时必须检查生命周期、License、MQTT credential、禁用/退役状态和活跃 owner 冲突。
- [x] 同一设备同一时刻只能有一个活跃 owner；同一用户可以绑定多台已激活设备并设置默认设备。
- [ ] 解绑时后端绑定关系和硬件 `user_unbind` 补偿命令都有可查询结果；停留在 `sent` 的解绑命令可被后续运维识别。
- [x] 禁用和退役状态不能被绑定或命令下发误绕过。
- [ ] 测试覆盖未激活禁止绑定、已激活可绑定、License 缺失禁止绑定、MQTT credential 缺失禁止绑定、owner 冲突、多设备、默认设备、解绑补偿、禁用/退役拒绝。
- [ ] live DB 验收能证明不再出现“所有设备都是 activated 但 License 为空”的语义漂移。
- [x] 错误码能区分 `DEVICE_NOT_ACTIVATED`、设备已绑定、设备禁用、设备退役、License 不可用和 MQTT credential 不可用。

## Implementation evidence

- 2026-07-08 新增设备领域激活策略 `ActivationPolicy`，集中检查 active MQTT credential 和策略要求的 activated License。
- `ActivateDevice` 现在先走 `ensureDeviceActivationReady`，缺 MQTT 返回 `DEVICE_MQTT_CREDENTIAL_NOT_FOUND`，缺 activated License 返回 `DEVICE_LICENSE_NOT_ACTIVATED`。
- 生产激活策略要求设备当前为 `online/connected`，否则返回 `DEVICE_OFFLINE`；这是激活瞬间的基础可达性证据，不把用户绑定变成持续在线门禁。
- `BindDevice` 现在先走 `ensureDeviceBindable`，拒绝未激活、缺 MQTT、缺 License、禁用、退役设备，再检查 owner 冲突。
- 注册成功保持 `registered`；真实 HTTP smoke 中注册后直接激活被 `DEVICE_LICENSE_NOT_ACTIVATED` 拒绝，证明不会在 provider 未完成时错误推进。
- 已覆盖同一设备 owner 冲突、同一用户多设备绑定、禁用/退役拒绝、缺前置条件拒绝。
- 2026-07-10 `BindDevice` 补齐用户级事务锁和设备行锁，确保并发抢绑只会产生一个 owner；同用户重复请求返回同一 `binding_id`，第一台自动成为默认设备。

## Real acceptance

tests:

```bash
cd /Volumes/tiancai/魔镜重构/hotgo/server
go test -count=1 ./internal/logic/mojing/device
```

real_http_smoke:

- HotGo 原生启动：`go run main.go http`。
- `POST /internal/devices/register` 使用真实 `config.yaml` 注册密钥完成测试设备注册。
- `POST /internal/devices/{device_id}/activate` 使用注册响应返回的设备 token 进入激活入口。
- 结果按预期返回 `DEVICE_LICENSE_NOT_ACTIVATED`，证明 `registered -> activated` 被 License 前置条件拦住。
- 测试设备、MQTT credential、state、device token 已清理；复查该 `device_id` 在 `backend.devices` 剩余 `0` 条。

stage_06_real_acceptance:

- 设备 `MJF9C28569` 由原 Pairing 用户 `bced6a09-2d2d-4c70-a382-4bb0f42040d0` 绑定，绑定 ID `eebd03a6-f31c-433b-b9f6-fd3596e635f3`，`is_primary=true`。
- 重复绑定活跃记录数仍为 `1`；另一用户抢绑返回 `DEVICE_BOUND_CONFLICT`。
- Pairing Session `2a069430-8157-456e-bc40-0e1d35c79ba7` 进入 `success`，用户摘要和“我的设备”均可查询当前默认设备。

known_gaps:

- 第一台默认设备已完成 real HTTP smoke；显式切换默认设备和解绑 `user_unbind` 补偿命令仍需在后续设备控制/解绑批次验收。
- 2026-07-10 分阶段验收已证明“真实 Volc License 成功后可将已有 MQTT 凭证的设备激活”：设备 `MJ010AA3D4` 从 `registered` 进入 `activated`，Pairing Session 进入 `activated`。本结论仍不表示历史 activated/License 空数据已迁移清理，用户绑定属于下一阶段。
- 2026-07-10 最终验收设备 `MJF9C28569` 同时满足活跃 MQTT 凭证、`online/connected` 和 TOS 可下载的已激活 License，生命周期进入 `activated`；Pairing Session 仍为 `activated`，`bound_at/completed_at` 为空。

capacity:

- 绑定/激活都是低频生命周期操作；门禁查询只查单设备 active credential、License 和 owner，避免列表 N+1 或高频写入。后续默认设备/解绑补偿验收需继续确认命令表增长和失败命令清理策略。

## Blocked by

- [02-device-registration-baidu-iot-provisioning.md](./02-device-registration-baidu-iot-provisioning.md)
- [04-device-license-provider-activation.md](./04-device-license-provider-activation.md)
