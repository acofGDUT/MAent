# 设备 token 鉴权与硬件专用 API 门禁

Status: ready-for-human
Type: AFK
User stories covered: 9-10, 19-20

## Parent

[HotGo 硬件生产闭环补完 PRD](../PRD.md)

## 规范要求

实施本 issue 前，必须完整阅读并遵守 `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/` 下的现行规范。不得只按本 issue 文本自行发挥；若 issue 与规范冲突，以规范为准，并在实现记录中说明冲突点。

本 issue 至少受以下规范约束：

- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/00-HotGo后端设计总纲.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/01-代码结构与分层设计规范.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/02-App接口与实时通信设计规范.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/03-领域边界与数据权属设计规范.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/05-设备与硬件链路设计规范.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/06-数据库与迁移设计规范.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/07-错误码Trace与可观测性设计规范.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/08-测试验收与配置设计规范.md`

特别要求：涉及配置、真实依赖、HTTP、MQTT、Baidu IoT、Volc、TOS、RTC、Admin 或 DB 证据时，必须按 `08-测试验收与配置设计规范.md` 留下 HotGo 原生启动、配置文件、`/ready`、接口/DB/日志证据，不能用 standalone helper 或临时环境变量替代正式验收。

## What to build

为硬件专用 API 建立独立于 App 用户和 Admin 用户的设备鉴权边界。设备注册后获得长期有效的 Device Token；后续 License、RTC 凭证和硬件解绑等接口必须从设备鉴权上下文识别真实 device，而不是信任请求体里的 device code。Device Token 不做定时刷新，解绑或换绑时主动撤销，设备禁用或退役后拒绝鉴权。

完成后，硬件 API 不再允许匿名测试入口或 App/Admin token 替代设备身份。

## Acceptance criteria

- [x] 设备 token 或签名凭证能从已注册设备身份校验，并在请求上下文中提供可信 device id/device code。
- [x] 硬件专用 API 不信任请求体传入的 device code 作为权限依据；请求体只能作为辅助参数或一致性校验。
- [x] 未注册设备、错误或已撤销 token、被禁用或退役设备访问硬件 API 时返回稳定错误码。
- [x] 设备鉴权和 App 用户鉴权、Admin 鉴权清晰分离，不复用用户 token 表达硬件身份。
- [x] 旧后端临时免鉴权测试接口的能力不能作为生产入口保留；如需联调开关，必须默认关闭并受配置约束。
- [x] 测试覆盖长期有效设备 token、错误 token、显式撤销 token、伪造 device code、禁用设备、退役设备、未注册设备和跨设备访问。
- [ ] License、RTC credential、硬件解绑等代表性接口至少各有一个鉴权 smoke，证明门禁在真实路由上生效。
- [x] 日志和错误响应不得泄露 token、签名原文或设备 secret。

## Implementation evidence

- 2026-07-08 新增独立硬件 token 表 `backend.device_tokens`，不复用 App `backend.auth_tokens`。
- `RegisterDevice` 成功后签发 `device_auth.device_token`；服务端只保存 token hash。
- 新增 `IssueDeviceToken` 和 `AuthenticateDevice` 领域用例，鉴权成功后返回可信 `device_id/device_code`。
- 鉴权检查请求体 `device_id/device_code` 与 token 归属是否一致；不一致返回 `DEVICE_AUTH_DEVICE_MISMATCH`。
- 错误 token、已撤销 token、禁用设备、退役设备分别返回稳定错误码。
- 硬件内部路由已接入设备 token 鉴权：`/internal/devices/{device_id}/activate`、`/internal/mqtt/presence`、`/internal/mqtt/state`、`/internal/mqtt/command-responses`、`/internal/hardware-dialogues`。

## Real acceptance

tests:

```bash
cd /Volumes/tiancai/魔镜重构/hotgo/server
go test -count=1 ./internal/logic/mojing/device ./internal/router
```

real_http_smoke:

- 通过 `POST /internal/devices/register` 真实注册测试设备，响应返回 `device_auth.device_token`。
- 使用返回 token 调 `POST /internal/devices/{device_id}/activate`。
- 路由鉴权通过，进入设备领域激活策略；由于测试设备没有 activated License，按预期返回 `DEVICE_LICENSE_NOT_ACTIVATED`，证明入口使用的是设备 token 而不是匿名请求体。
- 本次 smoke 设备数据已清理。

known_gaps:

- RTC credential 和硬件解绑专用 API 尚未在 01-05 范围内实现，因此对应路由级鉴权 smoke 仍待后续 issue 覆盖。
- License 当前 App 查询入口仍是 App token 边界；设备侧 License 凭证下载/获取入口待 provider/credential issue 补齐。

capacity:

- `device_tokens` 为低频签发、按 hash 查询；解绑或换绑时撤销该设备全部有效 Token，历史撤销记录按审计保留策略清理。

## Blocked by

- [02-device-registration-baidu-iot-provisioning.md](./02-device-registration-baidu-iot-provisioning.md)
