# Pairing Session 测试7天、生产30分钟验收留痕

## 一、结论

- 代码默认 `pairingSessionTtlSeconds=1800`，即生产默认30分钟。
- VKE `test/hotgo-api` 的 `hotgo-runtime-config` 显式配置 `604800`，即7天。
- 公网创建 Session 的实际剩余 TTL 为约604800秒。
- 同一 Session 已真实推进 `wifi_sent -> device_registered -> mqtt_online -> activated -> bound -> success`。

## 二、代码与配置

| 项目 | 实际值 |
|---|---|
| 配置键 | `mojing.deviceRegistration.pairingSessionTtlSeconds` |
| 未配置默认值 | `1800` 秒 |
| `config.example.yaml` | `1800` 秒 |
| VKE `hotgo-runtime-config` | `604800` 秒 |
| 测试镜像 | `agentv1n8nworkflow-cn-guangzhou.cr.volces.com/mojing2.0/hotgo:pairing-ttl-20260711-1755` |
| 镜像 digest | `sha256:01ea70af2392918dd22521e5233f5229b9ac7caf4d5c4dd807719bf4bf7d5efe` |
| Deployment | `test/hotgo-api` |

## 三、本地回归

```text
go test -count=1 ./internal/model/mojingconfig ./internal/logic/mojing/device
```

结果：两个包全部通过。Pairing 创建测试校验未覆盖配置时的默认 TTL 位于29～31分钟之间。

## 四、公网真实闭环

| 项目 | 实际值 |
|---|---|
| Pairing Session ID | `9634d097-2207-41e5-8abb-e1babcb29e9e` |
| 模拟设备 ID | `4f1d90c5-11b0-497e-8110-d64ca8589378` |
| 创建时间 | `2026-07-11T17:57:40+08:00` |
| 过期时间 | `2026-07-18T17:57:40.598456+08:00` |
| 最终状态 | `success` |

真实阶段时间：

| 阶段 | 数据库时间 |
|---|---|
| WiFi 本地交付 | `2026-07-11T17:57:40.964857+08:00` |
| 设备注册 | `2026-07-11T17:58:18.452641+08:00` |
| MQTT 上线 | `2026-07-11T17:58:18.798958+08:00` |
| License / 激活 | `2026-07-11T17:58:23.075093+08:00` |
| 用户绑定 | `2026-07-11T17:58:23.271351+08:00` |
| 配网完成 | `2026-07-11T17:58:23.272343+08:00` |

本轮使用真实公网 HotGo、真实 PostgreSQL、真实百度 MQTT 和真实 License provider。第一次调试命令误将设备内部注册接口写成 `/api/internal/devices/register`，得到 HTTP 404；修正为协议中的 `/internal/devices/register` 后完整闭环成功，该404不属于服务故障。
