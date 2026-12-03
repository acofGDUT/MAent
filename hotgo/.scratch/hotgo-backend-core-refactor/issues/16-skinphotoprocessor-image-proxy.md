# SkinPhotoProcessor 图片处理页面展示闭环

Status: ready-for-human
Type: AFK
Affected repos: hotgo, mojing_frontend_v1
User stories covered: 36-39

## 测试验收规范

本 issue 的验收必须遵守 `docs/执行规范/HotGo后端规范`，尤其是：

- `00-HotGo后端设计总纲.md`
- `02-App接口与实时通信设计规范.md`
- `03-领域边界与数据权属设计规范.md`
- `04-任务MQ与外部服务接入设计规范.md`
- `06-数据库与迁移设计规范.md`
- `08-测试验收与配置设计规范.md`
- `09-外部服务数据前端展示设计规范.md`

验收要求：

- 必须同时给出 HotGo 后端 HTTP 证据和 `mojing_frontend_v1` 前端页面/路由 smoke 证据。
- 页面内容、视觉结构、信息层级不重做；只替换数据来源和数据语义。
- 前端只调用 HotGo App API，不直连 SkinPhotoProcessor。
- SkinPhotoProcessor 只拥有图片裁剪/处理结果；HotGo 只拥有 App 用户授权、媒体资产引用和聊天链路入口。
- HotGo 不直接读取 SkinPhotoProcessor 数据库或内部文件系统，不暴露 SkinPhotoProcessor 内部 URL 或内部 schema。
- 图片处理是当前前端页面的“上传图片进入聊天/识别链路”，不是独立报告详情页；不要为了代理而新增前端页面。
- 如 SkinPhotoProcessor 缺少页面所需 API，必须在本 issue 记录服务侧 API 要求或 follow-up，不能用 mock 伪装完成。

## What to build

把相机拍照、护肤柜识别入口和聊天图片上传链路接入 HotGo 管理的图片处理 API。

HotGo 负责：

- 校验当前 App 用户身份、会话归属和媒体资产归属。
- 接收前端上传或已稳定化的图片 URL，调用 SkinPhotoProcessor 生产处理后图片。
- 将 SkinPhotoProcessor 的 `{url, region, size}` 映射为 HotGo 稳定媒体资产/聊天可展示图片字段。
- 将无脸、区域非法、下载失败、上传失败、超时等错误映射成 HotGo App API 稳定错误码。

前端负责：

- 保持 `pages/camera`、`pages/skincare-cabinet/recognize`、`pages/chat-detail` 现有页面内容和跳转不变。
- 图片消息发送时使用 HotGo 返回的稳定 `imageUrl`，不把本地临时路径或 base64 发送给聊天后端。
- 保留当前图片气泡、pending 缩略图和失败重试体验。

## 页面字段映射表

| 前端入口 | 当前显示/使用字段 | HotGo App API 目标 | 外部服务权属 |
| --- | --- | --- | --- |
| `pages/camera/index` | `devicePosition`, `flash`, `tempImagePath`，通过 `cameraCapture` 回传调用页 | 不直接调外部服务；图片进入后续 HotGo 上传/处理链路 | 无，页面只产生本地临时图 |
| `pages/skincare-cabinet/recognize/index` | 相机/相册得到的 `tempFilePath`，写入 `SKINCARE_RECOGNIZE_PENDING_IMAGE_KEY` 后跳转 `pages/chat-detail?type=genie` | 不新增独立识别详情页；后续由 chat detail 消费图片并调用 HotGo | 无，页面只产生本地临时图 |
| `pages/chat-detail/index` 图片上传 | 压缩后的本地文件、`sessionId`、上传返回的 `imageUrl`，可选 `fileId`, `thumbnailUrl`, `width`, `height` | `/api/mojing/chat/image/upload` 或 `/api/mojing/skin-photos/process`，最终返回稳定 `imageUrl` | HotGo 媒体资产归属，SkinPhotoProcessor 处理图片 |
| `pages/chat-detail/index` 图片消息 | `messageType: image`, `content`, `imageUrl`, `sessionId`，pending 缩略图和用户图片气泡 | HotGo Chat/Agent 消息发送 API | Chat/Agent 拥有会话，HotGo 拥有媒体引用 |
| SkinPhotoProcessor 服务调用 | 请求 `{image_url, region}`，响应 `{url, region, size}`，错误 `400/422/500` | HotGo adapter 内部调用，前端不可见 | SkinPhotoProcessor |

## App API and task recovery

当前图片处理链路不默认建成长任务结果页：

- 如果只是同步裁剪/处理，HotGo 返回稳定媒体资产字段即可。
- 如果未来某个图片处理动作变成长任务，才复用 issue 12 的 `/api/mojing/tasks/{task_id}/result`，并用 `content_id` 指向媒体资产或处理结果。
- 不新增通用 `/external/*` 代理入口。

候选 HotGo API：

- `POST /api/mojing/chat/image/upload`：保持聊天现有调用语义，内部可接入图片处理。
- `POST /api/mojing/skin-photos/process`：如果需要显式图片处理 API，输入稳定 `imageUrl` 和 `region`，输出处理后的稳定媒体资产。

## Acceptance criteria

- `pages/camera/index` 拍照后仍能把本地图片交给调用页。
- `pages/skincare-cabinet/recognize/index` 仍能从相机/相册进入 `pages/chat-detail`。
- `pages/chat-detail/index` 能通过 HotGo 上传/处理图片，拿到稳定 `imageUrl` 并发送图片消息。
- HotGo adapter 调用 SkinPhotoProcessor 的生产接口 `/api/process`，不依赖调试接口 `/api/crop`。
- HotGo 单测覆盖当前用户授权、会话归属、图片 URL 稳定化、无脸 `422`、非法 region、下载失败、上传失败、服务超时。
- 前端 smoke 覆盖拍照入口、护肤柜识别入口、聊天图片气泡、失败重试。
- 证据必须包含真实 HotGo HTTP 调用和前端路由截图/日志，不接受仅 mock。

## 当前实现记录 (2026-07-07)

- 已新增 SkinPhotoProcessor adapter，明确调用生产接口 `/api/process`，测试防止误用调试接口 `/api/crop`。
- 已新增初始 App API：`POST /api/mojing/skin-photos/process`，返回前端可用的 `imageUrl/region/size`。
- 已从集群查询到 SkinPhotoProcessor 公网 Service：`skinphotoprocessor-api`，LB `http://118.145.114.48`，Pod `skinphotoprocessor-774f49548b-bjcbb` 为 `1/1 Running`。
- 已将 HotGo `externalServices.skinPhotoProcessor.baseUrl` 切到 `http://118.145.114.48`。
- 已按真实服务文档修正 region 契约：默认 region 从无效的 `face` 改为真实枚举 `额头`；响应 `size: [w,h]` 映射为 `width/height`，并保留数字 `size` 兼容。
- 真实外部服务 smoke：`GET /api/regions` 返回 `额头/鼻子/左眼周/右眼周/左面颊/右面颊/下巴`。
- 真实 HotGo 启动 smoke：授权后 `POST /api/mojing/skin-photos/process` 使用坏图 URL 返回稳定 `SKIN_PHOTO_BAD_STATUS: status 400`，确认 HotGo 路由、认证、外部服务调用和错误映射均生效。
- 已验证：`go test ./internal/logic/mojing/externaldisplay -run TestSkinPhotoProcessUsesProductionProcessEndpoint -count=1`。
- 已验证：`go test ./internal/logic/mojing/externaldisplay ./api/api/mojing/skinphoto/... ./internal/controller/api/mojing/skinphoto ./internal/service -run 'SkinPhoto|TestSkinPhoto' -count=1`。
- 已验证：`npm ci`；`npm run build`。
- 2026-07-08 根据产品边界确认：SkinPhotoProcessor 当前没有独立前端页面，本 issue 不新增页面；验收重点是 Agent/HotGo 能调用生产裁剪接口并拿到可访问裁剪图。
- 2026-07-08 真实外部服务 smoke：先将公开人像上传到 TOS `https://mojing-photo-cat.tos-cn-guangzhou.volces.com/face-crops/issue16_source_obama_20260708.jpg`，再调用 `POST http://118.145.114.48/api/process`，请求 `region=额头`，返回 200，产物 `size=[1756,982]`，裁剪图 URL 可 200 读取，`content-type=image/jpeg`。
- 2026-07-08 真实 HotGo 启动 smoke：授权后 `POST /api/mojing/skin-photos/process` 使用同一 TOS 源图返回 `code=0`、`imageUrl=https://mojing-photo-cat.tos-cn-guangzhou.volces.com/face-crops/ac2bc46a804948b2baa244a961a1bd1c_额头.jpg`、`width=1756`、`height=982`；该返回图片 URL 可 200 读取，`content-type=image/jpeg`。

## Review notes

- `ChatApi.uploadImage` 仍是 HotGo 媒体资产入口，不在本 issue 里改成 SkinPhotoProcessor 页面流。后续如果产品要求“用户发图前必须先裁剪再发送聊天”，应单独开聊天图片上传竖切，并复用现有 HotGo 媒体/聊天入口。
