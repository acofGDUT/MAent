# 08 完整小程序验收 runbook 与最终门禁

Status: ready-for-agent

Affected repositories:

- `hotgo`
- `mojing_frontend_v1`
- `mojing_agent`
- `DeepResearch`
- `SkinDiary`
- `SkinVault`
- `调研/vke-from-zero-example`

## Parent

[魔镜小程序真实验收流程 PRD](../PRD.md)

## 产物

[魔镜小程序真实验收运行手册](/Volumes/tiancai/魔镜重构/调研/vke-from-zero-example/docs/魔镜小程序真实验收运行手册.md)

## 最终门禁

| 门禁 | 通过条件 |
| --- | --- |
| 运行时 | VKE 外部服务/Agent ready，本地 HotGo `/ready` 的 DB/Redis ok，小程序 dist 指向本地 HotGo |
| 真实登录 | verification/login/profile 全部成功，不用假 token |
| 真实文本对话 | SSE data/chunk/completed 成功、流关闭、用户/助手历史均持久化 |
| 04 | 最新/历史/详情完整，两条数据、chips、图片、步骤齐全 |
| 05 | 历史卡片 + 四分页完整，DeepResearch render view 为页面唯一投影，selected-content 不裁剪页面字段，已读只更新 render view |
| 06 | 3 产品/3 分类/3 状态，今日早晚各 2 步，列表和详情全字段 |
| 小程序证据 | 11 个 page data 断言通过 + 11 个非空 PNG，无 `undefined`/空图片 |
| 日志 | 采集器 `failure_count=0`，本轮时间窗无对应 5xx/exception/DB error |
| 证据 | 独立 run ID 文档记录命令、镜像、API、截图、日志、已知缺口 |

任一门禁未满足，整轮不得标记通过，应回到 01-07 对应 issue 做小范围回归。

## Acceptance criteria

- [x] runbook 包含 VKE 外部服务、本地 HotGo、小程序 dev/watch 和微信开发者工具的完整顺序。
- [x] runbook 包含固定测试账号/mock 验证码、seed、auth/chat smoke、页面断言/截图和日志采集顺序。
- [x] runbook 明确真实链路必测项：登录、文本 SSE、Agent ingress、聊天历史持久化。
- [x] runbook 明确截图验收项及 11 个固定文件名。
- [x] runbook 明确生产短信、图片/语音、硬件、实时生成报告等非本轮项。
- [x] 最终通过标准同时要求 smoke、页面数据、PNG、日志和已知缺口。
- [x] 失败归属表指向 01-07 对应 issue 和可执行回归入口。
- [ ] 2026-07-10 最终 run 的 auth/chat、04-06 API、实际页面/PNG、DeepResearch 部署和日志回归均已完成；但严格规范要求的 11 个 MCP `mp_screenshot` 调用未全部返回成功，因此最终门禁不勾选。

## Blocked by

- [01-acceptance-topology-startup.md](01-acceptance-topology-startup.md) — `ready-for-human`
- [02-fixed-account-auth-smoke.md](02-fixed-account-auth-smoke.md) — `ready-for-human`
- [03-chat-text-sse-history-smoke.md](03-chat-text-sse-history-smoke.md) — `ready-for-human`
- [04-skindiary-seeded-display-acceptance.md](04-skindiary-seeded-display-acceptance.md) — `ready-for-human`
- [05-deepreport-seeded-display-acceptance.md](05-deepreport-seeded-display-acceptance.md) — `ready-for-human`
- [06-skincare-cabinet-seeded-display-acceptance.md](06-skincare-cabinet-seeded-display-acceptance.md) — `ready-for-human`
- [07-log-observation-regression-evidence.md](07-log-observation-regression-evidence.md) — `ready-for-human`

## Evidence

- [2026-07-10 04-06 完整字段验收](../evidence/04-06-acceptance-20260710-114854.md)
