# 01-07 Config-Driven HotGo Acceptance Evidence

Date: 2026-07-06
Status: passed
Backend URL: `http://127.0.0.1:18082`
Database: `PostgreSQL 118.145.231.151/Mojing`, schema `backend`
Redis: `127.0.0.1:6379`, db `2`
Run ID: `20260706164951-12167`

## Runtime

Started through the native HotGo HTTP command, using `server/manifest/config/config.yaml` for runtime, PostgreSQL, Redis, auth, and media URL settings:

```bash
cd /Volumes/tiancai/魔镜重构/hotgo/server
go run main.go http
```

Runtime proof:

```text
pid[12066]: http server started listening on [127.0.0.1:18082]
COMMAND   PID      USER   FD   TYPE  NAME
main    12066 babooshka   13u  IPv4  TCP 127.0.0.1:18082 (LISTEN)

PID    PPID COMMAND
12066  11981 /var/folders/.../go-build1255227859/b001/exe/main http
```

No `MOJING_*` or `GF_GCFG*` environment variables were present on the running process.

## Config Proof

The active values are in `server/manifest/config/config.yaml`:

```yaml
server:
  address: "127.0.0.1:18082"

mojing:
  runtime:
    enabled: true
    only: true
    skipGlobalInit: true
    stableMediaBaseUrl: "http://127.0.0.1:18082/media/assets"
    postgres:
      host: "118.145.231.151"
      port: "5432"
      user: "gczn2025"
      database: "Mojing"
      sslMode: "disable"
    redis:
      enabled: true
      address: "127.0.0.1:6379"
      db: "2"
```

`/ready` dependency proof:

```json
{
  "dependencies": {
    "postgresql": "ok",
    "redis": "ok"
  },
  "status": "ready"
}
```

Acceptance command:

```bash
./scripts/acceptance_01_07_real.sh
```

The acceptance script reads `manifest/config/config.yaml`; it does not take PostgreSQL or Redis settings from environment variables.

## Result

`ACCEPTANCE_01_07_REAL_OK`

- `owner_user_id`: `8b4cd746-2da2-42dc-8994-f14d0cbc4914`
- `device_id`: `4643e622-35ba-4548-8a81-24cfe551b966`
- `mqtt_key`: `acc-mqtt-20260706164951-12167`
- `app_command_id`: `cmd_03374580f660_1783327796442_80c5f6bb`
- `agent_command_id`: `cmd_03374580f660_1783327797876_c470c79e`
- `photo_ready_url`: `http://127.0.0.1:18082/media/assets/a927a3b5-e509-42ef-92d7-927602fbb185`

## Covered Checks

- 01: `/health`, `/ready`, `/version`, Mojing response shell and trace id through HotGo native HTTP server.
- 02: WeChat Mini Program login, phone OTP login, email OTP login, username/password register and login, token refresh, logout, current user context, profile update, OTP replay and expired-code errors.
- 03: device register, activate, bind current user, my mirrors, default mirror, binding conflict with another owner, unbind and `user_unbind` compensation command.
- 04: MQTT identity/presence/state simulation persisted to `device_state_current`, App snapshot reads runtime state without changing lifecycle state.
- 05: old MQTT downlink topic `$iot/{mqttDeviceKey}/user/command`, QoS 1, payload `cmd/data/timestamp/command_id`; old response contract `command_id/command/status/message/result/timestamp`; success ack, duplicate ack idempotency, failed ack, timeout, missing `command_id`, invalid command, permission check.
- 06: media asset creation, owner read, stable URL separated from short upload lease, no TOS secret in response.
- 07: internal Agent `capture_photo` command, simulated hardware response, media asset result, stable `photo_ready.photo_url`. Agent code was not changed.

## PostgreSQL Evidence

```text
run_id=20260706164951-12167
owner_user_id=8b4cd746-2da2-42dc-8994-f14d0cbc4914
device_id=4643e622-35ba-4548-8a81-24cfe551b966
```

```text
command_id                                command_name    status       mqtt_topic                                           mqtt_qos  result_ready  has_result_asset
cmd_03374580f660_1783327796442_80c5f6bb   volume_set      ack_success  $iot/acc-mqtt-20260706164951-12167/user/command      1         false         false
cmd_03374580f660_1783327797876_c470c79e   capture_photo   ack_success  $iot/acc-mqtt-20260706164951-12167/user/command      1         true          true
```

```text
id                                      media_type  source_type       object_key                                             media_url
1ab6c426-97ff-472b-a079-b14afbdade9d    image       app_upload        acceptance/20260706164951-12167/face.jpg              http://127.0.0.1:18082/media/assets/1ab6c426-97ff-472b-a079-b14afbdade9d
a927a3b5-e509-42ef-92d7-927602fbb185    image       hardware_capture  hardware/20260706164951-12167/photo_655281c21ea8.jpg  http://127.0.0.1:18082/media/assets/a927a3b5-e509-42ef-92d7-927602fbb185
```
