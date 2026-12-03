# HotGo 后端本体重构 PRD

Status: ready-for-agent

## 问题背景

魔镜现有 RuoYi 后端承载了 App 用户、设备、MQTT、聊天、任务、报告、固件、文件、后台管理等能力。现在目标是切换到 HotGo，但不能把历史复杂度原样搬过来，也不能留下长期双轨包装层。

本次重构要先把 HotGo 后端本体的结构、接口、领域边界、数据权属、实时链路和可观测性定清楚，然后按这些规范逐步开发。设计遵循最佳最简、清晰分层和百万用户量级推演，不为假想需求预留复杂结构。

用户侧最核心的问题是：微信小程序和移动 App 登录后都要能稳定看到自己的多台魔镜、设备状态、聊天消息、硬件对话、任务进度、深度报告、肌肤日记、皮肤分析、护肤柜和通知；Agent 在硬件拍照链路里必须直接拿到长期有效的图片 URL；前端页面需要展示和更新外部服务数据，但数据权威必须清晰。

## 解决方案

HotGo 保持一个可运行单体，内部按未来可拆服务边界组织。后端本体覆盖 App 鉴权、设备、MQTT 链路、会话消息、任务投影、实时推送、外部服务代理、OTA/固件、火山/TOS/媒体、后台管理和可观测性。

规范文件纳入本 PRD 的执行内容。后续代码开发必须先对齐这些规范：

1. `00-HotGo后端设计总纲.md`
2. `01-代码结构与分层设计规范.md`
3. `02-App接口与实时通信设计规范.md`
4. `03-领域边界与数据权属设计规范.md`
5. `04-任务MQ与外部服务接入设计规范.md`
6. `05-设备与硬件链路设计规范.md`
7. `06-数据库与迁移设计规范.md`
8. `07-错误码Trace与可观测性设计规范.md`
9. `08-测试验收与配置设计规范.md`
10. `09-外部服务数据前端展示设计规范.md`

最终形态：

- `/app-api` 是目标 App API 前缀。
- App 用户体系独立于 HotGo 后台管理员体系。
- HotGo App API 是前端唯一后端入口，前端不直接调用 DeepResearch、SkinDiary、SkinPhotoProcessor、SkinProcessor、SkinVault。
- HotGo 不直连外部服务业务表，外部服务结果通过服务 API 读取和更新。
- 一个 App 用户可以拥有多台魔镜，一台魔镜同一时刻只有一个 owner，默认魔镜属于绑定关系。
- MQTT 设备链路由设备领域收口，命令状态进入读模型，拍照成功返回长期有效 `photo_url` 给 Agent。
- 主对话仍走 HTTP-SSE；Centrifuge 负责任务、通知、设备、消息同步提醒等 WSS 状态推送。
- 硬件对话最终文本、图片和助手回复必须进入 HotGo 会话消息或同步补拉链路，前端能实时显示或回来后补拉。
- Kafka 状态投影写入 `backend_tasks` 和通知，任务结果通过 `service_domain + content_id` 定位外部服务。
- 固件、License、媒体资产、后台管理、错误码、`trace_id` 和健康检查按目标规范实现。

## 用户故事

1. 作为 App 用户，我希望微信小程序可以一键登录，这样在小程序端可以快速进入魔镜服务。
2. 作为 App 用户，我希望移动 App 可以用手机号验证码、邮箱验证码或账号密码登录，这样不同使用场景都有稳定入口。
3. 作为 App 用户，我希望 token 刷新可靠，这样正常使用时不会频繁掉登录。
4. 作为 App 用户，我希望可以注销账号，这样账号生命周期由后端明确控制。
5. 作为 App 用户，我希望可以查看和更新用户资料，这样 App 里的身份信息是正确的。
6. 作为 App 用户，我希望每个 App API 都从 token 里识别当前用户，这样前端不需要也不能传 `user_id` 当权限依据。
7. 作为运营人员，我希望 App 用户和 HotGo 后台管理员完全分开，这样客户身份和后台权限不会混在一起。
8. 作为 App 用户，我希望可以注册或激活魔镜设备，这样后端能识别真实硬件。
9. 作为 App 用户，我希望登录后可以绑定魔镜，这样这台魔镜能归属于我。
10. 作为 App 用户，我希望设备已被他人绑定时返回明确冲突，这样不会发生静默转移 owner。
11. 作为 App 用户，我希望一个账号能拥有多台魔镜，这样家庭、多房间等场景可以成立。
12. 作为 App 用户，我希望可以设置默认魔镜，这样 App 流程能快速选择主设备。
13. 作为 App 用户，我希望可以解绑魔镜，这样它不再出现在我的设备列表里。
14. 作为硬件端，我希望使用后端签发的设备凭证，这样 MQTT 连接身份由 HotGo 控制。
15. 作为硬件端，我希望设备注册、激活和在线离线状态分开，这样生命周期和运行态不会混淆。
16. 作为 App 用户，我希望看到设备在线状态，这样知道魔镜是否能接收命令。
17. 作为 App 用户，我希望看到设备状态快照，这样电量、固件等设备事实能被展示。
18. 作为 App 用户，我希望设备命令状态可查询，这样知道一次操作是已接收、已下发、已确认还是已超时。
19. 作为 Agent，我希望有 HotGo 内部设备命令接口，这样对话中可以请求后端下发硬件命令。
20. 作为 Agent，我希望 `capture_photo` 成功时直接返回长期有效的 `photo_url`，这样后续视觉理解可以继续使用这张图。
21. 作为硬件端，我希望拍照上传有上传租约控制，这样上传地址、对象 key 和有效期由 HotGo 管理。
22. 作为 App 用户，我希望硬件触发的对话能实时显示到前端页面，这样镜子端交互在 App 里可见。
23. 作为 App 用户，我希望硬件对话消息断线后也能同步补拉，这样关闭页面或断网时不会丢消息。
24. 作为 App 用户，我希望聊天消息通过 SSE 流式返回，这样助手回复能逐步显示。
25. 作为 App 用户，我希望最终聊天消息必须落库，这样历史消息和同步链路可靠。
26. 作为 App 用户，我希望图片和语音都归入媒体资产，这样文件能力不会散落在各个业务域里。
27. 作为 App 用户，我希望任务进度能实时更新，这样长任务不会看起来卡死。
28. 作为 App 用户，我希望能查看任务列表和任务详情，这样能找回历史报告和操作记录。
29. 作为 App 用户，我希望任务完成后有结果入口，这样能跳到正确报告或页面。
30. 作为 App 用户，我希望任务失败时展示稳定错误原因，这样能判断是否重试或联系支持。
31. 作为 App 用户，我希望任务完成、设备状态、固件结果等能生成通知，这样重要变化不会漏掉。
32. 作为 App 用户，我希望未读通知能同步，这样红点和通知列表保持一致。
33. 作为前端开发者，我希望 Centrifuge 事件只是提醒而不是最终权威，这样重连和断线补拉更简单。
34. 作为前端开发者，我希望 `/messages/sync` 返回服务端权威消息顺序，这样本地临时消息能和服务端状态对齐。
35. 作为前端开发者，我希望 `/app-api` 响应壳和错误契约稳定，这样旧系统里散落的响应假设可以消失。
36. 作为外部服务页面用户，我希望 HotGo 通过 DeepResearch、SkinDiary、SkinPhotoProcessor、SkinProcessor、SkinVault 各自 API 读取页面数据，这样报告、日记、图片处理、皮肤分析和护肤柜都经过后端校验。
37. 作为外部服务页面用户，我希望允许修改的字段或动作通过 HotGo 更新到对应外部服务，这样前端更新不会绕过后端授权。
38. 作为后端开发者，我希望用 `service_domain + content_id` 定位外部服务结果，这样 DeepResearch、SkinDiary、SkinPhotoProcessor、SkinProcessor、SkinVault 使用同一套结果入口模型。
39. 作为后端开发者，我希望 HotGo 不直写外部服务表，这样每个外部服务能保持自己的数据权威。
40. 作为运营人员，我希望任务投影具备幂等能力，这样 Kafka 重试不会制造重复通知。
41. 作为运营人员，我希望后台能管理设备，这样可以排查绑定、状态快照和命令失败。
42. 作为运营人员，我希望后台能管理设备 License，这样可以诊断 License 绑定和激活问题。
43. 作为运营人员，我希望后台能管理固件，这样版本发布、最新版设置和 OTA 命令可控。
44. 作为运营人员，我希望后台能查看任务和 MQ 状态，这样失败投影可以重放或补偿。
45. 作为运营人员，我希望高风险后台操作必须审计，这样设备转移、固件发布、任务重放都有记录。
46. 作为硬件端，我希望可以查询最新固件并接收 OTA 命令，这样升级由后端控制。
47. 作为硬件端，我希望状态上报能更新固件状态，这样 OTA 进度在后台和 App 中可见。
48. 作为后端开发者，我希望媒体资产提供稳定 URL，这样 Agent、App、Admin 不依赖会过期的短链接。
49. 作为后端开发者，我希望 TOS 和火山能力都收敛到 HotGo 适配器后面，这样密钥、回调和文件逻辑不会扩散。
50. 作为运维人员，我希望有 `/health`、`/ready` 和 `/version`，这样部署和故障排查更可靠。
51. 作为运维人员，我希望 `trace_id` 贯穿 HTTP、SSE、Kafka、MQTT 和 Centrifuge，这样一个用户问题能端到端追踪。
52. 作为运维人员，我希望日志包含结构化业务 ID，这样设备、任务、命令、消息问题都能检索。
53. 作为后端开发者，我希望数据库索引面向百万级高读场景设计，这样常用 App 查询不依赖昂贵 join。
54. 作为后端开发者，我希望高频在线状态和生命周期表分离，这样 heartbeat 不会造成数据库写放大。
55. 作为未来服务负责人，我希望 HotGo 内部按可拆服务边界组织，这样以后从单体拆服务时不用重写领域模型。

## 实现决策

- HotGo 当前保持一个可运行单体，内部按 App 身份、设备、MQTT 适配、媒体资产、会话消息、实时推送、任务投影、外部服务代理、固件/License、Admin、可观测性组织。
- 遵循 HotGo 现有 GoFrame 分层：API 契约、controller、service 接口、logic 实现、DAO/model、基础设施适配器。Mojing 新业务不能变成页面 CRUD 堆叠。
- `/app-api` 是目标 App 契约前缀。除已明确登记的迁移 issue 外，不新增历史路径入口；所有新增入口直接落到目标 App 契约。
- App 身份体系不复用 HotGo 后台管理员表。App 用户、登录身份、客户端平台、token 会话、当前用户上下文独立存在。
- 客户端平台至少包括微信小程序和移动 App；登录身份至少包括微信小程序一键登录、手机号验证码、邮箱验证码和账号密码。
- App API 从 token 上下文获取用户权限。前端和硬件端不能传 `user_id` 当可信权限依据。
- 设备注册、激活、绑定、解绑、默认魔镜、状态快照、命令、License、固件都归设备领域。
- 一个 App 用户可以拥有多台魔镜。一台魔镜同一时刻只有一个活跃 owner。默认魔镜存放在活跃绑定关系上。
- 设备绑定冲突返回明确业务冲突。后端不做静默 owner 转移。
- 解绑时先移除后端绑定关系。硬件 `user_unbind` 是异步补偿。
- 设备生命周期和运行态连接分离。在线状态使用 Redis Presence/TTL 和低频快照，设备主记录不因每次心跳更新。
- MQTT 命令接口返回 accepted 状态和 `command_id`，不同步等待硬件 ack。
- 设备命令状态为 `accepted`、`sent`、`ack_success`、`ack_failed`、`timeout`、`cancelled`。
- 有结果的命令在命令读模型里保存结果引用。文件和对象访问权威归媒体资产。
- Agent 通过集群内私网调用 HotGo 内部设备命令接口。这个 Agent 到 HotGo 的私网调用不额外设计 App/admin/internal token。
- `capture_photo` 成功时直接向 Agent 返回 `photo_ready.photo_url`。这个 URL 必须长期有效，并能作为 Agent 视觉输入。
- 硬件照片上传使用上传租约控制上传目标、对象 key 和过期时间。上传租约只解决上传控制，不是长期图片访问契约。
- 媒体资产提供稳定访问 URL 或受控下载代理 URL。短期预签名 URL 不作为 Agent 的长期图片输入。
- 主聊天和报告对话流式返回继续使用 HTTP-SSE。Centrifuge 不承载主对话 token 流。
- Centrifuge 用于 WSS 连接、频道权限、Presence、通知、任务更新、设备更新、命令更新、消息同步提醒。
- 实时事件只是提醒。任务提醒的 App 必需字段只有 `task_id`；`status/stage` 只做即时 UI 提示，断线或重连后的权威数据来自 REST 同步和历史接口。
- 硬件对话必须作为最终可见消息或可同步事实进入会话消息领域，不能只留在 Agent runtime。
- SSE 可以流式返回 token，但最终可见 assistant 消息必须落库。
- 消息顺序由服务端 `message_seq` 或等价服务端游标决定。
- 任务投影负责用户可见状态、阶段、摘要和结果入口。外部服务负责结果正文。
- Kafka 状态事件幂等投影到 `backend_tasks`、`mq_consumed_messages` 和通知。
- 任务状态只使用 Kafka 六事件状态：`requested/accepted/progress/completed/failed/cancelled`；阶段差异放 `stage`，不使用 `progress_percent`、心跳或秒级事件表达任务进度。
- `task_id` 是长任务关联键。`trace_id` 是调用链排查键。二者不能合并。
- 结果读取使用 `service_domain + content_id`，可选带 `render_view_id`。
- 外部服务页面通过 HotGo App API 读写，HotGo 再调用 DeepResearch、SkinDiary、SkinPhotoProcessor、SkinProcessor、SkinVault 对应 API。HotGo 不直读或直写外部服务表。
- 外部服务更新必须是明确字段或明确动作，并做白名单校验，不能任意 JSON 透传。
- DeepResearch、SkinDiary、SkinPhotoProcessor、SkinProcessor、SkinVault 各自有独立 HotGo 客户端适配器，用于超时、重试、错误映射和 trace 传播。
- 固件发布按硬件型号、渠道、版本和版本号建模。目标设计不是全局一个 latest 版本。
- OTA 由固件发布状态、设备命令和设备固件状态上报共同控制。
- Mojing 设备 License 是设备领域概念，不复用 HotGo 系统服务 License 表。
- Admin 是后台入口壳，复用 HotGo admin 登录和 RBAC，但业务操作调用各领域 admin 用例。
- 高风险 Admin 操作必须有权限、原因、审计记录和 `trace_id`。
- 错误码是稳定程序契约。中文错误文案只用于展示，不能驱动程序分支。
- HTTP、SSE、Kafka、MQTT、Centrifuge、TOS/火山、外部服务 HTTP 等关键边界都必须携带或生成 `trace_id`。
- 健康检查区分 `/health`、`/ready`、`/version`。
- 数据库设计面向高频读路径。高查询、低更新字段允许有边界冗余，使用空间换时间；冗余字段必须有来源、刷新时机和失效规则。
- 外部业务 ID 保持字符串。不能强制把 Kafka、MQTT 或外部服务 ID 转成 UUID 数据库类型。

## 测试决策

- 好的测试应该验证外部可见行为：API 响应、状态迁移、DB 投影、事件投递、同步结果和错误契约，而不是绑定内部 helper 名称或生成 DAO 细节。
- App 身份测试覆盖微信小程序一键登录、手机号验证码登录、邮箱验证码登录、账号密码登录、token 刷新、token 过期、登出、当前用户上下文、跨平台会话和禁止前端伪造用户。
- 设备领域测试覆盖注册、激活、绑定、冲突、解绑、多设备列表、默认魔镜、生命周期和运行态分离。
- 设备命令测试覆盖 accepted、sent、ack success、ack failed、timeout、cancelled 和结果引用创建。
- 拍照测试覆盖上传租约过期、硬件照片回包、媒体资产创建、返回给 Agent 的长期 `photo_url`、App 展示 URL 解析。
- 聊天/SSE 测试覆盖流式返回前的用户消息落库、最终 assistant 消息落库、SSE 错误事件和重连后的历史对齐。
- 硬件对话测试覆盖 Agent 工具结果、photo-ready 回调、最终消息落库和前端同步可见性。
- Centrifuge 测试覆盖 token 签发、频道授权、事件 envelope，以及事件只作为 REST 同步提醒；任务事件不能依赖 `sync_path` 判断状态。
- 任务投影测试覆盖 Kafka 幂等、状态迁移、终态保护、重复事件处理、通知去重和结果元数据投影。
- 外部服务代理测试覆盖 DeepResearch、SkinDiary、SkinPhotoProcessor、SkinProcessor、SkinVault 的结果读取、字段/动作更新白名单、超时映射和外部 404 映射。
- 媒体测试覆盖稳定 URL 生成、短期上传 URL 分离、对象 key 归属和密钥不泄露。
- 固件/OTA 测试覆盖版本约束、按型号/渠道选择最新版、OTA 命令生成和设备状态上报更新。
- License 测试覆盖绑定、激活、失败、重试和审计，并确认不使用 HotGo 系统服务 License 表。
- Admin 测试覆盖权限、原因必填的高危操作、审计记录，以及 Admin 调用领域用例而不是直接改表。
- 可观测性测试覆盖 `trace_id` 在代表性 HTTP、Kafka、MQTT 链路里的传播，必要时检查结构化日志和 health/ready 响应形状。
- 数据库测试或 migration 检查覆盖唯一约束、高频索引、活跃/默认记录的部分唯一约束和幂等键。
- 冒烟测试至少覆盖一条端到端链路：App 登录 -> 设备列表 -> 聊天 SSE -> Agent 触发拍照 -> MQTT 回包 -> 长期图片 URL -> 最终消息同步。

## 不在范围内

- 本 PRD 不重写 Agent 内部、外部服务内部、前端页面或硬件固件。
- 不把 RuoYi 历史实现细节保留成长期双轨层。
- 不让前端直接暴露或调用 DeepResearch、SkinDiary、SkinPhotoProcessor、SkinProcessor、SkinVault API。
- 不允许 HotGo 直接读写外部服务业务表。
- 不把主聊天 HTTP-SSE 替换成 Centrifuge。
- 不把 App 用户和 HotGo 后台管理员合并成一套用户体系。
- 不在本 PRD 里设计完整生产 Kubernetes、CI/CD、自动扩缩容和全量基础设施发布。
- 不在本 PRD 文件中编写最终 SQL migration。SQL 工作应按数据库与索引规范另行执行。

## 补充说明

本 PRD 描述的是完整目标后端内容，不只是一阶段。后续实现可以拆成小的纵向 issue，但每个 issue 都必须守住这里定义的最终边界。

推荐实现顺序：

1. 建立 HotGo Mojing 模块结构、App 错误/trace 响应壳、health/ready/version 和数据库 migration 基线。
2. 实现 App 身份和当前用户上下文。
3. 实现设备注册、激活、绑定、多设备列表和默认魔镜。
4. 实现 MQTT 凭证/命令生命周期、硬件照片回包和媒体资产稳定 URL。
5. 实现聊天会话、消息、SSE 边界和硬件对话消息同步。
6. 实现 Centrifuge token、频道和实时提醒事件。
7. 实现 Kafka 任务投影、任务 API、通知 API 和结果入口读取。
8. 实现 DeepResearch、SkinDiary、SkinPhotoProcessor、SkinProcessor、SkinVault 外部服务代理客户端。
9. 实现固件/OTA 和设备 License。
10. 实现 Admin 模块、审计、补偿和运维视图。

## 实施进度记录

2026-07-07：

- 推荐实现顺序第 9 项已完成 issue 19-20：固件/OTA、真实 MQTT 下发、设备 License 闭环。
- 推荐实现顺序第 10 项已完成 issue 21：Admin 运维入口、固件 set latest、License retry 和审计记录。
- 19-21 验收证据见：[19-21-mqtt-ota-license-admin-20260707175345.md](acceptance/19-21-mqtt-ota-license-admin-20260707175345.md)。
- 真实 MQTT 验收已覆盖百度 IoT Core publish、重复 DeviceKey 互踢、短窗口持续占用观察、HotGo 业务路径真实 publish 和 `/ready` 的 `device_mqtt` 依赖状态。

2026-07-08 校正：

- issue 19-21 的验收范围应理解为 HotGo 侧固件/OTA 模型、License 状态模型、AdminOps 最小入口和真实 MQTT 下发能力；它们不等于完整硬件生产闭环。
- 旧后端还包含 Baidu IoT 设备/凭证分配、真实 License provider 绑定激活、设备注册密钥、设备 token 鉴权、MQTT 常驻订阅回包、MQTT registry lease、RTC/Agent 凭证和更完整 Admin 运维能力。
- 硬件生产闭环补完已单独发布 PRD：[HotGo 硬件生产闭环补完 PRD](../hotgo-backend-hardware-completion/PRD.md)。

核心原则很简单：HotGo 要成为魔镜产品后端的清晰中心，不是历史后端的包装壳。已上线外部依赖需要迁移时必须单独建 issue，写清保留原因、删除条件和验收证据；目标代码和目标数据模型保持最佳、简单、可拆。
