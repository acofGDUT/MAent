# HotGo 凭证泄露检测、安全撤销与替换设计

## 1. 背景

设备注册和运行过程中存在五类核心凭证：`registration_secret`、Pairing Token、Device Token、MQTT Secret、设备 RSA 私钥；另外还有厂商 `vendor_token` 和百度 OpenAPI AK/SK 两类平台级凭证。

开源框架不能直接判断“某个 Secret 已经泄露”，只能通过同一凭证的异常使用行为发现盗用。因此完整方案必须同时解决三件事：

1. 明确每种凭证在哪里以明文流转、在哪里保存；
2. 关联 HotGo HTTP、付费能力和百度 IoT MQTT 行为，判断是否正在被盗用；
3. 先撤销旧凭证，再证明原设备身份，最后安全交付新凭证。

## 2. 凭证流转与泄露位置

图中已经直接标明凭证名称和保存形态：`[明文]`、`[哈希]`、`[引用]`、`[公开]`。红色节点是实际或条件性泄露位置。

```mermaid
flowchart TB
    subgraph Factory["工厂阶段"]
        BOOT["HotGo 厂商 Bootstrap 接口"]
        TOOL["厂商烧录工具<br/>vendor_token [明文]<br/>registration_secret [明文]"]
        MANIFEST["目标新增：工厂身份清单/制造商 CA<br/>device_sn → RSA public_key fingerprint<br/>[签名的公开身份数据]"]
    end

    subgraph UserSide["App 与设备"]
        APP["App<br/>Pairing Token [明文、短时]"]
        DEV["设备受保护存储<br/>registration_secret [明文]<br/>RSA private_key [仅设备]<br/>Device Token [明文]<br/>MQTT Secret [明文]"]
    end

    subgraph HotGo["HotGo"]
        PAIR["Pairing API"]
        REG["注册/恢复接口"]
        AUTH["Device API 鉴权"]
        DB["PostgreSQL<br/>pairing_token_hash [哈希]<br/>device_token_hash [哈希]<br/>mqtt_secret_ref [引用]<br/>RSA public_key [公开]"]
        LOG["日志、APM、反向代理、pprof<br/>必须禁止采集凭证和 Body"]
    end

    subgraph Baidu["百度 IoT"]
        IOTAPI["IoT OpenAPI<br/>HotGo AK/SK [平台级秘密]"]
        BROKER["MQTT Broker"]
        IOTLOG["IoT 运行日志<br/>ClientID、remote_ip、Topic、TPS<br/>不采集 MQTT Secret"]
    end

    TOOL -->|"Authorization<br/>vendor_token [TLS 内明文]"| BOOT
    BOOT -->|"Bootstrap 响应<br/>registration_secret [明文]"| TOOL
    TOOL -->|"烧录<br/>registration_secret [明文]"| DEV
    PAIR -->|"一次性响应<br/>Pairing Token [明文]"| APP
    PAIR -->|"持久化<br/>Pairing Token [哈希]"| DB
    APP -->|"本地配网<br/>Pairing Token + WiFi PSK [明文]"| DEV
    DEV -->|"注册请求<br/>registration_secret + Pairing Token [明文]<br/>RSA public_key [公开]"| REG
    MANIFEST -.->|"首次注册信任锚<br/>校验 RSA public_key fingerprint"| REG
    REG -->|"校验/写入<br/>Pairing Token [哈希]<br/>RSA public_key [公开]"| DB
    REG -->|"百度 API 请求签名<br/>AK/SK [仅 HotGo]"| IOTAPI
    IOTAPI -->|"创建或重置结果<br/>MQTT Secret [明文一次]"| REG
    REG -->|"首次注册响应<br/>Device Token + MQTT Secret [TLS 内明文]"| DEV
    REG -->|"持久化<br/>Device Token [哈希]<br/>MQTT Secret [只存引用]"| DB
    DEV -->|"HTTPS Authorization<br/>Device Token [TLS 内明文]"| AUTH
    AUTH -->|"hash 查询 + revoked_at 检查"| DB
    DEV -->|"TLS MQTT 认证<br/>MQTT Secret 派生密码 + 固定 ClientID"| BROKER
    BROKER -->|"连接、断开、发布、订阅事件"| IOTLOG

    TOOL -.-> L1["泄露点 L1<br/>终端输出、烧录脚本、测试报告、工厂备份"]
    APP -.-> L2["泄露点 L2<br/>App 调试日志、抓包代理、崩溃采集"]
    DEV -.-> L3["泄露点 L3：当前最大持久明文面<br/>backend-identity.json、备份、售后调试、设备提权"]
    REG -.->|"错误采集请求/响应 Body"| LOG
    AUTH -.->|"Authorization 脱敏失败"| LOG
    IOTAPI -.-> L6["泄露点 L6：平台级<br/>HotGo 配置、进程内存、云账号或运维终端"]

    classDef leak fill:#fee2e2,stroke:#dc2626,color:#7f1d1d;
    class L1,L2,L3,LOG,L6 leak;
```

从图中可以得到四个直接结论：

- `registration_secret` 的主要风险在工厂交付、设备存储和注册请求采集；它是批次级凭证，泄露影响未注册设备。
- 设备的 `backend-identity.json` 同时持有 Device Token 和 MQTT Secret，是当前最需要保护的持久明文面。
- Device Token 盗用发生在 HotGo HTTP 链路，可以由 HotGo/API 网关发现；MQTT Secret 盗用可以绕过 HotGo，必须采集百度 IoT 日志。
- RSA 私钥从不上传；HotGo 只保存公钥。它是泄露后远程恢复的信任根，但首次注册还必须用工厂清单或设备证书固定 `device_sn → public_key_fingerprint`，不能只相信设备自报公钥。

## 3. 开源框架怎么选

| 组件 | 在本方案中的职责 | 明确不负责什么 | 结论 |
| --- | --- | --- | --- |
| [OpenSearch Security Analytics](https://docs.opensearch.org/latest/security-analytics/) | 对安全事件执行规则，产生 finding；用 correlation rule 关联 HotGo 与百度两种日志 | 不直接撤销 Token，不保存或重置 Secret | **选择：主检测与关联平台** |
| [OpenSearch Anomaly Detection](https://docs.opensearch.org/latest/observing-your-data/ad/index/) | 按设备分析调用量、费用、TPS 相对历史基线的异常 | 模型异常有误报，不能单独触发密钥轮换 | **选择：风险辅助信号** |
| [OpenSearch Alerting](https://docs.opensearch.org/latest/observing-your-data/alerting/actions/) | 把 `event_id` 和风险证据发送到 HotGo 内网事件入口 | 只是通知机制；不能持有百度 AK/SK 或 HotGo 高权限轮换凭证 | **选择：低权限事件触发器** |
| [Apache APISIX limit-count](https://apisix.apache.org/docs/apisix/plugins/limit-count/) + Redis、[ip-restriction](https://apisix.apache.org/docs/apisix/plugins/ip-restriction/) | 按 IP、CIDR、路由或可信身份变量限制 HTTP 请求，快速止损 | 看不到直连百度 Broker 的 MQTT 流量 | **选择：HTTP 执行面** |
| [APISIX consumer-restriction](https://apisix.apache.org/docs/apisix/plugins/consumer-restriction/) | 已把设备映射成 APISIX Consumer 时，可以按 Consumer 拒绝访问 | 当前自定义 Device Token 未映射成 Consumer 时，不能直接按设备封禁 | 后续完成鉴权集成再启用 |
| [OpenBao Transit](https://openbao.org/docs/secrets/transit/) | 加密轮换过程中短暂保存的新 MQTT Secret；数据库只保存 ciphertext；支持密钥版本和 ACL | 不会替 HotGo 调用百度重置接口，也不检测盗用 | **选择：待交付凭证的加密层** |
| HotGo Credential Responder + PostgreSQL 状态机 | 验证告警、幂等、隔离设备、撤销 Device Token、调用百度重置、RSA 挑战、交付和确认 | 不承担日志检索和异常模型 | **选择：唯一业务处置入口** |
| [Temporal](https://docs.temporal.io/) | 大规模、长时间等待设备上线时，提供可恢复的工作流、重试和定时器 | 仍不懂 HotGo 凭证语义；工作流参数不能放明文 Secret | 二阶段可选；当前先复用 HotGo Worker、PostgreSQL 和 Outbox |
| Wazuh / Falco | 主机、进程、文件和容器运行时安全 | 不擅长按 `device_id` 关联业务费用、HTTP 与 MQTT 行为 | 不作为主方案；已有部署时作为补充 |

最终选择不是“一个框架包办一切”，而是：

`OpenSearch 发现风险 → HotGo Responder 做业务决策 → APISIX/HotGo 隔离 → 百度撤销 MQTT Secret → OpenBao 保护新 Secret → RSA 证明后交付新凭证`。

## 4. 框架如何完成安全撤销与替换

```mermaid
flowchart TB
    subgraph Observe["1. 只采集安全事件，不采集 Secret"]
        HE["HotGo 事件<br/>device_id、token_id、IP、route、cost<br/>禁止 Device Token 和请求 Body"]
        BE["百度 IoT 事件<br/>device_key、ClientID、remote_ip、Topic、TPS<br/>禁止 MQTT Secret；官方仅保留 3 天，需持续导入"]
        GS["Gitleaks/TruffleHog<br/>发现 Git 或构建产物中的 Secret"]
    end

    subgraph Detect["2. 检测与关联"]
        OS["OpenSearch Security Analytics<br/>确定性规则 + 跨源 correlation"]
        AD["OpenSearch Anomaly Detection<br/>调用量、费用、TPS 基线"]
        RULE["风险门槛<br/>中风险：限流 + RSA 二次证明<br/>高风险：确定性组合规则才自动轮换"]
        ALERT["OpenSearch Alerting<br/>只发送低权限 incident candidate"]
    end

    subgraph Orchestrate["3. HotGo 唯一处置入口"]
        RESP["Credential Responder<br/>重新读取证据、规则白名单、incident_id 幂等"]
        STATE["PostgreSQL 事件状态机<br/>detected → contained → rotating<br/>→ pending_proof → delivered → confirmed"]
        WORKER["HotGo Worker + Outbox<br/>失败重试、超时、人工接管<br/>后续规模大再替换为 Temporal"]
    end

    subgraph Revoke["4. 先撤销旧凭证"]
        QUAR["HotGo device_state = quarantined<br/>停止 RTC、AI、License 等付费能力"]
        EDGE["APISIX + Redis<br/>IP/路由限流；鉴权集成后按 Consumer 拒绝"]
        TOKEN["Device Token Store<br/>全部旧 device_token_hash → revoked"]
        RESET["百度 IoT Reset Secret<br/>旧 MQTT Secret 立即失效"]
    end

    subgraph Replace["5. 证明设备后再交付新凭证"]
        BAO["OpenBao Transit<br/>新 MQTT Secret → ciphertext"]
        PENDING["PostgreSQL pending credential<br/>只存 ciphertext + credential_version"]
        CHALLENGE["HotGo RSA Challenge<br/>incident_id + device_id + version + nonce"]
        DEVICE["合法设备<br/>RSA private_key 签名<br/>HotGo 用已固定 RSA public_key 验签"]
        ENVELOPE["加密凭证信封<br/>新 Device Token + 新 MQTT Secret"]
        CONFIRM["设备原子替换本地文件<br/>固定 ClientID 重新连接并确认版本"]
    end

    HE --> OS
    BE --> OS
    GS --> OS
    HE --> AD
    BE --> AD
    OS --> RULE
    AD --> RULE
    RULE --> ALERT
    ALERT -->|"内网 Webhook：只含 event_id、device_id、规则号"| RESP
    RESP --> STATE
    STATE --> WORKER
    WORKER --> QUAR
    WORKER --> EDGE
    WORKER --> TOKEN
    WORKER --> RESET
    RESET -->|"新 MQTT Secret [明文只出现一次]"| BAO
    BAO -->|"ciphertext"| PENDING
    WORKER --> CHALLENGE
    CHALLENGE -->|"一次性 nonce，不含秘密"| DEVICE
    DEVICE -->|"RSA-PSS signature"| CHALLENGE
    CHALLENGE -->|"验签通过"| ENVELOPE
    PENDING -->|"仅 Responder 可解密"| ENVELOPE
    TOKEN -->|"签发新 Device Token"| ENVELOPE
    ENVELOPE -->|"使用设备加密公钥封装"| DEVICE
    DEVICE --> CONFIRM
    CONFIRM -->|"新 MQTT 连接 + 设备 ACK"| STATE
    STATE -->|"confirmed 后解除隔离、删除 pending ciphertext"| QUAR
```

这里有四个必须坚持的安全边界：

1. OpenSearch Webhook 只能提交低权限事件候选，不能携带 Secret，也不能直接操作百度或 Token 数据库。Responder 必须根据 `event_id` 重新读取证据并检查自动处置规则白名单；[OpenSearch Notifications 文档](https://docs.opensearch.org/latest/observing-your-data/notifications/index/)说明 custom webhook Header 认证信息会以明文保存，因此不能在这里配置长期高权限轮换密钥。
2. 百度返回的新 MQTT Secret 必须立即经过 OpenBao Transit 加密；OpenSearch、普通日志、Outbox/Temporal 参数中只能出现 `secret_ref` 或 ciphertext。Transit 加密时把 `incident_id + device_id + target_version` 作为 AEAD associated data，防止密文被挪到其他设备或事件。OpenBao Transit 自身的主密钥 rotate 只是在轮换“密文保护密钥”，不等于撤销百度 MQTT Secret。
3. 新 Device Token 和 MQTT Secret 必须在 RSA 私钥证明通过后，使用设备加密公钥封装交付。短期可以复用现有 RSA 公钥做 OAEP，长期应拆分签名公钥和加密公钥。
4. 百度连接日志不包含“使用了哪个 Secret 版本”。恢复完成必须同时满足：重置时间之后建立连接、ClientID 符合预期、设备返回目标 `credential_version` 的签名 ACK；不能只看到 Reset API 返回 200 就解除隔离。

## 5. 安全撤销与替换时序

```mermaid
sequenceDiagram
    participant A as "攻击者"
    participant O as "OpenSearch"
    participant R as "HotGo Responder"
    participant H as "HotGo/Token Store"
    participant G as "APISIX"
    participant B as "百度 IoT"
    participant V as "OpenBao Transit"
    participant D as "合法设备"

    A->>H: "泄露的 Device Token 调用付费接口"
    H-->>O: "token_id、device_id、IP、route、cost"
    A->>B: "泄露的 MQTT Secret 连接或发布"
    B-->>O: "ClientID、remote_ip、Topic、TPS"
    O->>O: "确定性规则 + 跨源关联"
    O->>R: "低权限事件候选：event_id、device_id、rule_id"
    R->>O: "按 event_id 重新读取 finding 和关联证据"
    O-->>R: "返回可审计证据，不含任何 Secret"
    R->>R: "规则白名单 + 幂等检查，创建 incident"

    R->>H: "设备进入 quarantined；撤销全部旧 Device Token"
    R->>G: "限制 HTTP 流量"
    R->>B: "PUT /device/{name}/secret"
    B-->>R: "新 MQTT Secret；旧 Secret 立即失效"
    R->>V: "Transit encrypt(new MQTT Secret)"
    V-->>R: "ciphertext"
    R->>R: "只保存 ciphertext；状态 pending_proof"

    D->>R: "请求恢复挑战：device_id"
    R-->>D: "incident_id、target_version、timestamp、nonce"
    D->>R: "RSA-PSS 签名"
    R->>H: "使用已固定 RSA public_key 验签并签发新 Device Token"
    R->>V: "解密 pending MQTT ciphertext"
    V-->>R: "新 MQTT Secret [短暂内存]"
    R-->>D: "设备公钥加密信封：新 Device Token + 新 MQTT Secret"
    D->>D: "解密并原子替换 backend-identity.json"
    D->>B: "固定 ClientID + 新 MQTT Secret 重新连接"
    B-->>O: "新版本连接正常"
    D->>R: "credential_version ACK"
    R->>H: "激活新版本并解除 quarantined"
    R->>R: "删除 pending ciphertext，事件 closed"
```

如果百度重置已经成功但设备不在线，旧 MQTT Secret 已经失效，不能回滚。工作流只能保存同一个新版本的 ciphertext 并等待设备上线，不能重复调用百度重置制造更多未知版本。

## 6. 每种凭证实际怎么处理

| 泄露对象 | 检测依据 | 撤销 | 替换 |
| --- | --- | --- | --- |
| `registration_secret` | 非生产窗口注册、同批次新增量异常、Git/工厂文件扫描命中 | 禁止该批次/版本继续注册，撤销厂商访问 Token | 发布新批次或新版本；未注册库存受控重烧或逐台准入；已注册设备不需要连带轮换运行凭证 |
| Pairing Token | 同一会话多来源竞争、重复消费、异常用户/SN 组合 | 取消 Pairing Session | App 重新创建一次性会话 |
| Device Token | 同一 `token_id` 异地并发、频率超过硬件上限、费用突增 | 数据库把该设备全部 Token 标记 `revoked_at` | RSA 挑战通过后签发新 Token，旧 Token 永不恢复 |
| MQTT Secret | 非预期 ClientID、多 IP 并发、异常 Topic/TPS、与 HTTP 异常同时出现 | 调百度 Reset Secret；[官方文档](https://cloud.baidu.com/doc/IoTCore/s/6kaw7eova)说明旧 Secret 立即失效 | 新 Secret 经 OpenBao 加密暂存，RSA 证明后通过加密信封交付 |
| RSA 私钥 | 正确签名同时来自不可能并存的设备环境，或确认设备文件/固件失陷 | 禁止自动恢复并保持隔离 | 不能依赖同一私钥远程自证；必须物理在场、重新配对或使用制造商证书重新入网 |
| 百度 OpenAPI AK/SK | 非 HotGo 出口调用、异常设备重置/删除、云审计告警 | 立即停止自动轮换任务并收紧云账号权限 | 在百度 IAM 轮换 AK/SK，HotGo 更新引用，验证后撤销旧 AK/SK |

最终原则是：**检测框架只负责给出证据；HotGo 负责按凭证类型撤销；原设备用独立信任根证明身份；新凭证只以密文暂存和交付。**
