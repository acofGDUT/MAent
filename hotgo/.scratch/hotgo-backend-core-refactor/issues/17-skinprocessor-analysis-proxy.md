# SkinProcessor 皮肤分析 Agent/深度报告数据闭环

Status: ready-for-human
Type: AFK
Affected repos: hotgo, mojing_agent, DeepResearch, SkinProcessor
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

- 必须给出 SkinProcessor 外部服务 API、Agent/DeepResearch 调用链路、HotGo 任务投影或结果入口的证据。
- 前端不单独展示 SkinProcessor 页面，也不直连 SkinProcessor。
- 前端页面验收只通过深度报告、肌肤日记、护肤柜这些产品页面间接覆盖 SkinProcessor 数据是否被正确使用。
- HotGo 只保存任务投影、结果入口和 App 展示必要索引；皮肤分析正文、知识匹配、归一化报告归 SkinProcessor 所有。
- HotGo 不直接读取 SkinProcessor 数据库表，不暴露 SkinProcessor 内部 URL 或内部 schema。
- 任务结果入口必须复用 issue 12 的 `/api/mojing/tasks/{task_id}/result` 契约。
- 后端不得返回 `progress_percent`、`progressPercent`、`progress` 这类百分比进度字段；进度页保留 UI 效果，但由前端按 `task_id + stage/status` 做本地假进度，终态 `completed` 显示 100%。
- 如 SkinProcessor 缺少 Agent/DeepResearch 所需 API，必须在本 issue 记录服务侧 API 要求或 follow-up，不能用 mock 伪装完成。

## What to build

把 SkinProcessor 作为 Agent 和 DeepResearch 的皮肤图片分析/知识库数据源接入，保证深度报告生成能拿到 SkinProcessor 的 `skin_analysis_result`、知识匹配和归一化报告。前端不新增 SkinProcessor 独立页面。

HotGo 负责：

- 校验当前 App 用户身份、会话归属、任务归属和分析结果归属。
- 在任务投影和结果入口里记录 SkinProcessor 结果定位信息，供下游 DeepResearch/SkinDiary 使用。
- 不把 SkinProcessor 内部对象当作前端页面 DTO 暴露。
- 将 SkinProcessor 的错误、空结果、未授权、超时映射成 HotGo App API 的稳定错误码。

Agent/DeepResearch 负责：

- Agent 发起或消费 SkinProcessor 图片分析任务，并把可供深度报告使用的分析结果定位信息传递给下游。
- DeepResearch 使用 SkinProcessor 已完成结果生成深度报告，不再依赖前端直接读取 SkinProcessor。
- 前端只验收深度报告、肌肤日记、护肤柜最终页面，不验收 SkinProcessor 独立页面。

## 页面字段映射表

| 使用方 | 当前显示/使用字段 | HotGo/服务目标 | 外部服务权属 |
| --- | --- | --- | --- |
| Agent 图片分析 | 图片 URL、会话、用户、任务上下文 | Agent 通过 MQ/任务链路触发 SkinProcessor | SkinProcessor 分析内容 |
| DeepResearch 深度报告 | `analysis_id`/`content_id`、SkinProcessor service contents、归一化报告、知识匹配 | DeepResearch 使用 SkinProcessor 结果生成深度报告页面内容 | SkinProcessor 提供分析依据，DeepResearch 拥有深度报告正文 |
| HotGo 任务投影 | `task_id`, `status`, `stage`, `failure_code`, `trace_id`, `result_id` | `/api/mojing/tasks/{task_id}`, `/api/mojing/tasks/{task_id}/result` | HotGo 任务投影，SkinProcessor 结果定位 |
| 前端页面 | 深度报告、肌肤日记、护肤柜页面最终内容 | 不调用 SkinProcessor；只调用 HotGo 页面 API | DeepResearch/SkinDiary/SkinVault 分别拥有页面内容 |
| SkinProcessor service contents | `skin_analysis_result`, `skin_analysis_image_analysis`, `skin_analysis_knowledge_matches`, `skin_analysis_normalized_report` | HotGo adapter 内部读取服务 API 后投影成内部结果 DTO | SkinProcessor |

## App API and task recovery

内部/诊断 API：

- `GET /api/mojing/skin-analyses/{analysis_id}`
- `GET /api/mojing/skin-analyses/by-task/{task_id}`，用于任务恢复、联调或下游服务定位分析结果，不作为前端独立页面入口。
- 任务完成后优先通过 `/api/mojing/tasks/{task_id}/result` 拿 SkinProcessor 结果定位信息，再由 Agent/DeepResearch 使用。

SkinProcessor 旧服务侧入口包括：

- `POST /skin-analysis/tasks`
- `GET /skin-analysis/tasks/{message_id}`
- `GET /skin-analysis/service-contents?task_id&user_id&session_id&message_id`

2026-07-08 已补齐 service contents 正式读取入口；HotGo 不允许改成直接查 SkinProcessor 表来绕过。

任务恢复规则：

- 任务列表和任务详情只展示任务状态、阶段、标题、提示文案和错误信息。
- `detail_url` 必须是 `/api/mojing/...` 相对路径。
- SkinProcessor 正文和知识匹配内容不复制进 HotGo；前端通过 DeepResearch/SkinDiary/SkinVault 页面看到下游产物。

## Acceptance criteria

- Agent 能把图片分析任务交给 SkinProcessor，SkinProcessor 能产出/读取 `skin_analysis_result`。
- DeepResearch 能使用 SkinProcessor 结果生成深度报告页面内容。
- 已完成的皮肤分析任务可通过 issue 12 任务结果入口恢复到结果定位信息。
- 前端不新增或接入 SkinProcessor 独立页面；页面验收落在深度报告、肌肤日记、护肤柜。
- HotGo 单测覆盖当前用户授权、跨用户拒绝、会话归属、SkinProcessor 空结果、SkinProcessor 错误映射、任务结果入口映射。
- 证据必须包含真实 SkinProcessor API、Agent/DeepResearch 链路或 HotGo 任务投影调用，不接受仅 mock。

## 当前实现记录 (2026-07-07)

- 已新增 SkinProcessor by-request adapter，调用 `/skin-analysis/service-contents`，把 `skin_analysis_result` 映射成聊天分析卡片 DTO：`analysisId/imageUrl/content/cardIntro/results/advice`。
- 已新增初始 App API：`GET /api/mojing/skin-analyses/by-request`。
- 已将 HotGo `externalServices.skinProcessor.baseUrl` 切到 `http://118.145.231.23`。
- 真实外部服务 smoke：SkinProcessor `/health` 200；`/skin-analysis/service-contents?task_id=smoke&user_id=smoke&session_id=smoke&message_id=smoke` 在无内容时返回稳定 `service contents not found`。
- 真实 HotGo 启动 smoke：授权后 `GET /api/mojing/skin-analyses/by-request?...` 在无真实内容时返回稳定 `SKIN_ANALYSIS_NOT_FOUND`。
- 已验证：`go test ./internal/logic/mojing/externaldisplay -run TestSkinAnalysisByRequestBuildsChatAnalysisCardDTO -count=1`。
- 已验证：`go test ./internal/logic/mojing/externaldisplay ./api/api/mojing/deepreport/... ./api/api/mojing/skindiary/... ./api/api/mojing/skinphoto/... ./api/api/mojing/skinanalysis/... ./api/api/mojing/skincarecabinet/... ./internal/controller/api/mojing/deepreport ./internal/controller/api/mojing/skindiary ./internal/controller/api/mojing/skinphoto ./internal/controller/api/mojing/skinanalysis ./internal/controller/api/mojing/skincarecabinet ./internal/model/mojingconfig ./internal/router ./internal/service -run 'Test|SkinDiary|SkinPhoto|SkinAnalysis|SkinVault|DeepReport|DoesNotExist' -count=1`。
- 已验证：`npm ci`；`npm run build`。
- 2026-07-08 已补齐 SkinProcessor 服务侧正式读取 API：`GET /skin-analysis/service-contents/by-task/{task_id}?user_id=` 和 `GET /skin-analysis/service-contents/{content_id}?user_id=`。
- 2026-07-08 已部署 SkinProcessor VKE 镜像 `agentv1n8nworkflow-cn-guangzhou.cr.volces.com/mojing2.0/skinprocessor:skinprocessor-v1.0.1-hotgo17-20260707`，digest `sha256:3b2ca2be1192445e568add7c5d288c1aff5a72d8f575e9bd0f2f1f7e3aaa2d39`；Deployment `skinprocessor` 为 `1/1 Running`。
- 2026-07-08 已新增 HotGo 内部/诊断读取 API：`GET /api/mojing/skin-analyses/{analysis_id}` 和 `GET /api/mojing/skin-analyses/by-task/{task_id}`。
- 2026-07-08 HotGo adapter 已兼容 SkinProcessor 真实 `formatted_content_json` 列表和 `decode_json.signals`，用于结果定位、联调和下游服务消费，不作为前端独立页面展示。
- 2026-07-08 已按产品边界撤掉前端 `miniprogram/api/skin-analysis.ts` 和 `chat-detail` 的 SkinProcessor detail 拉取/分析卡片追加逻辑；前端不直连 `/mojing/skin-analyses*`。
- 2026-07-08 真实外部服务 smoke：`GET http://118.145.231.23/health` 返回 200；`GET /skin-analysis/service-contents/by-task/smoke?user_id=smoke` 返回 404；`GET /skin-analysis/service-contents/service_content%3Asmoke%3Askin_analysis_result?user_id=smoke` 返回 404，缺失态稳定。
- 2026-07-08 真实 HotGo 启动 smoke：授权后 `GET /api/mojing/skin-analyses/by-task/smoke-missing-task` 返回稳定 `SKIN_ANALYSIS_NOT_FOUND`；`GET /api/mojing/skin-analyses/service_content%3Asmoke%3Askin_analysis_result` 返回稳定 `SKIN_ANALYSIS_NOT_FOUND`。
- 2026-07-08 已验证：SkinProcessor `.venv/bin/python -m pytest tests/test_api_tasks.py tests/test_service_repository.py -q`。
- 2026-07-08 已验证：HotGo `go test ./internal/logic/mojing/externaldisplay ./api/api/mojing/skindiary/... ./api/api/mojing/skinanalysis/... ./internal/controller/api/mojing/skindiary ./internal/controller/api/mojing/skinanalysis ./internal/service -run 'SkinDiary|SkinAnalysis|TestSkin' -count=1`。
- 2026-07-08 已验证：前端 `npm run build`。

## Review notes

- 当前已完成 SkinProcessor 外部服务 API 缺口和 HotGo 内部/诊断读取能力。验收时不要把 SkinProcessor 当成前端独立页面测；应通过 Agent 图片分析、DeepResearch 深度报告生成和最终前端页面结果间接验收。
