---
status: accepted
---

# 设备本地配网继续采用 AP 热点和 TCP

魔镜设备的本地网络配网继续采用“设备开启 AP 热点，App 连接热点后通过 TCP 与设备通信”的方案。设备端已经实现该链路，切换 BLE、SmartConfig 或其他传输方式需要较大的固件改造和联调成本；因此当前生命周期验收沿用 AP + TCP，并在原有 `set_wifi` 数据中增加 Pairing Session ID 和 Pairing Token。HotGo 不参与本地 WiFi 凭据传输，也不接收或保存 SSID、密码。

设备 AP 网关地址统一为 `192.168.4.1`，TCP 服务端口统一为 `9999`。旧实现中出现的 `192.168.10.1:8888` 属于历史临时值，不作为当前协议基准。出厂二维码和热点名称使用由硬件指纹派生的 `device_sn`，热点名称为 `MoJing_{device_sn}_AP`；该序列号不是 HotGo 注册后生成的 `deviceCode`。`device_sn` 固定为完整的 12 位大写无分隔 MAC，二维码 JSON 固定包含 `device_sn`、`ip`、`port`。

为兼容现有硬件，App 到设备发送不带换行的单个 UTF-8 JSON 对象，设备到 App 返回以换行结束的 UTF-8 JSON 对象；双方通过 `command_id` 关联请求和响应，并必须按 TCP 字节流语义处理拆包和粘包。`set_wifi` 的成功响应语义在分阶段验收中继续确认。

本地 `set_wifi` 只交付 WiFi 配置和 Pairing Session 材料，App 随后把 HotGo 会话标记为 `wifi_sent`。系统不新增 `wifi_connected` 状态，也不把 TCP 回包当作联网证据；设备成功访问 HotGo 并完成注册后进入 `device_registered`，该状态同时证明 WiFi 已连接。WiFi 配置错误时设备无法注册，会话最终超时。这样无需改变现有 AP + TCP 硬件链路，也无需让 HotGo 接收网络凭据。
