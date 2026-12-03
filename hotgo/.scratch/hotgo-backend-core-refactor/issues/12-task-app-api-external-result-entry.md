# 任务 App API 与外部结果入口闭环

Status: ready-for-human
Type: AFK
User stories covered: 28-30, 38-39

## 测试验收规范

- [x] 本 issue 完成前必须遵守 [08-测试验收与配置设计规范.md](/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/08-测试验收与配置设计规范.md)。
- [x] 不得使用环境变量、standalone helper 或仅单测替代真实验收；凡涉及 HTTP/API/外部依赖，必须提供配置文件驱动的 HotGo 原生启动、`/ready` 依赖状态、HTTP 验收和 evidence。

## Implementation progress

2026-07-06 已完成：

- `GET /api/mojing/tasks`：按当前 App 用户分页读取任务列表。
- `GET /api/mojing/tasks/{task_id}`：读取当前用户可见任务详情，跨用户返回 `TASK_NOT_FOUND`。
- `GET /api/mojing/tasks/{task_id}/result`：完成任务返回 HotGo 外部结果入口摘要；未完成任务返回 `TASK_NOT_COMPLETED`；失败任务返回 `TASK_FAILED`、稳定失败码、失败文案、`retryable` 和 `trace_id`。
- 结果入口返回 `content_id + render_view_id + detail_url + title/summary/trace_id`；`detail_url` 必须是 HotGo `/api/mojing` 下相对路径；不向前端暴露 `service_domain`，不暴露外部服务内网地址，不复制外部正文。
- `backend.backend_tasks` 原生启动 DDL 补齐 `retryable`。

Evidence:

- Unit/integration: `go test ./internal/mojing/runtime -run 'TestTask' -count=1`
- Real acceptance: [08-12-config-driven-acceptance-20260706174818.md](../acceptance/08-12-config-driven-acceptance-20260706174818.md)

2026-07-07 规范更新：

- 任务读取已迁入 HotGo 原生分层：`api/api/mojing/task/v1` -> `controller/api/mojing/task` -> `service.MojingTask()` -> `logic/mojing/task` -> `dao.BackendTasks`。
- Mojing PostgreSQL 连接注册为 GoFrame DB group `mojing`，从 `mojing.runtime.postgres` 读取，不再为任务 App API 新增独立 `database/sql` runtime handler。
- 任务结果 DTO 不包含 `service_domain`；HotGo 内部仍可用 `backend_tasks.service_domain + content_id` 选择后续外部结果代理。
- 旧库内已存的 `/app-api/...` detail_url 在返回前归一化为 `/api/mojing/...`。
- Verification: `go test ./internal/logic/mojing/task ./internal/logic/mojing/appauth ./internal/logic/mojinginfra/db ./internal/controller/api/mojing/task ./api/api/mojing/task/... -count=1`。

## What to build

实现 App 用户读取任务列表、任务详情和任务结果入口的闭环：只返回当前用户可见任务，HotGo 内部通过 `service_domain + content_id` 定位外部服务结果入口，但前端契约只暴露 HotGo `/api/mojing` 下的结果入口摘要。未完成和失败任务返回统一业务状态。完成后，前端不需要知道外部服务真实地址，也不会直接查外部服务表。

## Acceptance criteria

- [x] 实现必须符合 HotGo 后端规范 `00-HotGo后端设计总纲.md`、`01-代码结构与分层设计规范.md`、`02-App接口与实时通信设计规范.md`、`03-领域边界与数据权属设计规范.md`、`04-任务MQ与外部服务接入设计规范.md`、`07-错误码Trace与可观测性设计规范.md`、`06-数据库与迁移设计规范.md`，不得让前端直接暴露外部服务 API。
- [x] App 可以分页读取当前用户任务列表。
- [x] App 可以读取当前用户可见任务详情。
- [x] 任务结果入口先校验任务归属，再由 HotGo 内部根据 `service_domain + content_id` 进入外部结果代理，不把 `service_domain` 当作前端 DTO 字段。
- [x] 未完成任务返回等待状态或标准业务错误，不伪装成空结果成功。
- [x] 失败任务返回稳定错误码、可展示失败原因、是否可重试和 `trace_id`。
- [x] 测试覆盖任务列表、详情、结果入口、未完成、失败和越权访问。

## Blocked by

- [11-kafka-task-projection-notifications.md](./11-kafka-task-projection-notifications.md)
