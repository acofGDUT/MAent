# 硬件对话前端可见闭环

Status: ready-for-human
Type: AFK
User stories covered: 20, 22-23, 34

## 测试验收规范

- [x] 本 issue 完成前必须遵守 [08-测试验收与配置设计规范.md](/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/08-测试验收与配置设计规范.md)。
- [x] 不得使用环境变量、standalone helper 或仅单测替代真实验收；凡涉及 HTTP/API/外部依赖，必须提供配置文件驱动的 HotGo 原生启动、`/ready` 依赖状态、HTTP 验收和 evidence。

## Implementation progress

2026-07-06 已新增 `/internal/hardware-dialogues` 内部投影入口，将设备 owner、硬件 session key、文字、图片媒体资产和 assistant 回复投影到 `backend.chat_sessions` / `backend.chat_messages`。2026-07-07 规范更新后，App 断线后通过 `/api/mojing/messages/sync` 按同一 `session_id` 补拉。

2026-07-07 规范更新：

- `/internal/hardware-dialogues` 已由 HotGo 原生 `router.RegisterMojingInternalRoutes` 转调 `service.MojingChat().ProjectHardwareDialogue`。
- 硬件对话上下文继续写 `backend.hardware_dialogue_session_links`，最终消息写 `backend.chat_sessions` / `backend.chat_messages`。
- App 可见补拉入口为 `/api/mojing/messages/sync`。
- Verification: `go test ./internal/logic/mojing/chat ./internal/router -count=1`。

Evidence:

- Unit/integration: `go test ./internal/logic/mojing/chat ./internal/router -count=1`
- Real acceptance: [08-12-config-driven-acceptance-20260706174818.md](../acceptance/08-12-config-driven-acceptance-20260706174818.md)

## What to build

实现硬件触发对话最终进入 App 会话消息和同步链路的闭环：硬件/Agent 对话上下文映射、拍照结果引用、最终可见文本/图片/助手回复落库，以及前端通过实时提醒或同步接口看到同一轮硬件对话。完成后，硬件对话不能只停留在 Agent runtime。

## Acceptance criteria

- [x] 实现必须符合 HotGo 后端规范 `00-HotGo后端设计总纲.md`、`01-代码结构与分层设计规范.md`、`03-领域边界与数据权属设计规范.md`、`05-设备与硬件链路设计规范.md`、`07-错误码Trace与可观测性设计规范.md`、`06-数据库与迁移设计规范.md`，不得让硬件对话只停留在 Agent runtime。
- [x] 硬件对话上下文能稳定映射到 HotGo 会话。
- [x] Agent 拍照成功所用 `photo_url` 与 App 可见媒体资产指向同一图片事实。
- [x] 硬件对话最终文本、图片和助手回复进入会话消息或可同步读模型。
- [x] 前端断线后可通过消息同步补拉完整硬件对话消息。
- [x] 设备命令回包层不直接绕过会话消息领域创建 App 消息。
- [x] 测试覆盖当前页面实时可见、断线补拉、图片引用和会话映射。

## Blocked by

- [07-agent-capture-photo-internal-flow.md](./07-agent-capture-photo-internal-flow.md)
- [08-chat-messages-app-sse.md](./08-chat-messages-app-sse.md)
