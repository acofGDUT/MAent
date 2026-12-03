# 魔镜小程序真实验收流程 PRD

Status: ready-for-agent

Affected repositories:

- `hotgo`
- `mojing_frontend_v1`
- `mojing_agent`
- `DeepResearch`
- `SkinDiary`
- `SkinVault`
- `调研/vke-from-zero-example`

## Problem Statement

魔镜 HotGo 后端和外部服务已经进入集成验收阶段，但当前验收方式仍依赖临时口头流程、零散脚本和人工记忆。用户真正要验证的不是单个 issue 是否写完，而是小程序连接本地 HotGo 后，能否在真实集群外部服务和 agent 参与下完成可重复的用户流程。

当前风险是：

- 启动拓扑不固定，容易混淆“集群 HotGo”和“本地 HotGo”。
- 前端配置、后端启动、外部服务状态、agent 状态和小程序操作之间缺少统一验收顺序。
- 注册登录和普通对话是必须真实走链路的功能，但展示页只需要可控 mock 数据截图即可。
- 肌肤日记、深度报告、护肤柜三个页面的展示数据如果手工塞库，后续回归不可复现。
- 出问题时，需要同时看前端、本地 HotGo、agent 和外部服务日志，但现在缺少固定日志观察点。
- 验收通过/失败缺少统一判定标准，容易把“接口 smoke 通过”和“小程序真实验收通过”混为一谈。

用户希望把这个验收流程沉淀成 PRD 和可跟踪 issue，后续按 issue 更新、修正、回归。

## Solution

建立一套“魔镜小程序真实验收流程”：

- 外部服务和 agent 运行在 VKE 集群。
- 集群 HotGo MQ consumer 在本轮验收中关闭。
- HotGo App API 在本机以原生方式启动，并连接真实 PostgreSQL、Redis、agent 和外部服务。
- 小程序前端通过 weapp dev/watch 本地启动，配置连接本地 HotGo。
- 注册/登录使用固定测试手机号和固定 mock 验证码。
- 普通对话页走真实 HotGo Chat SSE，再由 HotGo 调 agent 统一入口。
- 肌肤日记、深度报告、护肤柜展示页使用真实测试库中的可控 mock 数据，不在前端写假数据，不临时 mock HTTP。
- 页面展示验收以小程序端截图为准，同时保留必要接口和日志证据。
- 每轮问题修复后，通过同一启动脚本、seed 脚本和 smoke 脚本回归。

这套流程不是新产品功能，而是跨仓集成验收产品化：让“启动、造数、操作、截图、看日志、修复、回归、判定通过”成为固定闭环。

## User Stories

1. As an acceptance tester, I want one documented topology for the mini-program acceptance run, so that I do not confuse local HotGo with cluster services.
2. As an acceptance tester, I want one startup command for the VKE external-service stack plus local HotGo and frontend, so that every acceptance run starts from the same runtime shape.
3. As an acceptance tester, I want the cluster HotGo MQ consumer explicitly disabled in this topology, so that local HotGo owns the backend path being tested.
4. As an acceptance tester, I want local HotGo to expose a ready check with PostgreSQL and Redis status, so that I know the backend is genuinely connected to runtime dependencies.
5. As an acceptance tester, I want the mini-program build output to point to the local HotGo API, so that page operations hit the backend under test.
6. As an acceptance tester, I want a fixed test phone number and mock verification code, so that registration and login can be repeated before SMS provider integration exists.
7. As a mini-program user, I want to log in with the fixed phone code, so that I can enter the app as a real authenticated user.
8. As a mini-program user, I want login state to persist through page navigation, so that subsequent page tests use the same authenticated session.
9. As a mini-program user, I want to enter the normal chat page and send a text message, so that the basic assistant conversation path can be verified.
10. As a mini-program user, I want the assistant reply to stream into the chat page through SSE, so that the visible conversation behavior matches the product experience.
11. As a mini-program user, I want the chat history to remain after leaving and re-entering the page, so that message persistence is verified.
12. As an acceptance tester, I want HotGo logs to show the chat request and agent ingress call, so that the visible chat behavior has backend evidence.
13. As an acceptance tester, I want agent logs to show the `/agent/ingress` request and stream response, so that the agent side of the chat chain is proven.
14. As a mini-program user, I want the skin diary page to show seeded history and detail data, so that page rendering can be screenshot-verified.
15. As a mini-program user, I want the deep report page to show seeded report list and detail data, so that page rendering can be screenshot-verified.
16. As a mini-program user, I want the skincare cabinet page to show seeded products, categories, today routine, and product detail data, so that page rendering can be screenshot-verified.
17. As an acceptance tester, I want seeded display data to live in the real test database or real service-owned storage, so that screenshots prove the real HotGo-to-service path rather than frontend fake data.
18. As an acceptance tester, I want seed data scoped to one fixed test user and one fixed mock prefix, so that repeated runs are safe and cleanup is bounded.
19. As an acceptance tester, I want the seed script to be idempotent, so that re-running it does not create duplicate or drifting records.
20. As an acceptance tester, I want the seed script to verify that HotGo can read the seeded data through its App APIs, so that data setup is proven before manual screenshots begin.
21. As an acceptance tester, I want a lightweight smoke script for login and chat, so that the highest-risk real chain can be checked before opening the mini-program.
22. As an acceptance tester, I want a fixed checklist for manual mini-program screenshots, so that page evidence is collected consistently.
23. As an acceptance tester, I want a fixed log observation checklist, so that every bug report can include the right frontend, HotGo, agent, and external-service evidence.
24. As an acceptance tester, I want failed checks to produce concrete reproduction steps and log pointers, so that fixes can be made without rediscovering context.
25. As an implementation agent, I want this PRD split into small ready-for-agent issues, so that startup, seed, smoke, and documentation work can progress independently.
26. As a maintainer, I want out-of-scope items documented, so that image chat, voice chat, SkinProcessor page display, and production SMS are not accidentally pulled into this acceptance pass.

## Implementation Decisions

- The acceptance topology is cross-repository and cross-runtime. It belongs to a workspace-level PRD rather than a single service repository.
- VKE owns the external-service runtime for this acceptance loop: agent, Centrifuge, DeepResearch, SkinDiary, SkinPhotoProcessor, SkinProcessor, and SkinVault.
- Local HotGo owns the App backend path under test. Cluster HotGo MQ consumer must be scaled to zero in this topology unless a later PRD changes the runtime split.
- HotGo must start in its native HTTP mode and load Mojing runtime configuration from its config file. Temporary `MOJING_*` environment-variable overrides are not an accepted runtime contract.
- The mini-program frontend must connect to the local HotGo base URL and the HotGo App API prefix used by the running backend.
- The fixed acceptance test account is a phone-based user. The verification code is a mock code until the SMS provider is integrated.
- Registration/login is a real HotGo auth test. The mock is only the verification-code source, not the login response, token creation, or session state.
- Normal chat is a real end-to-end test: mini-program calls HotGo Chat SSE, HotGo persists messages, HotGo forwards to the agent unified ingress endpoint, agent streams response, HotGo returns SSE to the mini-program, and history can be reloaded.
- Normal chat scope is text-only for this PRD. Image upload, voice upload, camera capture, hardware tool calls, report generation triggers, and photo-analysis tool calls are excluded.
- SkinDiary, DeepResearch, and SkinVault display pages are screenshot acceptance items. Their content is prepared through controlled test data, not generated live during this pass.
- SkinProcessor and SkinPhotoProcessor are not standalone mini-program display pages in this PRD. They can appear only as backend capability or dependency evidence when another accepted page needs them.
- Seed data must be written to real test storage used by the running services. Frontend-only fake data and temporary fake HTTP servers are not acceptable.
- Seed data is not considered complete merely because an API returns a record. Every field that the accepted page actually renders must have an explicit HotGo DTO field, an external-service source field, a seeded value, and a validation assertion.
- Image-bearing page areas must use reachable image URLs and validate both a successful HTTP status and an `image/*` Content-Type before screenshot acceptance.
- Seed data must be scoped to the fixed test account and a fixed acceptance prefix. Cleanup must be bounded to that scope.
- Seed scripts must be idempotent and safe to re-run. They should update or replace the acceptance records for the fixed user instead of endlessly appending new ones.
- Deep report display seed must populate DeepResearch `service_tasks`、`service_contents` and `deep_report_render_views`; HotGo list/detail/read must consume the DeepResearch render-view interface instead of `backend.backend_tasks`.
- Skin diary display seed must satisfy the SkinDiary service contents list and detail lookup used by HotGo.
- Skincare cabinet display seed must satisfy SkinVault product list, category, today routine, and product detail lookup used by HotGo.
- A startup wrapper should coordinate the cluster external-service stack, local HotGo, local mini-program dev/watch, and basic readiness checks.
- A smoke runner should verify ready, mock-code login, profile/session state, chat SSE completion, and chat history persistence before manual screenshots begin.
- Log observation must include local HotGo logs, mini-program dev logs, agent pod logs, and relevant external-service pod logs for display page failures.
- The test plan should produce durable evidence: commands run, API responses, screenshots, selected log snippets, and known gaps.
- Passing acceptance requires both user-visible behavior and supporting runtime evidence for the real-chain checks. Screenshot-only acceptance applies only to the three seeded display pages.

## Testing Decisions

- Good tests in this PRD verify externally visible behavior: successful login, valid token session, SSE streamed response, persisted chat history, page-visible seeded content, and logs proving the expected runtime path.
- Tests should not assert internal helper names, exact generated IDs, or private implementation details that do not affect acceptance behavior.
- Startup testing verifies that the required cluster deployments are ready, cluster HotGo MQ is disabled for this topology, local HotGo `/ready` is healthy, and mini-program dist output is generated.
- Auth testing verifies fixed-phone login with mock verification code and confirms that subsequent authenticated API calls succeed.
- Chat testing verifies session creation or reuse, text message send over SSE, assistant response completion, and history reload after the stream ends.
- Display-page testing verifies that seeded SkinDiary, DeepResearch, and SkinVault data can be read through HotGo APIs before the tester opens the mini-program for screenshots.
- Display-page testing must cover the full visible contract, not only record counts: 04 includes multiple history records, chips, images, and morning/evening steps; 05 includes history-card summary fields and all overview/decode/secret/track fields; 06 includes images, specifications, efficacy, ingredients, risk, dates, storage, categories, statuses, and today placement.
- A page-triggered secondary request such as deep-report mark-read is part of page acceptance even when its failure does not stop the main content from rendering.
- Manual mini-program verification records screenshots for skin diary, deep report, skincare cabinet, login success, and chat success.
- Regression testing repeats startup, seed, smoke, and the failed page’s manual step after every fix.
- Logs are part of acceptance evidence. For chat, the evidence must include mini-program behavior, HotGo request/agent-forward logs, and agent ingress/stream logs. For display pages, evidence must include the page screenshot and at least one successful HotGo API or service log check when debugging a failure.
- Existing HotGo testing norms still apply: real config, real `/ready`, real dependencies, and no mock service replacing production-shaped dependencies.
- Existing external-service display norms still apply: mini-program calls HotGo, HotGo calls external services, and external-service raw JSON is not exposed directly as the page contract.

## Out of Scope

- Production SMS provider integration.
- Image chat, voice chat, camera capture, and chat media upload acceptance.
- Hardware-device control, MQTT commands, RTC, OTA, license, and hardware dialogue acceptance.
- Live generation of skin diary, deep report, skincare cabinet recognition, or skin analysis during this pass.
- Treating SkinProcessor or SkinPhotoProcessor as standalone mini-program pages.
- Full visual redesign or page content changes for skin diary, deep report, or skincare cabinet.
- Frontend-only fake data, temporary fake HTTP services, or bypassing HotGo to call external services directly.
- Full load testing, concurrency testing, and production traffic capacity testing.
- Replacing the broader HotGo backend refactor PRD or changing its domain boundaries.

## Further Notes

The agreed acceptance boundary is:

- Real chain: registration/login and normal text chat.
- Seeded screenshot chain: skin diary, deep report, and skincare cabinet display pages.
- Fixed test phone and mock code are part of the acceptance setup until SMS is integrated.
- Data seed is allowed, but it must live in real test storage and be scoped, idempotent, and cleanable.
- The mini-program UI content for display pages should not change because of this PRD.
- Issues under this PRD should stay thin and demoable: each completed issue must improve the repeatability or evidentiary quality of the acceptance loop.
