# 设备注册与 Baidu IoT 凭证分配

Status: ready-for-human
Type: AFK
User stories covered: 1-8, 51, 58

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

实现硬件从 HotGo 注册并获得设备身份与 Baidu IoT MQTT 凭证的完整路径。硬件携带注册密钥、硬件指纹、公钥或等价身份材料进入 HotGo；HotGo 按硬件指纹和设备编码幂等创建或复用设备档案，必要时调用 Baidu IoT OpenAPI 创建 IoT 设备，保存 MQTT 凭证引用，并返回硬件连接 MQTT 所需的 broker、端口、TLS、region、DeviceKey 和 topic 信息。

这个切片只完成“设备身份和 MQTT 凭证分配”，不把设备推进最终 `activated`，也不负责 License 激活、App 用户绑定和用户 WiFi 配网状态确认。这里的 provisioning 指 Baidu IoT 设备 provisioning；App/硬件本地 WiFi 配网和 HotGo 配网会话归属 [02a-device-network-provisioning-session.md](./02a-device-network-provisioning-session.md)。

## Acceptance criteria

- [x] 注册请求必须校验设备注册密钥或更强等价凭证，错误密钥不能创建设备。
- [x] 注册流程按硬件指纹和设备编码幂等；重复请求返回已有设备和凭证信息，不创建重复设备。
- [x] 新设备注册时保存硬件指纹、公钥或等价硬件凭证材料，并设置生命周期为 `registered`。
- [x] Baidu IoT OpenAPI provider 能创建或复用 IoT 设备，并把 MQTT DeviceKey、secret 引用、broker、port、region、provider 状态写入 HotGo。
- [x] provider 调用失败时，设备必须停留在 `provisioning`，不能被错误推进为 `registered` 或 `activated`；失败原因可查询、可重试、可追踪。
- [x] 注册响应不泄露不该暴露的内部 secret 存储细节；硬件确需拿到的连接凭证必须按安全策略返回。
- [x] 测试覆盖首次注册、幂等重试、错误注册密钥、重复硬件指纹、缺少必填硬件身份、Baidu IoT 成功、Baidu IoT 超时和 provider 错误。
- [x] 真实 provider smoke 能证明 HotGo 可用旧后端迁移来的 Baidu IoT 配置创建或复用设备；无法跑真实 provider 时必须记录阻塞原因。
- [x] `/ready` 中 Baidu IoT 配置状态与此注册路径一致，不能出现 readiness 为 `ok` 但注册实际缺少 provider 的矛盾。

## Implementation evidence

- 2026-07-08 已实现注册策略：从 `mojing.deviceRegistration` 读取注册密钥、编码策略和设备 token TTL。
- `RegisterDevice` 现在要求注册密钥和硬件指纹；错误密钥在创建设备前被拒绝。
- 设备按规范化硬件指纹 hash 优先幂等复用；注册时保存 `hardware_fingerprint_hint`、`hardware_fingerprint_hash`、`hardware_public_key`。
- 注册成功保持 `lifecycle_status = registered`，不自动推进 `activated`。
- 已新增 Baidu IoT provisioning 领域端口 `BaiduProvisioner`，测试中用 fake provider 覆盖成功、超时/失败和幂等重试。
- 真实运行配置 `config.yaml` 已启用 `baiduIotOpenApi`；注册请求不再允许显式提交 MQTT credential 绕过 provider。如果进程未装配真实 provider，会返回 `BAIDU_IOT_PROVIDER_NOT_CONFIGURED`。
- 内部注册路由：`POST /internal/devices/register`。
- 2026-07-10 新增生产 `internal/adapter/baiduiot`，使用 BCE Auth v1 创建 IoT Core 设备；同名设备已存在时重置 Secret，返回一次性 MQTT 凭证。
- 生产启动已装配 provider，`/ready` 已同时检查配置和 provider 装配。
- 设备初始写入 `provisioning`，只有 provider 和后续本地写入全部成功后才标记 `registered`；provider 失败测试已断言中间态不会被写成已注册。

## Real acceptance

config:

- `server/manifest/config/config.yaml`
- `config_section: mojing.deviceRegistration + mojing.baiduIotOpenApi + mojing.deviceMqtt`

tests:

```bash
cd /Volumes/tiancai/魔镜重构/hotgo/server
go test -count=1 ./internal/logic/mojing/device
```

real_http_smoke:

- 真实 provider smoke 用现行 `config.yaml` 创建并删除临时 Baidu IoT 设备，证明 AK/SK、IoTCore、模板和 BCE 签名可用。
- 公网 HotGo 部署镜像 `hotgo:baidu-provider-20260710-1323`，`/ready` 返回 `ready=true` 且 `checks.baidu_iot.status=ok`。
- 新模拟设备通过真实 TCP `set_wifi` 后调用公网 `POST /internal/devices/register`；请求不提交 MQTT credential。
- 响应：设备 `7630866d-f723-4f4f-bd2f-dd7147632333` / `MJ010AA3D4`，`lifecycle_state=registered`、`mqtt_assigned=true`、`device_auth_present=true`。
- DB：真实 PostgreSQL 写入一条有效 `baidu-iot` MQTT 凭证和一枚有效设备 Token；Pairing Session 进入 `device_registered`。

known_gaps:

- 本 issue 的 provider、readiness 和注册中间态缺口已关闭。
- 实际 MQTT broker 连接、`status` 上报和会话推进 `mqtt_online` 属于下一验收阶段，不在本 issue 中冒充为已完成。

capacity:

- 注册是低频设备生命周期写入；指纹 hash 查询避免重复设备膨胀。Baidu 调用已有超时，同名设备通过 Secret 重置支持失败后重试交付；更细粒度的退避和限流可在观察真实调用量后再补充。

## Blocked by

- [01-hardware-config-readiness.md](./01-hardware-config-readiness.md)

## Related

- [02a-device-network-provisioning-session.md](./02a-device-network-provisioning-session.md)
