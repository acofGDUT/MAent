# 阶段 05 License / 激活验收证据

日期：2026-07-10

## 验收边界

- 最终模拟设备：`factory_device_id=AEA3559A8160`
- HotGo 设备：`65904d3f-51aa-4eb0-a438-784cfa37e221` / `MJF9C28569`
- Pairing Session：`35a50301-2f95-4294-acd4-5209319b994c`
- HotGo：公网 `http://118.145.191.187`
- License Provider：真实 Volc RTC License API
- License 对象存储：真实 Volc TOS

设备 Token、License 原文/base64、Volc AK/SK、Pairing Token、WiFi 凭据和出厂注册密钥不记录在本文件。

## 模拟设备实现

`server/scripts/mojing_device_simulator` 新增 `-license-activate`，顺序执行：

1. 用受保护 `backend-identity.json` 中的设备 Token 调用 `POST /internal/devices/{device_id}/license/activate`。
2. 调用 `GET /internal/devices/{device_id}/license-credential?provider=volc_rtc`。
3. 校验凭证 base64、尺寸、provider 和 device ID，把凭证写入 `0600 volc-rtc.license`。
4. 调用 `POST /internal/devices/{device_id}/activate`，通过 HotGo 的 MQTT + License 激活门禁。
5. 写入 `0600 license-state.json`，只保存状态、尺寸和 SHA-256，不复制凭证或 Token。

provider 失败合约测试证明：首步失败时不生成 License 凭证或本地已激活状态。

## 修正前发现

首轮设备 `E627B2AF1206` / `MJ010AA3D4` 已经证明真实 Volc provider 可返回 `579` 字节 License，但凭证只保存在 Pod 本地 `runtime/mojing-media`。Pod 替换后调用凭证接口返回 `DEVICE_LICENSE_CREDENTIAL_NOT_FOUND`，因此当时不能判定阶段通过。

修正内容：

- 引入火山 TOS Go SDK，首次激活用 `PutObjectV2` 写入设备私有对象，凭证接口用 `GetObjectV2` 读取。
- 新增 `mojing.volcTos.licenseBucket`；为兼容现有环境，空值时回退到 `firmwareBucket`。
- 上传成功后才写 `backend.media_assets` 的 `uploaded` 引用，单个 License 凭证限制为 `1 MiB`。
- 对 `BatchBindProductNo` 的 `Conflict.Bind` 补齐可重试语义；对已激活且 TOS 对象可读的设备直接返回已激活状态，避免 provider 返回 `InternalError.RepeatOpt` 并覆盖成功状态。
- 设备激活策略补齐当前 `online/connected` 门禁，离线返回 `DEVICE_OFFLINE`。

## 真实调用结果

- 设备公开输出：`stage=activated`、`license_provider=volc_rtc`、`license_status=activated`、`credential_saved=true`、`credential_size=579`、`lifecycle_state=activated`
- DB License：`license_provider=volc_rtc`、`license_status=activated`、无错误码、`retry_count=0`
- Provider 证据：`bind_request_id` 和 `activate_request_id` 存在，provider 返回 `license_size=579`
- HotGo 凭证引用：TOS `credential_object_key` 和 `credential_media_asset_id` 存在
- Media asset：`upload_status=uploaded`、`byte_size=579`
- 设备本地：`volc-rtc.license` 与 `license-state.json` 均为 `0600`，License SHA-256 为 `170faa6c8770c39c5c64ce995999c3d8f8970423507155032cf047060670b964`
- HotGo 设备：`lifecycle_status=activated`，运行态仍为 `online/connected`
- Pairing API：`status=activated`、`mqtt_online_at` 和 `activated_at` 非空，`bound_at`、`completed_at` 为空
- 用户归属：活跃绑定数 `0`
- `/ready`：`ready=true`，`device_license=ok`、`volc_rtc=ok`、`volc_tos=ok`

## 跨 Pod 持久性验收

1. 首次激活并下载后，设备本地 License 为 `579` 字节，记录 SHA-256。
2. 主动删除承载首次激活的 HotGo Pod `hotgo-api-65fd5c7844-pd68m`。
3. Deployment 创建全新 Pod `hotgo-api-65fd5c7844-7jx49`，`Ready=true`、重启数 `0`。
4. 设备使用自身 Token 再次请求同一 credential 接口，新 Pod 返回 `code=OK`、`credential_size=579`。
5. 新 Pod 返回内容 SHA-256 仍为 `170faa6c8770c39c5c64ce995999c3d8f8970423507155032cf047060670b964`，与首次下载完全一致。
6. 最终镜像上再次运行模拟器 `-license-activate`，整体成功返回 `stage=activated`，证明重复激活幂等与 TOS 重新下载同时成立。

## 部署证据

- 镜像：`agentv1n8nworkflow-cn-guangzhou.cr.volces.com/mojing2.0/hotgo:stage05-license-complete-20260710-1422`
- digest：`sha256:fbbb59e6b17643acc252c648b7506c699974936de97fcc56286f0773e6e1bfc2`
- 最终 Pod：`test/hotgo-api-8f5565898-485xl`，Ready，重启数 `0`

## 验证命令

```bash
cd /Volumes/tiancai/魔镜重构/hotgo/server
go test -count=1 ./scripts/mojing_device_simulator ./internal/logic/mojing/license ./internal/logic/mojing/device ./internal/logic/mojinghealth ./internal/router ./internal/model/mojingconfig
go vet ./scripts/mojing_device_simulator ./internal/logic/mojing/license ./internal/logic/mojing/device ./internal/logic/mojinghealth ./internal/router
go test -run '^$' ./...
```

结果：全部通过。

## 迁移注意

修正前已激活、但凭证随旧 Pod 丢失的设备无法从 Volc 重复获取 License 原文；provider 会返回 `InternalError.RepeatOpt`。历史设备需要独立迁移/重签发方案。修正后新设备不存在该缺口。

## 最终结论

阶段 05“License / 激活”通过，包含真实 Volc provider、真实 TOS、跨 Pod 重新下载、重复激活幂等和当前在线门禁。下一阶段是 06“用户绑定”；本结论不包含用户归属或配网最终 `success`。
