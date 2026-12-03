# 阶段 01 补充验收：无点号 mrs2 与 Unix 毫秒时间戳

验收时间：2026-07-14（Asia/Shanghai）

## 验收目标

- 新签发的 `registration_secret` 不包含点号；
- `factory_manufactured_at` 通过 JSON 数字返回 Unix 毫秒时间戳；
- 新密钥能够完成真实设备注册并保存提交原文；
- 篡改后的密钥被拒绝；
- 已烧录的旧点号 `mrs1` 仍可作为兼容输入验签。

## 部署证据

| 项目 | 结果 |
|---|---|
| 镜像 | `hotgo:device-registration-mrs2-ms-v5-20260714-1803` |
| digest | `sha256:781190138948dc145940d565225d25a2ca44550b0600974147d04f798c3e73fd` |
| Pod | `hotgo-api-57cf868d9d-8z69x`，`2/2 Ready`，重启数 `0` |
| `/ready` | HTTP 200，`ready=true`，`device_registration=ok`、`baidu_iot=ok` |

## Bootstrap 真实结果

| 检查项 | 结果 |
|---|---|
| 密钥版本 | `mrs2` |
| 密钥结构 | `mrs2_1783992600000_JVFC2VCFKNKC2MRQGI3DANZRGQWTAMBR_<64位十六进制签名>` |
| 是否含点号 | 否 |
| 批次 | `MJ-TEST-20260714-001` |
| `factory_manufactured_at` | JSON number：`1783992600000` |
| 确定性 | 使用正式厂商 Token 连续请求 5 次，密钥哈希只有 1 个唯一值 |
| 无 Token | `VENDOR_TOKEN_REQUIRED` |
| 错误 Token | `VENDOR_TOKEN_INVALID` |
| 缓存控制 | `Cache-Control: no-store`、`Pragma: no-cache` |
| 审计字段类型 | `factory.bootstrap.read.after_summary.factory_manufactured_at` 为 JSON `number` |

## 真实注册与数据库证据

| 检查项 | 结果 |
|---|---|
| Pairing Session | `33aee0bc-ce5a-42e0-a764-77e06361d75a` |
| 设备 ID | `737a5aaf-6160-4ccc-86f4-3fde820aaa7a` |
| `device_sn` | `9DDF0E847409` |
| 注册结果 | `lifecycle_state=registered`，真实 Baidu IoT Provider 成功 |
| Pairing 结果 | `status=device_registered` |
| 数据库密钥版本 | `registration_secret_version=mrs2` |
| 数据库批次 | `factory_batch_id=MJ-TEST-20260714-001` |
| 数据库出厂时间 | `timestamptz` 换算为 Unix 毫秒后等于 `1783992600000` |
| 原文保存 | `backend.devices.registration_secret` 与设备提交值逐字一致，且不含点号 |

## 负向与兼容验证

| 用例 | 结果 |
|---|---|
| 修改 `mrs2` 签名最后一个字符 | 返回 `DEVICE_REGISTER_SECRET_INVALID`，数据库记录数 `0` |
| 提交同批次旧点号 `mrs1`，故意不传硬件指纹 | 返回 `DEVICE_HARDWARE_FINGERPRINT_REQUIRED`，说明旧密钥已通过验签并进入下一项请求校验 |

结论：当前 Bootstrap 只签发无点号 `mrs2`；`factory_manufactured_at` 是 Unix 毫秒整数；旧 `mrs1` 仅保留兼容验签能力。
