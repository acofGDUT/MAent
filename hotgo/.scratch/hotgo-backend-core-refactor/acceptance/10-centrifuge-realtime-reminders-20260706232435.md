# 10 Centrifuge Realtime Reminders Acceptance Evidence

Date: 2026-07-06
Repo: `/Volumes/tiancai/魔镜重构/hotgo`
Config: `server/manifest/config/config.yaml`
Base URL: `http://127.0.0.1:18082`

## Commands

```bash
cd /Volumes/tiancai/魔镜重构/hotgo/server
go test ./internal/model/mojingconfig ./internal/model/mojingmq ./internal/logic/mojingpush ./internal/logic/mojingmq ./internal/mojing/runtime -count=1
go run main.go http
scripts/acceptance_08_12_real.sh manifest/config/config.yaml
```

## Test Result

```text
ok  	hotgo/internal/model/mojingconfig	0.352s
ok  	hotgo/internal/model/mojingmq	0.621s
ok  	hotgo/internal/logic/mojingpush	0.755s
ok  	hotgo/internal/logic/mojingmq	1.077s
ok  	hotgo/internal/mojing/runtime	16.241s
```

## Runtime / Centrifuge Config

- HotGo started through `go run main.go http`.
- `/ready` returned PostgreSQL and Redis as `ok`.
- `server/manifest/config/config.yaml` had `mojing.centrifuge.enabled=true`.
- `mojing.centrifuge.apiUrl` pointed to the public Centrifuge API endpoint `http://118.145.77.202/api`.
- `mojing.centrifuge.apiKey` was present in local config but is not recorded here.
- HotGo runtime logs for this run did not contain `mojing realtime publish failed`.

## HTTP / DB Acceptance Result

Final marker:

```text
ACCEPTANCE_08_12_REAL_OK
run_id=20260706232435-78906
base_url=http://127.0.0.1:18082
owner_user_id=9d3f16d4-2dd9-4140-bd06-01ee9bcc6664
device_id=4ede16be-ef21-4d61-96ab-0700c76dfca5
chat_session_id=chat_session_95abd9337aad
hardware_session_id=chat_session_1fc70b79327f
media_id=ba957eda-70be-49e2-8eb9-3f5901f82835
media_url=http://127.0.0.1:18082/media/assets/ba957eda-70be-49e2-8eb9-3f5901f82835
completed_task_id=acc-task-completed-20260706232435-78906
failed_task_id=acc-task-failed-20260706232435-78906
realtime_command_id=cmd_d99472cb7ed2_1783351478300_c706c868
```

Covered:

- `/app-api/realtime/token` signs current-user channels and rejects illegal user channels.
- Task realtime reminders use unified payload shape on `user:{user_id}:tasks`.
- Terminal task projection also publishes notification reminder on `user:{user_id}:notifications`.
- MQTT device state source publishes device reminder on `user:{user_id}:devices`.
- App command creation and hardware command ack publish command reminders on `user:{user_id}:devices`.
- App chat SSE completion and hardware dialogue projection publish message sync reminders on `user:{user_id}:messages`.
- Payload tests cover `event_id`, `event_type`, `user_id`, `source_type`, `source_id`, `trace_id`, `occurred_at`, and nested summary `data`.
