# 对话页文本 SSE 与历史持久化 smoke

Status: ready-for-human

Affected repositories:

- `hotgo`
- `mojing_frontend_v1`
- `mojing_agent`

## Parent

[魔镜小程序真实验收流程 PRD](../PRD.md)

## User stories covered

9-13, 21

## What to build

建立普通文本对话的真实链路 smoke：固定账号登录后创建或复用聊天会话，发送一条普通文本消息，HotGo 通过 SSE 返回 agent 流式响应，并在会话历史中持久化用户消息和 assistant 回复。该切片不覆盖图片、语音、拍照、硬件工具调用或报告生成。

## Acceptance criteria

- [x] smoke 使用固定测试账号完成鉴权后再进入聊天链路。
- [x] smoke 能创建或复用一个普通 App chat 会话。
- [x] smoke 发送一条普通文本消息，并能接收到 SSE 数据流和结束信号。
- [x] HotGo 能调用 agent 统一入口完成本次对话，不走旧 agent 多入口契约。
- [x] 会话历史接口在 SSE 完成后能读取到本次用户消息和 assistant 回复。
- [x] 小程序对话页使用同一聊天接口契约，能在真实操作中显示用户气泡和 AI 流式回复。
- [x] 验收证据包含前端可见现象、本地 HotGo 请求日志、agent ingress/stream 日志和历史接口结果。

## Blocked by

- [02-fixed-account-auth-smoke.md](02-fixed-account-auth-smoke.md)

## Implementation notes

已提供并验证普通文本聊天 smoke。脚本会重新登录固定测试账号，创建普通 App chat 会话，发送文本消息，读取 SSE 响应，并检查历史中已持久化用户消息与 assistant 回复。

## Evidence

- [01-03-acceptance-20260708-1455.md](../evidence/01-03-acceptance-20260708-1455.md)
