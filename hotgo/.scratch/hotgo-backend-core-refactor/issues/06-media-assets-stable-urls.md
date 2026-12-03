# 媒体资产与长期 URL 闭环

Status: ready-for-human
Type: AFK
User stories covered: 21, 26, 48-49

## 测试验收规范

- [x] 本 issue 已按 [08-测试验收与配置设计规范.md](/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/08-测试验收与配置设计规范.md) 完成配置驱动真实验收。
- [x] 已通过 HotGo 原生命令 `go run main.go http` 启动，运行配置来自 `server/manifest/config/config.yaml`，`/ready` 返回 PostgreSQL 和 Redis 均为 `ok`。
- [x] 已通过 `./scripts/acceptance_01_07_real.sh`，证据文件：[01-07-config-driven-acceptance-20260706165856.md](../acceptance/01-07-config-driven-acceptance-20260706165856.md)。

## What to build

实现媒体资产的最小闭环：上传意图、对象存储引用、短期上传 URL、长期稳定访问 URL、媒体归属校验和 App/Agent 可用的文件访问入口。完成后，图片、语音、硬件照片和报告附件不再由各业务域私自拼 URL。

## Implementation and real acceptance

2026-07-06 已通过真实后端和 PostgreSQL `backend.media_assets` 验收媒体资产闭环。

证据文件：[01-07-config-driven-acceptance-20260706165856.md](../acceptance/01-07-config-driven-acceptance-20260706165856.md)

验收资产：

- App 上传资产：`1ab6c426-97ff-472b-a079-b14afbdade9d`
- 硬件拍照资产：`d80f37f8-e21d-4dd2-a739-704bb7f2d21e`
- 稳定 URL：`http://127.0.0.1:18082/media/assets/{asset_id}`

覆盖路径：

- `POST /api/mojing/media/assets` 创建媒体资产和短期上传租约。
- `GET /api/mojing/media/assets/{asset_id}` 校验当前用户归属。

2026-07-07 规范更新：

- App 媒体资产入口已迁入 HotGo 原生 `/api/mojing/media/assets*`。
- 公开稳定媒体 URL 仍为 `/media/assets/{asset_id}`，由原生 `router.RegisterMojingInternalRoutes` 转调 `service.MojingMedia().PublicMediaAsset`。
- capture_photo 成功回包继续收敛为 `backend.media_assets` 稳定 URL。
- Verification: `go test ./internal/logic/mojing/media ./internal/controller/api/mojing/media ./internal/router -count=1`。
- `GET /media/assets/{asset_id}` 作为 Agent/内部链路可用的长期稳定 URL。
- 响应不包含 TOS/火山密钥；对象存储只记录 `object_key` 和稳定访问入口。

## Acceptance criteria

- [x] 实现必须符合 HotGo 后端规范 `00-HotGo后端设计总纲.md`、`01-代码结构与分层设计规范.md`、`02-App接口与实时通信设计规范.md`、`03-领域边界与数据权属设计规范.md`、`05-设备与硬件链路设计规范.md`、`07-错误码Trace与可观测性设计规范.md`、`06-数据库与迁移设计规范.md`，不得让业务域私自拼接对象存储 URL。
- [x] 媒体资产能记录 owner、来源、对象 key、内容类型、大小和访问策略。
- [x] 上传租约或短期上传 URL 与长期访问 URL 明确分离。
- [x] Agent 需要使用的图片 URL 必须长期有效，不能返回只覆盖数分钟的预签名链接。
- [x] App 访问媒体时校验当前用户归属。
- [x] TOS/火山相关密钥不暴露到 App 响应或日志。
- [x] 测试覆盖媒体创建、归属校验、稳定 URL、短期上传 URL 分离和敏感信息不泄露。

## Blocked by

- [01-hotgo-mojing-backend-baseline.md](./01-hotgo-mojing-backend-baseline.md)
- [02-app-identity-auth.md](./02-app-identity-auth.md)
