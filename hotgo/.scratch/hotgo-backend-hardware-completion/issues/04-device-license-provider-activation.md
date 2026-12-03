# Device License provider 绑定/激活与凭证存储

Status: ready-for-human
Type: AFK
User stories covered: 7, 30, 35, 52, 58-59

## Parent

[HotGo 硬件生产闭环补完 PRD](../PRD.md)

## 规范要求

实施本 issue 前，必须完整阅读并遵守 `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/` 下的现行规范。不得只按本 issue 文本自行发挥；若 issue 与规范冲突，以规范为准，并在实现记录中说明冲突点。

本 issue 至少受以下规范约束：

- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/00-HotGo后端设计总纲.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/01-代码结构与分层设计规范.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/02-App接口与实时通信设计规范.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/03-领域边界与数据权属设计规范.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/05-设备与硬件链路设计规范.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/06-数据库与迁移设计规范.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/07-错误码Trace与可观测性设计规范.md`
- `/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/08-测试验收与配置设计规范.md`

特别要求：涉及配置、真实依赖、HTTP、MQTT、Baidu IoT、Volc、TOS、RTC、Admin 或 DB 证据时，必须按 `08-测试验收与配置设计规范.md` 留下 HotGo 原生启动、配置文件、`/ready`、接口/DB/日志证据，不能用 standalone helper 或临时环境变量替代正式验收。

## What to build

实现 Mojing 设备 License 的真实 provider 闭环。设备注册后，HotGo 能调用 Volc RTC License provider 完成产品绑定和 License 激活，解码 provider 返回的 License 凭证文件，存入受控对象存储或媒体资产，并把凭证引用、provider payload、状态、错误和 retry 信息写入 HotGo 设备领域。

这个切片解决“设备是否有火山 RTC/AIGC 对话能力授权”。它不负责启动火山对话房间；房间、StartVoiceChat、回调和 Agent 转发在火山 RTC 对话链路 issue 中实现。

## Acceptance criteria

- [x] License provider adapter 能执行产品绑定和 License 激活，并映射 provider 成功、失败、超时和错误 payload。
- [x] License 激活成功后，凭证文件被解码并保存到受控对象存储或媒体资产，设备 License 记录保存稳定引用。
- [x] provider 启用时，License 状态不能只靠本地状态更新推进；必须有真实 provider 调用或明确的配置禁用状态。
- [x] provider 失败时，设备 License 进入可查询、可重试的失败状态，并保留错误码、错误信息、trace id 和 provider payload。
- [x] License retry 通过领域用例执行，不能直接改表。
- [x] License 凭证下载或获取接口受设备鉴权保护，不能匿名读取。
- [x] 测试覆盖 bind、activate、credential 存储、provider 失败、provider 超时、retry、重复激活幂等、错误 payload 保存。
- [x] 真实 provider smoke 能证明使用迁移配置完成一次 bind/activate 或查询；无法跑真实 provider 时必须记录明确阻塞。
- [x] live DB 验收能看到 `device_licenses` 从 0 进入真实业务数据，并能区分测试数据与真实硬件数据。

## Implementation evidence

- 2026-07-08 新增 License provider 领域端口 `LicenseProvider`，领域逻辑只依赖最小 interface。
- `ActivateLicense` 在 provider 注册时走 `BindAndActivate`，不再只靠本地状态更新推进。
- provider 成功时写入 `backend.device_licenses`：`license_status=activated`、credential object/media 引用、provider payload、provider device hash、trace id；真实 adapter 已解码 Volc 返回的 License base64，并通过 TOS `PutObjectV2` 写入设备私有对象。
- provider 失败时写入/更新 `license_status=failed`、`last_error_code`、`last_error_message`、`provider_payload`、trace id，状态可通过 `LicenseStatus` 查询。
- `RetryLicense` 在 provider 注册时重新走领域 provider 调用，并增加 retry 计数。
- 旧的本地 bind/activate/fail/retry 路径仍保留，用于 provider 未注册或本地开发关闭 provider 的场景。
- 2026-07-08 新增真实 `volc_rtc` provider adapter：按旧 Java 实现的语义调用 `BatchBindProductNo` 和 `ActivateLicenseV2`，ProductNo 使用设备编码，Provider DeviceId 使用硬件指纹/传入 provider_device_id；License API Version 固定为 `2020-12-01`。
- provider 密钥从 `server/manifest/config/config.yaml` 的 `mojing.volcRtc.accessKeyRef` / `secretKeyRef` 解析，支持 `literal://`、`env://` 和直接配置；本轮真实配置为 `literal://`。
- 新增受 device token 保护的内部入口：
  - `POST /internal/devices/{device_id}/license/activate`
  - `GET /internal/devices/{device_id}/license-credential?provider=volc_rtc`
- 2026-07-10 将 `defaultVolcRTCLicenseCredentialStore` 从 Pod 本地盘替换为真实 Volc TOS `PutObjectV2/GetObjectV2`；新增 `licenseBucket`，旧环境兼容回退 `firmwareBucket`，单个凭证最大 `1 MiB`。
- 重复激活已幂等：`Conflict.Bind` 可继续激活；已激活且 TOS 对象可读时直接返回成功状态，不重复调用 provider。

## Real acceptance

config:

- `server/manifest/config/config.yaml`
- `config_section: mojing.deviceLicense + mojing.volcRtc + mojing.volcTos`

tests:

```bash
cd /Volumes/tiancai/魔镜重构/hotgo/server
go test -count=1 ./internal/logic/mojing/license
go test -count=1 ./internal/logic/mojing/device ./internal/logic/mojing/license ./internal/router ./internal/model/mojingconfig ./internal/logic/mojinghealth
```

ready:

- HotGo 原生启动后 `/ready` 返回 `ready=true`，且 `device_license=ok`、`volc_rtc=ok`、`volc_tos=ok`、`db=ok`、`redis=ok`。

real provider smoke:

- `go run main.go http`
- `/ready`: `{"ready":true,...,"device_license":{"status":"ok"},"volc_rtc":{"status":"ok"},"volc_tos":{"status":"ok"}}`
- HTTP 链路：`POST /internal/devices/register` -> `POST /internal/devices/{device_id}/license/activate` -> `GET /internal/devices/{device_id}/license-credential?provider=volc_rtc`
- 真实 smoke 设备：
  - `device_id=37204166-5cf0-428a-993c-304b313de1ab`
  - `device_code=MJRT20260708150529`
  - `license_status=activated`
  - `credential_object_key=licenses/volc_rtc/MJRT20260708150529/3cdcc7b01909-20260708070530.license`
  - `credential_media_asset_id=c66a28b2-9a4d-454b-a9fc-6bbbe73deca2`
  - `bind_request_id=20260708150530D5BC94CAD801AE77FD2F`
  - `activate_request_id=2026070815053034BF415AA17C2C9431F5`
  - protected credential response `credential_size=607`

live DB:

```sql
select d.device_code, l.license_status, l.credential_object_key,
       l.credential_media_asset_id::text,
       l.provider_payload->>'bind_request_id' as bind_request_id,
       l.provider_payload->>'activate_request_id' as activate_request_id,
       m.upload_status, m.byte_size
from backend.device_licenses l
join backend.devices d on d.id = l.device_id
left join backend.media_assets m on m.id = l.credential_media_asset_id
where l.device_id = '37204166-5cf0-428a-993c-304b313de1ab'::uuid
  and l.deleted = false;
```

result:

```text
device_code        license_status  upload_status  byte_size
MJRT20260708150529 activated        uploaded       607
```

known_gaps:

- 修正前已激活但凭证只存在旧 Pod 的历史设备，无法从 Volc 重复获取 License 原文，需要单独的迁移/重签发方案。
- 本次真实 smoke 使用代表性测试设备编码 `MJRT...`，不是量产硬件；真实硬件量产数据应在 11 端到端 smoke 中另行清理/标记。
- 2026-07-10 分阶段验收已用真实生命周期设备 `MJ010AA3D4` 调用 provider：License 进入 `activated`，bind/activate request ID 存在，凭证长度 `579`，模拟设备通过受设备 Token 保护的接口下载并以 `0600` 保存。
- 2026-07-10 最终 TOS 验收使用新空白模拟设备 `MJF9C28569`：首次 provider 激活后凭证写入 TOS，主动删除原 Pod 后新 Pod 仍能下载 `579` 字节，SHA-256 与首次下载一致。

capacity:

- License 激活是设备生命周期低频写入；`provider_payload` 保持 provider 结果摘要，不作为无界业务正文存储。后续真实 adapter 需要限制 payload 大小并清理失败重试历史。

## Blocked by

- [01-hardware-config-readiness.md](./01-hardware-config-readiness.md)
- [02-device-registration-baidu-iot-provisioning.md](./02-device-registration-baidu-iot-provisioning.md)
- [03-device-token-hardware-api-auth.md](./03-device-token-hardware-api-auth.md)
