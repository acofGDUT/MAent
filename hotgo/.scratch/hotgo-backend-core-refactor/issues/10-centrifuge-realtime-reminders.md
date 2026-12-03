# Centrifuge 实时提醒闭环

Status: ready-for-human
Type: AFK
User stories covered: 27, 31-33, 51

## 测试验收规范

- [x] 本 issue 完成前必须遵守 [08-测试验收与配置设计规范.md](/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/08-测试验收与配置设计规范.md)。
- [x] 不得使用环境变量、standalone helper 或仅单测替代真实验收；凡涉及 HTTP/API/外部依赖，必须提供配置文件驱动的 HotGo 原生启动、`/ready` 依赖状态、HTTP 验收和 evidence。

## Implementation progress

2026-07-06 已完成：

- `/api/mojing/realtime/token`：App token 换取短期 JWT，返回当前用户私有频道。
- 非当前用户频道请求返回 `REALTIME_CHANNEL_DENIED`。
- Kafka 任务状态提醒从旧 `skin_analysis:{task_id}` / `skincare_cabinet:{task_id}` 改为 `user:{user_id}:tasks`。
- 任务提醒 payload 的 App 必需字段只有 `task_id`；`status/stage` 只做即时 UI 提示，`trace_id/occurred_at` 只做排障或旧消息判断，不放外部正文。

Earlier evidence:

- Unit/integration: `go test ./internal/logic/mojingmq ./internal/mojing/runtime -count=1`
- Real acceptance: [08-12-config-driven-acceptance-20260706174818.md](../acceptance/08-12-config-driven-acceptance-20260706174818.md)

Completion status:

- 已完成。通知、设备、命令和消息同步提醒生产来源已接入统一 payload；HotGo 本机真实配置已指向公网 Centrifuge API，并完成配置驱动验收。

## Implementation and real acceptance

2026-07-06 已完成 issue 10 剩余项：

- 新增 realtime envelope 构造器：`event_id/event_type/user_id/source_type/source_id/trace_id/occurred_at/data` 可作为内部传输外壳；App 任务提醒契约不依赖 `event_id` 或 `sync_path`。
- 新增 Centrifuge HTTP API publisher；`mojing.centrifuge.enabled=true` 时使用 `apiUrl/apiKey` 调 `/api publish`。
- Kafka 任务状态继续发布 `user:{user_id}:tasks`，terminal 状态额外发布 `user:{user_id}:notifications`。
- Runtime 生产来源已接入：
  - MQTT presence/state -> `device.online_changed` / `device.snapshot_changed`
  - App/Agent 命令创建、硬件 ack、timeout -> `device.command_changed`
  - App SSE 结束落库、硬件对话投影 -> `messages.changed`
- 本机 `server/manifest/config/config.yaml` 已配置到公网 Centrifuge API：`http://118.145.77.202/api`，API key 仅保存在本机配置，不写入 issue 或 evidence。

Evidence:

- Unit/integration: `go test ./internal/model/mojingconfig ./internal/model/mojingmq ./internal/logic/mojingpush ./internal/logic/mojingmq ./internal/mojing/runtime -count=1`
- Real acceptance: [10-centrifuge-realtime-reminders-20260706232435.md](../acceptance/10-centrifuge-realtime-reminders-20260706232435.md)

2026-07-07 规范更新：

- realtime token 已迁入 HotGo 原生分层：`api/api/mojing/realtime/v1` -> `controller/api/mojing/realtime` -> `service.MojingRealtime()` -> `logic/mojing/realtime`。
- App token 鉴权复用 Mojing App Bearer token 上下文，不再依赖 `server/internal/mojing/runtime/server.go` 作为正式入口。
- 设备、命令、消息和任务提醒里的 `sync_path` 已统一改为 `/api/mojing/...`。
- Verification: `go test ./internal/logic/mojing/realtime ./internal/controller/api/mojing/realtime ./api/api/mojing/realtime/... ./internal/logic/mojingpush ./internal/logic/mojingmq -count=1`。

## What to build

实现 Centrifuge 作为 WSS 实时提醒网关的闭环：App token 换取 Centrifuge token、用户私有频道授权、任务/通知/设备/命令/消息同步提醒事件发布。完成后，Centrifuge 只负责连接、频道、Presence 和投递，REST 同步接口仍是权威数据来源。

## Acceptance criteria

- [x] 实现必须符合 HotGo 后端规范 `00-HotGo后端设计总纲.md`、`01-代码结构与分层设计规范.md`、`02-App接口与实时通信设计规范.md`、`03-领域边界与数据权属设计规范.md`、`07-错误码Trace与可观测性设计规范.md`，不得让 Centrifuge 成为业务事实权威。
- [x] 当前 App 用户可以换取绑定身份、过期时间和频道权限的 Centrifuge token。
- [x] 前端不能订阅任意用户、任意设备或任意任务频道。
- [x] 任务、通知、设备、命令和消息同步提醒事件使用统一 envelope，但各事件的 App 契约字段按事件类型最小化。
- [x] 实时事件只放摘要或同步提示，不放大正文、图片正文或密钥；任务事件不要求 `sync_path` 作为 App 必需字段。
- [x] 断线重连后前端可以依赖 REST 同步拿到权威数据。
- [x] 测试覆盖 token 签发、频道授权、事件 payload 和非法频道拒绝。

## Blocked by

- [02-app-identity-auth.md](./02-app-identity-auth.md)
- [03-device-binding-my-mirrors.md](./03-device-binding-my-mirrors.md)
- [08-chat-messages-app-sse.md](./08-chat-messages-app-sse.md)
