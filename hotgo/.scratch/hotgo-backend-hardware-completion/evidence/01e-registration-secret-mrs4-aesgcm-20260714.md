# 阶段 01 补充验收：AES-256-GCM mrs4

验收时间：2026-07-14（Asia/Shanghai）

## 当前算法

| 项目 | 当前实现 |
|---|---|
| 明文 | 8 字节大端 Unix 毫秒时间戳 + 2 字节大端批次长度 + UTF-8 批次号 |
| 密钥 | 后端根密钥经 SHA-256 派生为 32 字节 AES 密钥 |
| 加密 | AES-256-GCM |
| nonce | 每次签发由系统密码学随机源生成 12 字节 |
| AAD | `mrs4` |
| 认证标签 | GCM 16 字节 tag |
| 外部格式 | `mrs4` + `Base32_NoPadding(nonce + ciphertext + tag)` |

## 公网 Bootstrap 验收

| 检查项 | 结果 |
|---|---|
| 连续调用 | 5 次 |
| 唯一密文 | 5 条，证明随机 nonce 没有复用 |
| 密文长度 | 97 |
| 字符范围 | 5 条均满足 `^[A-Za-z0-9]+$` |
| 明文时间戳 | 5 条密文中均不存在 `1783992600000` |
| 明文批次编码 | 5 条密文中均不存在 `JVFC2VCFKNKC2MRQGI3DANZRGQWTAMBR` |
| 解密结果 | HotGo 均能恢复 `MJ-TEST-20260714-001` 和 `1783992600000` |

本轮其中一条真实密文：

```text
mrs47YMAVJ2XCCL7MPJAY4NQSGXXTE7W336KAW2NNFXT6ZLXPKXF7CDG3QESMIR2VG252ZVUQ6KPHQEKXVC2NBCSS34LKXX7K
```

## 部署证据

| 项目 | 结果 |
|---|---|
| 镜像 | `hotgo:device-registration-mrs4-aesgcm-v7-20260714-1845` |
| digest | `sha256:8445e207e957fdb88a4d32f36dadb555b0d368db609a21e0bdc860c95ad8c7ec` |
| Pod | `hotgo-api-6cd89bcc68-gr42s`，`2/2 Ready`，重启数 `0` |
| `/ready` | `ready=true`、`device_registration=ok`、`baidu_iot=ok` |

## 真实注册与数据库证据

| 检查项 | 结果 |
|---|---|
| Pairing Session | `bcabb1a3-fd83-4b7e-b9d7-f8b255018177` |
| 设备 ID | `cd55ee50-e031-4efd-b2f3-2df33ea2ecfc` |
| `device_sn` | `54A670666D58` |
| 注册结果 | `lifecycle_state=registered`，Pairing 状态为 `device_registered` |
| 数据库版本 | `registration_secret_version=mrs4` |
| 数据库批次 | `factory_batch_id=MJ-TEST-20260714-001` |
| 数据库出厂时间 | 换算为 Unix 毫秒后为 `1783992600000` |
| 密文原文 | `backend.devices.registration_secret` 与设备提交值逐字一致 |
| 保密检查 | 数据库密文原文中不存在明文时间戳和批次 Base32 |

## 负向与兼容验证

| 用例 | 结果 |
|---|---|
| 修改 `mrs4` 密文最后一个字符 | GCM 认证失败，接口返回 `DEVICE_REGISTER_SECRET_INVALID`，数据库记录数为 `0` |
| 提交旧 `mrs3`，故意不传硬件指纹 | 返回 `DEVICE_HARDWARE_FINGERPRINT_REQUIRED`，证明旧凭证已通过兼容验签 |
| 单元测试提交旧 `mrs2/mrs1` | 验签和声明解析通过 |

结论：外部拿到 `mrs4` 只能看到随机密文；没有 HotGo 根密钥无法读出或修改批次和出厂时间。
