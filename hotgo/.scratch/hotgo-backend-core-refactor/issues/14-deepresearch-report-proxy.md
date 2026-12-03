# DeepResearch 深度报告页面展示闭环

Status: ready-for-human
Type: AFK
Affected repos: hotgo, mojing_frontend_v1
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
- 前端只调用 HotGo App API，不直连 DeepResearch。
- HotGo 只保存任务投影、结果入口和 App 展示必要索引；深度报告正文、报告结构和图表数据归 DeepResearch 所有。
- HotGo 不直接读取 DeepResearch 数据库表，不暴露 DeepResearch 内部 URL 或内部 schema。
- 任务结果入口必须复用 issue 12 的 `/api/mojing/tasks/{task_id}/result` 契约。
- 后端不得返回 `progress_percent`、`progressPercent`、`progress` 这类百分比进度字段；进度页保留 UI 效果，但由前端按 `task_id + stage/status` 做本地假进度，终态 `completed` 显示 100%。
- 如 DeepResearch 缺少页面所需 API，必须在本 issue 记录服务侧 API 要求或 follow-up，不能用 mock 伪装完成。

## What to build

把深度报告相关页面从旧 `/report/*` 数据源迁到 HotGo `/api/mojing/deep-reports*` 和 issue 12 的任务结果入口。

HotGo 负责：

- 校验当前 App 用户身份和任务/报告归属。
- 将 `content_id + render_view_id + detail_url` 映射到 DeepResearch 的只读详情 API。
- 向前端输出当前页面已经在展示的字段，不输出 DeepResearch 内部对象。
- 将 DeepResearch 的错误、空结果、未授权、超时映射成 HotGo App API 的稳定错误码。

前端负责：

- 保持 `pages/deep-report*` 页面内容不变。
- 将 `api/deep-report.ts` 和 `services/deepreport.js` 的数据源切到 HotGo。
- 保留进度条/步骤条视觉体验，但不再依赖后端百分比进度字段。

## 页面字段映射表

| 前端入口 | 当前显示/使用字段 | HotGo App API 目标 | 外部服务权属 |
| --- | --- | --- | --- |
| `miniprogram/api/deep-report.ts` | `reportId`, `summary`, `content`, `readStatus`, `createTime`, `reportId/resultId`, `title`, `statusLabel`, `currentTitle`, `tipLines`, `steps`, `errorCode`, `errorMessage` | `/api/mojing/deep-reports`, `/api/mojing/deep-reports/{id}`, `/api/mojing/deep-reports/latest`, `/api/mojing/deep-reports/{id}/read`, `/api/mojing/tasks/{task_id}/result` | DeepResearch 报告详情、阅读状态、结果内容 |
| `miniprogram/services/deepreport.js` | `getLatestReport`, `getReport`, `getReportOverview`, `getReportList`, `getGrowthChart`, `regenerateReport`, `markRead` | 对应迁移到 `/api/mojing/deep-reports*`，`regenerate` 如触发长任务则返回 HotGo task/result 入口 | DeepResearch 报告、总览、成长图、重生成 |
| `pages/deep-report/index` | `reportDate`, `reportType`, `pageData.overview`, `pageData.decode`, `pageData.secret`, `pageData.track`, `reportId`, `readStatus` | 深度报告详情 DTO，字段名可适配但必须覆盖现有页面数据 | DeepResearch 报告渲染模型 |
| `pages/deep-report/index` 肌肤全貌 | `introText`, `radarDimensions[].name/statusType/status/coreMetric/imageDesc`, `signal.count/tags/footer/imageUrl/locationLabels`, `skinAttribute.stage/oilType/oilDesc/introText` | `overview` 展示对象 | DeepResearch |
| `pages/deep-report/index` 深层破译 | `decode.bannerText`, `decode.signals` | `decode` 展示对象 | DeepResearch |
| `pages/deep-report/index` 魔法秘典 | `secret.introText`, `secret.locationText`, `secret.morningSteps`, `secret.eveningSteps`, `secret.internalSteps`, `secret.focusTags` | `secret` 展示对象 | DeepResearch |
| `pages/deep-report/index` 成长追踪 | `track.talentTags`, `track.signalItems`, `points`, `dayNumber`, `isFirstReport`, `firstDeepReportTime` | `/deep-reports/{id}/growth-chart` 或详情内嵌图表对象 | DeepResearch |
| `pages/deep-report-history/index` | `reportId`, `summary`, `readStatus`, `createTime`, `overallScore`, `signalNames`, `skinImageUrl`，以及前端派生的日期/分组/颜色 | `/api/mojing/deep-reports` 列表 DTO | DeepResearch 内容，日期/颜色由前端派生 |
| `pages/generation-progress`、`pages/chat-detail` 深度报告进度入口 | `taskId`, `status`, `stageCode`, `stageName`, `title`, `statusLabel`, `currentTitle`, `tipLines`, `steps`, `reportId/resultId`, `errorCode`, `errorMessage` | `/api/mojing/tasks/{task_id}`, `/api/mojing/tasks/{task_id}/result` | HotGo 任务投影，DeepResearch 结果内容 |

## App API and task recovery

- `GET /api/mojing/deep-reports`
- `GET /api/mojing/deep-reports/latest`
- `GET /api/mojing/deep-reports/{report_id}`
- `POST /api/mojing/deep-reports/{report_id}/read`
- `GET /api/mojing/deep-reports/{report_id}/growth-chart`，如果 DeepResearch 详情已经稳定包含图表，也可以合并到详情 DTO。
- `POST /api/mojing/deep-reports/{report_id}/regenerate`，如触发长任务，返回 HotGo task id，并通过 issue 12 结果入口恢复。

任务恢复规则：

- 任务列表和任务详情只展示任务状态、阶段、标题、提示文案和错误信息。
- 任务完成后，前端通过 `/api/mojing/tasks/{task_id}/result` 拿到 `content_id + detail_url`，再进入 HotGo deep report detail API。
- `detail_url` 必须是 `/api/mojing/...` 相对路径。

## Acceptance criteria

- `pages/deep-report/index` 可从 HotGo API 打开同样的深度报告内容。
- `pages/deep-report-history/index` 可从 HotGo API 展示历史列表、分组、未读状态和跳转。
- 深度报告生成进度页面不再读取后端百分比进度字段，UI 仍有本地进度体验。
- HotGo 单测覆盖当前用户授权、跨用户拒绝、DeepResearch 空结果、DeepResearch 错误映射、任务结果入口映射。
- 前端 smoke 覆盖深度报告详情、历史列表、生成完成跳转。
- 证据必须包含真实 HotGo HTTP 调用和前端路由截图/日志，不接受仅 mock。

## 当前实现记录 (2026-07-07)

- 已新增 HotGo DeepResearch adapter：`internal/logic/mojing/externaldisplay`，测试覆盖详情 DTO 映射、列表单次读取、禁止后端进度百分比字段。
- 已新增 App API 初始入口：`GET /api/mojing/deep-reports`、`GET /api/mojing/deep-reports/{report_id}`。
- 已将 `mojing_frontend_v1` 的 `api/deep-report.ts`、`services/deepreport.js` 切到 `/mojing/deep-reports*`；生成进度改为读取 `/mojing/tasks*` 后由前端本地进度展示。
- 已安装前端依赖并验证 `npm run build` 可通过；`pages/chat-detail` 已去掉对 `progress/progressPercent/remainingSeconds` 的读取，改为按 `status + stage` 推导本地展示进度。
- 已验证：`go test ./internal/logic/mojing/externaldisplay ./internal/model/mojingconfig ./internal/router ./api/api/mojing/deepreport/... ./internal/controller/api/mojing/deepreport ./internal/service -run 'Test|DoesNotExist' -count=1`。
- 已验证：`npm ci`；`npm run build`。
- 已补齐 HotGo DeepReport 动作 API：`POST /api/mojing/deep-reports/{report_id}/read`、`GET /api/mojing/deep-reports/{report_id}/growth-chart`、`POST /api/mojing/deep-reports/{report_id}/regenerate`。
- `regenerate` 已改为调用统一 Agent `/agent/ingress`，不再设计 DeepResearch 专属聊天状态机；`DeepReportChatApi` 已迁到统一 HotGo Chat/Agent/SSE，并在 `pages/chat-detail` 初始化 `reportId` 上下文。
- Agent 已按 `docs/执行规范/AI执行规范/01-CI-CD部署执行规范.md` 走镜像和 Pod：镜像 `agent-v3.1.9-hotgo1418-20260707`，digest `sha256:9f7a0ec71dd1d627d766c11d34f600bade14ff2145d69da02a6bdc86319f721c`，Deployment `mojing-agent` rollout 成功，LB `http://118.145.231.184`。
- 已验证 Agent `/health` 200，`/agent/ingress` 真实 SSE 返回 `chunk + done` 且无 `error`。
- 已将 HotGo `manifest/config/config.yaml` 的 `mojing.agent.baseUrl` 切到 `http://118.145.231.184`，`externalServices.deepResearch.baseUrl` 切到 `http://101.96.230.219`。
- 真实外部服务 smoke：DeepResearch `/health` 200；`/api/deep-report/selected-content` 带完整 smoke 查询返回稳定 `REPORT_NOT_FOUND`，说明路由和契约存在但当前 smoke 用户无报告内容。
- 真实 HotGo 启动 smoke：`go run main.go http` 后 `/ready` 返回 `ready=true`、`db=ok`；授权后 `GET /api/mojing/deep-reports?limit=1` 返回 `code=0`。
- 已验证：`go test ./internal/logic/mojing/chat ./api/api/mojing/chat/... ./internal/controller/api/mojing/chat ./internal/service -run 'TestAgent|TestBuild|DoesNotExist' -count=1`。
- 已验证：`go test ./internal/logic/mojing/externaldisplay ./api/api/mojing/deepreport/... ./api/api/mojing/skindiary/... ./api/api/mojing/skinphoto/... ./api/api/mojing/skinanalysis/... ./api/api/mojing/skincarecabinet/... ./internal/controller/api/mojing/deepreport ./internal/controller/api/mojing/skindiary ./internal/controller/api/mojing/skinphoto ./internal/controller/api/mojing/skinanalysis ./internal/controller/api/mojing/skincarecabinet ./internal/model/mojingconfig ./internal/router ./internal/service -run 'Test|SkinDiary|SkinPhoto|SkinAnalysis|SkinVault|DeepReport|DoesNotExist' -count=1`。
- 已验证：`npm run build`。
- 需人工验收/补数据：当前 PostgreSQL 中 deep_report completed 样例属于历史 `test_*` tenant，不属于本次验证码登录生成的 App 用户 UUID；未伪造跨用户数据。若要做详情/read/growth/regenerate 的成功 HTTP smoke，需要提供一个当前 App 用户可访问的真实 completed report/task。

## Blocked by

- 人工提供当前 App 用户可访问的 completed DeepResearch report/task 后，可补详情、read、growth-chart、regenerate 的成功 smoke。必须复用 [12-task-app-api-external-result-entry.md](./12-task-app-api-external-result-entry.md) 已完成的任务结果入口契约，不重新设计 task/result。
