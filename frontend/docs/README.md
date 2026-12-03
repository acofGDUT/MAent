# 文档怎么用（设计 → UX 文档 → 小程序实现）

本目录说明：**从 Figma 到可维护的小程序 UI**，仓库里有哪些文档、**按什么顺序用**、**每一轮对话要贴什么给 AI**。

---

## 一分钟了解

如果目标是先理解当前产品功能、页面边界、数据来源和验收顺序，请先读：

- [`当前前端整体设计与验收时序图.md`](当前前端整体设计与验收时序图.md) — 当前源码对应的功能地图、关键时序图、完成度和分阶段验收顺序。

| 阶段 | 你做什么 | 用到的文档 |
|------|----------|------------|
| **写样式 / 构建** | 改 `miniprogram/`，跑 `npm run dev`，在微信开发者工具看 `dist/` | 必读 **`weapp-tailwind.md`** |
| **配网 / 设备绑定等业务逻辑**（非纯 UI 还原） | 对照旧版 uni-app、TCP/扫码/配网顺序；结论与索引见 **`miniprogram-logic/README.md`**；给 Opus 发 **`prompts/wifi-provisioning-bind-logic.md`** | **`miniprogram-logic/`** + **`prompts/wifi-provisioning-bind-logic.md`** + **`weapp-tailwind.md`** |
| **从设计稿产出 UX 文档** | 把 Prompt + Figma 信息发给 AI，把输出**按路径保存成多个文件** | **`prompts/figma-doc-generate.md`** → 生成物在 **`ux/<feature-slug>/`** |
| **按文档写页面（手动多轮）** | 你每次自己选模块、贴 `figma-implement-modules` | **`prompts/figma-implement-modules.md`** + **`weapp-tailwind.md`** + 两个 Skill |
| **按文档写页面（编排器一条起）** | **新开对话**，只发 **`prompts/figma-implement-orchestrator.md`**（填好 `feature-slug`）；编排器会**每次只派一个子 Agent**，先框架 → 停 → 再首模块 → 停 → 你确认后再做完剩余模块 | 编排器 Prompt + 子 Agent 遵循 **`figma-implement-modules`** + **`weapp-tailwind.md`** |

手写规范与 AI 生成物**分开**：`weapp-tailwind.md` 和本 README **不要**被生成内容覆盖；UX 分析只写在 **`docs/ux/<feature-slug>/`** 里。

---

## 仓库里「文档」分两类

### 1. 手写、长期有效（维护时随时查）

| 文件 | 什么时候读 |
|------|------------|
| **`weapp-tailwind.md`** | 任何改样式、加页面、排查「类名不生效」之前。说明：`miniprogram/` 源码、`dist/` 运行、`npm run dev` / `build`、与 Tailwind 相关的坑。 |
| **`README.md`（本文件）** | 新人入职、自己隔了几周忘了流程时，先看这里。 |
| **`miniprogram-logic/README.md`** | 小程序业务逻辑（配网/绑定等）文档索引；与 `docs/ux/` 分工：UX 管结构与还原，本目录管旧版对照与运行时逻辑。 |
| **`prompts/*.md`** | 按需选用：`figma-doc-generate` 出文档；`figma-implement-modules` 单轮实现；**`figma-implement-orchestrator`** 新开对话一条启动编排（见下文）；**`wifi-provisioning-bind-logic`** 配网/设备绑定逻辑（Opus 整段发送）。 |

### 2. AI 生成、按功能分子目录（可版本迭代）

路径：**`docs/ux/<feature-slug>/`**（例如 `docs/ux/onboarding/`）。

| 文件 | 是什么 | 谁读 |
|------|--------|------|
| **`README.md`** | **主文档**：信息架构、用户流程、**模块索引表**、全局风险与还原清单摘要 | 所有人；实现模块前至少扫一遍索引 |
| **`00-framework.md`** | **第一轮实现用**：路由壳、导航、占位、先跑通主流程的约定 | 做「框架」那一轮实现时给 AI |
| **`modules/M01-xxx.md` 等** | **按模块拆分的 UX**：子页面、文案、状态、细节；文首**链接回主文档** | **每一轮只把当前这一个 `modules/…` 为主**交给实现，减少丢上下文 |

同一大功能的一组文件放在**同一个** `<feature-slug>` 下；换大版本可新开目录如 `onboarding-v2/`。

---

## 推荐流程（从 0 到能还原 UI）

### 第一步：生成 UX 文档（不写业务代码）

1. 打开 **`prompts/figma-doc-generate.md`**，在「输入」里填好：Figma 链接（或说明 Desktop 已选节点）、产品背景、是否有 Figma Make 等。
2. 在 Cursor / Claude Code 里**整段执行**该 Prompt。
3. AI 会按 **多文件** 输出：主文档、`00-framework`、各 `modules/…`。请按输出里的 **「保存为：docs/ux/…」** 分段保存，**不要**合并成一个大文件。
4. 落盘后目录应类似：

```text
docs/ux/<feature-slug>/
  README.md
  00-framework.md
  modules/
    M01-….md
    M02-….md
```

### 第二步 A：编排器自动跑（推荐，少手动切模块）

适用于：**已有** `docs/ux/<feature-slug>/` 全套 UX 文档，希望**一条 Prompt** 按节奏实现，而不自己一轮轮贴模块。

1. **新开一个 Cursor Agent 对话**（建议模型：**Opus 4.6** 或你当前主用的强模型）。  
2. 打开 **`prompts/figma-implement-orchestrator.md`**，填好文首 **`feature-slug`**（如 `novice-phase`），**整份发给 AI**。  
3. 编排器会：先收集 `README.md` / `00-framework.md` / `modules/` 等共用信息 → **每次只启动 1 个子 Agent**（`model: inherit`，与父对话同模型）→ 子 Agent 的指令 = **`figma-implement-modules` 全文要求** + 本轮目标（框架 **或** 某一 `modules/*.md`）。  
4. **停顿点**（编排器必须遵守）：  
   - 做完**框架** → **停下**，并提醒你跑 **`npm run dev`** 再看开发者工具；你回复「继续」后再派下一个子 Agent。  
   - 做完**第一个业务模块** → **再停下**，同样提醒 **`npm run dev`**；你确认无大问题后，编排器再**按顺序逐个**做完**剩余模块**（仍**不并行**多个子 Agent）。  
5. 每一轮改完样式后，编排器都应提醒：**未跑 `npm run dev` 则 Tailwind 可能不生效**（与 `weapp-tailwind.md` 一致）。

### 第二步 B：手动多轮实现（不经过编排器）

1. 打开 **`prompts/figma-implement-modules.md`**，连同以下内容发给 AI：  
   - **`docs/ux/<feature-slug>/00-framework.md`**（可 `@` 文件）  
   - **`docs/ux/<feature-slug>/README.md`**（至少 `@README`）  
2. 确认 AI 已加载 **figma-implement-design**、**weapp-tailwindcss**（`.claude/skills/`）并遵守 **`weapp-tailwind.md`**。  
3. 框架完成后，再**每次只选一个** `modules/*.md` 重复附上同一套 Prompt，直到全部完成。

### 第三步：本地看效果

1. 终端：**`npm run dev`**（或 `npm run build`）；**改 Tailwind 类名后务必等 dev 构建完成**再刷新模拟器。  
2. 微信开发者工具打开**本仓库根目录**（`miniprogramRoot` 指向 `dist/`）。  
3. 对照 Figma 与 `modules/` 里的逐页说明做验收。

---

## 给 AI 时的极简检查清单

- [ ] 改样式前读过 **`weapp-tailwind.md`**  
- [ ] 做配网/绑定等业务逻辑时读过 **`miniprogram-logic/README.md`**，并按需使用 **`prompts/wifi-provisioning-bind-logic.md`**  
- [ ] 生成 UX 用 **`figma-doc-generate`**，且保存为 **`ux/<feature-slug>/` 多文件**  
- [ ] **自动编排**：新开对话只发 **`figma-implement-orchestrator`**（填 `feature-slug`）；或 **手动**：**`figma-implement-modules`** + 框架 / 各 `modules/某文件`**  
- [ ] 改界面后执行 **`npm run dev`** 再在开发者工具里看  
- [ ] 需要对照设计时提供 **Figma 链接或 node-id**（或依赖主文档 `README` 内链接）；实现类任务加载 **figma-implement-design** + **weapp-tailwindcss**

---

## 「尽量不用人交互」时能自动化什么

- **可以**：在仓库里跑 `npm install`、`npm run dev` / `build`，按文档改 `miniprogram/`。  
- **通常还要人做一次**：微信开发者工具登录、项目信任、真机预览扫码。  
- **想少点「点预览」**：可在本机配置[开发者工具命令行](https://developers.weixin.qq.com/miniprogram/dev/devtools/cli)或 [miniprogram-automator](https://developers.weixin.qq.com/miniprogram/dev/devtools/auto/quick-start.html)，再用脚本触发（细节见下文摘要）。

### 自动化摘要

- **CLI**：配置服务端口后，可用官方 `cli` 做预览等（路径因系统而异，可用环境变量 `WECHAT_DEVTOOLS_CLI`）。  
- **miniprogram-automator**：连本机已开的开发者工具做自动化。  
- **Cursor** 不能内嵌操控开发者工具，但可**在终端**跑上述命令。

更稳妥的验收分层：**构建成功** → 静态检查（若以后加）→ 真机/预览（常需人工）。

---

## 快速对照（只记三条）

1. **先文档**：`prompts/figma-doc-generate.md` → 存 **`docs/ux/<feature-slug>/`**（多文件）  
2. **再实现**：**新开对话**发 **`figma-implement-orchestrator.md`**（推荐）**或** 手动用 **`figma-implement-modules.md`** 多轮；子 Agent 与主对话**同模型**；先框架 → 停 → 首模块 → 停 → 确认后再做完剩余模块  
3. **看效果**：**`npm run dev`**（Tailwind 必跑）+ 开发者工具打开仓库根目录看 **`dist/`**
