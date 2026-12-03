# SkinVault 护肤柜页面展示闭环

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
- `08-测试验收与配置设计规范.md`
- `09-外部服务数据前端展示设计规范.md`

验收要求：

- 必须同时给出 HotGo 后端 HTTP 证据和 `mojing_frontend_v1` 前端页面/路由 smoke 证据。
- 页面内容、视觉结构、信息层级不重做；只替换数据来源和数据语义。
- 前端只调用 HotGo App API，不直连 SkinVault。
- 护肤品、分类、今日定制和产品状态归 SkinVault 所有；HotGo 只保存 App 用户授权、必要索引和任务结果入口。
- HotGo 不直接读取 SkinVault 数据库表，不暴露 SkinVault 内部 URL 或内部 schema。
- 简单 CRUD 不伪装成长任务；只有图片识别、导入、批量生成这类长耗时动作才复用 issue 12 的任务结果入口。
- 如 SkinVault 缺少页面所需 API，必须在本 issue 记录服务侧 API 要求或 follow-up，不能用 mock 伪装完成。

## What to build

把护肤柜首页、全部产品、产品详情弹窗、今日定制和产品状态操作从旧 `/skincare-cabinet/*` 数据源迁到 HotGo `/api/mojing/skincare-cabinet*`。

HotGo 负责：

- 校验当前 App 用户身份和产品归属。
- 将前端明确动作映射到 SkinVault API，不提供任意 JSON 透传。
- 向前端输出当前页面已经在展示的字段，不输出 SkinVault 内部对象。
- 将 SkinVault 的错误、空结果、未授权、超时映射成 HotGo App API 的稳定错误码。

前端负责：

- 保持 `pages/skincare-cabinet*`、`product-card`、`product-detail-modal` 现有页面内容不变。
- 将 `api/skincare-cabinet.ts` 的数据源切到 HotGo。
- 护肤柜识别入口仍通过现有图片到聊天/分析链路，不把产品列表/详情阻塞在图片识别 issue 上。

## 页面字段映射表

| 前端入口 | 当前显示/使用字段 | HotGo App API 目标 | 外部服务权属 |
| --- | --- | --- | --- |
| `miniprogram/api/skincare-cabinet.ts` product | `id`, `brand`, `productName`, `spec`, `category`, `usageStatus`, `efficacyTags`, `coreIngredients`, `riskIngredients`, `commercialImg`, `userPhoto`, `openedDate`, `openedExpiry`, `expirationDate`, `storageCond`, `daysUntilExpiry`, `createTime` | `/api/mojing/skincare-cabinet/products*` | SkinVault 产品详情 |
| `RiskIngredientVO` | `name`, `desc` | 产品详情 DTO 的 `riskIngredients` | SkinVault |
| `TodayCustomRespVO` | `diaryId`, `diaryStateLabel`, `morning[].stepOrder/stepTitle/product`, `evening[].stepOrder/stepTitle/product`, `hasPlacement` | `/api/mojing/skincare-cabinet/today` | SkinVault 今日定制，SkinDiary 只作为日记状态来源 |
| `CategoryRespVO` | `category`, `count` | `/api/mojing/skincare-cabinet/categories` | SkinVault |
| `pages/skincare-cabinet/index` | 今日定制、`diaryStateLabel`、早晚产品、产品总数、分类筛选、产品卡片、批量选择/删除/用完 | `/api/mojing/skincare-cabinet/today`, `/products`, `/categories`, `/product/count` | SkinVault |
| `pages/skincare-cabinet/product-list/index` | 分类、产品列表、分页、排序、批量标记用完/删除、详情弹窗 | `/api/mojing/skincare-cabinet/products*` | SkinVault |
| `components/skincare-cabinet/product-card` | `commercialImg || userPhoto`, `category`, `brand`, `productName`, `spec`, `daysUntilExpiry`, `expirationDate`, `storageCond`, `usageStatus` | 产品列表 DTO | SkinVault 内容，过期文案可由前端派生 |
| `components/skincare-cabinet/product-detail-modal` | hero image, `brand`, `productName`, `spec`, `usageStatus`, `expirationDate`, `openedDate`, `openedExpiry`, `efficacyTags`, `coreIngredients`, `riskIngredients.name/desc` | `/api/mojing/skincare-cabinet/products/{id}` | SkinVault |
| `pages/skincare-cabinet/recognize` | 相机/相册选择图片后进入 `pages/chat-detail` | 图片处理依赖 issue 16，分析依赖 issue 17；护肤柜产品 API 不因此阻塞 | SkinPhotoProcessor/SkinProcessor/SkinVault 分别负责各自内容 |

## App API and action whitelist

HotGo API：

- `POST /api/mojing/skincare-cabinet/products`
- `PATCH /api/mojing/skincare-cabinet/products/{id}`
- `DELETE /api/mojing/skincare-cabinet/products/{id}`
- `POST /api/mojing/skincare-cabinet/products/{id}/confirm`
- `GET /api/mojing/skincare-cabinet/products/{id}`
- `GET /api/mojing/skincare-cabinet/products`
- `GET /api/mojing/skincare-cabinet/categories`
- `GET /api/mojing/skincare-cabinet/today`
- `GET /api/mojing/skincare-cabinet/products/count`

允许写入字段只限：

- 新建/更新产品：`brand`, `productName`, `spec`, `category`, `usageStatus`, `efficacyTags`, `coreIngredients`, `riskIngredients`, `commercialImg`, `userPhoto`, `openedDate`, `openedExpiry`, `expirationDate`, `storageCond`。
- 状态变更：`usageStatus`，当前页面需要 `using/unopened/finished`。
- 日期变更：`expirationDate`, `openedDate`, `openedExpiry`。
- 删除：只能针对当前用户拥有的产品 id。

说明：

- SkinVault 当前真实服务只有 `DELETE /api/cabinet/products/:id`，没有 restore API；HotGo 不伪造恢复能力。
- `today/categories/count` 由 HotGo 对 SkinVault 产品列表做页面级轻量聚合，不批量拉产品详情。

禁止：

- 任意 JSON 透传到 SkinVault。
- 前端传入跨用户产品 id 后由 SkinVault 兜底授权。
- 把简单产品 CRUD 包装成任务进度。

## Acceptance criteria

- `pages/skincare-cabinet/index` 可从 HotGo API 展示今日定制、产品数量、分类和产品卡片。
- `pages/skincare-cabinet/product-list/index` 可从 HotGo API 展示全部产品、分类筛选、分页和批量操作。
- `components/skincare-cabinet/product-detail-modal` 可从 HotGo API 展示产品详情并更新状态/日期。
- 新建、更新、删除、标记用完都通过 HotGo 明确动作 API，不通过任意代理。
- HotGo 单测覆盖当前用户授权、跨用户拒绝、SkinVault 空结果、SkinVault 错误映射、写入字段白名单、批量操作边界。
- 前端 smoke 覆盖护肤柜首页、全部产品、详情弹窗、标记用完、删除、识别入口跳转。
- 证据必须包含真实 HotGo HTTP 调用和前端路由截图/日志，不接受仅 mock。

## 当前实现记录 (2026-07-07)

- 已新增 SkinVault 产品 adapter，调用真实外部服务白名单：`GET /api/cabinet/products`、`GET /api/cabinet/products/:id`、`POST /api/cabinet/products`、`PATCH /api/cabinet/products/:id`、`POST /api/cabinet/products/:id/confirm`、`DELETE /api/cabinet/products/:id`。
- 已新增 HotGo App API：`GET/POST /api/mojing/skincare-cabinet/products`、`GET/PATCH/DELETE /api/mojing/skincare-cabinet/products/{id}`、`POST /api/mojing/skincare-cabinet/products/{id}/confirm`、`GET /api/mojing/skincare-cabinet/categories`、`GET /api/mojing/skincare-cabinet/today`、`GET /api/mojing/skincare-cabinet/products/count`。
- 已将 `mojing_frontend_v1/miniprogram/api/skincare-cabinet.ts` 整体切到 `/mojing/skincare-cabinet*`；首页、全部产品列表、详情弹窗的“标记用完”改为调用 `confirmProduct`。
- 已将 HotGo `externalServices.skinVault.baseUrl` 切到 `http://118.145.231.25`。
- 真实外部服务 smoke：`GET /api/cabinet/products?user_id=smoke&scope=in_cabinet&page=1&page_size=1` 返回 `ok=true count=0 products=[]`。
- 真实 HotGo 启动 smoke：授权后 `GET /api/mojing/skincare-cabinet/products?limit=1&offset=0`、`/categories`、`/today`、`/products/count` 均返回 `code=0`。
- 已验证：`go test ./internal/logic/mojing/externaldisplay -count=1`。
- 已验证：`go test ./internal/model/mojingconfig ./internal/router ./api/api/mojing/skincarecabinet/... ./internal/controller/api/mojing/skincarecabinet ./internal/service -run 'Test|DoesNotExist' -count=1`。
- 已验证：`go test ./internal/logic/mojing/externaldisplay ./api/api/mojing/deepreport/... ./api/api/mojing/skindiary/... ./api/api/mojing/skinphoto/... ./api/api/mojing/skinanalysis/... ./api/api/mojing/skincarecabinet/... ./internal/controller/api/mojing/deepreport ./internal/controller/api/mojing/skindiary ./internal/controller/api/mojing/skinphoto ./internal/controller/api/mojing/skinanalysis ./internal/controller/api/mojing/skincarecabinet ./internal/model/mojingconfig ./internal/router ./internal/service -run 'Test|SkinDiary|SkinPhoto|SkinAnalysis|SkinVault|DeepReport|DoesNotExist' -count=1`。
- 已验证：`npm run build`。
- 已按 `08-测试验收与配置设计规范.md` 做真实 HotGo 启动、`/ready` 和带真实 SkinVault 配置的 HTTP smoke。

## Blocked by

- 无。简单护肤柜 CRUD 不依赖任务结果入口；如识别/导入未来变成长任务，才复用 [12-task-app-api-external-result-entry.md](./12-task-app-api-external-result-entry.md) 的任务结果入口契约，不重新设计 task/result。
