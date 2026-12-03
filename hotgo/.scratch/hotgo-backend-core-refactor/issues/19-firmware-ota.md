# 固件与 OTA 闭环

Status: ready-for-human
Type: AFK
User stories covered: 43, 46-47

## Implementation evidence

- 2026-07-07 implemented under HotGo formal Mojing modules: firmware service/logic/API, device command OTA state sync, schema ensure, and media-asset-backed firmware artifacts.
- 固件发布按 `hardware_model + firmware_channel` 建模并自动关联 `backend.media_assets`，每个型号/渠道通过数据库 partial unique index 保证唯一 latest。
- OTA 发起复用 `backend.device_commands`：先建命令，再返回 accepted/downlink；硬件 ack、失败、timeout、状态上报都会回写设备固件与 OTA 状态。
- HTTP 入口已注册：`/api/mojing/devices/{device_id}/firmware/latest`、`/api/mojing/devices/{device_id}/firmware/ota`，OpenAPI 已包含路径。
- 2026-07-07 已从旧后端 `/Volumes/tiancai/魔镜重构/mojing-project` 对齐百度 IoT Core MQTT 连接方式：`ssl://anfekax.iot.gz.baidubce.com:1884`、`thingidp@{iotcoreId}|{DeviceKey}|0|MD5`、同一 DeviceKey 重复连接会互踢。
- HotGo 已新增 `mojing.deviceMqtt` 配置、真实 Paho MQTT publisher、发送失败 `publish_failed/DEVICE_MQTT_PUBLISH_FAILED` 落库、`/ready` 的 `device_mqtt` 依赖检查，以及可选真实 MQTT smoke 测试。
- Verification: `go test ./internal/logic/mojinginfra/devicemqtt ./internal/logic/mojinghealth ./internal/model/mojingconfig -count=1`; `go test ./internal/logic/mojing/firmware -count=1`; `go test ./internal/logic/mojing/... ./internal/logic/mojinginfra/... ./api/api/mojing/... ./api/admin/mojing/... ./internal/controller/api/mojing/... ./internal/controller/admin/mojing/... ./internal/router -count=1`.
- Real MQTT smoke: `go run ./scripts/device_mqtt_smoke.go -region gz -publish=true -duplicate=false -timeout 15` 返回 publish `ok`，topic `$iot/xz_server01/user/command`。
- Real duplicate DeviceKey smoke: `go run ./scripts/device_mqtt_smoke.go -region gz -publish=false -duplicate=true -timeout 20` 返回 first connect `ok`、second connect `ok`、first lost `true`、first lost error `EOF`，证明同一 DeviceKey 被重复使用时会互踢。
- Real HotGo command smoke: `MOJING_REAL_MQTT_SMOKE=1 go test ./internal/logic/mojing/device -run TestRealMQTTPublishSmoke -count=1 -v` 通过，覆盖 `CreateInternalCommand -> backend.device_commands -> devicemqtt.Publish -> status=sent/published_at`。
- Runtime evidence: config-file driven `go run main.go http` 后 `/ready` 返回 `ready:true`，`db:ok`、`redis:ok`、`mq:skipped`、`device_mqtt:ok`。
- Acceptance evidence: [19-21-mqtt-ota-license-admin-20260707175345.md](../acceptance/19-21-mqtt-ota-license-admin-20260707175345.md)。

## 测试验收规范

- [x] 本 issue 完成前必须遵守 [08-测试验收与配置设计规范.md](/Volumes/tiancai/魔镜重构/docs/执行规范/HotGo后端规范/08-测试验收与配置设计规范.md)。
- [x] 不得使用环境变量、standalone helper 或仅单测替代真实验收；凡涉及 HTTP/API/外部依赖，必须提供配置文件驱动的 HotGo 原生启动、`/ready` 依赖状态、HTTP 验收和 evidence。

## What to build

实现固件版本和 OTA 的完整闭环：固件发布按硬件型号/渠道/版本管理，设置最新版，设备查询可升级版本，App/Admin 发起 OTA 命令，硬件状态上报更新设备固件状态。完成后，固件不是全局一个 latest，OTA 进度可见且可追踪。

## Current-state evidence

- 旧后端 `/Volumes/tiancai/魔镜重构/mojing-project` 的固件实现是全局 latest：配置键 `latest_firmware_version` 指向一个全局固件版本；旧 `mojing_firmware` 只有版本号、版本名、文件路径、大小、MD5、描述，没有硬件型号和渠道。
- 旧后端 MQTT 状态处理会在设备上报版本后直接构造并下发 `firmware_update`，没有通过设备命令表形成统一状态机；旧枚举也没有正式覆盖 `firmware_update`。
- HotGo 当前 PostgreSQL `Mojing` 库里已有 `backend.firmware_releases`，但它仍按 `device_type + version_code/version_name` 唯一，字段只有 `artifact_object_key`、`file_size_bytes`、`checksum_sha256`、`release_status`、`description` 等；没有 `hardware_model`、`firmware_channel`、唯一 latest 标记、媒体资产引用或 OTA 结果字段。
- HotGo 当前 `backend.devices` 只有 `current_firmware_version`，没有硬件型号、固件渠道、目标版本或 OTA 状态；当前存量设备的 `device_type` 是 `mojing_mirror`，它只能表示设备大类，不能继续承载固件型号。
- HotGo 当前 `backend.device_commands` 已具备命令状态机，代码已允许 `firmware_update` 作为命令名，但还没有固件发布选择、OTA 发起、固件状态回写和结果追踪闭环。

## Derived decisions

- 当前 PostgreSQL 表结构只是现状证据，不是设计边界。允许按 HotGo 规范改表、加字段、改约束或拆表；选择必须遵循最佳最简原则，只保留完成固件发布、匹配、命令下发、回包追踪所必需的结构。
- `hardware_model` 和 `firmware_channel` 必须成为一等字段，不能复用 `device_type`。`device_type` 保留为设备大类。
- 存量 `device_type = mojing_mirror` 设备必须在迁移中显式回填默认 `hardware_model` 和 `firmware_channel`，新注册设备应写入这两个字段。
- `firmware_update` 必须复用 HotGo 的 `device_commands` 状态机创建、发布、回包、超时和查询能力；不得恢复旧后端“状态上报时绕过命令表直接发 MQTT”的实现。
- 硬件下行 payload 可兼容旧硬件已识别字段：`version_code`、`version_name`、`download_url`、`file_md5`、`file_size`。服务端发布模型不继承旧后端的全局 latest 或伪 patch 逻辑。

## Acceptance criteria

- [x] 实现必须符合 HotGo 后端规范 `00-HotGo后端设计总纲.md`、`01-代码结构与分层设计规范.md`、`03-领域边界与数据权属设计规范.md`、`05-设备与硬件链路设计规范.md`、`07-错误码Trace与可观测性设计规范.md`、`06-数据库与迁移设计规范.md`，不得退回全局唯一 latest 固件模型。
- [x] 表结构可以演进，不得为了兼容当前半成品表而牺牲领域边界；也不得过度设计灰度、任务编排或历史审计表，除非它们是本 issue 验收闭环必需。
- [x] 迁移并补齐固件相关字段：设备侧有 `hardware_model`、`firmware_channel`、当前固件版本；固件发布侧按 `hardware_model`、`firmware_channel`、`version_code`、`version_name`、文件引用、校验值、大小、发布说明、发布状态建模。
- [x] 每个硬件型号/渠道可以设置唯一最新版，数据库约束必须阻止同一 `(hardware_model, firmware_channel)` 出现多个有效 latest。
- [x] 存量 `mojing_mirror` 设备必须有明确迁移回填策略，新注册/更新设备不得只写 `device_type` 而丢失固件匹配字段。
- [x] 设备可查询适合自身硬件型号/渠道的最新固件；查询结果必须比较设备当前固件版本/版本号，避免把相同版本当作可升级。
- [x] App/Admin 发起 OTA 时必须先创建 `backend.device_commands` 记录，再发布 MQTT；API 成功只表示命令已受理/已发布，不表示升级完成。
- [x] `firmware_update` 参数校验必须覆盖版本号、版本名、下载地址、校验值、大小和固件发布引用，不能保留“任意 JSON 均通过”的空校验。
- [x] 硬件回包和状态上报能更新命令结果、设备当前固件版本、目标固件/最近 OTA 结果；重复回包必须保持幂等。
- [x] 固件文件访问必须通过媒体资产或文件能力生成短期下载地址；数据库不得保存预签名 URL 作为长期固件地址。
- [x] 测试覆盖数据库约束、存量字段回填、最新版选择、相同版本不可升级、OTA 命令创建/发布/回包/超时、状态上报、文件地址生成和错误路径。

## Blocked by

- [03-device-binding-my-mirrors.md](./03-device-binding-my-mirrors.md)
- [05-device-command-state.md](./05-device-command-state.md)
- [06-media-assets-stable-urls.md](./06-media-assets-stable-urls.md)
- [10-centrifuge-realtime-reminders.md](./10-centrifuge-realtime-reminders.md)
