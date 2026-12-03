# 阶段 1 补充验收：`device_sn` 与可追溯 `registration_secret`

验收时间：2026-07-14（Asia/Shanghai）

## 验收目标

1. 原 `factory_device_id` 契约统一改名为 `device_sn`；
2. `registration_secret` 能解析出批次号和批次出厂时间；
3. 修改密钥载荷后不能通过 HotGo 验证；
4. 真实注册后，数据库能直接按设备序列号追溯出厂信息，并保存设备实际提交的密钥原文。

## 现行密钥格式

```text
mrs1.<Base64URL(JSON载荷)>.<Base64URL(HMAC-SHA256签名)>
```

载荷字段为 `v`、`batch_id`、`manufactured_at`。载荷可读，签名密钥仅保存在 HotGo；厂商和设备无法伪造另一批次或另一出厂时间。

## 自动测试

| 测试 | 结果 |
|---|---|
| 生成密钥后验签并恢复原批次/时间 | 通过 |
| 修改载荷后再次验签 | 被拒绝，通过 |
| 模拟设备出厂状态和注册请求包含 `device_sn` | 通过 |
| 注册后保存 `device_sn`、批次、出厂时间和 `mrs1` 版本 | 通过 |
| Device、VendorOps、Health、Config 和模拟器相关 Go 测试 | 通过 |

## 公网部署

| 项目 | 结果 |
|---|---|
| 镜像 | `agentv1n8nworkflow-cn-guangzhou.cr.volces.com/mojing2.0/hotgo:device-registration-secret-store-v3-20260714-1640` |
| digest | `sha256:44ade910f75298e94a4367f90649db41069e32d1687d08ecd424b9285f5b262f` |
| Pod | `hotgo-api-cb8d784c6-k9dbz` |
| Pod 状态 | `2/2 Ready`，两个容器重启数均为 `0` |
| `/ready` | `ready=true` |

## Bootstrap 真实验收

使用文档中的可撤销长期厂商 Token 连续调用 5 次：

| 检查项 | 实际结果 |
|---|---|
| `registration_secret_version` | `mrs1` |
| `factory_batch_id` | `MJ-TEST-20260714-001` |
| `factory_manufactured_at` | `2026-07-14T09:30:00+08:00` |
| 5 次密钥是否相同 | 相同，同一批次可稳定烧录 |
| AP 规则 | `MoJing_{device_sn}_AP` |
| 未传 Token | `VENDOR_TOKEN_REQUIRED` |
| 错误 Token | `VENDOR_TOKEN_INVALID` |
| 公网篡改测试 | 修改真实 `mrs1` 最后一个签名字符后注册，返回 `DEVICE_REGISTER_SECRET_INVALID` |
| 篡改请求落库 | `backend.devices` 中对应 `device_sn` 行数为 `0` |

Bootstrap 调用本身不会把密钥原文写入审计或普通日志；设备完成注册后，原文按当前产品要求保存到 `backend.devices.registration_secret`。

## 公网注册与数据库留痕

真实创建 Pairing Session，使用 Bootstrap 返回的密钥、模拟设备自己生成的 RSA 公钥、硬件指纹和 `device_sn` 调用 `/internal/devices/register`。

| 字段 | 实际结果 |
|---|---|
| Pairing Session | `c7464c89-c69b-4371-8459-ef80f7e15889`，有效期 7 天 |
| `device_id` | `ac62e7b7-0030-40b1-99e7-72bebeb9be95` |
| `device_code` | `MJ3A0F89CD` |
| `device_sn` | `02F85A306BA1` |
| 生命周期 | `registered` |
| Baidu MQTT | 真实分配成功，响应中的一次性 Secret 未写入本文 |
| `backend.devices.factory_batch_id` | `MJ-TEST-20260714-001` |
| `backend.devices.factory_manufactured_at` | `2026-07-14 09:30:00+08:00` |
| `backend.devices.registration_secret_version` | `mrs1` |
| `backend.devices.registration_secret` | 与设备注册请求提交的 Bootstrap 原文完全一致 |
| 厂商 OTA 状态查询 | 返回同一 `device_sn=02F85A306BA1`，证明序列号已进入正式查询契约 |

原文落库改造后又使用新模拟设备完成一次真实注册：

| 字段 | 实际结果 |
|---|---|
| `device_id` | `23263431-4fcc-4c3c-ac34-07942dab648d` |
| `device_sn` | `022C60AF1CAD` |
| `backend.devices.registration_secret` | 与本次 Bootstrap 返回原文逐字一致 |
| 原文长度 | `165` |
| `/ready` | `ready=true` |

改造前已经属于当前 `mrs1` 批次、但原文字段为空的 1 台验收设备已按同一确定性批次密钥回填。回填后当前批次共有 2 台设备保存原文，缺失数为 0；`legacy` 设备未做猜测性回填。

数据库同时保存设备序列号、可查询的出厂元数据和设备注册时提交的 `registration_secret` 原文。原文只进入 `backend.devices`，不进入厂商 Bootstrap 审计摘要和普通日志。

## 结论

阶段 1 的新契约验收通过：厂商拿到的是可追溯、不可篡改的批次注册密钥；设备使用 `device_sn`；HotGo 注册后可以直接定位设备属于哪一批、该批出厂时间是什么。
