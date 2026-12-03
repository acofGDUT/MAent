# 会话消息与 App SSE 闭环

Status: ready-for-human
Type: AFK
User stories covered: 24-26, 34-35

## 测试验收规范

- [x] 本 issue 完成前必须遵守 [08-测试验收与配置设计规范.md](/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/08-测试验收与配置设计规范.md)。
- [x] 不得使用环境变量、standalone helper 或仅单测替代真实验收；凡涉及 HTTP/API/外部依赖，必须提供配置文件驱动的 HotGo 原生启动、`/ready` 依赖状态、HTTP 验收和 evidence。

## What to build

实现 App 主聊天的第一条闭环：会话创建、用户消息落库、HTTP-SSE 流式代理、最终 assistant 消息落库、历史消息读取和消息同步。完成后，主对话继续使用 HTTP-SSE，Centrifuge 不承载 token 流，断线后能通过消息同步对齐服务端权威消息。

## Implementation progress

2026-07-07 严格结构收敛后，主聊天代码位于 `api/api/mojing/chat`、`controller/api/mojing/chat`、`service.MojingChat()`、`logic/mojing/chat`；未修改 Agent 代码，也未把主聊天改成 Centrifuge。

已完成：

- `Service.CreateSession`：创建用户归属会话。
- `Service.SendMessage`：发送开始时先保存用户消息事实，再模拟 SSE token 流，成功结束后保存最终 assistant 消息。
- SSE 流失败时返回标准 `error` 事件和 `CHAT_STREAM_FAILED`，不让客户端无限挂起，也不保存半截 assistant 最终消息。
- `Service.ListMessages` 和 `Service.SyncMessages`：按当前用户会话归属读取，按服务端 `message_seq` 做权威顺序和增量同步。
- focused tests 已覆盖 SSE 成功、SSE 错误、消息落库、历史读取、同步顺序和跨用户隔离。

2026-07-06 implementation update:

- 2026-07-07 已迁为真实 `/api/mojing/chat/sessions`、`/api/mojing/chat/sessions/{session_id}/send`、`/api/mojing/messages/sync` HTTP/SSE 路由。
- 2026-07-06 已接 App token 鉴权和 `backend.chat_sessions` / `backend.chat_messages` 持久化。
- 2026-07-06 已实现图片/语音消息的媒体资产引用解析。

2026-07-07 规范更新：

- 会话创建、消息发送 SSE、历史消息读取、消息同步已迁入 HotGo 原生 `controller/api/mojing/chat` 和 `logic/mojing/chat`。
- SSE 响应设置 `text/event-stream`，不进入普通 JSON 包装；可补偿事实仍落 `backend.chat_messages`。
- 消息同步提醒 `sync_path` 统一为 `/api/mojing/messages/sync`。
- Verification: `go test ./internal/logic/mojing/chat ./internal/controller/api/mojing/chat ./api/api/mojing/chat/... -count=1`。

Evidence:

- Unit/integration: `go test ./internal/logic/mojing/chat ./internal/controller/api/mojing/chat ./api/api/mojing/chat/... -count=1`
- Real acceptance: [08-12-config-driven-acceptance-20260706174818.md](../acceptance/08-12-config-driven-acceptance-20260706174818.md)

## Acceptance criteria

- [x] 实现必须符合 HotGo 后端规范 `00-HotGo后端设计总纲.md`、`01-代码结构与分层设计规范.md`、`02-App接口与实时通信设计规范.md`、`03-领域边界与数据权属设计规范.md`、`07-错误码Trace与可观测性设计规范.md`、`06-数据库与迁移设计规范.md`，不得把主聊天 token 流改成 Centrifuge。
- [x] 登录用户可以创建和查询自己的会话。
- [x] 发送消息前或发送开始时有可恢复的用户消息事实。
- [x] SSE 能流式返回内容，并在结束后保存最终 assistant 消息。
- [x] 消息顺序由服务端 `message_seq` 或等价游标决定。
- [x] 历史消息和同步接口只返回当前用户可见会话消息。
- [x] 图片和语音消息通过媒体资产引用，不私自持有对象存储 URL。
- [x] 测试覆盖 SSE 成功、SSE 错误、消息落库、历史读取和同步顺序。

## Blocked by

- [02-app-identity-auth.md](./02-app-identity-auth.md)
- [06-media-assets-stable-urls.md](./06-media-assets-stable-urls.md)
