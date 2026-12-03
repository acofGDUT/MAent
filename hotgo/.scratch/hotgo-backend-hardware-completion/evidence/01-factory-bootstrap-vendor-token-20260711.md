# 阶段 01 厂商出厂 Bootstrap 公网验收证据

日期：2026-07-11

## 接口

```http
GET https://hotgo-test.onrunlab.com/vendor/mojing/factory/bootstrap
Authorization: Bearer <厂商长期测试 Token>
```

Token 原文按用户要求写在硬件全生命周期本地交付文档中，本证据文件只记录 Token ID：

```text
713417a2-4ace-42b6-952b-5562b3d24323
```

数据库状态：`enabled=true`、`revoked_at=null`，名称为 `hardware-vendor-lifecycle-test`。

## 部署

| 项目 | 结果 |
|---|---|
| Deployment | `test/hotgo-api` |
| 镜像 | `agentv1n8nworkflow-cn-guangzhou.cr.volces.com/mojing2.0/hotgo:factory-bootstrap-mojing-ap-20260711-1607` |
| digest | `sha256:91a691e19539c89997c49a563bbac20c0cd10ff20e5506d349a9464925f41505` |
| Pod | `hotgo-api-5b89b5bfc7-bkq46` |
| Ready | `2/2` |
| Restart | `0` |
| `/ready` | `ready=true` |

## 公网真实测试

| 测试 | 结果 |
|---|---|
| 不传 Token | `VENDOR_TOKEN_REQUIRED` |
| 错误 Token | `VENDOR_TOKEN_INVALID` |
| 正式长期 Token | `code=OK` |
| 出厂注册密钥 | 响应中非空；本证据不记录原文 |
| 出厂参数 | 连续 5 次返回 `ap_ssid_pattern=MoJing_{factory_device_id}_AP`；型号、RSA-2048、指纹格式、AP IP、TCP 端口和注册接口均正确 |
| 缓存控制 | `Cache-Control: no-store`、`Pragma: no-cache` |
| 原厂商接口回归 | 固件 release 列表仍返回 `code=OK` |

## 审计

数据库最新记录：

```text
action=factory.bootstrap.read
actor_admin_id=vendor-token:713417a2-4ace-42b6-952b-5562b3d24323
registration_secret_delivered=true
secret_value_logged=false
```

已检查 `after_summary`，不包含出厂注册密钥原文。

## 撤销验证

使用一枚临时厂商 Token 完成公网测试：

1. 启用时调用 Bootstrap 成功；
2. 数据库设置 `enabled=false`、`revoked_at=now()`；
3. 再次调用立即返回 HTTP 400 和 `VENDOR_TOKEN_INVALID`；
4. 测试结束后删除临时 Token 和对应审计记录。

正式长期 Token未被撤销，仍供硬件厂商后续测试使用。

## 结论

厂商长期 Token、出厂 Bootstrap 接口、Secret 领取、缓存控制、审计和撤销能力均已通过公网真实测试。
