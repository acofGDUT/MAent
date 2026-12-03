# App 用户鉴权闭环

Status: ready-for-human
Type: AFK
User stories covered: 1-7

## 测试验收规范

- [x] 本 issue 已按 [08-测试验收与配置设计规范.md](/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/08-测试验收与配置设计规范.md) 完成配置驱动真实验收。
- [x] 已通过 HotGo 原生命令 `go run main.go http` 启动，运行配置来自 `server/manifest/config/config.yaml`，`/ready` 返回 PostgreSQL 和 Redis 均为 `ok`。
- [x] 已通过 `./scripts/acceptance_01_07_real.sh`，证据文件：[01-07-config-driven-acceptance-20260706165856.md](../acceptance/01-07-config-driven-acceptance-20260706165856.md)。

## What to build

实现 App 用户体系的第一条完整路径：覆盖微信小程序和移动 App 两类客户端平台，支持微信小程序一键登录、手机号验证码登录、邮箱验证码登录、账号密码登录、token 签发与刷新、登出、当前 App 用户上下文、用户资料读取/更新，以及和 HotGo 后台管理员体系的隔离。完成后，后续 App API 都能从 token 上下文获得当前用户，不再信任前端传入的 `user_id`。

## Implementation and real acceptance

2026-07-06 已通过 HotGo 原生命令 `go run main.go http` 启动真实后端，并连接 PostgreSQL `backend` schema 验收。

证据文件：[01-07-config-driven-acceptance-20260706165856.md](../acceptance/01-07-config-driven-acceptance-20260706165856.md)

覆盖的平台和登录方式：

- 平台：`wechat_miniprogram`、`mobile_app`。
- 登录方式：微信小程序一键登录、手机号验证码、邮箱验证码、账号密码注册/登录。
- token：access/refresh 签发、refresh 后旧 token 撤销、logout 后 token 失效。
- 上下文：`/api/mojing/auth/me`、`/api/mojing/user/profile` 只从 Bearer token 解析当前 App 用户。

2026-07-07 规范更新：

- App 鉴权入口已迁入 HotGo 原生分层：`api/api/mojing/auth/v1` -> `controller/api/mojing/auth` -> `service.MojingAuth()` -> `logic/mojing/auth`。
- 覆盖 `/api/mojing/auth/verification-codes/send`、微信小程序登录、手机号/邮箱验证码登录、账号密码注册/登录、refresh、logout、me、profile。
- 当前用户上下文复用 `logic/mojing/auth` Bearer token 校验，不复用 HotGo admin 用户。
- Verification: `go test ./internal/logic/mojing/auth ./internal/controller/api/mojing/auth ./api/api/mojing/auth/... -count=1`。
- 验证码：真实写入 `backend.auth_verification_events`，验收覆盖重放和过期错误。
- 隔离：使用 `backend.users/auth_identities/auth_tokens`，不复用 HotGo admin 用户。

## Acceptance criteria

- [x] 实现必须符合 HotGo 后端规范 `00-HotGo后端设计总纲.md`、`01-代码结构与分层设计规范.md`、`02-App接口与实时通信设计规范.md`、`03-领域边界与数据权属设计规范.md`、`07-错误码Trace与可观测性设计规范.md`、`06-数据库与迁移设计规范.md`，不得复用 HotGo admin 用户表作为 App 用户。
- [x] App 用户、登录身份、客户端平台和 token 会话独立于 HotGo admin 用户。
- [x] 登录入口明确区分客户端平台，至少覆盖 `wechat_miniprogram` 和 `mobile_app`，同一 App 用户可以在不同平台建立会话。
- [x] 微信小程序一键登录能创建或复用 App 用户，并返回 App token。
- [x] 手机号验证码登录和邮箱验证码登录能创建或复用 App 用户，并返回 App token；验证码校验失败、过期和重放返回统一业务错误码与 `trace_id`。
- [x] 账号密码登录能使用已设置的密码身份签发 App token；密码注册、设置或重置如果纳入本 issue，也必须走独立用例，密码不得明文存储或出现在日志、响应中。
- [x] token 刷新、登出和过期错误返回统一业务错误码与 `trace_id`。
- [x] App 用户资料可读取和更新，敏感身份字段不明文泄露。
- [x] 任何 App API 当前用户均来自鉴权上下文，前端传入 `user_id` 不作为权限依据。
- [x] 测试覆盖微信小程序一键登录、手机号验证码登录、邮箱验证码登录、账号密码登录、刷新、登出、当前用户上下文、跨平台会话和用户伪造拦截。

## Blocked by

- [01-hotgo-mojing-backend-baseline.md](./01-hotgo-mojing-backend-baseline.md)
