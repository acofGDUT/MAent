# HotGo 硬件生产闭环补完 PRD

Status: ready-for-agent

说明：`Status` 行保留本地 issue tracker 约定；正文全部使用中文表达。

## 问题陈述

HotGo 当前已经完成设备、命令、固件 OTA、License 状态模型、AdminOps 和真实 MQTT 下发的一部分基础能力，但这些能力还没有形成硬件生产闭环。现在最大问题不是某一个接口缺失，而是用户配网会话、硬件注册、Baidu IoT 凭证分配、License provider 激活、设备激活门禁、绑定门禁、MQTT 常驻订阅回包、OTA 真实升级、RTC/Agent 凭证和生产配置迁移之间没有被一条清晰链路串起来。

从项目视角看，团队现在无法准确判断一台真实硬件从出厂、注册、激活、绑定、上线、收命令、OTA、License 激活、进入 RTC 房间到回包同步的每一步到底由谁负责、哪些已经完成、哪些只是测试骨架。更严重的是，当前数据库里所有设备都处于 `activated`，但 `device_licenses` 和 `admin_operation_audits` 仍为 0 条，这说明“激活”还没有承载规范定义的 MQTT 凭证、License 和基本可达性准备完成的语义。

本 PRD 要把硬件未完成项一次性收口为 HotGo 的正式生产闭环，并把旧后端已经存在的配置、provider 对接和流程经验迁移过来。旧后端只作为配置和行为来源，不作为长期 fallback 或双轨后端。

## 解决方案

HotGo 需要补齐一条完整硬件链路：App 用户扫码或进入配网流程后，HotGo 创建短期配网会话并返回 pairing token；App 通过本地链路把 WiFi 凭据和 pairing token 下发给硬件，HotGo 不接收、不保存、不记录 WiFi SSID 或密码；硬件联网后携带注册密钥、硬件身份和可选 pairing token 进入 HotGo，HotGo 创建或复用设备档案，调用 Baidu IoT OpenAPI 分配设备 MQTT 凭证，调用 Volc License provider 绑定并激活设备 License，生成受控凭证文件引用，满足激活条件后把设备推进 `activated`，只允许已激活设备绑定 App 用户并把配网会话推进成功。设备上线后，由 HotGo 常驻 MQTT client 订阅硬件 topic，处理 `status`、`response`、`log`、`data`，将运行态、命令结果、OTA 状态、拍照结果和必要日志回写 HotGo 权威表。

硬件生产闭环全局流程图：

```mermaid
flowchart TD
    A["00 出厂 / 固件预置<br/>作用: 设备具备稳定硬件身份、固件版本、注册准入凭证获取方式和密钥对能力"] --> B["01 用户配网<br/>作用: App 创建 pairing session, 本地下发 WiFi 和 pairing token, HotGo 不接收 WiFi 密码"]
    B --> C["02 硬件联网注册<br/>作用: 设备带硬件指纹、公钥、注册密钥和 pairing token 进入 HotGo"]
    C --> D["03 设备建档与幂等<br/>作用: HotGo 创建或复用 device, 关联本次 pairing session"]
    D --> E["04 Baidu IoT provisioning<br/>作用: 创建或查询 IoT 设备, 分配 MQTT DeviceKey、secret 引用、broker 和 topic"]
    E --> F["05 Device License 绑定和激活<br/>作用: 调 Volc provider 绑定 ProductNo, 激活 License, 保存凭证引用"]
    F --> G["06 设备激活<br/>作用: 校验 MQTT 凭证、License、策略和基础可达性, lifecycle 进入 activated"]
    G --> H["07 App 用户绑定<br/>作用: 校验 owner 冲突, 建立用户设备关系, 配网会话可完成归属"]
    H --> I["08 MQTT 上线和状态上报<br/>作用: 设备连接 broker, 上报 online/status/log/data, HotGo 更新运行态快照"]
    I --> J["09 RTC / Agent 对话入房<br/>作用: 设备用 device token 获取 RTC/Agent 凭证, StartVoiceChat, 进入语音房间"]
    J --> K["10 对话理解与命令生成<br/>作用: Agent/App/Admin 产生 capture_photo、音量、灯光、RTC 刷新等命令"]
    K --> L["11 命令受理和 MQTT 下发<br/>作用: HotGo 先落库 device_commands, 再发布到设备 command topic"]
    L --> M["12 硬件执行和回包同步<br/>作用: 设备执行命令, 通过 response/status 上报结果, HotGo 更新命令、快照、媒体和实时推送"]
    I --> N["13 OTA 下发<br/>作用: HotGo 按型号、渠道、版本选择固件, 下发下载地址、MD5、大小和版本"]
    N --> O["14 OTA 结果回写<br/>作用: 设备上报下载、升级、成功或失败, HotGo 更新固件版本和 OTA 状态"]
    M --> P["15 运营闭环<br/>作用: Admin 查询、重试、解绑、禁用、退役和审计, 用 ready、日志、DB 和 MQTT 证据验收"]
    O --> P
    P --> K
```

配置必须从旧后端迁移到 HotGo `server/manifest/config/config.yaml` 的 `mojing` 段，并由 HotGo `mojingconfig` 读取。配置值来源以旧后端当前 `application-dev.yaml`、`application-online.yaml`、`application-local.yaml`、VKE ConfigMap/Secret 模板和脚本说明为准。密钥类值不得写进 PRD、issue、测试日志或 git 示例文件；正式运行配置使用部署 secret 或本机受控配置注入。

完成后，团队应该能够用一台真实硬件跑通：

1. 出厂/固件预置：硬件具备稳定硬件身份、默认固件、注册准入凭证获取方式和生成/持有密钥对的能力。
2. App 扫码或进入配网流程并创建 HotGo 配网会话。
3. App 通过本地链路把 WiFi 凭据和 pairing token 下发给硬件；HotGo 不接收 WiFi 密码。
4. 硬件联网后注册，HotGo 关联本次配网会话和设备档案。
5. Baidu IoT 设备创建和 MQTT 凭证下发。
6. License 绑定、激活和凭证文件获取。
7. 设备激活。
8. App 用户绑定并确认配网会话成功。
9. MQTT 上线和状态上报。
10. RTC/Agent 凭证获取、StartVoiceChat 和进入语音房间。
11. 对话理解产生设备命令，App、Admin 或 Agent 下发命令。
12. 硬件执行命令并回包，HotGo 同步命令、快照、媒体和实时消息。
13. OTA 下发、下载、升级和结果回写。
14. Admin 查询、重试、解绑、禁用、退役和审计。
15. `/ready`、日志、数据库和真实 MQTT 证据共同证明闭环成立。

## 用户故事

1. 作为硬件设备，我希望用后端注册密钥完成注册，以便 HotGo 只接收被授权的生产设备。
2. 作为硬件设备，我希望注册流程具备幂等性，以便网络失败后重试不会创建重复设备。
3. 作为硬件设备，我希望 HotGo 规范化并保存我的硬件指纹，以便设备身份在多次注册中保持稳定。
4. 作为硬件设备，我希望 HotGo 签发或返回我的设备编码，以便后续硬件 API 能识别我。
5. 作为硬件设备，我希望 HotGo 在需要时创建 Baidu IoT 设备，以便我获得唯一的 MQTT DeviceKey 和 DeviceSecret。
6. 作为硬件设备，我希望 HotGo 返回 broker、端口、TLS、区域和 topic 信息，以便我不依赖硬编码连接 MQTT。
7. 作为硬件设备，我希望 HotGo 在激活后返回 License 凭证 URL 或文件引用，以便我初始化带 License 的 RTC 能力。
8. 作为硬件设备，我希望重启或重试时能重新获取已有凭证，以便不会重复生成或覆盖已有身份。
9. 作为硬件设备，我希望硬件专用 API 使用设备 token 或等价签名凭证鉴权，以便其他设备不能冒充我。
10. 作为硬件设备，我希望注册时保存 public key 或等价硬件凭证材料，以便后续 token 校验可以由 HotGo 验证。
11. 作为硬件设备，我希望通过 MQTT 上报在线和离线状态，以便 App 和 Admin 能看到我的当前运行态。
12. 作为硬件设备，我希望上报电量、信号、音量、亮度、色温和固件版本，以便用户看到准确的设备快照。
13. 作为硬件设备，我希望继续接收兼容旧固件的 MQTT 命令 topic，以便现有固件命令解析可以继续工作。
14. 作为硬件设备，我希望每条命令包含稳定的 `command_id`，以便我的回包能更新正确的后端记录。
15. 作为硬件设备，我希望能上报命令成功、失败和结果 payload，以便 HotGo 准确标记命令状态。
16. 作为硬件设备，我希望 OTA 命令包含版本号、版本名、下载地址、MD5 和文件大小，以便我能校验并安装固件。
17. 作为硬件设备，我希望 OTA 下载地址公网可达，以便不会收到内网 TOS 地址导致下载失败。
18. 作为硬件设备，我希望 OTA 状态上报能更新我的当前固件版本，以便后续升级判断正确。
19. 作为硬件设备，我希望从 HotGo 获取 RTC/Agent 凭证，以便进入正确的语音房间。
20. 作为硬件设备，我希望 token 或 RTC 凭证快过期时能主动刷新或被推送刷新，以便长会话不会静默中断。
21. 作为 App 用户，我希望只有已激活设备才能绑定，以便不会绑定 MQTT 或 License 尚未准备好的设备。
22. 作为 App 用户，我希望设备已被他人绑定时得到明确冲突提示，以便 owner 不会被静默转移。
23. 作为 App 用户，我希望一个账号可以绑定多台已激活魔镜，以便支持家庭和多房间场景。
24. 作为 App 用户，我希望一台魔镜同一时间只有一个活跃 owner，以便所有权清晰。
25. 作为 App 用户，我希望可以设置默认魔镜，以便 App 和 Agent 流程能快速选择正确设备。
26. 作为 App 用户，我希望可以解绑魔镜，以便它不再属于我的账号。
27. 作为 App 用户，我希望解绑时后端发送 `user_unbind` 给硬件并记录结果，以便物理设备能清理用户状态。
28. 作为 App 用户，我希望断线后仍能查询设备状态和命令状态，以便 WebSocket 或 MQTT 中断不会隐藏最终事实。
29. 作为 App 用户，我希望看到 OTA 进度和结果，以便知道魔镜是否升级成功。
30. 作为 App 用户，我希望 License 失败以稳定状态展示，以便客服或运维能诊断激活问题。
31. 作为 Agent，我希望设备命令由 HotGo 受理并异步处理，以便对话延迟不被硬件 ack 阻塞。
32. 作为 Agent，我希望 `capture_photo` 结果也通过统一 MQTT response 路径更新，以便拍照结果和其他命令行为一致。
33. 作为 Agent，我希望 RTC 凭证刷新跟随硬件运行链路，以便重新绑定后的设备使用正确用户和房间上下文。
34. 作为 Admin 运维人员，我希望在一个排查视图里看到注册、激活、绑定、MQTT、License 和 OTA 状态，以便快速定位断点。
35. 作为 Admin 运维人员，我希望通过领域用例重试 License 绑定或激活，以便不用手工改表。
36. 作为 Admin 运维人员，我希望安全地重试或重放失败硬件命令，以便恢复临时 MQTT 故障。
37. 作为 Admin 运维人员，我希望可以禁用设备，以便被盗、退货或异常设备不能继续绑定或收命令。
38. 作为 Admin 运维人员，我希望禁用和退役是两个不同生命周期动作，以便设备历史清晰。
39. 作为 Admin 运维人员，我希望所有高风险设备操作都必须填写原因，以便支持排障和审计。
40. 作为 Admin 运维人员，我希望审计记录包含操作者、动作、目标、原因、前后摘要和 trace id，以便事后复盘。
41. 作为 Admin 运维人员，我希望看到 MQTT publish 失败和重复 DeviceKey 冲突，以便配置问题可见。
42. 作为 Admin 运维人员，我希望看到 MQTT 入站处理延迟和错误，以便 subscriber 故障不会被误判成硬件故障。
43. 作为 Admin 运维人员，我希望按硬件型号和固件渠道设置最新版，以便 OTA 不退回全局唯一 latest 模型。
44. 作为 Admin 运维人员，我希望能对单台设备或受控设备集发起 OTA，以便升级发布可控。
45. 作为 Admin 运维人员，我希望校验固件文件是否指向稳定媒体资产或受控对象 key，以便设备真的能下载。
46. 作为运维人员，我希望 HotGo `/ready` 能包含 MQTT publisher、MQTT subscriber、Baidu IoT OpenAPI、Volc License、TOS 和 Redis 等依赖状态，以便部署健康清晰。
47. 作为运维人员，我希望运行配置来自 HotGo 配置链，以便测试和部署不依赖临时环境变量。
48. 作为运维人员，我希望测试和生产 MQTT 身份分离，以便共享 DeviceKey 不会互踢断链。
49. 作为运维人员，我希望 MQTT 服务端身份支持 static 和 registry lease 两种模式，以便本地单实例和多实例部署都安全。
50. 作为运维人员，我希望 MQTT lease 支持 acquire、heartbeat 和 release，以便异常实例不会长期占用唯一可用身份。
51. 作为后端开发者，我希望 Baidu IoT provisioning 收敛在小而稳定的 provider 接口后面，以便注册逻辑可测试且 HTTP 签名不扩散。
52. 作为后端开发者，我希望 License provider 绑定和激活收敛在小而稳定的 provider 接口后面，以便状态迁移确定、错误映射集中。
53. 作为后端开发者，我希望 MQTT 入站解析收敛在 message handler 接口后面，以便 `status`、`response`、`log`、`data` 不依赖真实 broker 也能测试。
54. 作为后端开发者，我希望激活策略集中在一个领域服务里，以便 `activated` 始终表示 MQTT 凭证、License 和基础可达性准备完成。
55. 作为后端开发者，我希望生产启用的配置缺失时能快速失败，以便不会出现半可用运行状态。
56. 作为 QA，我希望有真实硬件 smoke checklist，以便 MQTT publish 成功不会被误判为端到端成功。
57. 作为 QA，我希望测试覆盖重复 DeviceKey 互踢，以便已知 MQTT 断链风险持续被保护。
58. 作为 QA，我希望测试覆盖 provider 超时和重试，以便 Baidu 或 Volc 调用失败不会污染设备状态。
59. 作为 QA，我希望真实 smoke 后有 live DB 证据，以便激活、绑定、License、命令和 OTA 状态都能被记录证明。
60. 作为项目负责人，我希望有一份权威 PRD 描述硬件后端未完成项，以便后续 issue 能从清晰全流程目标拆分。
61. 作为 App 用户，我希望扫码或进入配网时创建一条短期配网会话，以便后端能判断这次配网属于哪个用户和哪台设备。
62. 作为 App 用户，我希望 WiFi SSID 和密码只通过 App 与硬件的本地链路传递，以便 HotGo 不保存家庭网络凭据。
63. 作为硬件设备，我希望联网注册时能携带 pairing token，以便 HotGo 能把注册、绑定和 MQTT 上线归因到本次配网。
64. 作为 App 用户，我希望能轮询本次配网状态，看到待联网、已注册、已上线、已绑定、成功、超时或失败，以便知道下一步该重试还是完成。
65. 作为 QA，我希望配网成功不能由历史绑定或旧 MQTT 消息误判，以便真实硬件 smoke 能证明本次配网真的完成。

## 实现决策

- 目标仓库是 HotGo。旧后端只作为行为和配置来源，不作为运行时 fallback。
- 硬件设备、绑定关系、运行态、MQTT 凭证、命令状态、固件发布、设备 License 和 Admin 审计都属于 HotGo 权威数据。
- Baidu IoT Core 继续作为外部 MQTT 和设备 provisioning provider。HotGo 必须提供 Baidu IoT OpenAPI 适配器，支持注册和运维需要的设备创建、查询、删除或更新。
- 本 PRD 中的用户配网与 Baidu IoT provisioning 是两个不同概念：用户配网是 App/硬件完成 WiFi 联网并由 HotGo 确认状态；Baidu IoT provisioning 是 HotGo 调外部 provider 创建或查询 MQTT 设备凭证。
- HotGo 不接收、不保存、不打印 WiFi SSID、WiFi 密码或等价家庭网络凭据；WiFi 下发由 App 与硬件之间的 BLE、AP、扫码或其他本地链路完成。
- HotGo 负责配网会话状态机：创建 session、签发 pairing token、记录发起用户、关联设备注册、确认 MQTT 上线和绑定完成、处理取消、超时、失败和重试。
- 硬件联网后的注册请求应能携带 pairing token 或 session id；无法升级的旧硬件只能走受控兼容路径，不能把匿名硬件绑定作为长期生产入口。
- 注册密钥和 pairing token 不是同一个东西：注册密钥来自 HotGo 运行配置或生产 secret，用于证明硬件/固件批次有资格注册；pairing token 由 HotGo 每次配网会话签发，用于证明本次注册属于当前用户发起的本次配网。
- 公钥不是 HotGo 在出厂时预置给每台设备的字段；设备应在首次注册时提交硬件公钥或等价身份材料，HotGo 保存它用于后续设备 token、签名校验或凭证轮换。
- Volc RTC License 继续作为外部 License provider。HotGo 必须提供 provider 适配器，完成产品绑定、License 激活、凭证文件解码、存储和错误映射。
- License 凭证、固件文件和照片结果必须使用对象存储与媒体资产能力，业务逻辑不得自行拼临时对象 URL。
- `registered` 表示硬件身份已存在。`activated` 表示设备具备可用 MQTT 凭证、策略要求的 License 激活状态和基础后端可达性。运行在线/离线状态必须独立表达。
- 绑定必须拒绝未激活、已禁用、已退役、已被其他活跃绑定占用、缺少必要 MQTT 或 License 前置条件的设备。
- 注册必须按硬件指纹和设备编码幂等。已注册设备返回已有凭证和 License 状态，不创建重复设备。
- 注册必须校验设备注册密钥或更强等价凭证。注册密钥是生产 secret，不是接口示例值。
- 硬件专用 API 必须使用设备 token 或由注册硬件身份派生的签名凭证鉴权。App token 和 Admin token 不能替代设备 token。
- 每台硬件设备有自己的 MQTT 凭证。后端服务端 MQTT 身份必须与硬件 MQTT 身份分开。
- 后端 MQTT 服务端身份必须支持本地/开发 static 模式，以及共享或多实例部署的 registry lease 模式。
- registry lease 模式必须支持 acquire、heartbeat 和 release，防止多个 HotGo 实例同时使用同一个 DeviceKey。
- HotGo 必须在现有 publisher 之外新增常驻 MQTT subscriber worker。subscriber 订阅硬件 user topic pattern，并按消息类型分发。
- MQTT 入站 handler 至少支持 `status`、`response`、`log`、`data`。未知消息类型必须记录或计数，不能导致 subscriber 崩溃。
- MQTT 下行命令 envelope 必须兼容现有硬件：命令名、data payload、timestamp、command id。
- 设备命令必须先落库再 publish。API 成功只表示 accepted 或 sent，不表示硬件已执行完成。
- 命令回包必须按 command id 和设备身份幂等处理。
- OTA 必须保持 HotGo 的 `hardware_model + firmware_channel` 最新版本模型，不得退回旧后端全局 latest 模型。
- OTA 下行 payload 必须保留硬件兼容字段：版本号、版本名、下载地址、MD5 和文件大小，同时带 HotGo 固件发布引用用于追踪。
- 状态上报触发自动 OTA 必须可配置。默认应保守，直到真实硬件 smoke 通过。
- License 激活不能只是本地状态更新。provider 启用时必须真实调用 provider，保存 provider payload，保存凭证引用，并暴露可重试失败状态。
- 设备激活必须由策略驱动。注册后可以自动尝试激活，但缺少或失败的 provider 步骤不能把设备推进 `activated`。
- RTC/Agent 凭证签发和刷新属于硬件链路，因为设备需要它们进入语音房间并持续会话。
- RTC 凭证刷新可同时提供硬件 API 和 MQTT `refreshCredential` 下发，用于 token 过期前主动刷新。
- AdminOps 必须从 overview、set latest、license retry 扩展为硬件运维能力：设备排查、激活重试、License 重试、MQTT 凭证查看、命令重放、OTA 重试、解绑、禁用、退役和审计查询。
- 所有高风险 Admin 操作必须要求原因并写入审计。Admin 必须调用领域用例，不能直接编辑领域表。
- 配置必须进入 HotGo Mojing 配置链。生产启用能力的必填字段必须在启动或 readiness 检查中校验。
- 配置示例必须使用占位符。真实 secret 从旧后端部署配置迁移到运行时 secret 存储或本机不提交配置，不能写入 markdown 或 tracked example。
- 测试和生产 MQTT 身份隔离是硬要求。多个运行客户端共用 DeviceKey 是已知故障模式，必须测试。
- 实现上优先抽取深模块：用户配网会话编排器、硬件注册编排器、激活策略、Baidu IoT provider、License provider、MQTT 服务端身份 lease、MQTT subscriber、入站消息路由、RTC 凭证签发器、硬件 AdminOps。
- 表结构允许演进，但只围绕全流程必需能力最小化变更：激活前置条件、provider payload、凭证引用、必要 lease 状态、命令 ownership 和 Admin 审计覆盖。
- 生产验收前必须清理或隔离 live DB 测试污染。`tdd-*` 数据不能被当成真实固件或 License 证据。

## 测试决策

- 好的测试验证外部可见行为：API 响应、provider 接口调用、数据库状态迁移、MQTT 发布/订阅效果、readiness、审计记录和真实硬件 smoke 证据。测试不应绑定私有 helper 名称或生成 DAO 细节。
- 配网会话测试覆盖创建、pairing token 校验、过期、取消、重复扫码、错误用户、已绑定冲突、设备注册归因、MQTT 上线归因、成功判定和超时失败。
- 配网相关接口、日志、DB 和测试 fixture 不得包含 WiFi SSID、WiFi 密码或真实家庭网络凭据。
- 注册测试覆盖首次注册、幂等重试、错误注册密钥、重复硬件指纹、缺少硬件指纹、Baidu IoT 创建成功和 Baidu IoT 创建失败。
- 激活测试覆盖 MQTT 凭证准备完成、License 激活完成、provider 失败、本地开发关闭 provider、未激活设备禁止绑定。
- 绑定测试覆盖仅允许已激活设备绑定、已被他人绑定冲突、单用户多设备、默认设备选择、解绑补偿命令、禁用/退役设备拒绝绑定。
- MQTT publisher 测试继续保留已有真实 broker smoke 和重复 DeviceKey 互踢 smoke。
- MQTT subscriber 测试覆盖 topic 解析、`status` 路由、`response` 路由、`log` 路由、畸形 payload、未知消息类型、重连和重复 response 幂等。
- MQTT registry lease 测试覆盖 acquire、heartbeat、release、heartbeat 失败阈值、lease 过期、无身份可用时拒绝启动。
- Baidu IoT provider 测试覆盖请求签名形状、超时映射、create/get/delete/update 行为和 provider 错误映射。生产验收前必须有真实 provider smoke。
- License provider 测试覆盖产品绑定、激活、凭证解码、凭证存储、重试、provider 超时、provider 错误 payload，以及 provider 失败时本地状态不得错误前进。
- 固件/OTA 测试覆盖按型号/渠道选 latest、当前版本相同或更新时不可升级、OTA payload、公网下载 URL、ack success、ack failure、timeout 和状态上报完成。
- RTC 凭证测试覆盖获取凭证、刷新凭证、token 过期、错误设备 token、重新绑定后的设备房间上下文、MQTT `refreshCredential` 命令。
- AdminOps 测试覆盖权限、原因必填、审计写入、调用领域用例、命令重放安全性、激活重试、License 重试、设备禁用/退役和审计查询。
- Readiness 测试覆盖关闭依赖显示 skipped、开启依赖显示 ok/fail、配置校验失败时错误信息清晰。
- 真实硬件验收必须使用 HotGo 原生启动和配置文件驱动设置，不能只用 standalone helper 证明成功。
- 真实硬件验收至少证明一条完整链路：App 创建配网会话 -> App 本地下发 WiFi 和 pairing token -> 硬件联网注册 -> 分配 MQTT -> 激活 License -> 绑定 -> 配网成功 -> MQTT online -> 下发命令 -> 硬件回包 -> OTA -> 固件结果 -> Admin 审计。
- 容量测试决策必须包含高频 MQTT 状态处理、Redis presence TTL、数据库写入节流、命令表增长、审计保留、subscriber 重连和推送事件扇出。

## 不在范围

- 本 PRD 不重写硬件固件内部实现。
- 本 PRD 不保留旧 RuoYi 后端作为 fallback 服务。
- 本 PRD 不迁移与硬件链路无直接关系的 App 身份、聊天、外部服务代理或 Skin 领域能力。
- 本 PRD 不在 tracked 文件、PRD、issue、日志或示例中暴露 provider secret。
- 本 PRD 不要求 HotGo 接收、保存或转发 WiFi SSID、WiFi 密码。
- 本 PRD 不重写硬件 BLE/AP/热点等本地 WiFi 下发实现，只定义 HotGo 侧配网会话、注册归因和状态确认边界。
- 本 PRD 不替换 HotGo 系统 Admin 鉴权或 RBAC。
- 本 PRD 不在 Mojing 设备领域之外创建第二套 Device License 模型。
- 本 PRD 不把 MQTT publish 成功解释为命令执行成功；硬件 ack 仍然异步。
- 本 PRD 不要求在单设备真实 OTA 证明之前实现全量自动 OTA。
- 本 PRD 不要求完整 Kubernetes 或生产发布自动化，只要求 HotGo 运行所需配置和 readiness 能力。

## 补充说明

2026-07-08 live DB 检查结果：

- `backend.devices`：53 条，全部为 `activated`。
- 活跃绑定：27 条。
- 活跃 MQTT 凭证：33 条。
- 设备命令：39 条。
- 固件发布：6 条，latest 固件：2 条。
- `backend.device_licenses`：0 条。
- `backend.admin_operation_audits`：0 条。
- OTA 状态：19 条 `completed`，34 条 `idle`。
- 命令状态包括成功和失败的 `volume_set`、成功的 `capture_photo`，以及停留在 `sent` 的 `user_unbind`。

这组 DB 证据说明：当前 HotGo 已有表和部分命令/OTA 状态，但 License/Admin 和激活语义还没有被生产行为证明。

配置迁移来源：

- MQTT 服务端身份和 broker 设置来自旧后端 `mqtt` 与 `mqtt.iotcore` 配置。
- MQTT registry lease 设置来自旧后端 `mqtt.registry` 配置和 mqtt-key-registry 脚本。
- Baidu IoT 设备 provisioning 设置来自旧后端 `baidu.iot.openapi` 配置。
- 设备注册密钥和默认设备注册策略参考旧后端 `yudao.device` 配置；Device Token 在 HotGo 中默认长期有效，解绑或换绑时主动撤销，设备禁用或退役后拒绝鉴权。
- 固件公网 base URL 和 auto-OTA 开关来自旧后端 `yudao.firmware` 配置。
- Volc TOS endpoint、公网 endpoint、region、照片 bucket、固件 bucket、预签名有效期、上传校验和文件约束来自旧后端 `volc.tos` 配置。
- Volc RTC app、License、ASR、TTS、LLM 转发、Agent backend、callback、房间超时和凭证刷新设置来自旧后端 `volc.rtc` 配置。
- public host、public base URL 和 callback path 拼接来自旧后端 `mojing.public` 配置和脚本。
- VKE ConfigMap/Secret 模板是配置来源示例，但 secret 必须通过 HotGo 运行时 secret 机制迁移，不能复制进 PRD 或 issue markdown。

HotGo 必需配置组：

- `mojing.deviceMqtt`：从当前 publisher-only 形态扩展出后端身份模式、registry lease、subscribe topic、reconnect、clean session、keepalive、publish timeout 和 subscribe timeout。
- `mojing.baiduIotOpenApi`：endpoint、access key 引用、secret 引用、IoT Core id、region、device template id、HTTP timeout。
- `mojing.devicePairing`：pairing token TTL、配网会话有效期、轮询间隔建议、超时策略、取消/重试策略、是否要求注册携带 pairing token。
- `mojing.deviceRegistration`：registration secret 引用、设备编码生成策略、激活行为开关；Device Token 不配置 TTL。
- `mojing.deviceLicense`：provider enablement、provider type、license type、provider device type、retry policy、credential storage policy。
- `mojing.volcRtc`：app id、凭证引用、API version、License flags、ASR/TTS/LLM 设置、agent backend URL、callback base URL、签名和房间超时。
- `mojing.volcTos`：endpoint、公网 endpoint、region、照片 bucket、固件 bucket、凭证引用、预签名有效期和文件约束。
- `mojing.firmware`：public server base URL、auto-OTA-on-status 开关、固件存储策略。
- `mojing.public`：public host、base URL、agent-forward path、Volc callback path、photo upload path。
- `mojing.hardwareAdmin`：审计保留策略、高风险操作原因策略、重试/重放限制。

建议从本 PRD 继续拆分的 issue：

1. 硬件配置迁移与 readiness 校验。
2. 设备注册与 Baidu IoT 凭证分配。
2a. 用户配网会话与状态确认。
3. 设备 token 鉴权与硬件专用 API 门禁。
4. Device License provider 绑定/激活与凭证存储。
5. 设备激活策略与绑定门禁。
6. MQTT 后端身份 registry lease 与 publisher/subscriber 启动。
7. MQTT 入站路由：`status`、`response`、`log`、`data`。
8. OTA 真实硬件验收与 auto-OTA 策略。
9. 火山 RTC 对话房间、StartVoiceChat 与 Agent 转发链路。
10. Admin 硬件运维操作与审计补完。
11. 端到端真实硬件 smoke gate 与 live DB 测试数据清理。

完整 PRD 的验收标准：HotGo 能原生启动，从 HotGo 配置链读取所有必需配置，报告依赖 readiness，并在不使用旧后端、不把 standalone helper 当主运行时的前提下，跑通真实设备全流程。
