# 用户配网会话与状态确认

Status: ready-for-human
Type: AFK
User stories covered: 61-65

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

补齐用户配网的 HotGo 侧闭环。App 用户扫码或进入配网流程时，HotGo 创建短期配网会话并签发 pairing token；App 通过 BLE、AP、扫码或其他本地链路把 WiFi 凭据和 pairing token 下发给硬件。HotGo 不接收、不保存、不打印 WiFi SSID 或 WiFi 密码。

硬件联网后调用 HotGo 注册接口时携带 pairing token 或 session id。HotGo 把本次设备注册、MQTT 凭证分配、设备激活、用户绑定和 MQTT 上线证据归因到这条配网会话，并向 App 提供可轮询的配网状态。旧后端的 `/provisioning/status` 只通过绑定关系和 MQTT 时间推断成功；HotGo 需要把这个能力升级成显式状态机，避免历史绑定或旧 MQTT 消息误判本次配网成功。

本 issue 不实现硬件 BLE/AP/热点配网本身，也不替代 Baidu IoT 设备 provisioning。Baidu IoT 设备创建和 MQTT 凭证分配仍归属 [02-device-registration-baidu-iot-provisioning.md](./02-device-registration-baidu-iot-provisioning.md)。

术语边界：

- `registration_secret`：设备注册准入凭证，来自 HotGo 运行配置或生产 secret。它证明硬件/固件批次被允许注册，不能证明“属于哪个用户的哪次配网”。
- `pairing_token`：HotGo 每次配网会话签发的短期 token。它证明本次硬件注册属于当前 App 用户发起的本次配网。
- `hardware_public_key` / `public_key`：设备注册时提交给 HotGo 的硬件公钥或等价身份材料。HotGo 保存它用于后续设备身份校验、token 签发或凭证轮换；不表示 HotGo 在出厂时已经预置每台设备的公钥。

## Flow

```mermaid
flowchart TD
    A["状态 pending<br/>步骤: App 创建配网会话<br/>作用: 锁定发起用户、扫码设备和过期时间"] -->|返回 pairing token| B["状态 wifi_sent<br/>步骤: App 本地下发 WiFi 和 pairing token<br/>作用: 只标记已交付硬件, HotGo 不保存 WiFi"]
    B -->|硬件连上 WiFi 并注册| C["状态 device_registered<br/>步骤: 硬件带回 pairing token<br/>作用: 关联本次 session 和 device_id"]
    C -->|Baidu IoT 凭证已分配| D["状态 mqtt_credential_ready<br/>步骤: 返回 MQTT 凭证和 device_token<br/>作用: 设备具备连接 broker 和访问硬件 API 的身份"]
    D -->|收到本次会话后的 online/status| E["状态 mqtt_online<br/>步骤: 设备连接 MQTT 并上报<br/>作用: 证明设备不是历史在线, 是本次配网后可达"]
    D -->|License provider 成功并通过激活策略| F["状态 activated<br/>步骤: License 和激活门禁完成<br/>作用: lifecycle 可以从 registered 进入 activated"]
    E --> G{"成功条件是否齐全?"}
    F --> G
    G -- "缺 activated、bound 或 mqtt_online" --> H["状态 waiting_evidence<br/>步骤: 继续轮询或等待回包<br/>作用: 避免用历史绑定或历史 MQTT 消息误判成功"]
    H --> G
    F -->|App 用户绑定成功| I["状态 bound<br/>步骤: 建立用户设备关系<br/>作用: owner 明确, 配网归属到发起用户"]
    I --> G
    G -- "device_registered + mqtt_online + activated + bound" --> J["状态 success<br/>步骤: 配网完成<br/>作用: App 可以进入设备首页和后续控制"]
    A -->|用户取消| K["状态 cancelled<br/>作用: session 关闭, pairing token 不再可用"]
    B -->|超时未注册| L["状态 timeout<br/>作用: 提醒用户检查 WiFi 或重试配网"]
    C -->|token 错误、跨用户、设备冲突或 provider 失败不可恢复| M["状态 failed<br/>作用: 返回稳定错误码和 trace id 供客服/运维排查"]
    H -->|超过会话有效期| L
```

## Acceptance criteria

- [x] App 鉴权后可以创建配网会话，响应包含 `pairing_session_id`、一次性或短期 `pairing_token`、`expires_at` 和状态。
- [x] 配网会话记录发起用户、可选扫码设备编码、会话状态、过期时间、trace id 和失败原因；不记录 WiFi SSID、WiFi 密码或等价家庭网络凭据。
- [x] 硬件注册接口能接收 pairing token；合法 token 把注册设备关联到会话，错误、过期、已使用、跨用户轮询返回稳定错误码。
- [x] 配网状态机表达 `pending`、`wifi_sent`、`device_registered`、`mqtt_online`、`activated`、`bound`、`success`、`timeout`、`cancelled`、`failed`。
- [x] 配网成功必须同时满足本次会话关联设备、设备达到激活策略、用户绑定完成、MQTT online 或本次会话开始后的 MQTT 消息证据；不能使用会话开始前的历史绑定或历史 MQTT 消息误判成功。
- [x] 已注册设备重新配网时，能创建新的配网会话并刷新本次绑定/上线证据；被他人活跃绑定的设备必须走绑定冲突，不允许静默转移 owner。
- [x] App 可轮询配网状态；响应包含状态、关联设备、过期时间、错误码/错误信息，不包含 pairing token 或 WiFi secret。
- [x] 会话取消、超时和失败可以被查询；惰性查询会把过期非终态会话推进为 `timeout`，且终态不被覆盖。
- [x] 测试覆盖创建会话、WiFi sent 不泄密、过期 token、重复 token、跨用户轮询、历史 MQTT 证据不算成功、取消、超时和成功闭环；设备不匹配可在后续真实硬件二维码/扫码设备码策略落定后补专项测试。
- [x] 真实 smoke 使用 HotGo 原生启动和 `config.yaml` 配置：App 创建配网会话，硬件或代表性模拟设备带 pairing token 注册，HotGo DB 中能看到会话、设备、绑定、MQTT 状态和最终配网状态；本轮使用空白模拟设备完成全链路。

## 2026-07-10 真实闭环证据

- Pairing Session `2a069430-8157-456e-bc40-0e1d35c79ba7` 使用模拟设备 `MJF9C28569` 在未过期窗口内完成 TCP WiFi 材料交付、设备注册、真实 MQTT 上线、License/设备激活和原发起用户绑定。
- 最终 `status=success`，五个阶段时间均非空，DB 有唯一活跃 owner；另一用户抢绑被 `DEVICE_BOUND_CONFLICT` 拒绝。

## Legacy reference

- 旧后端 `/provisioning/status`：`/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/controller/app/provisioning/AppProvisioningController.java`
- 旧后端配网状态推断：`/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/service/provisioning/ProvisioningStatusServiceImpl.java`
- 旧后端硬件联网后绑定入口：`/Volumes/tiancai/魔镜重构/mojing-project/ruoyi-vue-pro/yudao-module-mojing/src/main/java/cn/iocoder/yudao/module/mojing/controller/app/hardware/AppHardwareController.java`

## Blocked by

- [01-hardware-config-readiness.md](./01-hardware-config-readiness.md)
- [02-device-registration-baidu-iot-provisioning.md](./02-device-registration-baidu-iot-provisioning.md)

## Related

- [03-device-token-hardware-api-auth.md](./03-device-token-hardware-api-auth.md)
- [05-device-activation-bind-gate.md](./05-device-activation-bind-gate.md)
- [07-mqtt-inbound-state-response-router.md](./07-mqtt-inbound-state-response-router.md)
- [11-end-to-end-hardware-smoke-db-cleanup.md](./11-end-to-end-hardware-smoke-db-cleanup.md)

## Implementation evidence

- 2026-07-08 新增 `backend.device_pairing_sessions` schema，由 `mojingdb.EnsureSchema` 负责创建和 readiness 判断。
- 新增 App 配网接口契约和薄 controller：
  - `POST /api/mojing/device-pairing/sessions`
  - `POST /api/mojing/device-pairing/sessions/{pairing_session_id}/wifi-sent`
  - `POST /api/mojing/device-pairing/sessions/{pairing_session_id}/cancel`
  - `GET /api/mojing/device-pairing/sessions/{pairing_session_id}`
- `RegisterDevice` 接收 `pairing_token` / `pairing_session_id`，合法 token 在注册成功后写回 `device_id`、`device_registered_at` 和 `device_registered` 状态。
- `MQTTPresence` / `MQTTState`、`ActivateDevice`、`BindDevice` 分别回填 `mqtt_online_at`、`activated_at`、`bound_at`；刷新函数只有在 `device_registered + mqtt_online + activated + bound` 全部具备时置 `success`。
- `ConfirmPairingWiFiSent` 忽略请求体里的 WiFi 字段，只记录 `wifi_sent_at`；状态响应不返回 WiFi 信息和 pairing token。

## Real acceptance

config:

- `server/manifest/config/config.yaml`
- `config_section: mojing.deviceRegistration + mojing.deviceLicense + mojing.deviceMqtt`

tests:

```bash
cd /Volumes/tiancai/魔镜重构/hotgo/server
go test -count=1 ./internal/logic/mojing/device
go test -count=1 ./internal/logic/mojing/device ./internal/logic/mojing/license ./internal/router ./internal/model/mojingconfig ./internal/logic/mojinghealth
```

ready:

- HotGo 原生启动后 `/ready` 返回 `ready=true`，且 `device_registration=ok`、`device_license=ok`、`device_mqtt=ok`、`db=ok`、`redis=ok`。

known_gaps:

- 02a 本轮以 service/API 编译和真实 DB TDD 为主；真实 App HTTP 创建配网会话 + 真实硬件 BLE/AP 下发 WiFi 不在 HotGo 后端可单独完成的范围内。
- “扫码设备码与 token 设备不匹配”的专项校验需要等 App 扫码字段/硬件二维码 payload 最终形态确定后补充。
