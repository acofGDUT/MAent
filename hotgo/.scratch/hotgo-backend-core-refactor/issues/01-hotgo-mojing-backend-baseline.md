# HotGo Mojing 后端基线闭环

Status: ready-for-human
Type: AFK
User stories covered: 35, 50-55

## 测试验收规范

- [x] 本 issue 已按 [08-测试验收与配置设计规范.md](/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/08-测试验收与配置设计规范.md) 完成配置驱动真实验收。
- [x] 已通过 HotGo 原生命令 `go run main.go http` 启动，运行配置来自 `server/manifest/config/config.yaml`，`/ready` 返回 PostgreSQL 和 Redis 均为 `ok`。
- [x] 已通过 `./scripts/acceptance_01_07_real.sh`，证据文件：[01-07-config-driven-acceptance-20260706165856.md](../acceptance/01-07-config-driven-acceptance-20260706165856.md)。

## What to build

建立 Mojing 后端本体在 HotGo 中的最小可运行基线：统一 App API 响应壳、业务错误码、`trace_id` 传播、健康检查、ready/version、Mojing 领域模块入口和数据库 migration 执行约束。基线把 `/api/mojing` 作为微信小程序和移动 App 共享的目标契约入口，但不在本 issue 实现具体登录方式。完成后，后续纵向 issue 都能在同一套入口、错误、日志、测试和目录边界上继续开发。

## Implementation and real acceptance

2026-07-06 已在 HotGo repo 内把 Mojing runtime 接入原生 HotGo HTTP 启动链路：

- `server/main.go`
- `server/internal/cmd/http.go`
- `server/internal/router/mojing.go`
- `server/scripts/acceptance_01_07_real.sh`

2026-07-07 规范更新后，正式入口已迁入 HotGo 原生分层：

- App API 使用 HotGo 原生 `/api/mojing/...` controller/service/logic。
- 内部设备/MQTT/Agent/硬件对话入口由 `server/internal/router/mojing.go` 直接转调 `service.MojingDevice()`、`service.MojingMedia()`、`service.MojingChat()`，不再挂旧 App runtime wrapper。
- `/health`、`/ready`、`/version` 使用 `internal/logic/mojinghealth`。
- Verification: `go test ./internal/logic/mojing/auth ./internal/logic/mojing/device ./internal/logic/mojing/media ./internal/logic/mojing/chat ./internal/router ./internal/cmd -count=1`。

本次不是只跑内存单测，也不是使用独立 runtime helper 验收：已通过 `go run main.go http` 启动 HotGo 原生 HTTP 服务到 `http://127.0.0.1:18082`，连接真实 PostgreSQL `118.145.231.151/Mojing` 的 `backend` schema，并执行 01-07 真实 HTTP + DB 验收。

证据文件：[01-07-config-driven-acceptance-20260706165856.md](../acceptance/01-07-config-driven-acceptance-20260706165856.md)

验收摘要：

- `/health`、`/ready`、`/version` 均经 HotGo `g.Server()` 返回 Mojing 响应壳、`trace_id` 和依赖状态。
- `/api/mojing` 未绑定为单一微信路径，已被 02 的微信小程序、手机号、邮箱、账号密码登录复用。
- 外部业务 ID 如 `command_id`、`mqtt_device_key`、run id 均保留字符串语义；内部表主键继续使用 PostgreSQL UUID。

## Acceptance criteria

- [x] 实现必须符合 HotGo 后端规范 `00-HotGo后端设计总纲.md`、`01-代码结构与分层设计规范.md`、`02-App接口与实时通信设计规范.md`、`03-领域边界与数据权属设计规范.md`、`07-错误码Trace与可观测性设计规范.md`、`06-数据库与迁移设计规范.md`，交付说明中要明确已对齐这些规范。
- [x] HotGo 能启动并提供 Mojing 后端本体的 `/health`、`/ready`、`/version` 能力，ready 能表达核心依赖状态。
- [x] App API 有统一响应壳、错误响应和 `trace_id`，并能被后续业务接口复用。
- [x] App API 基线不得写死为单一客户端或单一微信登录路径；微信小程序、移动 App、`client_platform` 和多登录方式的具体鉴权实现由 `02-app-identity-auth.md` 承接。
- [x] Mojing 业务目录和分层符合 HotGo GoFrame 规范，不把业务逻辑塞进 controller 或通用 CRUD。
- [x] 外部业务 ID 使用字符串，不强制转 UUID。
- [x] 有最小测试覆盖响应壳、错误码、`trace_id` 和健康检查行为。

## Blocked by

None - can start immediately
