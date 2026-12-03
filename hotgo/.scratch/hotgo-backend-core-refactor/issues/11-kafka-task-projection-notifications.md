# Kafka 任务投影与通知闭环

Status: ready-for-human
Type: AFK
User stories covered: 27-32, 38-40

## 测试验收规范

- [x] 本 issue 完成前必须遵守 [08-测试验收与配置设计规范.md](/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/08-测试验收与配置设计规范.md)。
- [x] 不得使用环境变量、standalone helper 或仅单测替代真实验收；凡涉及 HTTP/API/外部依赖，必须提供配置文件驱动的 HotGo 原生启动、`/ready` 依赖状态、HTTP 验收和 evidence。

## Implementation progress

2026-07-06 已完成：

- MQ payload parser 支持 `requested`、`accepted`、`progress`、`completed`、`failed`、`cancelled`。
- Kafka 默认事件集合包含 `requested`；payload 缺 `status` 时可从 `event_type` 后缀补齐并继续做 mismatch 校验。
- `PostgresStateRecorder` 继续使用 `mq_consumed_messages` 幂等 claim，任务投影写 `backend.backend_tasks`，终态保护和 progress sequence 保护保留。
- 新增 `requested` 倒退保护，避免 requested 覆盖 progress/terminal 前的更高状态。
- failed 投影写入 `failure_code`、`failure_message` 和 `retryable`。
- completed 投影保留 `service_domain`、`content_id`、`render_view_id`、`detail_url` 和摘要。
- 任务提醒投递到 `user:{user_id}:tasks`，App 必需字段只有 `task_id`；`status/stage` 只做即时 UI 提示，最终状态通过 `GET /api/mojing/tasks/{task_id}` 校准。

Evidence:

- Unit/integration: `go test ./internal/model/mojingmq ./internal/logic/mojingmq -count=1`
- Real DB/App evidence for projected task read model: [08-12-config-driven-acceptance-20260706174818.md](../acceptance/08-12-config-driven-acceptance-20260706174818.md)

2026-07-07 规范更新：

- Kafka/MQ 投影仍保留 `service_domain` 作为 HotGo 内部任务域和外部服务定位键。
- 推给 App 的任务/通知提醒 `sync_path` 已改为 `/api/mojing/tasks/{task_id}` 和 `/api/mojing/notifications/sync`。
- 最终任务状态以 HotGo 原生 `GET /api/mojing/tasks/{task_id}` 读取 `backend.backend_tasks` 为准。
- Verification: `go test ./internal/logic/mojingmq ./internal/logic/mojingpush ./internal/logic/mojing/task -count=1`。

## What to build

实现 HotGo 消费外部服务 Kafka 状态事件并投影到用户可见任务和通知的闭环：幂等消费、任务状态推进、终态保护、结果元数据保存、通知去重和实时提醒请求。完成后，App 能看到任务进度、完成、失败和通知，Kafka 重试不会制造重复事实。

## Acceptance criteria

- [x] 实现必须符合 HotGo 后端规范 `00-HotGo后端设计总纲.md`、`01-代码结构与分层设计规范.md`、`03-领域边界与数据权属设计规范.md`、`02-App接口与实时通信设计规范.md`、`04-任务MQ与外部服务接入设计规范.md`、`07-错误码Trace与可观测性设计规范.md`、`06-数据库与迁移设计规范.md`，不得把外部服务正文复制进 `backend_tasks`。
- [x] 支持 `requested`、`accepted`、`progress`、`completed`、`failed`、`cancelled` 任务状态投影。
- [x] `task_id` 是任务关联键和幂等锚点，`trace_id` 只用于排查。
- [x] 消费幂等记录能阻止重复事件重复创建任务、通知或推送。
- [x] 终态任务不会被倒退状态覆盖。
- [x] completed 事件能保存 `service_domain`、`content_id`、`render_view_id`、`detail_url` 和摘要。
- [x] failed 事件能保存稳定错误码、错误文案和是否可重试。
- [x] 测试覆盖重复事件、乱序/倒退事件、完成通知去重和失败投影。

## Blocked by

- [01-hotgo-mojing-backend-baseline.md](./01-hotgo-mojing-backend-baseline.md)
- [02-app-identity-auth.md](./02-app-identity-auth.md)
