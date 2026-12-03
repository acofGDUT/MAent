# 微信小程序 + Tailwind CSS（weapp-tailwindcss）说明

本文说明本仓库中原生小程序接入 Tailwind 的方式、**为何以 `dist` 为运行目录**，以及**版本与迁移**时的注意点。接入思路与[微信开放社区：原生小程序开发如何使用 tailwindcss](https://developers.weixin.qq.com/community/develop/article/doc/00004c4ec503486b6581bd79c68c13)一致，更细的官方文档见 [weapp-tailwindcss 文档](https://tw.icebreaker.top/docs/quick-start/native/install)。

---

## 1. 为什么需要 weapp-tailwindcss？

微信小程序不是浏览器环境：WXSS 能力、选择器、类名规则与 Web 不同，**不能**直接把 Web 版 Tailwind 生成的 CSS 与类名原样塞进小程序。

**weapp-tailwindcss** 会在构建阶段把 Tailwind 的类名与生成结果**转成**小程序可接受的形式（可理解为「转义器 + 构建链」）。因此：**你在源码里写的 Tailwind 类名，必须经过构建，才会在真机/模拟器里生效。**

---

## 2. 源码与 `dist`：真正运行的是谁？

本仓库使用 **@weapp-tailwindcss/cli**（基于 gulp）把项目从**仓库根目录**编译到 **`dist/`**。

| 位置 | 作用 |
|------|------|
| 根目录下的 `pages/`、`app.wxss` 等 | **源码**；改样式、改 wxml 在这里改 |
| **`dist/`** | **构建产物**；微信开发者工具实际加载的小程序代码在这里 |

`project.config.json` 中已配置：

- `miniprogramRoot` / `srcMiniprogramRoot` → **`dist/`**

含义：**请在微信开发者工具里打开「本仓库根目录」**，工具会根据上述配置，把小程序根目录指向 `dist`，而不是让你单独把 `dist` 当另一个项目打开（除非你自行调整配置并复制 `project.config.json`，一般不推荐）。

---

## 3. 日常开发流程（必做）

1. **安装依赖**（首次或克隆后）  
   `npm install`  
   `postinstall` 会执行 `weapp-tw patch`，用于 Tailwind 相关补丁，请勿随意删除。

2. **开发时**（监听文件、增量写入 `dist`）  
   `npm run dev`  
   修改 `wxml` / `wxss` / `app.wxss` / `tailwind.config.js` 等后，**等构建完成**再在开发者工具里看效果。

3. **发版或确认全量产物**  
   `npm run build`

4. **若样式「没生效」**，优先检查：  
   - 是否**没有跑** `dev` / `build`，`dist` 仍是旧的或空的；  
   - `tailwind.config.js` 里 **`content`** 是否包含你写类名的页面路径；  
   - 开发者工具打开的是否为**配置了 `miniprogramRoot: dist/` 的项目根目录**。

**说明**：一般**不需要**为了刷新样式而反复「关闭再打开」整个项目；更常见问题是**未构建或构建未完成**。若修改了 `project.config.json`、换了磁盘路径或工具缓存异常，再尝试重新导入项目。

---

## 4. 脚本说明（为何不是直接的 `weapp-tw dev`）

npm 包 **`weapp-tailwindcss@3.7`** 自带的 `weapp-tw` 命令主要提供 **`patch`**、**`init`** 等，**不包含**与 gulp 一致的 **`dev` / `build`**。

本仓库通过 **`scripts/weapp-cli.cjs`** 调用 **`@weapp-tailwindcss/cli`** 的 `createCli()`，从而使用官方的 **`dev`** / **`build`**。因此 `package.json` 里是：

- `"dev": "node scripts/weapp-cli.cjs dev"`
- `"build": "node scripts/weapp-cli.cjs build"`

---

## 5. 版本与「能否只改一个版本号就换项目用」

**结论：不能指望只改一个 `tailwindcss` 版本号，就把同一套配置无缝用到任意项目。**

| 方面 | 说明 |
|------|------|
| **Tailwind 大版本** | v2 / v3 / v4 的配置方式、CSS 入口、PostCSS 组合差异很大，换大版本通常要改配置与构建脚本，不是改一行依赖就结束。 |
| **weapp-tailwindcss** | 需与所选 **Tailwind 大版本** 及 **构建方式**（本仓库为 gulp CLI）匹配；随意升级可能触发 peer 依赖或行为变化。 |
| **本仓库锁定关系（示例）** | `tailwindcss@3.x` + `weapp-tailwindcss@3.7.0` + `@weapp-tailwindcss/cli@3.x` + `postcss@8`；具体以当前 `package.json` 为准。 |

**迁移时相对好复用的**：在 wxml 里写的 **工具类名**、`tailwind.config.js` 里的 **`theme.extend`**、**`content` 路径思路**（需按目标项目目录改路径）。

**迁移时必须对齐检查的**：目标项目的 **PostCSS / 入口 wxss（`@tailwind`）/ weapp 构建链** 是否与本仓库一致；跨 Tailwind 大版本或跨框架（如 Taro、uni-app）时，要对照各自文档单独配置。

---

## 6. 相关文件速查

| 文件 | 作用 |
|------|------|
| `tailwind.config.js` | Tailwind 的 `content`、`corePlugins`（如关闭 `preflight`）等 |
| `postcss.config.js` | 注册 `tailwindcss`、`autoprefixer` |
| `app.wxss` | `@tailwind base/components/utilities` 入口 |
| `weapp-tw.config.js` | gulp CLI 输出目录、排除文件等（如排除 `package-lock.json` 打进 `dist`） |
| `project.config.json` | `miniprogramRoot` 指向 `dist/`、npm 构建目录等 |

---

## 7. 参考链接

- [微信开放社区：原生小程序开发如何使用 tailwindcss](https://developers.weixin.qq.com/community/develop/article/doc/00004c4ec503486b6581bd79c68c13)  
- [weapp-tailwindcss 原生小程序安装与配置](https://tw.icebreaker.top/docs/quick-start/native/install)  
- [Tailwind CSS 官方文档](https://tailwindcss.com/docs)

---

*文档随仓库配置编写；若升级依赖，请同步更新本文与 `package.json` 说明。*
