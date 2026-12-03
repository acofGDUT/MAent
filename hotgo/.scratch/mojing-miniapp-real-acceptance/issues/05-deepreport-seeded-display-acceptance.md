# 05 深度报告 seeded 完整展示验收

Status: ready-for-human

Affected repositories:

- `hotgo`
- `mojing_frontend_v1`
- `DeepResearch`
- `调研/vke-from-zero-example`

## Parent

[魔镜小程序真实验收流程 PRD](../PRD.md)

## 本 issue 对应的页面

| 页面/分页 | 小程序路径 | HotGo App API |
| --- | --- | --- |
| 报告历史 | `pages/deep-report-history/index` | `GET /api/mojing/deep-reports` |
| 概览 | `pages/deep-report/index`, `activeTab=overview` | `GET /api/mojing/deep-reports/{reportId}` |
| 深度解码 | 同上，`activeTab=decode` | 同上 |
| 魔法秘典 | 同上，`activeTab=secret` | 同上 |
| 成长追踪 | 同上，`activeTab=track` | 同上 |
| 标记已读 | 详情页自动调用 | `POST /api/mojing/deep-reports/{reportId}/read` |

05 不是“插入一段 markdown 就通过”。列表卡片和四个分页的所有可见字段都必须有上游数据。

## 页面必须有的数据

| 展示区域 | HotGo/页面字段 | DeepResearch `content_json` 来源 | 本轮最小完整度 |
| --- | --- | --- | --- |
| 历史卡片 | `reportId`, `summary`, `createTime`, `overallScore`, `signalNames[]`, `skinImageUrl`, `readStatus` | `deep_report_render_views` | 分数为有限整数，至少 2 个信号，1 个可访问图片，摘要/日期一致 |
| 概览雷达图 | `radarDimensions[].name/score/status/statusType` | `overview_json.radarDimensions[]` | 固定 5 维，每维 4 个字段非空 |
| 肌肤信号 | `skinSignalTitle/Description/ImageUrl/LocationLabels` | `overview_json.signal` | 标题、描述、图片、至少 2 个位置标签 |
| 深度解码 | `decodeSignals[].name/type/images/analysis/medicalAnalysis/summary/formula/references` | `decode_json.signals[]` | 至少 2 个信号，每个必须有图片、类型、公式和引用 |
| 魔法秘典 | `secretIntroText`, `secretLocationText`, `secretMorningSteps`, `secretEveningSteps`, `secretInternalSteps`, `secretFocusTags` | `secret_json.introText/locationText/morningSteps/eveningSteps/internalSteps/focusTags` | 说明/位置非空，早晚各至少 2 步，内在护理至少 1 步，关注标签至少 2 个；当前页面组件没有 `secretImageUrl` 入参，不虚构该字段 |
| 成长追踪 | `trackRadarDimensions`, `trackTalentTags`, `trackSignalItems[].label/severity/severityColor` | `track_json` | 5 维进度、至少 2 个天赋、2 个带严重度和颜色的信号 |

## 后端必须准备什么

1. DeepResearch 真实测试 PostgreSQL 必须准备：
   - `<schema>.service_tasks`：与 HotGo 相同的 user/task/session/message 关联；
   - `<schema>.service_contents`：`content_type=deep_report_result`、`content_slot=final`，并包含完整 `overview_json/decode_json/secret_json/track_json`。
   - `<schema>.deep_report_render_views`：页面投影，保存历史卡片字段、完整四分页和 `read_at`。
2. DeepResearch 写入 `deep_report_result/final` 时必须同事务 upsert 页面投影；旧正式内容由启动迁移补建投影。
3. `GET /api/deep-report/reports`、`GET /api/deep-report/reports/{reportId}`、`POST /api/deep-report/reports/{reportId}/read` 必须只读写 DeepResearch 页面投影。
4. `GET /api/deep-report/selected-content` 必须从页面投影返回上述四个完整分区，不得删掉图片、晚间步骤、内在护理、公式或引用。
5. HotGo 深度报告页面模块不得查询或更新 `backend.backend_tasks`；该表只保留通用任务聚合职责。

## Acceptance criteria

- [x] DeepResearch task/content/render view 使用同一固定用户及 task/session/message 关联。
- [x] seed 数据只作用于 `mojing-acceptance-04-06-deepreport-*`，重跑不生成重复报告。
- [x] selected-content 返回完整 overview/decode/secret/track，契约校验无错。
- [x] HotGo 列表从 DeepResearch render view 返回分数、信号名、封面图，详情返回四分页全字段；本地与公网运行态均已验证。
- [x] 页面自动已读只更新 DeepResearch `read_at` 并返回 `readStatus=1`；部署后运行态已验证。
- [x] HotGo 深度报告页面代码不再读写 `backend.backend_tasks`。
- [x] 所有页面图片 URL 等可见资产返回 2xx + `image/*`。
- [x] 严格 `weapp-dev` MCP 门禁：历史和四分页的 page data/元素/日志断言与 `mp_screenshot` 均返回成功；Run ID `20260710-135831`。
- [x] 页面不出现 `undefined`、空图片、少分页、缺少晚间/内在步骤或历史摘要与 signal 矛盾。

## Evidence

- [2026-07-10 04-06 完整字段验收](../evidence/04-06-acceptance-20260710-114854.md)
- [2026-07-10 部署后 API 与 MCP 页面验收](../evidence/05-deepreport-deployed-mcp-20260710-135831.md)
- Screenshots: `../evidence/screenshots/20260710-110935/05-deepreport-history.png`, `05-deepreport-overview.png`, `05-deepreport-decode.png`, `05-deepreport-secret.png`, `05-deepreport-track.png`
- Final MCP screenshots: `../evidence/screenshots/20260710-135831/05-deepreport-history.png`, `05-deepreport-overview.png`, `05-deepreport-decode.png`, `05-deepreport-secret.png`, `05-deepreport-track.png`
