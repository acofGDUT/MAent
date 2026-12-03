# 04 肌肤日记 seeded 完整展示验收

Status: ready-for-human

Affected repositories:

- `hotgo`
- `mojing_frontend_v1`
- `SkinDiary`
- `调研/vke-from-zero-example`

## Parent

[魔镜小程序真实验收流程 PRD](../PRD.md)

## 本 issue 对应的页面

| 页面 | 小程序路径 | HotGo App API |
| --- | --- | --- |
| 最新日记 | `pages/skin-diary/index` | `GET /api/mojing/skin-diaries/latest` |
| 日记历史 | `pages/report-history/index` | `GET /api/mojing/skin-diaries/history` |
| 日记详情 | `pages/skin-diary-history-detail/index` | `GET /api/mojing/skin-diaries/{contentId}` |

04 不包含深度报告和护肤柜；也不要求本轮真实生成新日记。

## 页面必须有的数据

| 展示区域 | HotGo 返回字段 | SkinDiary seed/source 字段 | 本轮最小完整度 |
| --- | --- | --- | --- |
| 状态与摘要 | `state`, `stateLabel`, `summary`, `analyzedAt`, `isYesterday` | `state`, `summary`, `analyzed_at` | 非空，日期和状态文案一致 |
| 问题/改善 chips | `chips[].label`, `isNew`, `severity`, `analysis`, `suggestion`, `care_suggestions` | `chips` JSON | 最新记录至少 2 个 chip |
| 局部图片 | `chips[].image_urls[]` | `chips[].image_urls[]` | 至少 1 个可访问的 `image/*` URL，最新、历史、详情都能看到 |
| 早间步骤 | `morningSteps[].order/title/usage/effect/focus_area` | `morning_steps` JSON | 至少 2 步，每步 4 个主字段非空 |
| 晚间步骤 | `eveningSteps[].order/title/usage/effect/focus_area` | `evening_steps` JSON | 至少 2 步，每步 4 个主字段非空 |
| 历史差异 | 同上 | 不同 `content_date/state/summary` | 至少 2 条记录，不能用一条数据伪装历史列表 |

## 后端必须准备什么

1. 以 02 的 authenticated profile `user_id` 为唯一用户边界。
2. 在 SkinDiary 真实测试 PostgreSQL 中准备同一 `task_id/content_id/user_id` 关联的：
   - `service_tasks`：completed `skin_diary` task；
   - `service_contents`：`content_type=skin_diary` 的可定位内容；
   - `skin_diary_render_views`：页面直接需要的 state、summary、chips、morning/evening steps。
3. 使用固定前缀 `mojing-acceptance-04-06-skindiary-*`，重跑前只清理该用户和该前缀数据。
4. HotGo 只调 SkinDiary 服务契约并转换为页面 DTO，前端不允许写静态假数据补空字段。

可重复 seed 入口：`/Volumes/tiancai/魔镜重构/调研/vke-from-zero-example/scripts/seed-mojing-display-pages.py`。

## Acceptance criteria

- [x] seed 数据写入 SkinDiary 真实测试存储，不使用前端假数据或 fake HTTP。
- [x] seed 与 02 的固定 authenticated user 完全一致。
- [x] 重跑只替换固定 acceptance 前缀数据，不无限追加。
- [x] 至少 2 条不同日期/状态的日记，最新记录包含 2 个 chips、真实图片 URL 和早晚步骤。
- [x] HotGo 最新、历史、详情 API 读回上表全部字段。
- [ ] 严格 `weapp-dev` MCP 门禁：同一 MCP 会话内 page data/元素/日志断言和 `mp_screenshot` 均返回成功。当前连接与页面数据可用，但 `mp_screenshot` 依然会在 MCP 的 15 秒工具超时处失败；延迟落盘的实际 PNG 不等于 MCP 调用成功。
- [x] 页面不出现空缩略图、丢 chip、无步骤、`undefined` 或日期/状态矛盾。
- [x] 验收证据包含 seed 摘要、API 校验、页面数据、截图和日志路径。

## Evidence

- [2026-07-10 04-06 完整字段验收](../evidence/04-06-acceptance-20260710-114854.md)
- Screenshots: `../evidence/screenshots/20260710-110935/04-skindiary-latest.png`, `04-skindiary-history.png`, `04-skindiary-detail.png`
