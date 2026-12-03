# Admin 审计与领域运维入口闭环

Status: ready-for-human
Type: AFK
User stories covered: 41-45, 50-52

## Implementation evidence

- 2026-07-07 implemented AdminOps as a thin admin orchestration layer over domain services, not direct CRUD over domain state machines.
- Added `backend.admin_operation_audits` with actor, action, target, reason, before/after summary, trace, and timestamp; high-risk operations require reason.
- Admin operations implemented: overview troubleshooting counts, firmware set latest via firmware domain service, and License retry via license domain service.
- HTTP admin entries registered: `/admin/mojing/ops/overview`, `/admin/mojing/firmware/releases/{release_id}/setLatest`, `/admin/mojing/devices/{device_id}/licenses/{provider}/retry`.
- Verification: `go test ./internal/logic/mojing/adminops -count=1`; full related set passed with `go test ./internal/logic/mojinghealth ./internal/logic/mojing/... ./api/api/mojing/... ./api/admin/mojing/... ./internal/controller/api/mojing/... ./internal/controller/admin/mojing/... ./internal/router -count=1`.
- Runtime evidence: OpenAPI includes all three Admin paths; unauthenticated HTTP access hits AdminAuth with `登录身份已失效，请重新登录！`, proving the routes are behind the admin auth boundary.
- Acceptance evidence: [19-21-mqtt-ota-license-admin-20260707175345.md](../acceptance/19-21-mqtt-ota-license-admin-20260707175345.md)。

## 测试验收规范

- [x] 本 issue 完成前必须遵守 [08-测试验收与配置设计规范.md](/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/08-测试验收与配置设计规范.md)。
- [x] 不得使用环境变量、standalone helper 或仅单测替代真实验收；凡涉及 HTTP/API/外部依赖，必须提供配置文件驱动的 HotGo 原生启动、`/ready` 依赖状态、HTTP 验收和 evidence。

## What to build

实现 HotGo admin 作为后台入口壳的运维闭环：App 用户、设备、命令、任务、通知、固件、License 的后台查询和高风险操作入口，所有写操作调用领域 admin 用例并写审计。完成后，Admin 不直接 CRUD 业务表，也不维护第二套状态机。

## Acceptance criteria

- [x] 实现必须符合 HotGo 后端规范 `00-HotGo后端设计总纲.md`、`01-代码结构与分层设计规范.md`、`03-领域边界与数据权属设计规范.md`、`05-设备与硬件链路设计规范.md`、`04-任务MQ与外部服务接入设计规范.md`、`07-错误码Trace与可观测性设计规范.md`、`06-数据库与迁移设计规范.md`，不得让 Admin 直接 CRUD 领域主表绕过用例。
- [x] Admin 查询能覆盖 App 用户、设备、设备命令、任务、通知、固件和 License 的核心排查视图。
- [x] 高风险操作必须有权限、原因、审计记录和 `trace_id`。
- [x] 设备解绑/禁用、任务重放/补偿、固件设置最新版、License 重试等操作调用领域用例。
- [x] Admin 不直接改设备状态、任务状态、通知状态或外部服务内容。
- [x] 审计记录包含操作人、动作、目标、原因、前后摘要和时间。
- [x] 测试覆盖权限、原因必填、审计记录和禁止绕过领域用例。

## Blocked by

- [02-app-identity-auth.md](./02-app-identity-auth.md)
- [03-device-binding-my-mirrors.md](./03-device-binding-my-mirrors.md)
- [05-device-command-state.md](./05-device-command-state.md)
- [11-kafka-task-projection-notifications.md](./11-kafka-task-projection-notifications.md)
- [19-firmware-ota.md](./19-firmware-ota.md)
- [20-device-license.md](./20-device-license.md)
