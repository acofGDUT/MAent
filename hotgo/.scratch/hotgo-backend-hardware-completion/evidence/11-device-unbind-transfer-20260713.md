# 阶段 11：设备解绑 / 换绑验收证据

日期：2026-07-13
环境：`https://hotgo-test.onrunlab.com`
结论：后端、模拟硬件、真实百度 IoT/MQTT、PostgreSQL 和新 owner 全链路通过；真机 Secure Storage 清理和 AP 重进配网仍需硬件厂商最终验收。

## 一、验收内容

| 编号 | 测试内容 | 输入 | 预期 | 实际结果 |
|---|---|---|---|---|
| U01 | 旧 owner 前置生命周期 | 配网、注册、真实 MQTT 上线、License 激活、绑定 | 设备 activated/online/connected，旧绑定 active | 通过 |
| U02 | 旧 owner 解绑 | `DELETE /api/mojing/devices/{device_id}/bind` | HotGo 下发系统 `user_unbind`，最多等 15 秒 | 通过，约 1 秒收到 `ack_success` |
| U03 | 硬件本地清理 | 真实 MQTT `user_unbind` | 清 Device Token/MQTT/Pairing 运行材料，保留出厂身份/RSA/License/固件 | 通过 |
| U04 | HotGo 云端撤销 | 硬件 success 回执 | 旧 binding unbound，全部旧 Device Token 撤销，旧 MQTT 凭证 revoked，百度 IoT 身份删除，状态 offline | 通过 |
| U05 | 旧权限失效 | 旧 Device Token 访问 License；旧 App Token 控制设备 | `DEVICE_TOKEN_INVALID`；`DEVICE_NOT_BOUND` | 通过 |
| U06 | 防止直接抢绑 | 新 owner 不重注册直接 bind | 拒绝绑定 | 通过，`DEVICE_MQTT_CREDENTIAL_NOT_FOUND` |
| U07 | 硬件身份稳定 | 解绑后重启同一模拟设备 | factory_device_id 和公钥指纹不变 | 通过 |
| U08 | 新 owner 重新配网注册 | 新 Pairing Session + TCP set_wifi + 同指纹/公钥注册 | 仍返回同一 device_id，分配新 MQTT/Device Token | 通过 |
| U09 | 新 owner 完成换绑 | 新 MQTT 上线、激活、bind | 只有一条 active binding，Pairing=`success` | 通过 |
| U10 | 换绑后真实控制 | 新 owner 下发 `volume_set=41` | 新 MQTT 身份收到并回 success，旧 owner 不能查看 | 通过，`ack_success` / `DEVICE_NOT_BOUND` |
| U11 | 硬件不回包的解绑 | 单测无 response | 到 15 秒命令 timeout，但云端撤销仍执行 | 通过；测试内缩短为 25ms |
| U12 | 硬件回执后断开 | 模拟设备单测 | 先 publish success，再等 1 秒断 MQTT | 通过 |

## 二、测试流程

```mermaid
sequenceDiagram
    participant Old as "旧用户 App"
    participant New as "新用户 App"
    participant HotGo as "HotGo"
    participant Command as "backend.device_commands"
    participant Binding as "backend.user_device_bindings"
    participant Token as "backend.device_tokens"
    participant MqttCred as "backend.device_mqtt_credentials"
    participant State as "backend.device_state_current"
    participant Baidu as "百度 IoT/Broker"
    participant Device as "模拟设备"

    Old->>HotGo: "DELETE 解绑"
    HotGo->>Command: "插入 system/user_unbind，timeout_at=now+15s"
    HotGo->>Baidu: "MQTT command"
    Baidu->>Device: "user_unbind"
    Device->>Device: "清运行材料，保留出厂身份/License/固件"
    Device->>Baidu: "success response"
    Baidu->>HotGo: "回执"
    HotGo->>Command: "ack_success + response_payload"
    HotGo->>Baidu: "DELETE 旧 IoT 身份"
    HotGo->>Binding: "旧 active -> unbound"
    HotGo->>Token: "全部旧 Token -> revoked_at"
    HotGo->>MqttCred: "旧 active -> revoked"
    HotGo->>State: "offline/disconnected"
    HotGo-->>Old: "bound=false + 撤销统计"
    Device->>Device: "断 MQTT，重进配网"

    New->>HotGo: "新 Pairing Session"
    New->>Device: "TCP set_wifi + 新 Pairing 材料"
    Device->>HotGo: "同指纹+同公钥重注册"
    HotGo->>Baidu: "新 MQTT 身份"
    HotGo->>Token: "新 Device Token"
    Device->>Baidu: "新 MQTT 上线"
    New->>HotGo: "绑定同一 device_id"
    HotGo->>Binding: "新 owner active"
    New->>HotGo: "volume_set=41"
    HotGo->>Baidu: "新 MQTT command"
    Device->>Baidu: "success"
    HotGo-->>New: "ack_success"
```

## 三、真实 MQTT 输入和输出

### 3.1 解绑

| 数据 | 真实内容 |
|---|---|
| HotGo 下发 | `{"command_id":"unbind:ff4470e1-7d1a-4481-bd0d-e65fbe344eac","cmd":"user_unbind","data":{"reason":"user_request"},"timestamp":1783924705221}` |
| 设备回执 | `{"command_id":"unbind:ff4470e1-7d1a-4481-bd0d-e65fbe344eac","command":"user_unbind","status":"success","message":"user_unbind_completed","result":{"backend_identity_cleared":true,"network_pairing_cleared":true,"factory_identity_retained":true,"license_retained":true},"timestamp":1783924704794}` |
| HotGo HTTP 结果 | `bound=false`、`hardware_cleanup_status=ack_success`、`device_tokens_revoked=1`、`mqtt_credentials_revoked=1`、`mqtt_provider_revoked=true` |
| 命令留痕 | `backend.device_commands.status=ack_success`，`source=system`，`response_payload` 是上面的设备原文 |

### 3.2 新 owner 换绑后控制

| 数据 | 真实内容 |
|---|---|
| 新 owner HTTP 输入 | `{"command_id":"unbind-new-owner-volume-001","command":"volume_set","data":{"percentage":41}}` |
| 新设备 MQTT 收到 | `{"command_id":"unbind-new-owner-volume-001","cmd":"volume_set","data":{"percentage":41},"timestamp":1783924903636}` |
| 新设备 MQTT 回执 | `{"command_id":"unbind-new-owner-volume-001","command":"volume_set","status":"success","message":"volume_set_completed","result":{"current_volume":41},"timestamp":1783924903195}` |
| HotGo 结果 | `backend.device_commands.status=ack_success`，当前音量 41 |
| 旧 owner 读同一命令 | `DEVICE_NOT_BOUND` |

## 四、数据库前后对照

验收设备：

```text
device_id: 43dbd828-b446-4a3c-a62b-4519ee2751f8
device_code: MJ1DA44C6D
factory_device_id: A250A02A3277
```

| 数据表 | 解绑前 | 解绑立即后 | 新 owner 换绑后 |
|---|---|---|---|
| `backend.devices` | `activated` | 设备行保留 | 仍为同一 ID，`activated` |
| `backend.user_device_bindings` | 旧 owner `active/is_primary=true` | 旧 owner `unbound/is_primary=false`，`unbind_reason=user_request` | 旧行保留；新 owner 新行 `active/is_primary=true` |
| `backend.device_tokens` | 有旧 active Token | 旧 Token 全部写 `revoked_at` | 新注册有 1 枚 active Token，历史 revoked Token 保留 |
| `backend.device_mqtt_credentials` | 1 行 active | 旧行 `revoked` | 1 行旧 revoked + 1 行新 active |
| `backend.device_state_current` | `online/connected` | `offline/disconnected` | `online/connected` |
| `backend.device_commands` | 无解绑命令 | 新增 `user_unbind=ack_success` | 解绑命令留存；新 owner 控制命令 `ack_success` |
| `backend.device_licenses` | `volc_rtc=activated` | 不变 | 幂等复用，仍 `activated` |

最终查询结果：

```text
lifecycle_status=activated
online_state=online
mqtt_state=connected
active_bindings=1
active_owner=101d3b7c-e6a5-422a-86c1-da2c620a643e
active_mqtt=1
revoked_mqtt=1
active_device_tokens=1
```

## 五、代码回归

```text
go test ./internal/adapter/baiduiot \
        ./internal/logic/mojing/device \
        ./internal/logic/mojing/rtc \
        ./internal/logic/mojing/adminops \
        ./scripts/mojing_device_simulator
```

结果：全部通过。覆盖：

- 百度 OpenAPI DELETE 和 404 幂等；
- 解绑 success 全撤销 + 新 owner 重走生命周期；
- 硬件 15 秒不回包时仍执行云端撤销；
- 旧 Device Token 禁止刷新；
- 活跃 RTC 房间全部关闭；
- 硬件公钥变更被拒绝；
- 模拟硬件清运行材料、保留稳定材料、先回 success 再断 MQTT。

额外执行 `go test ./internal/...`：Mojing 相关包均通过；仓库原有的 MySQL 本地账号、TCP 8002 示例服务和本地存储测试因外部环境未启动失败，与本次代码无关。

## 六、部署与健康证据

| 项目 | 结果 |
|---|---|
| 镜像 | `agentv1n8nworkflow-cn-guangzhou.cr.volces.com/mojing2.0/hotgo:device-unbind-transfer-v3-20260713-1510` |
| digest | `sha256:534339edd82b105c1e9edbd0750cb99b4800c1b3926f05be89a28627005fd242` |
| Deployment | `test/hotgo-api` |
| Pod | `hotgo-api-5745b58769-rxhtq`，`2/2 Ready`，重启数 0 |
| HTTPS `/ready` | `ready=true` |
| 关键依赖 | DB、Baidu IoT、MQTT publisher/subscriber、License、RTC、TOS、Centrifuge 均 `ok` |
| 最终镜像 MQTT smoke | `unbind-final-image-smoke-003`：`volume_set=43`，真实回执 `ack_success/current_volume=43` |

该镜像从当前 `HEAD` 只叠加本次解绑/换绑相关文件构建，没有将工作区其他未交付改动带入集群。

## 七、最终结论

解绑不再是“只改 owner 数据库状态”。它现在是一条可留痕、可降级、可完整切断旧运行权限的流程；换绑必须重走新 Pairing Session 和设备注册，但保持同一硬件身份和同一 `device_id`。真实云链路已经通过，硬件厂商只需在真机上补 Secure Storage 删除范围、回执后 MQTT 断开和 AP 重进配网。
