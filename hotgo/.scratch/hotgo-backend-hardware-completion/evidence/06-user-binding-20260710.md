# 阶段 06 用户绑定 / 配网完成验收证据

日期：2026-07-10

## 验收对象

- 模拟设备：`factory_device_id=AEA3559A8160`
- HotGo 设备：`65904d3f-51aa-4eb0-a438-784cfa37e221` / `MJF9C28569`
- Pairing Session：`2a069430-8157-456e-bc40-0e1d35c79ba7`
- 原配网用户：`bced6a09-2d2d-4c70-a382-4bb0f42040d0`
- 绑定：`eebd03a6-f31c-433b-b9f6-fd3596e635f3`
- HotGo：`http://118.145.191.187`

App Token、Pairing Token、WiFi 凭据、设备 Token、MQTT Secret、License 原文和外部 provider 密钥不记录在本文件。

## 实现补齐

- 绑定事务按用户获取 advisory lock，再锁定目标设备行；两用户并发抢绑时仅一个成功。
- 数据库约束和领域规则一致：一设备一活跃 owner，一用户可多设备，一用户一默认设备。
- 同用户重复绑定返回原 `binding_id`，不新增活跃记录；非空别名可幂等更新。
- 绑定成功后刷新用户设备摘要、发布绑定变更事件，并将同一未过期 Pairing Session 推进为 `success`。

## 真实链路

1. 旧 App Token 已过期，正式接口返回 `AUTH_TOKEN_INVALID`；通过手机验证码接口重新登录原用户，没有伪造用户或直接写 Token。
2. 阶段 05 Pairing Session 已过期，新建会话后用同一设备重放 TCP `set_wifi`、注册复用、真实 MQTT status 和 License 幂等激活。
3. App 调用 `POST /api/mojing/devices/{device_id}/bind`，返回 `bound=true`、`is_primary=true` 和绑定 ID。
4. 同一用户立即重放绑定，返回同一 ID 和原 `bound_at`，仅别名更新为“阶段06验收魔镜-幂等”。
5. 另一通过正式密码注册获得 Token 的用户抢绑同一设备，业务错误为 `DEVICE_BOUND_CONFLICT`；该冲突测试用户已清理。

## API 与 DB 证据

- 绑定：仅一条 `active`，owner 为原 Pairing 用户，`is_primary=true`。
- 用户摘要：`has_bound_device=true`、`bound_device_count=1`、`primary_device_code=MJF9C28569`、快照数量 `1`。
- Pairing Session：`status=success`，`device_registered_at/mqtt_online_at/activated_at/bound_at/completed_at` 全部非空。
- 我的设备：`MJF9C28569`、`activated`、`is_primary=true`、`online/connected`。
- 设备命令：绑定不下发 `user_bind`，相关命令数为 `0`；owner 由 HotGo 权威判定。
- `/ready`：`ready=true`，DB、Redis、设备注册、License 和 TOS 检查均为 `ok`。

## 部署

- 镜像：`agentv1n8nworkflow-cn-guangzhou.cr.volces.com/mojing2.0/hotgo:stage06-user-binding-20260710-1537`
- digest：`sha256:3635866db04c358087e36ef90d8f8be103a37cf89665bee56761468f321e1288`
- Pod：`test/hotgo-api-6d9cc75f4-nxpkb`，Ready，重启数 `0`

## 验证命令

```bash
cd /Volumes/tiancai/魔镜重构/hotgo/server
go test -count=1 ./internal/logic/mojing/device ./internal/router ./internal/controller/api/mojing/device ./api/api/mojing/device/v1
go vet ./internal/logic/mojing/device ./internal/router ./internal/controller/api/mojing/device ./api/api/mojing/device/v1
go test -run '^$' ./...
```

结果：全部通过。

## 结论

阶段 06“用户绑定 / 配网完成”通过。该设备已有唯一 owner，是用户默认设备，本次 Pairing Session 已进入 `success`。
