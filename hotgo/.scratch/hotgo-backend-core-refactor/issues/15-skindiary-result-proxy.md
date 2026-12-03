# SkinDiary 肌肤日记页面展示闭环

Status: ready-for-human
Type: AFK
Affected repos: hotgo, mojing_frontend_v1, SkinDiary
User stories covered: 36-39

## 测试验收规范

本 issue 的验收必须遵守 `docs/执行规范/HotGo后端规范`，尤其是：

- `00-HotGo后端设计总纲.md`
- `02-App接口与实时通信设计规范.md`
- `03-领域边界与数据权属设计规范.md`
- `04-任务MQ与外部服务接入设计规范.md`
- `08-测试验收与配置设计规范.md`
- `09-外部服务数据前端展示设计规范.md`

验收要求：

- 必须同时给出 HotGo 后端 HTTP 证据和 `mojing_frontend_v1` 前端页面/路由 smoke 证据。
- 页面内容、视觉结构、信息层级不重做；只替换数据来源和数据语义。
- 前端只调用 HotGo App API，不直连 SkinDiary。
- HotGo 只保存任务投影、结果入口和 App 展示必要索引；肌肤日记正文、历史记录和日记结构归 SkinDiary 所有。
- HotGo 不直接读取 SkinDiary 数据库表，不暴露 SkinDiary 内部 URL 或内部 schema。
- 任务结果入口必须复用 issue 12 的 `/api/mojing/tasks/{task_id}/result` 契约。
- 后端不得返回 `progress_percent`、`progressPercent`、`progress` 这类百分比进度字段；进度页保留 UI 效果，但由前端按 `task_id + stage/status` 做本地假进度，终态 `completed` 显示 100%。
- 如 SkinDiary 缺少页面所需 API，必须在本 issue 记录服务侧 API 要求或 follow-up，不能用 mock 伪装完成。

## What to build

把肌肤日记、历史日记和日记聊天上下文从旧 `/skin-diary/*` 数据源迁到 HotGo `/api/mojing/skin-diaries*` 和 issue 12 的任务结果入口。

HotGo 负责：

- 校验当前 App 用户身份和日记/任务归属。
- 将 `content_id + render_view_id + detail_url` 映射到 SkinDiary 的只读详情或历史 API。
- 向前端输出当前页面已经在展示的字段，不输出 SkinDiary 内部对象。
- 将 SkinDiary 的错误、空结果、未授权、超时映射成 HotGo App API 的稳定错误码。

前端负责：

- 保持 `pages/skin-diary*` 和 `pages/report-history` 页面内容不变。
- 将 `api/skin-diary.ts` 的数据源切到 HotGo。
- 保留进度条/步骤条视觉体验，但不再依赖后端百分比进度字段。

## 页面字段映射表

| 前端入口 | 当前显示/使用字段 | HotGo App API 目标 | 外部服务权属 |
| --- | --- | --- | --- |
| `miniprogram/api/skin-diary.ts` latest/detail | `id`, `state`, `stateLabel`, `summary`, `isYesterday`, `analyzedAt`, `chips`, `morningSteps`, `eveningSteps` | `/api/mojing/skin-diaries/latest`, `/api/mojing/skin-diaries/{id}` | SkinDiary 日记正文和结构 |
| `StepVO` | `order`, `title`, `usage`, `effect`, `focus_area` | 日记详情 DTO 的 `morningSteps`、`eveningSteps` | SkinDiary |
| `ChipVO` | `label`, `isNew`, `severity`, `image_urls`, `analysis`, `suggestion`, `care_suggestions` | 日记详情 DTO 的 `chips` | SkinDiary |
| `pages/skin-diary/index` | `stateLabel`, `summary`, `truncatedSummary`, `isYesterday/analyzedAt`, `displayChips`, 芯片图片预览，早晚步骤 | `/api/mojing/skin-diaries/latest` | SkinDiary 内容，截断/区域标签由前端派生 |
| `pages/report-history/index` | 日历 markers、选中日期、`historyRecordId`, `diaryDate`, `generatedTimeLabel`, `stateLabel`, `summary`, `chips`, 首张芯片图 | `/api/mojing/skin-diaries/history` | SkinDiary 历史列表 |
| `pages/skin-diary-history-detail/index` | `stateLabel`, `summary`, `chips`, `morningSteps`, `eveningSteps`, `generatedAt/generatedTimeLabel` | `/api/mojing/skin-diaries/{id}` | SkinDiary 历史详情 |
| `pages/skin-diary/chat/index` | 聊天来源 `chip/step/wonder`，`recentMessages[].role/content`，`allConcerns`, `singleConcern`, `morningSteps`, `eveningSteps` | 聊天消息仍走 HotGo Chat/Agent 边界；日记上下文由 `/api/mojing/skin-diaries/latest` 提供 | SkinDiary 提供日记上下文，Chat/Agent 拥有会话 |
| `pages/generation-progress`、`pages/chat-detail` 肌肤日记进度入口 | `taskId`, `status`, `stageCode`, `stageName`, `title`, `statusLabel`, `currentTitle`, `tipLines`, `steps`, `resultId`, `errorCode`, `errorMessage` | `/api/mojing/tasks/{task_id}`, `/api/mojing/tasks/{task_id}/result` | HotGo 任务投影，SkinDiary 结果内容 |

## App API and task recovery

- `GET /api/mojing/skin-diaries/latest`
- `GET /api/mojing/skin-diaries/{diary_id}`
- `GET /api/mojing/skin-diaries/history`
- 日记聊天不新增 SkinDiary 代理状态机；聊天消息继续走 HotGo Chat/Agent，SkinDiary API 只提供页面需要的日记上下文。

任务恢复规则：

- 任务列表和任务详情只展示任务状态、阶段、标题、提示文案和错误信息。
- 任务完成后，前端通过 `/api/mojing/tasks/{task_id}/result` 拿到 `content_id + detail_url`，再进入 HotGo skin diary detail API。
- `detail_url` 必须是 `/api/mojing/...` 相对路径。

## Acceptance criteria

- `pages/skin-diary/index` 可从 HotGo API 展示当前日记、芯片、图片和早晚护理步骤。
- `pages/report-history/index` 可从 HotGo API 展示历史日历、历史卡片和详情跳转。
- `pages/skin-diary-history-detail/index` 可从 HotGo API 展示历史日记完整内容。
- `pages/skin-diary/chat/index` 能使用 HotGo 提供的最新日记上下文发起已有聊天流程。
- 肌肤日记生成进度页面不再读取后端百分比进度字段，UI 仍有本地进度体验。
- HotGo 单测覆盖当前用户授权、跨用户拒绝、SkinDiary 空结果、SkinDiary 错误映射、任务结果入口映射。
- 前端 smoke 覆盖肌肤日记首页、历史列表、历史详情、聊天入口、生成完成跳转。
- 证据必须包含真实 HotGo HTTP 调用和前端路由截图/日志，不接受仅 mock。

## 当前实现记录 (2026-07-07)

- 已新增 SkinDiary by-request adapter，调用 SkinDiary 真实查询入口 `/service-contents/by-request`，把 `service_contents.content_json` 映射成页面 DTO：`state/stateLabel/summary/chips/morningSteps/eveningSteps`。
- 已新增初始 App API：`GET /api/mojing/skin-diaries/by-request`。
- 已新增 HotGo 页面读入口：`GET /api/mojing/skin-diaries/latest`、`GET /api/mojing/skin-diaries/history`。
- `latest` 从 HotGo `backend.backend_tasks` 的当前用户最新 `skin_diary/completed` 任务恢复，再单条调用 SkinDiary `/service-contents/by-request`；不直连 SkinDiary 表。
- `history` 暂按 HotGo 任务投影返回轻量列表，避免在 SkinDiary 缺少列表 API 时做历史页 N+1 详情调用。
- 已将前端肌肤日记 `getLatest/listHistory/getProgress` 切到 `/mojing/skin-diaries*` 和 `/mojing/tasks`，并清理 `progressPercent/estimatedSeconds/remainingSeconds` 旧字段；历史 ID 已兼容字符串 `content_id`。
- 已验证：`go test ./internal/logic/mojing/externaldisplay -run TestSkinDiaryByRequestBuildsPageDTOFromServiceContents -count=1`。
- 已验证：`go test ./internal/logic/mojing/externaldisplay ./api/api/mojing/skindiary/... ./internal/controller/api/mojing/skindiary ./internal/service -run 'SkinDiary|Test|DoesNotExist' -count=1`。
- 已验证：`npm run build`。
- 已将 `pages/skin-diary/chat` 的真实聊天发送迁到统一 HotGo Chat/Agent/SSE；SkinDiary 只作为页面上下文来源，不再新增 SkinDiary 专属聊天状态机。
- 已将 HotGo `externalServices.skinDiary.baseUrl` 切到 `http://118.145.231.100`。
- 真实外部服务 smoke：SkinDiary `/service-contents/by-request?task_id=smoke&user_id=smoke&session_id=smoke&message_id=smoke` 返回 `ok=true matched=false count=0`，说明服务和 by-request 契约可达，当前 smoke 数据为空。
- 真实 HotGo 启动 smoke：授权后 `GET /api/mojing/skin-diaries/latest` 返回 `code=0`，`GET /api/mojing/skin-diaries/history?pageNo=1&pageSize=1` 返回 `code=0`；`GET /api/mojing/skin-diaries/by-request?...` 在无真实内容时返回稳定 `SKIN_DIARY_CONTENT_NOT_FOUND`。
- 已验证：`go test ./internal/logic/mojing/externaldisplay ./api/api/mojing/deepreport/... ./api/api/mojing/skindiary/... ./api/api/mojing/skinphoto/... ./api/api/mojing/skinanalysis/... ./api/api/mojing/skincarecabinet/... ./internal/controller/api/mojing/deepreport ./internal/controller/api/mojing/skindiary ./internal/controller/api/mojing/skinphoto ./internal/controller/api/mojing/skinanalysis ./internal/controller/api/mojing/skincarecabinet ./internal/model/mojingconfig ./internal/router ./internal/service -run 'Test|SkinDiary|SkinPhoto|SkinAnalysis|SkinVault|DeepReport|DoesNotExist' -count=1`。
- 已验证：`npm run build`。
- 2026-07-08 已补齐 SkinDiary 服务侧正式读取 API：`GET /service-contents?user_id=&limit=&offset=` 和 `GET /service-contents/{content_id}?user_id=`。
- 2026-07-08 已将 HotGo `latest/history/detail` 改为调用 SkinDiary service contents，不再用 HotGo `backend_tasks` 拼历史列表，也不直查 SkinDiary 表。
- 2026-07-08 已新增 HotGo 详情 API：`GET /api/mojing/skin-diaries/{diary_id}`。
- 2026-07-08 已将前端 `pages/skin-diary-history-detail` 在缺少内存态时改为调用 `SkinDiaryApi.getDetail(id)`，历史详情刷新/直达可恢复。
- 2026-07-08 已部署 SkinDiary VKE 镜像 `agentv1n8nworkflow-cn-guangzhou.cr.volces.com/mojing2.0/skindiary:skindiary-v1.0.1-hotgo15-20260707`，digest `sha256:d4f729e050e352106d3d1e15c1817475e77b916ec0f535b97b1a9db9e29bc5c3`；Deployment `skindiary` 为 `1/1 Running`。
- 2026-07-08 真实外部服务 smoke：`GET http://118.145.231.100/healthz` 返回 200；`GET /service-contents?user_id=smoke&limit=1&offset=0` 返回 `ok=true matched=false count=0 total=0`；缺失详情返回 404。
- 2026-07-08 真实 HotGo 启动 smoke：授权后 `GET /api/mojing/skin-diaries/history?pageNo=1&pageSize=1` 返回 `code=0 list=[] total=0`；`GET /api/mojing/skin-diaries/latest` 返回 `code=0 data={}`；`GET /api/mojing/skin-diaries/missing-diary-smoke` 返回稳定 `SKIN_DIARY_CONTENT_NOT_FOUND`。
- 2026-07-08 已验证：SkinDiary `.venv/bin/python -m unittest tests.test_service_contents_api tests.test_repository`。
- 2026-07-08 已验证：HotGo `go test ./internal/logic/mojing/externaldisplay ./api/api/mojing/skindiary/... ./internal/controller/api/mojing/skindiary ./internal/service -run 'SkinDiary|TestSkinDiary|DoesNotExist' -count=1`。
- 2026-07-08 已验证：前端 `npm run build`。

## Review notes

- 当前 smoke 用户没有真实 SkinDiary 内容，因此真实启动验收覆盖了空列表、空最新和缺失详情的稳定契约；有真实用户内容后，需要再做一次有数据页面截图验收。
