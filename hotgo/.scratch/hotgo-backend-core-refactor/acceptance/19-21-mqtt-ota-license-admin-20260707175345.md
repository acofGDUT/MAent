# Issue 19-21 配置驱动真实验收

验收时间：2026-07-07 17:53:45 +08:00

覆盖 issue：

- [19-firmware-ota.md](../issues/19-firmware-ota.md)
- [20-device-license.md](../issues/20-device-license.md)
- [21-admin-audit-ops-entry.md](../issues/21-admin-audit-ops-entry.md)

## 旧后端 MQTT 配置对齐

- 旧后端来源：`/Volumes/tiancai/魔镜重构/mojing-project`
- Broker：`ssl://anfekax.iot.gz.baidubce.com:1884`
- Auth：`thingidp@{iotcoreId}|{DeviceKey}|0|MD5`
- 下行 topic 形状：`$iot/{mqttDeviceKey}/user/command`
- 下行 payload 形状：`cmd`、`data`、`timestamp`、`command_id`
- 本机 HotGo 配置：`server/manifest/config/config.yaml -> mojing.deviceMqtt`
- 真实密钥只保存在本机配置文件，不写入验收文档。

## 测试命令与结果

### MQTT / 配置 / ready 单元与集成测试

```bash
go test ./internal/logic/mojinginfra/devicemqtt ./internal/logic/mojinghealth ./internal/model/mojingconfig -count=1
```

结果：通过。

覆盖：

- 百度 IoT Core 认证生成合同。
- `mojing.deviceMqtt` 配置解析。
- `/ready` 的 `device_mqtt` 依赖检查。

### Firmware OTA 业务测试

```bash
go test ./internal/logic/mojing/firmware -count=1
```

结果：通过。

覆盖：

- 固件发布按 `hardware_model + firmware_channel` 选择 latest。
- 相同版本不可升级。
- `firmware_update` OTA 命令创建。
- OTA MQTT 下发 payload 字段：`firmware_release_id`、`version_code`、`version_name`、`download_url`、`file_md5`、`file_size`。
- 硬件 ack 成功、失败、timeout 和状态上报回写设备固件/OTA 状态。
- MQTT publish 失败时命令落库为 `publish_failed / DEVICE_MQTT_PUBLISH_FAILED`。

### License 业务测试

```bash
go test ./internal/logic/mojing/license -count=1
```

结果：通过。

覆盖：

- `backend.device_licenses` 绑定 Mojing 设备。
- License bind、activate、fail、retry、status query。
- provider、product number、provider device hash、credential object/media reference、错误码、retry count、`trace_id`。
- 不复用 HotGo 系统服务 License 表。

### Admin 审计与运维入口测试

```bash
go test ./internal/logic/mojing/adminops -count=1
```

结果：通过。

覆盖：

- Overview 查询 App 用户、设备、命令、任务、通知、固件、License 的排查计数。
- 固件 set latest 调用 firmware domain service。
- License retry 调用 license domain service。
- 高风险操作 reason 必填。
- `backend.admin_operation_audits` 记录 actor、action、target、reason、before/after summary、`trace_id`。

### 全相关包回归

```bash
go test ./internal/logic/mojing/... ./internal/logic/mojinginfra/... ./api/api/mojing/... ./api/admin/mojing/... ./internal/controller/api/mojing/... ./internal/controller/admin/mojing/... ./internal/router -count=1
```

结果：通过。

### 真实 MQTT publish

```bash
GF_GCFG_PATH=manifest/config GF_GCFG_FILE=config.yaml \
  go run ./scripts/device_mqtt_smoke.go -region gz -publish=true -duplicate=false -timeout 15
```

结果摘要：

```json
{
  "broker": "ssl://anfekax.iot.gz.baidubce.com:1884",
  "region": "gz",
  "device_key": "xz_server01",
  "publish": {
    "status": "ok",
    "topic": "$iot/xz_server01/user/command"
  }
}
```

### 重复 DeviceKey 互踢测试

```bash
GF_GCFG_PATH=manifest/config GF_GCFG_FILE=config.yaml \
  go run ./scripts/device_mqtt_smoke.go -region gz -publish=false -duplicate=true -timeout 20
```

结果摘要：

```json
{
  "duplicate": {
    "first_connect": { "status": "ok" },
    "second_connect": { "status": "ok" },
    "first_lost": true,
    "first_lost_error": "EOF",
    "observed_for": "5s"
  }
}
```

结论：同一 DeviceKey 被两个客户端同时连接时，broker 表现为后连成功、先连被踢下线；该配置不能被多服务共享。

### 当前持续占用观察

```bash
GF_GCFG_PATH=manifest/config GF_GCFG_FILE=config.yaml \
  go run ./scripts/device_mqtt_smoke.go -region gz -publish=false -duplicate=false -hold 15 -timeout 25
```

结果摘要：

```json
{
  "hold": {
    "connect": { "status": "ok" },
    "lost": false,
    "observed_for": "15s"
  }
}
```

结论：15 秒观察窗口内没有观察到其他客户端持续抢占 `xz_server01`。

### HotGo 真实业务路径 MQTT 下发

```bash
GF_GCFG_PATH=/Volumes/tiancai/魔镜重构/hotgo/server/manifest/config \
GF_GCFG_FILE=config.yaml \
MOJING_REAL_MQTT_SMOKE=1 \
go test ./internal/logic/mojing/device -run TestRealMQTTPublishSmoke -count=1 -v
```

结果：通过。

覆盖：

- 临时设备写入真实 PostgreSQL `backend.devices` / `backend.device_mqtt_credentials`。
- `CreateInternalCommand` 走真实 `backend.device_commands`。
- `devicemqtt.Publish` 真实连百度 IoT Core broker。
- 成功后命令状态为 `sent`，`published_at` 非空。

### HotGo 原生启动 ready

启动：

```bash
GF_GCFG_PATH=/Volumes/tiancai/魔镜重构/hotgo/server/manifest/config \
GF_GCFG_FILE=config.yaml \
go run main.go http
```

请求：

```bash
curl -sS -i http://127.0.0.1:18082/ready
```

结果摘要：

```json
{
  "service": "hotgo",
  "ready": true,
  "checks": {
    "db": { "status": "ok" },
    "redis": { "status": "ok" },
    "mq": { "status": "skipped" },
    "device_mqtt": { "status": "ok" }
  }
}
```

## 结论

- Issue 19 已完成固件发布、最新版选择、OTA 命令、MQTT 下发、ack/timeout/status report 回写、真实 broker smoke 和重复 DeviceKey 互踢验证。
- Issue 20 已完成 Mojing 设备 License 闭环，数据归属在 `backend.device_licenses`，不复用 HotGo 系统服务 License 表。
- Issue 21 已完成 Admin 运维入口和审计，写操作通过领域服务并写入 `backend.admin_operation_audits`。
- 19-21 均通过配置文件驱动的 HotGo 原生启动和相关测试验收。
