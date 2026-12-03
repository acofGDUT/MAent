# 固定测试账号与 mock 验证码登录 smoke

Status: ready-for-human

Affected repositories:

- `hotgo`
- `mojing_frontend_v1`

## Parent

[魔镜小程序真实验收流程 PRD](../PRD.md)

## User stories covered

6-8, 21

## What to build

建立固定测试账号的注册/登录验收闭环。短信服务尚未接入时，验收使用固定 mock 验证码，但登录、token、用户会话、资料读取等链路必须走真实 HotGo 后端和真实数据库。该切片完成后，验收人员可以在打开小程序前先用 smoke 证明登录链路可用。

## Acceptance criteria

- [x] 固定测试手机号和固定 mock 验证码在验收流程中有明确约定。
- [x] smoke 能触发验证码发送或写入等价 mock-code 准备动作，并完成手机号验证码登录。
- [x] 登录响应包含可用 access token 和 refresh token，且后续鉴权接口能成功访问。
- [x] smoke 能验证当前用户资料或等价 authenticated profile 接口返回成功。
- [x] 小程序登录页使用同一 HotGo 登录契约，不再依赖旧路径。
- [x] 失败时输出具体 HTTP 状态、响应体摘要和本地 HotGo 日志定位方式。
- [x] 验收证据包含登录请求、响应摘要和鉴权后接口结果。

## Blocked by

- [01-acceptance-topology-startup.md](01-acceptance-topology-startup.md)

## Implementation notes

已提供并验证固定账号登录 smoke。默认账号为 `13900000001`，mock 验证码为 `123456`；脚本不输出 token 原文，只输出 token 是否存在和鉴权后 profile 结果。

## Evidence

- [01-03-acceptance-20260708-1455.md](../evidence/01-03-acceptance-20260708-1455.md)
