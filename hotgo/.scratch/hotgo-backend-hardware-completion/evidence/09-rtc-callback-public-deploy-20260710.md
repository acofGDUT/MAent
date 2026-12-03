# Issue 09 RTC Callback 公网部署验收证据

Date: 2026-07-10
Status: real-volc-browser-voice-verified, physical-hardware-pending

## 本轮范围

- 补齐 HotGo 火山 RTC 状态、字幕和 Function Calling callback handler。
- 使用 `room_id` 关联 `device_id`、`task_id` 和绑定用户。
- 验证 callback 签名，不将签名存入证据 payload。
- 持久化 `backend.device_rtc_callback_events`，支持 payload 幂等去重和 room 最后 callback 摘要查询。
- 在 `StartVoiceChat` 前先落 room `pending` 映射，避免火山即时 `taskStart` 回调找不到 room。

## 代码验证

```text
go test -count=1 ./internal/logic/mojing/... ./internal/logic/mojinghealth ./internal/model/mojingconfig ./internal/router ./internal/cmd
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o /tmp/hotgo-rtc-callback-linux-amd64 main.go
```

结果：Mojing 定向回归全部通过；Linux amd64 产物为 x86-64 静态 ELF。

TDD 行为覆盖：

- 正确签名的 `conv` 状态回调落库。
- `subv` 字幕解包后保留文本和说话人。
- Function Calling 按 room/task 校验并保留结构化工具调用。
- 错误签名拒绝且不留证据。
- 重试同一 payload 只保留一条证据。
- `StartVoiceChat` 同步立即 callback 时 room 映射已存在。

## 镜像与 VKE

```text
image: agentv1n8nworkflow-cn-guangzhou.cr.volces.com/mojing2.0/hotgo:rtc-callback-20260710-1105
digest: sha256:9583f587920ea52e8604eb6680c367c31b18d7baee835b1e595121855d52449c
deployment: test/hotgo-api
service: test/hotgo-api LoadBalancer
external_ip: 118.145.191.187
pod: 2/2 Running
```

VKE 节点无法拉取 Docker Hub Redis；将 `redis:7.2-alpine` amd64 镜像复制到现有火山仓库后 rollout 成功。Redis 作为 test 环境的 Pod sidecar，不公网暴露。

Dockerfile 已改为只将无密钥的 `config.example.yaml` 内置为默认配置，`.dockerignore` 排除真实 `manifest/config/config.yaml`。镜像内配置安全检查 `embedded_config_sanitized=yes`；VKE 运行配置继续由 `hotgo-runtime-config` Secret 挂载覆盖。

切换到最终 `1105` 镜像后再次验证：

```text
callback_http=200
agent_forward_http=200
agent_forward_done=1
status|finalImageSmoke|trace-final-image-callback|signature_valid=true
```

`GET http://118.145.191.187/ready` 返回 `ready=true`，`db`、`redis`、`device_mqtt`、`device_mqtt_publisher`、`device_mqtt_subscriber`、`baidu_iot`、`volc_rtc`、`volc_tos` 均为 `ok`。

## 公网 callback 证据

验收 room：

```text
room_id: OPUSRoom3e1dceb6bbe8
task_id: task_fa3d7e7cc6e94f32866501053468e0ac
```

三类 callback 均经 `http://118.145.191.187` 公网 LoadBalancer 返回 HTTP 200，DB 证据：

```text
status|publicCallbackSmoke|trace-public-rtc-status-smoke|signature_valid=true
subtitle|subtitle|trace-public-rtc-subtitle-smoke|signature_valid=true
function_call|tool_calls|trace-public-rtc-fc-smoke|signature_valid=true
```

callback 签名保存在 VKE Secret，未写入本文档、日志或 DB payload。

## 公网 Agent Forward 证据

```text
POST http://118.145.191.187/app-api/agent/forward/v1/chat/completions
trace_id: trace-public-rtc-agent-forward
HTTP: 200
SSE bytes: 2393
terminal event: data: [DONE]
assistant text prefix: 我收到啦。
```

证明公网 `custom-llm-url -> HotGo AgentForward -> Mojing Agent /agent/ingress -> SSE` 已闭环。

## 尚未完成的真机边界

- 当前 HotGo DB 没有可用于验收的在线真机。
- `MJRT20260708150349` 至 `MJRT20260708150529` 均为 `registered`，无绑定、无 MQTT 在线和最近消息。
- 当前 online 记录均为 TDD/smoke/acceptance 数据，不能当作真机证据。
- 需要一台完成 HotGo 激活和用户绑定、当前 MQTT 在线的真实硬件，实际进房、发声并接收 TTS。

## CustomLLM HTTPS 根因与修复

真实浏览器首次发声任务：

```text
task_id: task_aa58149b091b42178338d80cdd33a6b6
callback: listening -> user subtitle -> thinking -> interrupted
HotGo Agent Forward access: none
Agent ingress: none
StartVoiceChat LLMConfig.Url: http://118.145.191.187/app-api/agent/forward/v1/chat/completions
```

同一浏览器、房间、设备、Agent 和 HotGo 路由只将 CustomLLM URL 改为 HTTPS 后，真实成功任务：

```text
task_id: task_da83f832fffb481f80e0fadbe15ff3b4
room_id: OPUSRoom3e1dceb6bbe8
ASR user subtitle: received
HotGo Agent Forward: HTTP 200, duration about 5.7s
Agent ingress: queued, surface=device, LLM stream completed
callback: listening -> user subtitle -> thinking -> agent subtitles -> answering -> answerFinish
browser TTS: remote audio muted=false, paused=false, readyState=4, currentTime advanced
```

因此“说话没反应”不是浏览器入房、麦克风发布、ASR 或 callback 故障，而是火山 CustomLLM 对裸 HTTP Agent Forward 地址未发起请求。HotGo 已新增 `mojing.volcRtc.agentForwardPublicUrl` 独立完整 URL，且 readiness 强制其为 HTTPS。

## 新镜像与当前人工复验入口

```text
image: agentv1n8nworkflow-cn-guangzhou.cr.volces.com/mojing2.0/hotgo:rtc-https-20260710-1156
digest: sha256:ac11c24f7cbc47ac55ed222b2931be1d74ad51e9f46297572acff2401654f958
deployment: test/hotgo-api
pod: hotgo-api-698d99b74-xc2xv, 2/2 Running, restart=0
external_ip: 118.145.191.187
ready: true
```

当前 VKE Secret 的公开 URL 边界：

```text
public.baseUrl: http://118.145.191.187
firmware.publicServerBaseUrl: http://118.145.191.187
volcRtc.callbackBaseUrl: http://118.145.191.187/app-api/volc/callback
volcRtc.agentForwardPublicUrl: 独立 HTTPS 完整 URL
```

人工复验页面已预先入房：

```text
page: http://127.0.0.1:3001/
task_id: task_f202a879fc554d5387d5de513fad64c2
room_id: OPUSRoom3e1dceb6bbe8
start_status: started
```

DB 中该任务的 StartVoiceChat 请求已确认：LLM URL 为新 HTTPS 完整入口，状态/字幕 callback 指向公网 HotGo，Function Calling 指向同一 room 的 `/fc` 路由。

当前 HTTPS 入口是验收期临时隧道，依赖本机隧道进程；它证明代码和真实链路可用，但不能代替生产稳定域名、证书或 Ingress。

## SSE 首包延迟回归与部署修复

修复前真实任务 `task_7409b1cc5c194cf695431bad7aa7929c` 的多轮证据：

```text
Agent opener ready: 0.52s to 1.05s after Agent ingress
thinking -> first Agent subtitle: 3.46s to 4.83s
opener buffered behind main reply: about 2.3s to 3.7s
HotGo complete -> first Agent subtitle: about 0.09s to 0.20s
```

代码根因：

```text
RTC logic: reads Agent response incrementally and invokes write(chunk)
HotGo route before fix: Response.Write(chunk), without Response.Flush()
GoFrame behavior: Write appends to response buffer; Flush sends and clears it
old Java behavior: writer.flush() + response.flushBuffer() for every SSE line
```

TDD：

```text
RED: TestAgentForwardDeliversFirstSSEChunkBeforeUpstreamCompletes
     first SSE chunk was buffered until the upstream response completed
GREEN: add Response.Flush() after each Agent Forward chunk
       first opener line arrives while upstream main reply is still blocked
```

验证与部署：

```text
go test -count=1 ./internal/logic/mojing/... ./internal/logic/mojinghealth ./internal/model/mojingconfig ./internal/router ./internal/cmd
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build: passed
image: agentv1n8nworkflow-cn-guangzhou.cr.volces.com/mojing2.0/hotgo:rtc-sse-flush-20260710-1223
digest: sha256:1e1df15d2fc8178f782727a9df7f12fd519738413fc4f3463215dbbb9c679b4e
pod: hotgo-api-b47d46848-m29nz, 2/2 Running, restart=0
public ready: true
HTTPS ready: true
```

部署后隔离 acceptance 请求：

```text
HTTP: 200
time_starttransfer: 0.635s
time_total: 6.333s
Agent first_delta: 0.788s
Agent opener.sent: 0.870s
Agent stream.done: 5.628s
```

该证据证明公网 HotGo 已在 Agent 完整响应前开始发送 HTTP/SSE；真实火山房间的修复后口播时延仍等待用户再发一轮语音补证。

## 容量边界

callback 表已有 room/device/trace 索引和 payload 幂等唯一索引。百万用户长期保留所有中间字幕会无界增长；进入生产大规模前需要配置保留期并按时间清理/分区。该项不阻塞当前 test 环境真机 smoke。
