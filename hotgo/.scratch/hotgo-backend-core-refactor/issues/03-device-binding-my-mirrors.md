# 设备绑定与我的魔镜闭环

Status: ready-for-human
Type: AFK
User stories covered: 8-13, 53

## 测试验收规范

- [x] 本 issue 已按 [08-测试验收与配置设计规范.md](/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/08-测试验收与配置设计规范.md) 完成配置驱动真实验收。
- [x] 已通过 HotGo 原生命令 `go run main.go http` 启动，运行配置来自 `server/manifest/config/config.yaml`，`/ready` 返回 PostgreSQL 和 Redis 均为 `ok`。
- [x] 已通过 `./scripts/acceptance_01_07_real.sh`，证据文件：[01-07-config-driven-acceptance-20260706165856.md](../acceptance/01-07-config-driven-acceptance-20260706165856.md)。

## What to build

实现 App 用户登录后的核心设备路径：设备注册/激活入口、登录用户绑定设备、绑定冲突、解绑、多设备列表、默认魔镜设置和我的魔镜查询。完成后，一个用户可以拥有多台魔镜，一台魔镜同一时刻只有一个活跃 owner，默认魔镜属于绑定关系。

## Implementation and real acceptance

2026-07-06 已通过真实后端和 PostgreSQL `backend` schema 验收设备核心路径。

证据文件：[01-07-config-driven-acceptance-20260706165856.md](../acceptance/01-07-config-driven-acceptance-20260706165856.md)

验收数据：

- `device_id`: `dfa75573-03c9-4b4e-ad13-b64b2917a7c3`
- `owner_user_id`: `73503593-1c3f-49fd-82ba-de04558ab6d1`
- `mqtt_key`: `acc-mqtt-20260706165856-22895`

覆盖路径：

- `POST /internal/devices/register` 创建设备和 MQTT 身份。
- `POST /internal/devices/{device_id}/activate` 激活生命周期，不混入在线态。
- `POST /api/mojing/devices/{device_id}/bind` 使用当前 Bearer 用户作为 owner。
- `GET /api/mojing/devices/my` 返回当前用户的我的魔镜列表。
- `POST /api/mojing/devices/{device_id}/default` 设置唯一默认设备。

2026-07-07 规范更新：

- 设备绑定、解绑、我的魔镜、默认设备已迁入 HotGo 原生 `service.MojingDevice()` 和 `logic/mojing/device`。
- 内部设备注册/激活入口保留 `/internal/devices/register` 和 `/internal/devices/{device_id}/activate`，但不再走 runtime wrapper。
- 设备相关实时提醒 `sync_path` 统一为 `/api/mojing/devices...`。
- Verification: `go test ./internal/logic/mojing/device ./internal/router -count=1`。
- 另一个 App 用户绑定同一设备返回 `DEVICE_BOUND_CONFLICT`。

## Acceptance criteria

- [x] 实现必须符合 HotGo 后端规范 `00-HotGo后端设计总纲.md`、`01-代码结构与分层设计规范.md`、`02-App接口与实时通信设计规范.md`、`03-领域边界与数据权属设计规范.md`、`05-设备与硬件链路设计规范.md`、`07-错误码Trace与可观测性设计规范.md`、`06-数据库与迁移设计规范.md`，不得引入长期双轨绑定模型。
- [x] 设备注册和激活事实与运行态在线状态分离。
- [x] 登录 App 用户可以绑定设备，绑定归属来自当前用户上下文。
- [x] 设备已被其他 owner 绑定时返回明确冲突错误，不静默转移。
- [x] 一个用户可查询多台魔镜，并能设置唯一默认魔镜。
- [x] 解绑先移除后端绑定关系，并记录后续硬件 `user_unbind` 补偿所需事实。
- [x] 数据约束和索引支持按用户高频查询我的魔镜和默认魔镜。
- [x] 测试覆盖绑定、冲突、解绑、多设备列表、默认魔镜和用户隔离。

## Blocked by

- [02-app-identity-auth.md](./02-app-identity-auth.md)
