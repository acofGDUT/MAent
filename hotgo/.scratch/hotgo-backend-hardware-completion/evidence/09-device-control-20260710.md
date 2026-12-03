# 阶段 09：设备控制 MQTT 验收

日期：2026-07-10，2026-07-11 完成 Agent 同步拍照与 App 实时结果补充验收
环境：VKE HotGo、真实百度 IoT MQTT、真实火山 TOS、真实火山 RTC、模拟硬件
设备：`65904d3f-51aa-4eb0-a438-784cfa37e221` / `MJF9C28569`
同步拍照补测设备：`28c26076-5cf2-4a5b-8e16-50d4c8a9f155` / `MJE0DE014D`
实时结果补测设备：`9cf074f4-eb07-47df-be2c-28b447f11f22` / `MJDE028A82`
最终部署镜像：`hotgo:stage09-device-control-v11-20260711-realtime-final`
结论：通过

## 一、验收内容

| 编号 | 测试内容 | 验收标准 | 结果 |
|---|---|---|---|
| T01 | 真实消息连接 | 模拟设备使用自己的百度 MQTT 身份连接并订阅命令地址 | 通过 |
| T02 | 13 个命令名称 | 每个当前保留的命令都完成下发和回执；色温覆盖两种参数，共 14 个正常用例 | 通过，14/14 成功 |
| T03 | 单条命令编号 | App 生成 `command_id`；同一编号重试不新增记录、不重新下发 | 通过，重试后仍只有 1 行 |
| T04 | 成功回执 | 15 秒内成功回执把命令更新为 `ack_success` | 通过 |
| T05 | 失败回执 | 失败回执更新为 `ack_failed`，即使携带伪造当前值也不更新设备当前值 | 通过；回执带音量 99，当前值未变成 99 |
| T06 | 严格超时 | 普通命令截止时间为创建时间加 15 秒；超时与回执只能有一个最终结果 | 通过 |
| T07 | 迟到回执 | 超时后的成功回执不能翻转命令，只进入异常消息表 | 通过；命令保持 `timeout`，异常码为 `MQTT_INBOUND_LATE_RESPONSE` |
| T08 | 在线心跳 | 启动立即上报，之后每 5 分钟上报；任意合法入站消息刷新最后消息时间 | 通过 |
| T09 | 离线判定 | 15 分钟没有任何合法入站消息才转为 `offline/disconnected` | 数据库集成测试通过 |
| T10 | 照片上传 | Agent 只发一次 POST；HotGo 最多等待 15 秒，设备上传 JPEG 并回执后，同一次 HTTP 响应直接返回长期链接 | 通过；POST 在 0.418 秒直接返回 `ack_success`、`result_ready=true` 和 `photo_url`；长期链接下载 200、`image/jpeg`、660 字节 |
| T11 | OTA 两阶段 | 15 秒内先回 `accepted`，命令进入 `executing`；10 分钟内再回最终结果 | 通过；真实观察到 `executing → ack_success`，版本变为 1.2.3/123 |
| T12 | RTC 凭证刷新 | HotGo 只下发刷新通知，设备再调用 HTTP 获取新凭证，避免消息循环 | 通过 |
| T13 | RTC 离房 | 房间先变 `closing`；设备回执后 HotGo 调用火山 `StopVoiceChat` 并关闭房间 | 通过；火山返回 `ok`，房间为 `closed` |
| T14 | 设备 HTTP Token 续期 | 过期 Token 不可继续使用；设备用出厂私钥签名原子换新 Token，旧 Token 撤销，随机数不可重放 | 通过；线上仅 1 个有效 Token |
| T15 | 异常消息保留 | 正常心跳和正常回执不写异常表；异常消息保留 30 天并每日分批删除 | 通过；正常用例 0 行，迟到回执 1 行；清理集成测试通过 |
| T16 | 敏感地址 | 临时 TOS 签名地址不能落入命令表、异常表或日志 | 通过；命令表匹配数 0，异常载荷会脱敏 |
| T17 | App 实时结果 | App 订阅自己的 Centrifuge 设备通道；成功、失败、超时均主动推送，不靠 GET 轮询 | 通过；公网 WSS 三种终态全部收到 |
| T18 | 公网 WSS | 复用 `hotgo-test.onrunlab.com` 已有域名、证书和 443，HotGo 代理到集群内 Centrifuge | 通过；`wss://hotgo-test.onrunlab.com/connection/websocket` 连接成功 |
| T19 | 迟到或重复通知 | 迟到、重复回执不改变命令，也不再次推送旧终态 | 通过；迟到成功只记异常，App 未收到重复结果 |

本阶段最终执行：

```text
正常命令用例：14 条，全部 ack_success
故障用例：1 条 ack_failed，2 条 timeout
总命令记录：17 条
当前保留命令名称：13 个
照片长期链接：https://hotgo-test.onrunlab.com/media/captures/{command_id}
```

已经删除且不再验收的命令：`notification`、`user_unbind`、`set_active_periods`、`set_idle_timer_enable`。

## 二、测试流程

### 2.1 普通控制、失败和超时

```mermaid
sequenceDiagram
    participant App as "用户端 App"
    participant HotGo as "HotGo 后端"
    participant Commands as "backend.device_commands"
    participant State as "backend.device_state_current"
    participant Errors as "backend.device_mqtt_inbound_events"
    participant Center as "百度 IoT MQTT"
    participant Device as "模拟设备"
    participant Push as "Centrifuge 实时通道"

    Device->>Center: "连接并订阅 $iot/{device_key}/user/command"
    Device->>Center: "启动状态；以后每 5 分钟心跳"
    Center->>HotGo: "合法状态消息"
    HotGo->>State: "更新在线状态、当前值、last_message_at"
    App->>HotGo: "申请当前用户实时 Token"
    App->>Push: "WSS 连接并订阅 user:{user_id}:devices"

    App->>HotGo: "提交 command_id、命令、参数"
    HotGo->>HotGo: "校验登录用户、设备归属、命令参数"
    HotGo->>Commands: "INSERT：status=accepted，timeout_at=now+15秒"
    HotGo->>Center: "发布同一个 command_id"
    HotGo->>Commands: "UPDATE：status=sent，published_at=now"
    HotGo-->>App: "立即返回命令编号"
    Center->>Device: "投递命令"
    Device->>Device: "校验并执行"

    alt 设备在截止时间前返回成功
        Device->>Center: "status=success 和实际执行结果"
        Center->>HotGo: "设备回执"
        HotGo->>Commands: "条件更新 sent→ack_success，保存完整 response_payload"
        HotGo->>State: "只用成功回执更新实际音量、亮度或色温"
        HotGo->>Push: "发布 command_id、ack_success 和 result"
    else 设备在截止时间前返回失败
        Device->>Center: "status=failed 和失败原因"
        Center->>HotGo: "设备回执"
        HotGo->>Commands: "条件更新 sent→ack_failed，保存失败回执和错误"
        Note over State: "失败回执绝不修改当前值"
        HotGo->>Push: "发布 command_id、ack_failed 和错误"
    else 15 秒内没有回执
        HotGo->>Commands: "每秒扫描到期记录，条件更新 sent→timeout"
        HotGo->>Push: "发布 command_id、timeout 和错误"
        Device->>Center: "截止时间后才返回成功"
        Center->>HotGo: "迟到回执"
        HotGo->>Errors: "INSERT：MQTT_INBOUND_LATE_RESPONSE，保存脱敏后的设备原始回执"
        Note over Commands,Push: "命令保持 timeout；不重复推送旧终态"
    end

    Push-->>App: "主动送达最终结果；页面立即结束等待"
    opt WSS 断线或 App 恢复前台
        App->>HotGo: "只调用一次 sync_path 恢复结果"
        HotGo->>Commands: "SELECT 权威结果"
        HotGo-->>App: "返回最终状态"
    end
```

正常路径不再轮询 GET。`POST` 只表示 HotGo 已接受命令，最终结果以 Centrifuge 事件主动送达；`GET /api/mojing/devices/{device_id}/commands/{command_id}` 只用于 WSS 断线、进程被系统挂起或 App 恢复前台后的单次兜底同步。

| 数据流转 | 表和字段 | 写入结果 |
|---|---|---|
| App 创建命令 | `backend.device_commands.command_id/request_params/status/timeout_at` | 新增一行，`status=accepted`，截止时间为 15 秒后 |
| MQTT 发布成功 | `backend.device_commands.status/published_at` | 同一行更新为 `sent` |
| 硬件成功回执 | `backend.device_commands.response_payload/status/acked_at` | 同一行保存原始回执并更新为 `ack_success`；可验证当前值再写 `backend.device_state_current` |
| 硬件失败回执 | `backend.device_commands.response_payload/status/error_code/error_message` | 同一行更新为 `ack_failed`；失败结果不写当前值 |
| 后台超时 | `backend.device_commands.status/error_code/error_message/acked_at` | 同一行更新为 `timeout/DEVICE_COMMAND_TIMEOUT` |
| App 实时通知 | 不新增业务表 | HotGo 在数据库提交后发布 `device.command_changed`，App 按 `command_id` 匹配等待项 |
| 迟到或重复回执 | `backend.device_mqtt_inbound_events` | 只保留异常诊断；不再修改命令，不再次通知 App |

“保存脱敏后的设备原始回执”的具体含义：

| 保存位置 | 保存内容 | 不做什么 |
|---|---|---|
| `backend.device_mqtt_inbound_events.payload` | 保留设备实际发来的 `command_id`、`command`、`status`、`message`、`result`、`timestamp` | 不更新 `backend.device_commands.response_payload`，不改变已经超时的命令 |
| `backend.device_mqtt_inbound_events.error_code` | 写入 `MQTT_INBOUND_LATE_RESPONSE` | 不把迟到成功当成命令成功 |
| 脱敏处理 | 如果回执中含 `token`、`secret`、`credential`、`authorization`，替换成 `[REDACTED]`；URL 查询签名替换成 `?redacted=1` | 不保存可再次使用的临时密钥或签名 |

本轮 T02 的迟到回执只有音量结果，不含密钥，所以脱敏后的内容与设备发来的 JSON 相同。保存它只是为了回答“设备为什么在超时以后才响应”，命令的权威结果仍只看 `backend.device_commands`。

### 2.2 拍照

```mermaid
sequenceDiagram
    participant User as "用户"
    participant Agent as "Mojing Agent"
    participant HotGo as "HotGo"
    participant Commands as "backend.device_commands"
    participant Media as "backend.media_assets"
    participant Center as "百度 IoT MQTT"
    participant TOS as "火山 TOS"
    participant Device as "模拟设备"
    participant Vision as "Agent 视觉分析能力"

    User->>Agent: "请拍照并分析"
    Agent->>HotGo: "POST /internal/agent/device-commands，capture_photo + command_id；请求保持等待"
    HotGo->>Commands: "保存命令；不保存临时上传签名"
    HotGo->>Media: "保存 hardware/capture/{device_id}/{command_id}.jpg，状态 uploading"
    HotGo->>TOS: "生成有效 5 分钟的 PUT 地址"
    HotGo->>Center: "MQTT 下发 command_id、upload_url、quality"
    Center->>Device: "投递拍照命令"
    Device->>TOS: "PUT 真实 JPEG"
    Device->>Center: "MQTT 只回 command_id + success"
    Center->>HotGo: "投递设备拍照回执"
    HotGo->>Commands: "保存设备原始回执；更新 ack_success、result_ready=true、result_asset_id"
    HotGo->>Media: "更新 upload_status=uploaded；保存 object_key"
    HotGo-->>Agent: "同一次 POST 直接返回 ack_success、result_ready=true、photo_url"
    Agent->>HotGo: "访问 /media/captures/{command_id}"
    HotGo->>TOS: "生成新的短期 GET 地址"
    HotGo-->>Agent: "302 到新的短期 GET 地址"
    Agent->>TOS: "跟随跳转读取 JPEG"
    Agent->>Vision: "把图片交给视觉分析"
    Vision-->>Agent: "返回图片分析结果"
    Agent-->>User: "回复分析结果"
```

因此 Agent 只调用一次拍照 POST，不需要再 GET 查询。Agent 长期保存和传递的是 `https://hotgo-test.onrunlab.com/media/captures/{command_id}`，不是 5 分钟上传地址，也不是短期 TOS 下载签名。每次真正读取图片时，HotGo 都会为这个长期地址生成一个新的短期 TOS GET 地址。

本轮 Agent 路径实际验证：

```text
POST /internal/agent/device-commands
→ 请求保持等待，直到真实 MQTT 回执和 TOS 图片确认完成
→ HTTP 200，耗时 0.417710 秒
→ command_id=stage09v8-agent-sync-photo-20260711
→ status=ack_success
→ result_ready=true
→ photo_url=https://hotgo-test.onrunlab.com/media/captures/stage09v8-agent-sync-photo-20260711
→ 不返回多余 photo_id

Agent 访问 photo_url
→ HTTP 200 / image/jpeg / 660 bytes

相同 command_id 和相同参数重试 POST
→ HTTP 200，耗时 0.060541 秒
→ 直接返回同一个 photo_url
→ backend.device_commands 仍只有 1 行，未重新创建图片

GET /internal/agent/device-commands/{command_id}
→ HTTP 404；Agent 二次查询接口已删除
```

### 2.3 OTA

```mermaid
sequenceDiagram
    participant HotGo as "HotGo"
    participant Commands as "backend.device_commands"
    participant DeviceRow as "backend.devices"
    participant Device as "模拟设备"

    HotGo->>Commands: "保存 firmware_update，普通确认截止时间 15 秒"
    HotGo->>Device: "下发版本、下载地址、大小、MD5"
    Device->>HotGo: "第一阶段：accepted"
    HotGo->>Commands: "sent→executing；timeout_at 延长到 10 分钟"
    HotGo->>DeviceRow: "ota_status=downloading"
    Device->>Device: "下载、校验大小和 MD5、模拟安装和重启"
    Device->>HotGo: "第二阶段：success + 新版本"
    HotGo->>Commands: "executing→ack_success"
    HotGo->>DeviceRow: "current_firmware=1.2.3/123；ota_status=completed"
```

## 三、每个测试用例的输入和输出

### 3.1 正常命令矩阵

本节的“输入”不是 App 请求，而是 HotGo 实际发布到设备 command topic 的 MQTT JSON；“输出”是模拟硬件实际发布到 response topic、并原样保存在 `backend.device_commands.response_payload` 的 MQTT JSON。

下行 `timestamp` 使用数据库记录的实际 MQTT 发布时间。设备响应内容来自本轮真实 `response_payload`。照片临时 PUT 地址包含密钥签名，按安全规则只显示脱敏值。

| 用例 | HotGo 真实 MQTT 下发 | 硬件真实 MQTT 响应 | HotGo 最终结果 |
|---|---|---|---|
| C01 设置音量 | `{"command_id":"stage09v2-C01-20260710","cmd":"volume_set","data":{"percentage":35},"timestamp":1783692532686}` | `{"command_id":"stage09v2-C01-20260710","command":"volume_set","status":"success","message":"volume_set_completed","result":{"current_volume":35},"timestamp":1783692532122}` | `ack_success`；音量 35 |
| C02 增大音量 | `{"command_id":"stage09v2-C02-20260710","cmd":"volume_up","data":{"step":5},"timestamp":1783692553581}` | `{"command_id":"stage09v2-C02-20260710","command":"volume_up","status":"success","message":"volume_up_completed","result":{"current_volume":40},"timestamp":1783692553018}` | `ack_success`；音量 40 |
| C03 减小音量 | `{"command_id":"stage09v2-C03-20260710","cmd":"volume_down","data":{"step":10},"timestamp":1783692553831}` | `{"command_id":"stage09v2-C03-20260710","command":"volume_down","status":"success","message":"volume_down_completed","result":{"current_volume":30},"timestamp":1783692553270}` | `ack_success`；音量 30 |
| C04 设置亮度 | `{"command_id":"stage09v2-C04-20260710","cmd":"light_brightness_set","data":{"percentage":60},"timestamp":1783692554086}` | `{"command_id":"stage09v2-C04-20260710","command":"light_brightness_set","status":"success","message":"light_brightness_set_completed","result":{"current_brightness":60},"timestamp":1783692553518}` | `ack_success`；亮度 60 |
| C05 增大亮度 | `{"command_id":"stage09v2-C05-20260710","cmd":"light_brightness_up","data":{"step":5},"timestamp":1783692554416}` | `{"command_id":"stage09v2-C05-20260710","command":"light_brightness_up","status":"success","message":"light_brightness_up_completed","result":{"current_brightness":65},"timestamp":1783692553848}` | `ack_success`；亮度 65 |
| C06 减小亮度 | `{"command_id":"stage09v2-C06-20260710","cmd":"light_brightness_down","data":{"step":15},"timestamp":1783692554691}` | `{"command_id":"stage09v2-C06-20260710","command":"light_brightness_down","status":"success","message":"light_brightness_down_completed","result":{"current_brightness":50},"timestamp":1783692554128}` | `ack_success`；亮度 50 |
| C07 冷色模式 | `{"command_id":"stage09v2-C07-20260710","cmd":"light_color_temp","data":{"mode":"cool"},"timestamp":1783692554946}` | `{"command_id":"stage09v2-C07-20260710","command":"light_color_temp","status":"success","message":"light_color_temp_completed","result":{"mode":"cool","color_temp_percentage":100},"timestamp":1783692554386}` | `ack_success`；色温 100 |
| C08 色温百分比 | `{"command_id":"stage09v2-C08-20260710","cmd":"light_color_temp","data":{"percentage":40},"timestamp":1783692555231}` | `{"command_id":"stage09v2-C08-20260710","command":"light_color_temp","status":"success","message":"light_color_temp_completed","result":{"color_temp_percentage":40},"timestamp":1783692554664}` | `ack_success`；色温 40 |
| C09 阅读预设 | `{"command_id":"stage09v2-C09-20260710","cmd":"light_preset_mode","data":{"mode":"reading"},"timestamp":1783692555546}` | `{"command_id":"stage09v2-C09-20260710","command":"light_preset_mode","status":"success","message":"light_preset_mode_completed","result":{"mode":"reading","color_temp_kelvin":4500,"current_brightness":75},"timestamp":1783692554980}` | `ack_success`；亮度 75 |
| C10 空闲倒计时 | `{"command_id":"stage09v2-C10-20260710","cmd":"set_idle_timeout","data":{"minutes":30},"timestamp":1783692555846}` | `{"command_id":"stage09v2-C10-20260710","command":"set_idle_timeout","status":"success","message":"set_idle_timeout_completed","result":{"minutes":30},"timestamp":1783692555284}` | `ack_success` |
| C11 拍照 | `{"command_id":"stage09v2-C11-20260710","cmd":"capture_photo","data":{"quality":"medium","upload_url":"https://tos...jpg?[签名已脱敏]"},"timestamp":1783692556147}` | `{"command_id":"stage09v2-C11-20260710","command":"capture_photo","status":"success","message":"capture_photo_uploaded","result":{},"timestamp":1783692555859}` | `ack_success`；图片 uploaded；长期链接可下载 |
| C12 OTA | `{"command_id":"stage09v2-C12-20260710","cmd":"firmware_update","data":{"firmware_release_id":"acceptance-release-1.2.3","version_name":"1.2.3","version_code":123,"download_url":"http://127.0.0.1:18099/simulator-firmware-v1.2.3.bin","file_md5":"832653f8a377412e6308a0ad516a453a","file_size":63},"timestamp":1783692556902}` | 第一条：`{"command_id":"stage09v2-C12-20260710","command":"firmware_update","status":"accepted","message":"firmware_update_accepted","result":{"version_name":"1.2.3"},"timestamp":1783692556389}`<br>第二条：`{"command_id":"stage09v2-C12-20260710","command":"firmware_update","status":"success","message":"firmware_update_completed","result":{"version_name":"1.2.3","version_code":123},"timestamp":1783692556890}` | `executing → ack_success`；版本 1.2.3/123 |
| C13 刷新 RTC 凭证 | `{"command_id":"stage09v2-C13-20260710","cmd":"refreshCredential","data":{"room_id":"OPUSRoom6712cce8ecfe","reason":"active_acceptance_test"},"timestamp":1783693500700}` | `{"command_id":"stage09v2-C13-20260710","command":"refreshCredential","status":"success","message":"credential_refresh_completed","result":{"room_id":"OPUSRoom6712cce8ecfe"},"timestamp":1783693500399}` | `ack_success`；HTTP 凭证刷新完成 |
| C14 退出 RTC 房间 | `{"command_id":"stage09v2-C14-20260710","cmd":"leaveRoom","data":{"room_id":"OPUSRoom6712cce8ecfe","reason":"acceptance_complete"},"timestamp":1783693502110}` | `{"command_id":"stage09v2-C14-20260710","command":"leaveRoom","status":"success","message":"leave_room_completed","result":{"left_room":true,"reason":"acceptance_complete"},"timestamp":1783693501559}` | `ack_success`；StopVoiceChat=ok；房间 closed |


### 3.2 故障用例

| 用例 | HotGo 真实 MQTT 下发 | 硬件真实 MQTT 响应 | HotGo 最终结果 |
|---|---|---|---|
| F01 失败不污染当前值 | `{"command_id":"stage09v2-F01-20260710","cmd":"volume_set","data":{"percentage":35},"timestamp":1783692683193}` | `{"command_id":"stage09v2-F01-20260710","command":"volume_set","status":"failed","message":"simulated_device_failure","result":{"current_volume":99},"timestamp":1783692682640}` | `ack_failed`；当前值没有写成 99 |
| T01 15 秒超时 | `{"command_id":"stage09v2-T01-20260710","cmd":"volume_set","data":{"percentage":36},"timestamp":1783692683423}` | 16 秒后：`{"command_id":"stage09v2-T01-20260710","command":"volume_set","status":"success","message":"volume_set_completed","result":{"current_volume":36},"timestamp":1783692714923}` | 永久 `timeout`；迟到响应不更新当前值 |
| T02 迟到分类复测 | `{"command_id":"stage09v2-T02-20260710","cmd":"volume_set","data":{"percentage":37},"timestamp":1783692926470}` | 16 秒后：`{"command_id":"stage09v2-T02-20260710","command":"volume_set","status":"success","message":"volume_set_completed","result":{"current_volume":37},"timestamp":1783692957979}` | 永久 `timeout`；异常表写 `MQTT_INBOUND_LATE_RESPONSE` |


### 3.3 App 实时结果实际输入输出

公网地址：`wss://hotgo-test.onrunlab.com/connection/websocket`
用户通道：`user:bced6a09-2d2d-4c70-a382-4bb0f42040d0:devices`
本节没有调用命令 GET；三种终态均由 HotGo 在数据库提交后主动发布。

| 用例 | HotGo 真实 MQTT 下发 | 硬件真实 MQTT 响应 | App 收到的真实 WSS 结果 | `backend.device_commands` |
|---|---|---|---|---|
| 成功 | `{"cmd":"volume_set","command_id":"stage09v11-doc-volume-20260711","data":{"percentage":64},"timestamp":1783742548837}` | `{"command_id":"stage09v11-doc-volume-20260711","command":"volume_set","status":"success","message":"volume_set_completed","result":{"current_volume":64},"timestamp":1783742546756}` | 验收同类命令 `stage09v11-wss-success-20260711` 收到 `{"status":"ack_success","result":{"current_volume":61},"error_code":""}` | `ack_success`；保存完整 `response_payload`；当前音量更新 |
| 失败 | `{"cmd":"volume_set","command_id":"stage09v11-doc-failure-20260711","data":{"percentage":65},"timestamp":1783742597451}` | `{"command_id":"stage09v11-doc-failure-20260711","command":"volume_set","status":"failed","message":"simulated_device_failure","result":{"current_volume":99},"timestamp":1783742595372}` | 验收同类命令 `stage09v11-wss-failure-20260711` 收到 `{"status":"ack_failed","result":{},"error_code":"DEVICE_COMMAND_ACK_FAILED","error_message":"simulated_device_failure"}` | `ack_failed`；原始回执保留，但伪造音量 99 不进入 WSS result，也不更新当前值 |
| 超时及迟到 | `{"cmd":"volume_set","command_id":"stage09v11-doc-timeout-20260711","data":{"percentage":66},"timestamp":1783742597577}` | 16 秒后才回：`{"command_id":"stage09v11-doc-timeout-20260711","command":"volume_set","status":"success","message":"volume_set_completed","result":{"current_volume":66},"timestamp":1783742611492}` | 验收同类命令 `stage09v11-wss-timeout-20260711` 在约 15 秒收到 `{"status":"timeout","result":{},"error_code":"DEVICE_COMMAND_TIMEOUT","error_message":"command timed out"}`；迟到后不再收到第二次通知 | 永久 `timeout`；迟到回执不写 `response_payload`，当前值不变 |

WSS 事件的共同字段为：`event_type=device.command_changed`、`command_id`、`device_id`、`command`、`status`、`result`、`error_code`、`error_message`、`sync_path`。`sync_path` 是断线恢复地址，不是正常路径要求 App 再 GET 一次。

### 3.4 照片实际结果

| 验收步骤 | 真实输入 | 真实输出或数据库结果 |
|---|---|---|
| Agent 单次调用 | `POST /internal/agent/device-commands`<br>`{"command_id":"stage09v8-agent-sync-photo-20260711","command":"capture_photo","device_id":"28c26076-5cf2-4a5b-8e16-50d4c8a9f155","session_key":"acceptance-agent-sync-photo","params":{"quality":"medium"}}` | 0.417710 秒后返回 HTTP 200：`{"status":"ack_success","result_ready":true,"photo_url":"https://hotgo-test.onrunlab.com/media/captures/stage09v8-agent-sync-photo-20260711"}`；不返回多余 `photo_id` |
| 模拟硬件 MQTT 回执 | 模拟设备从真实百度 MQTT 收到 `capture_photo`，使用 HotGo 下发的临时 PUT 地址上传 JPEG | `{"command_id":"stage09v8-agent-sync-photo-20260711","command":"capture_photo","status":"success","message":"capture_photo_uploaded","result":{},"timestamp":1783738194525}` |
| 相同请求重试 | 使用完全相同的 `command_id` 和请求体再次 POST | 0.060541 秒直接返回同一长期链接；`backend.device_commands` 仍为 1 行，`backend.media_assets` 仍为 1 行 |
| 长期图片读取 | `GET https://hotgo-test.onrunlab.com/media/captures/stage09v8-agent-sync-photo-20260711` | HTTP 200、`image/jpeg`、660 字节；`backend.media_assets.upload_status=uploaded` |

```text
command_id: stage09v2-C11-20260710
object_key: hardware/capture/65904d3f-51aa-4eb0-a438-784cfa37e221/stage09v2-C11-20260710.jpg
media status: uploaded
stable URL: https://hotgo-test.onrunlab.com/media/captures/stage09v2-C11-20260710
download: HTTP 200 / image/jpeg / 660 bytes

Agent command_id: stage09v8-agent-sync-photo-20260711
Agent POST duration: 0.417710 seconds
Agent POST status: ack_success
Agent POST result_ready: true
Agent photo_url: https://hotgo-test.onrunlab.com/media/captures/stage09v8-agent-sync-photo-20260711
Agent photo_id: not returned
Agent download: HTTP 200 / image/jpeg / 660 bytes
Agent retry duration: 0.060541 seconds
command rows after retry: 1
media rows after retry: 1
media upload_status: uploaded
normal inbound error rows: 0
```

### 3.5 OTA 实际结果

```text
command_id: stage09v2-C12-20260710
observed states: executing → ack_success
device current firmware: 1.2.3
device current firmware code: 123
device ota_status: completed
```

### 3.6 RTC 实际结果

```text
room_id: OPUSRoom6712cce8ecfe
task_id: task_74e10affa3354c2d8987119c46c218a0
StartVoiceChat: ok
refreshCredential: ack_success / credential_refresh_completed
leaveRoom: ack_success / leave_room_completed
StopVoiceChat: ok
room_status: closed
```

## 四、数据库中到底有哪些表

与 MQTT 控制直接相关的表只有四张：

| 表 | 作用 | 本轮写入规则 |
|---|---|---|
| `backend.device_mqtt_credentials` | 设备怎样连接百度 MQTT | 保存设备 MQTT 身份、broker、状态；不存明文设备 secret |
| `backend.device_commands` | 一条命令从创建到最终结果的权威记录 | 成功、失败、超时、完整回执都在这里；不另建命令日志表 |
| `backend.device_state_current` | 每台设备当前最新状态 | 心跳与成功回执更新；历史不在这里累积 |
| `backend.device_mqtt_inbound_events` | 只存异常入站消息 | 正常心跳、正常回执、下行回显均不写；保留 30 天 |

特殊业务还会使用已有业务表：

| 表 | 何时使用 |
|---|---|
| `backend.media_assets` | 拍照对象位置、长期链接和上传状态 |
| `backend.device_rtc_rooms` | RTC 房间、任务编号、关闭状态和火山响应 |
| `backend.device_tokens` | 设备 HTTP Token；续期随机数哈希用于防重放 |

## 五、关键数据库证据

```text
普通 14 个命令：14 个 ack_success
故障命令：1 个 ack_failed，2 个 timeout
幂等重试：stage09v2-C01-20260710 仍只有 1 行
普通命令 timeout_at-created_at：15.000 秒
OTA 接受后截止时间：约 600 秒
正常命令写异常表：0 行
迟到回执异常码：MQTT_INBOUND_LATE_RESPONSE
临时 TOS 签名泄漏匹配：0 行
等待命令索引：覆盖 created/accepted/published/sent/executing
公网 WSS：wss://hotgo-test.onrunlab.com/connection/websocket
实时终态：ack_success、ack_failed、timeout 各 1 条
实时验收设备当前音量：61；失败伪造 99 和迟到结果 63 均未覆盖
```

## 六、本轮问题与修复结果

| 问题 | 最终修法 | 验收结果 |
|---|---|---|
| 超时查询扫描历史命令 | 增加只覆盖等待状态的 `timeout_at` 部分索引；任务每秒扫描 | 索引已在真实库生效 |
| 超时与回执竞争 | 两边都用带状态与截止时间条件的原子 UPDATE | 只能得到一个最终结果 |
| 失败回执污染当前值 | 只有 `ack_success` 调用当前值同步 | 伪造值 99 未写入 |
| 设备永久显示在线 | 5 分钟心跳；任意合法入站刷新时间；15 分钟无消息转离线 | 代码、集成测试通过 |
| App 重试重复下发 | 外部只用一个 `command_id`；同编号同内容直接返回已有记录 | 真实库只有 1 行 |
| 正常 MQTT 消息造成日志表膨胀 | 异常表只收异常；30 天后每日分批硬删除 | 正常用例 0 行；清理测试通过 |
| 临时上传签名泄漏 | 临时 PUT URL 仅存在于发布内存；持久化前脱敏 | 数据库匹配 0 行 |
| 照片原来只是假失败 | 固定对象路径、5 分钟 PUT、稳定 command_id URL | 真实上传与下载通过 |
| OTA 原来只有一个回执 | 同一 command_id 两阶段；确认 15 秒，安装 10 分钟 | 真实两阶段通过 |
| 用户解绑为什么通知硬件 | 删除 `user_unbind`；归属只由 `user_device_bindings` 管理 | 不再下发不存在的硬件所有权命令 |
| 无真实调用方的命令 | 删除 `notification`、`set_active_periods`、`set_idle_timer_enable` | 协议只保留 13 个可验收名称 |
| RTC 刷新形成循环 | MQTT 只通知设备；设备通过 HTTP 拉新 Token；HTTP 本身不再发 MQTT | 真实刷新通过 |
| 离房后云端房间未关闭 | `closing` 后等待最多 15 秒；无论设备成功、失败或超时都调用 Stop | 真实 Stop 返回 ok，房间 closed |
| 设备 HTTP Token 过期后无法刷新 RTC | 设备用出厂 RSA 私钥签名续期；新建与撤销在同一数据库事务中完成；随机数防重放 | 真实过期设备已自行换新 Token；线上仅 1 个有效 Token |
| App 必须轮询命令 GET | HotGo 数据库提交后通过 Centrifuge 向用户设备通道发布完整终态；GET 仅断线恢复 | 公网 WSS 成功、失败、超时均主动收到 |
| Centrifuge 只有集群外 HTTP | 复用 HotGo 已有 HTTPS 域名、证书和 443；`/connection/websocket` 反向代理到集群内 Centrifuge | 公网 `wss://hotgo-test.onrunlab.com/connection/websocket` 连接通过，无需第二张证书 |
| 迟到/重复回执再次通知 App | 仅新发生的终态发布；`late=true` 或 `duplicate=true` 不再次发布 | 重连排队回执不再造成旧终态通知；测试通过 |

## 七、验证命令

```bash
go test ./internal/logic/mojing/device \
  ./internal/logic/mojing/realtime \
  ./internal/logic/mojinghealth \
  ./internal/logic/mojing/mqttinbound \
  ./internal/logic/mojing/media \
  ./internal/logic/mojing/firmware \
  ./internal/logic/mojing/rtc \
  ./scripts/mojing_device_simulator

go vet ./internal/logic/mojing/... \
  ./internal/logic/mojinginfra/... \
  ./internal/service/... \
  ./internal/router/... \
  ./internal/cmd/... \
  ./scripts/mojing_device_simulator/...

cd /Volumes/tiancai/魔镜重构/mojing_frontend_v1
npx tsc --noEmit
npm run build
```

`go test ./...` 还会运行 HotGo 原项目依赖本机 MySQL 的 Casbin/Hgorm 测试；当前本机 MySQL 返回 `Access denied for user 'hotgo'@'localhost'`。这与本阶段代码无关，相关包测试和静态检查均已通过。
