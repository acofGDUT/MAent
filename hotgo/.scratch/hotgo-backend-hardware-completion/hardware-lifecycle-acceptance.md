# 硬件全生命周期分阶段验收

Status: drafting

本验收按业务阶段逐步执行。App、HotGo 和外部服务使用真实边界，设备端固件暂由出厂态设备模拟器替代；模拟器不得直接写 HotGo 数据库。

完整的旧后端/现 HotGo 十阶段时序对照、逐阶段验收方式和硬件厂商联调指南见 `hardware-lifecycle-old-vs-new-and-vendor-guide.md`。

## 阶段顺序

1. 出厂
2. 用户配网
3. 设备注册
4. MQTT 上线
5. License / 激活
6. 用户绑定
7. 配网完成
8. 对话
9. 设备控制
10. OTA

## 01 出厂

### 目标

证明模拟器具备一台出厂态设备应有的本地身份材料，但尚未获得任何 HotGo、Baidu IoT 或 Volc 运行身份。

### 已确认

- 模拟器只替代设备端固件，不替代 App、HotGo 或外部服务。
- 模拟器作为 HotGo 仓库内的独立黑盒工具实现，路径为 `server/scripts/mojing_device_simulator/`。
- 模拟器不得引用 HotGo 内部 service 或数据库包；对外生命周期只能通过正式 HTTP、MQTT 和外部服务边界推进。
- 模拟器初始持有稳定硬件指纹、设备密钥对和测试批次出厂注册密钥。
- 普通重启仍代表同一台设备，重启前后硬件指纹和设备密钥对必须保持不变。
- 每个模拟设备首次启动生成独立虚拟 MAC 作为硬件指纹，并持久化到该模拟设备自己的本地状态；不得使用宿主机真实 MAC。
- 虚拟 MAC 使用 12 位十六进制规范形式，并设置为本地管理、单播地址，避免冒充真实厂商网卡地址。
- 测试批次出厂注册密钥由验收操作者预先生成，并分别配置给 HotGo 和模拟设备；模拟设备不得直接读取 HotGo 配置来获得该密钥。
- 模拟设备使用工作区外、权限为 `0600` 的独立 Secret 文件模拟工厂写入的受控设备存储；启动参数只传文件路径。
- 出厂阶段不得预置 `deviceCode`、设备 Token、MQTT 凭证、License 或用户绑定。

### 待确认

- 恢复出厂时哪些材料保留、清除或重新生成。

### 验收证据

- 首次启动前不存在模拟设备状态；首次启动后生成虚拟 MAC 和设备密钥对。
- 连续两次普通启动输出相同的规范化虚拟 MAC 和公钥指纹。
- 两个独立模拟设备实例生成不同的虚拟 MAC。
- 模拟器状态中不存在 `deviceCode`、设备 Token、MQTT 凭证、License 或用户绑定。
- Secret 文件位于工作区外，文件权限为 `0600`，普通状态文件中不复制出厂注册密钥。
- 出厂注册密钥和设备私钥不得出现在控制台、验收报告或 Git 跟踪文件中。

### 实现与验证记录 2026-07-10

- 已新增独立黑盒模拟器 `server/scripts/mojing_device_simulator/`；当前只实现出厂阶段，不引用 HotGo 内部 service 或数据库包。
- 首次启动生成本地管理、单播虚拟 MAC 和 RSA 2048 设备密钥对；状态文件和私钥文件权限均为 `0600`，状态目录权限为 `0700`。
- 普通重启会验证私钥与已保存公钥身份一致；状态或私钥只剩一项时拒绝自动重建，防止静默变成另一台设备。
- Secret 文件只做存在性、非空和权限校验；公开输出只显示 `loaded`，不复制、不打印实际值。
- 已执行：

```bash
cd /Volumes/tiancai/魔镜重构/hotgo/server
go test -count=1 ./scripts/mojing_device_simulator
go vet ./scripts/mojing_device_simulator
```

- 结果：通过。测试覆盖重启身份不变、两个实例身份不同、Secret 文件权限拒绝、残缺身份拒绝和敏感/后端身份字段不进入普通状态。

### 阶段结论

阶段 01“出厂”的当前验收范围已通过。恢复出厂不是普通重启，语义留到全生命周期末端单独确认，不阻塞进入阶段 02。

## 02 用户配网

### 目标

证明同一个真实 App 用户能够通过 HotGo 正式接口发起一条新的配网会话，并把本次会话的 Pairing Token 交给出厂态设备模拟器；HotGo 不接收、不保存网络凭据。

### 已确认

- 整个硬件生命周期复用同一个固定验收用户，不把用户注册本身纳入硬件生命周期。
- 固定用户必须通过 HotGo 正式登录接口获得真实 App Token；允许验证码来源使用测试值，但不得伪造登录响应、Token 或用户会话。
- 每轮验收创建新的配网会话和新的出厂态模拟设备，不复用历史配网证据冒充本轮成功。
- 第一轮由黑盒 HTTP 客户端扮演 App，调用与小程序相同的 HotGo 正式接口；不得调用 HotGo 内部 service 或直接写数据库。
- 真实小程序页面验收在后端和设备生命周期闭环跑通后追加，不阻塞第一轮分阶段验收。
- 产品本地配网传输继续采用设备 AP 热点 + TCP；不在本轮切换 BLE、SmartConfig 或其他传输方式。
- 第一轮模拟验收只模拟 AP 热点这一网络边界，不要求普通进程在宿主机上真正创建 WiFi 热点；设备模拟器必须运行真实 TCP Server，App 模拟客户端必须通过真实 TCP Socket 完成指令收发。
- 真机联调时再验收设备实际创建 AP、手机连接指定热点以及热点网络可达性；第一轮模拟验收不能作为真实 AP 无线链路已经通过的证据。
- 设备 AP 网关地址统一为 `192.168.4.1`，TCP 服务端口统一为 `9999`；旧页面和临时文档中的 `192.168.10.1:8888` 不再作为当前验收基准。
- 出厂二维码和 AP 热点名称使用由硬件指纹派生的稳定 `device_sn`；它只表示注册前的本地设备身份，不是 HotGo 注册成功后生成的 `deviceCode`。
- AP 热点名称使用 `MoJing_{device_sn}_AP`；App 不得把其中的 `device_sn` 当作后端设备编码查询或绑定。
- `device_sn` 固定为硬件 MAC 的完整 12 位大写无分隔形式。例如硬件指纹 `02:A1:B2:C3:D4:E5` 对应 `02A1B2C3D4E5`，不得截短为四位或八位。
- 出厂二维码 JSON 固定包含 `device_sn`、`ip`、`port`，例如 `{"device_sn":"02A1B2C3D4E5","ip":"192.168.4.1","port":9999}`。
- App 到设备的本地配网协议沿用旧 `set_wifi` 指令，并在原有 `ssid`、`psk` 上增加 `pairing_session_id` 和 `pairing_token`。
- 本地配网指令不得携带用户 ID、App Token、出厂注册密钥或设备公钥；出厂注册密钥和设备密钥对由设备自身持有。
- TCP 请求和响应均为 UTF-8 JSON。App 到设备的请求发送一个完整 JSON 对象且不追加换行；设备到 App 的响应发送一个完整 JSON 对象并以 `\n` 结束。
- 请求和响应通过原样返回的 `command_id` 关联。模拟器和测试客户端必须正确处理 TCP 拆包、粘包，不能把一次 Socket `Read` 等同于一条完整业务消息。
- `set_wifi` 只负责把 `ssid`、`psk`、`pairing_session_id`、`pairing_token` 交给设备；App 完成发送后调用 HotGo 的 `wifi-sent` 接口，会话进入 `wifi_sent`，页面显示“设备正在连接网络”。
- 不新增独立 `wifi_connected` 状态，也不把 `set_wifi` 回包当作设备已经联网的证据。设备随后成功访问 HotGo 并完成注册时，会话进入 `device_registered`，该状态同时客观证明设备已经联网。
- WiFi 错误导致设备无法注册时，会话最终进入 `timeout`；App 据此提示重新配网。HotGo 全程不接收、不保存 WiFi 名称或密码。

### 待确认

- `scan_wifi` 列表和错误回包的最终字段约束。

### 验收证据

- 模拟器监听真实 TCP 端口，App 模拟客户端通过 Socket 连接并完成 `scan_wifi`、`set_wifi` 请求与响应；不得用进程内函数调用冒充 TCP 通信。
- TCP 测试至少覆盖请求拆成多次写入、多个请求合并写入和响应按 `command_id` 正确关联。
- 模拟验收报告明确标注“AP 热点边界未做无线层实测”，避免把 TCP 通过误报为真实 AP 链路通过。
- 待其余决策确认后补充登录、创建会话、`wifi_sent`、会话状态、模拟器收件和 WiFi 凭据不进入 HotGo 的断言。

### 最简状态推进

`pending -> wifi_sent -> device_registered -> mqtt_online -> activated -> bound -> success`

- `wifi_sent` 只表示本地 WiFi 配置已经发给设备，尚未证明设备联网。
- `device_registered` 表示设备已经联网并完成 HotGo 注册。
- `success` 表示注册、MQTT、激活和用户绑定全部完成。

### 实现与验证记录 2026-07-10

- 出厂态模拟器已增加可选 `-listen` 参数，用真实 TCP Server 模拟设备本地配网端口；本机测试可监听 `127.0.0.1:9999`，产品协议地址仍为 `192.168.4.1:9999`。
- 模拟器公开状态已增加稳定 `device_sn`、`MoJing_{device_sn}_AP`、AP IP 和 TCP 端口，不把它们误写成 HotGo `deviceCode`。
- 已实现 `heartbeat`、`scan_wifi` 和扩展后的 `set_wifi`；`set_wifi` 强制要求 Pairing Session ID 和 Pairing Token，并把 WiFi 与会话材料只保存到模拟设备自己的 `0600` 本地状态文件。
- 已执行 `go test -count=1 ./scripts/mojing_device_simulator` 和 `go vet ./scripts/mojing_device_simulator`，结果通过。测试使用真实回环 TCP Socket，覆盖请求拆包、请求粘包、换行响应、`command_id` 关联、缺少 Pairing 材料拒绝和本地状态文件权限。

### 当前阶段结论

阶段 02“用户配网”已通过。2026-07-10 使用公网 HotGo `http://118.145.191.187/api` 完成固定验收用户真实验证码事件与登录；创建会话后状态为 `pending`，真实 TCP Socket 下发 `set_wifi` 后模拟设备安全保存网络和 Pairing 材料，App 再调用正式 `wifi-sent` 接口，最终查询状态为 `wifi_sent` 且存在 `wifi_sent_at`。本轮没有调用设备注册接口，没有用后续状态冒充阶段 02 成功。

本轮验收设备 `device_sn=B20C63A8890F`，Pairing Session ID 为 `656050d1-d8ca-434f-a133-a71422b6ee4d`；Pairing Token、WiFi 密码和出厂注册密钥未写入验收文档或控制台。完整证据见 `evidence/02-user-provisioning-20260710.md`。

## 03 设备注册

### 目标

证明同一台模拟设备能够使用自身持有的硬件指纹、公钥、出厂注册密钥和本轮 Pairing Token 调用 HotGo 正式注册接口，获得 HotGo 设备身份和 Baidu IoT MQTT 凭证，并把会话推进到 `device_registered`。

### 已确认

- 注册由设备发起，不携带用户 ID、App Token、SSID 或 PSK。
- 请求使用正式 `POST /internal/devices/register`，设备不能直接写 HotGo 数据库，也不能提交自造 MQTT 凭证绕过 Baidu IoT provisioning。
- 注册成功前，模拟设备不得保存或输出 `deviceCode`、设备 Token、MQTT DeviceKey/Secret。
- 注册失败时 Pairing Session 不得进入 `device_registered`，模拟设备不得生成伪造后端身份。

### 实现与验证记录 2026-07-10

- 模拟器已增加 `-backend-base-url` 注册模式，从受保护的出厂状态和本地配网状态构造注册请求；公开输出只包含设备 ID、设备编码以及凭证是否存在，不输出实际 Device Token 或 MQTT Secret。
- HTTP 合约测试验证请求只包含设备自有注册材料和 Pairing 材料，不含 WiFi、用户 ID、App Token；成功身份只保存到权限 `0600` 的 `backend-identity.json`，业务失败不生成该文件。
- 模拟器已对齐两种 HotGo 成功包装：正式内部路由的 `code="OK"` + `data` 直接结果，以及历史 `code=0` + `data.result` 包装；业务失败仍过滤非公开后端错误，避免把 SQL 等内部详情打印到设备控制台。
- 已实现生产 `internal/adapter/baiduiot` adapter，使用 BCE Auth v1 调用 Baidu IoT Core 创建设备；同名设备存在时通过重置 Secret 完成可重试交付。
- 生产启动会注入真实 provider；`/ready` 同时验证 Baidu 配置和生产 provider 已装配，不再只验证配置可解析。
- 设备首次写入使用 `provisioning` 中间态；只有 Baidu provider、MQTT 凭证、设备当前状态和错误清理全部成功后才进入 `registered`。provider 失败测试已断言设备停留在 `provisioning`。
- 已执行 `go test -count=1 ./scripts/mojing_device_simulator` 和 `go vet ./scripts/mojing_device_simulator`，结果通过。

### 真实验收结果

- 修复前的失败证据保留在 `evidence/03-device-registration-20260710.md`：当时生产进程未装配 provider，且失败设备被过早标记为 `registered`。
- 真实 Baidu provider smoke 已用现行 `config.yaml` 创建并删除一台临时 IoT 设备，证明 AK/SK、IoTCore、设备模板和 BCE 签名链路可用。
- 已部署镜像 `hotgo:baidu-provider-20260710-1323`（digest `sha256:001111e3c8a74349bfcfa3ba9170768b318daa46d4ad13f6f37228b32fb2fdfe`）；Pod `hotgo-api-68db98487d-4srbh` 为 `2/2 Running`、无重启。
- 公网 `/ready` 返回 `ready=true`，`checks.baidu_iot.status=ok`。
- 干净重跑使用新出厂态模拟设备 `device_sn=E627B2AF1206` 和新 Pairing Session `7af3fa4a-342b-4ba7-a8d1-eeb6adb00f54`；真实 TCP `set_wifi` 成功后，设备调用公网 `POST /internal/devices/register` 成功。
- 注册返回设备 `7630866d-f723-4f4f-bd2f-dd7147632333` / `MJ010AA3D4`，公开状态为 `device_registered`、`registered`、`mqtt_assigned=true`、`device_auth_present=true`；未输出 MQTT Secret 或设备 Token 原值。
- Pairing Session 已进入 `device_registered`，`device_id` 与注册返回一致，`device_registered_at` 非空。
- 数据库核查：设备为 `registered`、无注册错误，有且仅有一条 `provider=baidu-iot`、`region=gz`、`credential_status=active` 的 MQTT 凭证，并有一枚有效设备 Token。
- 模拟设备的 `backend-identity.json` 权限为 `0600`，已安全保存一次性 MQTT Secret 和设备 Token。

### 当前阶段结论

阶段 03“设备注册”已通过。本轮使用真实 HotGo、真实 PostgreSQL 和真实 Baidu IoT OpenAPI，没有使用 fake provider、请求提交 MQTT credential 或直接写库推进状态。完整证据见 `evidence/03-device-registration-20260710.md`。下一阶段为 04“MQTT 上线”，本结论不代表 MQTT 连接已验收。

## 04 MQTT 上线

### 目标

证明阶段 03 的同一台模拟设备能使用 HotGo 返回的设备 MQTT 身份连接真实 Baidu broker，订阅命令主题并上报 `status`；HotGo 常驻 subscriber 收到该消息后更新设备运行态，并把 Pairing Session 推进到 `mqtt_online`。

### 已确认

- 模拟设备必须从自身受保护的 `backend-identity.json` 读取 DeviceKey/Secret，不得读取 HotGo `config.yaml`。
- 注册响应 MQTT 契约显式返回 `iotcore_id`、`auth_algorithm`、DeviceKey/Secret、broker、port、TLS、QoS 和 command/response/status topic；`provider_instance_id` 保存 IoTCore ID。
- 兼容阶段 03 早期已签发身份：当本地身份缺少 `iotcore_id` 时，可从 HotGo 返回的 Baidu broker 域名提取；缺少算法时按旧后端契约使用 `MD5`。
- MQTT 连接使用 Baidu 设备认证格式，TLS 端口 `1884`，MQTT 3.1.1；命令主题为 `$iot/{DeviceKey}/user/command`，状态主题为 `$iot/{DeviceKey}/user/status`，QoS 为 `1`。
- 模拟器公开输出只表示是否连接、订阅和发布成功，不输出 DeviceKey、DeviceSecret、MQTT 用户名或签名。
- `mqtt_online` 必须同时有 broker 连接、HotGo 入站处理、设备当前状态和 Pairing Session 证据；不得只以模拟器输出作为结论。

### 实现与验证记录 2026-07-10

- `server/scripts/mojing_device_simulator` 已新增 `-mqtt-online`、`-mqtt-hold-seconds` 和 `-mqtt-timeout-seconds`；连接后先订阅 command topic，再发布包含 `online/connected`、电量、信号和固件版本的 status。
- 合约测试覆盖完整注册响应、旧响应兼容、Baidu MD5 认证格式、command 订阅、status 发布和公开输出不泄漏凭证。
- 首次真实 MQTT 连接和入站落库成功，但原 Pairing Session 在实施期间超过 10 分钟 TTL，查询时为 `timeout`，因此没有冒充为阶段通过。
- 保持同一台设备 `E627B2AF1206` / `7630866d-f723-4f4f-bd2f-dd7147632333` / `MJ010AA3D4`，新建 Pairing Session `34996176-c470-4e16-ab64-6860a2b3603c`，重新经过 TCP `set_wifi -> wifi_sent -> device_registered`，然后立即执行 MQTT 上线。
- 模拟器输出 `broker_connected=true`、`command_subscribed=true`、`status_published=true`。
- 公网 Pairing API 返回 `status=mqtt_online`、`mqtt_online_at` 非空，而 `activated_at`、`bound_at` 仍为空。
- 数据库设备运行态为 `online/connected`，电量 `88`、信号 `92`、固件 `simulator-0.3.0`；入站审计事件为 `message_type=status`、`processing_status=handled`、无错误码。
- 最终部署镜像为 `hotgo:stage04-mqtt-online-20260710-1347`，digest `sha256:84a87554f212f9901be1ba421bf7c7b97d694f4323b612a13f63620eabf494be`；Pod `hotgo-api-78bb77589b-vfqxj` 为 Running/Ready、重启数 `0`，`/ready` 的 `baidu_iot`、`device_registration`、`device_mqtt`、`device_mqtt_subscriber` 都为 `ok`。
- 最终镜像 rollout 后，同一设备再次连接真实 broker 并发布 status，最新入站事件仍为 `status/handled`、无错误码。

### 阶段结论

阶段 04“MQTT 上线”已通过。本阶段没有激活 License、绑定用户或将 Pairing Session 推进 `success`。完整证据见 `evidence/04-mqtt-online-20260710.md`。

## 05 License / 激活

### 目标

证明同一台模拟设备能使用设备 Token 请求 HotGo 调用真实 Volc RTC License provider，完成产品绑定与 License 激活；模拟设备下载并保存凭证后，HotGo 在 MQTT 和 License 前置条件满足时把设备从 `registered` 推进为 `activated`，Pairing Session 推进为 `activated`。

### 已确认

- License 由设备使用阶段 03 获得的设备 Token 调用受保护的 HotGo 内部接口，不使用 App Token。
- HotGo 必须真实调用 `BatchBindProductNo` 和 `ActivateLicenseV2`，不得只更新本地 License 状态。
- 模拟设备必须通过受设备 Token 保护的 credential 接口下载 License，校验 base64、字节长度和响应元数据后，以 `0600` 保存到设备本地。
- 仅当 License 凭证已在设备端保存后，模拟设备才调用 HotGo 设备激活接口；任一前置失败都不生成新的本地已激活状态。
- `activated` 只表示设备满足绑定前置条件，不表示已绑定用户或配网完成。

### 实现与验证记录 2026-07-10

- 模拟器已新增 `-license-activate -backend-base-url <HotGo>` 模式，顺序执行 License 激活、凭证下载/保存和设备激活。
- 合约测试覆盖设备 Token 传递、三个接口顺序、凭证内容/元数据校验、`0600` 权限、敏感内容不进公开状态，以及 provider 失败时不生成本地激活文件。
- 首轮设备 `MJ010AA3D4` 暴露了原凭证只写 Pod 本地盘的持久性缺口；修正后 License credential store 使用火山 TOS `PutObjectV2/GetObjectV2`，未配置 `licenseBucket` 时兼容回退至私有固件桶。
- 为避免用已激活且 provider 不再下发原文的旧设备伪造验收，新建空白模拟设备 `AEA3559A8160` / `65904d3f-51aa-4eb0-a438-784cfa37e221` / `MJF9C28569`，Pairing Session 为 `35a50301-2f95-4294-acd4-5209319b994c`，真实重走 `set_wifi -> device_registered -> mqtt_online -> activated`。
- 真实 provider 首次调用成功：License 记录为 `volc_rtc/activated`，同时存在 bind request ID、activate request ID、TOS 对象键和 media asset 引用，无错误码。
- License 凭证长度为 `579` 字节；HotGo media asset 为 `uploaded/579`，模拟设备本地 `volc-rtc.license` 和 `license-state.json` 权限均为 `0600`，本地状态仅保存凭证尺寸和 SHA-256，不复制凭证原文、base64 或设备 Token。
- 主动删除首次激活所在 Pod 后，新 Pod `hotgo-api-65fd5c7844-7jx49` 仍能通过受保护接口从 TOS 返回 `579` 字节，SHA-256 与设备首次下载完全一致。
- 最终镜像上重复调用激活成功：HotGo 对已 `activated` 且 TOS 对象可读的设备直接返回现状，不重复消耗 provider 激活。
- 设备数据库生命周期为 `activated`，运行态仍为 `online/connected`；Pairing API 为 `activated`，`activated_at` 非空，`bound_at`、`completed_at` 仍为空，活跃用户绑定数为 `0`。
- 公网 `/ready` 为 `ready=true`，`device_license`、`volc_rtc`、`volc_tos` 均为 `ok`。
- 设备激活门禁现在同时要求活跃 MQTT 凭证、当前 `online/connected` 和已激活 License；离线设备返回 `DEVICE_OFFLINE`。

### 迁移注意

- 修正前已激活、但凭证原文随旧 Pod 丢失的测试设备无法由火山重复获取原文，provider 返回 `InternalError.RepeatOpt`。这类历史设备需要单独制定凭证迁移/重签发方案，不影响修正后的新设备首次激活链路。

### 阶段结论

阶段 05“License / 激活”通过：真实 provider、TOS 持久化、设备下载保存、跨 Pod 重新下载、重复激活幂等、激活门禁和 Pairing 状态均已闭环。本结论不包含用户绑定或配网最终完成。完整证据见 `evidence/05-license-activation-20260710.md`。

## 06 用户绑定 / 配网完成

### 目标

证明发起本次 Pairing Session 的 App 用户可以绑定已激活设备，HotGo 建立唯一 owner 关系、选择默认设备，并仅在本次会话同时具备注册、MQTT 上线、激活和绑定证据时进入 `success`。

### 已确认

- 绑定由 App 用户用 Bearer Token 发起，设备不自行决定 owner。
- 同一设备同时只允许一个活跃 owner；同一用户可绑定多台设备，但只有一台默认设备。
- 同一用户重复绑定同一设备必须幂等，不得创建第二条活跃绑定。
- `success` 必须属于本次未过期会话；过期会话或历史 MQTT/绑定证据不能被重用。

### 实现与验证记录 2026-07-10

- `BindDevice` 新增用户级事务 advisory lock 和设备行锁，并发 owner 竞争稳定返回 `DEVICE_BOUND_CONFLICT`，不暴露数据库唯一约束错误。
- 同用户重复绑定返回原 `binding_id`，可幂等更新设备别名；第一台设备自动 `is_primary=true`，后续设备为非默认。
- 测试覆盖绑定门禁、重复幂等、唯一 owner、两用户并发抢绑、单用户多设备和唯一默认设备。
- 阶段 05 会话已过期，因此同一设备 `AEA3559A8160` / `MJF9C28569` 新建 Pairing Session `2a069430-8157-456e-bc40-0e1d35c79ba7`，在新会话内重放 `set_wifi -> device_registered -> mqtt_online -> activated`。
- 原配网用户 `bced6a09-2d2d-4c70-a382-4bb0f42040d0` 通过正式手机验证码登录后调用绑定接口，建立绑定 `eebd03a6-f31c-433b-b9f6-fd3596e635f3`，设备为该用户的默认设备。
- 重复绑定仍返回同一 `binding_id`，活跃绑定数仍为 `1`；另一正式登录测试用户抢绑返回 `DEVICE_BOUND_CONFLICT`，其测试账号已清理。
- Pairing API 返回 `status=success`，`device_registered_at`、`mqtt_online_at`、`activated_at`、`bound_at`、`completed_at` 全部非空。
- `GET /api/mojing/devices/my` 返回 `MJF9C28569`，`lifecycle_state=activated`、`is_primary=true`、`online/connected`。
- 用户摘要为 `has_bound_device=true`、`bound_device_count=1`，`primary_device_id` 指向当前设备，快照仅有一项。
- 绑定不依赖设备端确认，本阶段没有下发 `user_bind` MQTT 命令。
- 部署镜像 `hotgo:stage06-user-binding-20260710-1537`，digest `sha256:3635866db04c358087e36ef90d8f8be103a37cf89665bee56761468f321e1288`；Pod `hotgo-api-6d9cc75f4-nxpkb` Ready、无重启。

### 阶段结论

阶段 06“用户绑定 / 配网完成”通过。当前设备已有唯一 owner，Pairing Session 已进入终态 `success`；设备生命周期仍为 `activated`，不新增“已绑定”生命周期状态。完整证据见 `evidence/06-user-binding-20260710.md`。

## 07 配网完成

### 阶段结论

阶段 07 不再增加新的设备动作或后台状态。阶段 06 已在同一次正式绑定请求中证明 Pairing Session 的注册、MQTT、激活和绑定证据齐全，并进入终态 `success`；App 据此展示配网完成。设备端不负责决定用户归属，也不需要再发送一条“配网完成”消息。

## 08 对话 / RTC

### 阶段结论

阶段 08 已使用模拟硬件进入真实火山 RTC 房间完成语音 smoke：浏览器发布麦克风音频，火山收到 ASR 字幕并通过稳定 HTTPS Agent Forward 调用 HotGo，HotGo 转发 Mojing Agent 的 SSE，火山进入 `answering -> answerFinish`，浏览器远端音频实际播放。稳定入口为 `https://hotgo-test.onrunlab.com`，证书已绑定到 VKE LoadBalancer；不再依赖本机临时隧道。详细 RTC、callback、SSE 首包和真实房间证据见 `evidence/09-rtc-callback-public-deploy-20260710.md`。

## 09 设备控制

### 目标

证明 App 通过 HotGo 下发设备命令，模拟设备从真实 Baidu MQTT command topic 收到命令并只发布一条 response，HotGo 自动更新命令结果；设备不为每次控制额外发布 status。设备未响应时，所有命令统一在 15 秒后自动超时。

### 已确认

- 单次控制闭环只有 `HotGo command -> 设备执行 -> 设备 response`，不要求为每条控制命令再发一条状态；设备仍每 5 分钟发送一次独立心跳。
- HotGo 保存设备原始 response，并把其归一为命令查询状态 `ack_success`、`ack_failed` 或 `timeout`；这只是服务端查询状态，不改写设备原始业务结果。
- response 中可验证的结果字段可以直接更新当前运行快照。例如 `volume_set` 成功响应中的 `current_volume=35` 更新音量快照，不再等待另一条 status。
- 普通设备命令的 `timeout_at` 固定为创建后 15 秒；OTA 第一阶段接受后延长为 10 分钟；后台常驻 worker 每秒处理到期命令。
- 已进入 `ack_success`、`ack_failed` 或 `timeout` 的命令是终态，重复或迟到 response 不得覆盖终态。
- App 正常路径不轮询命令 GET：先连接 `user:{user_id}:devices` 实时通道，再下发命令；HotGo 保存最终结果后主动推送 `device.command_changed`。GET 只作为 WSS 断线或 App 恢复前台后的单次兜底。

### 实现与验证记录 2026-07-10

- 模拟设备 `-mqtt-control` 模式读取自身 Baidu MQTT 身份，订阅 command topic；覆盖当前保留的 13 个命令名、14 个正常用例，并发送 5 分钟心跳。
- HotGo 创建设备命令时将 `timeout_at` 设为 15 秒，并在 HTTP 服务中启动每秒执行的自动超时 worker；超时结果为 `status=timeout`、`error_code=DEVICE_COMMAND_TIMEOUT`。
- TDD 覆盖命令只回一条 response、独立 5 分钟心跳、失败不污染当前值、严格超时、迟到回执、OTA 两阶段、照片 PUT、Token 签名续期和异常消息清理；定向测试、vet 和 Linux amd64 静态构建均通过。
- 最终部署镜像 `hotgo:stage09-device-control-v11-20260711-realtime-final`；公网 HTTPS `/ready` 返回 `ready=true`，Centrifuge、Baidu IoT、MQTT publisher/subscriber、数据库、TOS 和 RTC 均为 `ok`。
- 正式用户通过 HTTPS App API 下发 `volume_set=35`：命令从 `accepted` 进入 `ack_success`，设备 response 为 `success/current_volume=35`，创建到 ack 为 `0.072s`，成功命令的错误字段为空，快照音量更新为 `35`。
- 正常心跳、正常 response 和 broker 下行回显不再写异常表；只有迟到、重复、无命令编号、非法 JSON 等异常写 `backend.device_mqtt_inbound_events`，保留 30 天。
- 完整矩阵经真实 Baidu Broker 发送 14 个正常用例，全部 `ack_success`；照片真实上传火山 TOS。2026-07-11 使用新空白模拟设备补测 Agent 同步拍照：Agent 只发一次 POST，HotGo 等待设备 MQTT 回执后在 0.418 秒内直接返回 `ack_success + result_ready=true + photo_url`，不再需要 GET，也不返回多余 `photo_id`；稳定 HTTPS 链接下载到 660 字节 JPEG。同一 `command_id` 重试仍只有 1 条命令记录。
- OTA 使用同一 `command_id` 先回 `accepted`、再回最终成功，真实观察到 `executing -> ack_success`，设备版本更新为 `1.2.3/123`。
- 故障注入验证 1 个 `ack_failed` 和 2 个 `timeout`：失败回执夹带音量 99 未污染当前值；16 秒迟到成功回执只写 `MQTT_INBOUND_LATE_RESPONSE`，命令保持 `timeout`。
- RTC 使用真实火山房间验证 `refreshCredential` 和 `leaveRoom`；`StartVoiceChat`、`StopVoiceChat` 均返回 `ok`，房间最终 `closed`。
- 验收中发现原设备 HTTP Token 已过期，已补硬件 RSA 私钥签名续期：旧 Token 撤销、随机数防重放，模拟设备未改数据库即自行取得新 Token。
- 已删除 `notification`、`user_unbind`、`set_active_periods`、`set_idle_timer_enable`；最终协议只保留可真实验收的 13 个命令名。
- 2026-07-11 使用新模拟设备 `9cf074f4-eb07-47df-be2c-28b447f11f22 / MJDE028A82` 重新走完配网、注册、MQTT、License 和绑定，再通过公网 `wss://hotgo-test.onrunlab.com/connection/websocket` 验收普通控制结果。成功、失败和 15 秒超时均由 Centrifuge 主动送达 App 通道，全程不调用命令 GET。
- WSS 复用 HotGo 已有域名、证书、IP 和 443；HotGo 的 `/connection/websocket` 只代理到集群内 Centrifuge，因此不需要新增实时子域名或第二张证书。迟到与重复回执不再重复推送旧终态。

### 阶段结论

阶段 09“设备控制”通过：真实 HTTPS App API、公网 WSS、HotGo、Centrifuge、PostgreSQL、百度 MQTT、火山 TOS、火山 RTC 和模拟设备已经闭环。13 个命令名称、14 个正常用例全部成功；成功/失败/超时主动通知、迟到回执、幂等、心跳、离线、照片长期链接、OTA 两阶段、RTC 刷新/离房和硬件签名 Token 续期均有代码与数据库证据。完整测试表、流程、逐条输入输出和表级留痕见 `evidence/09-device-control-20260710.md`。

## 10 OTA

### 目标

使用旧后端真实固件完成 HotGo 固件发布、公网稳定下载、App 发起、真实百度 MQTT 下发、模拟设备下载校验与安装、两阶段回执、数据库更新、WSS 主动通知和设备重启后版本保持的闭环。

### 实现与验证记录 2026-07-11

- 从旧后端 MySQL 的 `mojing_firmware_config`、`mojing_firmware` 读取 latest `1.2.1/11`，下载旧 TOS 中的 `youyan_21_V1_2_1.tar`；文件大小 `6205440`、MD5 `2c74a1e528f91c5d03f8790f1ba409b7` 与旧库一致。
- HotGo 新增真实固件 artifact 发布：按实际字节计算 MD5/SHA-256/大小，上传火山 TOS，保存 `backend.media_assets` 和 `backend.firmware_releases`；稳定下载路径按 release id 查对象，并在每次请求时生成新的短期 TOS GET 签名。
- 发布 `mojing_mirror_v1/stable/1.2.1/11`，release `2c8fb786-d351-4e40-885b-3f2e09863327`，设置为该型号和渠道 latest。
- 模拟设备 `9cf074f4-eb07-47df-be2c-28b447f11f22 / MJDE028A82` 从真实百度 command topic 收到 `firmware_update`，访问公网稳定 URL 下载 6.2 MB 固件，校验 size 和 MD5，再用同一 command id 回 accepted 和 success。
- 命令 `cmd_00d52820adc2_1783748880087_b2474b33` 最终为 `backend.device_commands.status=ack_success`；真实 response_payload 保存在同一命令行，错误字段为空。
- `backend.devices` 的 current/target 均更新为 `1.2.1/11`，`ota_status=completed`，last command id 指向本次升级。
- 公网 WSS 主动收到 `device.command_changed / ack_success`；App 正常路径不轮询命令 GET。
- 模拟设备把已安装版本保存到权限 `0600` 的本地状态文件。杀进程重启后继续上报 `1.2.1/11`；latest 返回 `upgrade_available=false`，重复 OTA 返回 `FIRMWARE_NOT_UPGRADABLE`。
- 验收发现 App 自报非法 `source` 会撞数据库 check constraint 并暴露 `pq` 错误；已将 App 入口来源固定为服务端可信值 `app`，领域层只接受 `app/admin/system`。伪造 source 复测不再出现数据库错误。
- source 防护版本曾部署为 `hotgo:stage10-ota-v2-20260711-source-guard`；公网 `/ready` 为 true，数据库、百度 IoT/MQTT、TOS 和 Centrifuge 均为 ok。
- 新增厂商长期测试 Token 和指定 release OTA：`GET /vendor/mojing/firmware/releases`、`GET /vendor/mojing/devices/{device_id}/ota`、`POST /vendor/mojing/devices/{device_id}/firmware/ota`。Token 无登录和刷新，数据库只存哈希，可随时 disabled。
- 使用同一厂商 Token 指定设备 `MJDE028A82`，分别安装旧后端真实 `1.2.0/20` 和 `1.2.1/11`；真实百度 MQTT、下载校验、回执、设备版本和审计表均通过，设备最终恢复 `1.2.1/11`。相同版本重复请求返回 `FIRMWARE_ALREADY_INSTALLED`。
- 最终部署升级为 `hotgo:stage10-ota-v4-20260711-vendor-audit`，digest `sha256:3fa8e9f77f5a44d42b849342923cc1f296016caeccd132557624c086eab108f7`；完整厂商接口证据见 `evidence/10-vendor-ota-api-20260711.md`。

### 阶段结论

阶段 10 的模拟硬件和真实云链路验收通过。完整测试表、旧后端对照、流程图、真实 MQTT 输入输出、四张数据库表的字段变化和重启证据见 `evidence/10-ota-20260711.md`。真实物理硬件安装、重启和版本回写仍是人工 smoke，尚未标记通过。
