# 凭证异常检测、安全撤销与替换：开源框架一手资料结论

> 目标：明确每个框架在 `检测 → 决策 → 隔离 → 撤销 → 轮换 → 加密暂存 → 设备证明 → 交付 → 确认` 中负责什么、不能负责什么。本文只引用项目或云厂商官方资料。

## 1. 结论

不能选择一个框架包办整条链路，建议拆成四个平面：

- **OpenSearch**：收集不含原始凭证的安全事件，执行确定性规则、异常评分和告警。
- **Apache APISIX**：对 HTTP 请求快速限流或隔离，只负责入口止血。
- **OpenBao**：加密保护百度重置后、尚未安全交付给设备的新凭证。
- **HotGo Security Responder**：唯一处置控制面，负责风险决策、状态机、撤销、调用百度轮换、设备私钥证明、加密交付和恢复确认。

其中，**MQTT Secret 的真正撤销与替换只能由 HotGo 调用百度 IoT API 完成**；OpenBao 的 Transit key rotation 只是用于轮换“保护密文的主密钥”，不能让旧 MQTT Secret 失效。

## 2. 框架责任矩阵

| 阶段 | 负责组件 | 负责什么 | 明确不负责什么 |
| --- | --- | --- | --- |
| 检测 | OpenSearch Security Analytics | 对规范化日志运行规则，产生 finding 和 alert；用于识别非预期 ClientID、同设备多来源、已撤销凭证重试、连续鉴权失败等确定性事件 | 不签发、撤销或保存 Device Token/MQTT Secret |
| 异常补充 | OpenSearch Anomaly Detection | 使用 RCF 对设备调用量、费用、流量、失败率等时间序列做近实时异常评分 | 无监督异常不等于攻击，不应单独触发不可逆密钥轮换 |
| 决策触发 | OpenSearch Alerting | 条件满足后通过 custom webhook 发送只含事件标识和证据摘要的告警 | 不是轮换事务协调器，不应持有百度 AK/SK 或长期高权限处置密钥 |
| HTTP 隔离 | APISIX | `limit-count` 限速；`consumer-restriction` 按认证后的 Consumer 允许/拒绝；`ip-restriction` 按 IP/CIDR 阻断 | 看不到绕过 HTTP 网关、直接连接百度 Broker 的 MQTT 流量；限流不会使源凭证失效 |
| 风险决策 | HotGo Responder | 将规则证据、异常评分、设备状态和费用影响合并，判断观察、限流、人工确认或自动撤销 | 不把单一模型分数直接当作“已泄露” |
| 撤销与轮换 | HotGo Responder | 撤销 HotGo Device Token；调用百度 IoT 重置 MQTT Secret；维护幂等事件和凭证版本 | OpenSearch、APISIX、OpenBao 均不能代替源系统执行撤销 |
| 加密暂存 | OpenBao Transit（首选） | 新 MQTT Secret 产生后立即加密；HotGo 只保存 ciphertext、incident_id、device_id、target_version；Transit 不保存业务数据 | 不负责设备身份验证；Transit 主密钥轮换不是 MQTT Secret 轮换 |
| 暂存备选 | OpenBao KV v2 | 在严格 ACL 下保存短期凭证，使用版本和 CAS 防止并发任务覆盖 | 普通 delete 是可恢复的软删除；确认成功后必须 destroy 才永久删除对应版本 |
| 设备证明 | HotGo | 下发一次性 nonce，由设备用已绑定私钥签名；验证 timestamp、nonce、incident_id 和 target_version | OpenSearch、APISIX、OpenBao 都不证明“当前调用者持有该设备私钥” |
| 加密交付 | HotGo | 私钥证明通过后，用设备加密公钥封装新 Device Token 和 MQTT Secret；限制目标版本和重试窗口 | OpenBao 只保护服务端暂存；没有设备认证集成时，不能直接代替设备凭证信封 |
| 生效确认 | HotGo + 百度日志回流 | 验证设备签名 ACK，并看到预期 ClientID 在重置时间之后成功连接；再解除隔离并清理暂存密文 | 不能仅以百度重置接口返回 200 作为设备已经恢复的证据 |

## 3. 官方资料证明了什么

### 3.1 OpenSearch：能发现和告警，不能直接撤销

- [Security Analytics](https://docs.opensearch.org/latest/security-analytics/) 是 SIEM 能力，Detector 对已摄入日志运行安全规则并形成 finding；Detector 可配置 trigger 产生 alert。
- [Security Analytics Detector](https://docs.opensearch.org/latest/security-analytics/sec-analytics-config/detectors-config/) 支持数据源、字段映射、规则、运行周期和告警触发条件，因此适合承载 HotGo 的确定性凭证滥用规则。
- [Anomaly Detection](https://docs.opensearch.org/latest/observing-your-data/ad/index/) 使用无监督 RCF，在近实时数据中输出 anomaly grade 和 confidence。它适合发现调用量/费用偏离，但官方定义本身只是“异常”，不是攻击结论。
- [Alerting Actions](https://docs.opensearch.org/latest/observing-your-data/alerting/actions/) 可以通过 custom webhook 发送 JSON。因此推荐把安全事件交给 HotGo Responder，而不是让 OpenSearch直接调用多个撤销接口。
- [Notifications](https://docs.opensearch.org/latest/observing-your-data/notifications/index/) 明确提醒 custom webhook Header 中的认证信息以明文存放在 OpenSearch 集群内。因此 webhook 不应配置长期高权限轮换凭证；应使用内网事件入口、短期身份或事件总线。

设计边界：Security Analytics 的规则命中可以作为高置信证据；Anomaly Detection 只增加风险分。最终是否执行不可逆撤销，由 HotGo Responder 的确定性策略决定。

### 3.2 APISIX：能限流和拒绝 HTTP，不能撤销 MQTT Secret

- [limit-count](https://apisix.apache.org/docs/apisix/plugins/limit-count/) 使用固定窗口限制请求数，超限后拒绝请求；计数可使用 Redis/Redis Cluster 在多节点共享。
- [consumer-restriction](https://apisix.apache.org/docs/apisix/plugins/consumer-restriction/) 可按认证后的 Consumer 名称、Route、Service 或 Consumer Group 使用允许/拒绝列表，但官方明确要求配合认证插件。
- [ip-restriction](https://apisix.apache.org/docs/apisix/plugins/ip-restriction/) 可按 IP 或 CIDR 做 allowlist/denylist。
- [key-auth](https://apisix.apache.org/docs/apisix/plugins/key-auth/) 可隐藏认证字段，避免继续传给上游；但这不等于 HotGo 当前的 Device Token 会自动成为 APISIX Consumer，需要额外完成身份映射或自定义插件集成。

设计边界：APISIX 是“快速止血执行面”。即使 APISIX 已拒绝 HTTP，泄露的 Device Token 仍应在 HotGo 源系统中撤销；泄露的 MQTT Secret 仍可直连百度 Broker，必须在百度 IoT 源系统中重置。

### 3.3 OpenBao：能保护待交付的新 Secret，不能替代凭证轮换

- [Transit](https://openbao.org/docs/secrets/transit/) 提供加密即服务，**不保存调用者传入的数据**；调用者保存带密钥版本的 ciphertext。Transit 支持 key rotate 和 rewrap，rewrap 可在不返回明文的情况下把旧密文升级到新主密钥版本。
- [Transit API](https://openbao.org/api-docs/secret/transit/) 支持 AEAD associated data。可以把 `incident_id + device_id + target_version` 作为密文上下文，防止密文被复制到另一个事件或设备下使用。
- [KV v2](https://openbao.org/docs/secrets/kv/kv-v2/) 可以保存版本化 Secret 并支持 CAS；但删除版本默认可恢复，必须使用 destroy 才永久删除底层版本。
- [Response Wrapping](https://openbao.org/docs/next/concepts/response-wrapping/) 可把原始响应放入单次使用、短 TTL token 的 cubbyhole；无法 unwrap 或预期 token 未到达可作为拦截告警。它适合已具备 OpenBao 身份的服务间引导交付；当前设备若不能安全直连并认证 OpenBao，仍应由 HotGo 使用设备公钥加密交付。

设计边界：推荐使用 Transit 加密、HotGo 事件表保存 ciphertext；不推荐默认把新 MQTT Secret 放进 KV v2，因为版本保留会扩大清理和访问控制面。如果确实使用 KV v2，关闭事件时要 destroy，而不是普通 delete。

### 3.4 百度 IoT：提供 MQTT 检测证据和真正的 Secret 撤销接口

- [日志服务](https://cloud.baidu.com/doc/IoTCore/s/wkjuuhmkj) 提供 ClientID、`remote_ip`、`remote_port`、`close_reason`、Topic/Topic Filter，以及连接建立 `MQT301`、连接断开 `MQT304`、设备上行 `MQT401`、未授权 `MQT116/MQT201`、TPS 超限 `MQT202` 等事件。
- 同一文档说明日志仅保存 3 天、单次查询跨度不超过 24 小时。因此异常检测不能依赖事后人工查看控制台，必须持续采集到 OpenSearch 或其他长期安全事件库。
- [设备管理 API](https://cloud.baidu.com/doc/IoTCore/s/6kaw7eova) 提供 `PUT /v1/iotcore/{iotCoreId}/device/{deviceName}/secret`，官方明确说明重置后原密钥或证书立即失效；SIGNATURE 模式响应会返回新 `secretKey`。
- 同一 API 还提供连接状态查询，返回 `online`、IP、端口、ClientID、MQTT 版本和连接时间，可作为恢复确认的一个证据源。

设计边界：百度日志能证明某个 DeviceName/ClientID 的连接行为，但不会在日志中暴露“使用了哪个 Secret 版本”。恢复确认应结合以下事实：旧 Secret 已被重置接口立即作废、连接发生在 reset 时间之后、ClientID 符合预期、设备同时返回目标版本的签名 ACK。

## 4. 推荐闭环

```text
HotGo HTTP/费用事件 + 百度 MQTT 日志
    凭证只记录 credential_id/version/fingerprint，不记录原文
                        │
                        ▼
OpenSearch Security Analytics + Anomaly Detection
    确定性规则命中 + 异常评分，不直接执行轮换
                        │
                        ▼
OpenSearch Alerting → 内网安全事件入口
    Webhook 不携带百度 AK/SK 或长期高权限密钥
                        │
                        ▼
HotGo Security Responder（唯一处置控制面）
    1. incident_id 幂等去重
    2. HotGo 隔离高成本能力 + APISIX 临时限流
    3. 撤销全部旧 Device Token
    4. 调百度 reset secret，旧 MQTT Secret 立即失效
    5. 新 MQTT Secret 立即经 OpenBao Transit 加密，DB 只存 ciphertext
                        │
                        ▼
合法设备请求恢复 challenge
    nonce + timestamp + incident_id + device_id + target_version
                        │ 设备私钥签名
                        ▼
HotGo 验证已绑定公钥 → 用设备加密公钥封装新凭证
                        │
                        ▼
设备原子替换本地凭证 → 使用固定 ClientID 重新连接
                        │
                        ▼
签名 ACK + reset 后百度连接证据
    → 解除隔离 → 清理暂存密文 → incident closed
```

必须保持的安全顺序是：**先隔离并撤销旧凭证，再证明合法设备，最后交付新凭证**。如果设备暂时离线，新 Secret 保持加密暂存，不能恢复旧 Secret，也不能因为重复告警再次 reset 生成多个失控版本。

## 5. 选型结果

| 组件 | 选型 | 理由 |
| --- | --- | --- |
| 检测与关联 | OpenSearch Security Analytics + Anomaly Detection + Alerting | 同一平台完成规则、跨源检索、异常基线和 webhook 告警；但处置权留在 HotGo |
| HTTP 快速隔离 | APISIX + Redis | 多节点共享限流，并可在完成 Consumer 身份映射后按设备拒绝；仅作为 HotGo 业务隔离的补充 |
| 新凭证暂存 | OpenBao Transit | 明文只短暂经过 Responder，数据库保存密文；Transit 自身不保存业务 Secret，支持主密钥 rotate/rewrap |
| 凭证撤销与恢复 | HotGo Security Responder | 只有业务系统掌握设备、凭证版本、私钥证明和百度 API 调用语义，适合做幂等状态机和唯一审计入口 |
