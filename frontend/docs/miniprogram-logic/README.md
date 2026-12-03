# 小程序业务逻辑文档（配网 / 设备绑定等）

本目录存放**与 UI 还原无关、偏运行时逻辑**的说明与结论：旧版实现对照、协议与流程、待产品确认项等。  
**手写、长期有效**；与 `docs/ux/<feature-slug>/`（按 Figma 拆的 UX 模块）分工如下：

| 目录 | 侧重 |
|------|------|
| **`docs/ux/…`** | 页面结构、文案、状态、Figma node-id、视觉还原 |
| **`docs/miniprogram-logic/`**（本目录） | 旧版 uni-app 逻辑如何迁移、TCP/扫码/配网顺序、接口与待确认问题 |

## 入口 Prompt

- **Wi-Fi 配网 / 设备绑定逻辑实现**（给 Opus 4.6 等强模型整段发送）：[`../prompts/wifi-provisioning-bind-logic.md`](../prompts/wifi-provisioning-bind-logic.md)

实现前请同时遵守：

- [`../weapp-tailwind.md`](../weapp-tailwind.md) — 源码 `miniprogram/`，运行 `dist/`，`npm run dev`
- [`../README.md`](../README.md) — 仓库文档总索引

## 本目录已有文件

| 文件 | 说明 |
|------|------|
| [**`old-uniapp-bind-flow.md`**](old-uniapp-bind-flow.md) | 旧版 `mojing-uniapp` 设备绑定/配网/扫码/TCP 流程摘要，供迁移参考 |

可追加：`tcp-protocol-notes.md`（与硬件约定）等。**不要**把大段 UX 重复抄到这里，应链回 `docs/ux/novice-phase/modules/M02-device-binding.md`。
