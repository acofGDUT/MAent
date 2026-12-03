# 整体框架 — 路由壳 / Tab 导航 / 占位策略

> **主文档**：[README.md](README.md)  
> **目标**：先搭建框架、把主流程走通（壳 + 路由 + 占位 + 约束），不写死业务代码。

---

## 1. 页面路由表

按小程序 `app.json` 约定，以下为全部页面路径规划。

### 1.1 Tab 页面（`tabBar.list`）

| Tab 顺序 | 标签文字 | 页面路径 | 图标说明 |
|---------|---------|---------|---------|
| 1 | 对话 | `pages/chat/index` | 对话气泡图标 |
| 2 | 秘典 | `pages/wiki/index` | 书本图标 |
| 3 | 精灵服务 | `pages/profile/index` | 人像图标 |

### 1.2 非 Tab 页面（`pages` 或 `subpackages`）

| 模块 | 页面路径 | 说明 |
|------|---------|------|
| M01 | `pages/splash/index` | 开屏/品牌页（首次进入） |
| M01 | `pages/activate/index` | 激活方式选择 + 手机号激活表单 |
| M01 | `pages/legal/index` | 用户协议 / 隐私政策（通过参数区分 `type=agreement` / `type=privacy`） |
| M02 | `pages/bind-mirror/index` | 绑定魔镜（WiFi 热点引导） |
| M02 | `pages/wifi-setup/index` | WiFi 配网（选网络 + 输密码） |
| M02 | `pages/bind-result/index` | 绑定结果（连接中 → 连接完成/唤醒魔镜） |
| M04 | `pages/chat-detail/index` | 对话详情页（通过参数区分对话类型：`type=genie` / `type=report` / `type=device`） |
| M04 | `pages/camera/index` | 拍照页（人脸识别圈） |
| M04 | `pages/report-history/index` | 历史报告列表 |
| M05 | `pages/profile-edit/index` | 个人档案编辑 |
| M05 | `pages/nickname-edit/index` | 修改昵称 |
| M05 | `pages/device-manage/index` | 设备管理列表 |
| M05 | `pages/device-detail/index` | 设备详情（亮度 / 色温 / 音量 / WiFi） |
| M05 | `pages/settings/index` | 设置（注销 / 协议 / 政策） |
| M05 | `pages/scan/index` | 扫一扫 |

---

## 2. Tab Bar 约定

### 来自设计稿（推断）

- **Tab Bar 位置**：底部固定
- **Tab 数量**：3 个
- **选中态**：文字 + 图标高亮（粉/金色系）；未选中态为灰色
- **背景**：白色或极浅粉色，顶部无边线或极细分割线
- Tab 2「秘典」在当前设计稿中内容**未出现**，实现时先用占位页

### Tab 图标要点

| Tab | 图标描述 | 设计稿参考 |
|-----|---------|-----------|
| 对话 | 对话气泡（左下方有弧线装饰） | `331:2173` 底部 |
| 秘典 | 打开的书本 | `331:2173` 底部 |
| 精灵服务 | 简笔人像轮廓 | `368:4450` 底部 |

---

## 3. 导航模式与返回栈

### 3.1 新手引导流程（线性，无 Tab）

```
splash → activate → bind-mirror → wifi-setup → bind-result → chat/index（Tab 首页）
```

- 新手流程各页面之间使用 `wx.redirectTo`（不保留返回栈），避免用户回退到已完成的引导步骤。
- 最后一步「唤醒魔镜世界」使用 `wx.switchTab` 跳转到 Tab 首页。
- **例外**：从激活页点击「用户协议」/「隐私政策」使用 `wx.navigateTo`，查看后可返回。

### 3.2 主应用流程（Tab + 子页面）

- Tab 之间：`wx.switchTab`
- Tab → 子页面：`wx.navigateTo`（保留返回栈）
- 子页面间：`wx.navigateTo`（如 对话详情 → 历史报告）
- 返回：原生左上角返回或 `wx.navigateBack`

### 3.3 全局导航栏约束

- **新手引导页**（splash / activate / bind-*）：使用自定义导航栏（`"navigationStyle": "custom"`），因为背景为深色星空图
- **主应用页**：大部分使用自定义导航栏以实现设计稿中的自定义标题栏样式
- 拍照页 / 扫一扫页：使用自定义导航栏（深色背景）

---

## 4. 占位页策略

第 0 轮实现中，所有页面先用占位内容：

| 页面类型 | 占位方式 |
|---------|---------|
| Tab 页面 | 显示页面名称 + Tab Bar 可切换 |
| 新手流程页面 | 显示页面名称 + 「下一步」按钮（走通跳转） |
| 子页面 | 显示页面名称 + 返回按钮 |

**占位页应包含**：
- 页面标题（居中显示）
- 一句功能说明
- 可点击的跳转按钮（串联流程）
- 正确的导航栏配置（custom 或默认）

---

## 5. 全局样式变量

### 色彩

```css
/* 主色 */
--color-primary: #EA8094;        /* 粉色 — 按钮、强调 */
--color-primary-light: #FFF0F3;  /* 浅粉 — 页面背景 */
--color-gold: #D4B06A;           /* 金色 — 装饰、边框 */
--color-gold-light: rgba(212, 176, 106, 0.45); /* 淡金 — 线条装饰 */

/* 深色背景（开屏/引导） */
--color-dark-bg: #040202;
--color-dark-sky: #0D1B2A;

/* 文字 */
--color-text-primary: #333333;
--color-text-secondary: #999999;
--color-text-on-dark: #FFFFFF;
--color-text-link: #D4A574;      /* 金色链接 */

/* 功能色 */
--color-success: #52C41A;
--color-error: #FF4D4F;
--color-warning: #FAAD14;
```

### 间距与圆角

- 页面水平内边距：约 `20-24px`（来自设计稿）
- 卡片圆角：`12-16px`
- 按钮圆角：`24px`（胶囊形）
- 输入框圆角：`8-12px`

### 字号

- 大标题：`30-34px`（开屏「魔镜」）
- 页面标题：`17-18px`（导航栏）
- 正文：`14-16px`
- 副文本/说明：`12-13px`

---

## 6. 登录态管理约定

- **首次使用**：进入 splash → 激活流程 → 获取 token → 持久化存储
- **已登录用户**：`App.onLaunch` 检查 token → 有效则直接进入 Tab 首页
- **Token 过期**：跳转激活页重新登录
- **退出登录**：清除 token → 跳转激活页（`wx.reLaunch`）

---

## 7. 与主文档的关系

- 全局 IA / 站点地图 / 用户流程 → 见 [README.md](README.md)
- 各模块详细页面说明 → 见 [README.md § 模块索引表](README.md#c-模块索引表)
- 本文档定义的路由、导航、样式约束，**在各模块实现时均须遵守**

---

*本文档不写业务代码，仅定义框架级约束。实现阶段一时按此搭建壳 + 路由 + 占位，跑通主流程后再按各模块文档填充内容。*
