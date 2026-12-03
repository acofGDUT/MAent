# 设备运行态与 MQTT 身份闭环

Status: ready-for-human
Type: AFK
User stories covered: 14-17, 54

## 测试验收规范

- [x] 本 issue 已按 [08-测试验收与配置设计规范.md](/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/08-测试验收与配置设计规范.md) 完成配置驱动真实验收。
- [x] 已通过 HotGo 原生命令 `go run main.go http` 启动，运行配置来自 `server/manifest/config/config.yaml`，`/ready` 返回 PostgreSQL 和 Redis 均为 `ok`。
- [x] 已通过 `./scripts/acceptance_01_07_real.sh`，证据文件：[01-07-config-driven-acceptance-20260706165856.md](../acceptance/01-07-config-driven-acceptance-20260706165856.md)。

## What to build

实现设备运行态和 MQTT 身份的第一条闭环：设备侧凭证、MQTT 连接身份、在线 presence、状态快照上报和 App 查询。完成后，生命周期、绑定关系和在线状态不会混在一张主表里，App 能看到设备是否在线以及最近状态快照。

## Implementation and real acceptance

2026-07-06 已通过真实后端和 PostgreSQL `backend` schema 验收运行态与 MQTT 身份。

证据文件：[01-07-config-driven-acceptance-20260706165856.md](../acceptance/01-07-config-driven-acceptance-20260706165856.md)

覆盖路径：

- `backend.device_mqtt_credentials` 保存设备侧 `mqtt_device_key`，不依赖 App 用户身份。
- `POST /internal/mqtt/presence` 模拟 MQTT presence，更新 `device_state_current.online_state/mqtt_state`。
- `POST /internal/mqtt/state` 模拟设备状态快照，更新电量、信号、音量、亮度、色温等运行态字段。
- `GET /api/mojing/devices/{device_id}/snapshot` 只允许当前绑定 owner 查询运行态。

2026-07-07 规范更新：

- MQTT presence/state 内部入口已由 `router.RegisterMojingInternalRoutes` 原生注册到 `/internal/mqtt/presence` 和 `/internal/mqtt/state`，并转调 `service.MojingDevice()`。
- App 运行态读取入口迁为 `/api/mojing/devices/{device_id}/snapshot`。
- 生命周期 `registered/activated` 仍在设备主表；在线/离线只写 `backend.device_state_current`。
- Verification: `go test ./internal/logic/mojing/device ./internal/router -count=1`。
- `backend.devices.lifecycle_status` 仍表示 `registered/activated` 生命周期，在线/离线没有写入设备主表。

## Acceptance criteria

- [x] 实现必须符合 HotGo 后端规范 `00-HotGo后端设计总纲.md`、`01-代码结构与分层设计规范.md`、`03-领域边界与数据权属设计规范.md`、`05-设备与硬件链路设计规范.md`、`07-错误码Trace与可观测性设计规范.md`、`06-数据库与迁移设计规范.md`，不得把在线运行态写成设备生命周期状态。
- [x] 设备 MQTT 身份由 HotGo 管理，设备侧凭证不依赖 App 用户身份。
- [x] 在线状态使用运行态机制表达，设备主表不因每次心跳更新。
- [x] 设备状态快照能被上报、保存和按当前用户归属查询。
- [x] App 只能查看当前用户绑定设备的在线状态和状态快照。
- [x] 离线/在线变化有明确状态变化语义，不因每次心跳重复制造业务事件。
- [x] 测试覆盖 MQTT 身份、状态快照、在线状态查询和用户隔离。

## Blocked by

- [03-device-binding-my-mirrors.md](./03-device-binding-my-mirrors.md)
