# 火山 RTC 对话房间、StartVoiceChat 与 Agent 转发链路

Status: ready-for-human
Type: AFK
User stories covered: 19-20, 33

## Parent

[HotGo 硬件生产闭环补完 PRD](../PRD.md)

## 规范要求

实施本 issue 前，必须完整阅读并遵守 `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/` 下的现行规范。不得只按本 issue 文本自行发挥；若 issue 与规范冲突，以规范为准，并在实现记录中说明冲突点。

本 issue 至少受以下规范约束：

- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/00-HotGo后端设计总纲.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/01-代码结构与分层设计规范.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/02-App接口与实时通信设计规范.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/03-领域边界与数据权属设计规范.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/05-设备与硬件链路设计规范.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/06-数据库与迁移设计规范.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/07-错误码Trace与可观测性设计规范.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/08-测试验收与配置设计规范.md`

特别要求：涉及配置、真实依赖、HTTP、MQTT、Baidu IoT、Volc、TOS、RTC、Admin 或 DB 证据时，必须按 `08-测试验收与配置设计规范.md` 留下 HotGo 原生启动、配置文件、`/ready`、接口/DB/日志证据，不能用 standalone helper 或临时环境变量替代正式验收。

## What to build

实现硬件对话链路中火山 RTC 房间和 Agent 转发的完整路径。硬件通过受保护的凭证接口获取 RTC token、roomId、userId 和 appId；HotGo 保存 room 与 device、task、绑定用户的映射，调用火山 `StartVoiceChat`，在请求中配置 License 模式、ASR/TTS/LLM、`custom-llm-url`、`callback-base-url`、Function Calling callback 和 Agent 转发地址。火山随后通过 HotGo 的 agent forward 入口把 OpenAI-compatible 请求转给 Agent，并通过回调把状态、字幕和 function calling 结果送回 HotGo。

这个切片是“硬件对话链路”，不同于 Device License provider。License 负责设备授权和凭证文件；本 issue 负责房间、StartVoiceChat、回调、Agent 转发和凭证刷新。

## Acceptance criteria

- [x] 硬件凭证接口受设备 token 鉴权保护，不能匿名获取 RTC token。
- [x] 获取凭证时生成或复用正确的 roomId、rtc userId、bot userId、token、过期时间和 appId。
- [x] HotGo 保存 roomId 与 device id、task id、绑定用户上下文的映射，并在重新获取凭证时正确处理旧房间或旧任务。
- [x] `StartVoiceChat` 请求包含 AppId、RoomId、TaskId、AgentConfig、UseLicense、ASR、TTS、LLM、字幕回调、状态回调、Function Calling 回调和 custom 上下文。
- [x] `custom-llm-url` 指向 HotGo agent forward 入口，`agent-backend-url` 指向 Agent 服务，二者职责不能混淆。
- [x] `callback-base-url` 必须公网可达，并能按 roomId 接收状态、字幕和 Function Calling 回调。
- [x] Agent forward 能解析火山请求中的 custom 上下文，转发到 Agent，并流式返回 SSE。
- [x] RTC token 快过期时，HotGo 支持刷新接口，并能通过 MQTT `refreshCredential` 提醒硬件刷新。
- [x] 重新绑定设备后，硬件重新进入 RTC 链路时使用新的绑定用户上下文，不继续沿用旧 room/task/user 链。
- [x] 测试覆盖 token 获取、刷新、StartVoiceChat payload、callback URL、agent forward、room 映射、旧任务清理、绑定切换、错误配置。
- [x] 真实硬件或火山真实 smoke 能证明 StartVoiceChat 成功返回、火山请求到达 HotGo agent forward、Agent 有响应、回调能按 roomId 关联设备。

## 实施记录 2026-07-08

- 已新增 `service.IMojingRTC`、`internal/logic/mojing/rtc` 和 `backend.device_rtc_rooms`，硬件凭设备 token 获取 RTC credential 时生成 room/task/user/bot/token 并保存映射。
- RTC token 生成按旧 Java `VolcRtcAccessToken` 逻辑实现 real-format token。
- `StartVoiceChat` provider 已按火山 OpenAPI 签名实现，payload 包含 AppId、RoomId、TaskId、AgentConfig、UseLicense、ASR/TTS/LLM、字幕、Function Calling、callback 与 custom 上下文。
- 已注册硬件内部 credential/refresh 路由和 `public.agentForwardPath` 对应的 agent forward 路由，forward 会把火山 OpenAI-compatible 请求流式转发到 Agent backend。
- `RefreshCredential` 会复用/创建 active room，生成新 token，并尝试通过 MQTT `refreshCredential` 通知硬件。
- 2026-07-08 补充修正：当前 `mojing_agent` V3 公开入口是 `/agent/ingress`，不是旧 Java/SimpleClaw 的 `/v1/chat/completions`。HotGo `AgentForward` 已兼容两种形态：`agentBackendUrl` 只配置 host 时继续转发到 `/v1/chat/completions`；配置为完整 `/agent/ingress` 时会把火山/OpenAI-compatible body 转为 Mojing Agent ingress body，再流式返回 SSE。
- 2026-07-08 纠偏：`https://test.onrunlab.com/mojing` 不是本轮重构集群入口，不能作为真实 RTC 验收依据。根据 `/Volumes/tiancai/魔镜重构/调研/mojing-agent-loadtest` 和 live VKE Service，Mojing Agent 集群公网入口是 `http://118.145.231.184`，真实运行配置 `server/manifest/config/config.yaml` 的 `mojing.volcRtc.agentBackendUrl` 已改为 `http://118.145.231.184/agent/ingress`。
- 仍需补齐/确认 HotGo App API 自己的集群公网入口：当前 live VKE `test` namespace 可见 `mojing-agent-lb=118.145.231.184`，但未看到 HotGo HTTP LoadBalancer；`callbackBaseUrl` 和 `public.baseUrl` 必须指向 HotGo App API，而不是 Agent LB。
- 按 `/Volumes/tiancai/魔镜重构/docs/执行规范/AI执行规范/01-CI-CD部署执行规范.md` 的服务边界要求，已在 `/Volumes/tiancai/魔镜重构/调研/vke-from-zero-example/deploy/k8s/HotGo/hotgo-api.yaml` 补 HotGo App API `Deployment + LoadBalancer` manifest，并更新部署脚本让 `hotgo-api` 参与 apply/rollout。尚未 apply 到 live 集群；正式打开公网前还需要使用当前 HotGo 镜像和完整硬件/RTC runtime Secret。

## 验证记录 2026-07-08

- `go test -count=1 ./internal/logic/mojing/rtc`
- 组合验证：`go test -count=1 ./internal/router ./internal/cmd ./internal/logic/mojing/rtc`
- 回归测试：`go test -count=1 ./internal/logic/mojing/rtc ./internal/model/mojingconfig` 通过，覆盖旧 `/v1/chat/completions` 转发和新 `/agent/ingress` 转换转发。
- 真实 Agent health：前台启动 `/Volumes/tiancai/魔镜重构/mojing_agent` 到 `127.0.0.1:18083`，`GET http://127.0.0.1:18083/health` 返回 `{"ok":true,"active_sessions":[]}`。启动前因本机代理使用 SOCKS，已给该 venv 安装 `socksio`。
- 真实火山 StartVoiceChat + HotGo->Agent forward smoke：`go run ./scripts/mojing_hardware_smoke -mode rtc -timeout 180` 通过。证据：房间 `OPUSRoom3e1dceb6bbe8`，task `task_fa3d7e7cc6e94f32866501053468e0ac`，火山 `StartVoiceChat` 返回 `Result=ok`、`RequestId=20260708172004884C026A00BB9E85E060`；`backend.device_rtc_rooms.start_status=started`、`room_status=active`；HotGo `AgentForward` 转到 `POST /agent/ingress`，Agent 日志显示 `session_ingress.submit_user_message queued`、`surface=device`、LLM stream 完成，脚本 `agent_forward_status=ok`。
- 尚未完成的真实链路边界：本轮没有真实硬件或 RTC 客户端进入房间说话，因此没有证明“火山在真实房间中主动回调 HotGo public agent forward / callback-base-url”。这部分仍需真实硬件/RTC 人工 smoke 补：进入房间、发声、观察 HotGo public forward/callback 日志并用 roomId 关联 DB。

## 实施与验证记录 2026-07-10

- 已补齐火山 RTC 统一 `conv/subv` callback 和 `/{room_id}/fc` Function Calling callback，使用配置引用的 callback 签名校验来源。
- 已新增 `backend.device_rtc_callback_events`，保留 room/device/task/trace 关联、结构化 payload 和幂等去重证据；签名不进入 payload。
- 已修复 `StartVoiceChat` 前 room 尚未落库的即时 callback 竞态：room 先以 `pending` 存储，火山返回后更新 `started/failed`。
- 已构建并推送最终无密钥配置镜像 `hotgo:rtc-callback-20260710-1105`，digest `sha256:9583f587920ea52e8604eb6680c367c31b18d7baee835b1e595121855d52449c`。
- VKE `test/hotgo-api` 已部署，公网 LoadBalancer 为 `118.145.191.187`；Pod `2/2 Running`，`/ready` 真实依赖均为 `ok`。
- 公网状态、字幕、Function Calling 三类 callback 均返回 200，并在 room `OPUSRoom3e1dceb6bbe8` 下形成 DB 证据。
- 公网 Agent Forward 返回 HTTP 200 + SSE `[DONE]`，Agent 实际返回内容。
- 详细证据：`../evidence/09-rtc-callback-public-deploy-20260710.md`。
- 真实硬件入房发声/TTS 仍未完成：当前 HotGo DB 中的 `MJRT...` 设备均未激活绑定且无 MQTT 在线证据，不能用模拟设备代替真机验收。

## HTTPS 根因修复与火山真实浏览器 smoke（2026-07-10）

- 从 `mojing-project/mock-device` 独立迁出的 `/Volumes/tiancai/魔镜重构/mock-device` 已按新 HotGo Device Token 与 RTC credential 契约启动，用电脑麦克风进入真实火山房间。
- 首轮真实语音已经产生 `listening -> 用户字幕 -> thinking` 回调，但火山没有请求 HotGo Agent Forward。StartVoiceChat 请求中的 `LLMConfig.Url` 当时是裸 `http://118.145.191.187/...`；同一 HotGo 路由经 HTTPS 公网入口后，火山立即请求 Agent Forward 并完成 Agent/TTS，证明无响应根因位于 CustomLLM 公网 URL 的 HTTP/HTTPS 边界，而不是入房、麦克风、ASR 或 callback。
- HotGo 已新增独立配置 `mojing.volcRtc.agentForwardPublicUrl`，StartVoiceChat 不再从通用 `public.baseUrl` 推导 CustomLLM URL；readiness 会拒绝空值、非 HTTPS 或无 host 的地址，防止 HTTP 静默回归。
- 火山真实成功任务 `task_da83f832fffb481f80e0fadbe15ff3b4`：收到用户 ASR 字幕、HotGo Agent Forward HTTP 200、Agent `session_ingress.submit_user_message queued` 与完成日志、Agent 字幕、`answering/answerFinish`，浏览器远端 `<audio>` 为未静音、播放中且 `readyState=4`。
- 新镜像 `hotgo:rtc-https-20260710-1156` 已部署到 `test/hotgo-api`，digest `sha256:ac11c24f7cbc47ac55ed222b2931be1d74ad51e9f46297572acff2401654f958`；公网 `/ready` 返回 `ready=true`，`volc_rtc` 等真实依赖为 `ok`。
- VKE Secret 已恢复 `public.baseUrl=http://118.145.191.187`，并保留公网 firmware/callback 地址；仅 `volcRtc.agentForwardPublicUrl` 使用独立 HTTPS 完整 URL。当前 HTTPS 入口是验收期临时隧道，正式长期运行仍需稳定域名、证书或 Ingress。
- 已为人工复验预先创建并进入任务 `task_f202a879fc554d5387d5de513fad64c2`；DB 证明 `start_status=started`，本次 StartVoiceChat 的 LLM、状态、字幕和 Function Calling 三类 URL 均为新部署生成。
- 模拟硬件完成的是“火山真实 smoke”，可以满足本 Issue 的 RTC/Agent/TTS 验收；实体硬件的麦克风、扬声器、固件及 MQTT 命令回包仍属于真机验收边界。

## Agent Forward SSE 首包延迟修复（2026-07-10）

- 真实任务 `task_7409b1cc5c194cf695431bad7aa7929c` 证明 Agent 在 `0.52～1.05s` 已生成 opener，但火山第一条 Agent 字幕要等 `3.46～4.83s`；HotGo access duration 与 Agent `stream.done`、第一条 Agent 字幕时间贴合。
- 根因是 `internal/logic/mojing/rtc.AgentForward` 已逐块读取 Agent SSE，但 `internal/router/mojing.go` 只执行 `r.Response.Write(chunk)`。GoFrame `Write` 写入内部 response buffer；未调用 `r.Response.Flush()` 时，opener 会被压到完整主回复结束才发送。
- 旧 Java `AppAgentForwardController` 每读一行都执行 `writer.flush()` 和 `response.flushBuffer()`；HotGo 普通聊天 SSE 路由也已有 `Write + Flush` 正确实现。
- 已新增路由级回归测试：上游 Agent 发 opener 后阻塞主回复，客户端必须在上游完成前收到 opener。修复前测试稳定失败，增加每 chunk `Response.Flush()` 后通过，并能继续读完整 SSE。
- Mojing 定向 Go 回归和 Linux amd64 构建通过；未修改 `mojing_agent` 代码。
- 新镜像 `hotgo:rtc-sse-flush-20260710-1223` 已部署到 `test/hotgo-api`，digest `sha256:1e1df15d2fc8178f782727a9df7f12fd519738413fc4f3463215dbbb9c679b4e`，Pod `2/2 Running`、restart `0`、公网及 HTTPS `/ready=true`。
- 部署后通过隔离 acceptance 身份请求公网 HTTPS Agent Forward：HTTP 200，首字节 `0.635s`，完整响应 `6.333s`。首包与整段完成时间已经分离，不再等待整段 Agent 流结束。
- 仍需用户在现有真实火山房间再说一句，补充修复后的 `thinking -> 第一条 Agent 字幕` 最终人工时间证据。

## Blocked by

- [03-device-token-hardware-api-auth.md](./03-device-token-hardware-api-auth.md)
- [05-device-activation-bind-gate.md](./05-device-activation-bind-gate.md)
- [06-mqtt-backend-identity-lease-subscriber.md](./06-mqtt-backend-identity-lease-subscriber.md)
