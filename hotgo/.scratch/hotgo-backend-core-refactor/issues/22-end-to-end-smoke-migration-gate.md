# 端到端冒烟与迁移准入闭环

Status: ready-for-agent
Type: AFK
User stories covered: 核心全链路

## 测试验收规范

- [ ] 本 issue 完成前必须遵守 [08-测试验收与配置设计规范.md](/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/08-测试验收与配置设计规范.md)。
- [ ] 不得使用环境变量、standalone helper 或仅单测替代真实验收；凡涉及 HTTP/API/外部依赖，必须提供配置文件驱动的 HotGo 原生启动、`/ready` 依赖状态、HTTP 验收和 evidence。

## What to build

建立 HotGo 后端本体重构的端到端冒烟和迁移准入：覆盖 App 登录、我的魔镜、聊天 SSE、Agent 拍照、MQTT 回包、长期图片 URL、消息同步、Centrifuge 提醒、任务投影、外部服务结果读取、固件/License/Admin 排查入口。完成后，重构不是靠单元测试拼凑，而是有一条能证明核心链路可运行的准入路径。

## Acceptance criteria

- [ ] 冒烟和准入必须覆盖并检查 HotGo 后端规范 `00` 到 `10` 的关键约束，尤其是 App/admin 用户隔离、设备生命周期/运行态分离、长期图片 URL、主聊天 SSE、Centrifuge 只做提醒、外部服务不直连表、Admin 审计、`trace_id` 和配置驱动真实验收。
- [ ] 冒烟脚本或测试文档覆盖 App 登录到我的魔镜查询。
- [ ] 冒烟覆盖聊天 SSE、Agent 触发拍照、MQTT 回包、长期图片 URL 和最终消息同步。
- [ ] 冒烟覆盖 Centrifuge 提醒后通过 REST 同步拿权威数据。
- [ ] 冒烟覆盖 Kafka 任务投影、通知生成和外部服务结果入口读取。
- [ ] 冒烟覆盖至少一个外部服务具体代理结果。
- [ ] 冒烟覆盖固件、License 和 Admin 排查入口的最小验证。
- [ ] 准入结果能输出失败点、`trace_id` 和相关业务 ID。

## Blocked by

- [09-hardware-dialogue-frontend-visible.md](./09-hardware-dialogue-frontend-visible.md)
- [10-centrifuge-realtime-reminders.md](./10-centrifuge-realtime-reminders.md)
- [14-deepresearch-report-proxy.md](./14-deepresearch-report-proxy.md)
- [15-skindiary-result-proxy.md](./15-skindiary-result-proxy.md)
- [16-skinphotoprocessor-image-proxy.md](./16-skinphotoprocessor-image-proxy.md)
- [17-skinprocessor-analysis-proxy.md](./17-skinprocessor-analysis-proxy.md)
- [18-skinvault-proxy.md](./18-skinvault-proxy.md)
- [19-firmware-ota.md](./19-firmware-ota.md)
- [20-device-license.md](./20-device-license.md)
- [21-admin-audit-ops-entry.md](./21-admin-audit-ops-entry.md)
