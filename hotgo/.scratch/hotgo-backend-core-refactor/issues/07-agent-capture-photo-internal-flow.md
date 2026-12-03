# Agent capture_photo 内部链路闭环

Status: ready-for-human
Type: AFK
User stories covered: 19-21, 48

## 测试验收规范

- [x] 本 issue 已按 [08-测试验收与配置设计规范.md](/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/08-测试验收与配置设计规范.md) 完成配置驱动真实验收。
- [x] 已通过 HotGo 原生命令 `go run main.go http` 启动，运行配置来自 `server/manifest/config/config.yaml`，`/ready` 返回 PostgreSQL 和 Redis 均为 `ok`。
- [x] 已通过 `./scripts/acceptance_01_07_real.sh`，证据文件：[01-07-config-driven-acceptance-20260706165856.md](../acceptance/01-07-config-driven-acceptance-20260706165856.md)。

## What to build

实现 Agent 通过 HotGo 内部设备命令入口触发 `capture_photo` 的完整闭环：Agent 内部调用、HotGo 创建设备命令、MQTT 下发、硬件回包、媒体资产收口、返回 `photo_ready.photo_url` 给 Agent。完成后，Agent 成功路径能直接拿到长期有效图片 URL，不需要再二次查询 asset。

## Implementation progress

2026-07-07 严格结构收敛后，Agent 拍照链路代码位于 `logic/mojing/device`、`logic/mojing/media`、`logic/mojing/chat`，旧 runtime 目录已删除；未修改 Agent 仓库或集群运行中的 Agent 代码。

2026-07-06 已追加真实后端入口和 PostgreSQL 持久化验收，验收服务通过 HotGo 原生命令 `go run main.go http` 启动：

- 真实后端入口：`POST /internal/agent/device-commands`
- 硬件回包模拟入口：`POST /internal/mqtt/command-responses`
- 命令表：`backend.device_commands`
- 媒体表：`backend.media_assets`
- 证据文件：[01-07-config-driven-acceptance-20260706165856.md](../acceptance/01-07-config-driven-acceptance-20260706165856.md)

已完成：

- `CapturePhotoService.RequestCapturePhoto`：模拟 Agent 内部调用，创建 `capture_photo` 结果型命令，复用旧 MQTT 下发合同。
- `CapturePhotoService.HandleHardwarePhotoResponse`：模拟硬件成功/失败回包，成功时把图片结果收敛为 HotGo 媒体资产稳定 URL，失败时返回稳定错误码。
- `CapturePhotoService.TimeoutCapturePhoto`：超时返回 `photo_timeout` 和 `PHOTO_RESULT_TIMEOUT`，避免 Agent 无限等待。
- 重复硬件回包返回 `ErrCaptureAlreadyResolved`，避免二次创建媒体资产。
- focused tests 已覆盖成功、失败、超时、重复回包和长期 URL 约束。
- 真实 HTTP 验收已覆盖 Agent 内部入口、MQTT 下发合同、硬件成功回包、媒体资产收口和 `photo_ready.photo_url`。
- 本轮没有修改 Agent 代码；Agent 和硬件均由验收脚本模拟。

真实验收数据：

- `agent_command_id`: `cmd_e10a4fa464a5_1783328341227_26b515b7`
- `photo_ready_url`: `http://127.0.0.1:18082/media/assets/d80f37f8-e21d-4dd2-a739-704bb7f2d21e`
- DB 状态：`backend.device_commands.status=ack_success`，`result_ready=true`，`result_asset_id is not null`

2026-07-07 规范更新：

- Agent 内部拍照入口 `/internal/agent/device-commands` 已由 HotGo 原生 `router.RegisterMojingInternalRoutes` 转调 `service.MojingDevice().AgentDeviceCommand`。
- 硬件 `capture_photo` 成功回包仍通过命令结果收敛为 `backend.media_assets`，返回长期稳定 `photo_ready.photo_url`。
- 本轮没有修改 Agent 仓库；入口合同保持内部调用语义。
- Verification: `go test ./internal/logic/mojing/device ./internal/logic/mojing/media ./internal/logic/mojing/chat ./internal/router -count=1`。

## Acceptance criteria

- [x] 实现必须符合 HotGo 后端规范 `00-HotGo后端设计总纲.md`、`01-代码结构与分层设计规范.md`、`03-领域边界与数据权属设计规范.md`、`05-设备与硬件链路设计规范.md`、`07-错误码Trace与可观测性设计规范.md`、`06-数据库与迁移设计规范.md`，不得给 Agent 返回短期预签名图片 URL。
- [x] 提供集群内私网可调用的 Agent 内部设备命令入口，不暴露给 App 或硬件。
- [x] `capture_photo` 创建结果型设备命令并关联 session/message/trace 上下文。（当前关联 Agent session_key/origin_session_key/trace_id；App 可见 message 归 08/09 后续链路）
- [x] 硬件成功回包后，图片被收敛为媒体资产或稳定对象引用。
- [x] 返回给 Agent 的 `photo_ready.photo_url` 必填且长期有效。
- [x] 失败和超时返回稳定错误码，不让 Agent 无限等待。
- [x] 测试覆盖成功、失败、超时、重复回包和长期 URL 约束。

## Blocked by

- [05-device-command-state.md](./05-device-command-state.md)
- [06-media-assets-stable-urls.md](./06-media-assets-stable-urls.md)
