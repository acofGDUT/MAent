# 06 护肤柜 seeded 完整展示验收

Status: ready-for-human

Affected repositories:

- `hotgo`
- `mojing_frontend_v1`
- `SkinVault`
- `调研/vke-from-zero-example`

## Parent

[魔镜小程序真实验收流程 PRD](../PRD.md)

## 本 issue 对应的页面

| 页面 | 小程序路径 | HotGo App API |
| --- | --- | --- |
| 护肤柜首页/今日定制 | `pages/skincare-cabinet/index` | `GET /api/mojing/skincare-cabinet/today`, `/products/count` |
| 全部产品/分类 | `pages/skincare-cabinet/product-list/index` | `GET /products`, `GET /categories` |
| 产品详情弹窗 | 产品列表页内 | `GET /products/{id}` |

06 只验收已有产品的展示契约，不要求拍照识别新产品。

## 页面必须有的数据

| 展示区域 | HotGo 返回字段 | SkinVault 实际字段 | 本轮最小完整度 |
| --- | --- | --- | --- |
| 产品身份 | `id`, `brand`, `productName`, `category`, `usageStatus` | `id`, `brand`, `product_name`, `category`, `status` | 3 个产品，3 个分类，覆盖 `using/unopened/finished` |
| 图片 | `commercialImg`, `userPhoto` | `commercial_image`, `user_photo` | 每个产品至少 1 张可访问图片，首页/列表/详情不空白 |
| 规格与功效 | `spec`, `efficacyTags[]` | `specifications`, `core_efficacy[]` | 详情弹窗显示规格和至少 2 个功效标签 |
| 成分 | `coreIngredients[]`, `riskIngredients[].name/desc` | `core_ingredients[]`, `risk_ingredients[]` | 核心成分至少 2 个；至少 1 个产品有风险成分，至少 1 个无风险成分 |
| 日期与保存 | `openedDate`, `openedExpiry`, `expirationDate`, `storageCond`, `daysUntilExpiry` | `opened_date`, `opened_expiry`, `expiration_date`, `storage_conditions`, `days_until_expiry` | using/unopened 产品的可用日期和储存文案完整 |
| 今日定制 | `diaryStateLabel`, `morning[].stepOrder/stepTitle/product`, `evening[]...`, `hasPlacement` | SkinVault product + HotGo placement | `hasPlacement=true`，早晚各至少 2 步，步骤内嵌完整产品 |
| 分类统计 | `categories[].category/count` | product `category` 聚合 | 计数与列表一致，不得用前端静态分类 |

## 后端必须准备什么

1. 通过 HotGo App API 和固定验收 token 录入产品，保证 SkinVault 里的 `user_id` 来自真实认证链路，不手工伪造另一个用户。
2. seed payload 必须准备 brand/name/category/status、商品图/用户图、规格、功效、核心/风险成分、开封/到期日期、储存条件，不能只准备名称和分类。
3. HotGo SkinVault 转换层必须识别服务真实 snake_case：`specifications/core_efficacy/commercial_image/storage_conditions`，再输出小程序 camelCase DTO。
4. 重跑前只删除固定验收用户下 brand/name 命中 acceptance 标识的产品，不得删其他用户或非验收产品。

## Acceptance criteria

- [x] seed 数据通过真实 HotGo -> SkinVault 写入链路，不使用前端假数据或 fake HTTP。
- [x] 产品只属于 02 固定 authenticated user，重跑清理边界受限。
- [x] 3 个产品覆盖 3 个分类、3 个使用状态、有/无风险成分和完整图片/日期。
- [x] HotGo 产品列表、分类、今日定制、产品详情读回上表全部可见字段。
- [x] 早晚定制各至少 2 步，列表总数与分类计数一致。
- [x] 所有商品图返回 2xx + `image/*`。
- [ ] 严格 `weapp-dev` MCP 门禁：首页/列表/详情弹窗的 page data/元素/日志断言与 `mp_screenshot` 均返回成功。当前实际页面与 PNG 已完成，但 MCP `mp_screenshot` 依然会在 15 秒工具超时处失败。
- [x] 页面不出现空图片、空规格、空功效/成分、`undefined` 或错误的状态/到期文案。

## Evidence

- [2026-07-10 04-06 完整字段验收](../evidence/04-06-acceptance-20260710-114854.md)
- Screenshots: `../evidence/screenshots/20260710-110935/06-cabinet-home.png`, `06-cabinet-product-list.png`, `06-cabinet-product-detail-modal.png`
