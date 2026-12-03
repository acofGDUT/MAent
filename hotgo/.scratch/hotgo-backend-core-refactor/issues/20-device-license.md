# 设备 License 闭环

Status: ready-for-human
Type: AFK
User stories covered: 42

## Implementation evidence

- 2026-07-07 implemented Mojing device License as device-domain data in `backend.device_licenses`; it does not reuse HotGo system service license tables.
- License records bind to Mojing devices and record provider, product number, provider device hash, credential object/media reference, status, error fields, retry count, and `trace_id`.
- Public service covers bind, activate, fail, retry, and status query; App HTTP status entry registered at `/api/mojing/devices/{device_id}/license`.
- Verification: `go test ./internal/logic/mojing/license -count=1`; full related set passed with `go test ./internal/logic/mojinghealth ./internal/logic/mojing/... ./api/api/mojing/... ./api/admin/mojing/... ./internal/controller/api/mojing/... ./internal/controller/admin/mojing/... ./internal/router -count=1`.
- Runtime evidence: OpenAPI includes `/api/mojing/devices/{device_id}/license`; unauthenticated HTTP access hits the Mojing auth path with `AUTH_TOKEN_REQUIRED`, proving the route is registered behind the App auth boundary.
- Acceptance evidence: [19-21-mqtt-ota-license-admin-20260707175345.md](../acceptance/19-21-mqtt-ota-license-admin-20260707175345.md)。

## 测试验收规范

- [x] 本 issue 完成前必须遵守 [08-测试验收与配置设计规范.md](/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/08-测试验收与配置设计规范.md)。
- [x] 不得使用环境变量、standalone helper 或仅单测替代真实验收；凡涉及 HTTP/API/外部依赖，必须提供配置文件驱动的 HotGo 原生启动、`/ready` 依赖状态、HTTP 验收和 evidence。

## What to build

实现 Mojing 设备 License 的纵向闭环：设备 License 记录、外部 provider 绑定/激活、凭证归档、状态查询、失败重试和审计。完成后，Mojing 设备 License 是设备领域能力，不复用 HotGo 系统服务 License 表。

## Acceptance criteria

- [x] 实现必须符合 HotGo 后端规范 `00-HotGo后端设计总纲.md`、`01-代码结构与分层设计规范.md`、`03-领域边界与数据权属设计规范.md`、`05-设备与硬件链路设计规范.md`、`07-错误码Trace与可观测性设计规范.md`、`06-数据库与迁移设计规范.md`，不得复用 HotGo 系统服务 License 表表达 Mojing 设备 License。
- [x] 设备 License 记录绑定到 Mojing 设备，不绑定 HotGo admin 用户。
- [x] License provider 产品号、设备号、状态、凭证引用、错误码和 `trace_id` 可记录。
- [x] License 凭证文件通过媒体资产或受控文件能力管理。
- [x] 绑定、激活、失败和重试状态可查询。
- [x] 明确不复用 HotGo 系统服务 License 表表达 Mojing 设备 License。
- [x] 测试覆盖绑定、激活、失败、重试、凭证引用和表边界。

## Blocked by

- [03-device-binding-my-mirrors.md](./03-device-binding-my-mirrors.md)
- [06-media-assets-stable-urls.md](./06-media-assets-stable-urls.md)
