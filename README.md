# MAent

魔镜后端和前端放在同一个仓库里。三个目录各自保持原来的工程结构，原来的 GitHub 远程没有改动。

| 目录 | 来源 | 内容 |
|---|---|---|
| `agent/` | `mojing_agent` | Agent 服务：对话编排、工具、内部任务 |
| `hotgo/` | `HotGo` | 业务 API：小程序入口、SSE、消息落库、Centrifugo、Kafka |
| `frontend/` | `mojing_frontend_v1` | 小程序 |

依赖目录、虚拟环境、日志和本地 `.env` 没有放进来。`agent/` 里包含当前工作区尚未单独提交的任务重投代码。`config/kubeconfig.yaml` 没有纳入。
