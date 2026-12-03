# 01-07 配置驱动真实验收

验收时间：2026-07-06 16:58:56 +08:00

## 启动方式

- 工作目录：`/Volumes/tiancai/魔镜重构/hotgo/server`
- 启动命令：`go run main.go http`
- 监听地址：`127.0.0.1:18082`
- 运行配置：`server/manifest/config/config.yaml`
- 启动进程：`PID 12066 /var/folders/sb/jf04kp_902n2typ9wh041l000000gn/T/go-build1255227859/b001/exe/main http`
- 进程环境检查：未发现 `MOJING_*` 或 `GF_GCFG*`

## 依赖就绪

`GET http://127.0.0.1:18082/ready` 返回：

```json
{
  "code": "OK",
  "data": {
    "dependencies": {
      "postgresql": "ok",
      "redis": "ok"
    },
    "status": "ready"
  }
}
```

## 验收命令

```bash
./scripts/acceptance_01_07_real.sh
```

## 覆盖结果

- 01：`/health`、`/ready`、`/version` 全部返回 `OK`。
- 02：手机号验证码登录、邮箱验证码登录、账号密码注册/登录、微信小程序登录、刷新、退出、退出后 token 失效全部通过。
- 03：设备注册、激活、绑定、我的魔镜、默认设备、绑定冲突、解绑和 `user_unbind` 补偿全部通过。
- 04：MQTT presence、设备运行态、App snapshot 全部通过。
- 05：App 下发硬件指令、旧 MQTT downlink topic/payload 合约、成功回包、重复回包幂等、失败回包、超时、无效指令、权限校验全部通过。
- 06：媒体资产创建、长期稳定 URL 与上传 URL 分离、owner 读取全部通过。
- 07：Agent 触发 `capture_photo`、模拟硬件 MQTT 回包、生成硬件拍照媒体资产、公开稳定图片 URL 全部通过。

## 数据库证据

```text
run_id=20260706165856-22895
owner_user_id=73503593-1c3f-49fd-82ba-de04558ab6d1
device_id=dfa75573-03c9-4b4e-ad13-b64b2917a7c3
mqtt_key=acc-mqtt-20260706165856-22895
app_command_id=cmd_e10a4fa464a5_1783328339995_7917d914
agent_command_id=cmd_e10a4fa464a5_1783328341227_26b515b7
photo_ready_url=http://127.0.0.1:18082/media/assets/d80f37f8-e21d-4dd2-a739-704bb7f2d21e
```

`backend.device_commands` 验证：

```text
cmd_e10a4fa464a5_1783328339995_7917d914 | volume_set    | ack_success | $iot/acc-mqtt-20260706165856-22895/user/command | qos=1 | result_ready=false | has_result_asset=false
cmd_e10a4fa464a5_1783328341227_26b515b7 | capture_photo | ack_success | $iot/acc-mqtt-20260706165856-22895/user/command | qos=1 | result_ready=true  | has_result_asset=true
```

`backend.media_assets` 验证：

```text
735100a0-e0af-454c-a7d9-e736b5a2678d | image | app_upload       | acceptance/20260706165856-22895/face.jpg             | http://127.0.0.1:18082/media/assets/735100a0-e0af-454c-a7d9-e736b5a2678d
d80f37f8-e21d-4dd2-a739-704bb7f2d21e | image | hardware_capture | hardware/20260706165856-22895/photo_a5b12134deac.jpg | http://127.0.0.1:18082/media/assets/d80f37f8-e21d-4dd2-a739-704bb7f2d21e
```

## 结论

`01` 到 `07` 已完成配置文件驱动的 HotGo 原生启动验收。验收不依赖环境变量注入，不使用 standalone helper，不用单测替代真实 HTTP/API/数据库/Redis 验证。
