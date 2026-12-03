# 阶段 01 补充验收：连续字母数字 mrs3

验收时间：2026-07-14（Asia/Shanghai）

## 验收目标

- 新签发的 `registration_secret` 是一整串连续字母数字；
- 不包含点号、下划线、横线或其他分隔符；
- 保持批次和 Unix 毫秒出厂时间可解析、HMAC 防篡改；
- 旧 `mrs2`、`mrs1` 仅作为兼容输入。

## 当前编码

```text
mrs3 + 13位毫秒时间戳 + 3位批次Base32长度 + 批次Base32 + 64位HMAC十六进制签名
```

当前真实值的解析结果：

| 固定位置 | 内容 |
|---|---|
| 第 1～4 位 | `mrs3` |
| 第 5～17 位 | `1783992600000` |
| 第 18～20 位 | `032`，表示后续批次编码有 32 个字符 |
| 随后 32 位 | `JVFC2VCFKNKC2MRQGI3DANZRGQWTAMBR` |
| 最后 64 位 | HMAC-SHA256 小写十六进制签名 |

整串长度为 116，正则校验 `^[A-Za-z0-9]+$` 通过。

## 部署证据

| 项目 | 结果 |
|---|---|
| 镜像 | `hotgo:device-registration-mrs3-contiguous-v6-20260714-1820` |
| digest | `sha256:0dcb7f01e09b3fdc19a903d5df32c291e8e8d1c61ba6e705c7750bb51856e021` |
| Pod | `hotgo-api-89bfc6b65-68qnt`，`2/2 Ready`，重启数 `0` |
| `/ready` | `ready=true`、`device_registration=ok`、`baidu_iot=ok` |

## 注册和数据库证据

| 检查项 | 结果 |
|---|---|
| Pairing Session | `d9146832-0c0a-4966-8194-2f18f8bcef7a` |
| 设备 ID | `3a2036de-0631-412a-a9d9-27f0c992cd79` |
| `device_sn` | `D53B271798BF` |
| 注册结果 | `lifecycle_state=registered`，Pairing 状态为 `device_registered` |
| 数据库版本 | `registration_secret_version=mrs3` |
| 数据库批次 | `factory_batch_id=MJ-TEST-20260714-001` |
| 数据库出厂时间 | 换算为 Unix 毫秒后为 `1783992600000` |
| 原文保存 | `backend.devices.registration_secret` 与设备提交值逐字一致，且只含字母数字 |

## 负向和兼容验证

| 用例 | 结果 |
|---|---|
| 修改 `mrs3` 最后一个签名字符 | `DEVICE_REGISTER_SECRET_INVALID`，数据库记录数为 `0` |
| 提交旧下划线 `mrs2`，故意不传硬件指纹 | 返回 `DEVICE_HARDWARE_FINGERPRINT_REQUIRED`，证明旧密钥已通过验签并进入下一项校验 |
| 单元测试提交旧点号 `mrs1` | 验签和声明解析通过 |

结论：当前 Bootstrap 只签发无任何分隔符的连续字母数字 `mrs3`。
