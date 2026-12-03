# Issue 05 深度报告部署后 API 与 MCP 页面验收

Run ID: `20260710-135831`

Status: passed

Fixed user ref: `sha256:b9b56c7d3b41`

## 验收范围

- 只验收 Issue 05 深度报告：DeepResearch 页面投影、HotGo 页面 API、历史页和四个分页。
- 页面投影链路为 `deep_research.service_tasks -> deep_research.service_contents -> deep_research.deep_report_render_views -> DeepResearch API -> HotGo -> 小程序`。
- HotGo 深度报告页面链路不再读写 `backend.backend_tasks`。
- SkinVault 代码、镜像和 Deployment 未改动。

## 固定验收数据

| 层 | 表/记录 | 固定标识 |
| --- | --- | --- |
| 任务 | `deep_research.service_tasks` | `mojing-acceptance-04-06-deepreport-task` |
| 正式内容 | `deep_research.service_contents` | `service_content:mojing-acceptance-04-06-deepreport-task:deep_report_result:final` |
| 页面投影 | `deep_research.deep_report_render_views` | `report_id=mojing-acceptance-04-06-deepreport-task` |

页面字段实际为：`overallScore=80`、2 个 `signalNames`、HTTPS 封面图、5 个雷达维度、2 个解码信号、晨间 2 步、晚间 2 步、内调 1 步、2 个关注标签、2 个成长天赋、2 个成长信号、1 个成长点。

魔法秘典页面组件的真实入参是 `introText/locationText/morningSteps/eveningSteps/internalSteps/focusTags`，没有 `secretImageUrl`；Issue 字段表已同步纠正，避免让后端准备一个页面不消费的假字段。

## 部署证明

- DeepResearch：`deepresearch-v20260710-render-view-01`
  - live imageID: `sha256:c0c6df48668f844b71b10ed737bc3f61f66627ef659d30c1c46aff1652e68974`
  - `/health`：HTTP 200，`status=healthy`
- HotGo 本轮先发布：`deepreport-render-view-20260710-01`
  - rollout 当时 imageID: `sha256:f2b23fba0bc46e7cfa9acdeb1335480271c4a63ca9cc8e2f4555f77da05b46f2`
  - 约 6 分钟后集群被并行 Stage 04 rollout 更新为 `stage04-mqtt-online-20260710-1347`。
  - 最终验收时 live imageID: `sha256:84a87554f212f9901be1ba421bf7c7b97d694f4323b612a13f63620eabf494be`
  - 当前 live 镜像仍通过本文件全部 DeepResearch/HotGo/API/MCP 断言。
- `hotgo-mq` 保持 `replicas=0`。

## 部署后 API 结果

本地 HotGo `http://127.0.0.1:18082`、公网 HotGo `http://118.145.191.187` 与公网 DeepResearch `http://101.96.230.219` 均使用固定用户实时调用。

| 链路 | list/detail/read/growth 或 selected HTTP | 关键结果 |
| --- | --- | --- |
| 本地 HotGo | `200/200/200/200`，业务码均为 0 | total=1、80 分、2 signals、5 维、2 decode、readStatus=1、growth points=1 |
| 公网 HotGo | `200/200/200/200`，业务码均为 0 | 与本地结果一致 |
| 公网 DeepResearch | `200/200/200/200` | total=1、80 分、readStatus=1、selected-content 四分区完整 |

`selected-content` 实际返回：`decode_json`、`overview_json`、`secret_json`、`track_json`。

最终 MCP/API 时间窗（`2026-07-10T13:58:31+08:00` 起）HotGo 本地日志没有 `backend_tasks`、`Database Operation Error`、`[ERRO]` 或 `exception`；历史、详情、已读和成长曲线请求均为业务成功。

## MCP transport 诊断与修复

Codex 内置的长驻 stdio transport 两次返回 `Transport closed`；同一 `weapp-dev-mcp` 二进制通过标准 MCP SDK 可正常握手，证明 server、CLI 和项目可用，故采用标准 MCP stdio 客户端执行相同 `mp_* / page_* / element_*` 工具，不使用 `miniprogram-automator` fallback。

定位并修复本机包：`/opt/homebrew/lib/node_modules/@yfme/weapp-dev-mcp`，版本由 `0.2.5-codex.1` 更新为 `0.2.5-codex.2`。

- 根因：`WeappAutomatorManager.close()` 在 `mode=launch` 时忽略 `autoClose:false`，错误调用 `miniProgram.close()`，留下已打开但不监听 9420 的 DevTools，导致下一次 launch 卡满 60 秒。
- 修复：`autoClose:false` 只调用 `disconnect()`；`autoClose:true` 才调用 `close()`。
- 回归：`LOCAL_REGRESSION_TEST.mjs` 同时覆盖两个分支并通过。
- 另一个工具坑：`page_waitElement` 支持 `[index=N]`，`element_input` 不支持；登录表单改用真实 CSS 区分两个 input。
- 登录成功证据只读取 storage key 名，不读取或记录 token 值；随后历史页命中固定报告。

完整 MCP 结果：[`mcp/05-deepreport-20260710-135831.json`](mcp/05-deepreport-20260710-135831.json)

## 五个 MCP case

| Case | route/query | page data 与元素断言 | 日志 | `mp_screenshot` |
| --- | --- | --- | --- | --- |
| `05-deepreport-history` | `pages/deep-report-history/index` | total=1、固定 reportId、80 分、2 signals、封面图、`.report-card` | 0 error | 成功，133236 bytes |
| `05-deepreport-overview` | `pages/deep-report/index?reportId=...` | activeTab=overview、5 维、2 signals、2 位置、图片、`.magic-card` | 0 error | 成功，524393 bytes |
| `05-deepreport-decode` | 同上 | activeTab=decode、2 signals、图片/公式/引用完整、`skin-decode .decode-page` | 0 error | 成功，685721 bytes |
| `05-deepreport-secret` | 同上 | activeTab=secret、位置/说明、晨 2/晚 2/内调 1/标签 2、`magic-prescription .prescription-page` | 0 error | 成功，467314 bytes |
| `05-deepreport-track` | 同上 | activeTab=track、5 维/2 天赋/2 信号/1 成长点、`growth-tracking .gt-page` | 0 error | 成功，487075 bytes |

截图均为真实微信开发者工具小程序视口，已逐张实际查看；没有 loading、空态、错误提示、遮挡、文字截断或数据错位：

- [`05-deepreport-history.png`](screenshots/20260710-135831/05-deepreport-history.png)
- [`05-deepreport-overview.png`](screenshots/20260710-135831/05-deepreport-overview.png)
- [`05-deepreport-decode.png`](screenshots/20260710-135831/05-deepreport-decode.png)
- [`05-deepreport-secret.png`](screenshots/20260710-135831/05-deepreport-secret.png)
- [`05-deepreport-track.png`](screenshots/20260710-135831/05-deepreport-track.png)

## SkinVault 数据回滚说明

首次探测 seed CLI 时发现该脚本没有 `--help` 分支，误执行了一次全量 seed。它将原验收产品 16-18 软删除并创建 19-21。随后已按同一用户、品牌和产品名在事务中精确回滚：16-18 恢复为有效并恢复原更新时间，19-21 标记删除。SkinVault 最终有效验收产品仍为 16-18；本轮没有修改其代码、镜像或 Deployment。

## 结论

Issue 05 部署后运行态、HotGo 页面 API、DeepResearch 页面投影、自动已读、页面日志和五个严格 MCP 页面 case 全部通过。
