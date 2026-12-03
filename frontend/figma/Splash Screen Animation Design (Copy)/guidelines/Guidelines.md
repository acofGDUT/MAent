**Add your own guidelines here**
3.4.1 品牌调性定位
核心定位：专业、温润、精致的美妆护肤智能硬件配套产品
目标用户：24-40岁注重护肤、追求生活品质的女性
设计关键词：简约不简单、专业可信、温润有温度、操作无压力
[Image]
3.4.2 色彩规范
3.4.2.1 主色
主色1（品牌色）：#F2C4B3（陶土粉，温润柔和，传递专业感与亲和力）
主色2（辅助色）：#E8F4F8（浅蓝灰，用于背景、卡片，提升清爽感）
3.4.2.2 功能色
成功色：#90C4A9（浅绿，用于操作成功提示、完成状态）
警告色：#F8D29D（浅黄，用于临期提醒、注意事项）
错误色：#F5A6A6（浅红，用于操作失败、错误提示）
中性色：#333333（深灰，用于正文）、#666666（中灰，用于辅助文字）、#EEEEEE（浅灰，用于分割线、背景）、#FFFFFF（白色，用于卡片、页面背景）
3.4.2.3  色彩使用规则
主色用于核心按钮、品牌标识、关键信息强调（如报告重点）
功能色仅用于对应场景，避免滥用导致视觉混乱
中性色用于文字、背景、分割线，确保可读性与层次感
页面色彩不超过3种主色调，避免高对比、刺眼搭配

3.4.3 字体规范

3.4.3.1  字体选择
中文主字体：思源黑体（Source Han Sans），适配不同设备，清晰易读
英文/数字字体：Roboto，风格简约，与中文主字体搭配协调

3.4.3.2 字体大小与层级
一级标题：20px，字重600（用于页面标题，如“护肤报告”“我的护肤柜”）
二级标题：18px，字重500（用于模块标题，如“皮肤状态分析”“使用建议”）
正文：16px，字重400（用于核心内容描述，如报告详情、产品说明）
辅助文字：14px，字重400（用于备注、提示语，如“点击拍照添加产品”）
小文字：12px，字重400（用于标签、时间戳，如“临期”“2024-05-20”）

3.4.3.3  字体使用规则
标题与正文间距保持8-12px，确保呼吸感
一行文字不超过14字，避免阅读疲劳
重要信息（如关键数据、操作提示）可适当加粗（字重500-600），不建议使用斜体

3.4.4 组件规范

3.4.4.1 按钮组件
主按钮：背景色#F2C4B3，文字色#FFFFFF，圆角8px，高度44px，字重500
次要按钮：背景色#FFFFFF，边框色#F2C4B3，文字色#F2C4B3，圆角8px，高度44px，字重500
文本按钮：无背景、无边框，文字色#F2C4B3，字重500，下划线可选（仅用于次要操作）
禁用状态：主按钮背景色#EEEEEE，文字色#999999；次要按钮边框色#EEEEEE，文字色#999999

3.4.4.2 卡片组件
普通卡片：背景色#FFFFFF，边框色#EEEEEE，圆角12px，内边距16px，阴影模糊2px（hover时阴影增强）
产品卡片：包含产品图片（圆角8px）、产品名称（16px）、余量提示（14px，临期用警告色）、功效标签（12px，背景色#E8F4F8，文字色#333333）
报告卡片：包含报告标题（18px）、核心结论（16px，重点内容用主色加粗）、详情入口（文本按钮）

3.4.4.3  图标组件
风格：线性图标，线条粗细2px，圆角2px，保持简约一致
尺寸：常用图标24×24px，小图标20×20px，大图标32×32px
颜色：默认#666666，激活状态#F2C4B3，禁用状态#999999
常用图标：拍照、搜索、分类、删除、编辑、返回、分享等，需统一设计语言

3.4.4.4 输入/选择组件
搜索框：背景色#F8F8F8，圆角8px，内边距12px，左侧图标（搜索），右侧清除按钮
下拉选择：背景色#FFFFFF，边框色#EEEEEE，圆角8px，高度44px，选中后文字色#333333，下拉菜单背景色#FFFFFF，边框色#EEEEEE
复选框：未选中状态边框色#EEEEEE，选中状态背景色#F2C4B3，勾选图标#FFFFFF

3.4.5 交互规范

3.4.5.1 操作反馈
按钮点击：点击时缩放至95%，释放后恢复，搭配轻微震动反馈（小程序端）
加载状态：使用环形加载动画，颜色#F2C4B3，避免长时间无反馈
成功/失败提示：弹层+图标+文字，成功用浅绿图标，失败用浅红图标，提示框3秒后自动关闭（可手动关闭）

3.4.5.2 页面跳转
一级跳转：从首页到核心功能页（如护肤柜、报告详情），使用右滑进入动画
二级跳转：从功能页到详情页（如产品详情、报告子模块），使用上滑进入动画
返回操作：统一使用左上角返回按钮，跳转动画与进入时相反

3.4.5.3 异常处理
网络异常：显示“网络不佳，请检查连接”提示，搭配刷新按钮
操作失败：明确说明失败原因（如“拍照识别失败，请确保光线充足”），并提供解决方案
空状态：显示相关图标+“暂无数据”文字提示，提供引导操作（如“点击添加产品”）

3.4.5.4 隐私与安全
拍照权限：首次使用时弹出授权提示，说明权限用途（“仅用于皮肤检测/产品识别，不会泄露您的隐私”）
数据删除：提供一键删除入口，删除前弹出确认提示（“确认删除该数据？删除后不可恢复”）
隐私提示：在涉及数据采集的页面（如拍照页、个人中心），添加隐私说明链接
<!--

System Guidelines

Use this file to provide the AI with rules and guidelines you want it to follow.
This template outlines a few examples of things you can add. You can add your own sections and format it to suit your needs

TIP: More context isn't always better. It can confuse the LLM. Try and add the most important rules you need

# General guidelines

Any general rules you want the AI to follow.
For example:

* Only use absolute positioning when necessary. Opt for responsive and well structured layouts that use flexbox and grid by default
* Refactor code as you go to keep code clean
* Keep file sizes small and put helper functions and components in their own files.

--------------

# Design system guidelines
Rules for how the AI should make generations look like your company's design system

Additionally, if you select a design system to use in the prompt box, you can reference
your design system's components, tokens, variables and components.
For example:

* Use a base font-size of 14px
* Date formats should always be in the format “Jun 10”
* The bottom toolbar should only ever have a maximum of 4 items
* Never use the floating action button with the bottom toolbar
* Chips should always come in sets of 3 or more
* Don't use a dropdown if there are 2 or fewer options

You can also create sub sections and add more specific details
For example:


## Button
The Button component is a fundamental interactive element in our design system, designed to trigger actions or navigate
users through the application. It provides visual feedback and clear affordances to enhance user experience.

### Usage
Buttons should be used for important actions that users need to take, such as form submissions, confirming choices,
or initiating processes. They communicate interactivity and should have clear, action-oriented labels.

### Variants
* Primary Button
  * Purpose : Used for the main action in a section or page
  * Visual Style : Bold, filled with the primary brand color
  * Usage : One primary button per section to guide users toward the most important action
* Secondary Button
  * Purpose : Used for alternative or supporting actions
  * Visual Style : Outlined with the primary color, transparent background
  * Usage : Can appear alongside a primary button for less important actions
* Tertiary Button
  * Purpose : Used for the least important actions
  * Visual Style : Text-only with no border, using primary color
  * Usage : For actions that should be available but not emphasized
-->
