# 07 日志观察与问题回归证据

Status: ready-for-human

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

- 日志采集脚本：`/Volumes/tiancai/魔镜重构/调研/vke-from-zero-example/scripts/collect-mojing-acceptance-logs.sh`
- 日志观察、失败归属与回归模板：`/Volumes/tiancai/魔镜重构/调研/vke-from-zero-example/docs/魔镜小程序真实验收运行手册.md`

## 固定采集范围

| 功能 | 必看证据 |
| --- | --- |
| 登录 | 小程序请求结果 + HotGo verification/login/profile 日志 |
| 文本对话 | 小程序 SSE + HotGo chat/agent-forward + `app=mojing-agent` ingress/stream |
| 04 肌肤日记 | 截图/page data + HotGo `skin-diaries` + `app=skindiary` |
| 05 深度报告 | 截图/page data + HotGo `deep-reports`/已读 + `app=deepresearch` reports/render-view/selected-content；确认 HotGo 页面链路不查询 `backend.backend_tasks` |
| 06 护肤柜 | 截图/page data + HotGo `skincare-cabinet` + `app=skinvault` |

## Acceptance criteria

- [x] 脚本从 `mojing-hotgo-local` tmux 采集本地 HotGo 验收日志。
- [x] 脚本从 `mojing-frontend-local` tmux 采集小程序 dev/watch 输出。
- [x] 脚本用 deployment selector `app=mojing-agent` 解析当前 Agent pods 并采集全容器日志。
- [x] 脚本同样采集 `app=deepresearch`、`app=skindiary`、`app=skinvault` pods 日志。
- [x] 手册说明登录、聊天、04、05、06 分别要查看的日志。
- [x] 手册的失败模板包含 issue/run ID、页面、步骤、脱敏用户、时间、截图、page data/API、HotGo/pod 日志、根因和回归结果。
- [x] 脚本在落盘前遮蔽常见 bearer token、DevTools token 标记、手机号和 PostgreSQL DSN。
- [x] 页面截图与真实链路日志分类记录，不再以“页面能打开”代替后端成功证据。
- [x] 2026-07-10 实跑采集 `failure_count=0`，并用日志发现、修复了 05 已读接口的 schema 错误。

## Evidence

- [2026-07-10 04-06 完整字段验收](../evidence/04-06-acceptance-20260710-114854.md)
- Logs: `../evidence/logs/20260710-114854/`
