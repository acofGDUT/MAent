# 阶段 10：硬件厂商指定设备、指定版本 OTA 接口验收

日期：2026-07-11
环境：`https://hotgo-test.onrunlab.com`
结论：通过。

## 一、接口清单

厂商使用同一个预置长期 Token，不登录、不刷新 Token。

| 接口 | 作用 | 是否修改状态 |
|---|---|---|
| `GET /vendor/mojing/firmware/releases` | 查询可指定的已发布固件；可用 `hardware_model`、`firmware_channel` 过滤 | 否 |
| `GET /vendor/mojing/devices/{device_id}/ota` | 查询单台设备当前版本、目标版本、最后命令和真实回执 | 否 |
| `POST /vendor/mojing/devices/{device_id}/firmware/ota` | 指定这台设备升级到 body 中的 `firmware_release_id` | 是 |

所有请求统一携带：

```http
Authorization: Bearer <预置厂商测试Token>
```

Token 原文不写入 Git、日志或本文档。交付文件权限为 `0600`，数据库 `backend.vendor_test_tokens` 只保存 64 位 SHA-256 哈希。

## 二、最简调用方式

### 2.1 查询固件

```http
GET /vendor/mojing/firmware/releases?hardware_model=mojing_mirror_v1&firmware_channel=stable
Authorization: Bearer <预置厂商测试Token>
```

实际返回的两条真实固件：

| firmware_release_id | 版本 | 文件大小 | MD5 | latest |
|---|---:|---:|---|---|
| `be49d4d8-ad68-4a7d-a3e3-a001ea3a03fa` | `1.2.0 / 20` | `6164480` | `45521f3eb45a765a43f3d7273e7e368d` | 否 |
| `2c8fb786-d351-4e40-885b-3f2e09863327` | `1.2.1 / 11` | `6205440` | `2c74a1e528f91c5d03f8790f1ba409b7` | 是 |

这两个包都来自旧后端真实固件。`1.2.0` 包内 `version.json` 明确写有 `version_name=1.2.0`、`version_code=20`。

### 2.2 指定设备和版本

```http
POST /vendor/mojing/devices/9cf074f4-eb07-47df-be2c-28b447f11f22/firmware/ota
Authorization: Bearer <预置厂商测试Token>
Content-Type: application/json
```

```json
{
  "firmware_release_id": "be49d4d8-ad68-4a7d-a3e3-a001ea3a03fa",
  "reason": "厂商指定真实1.2.0固件验收"
}
```

返回：

```json
{
  "code": "OK",
  "data": {
    "device_id": "9cf074f4-eb07-47df-be2c-28b447f11f22",
    "firmware_release_id": "be49d4d8-ad68-4a7d-a3e3-a001ea3a03fa",
    "version_name": "1.2.0",
    "version_code": 20,
    "command_id": "cmd_00d52820adc2_1783751299949_5ac7e79e",
    "status": "accepted"
  }
}
```

### 2.3 查询执行结果

```http
GET /vendor/mojing/devices/9cf074f4-eb07-47df-be2c-28b447f11f22/ota
Authorization: Bearer <预置厂商测试Token>
```

终态关键字段：

```json
{
  "device_id": "9cf074f4-eb07-47df-be2c-28b447f11f22",
  "current_version": "1.2.0",
  "current_version_code": 20,
  "target_firmware_release_id": "be49d4d8-ad68-4a7d-a3e3-a001ea3a03fa",
  "ota_status": "completed",
  "command_status": "ack_success",
  "last_ota_command_id": "cmd_00d52820adc2_1783751299949_5ac7e79e",
  "response_payload": {
    "status": "success",
    "message": "firmware_update_completed",
    "result": {
      "version_name": "1.2.0",
      "version_code": 20
    }
  }
}
```

厂商不需要查询通用的命令 GET；这个单设备 OTA 状态接口已经把最后命令和设备版本合并返回。

## 三、真实数据流

```mermaid
sequenceDiagram
    participant Vendor as "硬件厂商工具"
    participant HotGo as "HotGo 后端"
    participant Token as "backend.vendor_test_tokens"
    participant Release as "backend.firmware_releases"
    participant Command as "backend.device_commands"
    participant Devices as "backend.devices"
    participant Audit as "backend.admin_operation_audits"
    participant Center as "百度消息中转站"
    participant Device as "指定模拟设备"

    Vendor->>HotGo: "Bearer 长期测试 Token + device_id + release_id"
    HotGo->>Token: "计算 Token SHA-256，检查 enabled=true"
    HotGo->>Release: "检查 release 已发布、型号和渠道匹配"
    HotGo->>Command: "插入 source=vendor 的 firmware_update"
    HotGo->>Devices: "写入目标 release 和 OTA 状态"
    HotGo->>Audit: "记录 Token、设备、release、command 和原因"
    HotGo->>Center: "只向指定设备 MQTT topic 下发"
    HotGo-->>Vendor: "返回 command_id 和 accepted"
    Center->>Device: "投递指定 release 的下载信息"
    Device->>Device: "下载、校验、模拟安装"
    Device->>Center: "返回 success"
    Center->>HotGo: "投递真实回执"
    HotGo->>Command: "更新 ack_success，保存 response_payload"
    HotGo->>Devices: "更新 current version 和 completed"
    Vendor->>HotGo: "GET 单设备 OTA 状态"
    HotGo-->>Vendor: "返回版本、命令状态和真实回执"
```

## 四、实际验收矩阵

| 编号 | 输入 | 真实结果 |
|---|---|---|
| V01 | 无 Token 查询 release | `VENDOR_TOKEN_REQUIRED` |
| V02 | 错误 Token 查询 release | `VENDOR_TOKEN_INVALID` |
| V03 | 长期 Token 查询 `mojing_mirror_v1/stable` | 返回 `1.2.0`、`1.2.1` 两条真实 release |
| V04 | 指定设备 `MJDE028A82` + 非 latest release `1.2.0` | 真实 MQTT 下发，命令 `cmd_00d52820adc2_1783751299949_5ac7e79e` 最终 `ack_success` |
| V05 | GET 单设备 OTA 状态 | 返回 `completed`、`1.2.0/20` 和设备原始 success 回执 |
| V06 | 同一 Token 指定同一设备恢复 `1.2.1` | 真实 MQTT 下发，命令 `cmd_00d52820adc2_1783751318802_aef78366` 最终 `ack_success` |
| V07 | 设备已是 `1.2.1` 时再次指定同一 release | 返回 `FIRMWARE_ALREADY_INSTALLED`，不创建新命令 |
| V08 | Token 禁用测试 | 集成测试将 `enabled=false/revoked_at=now()` 后，原 Token 立即返回 `VENDOR_TOKEN_INVALID` |
| V09 | 审计落库 | `backend.admin_operation_audits.action=firmware.ota.vendor`，保存 token id、device、release、command、reason |

最终 v4 审计修复复测又执行了两条真实命令：

| 目标版本 | command_id | 最终状态 | 审计 |
|---|---|---|---|
| `1.2.0/20` | `cmd_00d52820adc2_1783751451611_c47c895a` | `ack_success` | 已保存 |
| `1.2.1/11` | `cmd_00d52820adc2_1783751465921_f5b4c7dd` | `ack_success` | 已保存 |

验收结束后设备已恢复为 `1.2.1/11`。

## 五、Token 保存和关闭

本次正式测试 Token：

- token id：`713417a2-4ace-42b6-952b-5562b3d24323`
- 名称：`hardware-vendor-stage10-ota`
- 状态：`enabled=true`
- 数据库只保存 64 位 SHA-256 哈希，原文只存在受保护交付文件。

测试结束时执行：

```sql
update backend.vendor_test_tokens
set enabled=false, revoked_at=now(), updated_at=now()
where id='713417a2-4ace-42b6-952b-5562b3d24323';
```

禁用后无需修改厂商程序，下一次请求立即返回 `VENDOR_TOKEN_INVALID`。如果需要重新开放，建议创建新 Token，不复用已经交付过的原文。

## 六、部署与健康证据

| 项目 | 结果 |
|---|---|
| 镜像 | `hotgo:stage10-ota-v4-20260711-vendor-audit` |
| digest | `sha256:3fa8e9f77f5a44d42b849342923cc1f296016caeccd132557624c086eab108f7` |
| Pod | `hotgo-api-f6db45ff6-9srmp`，API 容器 Ready |
| `/ready` | `ready=true` |
| 依赖 | DB、Baidu IoT/MQTT publisher/subscriber、TOS、Centrifuge 均为 `ok` |

## 七、阶段结论

厂商现在只需要保存一枚长期 Token。调用 POST 时在 URL 指定设备、在 body 指定 release；随后通过单设备 OTA 状态接口读取结果。没有登录、验证码、Token 刷新或额外固件下载 Token。
