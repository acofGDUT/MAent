# 08-12 Config-driven Acceptance Evidence

Date: 2026-07-06
Repo: `/Volumes/tiancai/魔镜重构/hotgo`
Config: `server/manifest/config/config.yaml`
Base URL: `http://127.0.0.1:18082`

## Commands

```bash
cd /Volumes/tiancai/魔镜重构/hotgo/server
go test ./internal/model/mojingmq ./internal/logic/mojingmq ./internal/mojing/runtime -count=1
scripts/acceptance_08_12_real.sh manifest/config/config.yaml
```

## Test Result

```text
ok  	hotgo/internal/model/mojingmq	0.186s
ok  	hotgo/internal/logic/mojingmq	0.431s
ok  	hotgo/internal/mojing/runtime	13.212s
```

## HTTP/DB Acceptance Result

Final marker:

```text
ACCEPTANCE_08_12_REAL_OK
run_id=20260706174818-49528
base_url=http://127.0.0.1:18082
owner_user_id=6578f15e-2a4d-4e35-a479-a633c8885b3a
device_id=af006a03-6b14-4b45-a10c-03af510a76bf
chat_session_id=chat_session_d35a55701971
hardware_session_id=chat_session_64c23ebf3074
media_id=adbae55e-38c1-4fed-a1d4-786ea562e5c1
media_url=http://127.0.0.1:18082/media/assets/adbae55e-38c1-4fed-a1d4-786ea562e5c1
completed_task_id=acc-task-completed-20260706174818-49528
failed_task_id=acc-task-failed-20260706174818-49528
```

Covered:

- `/ready` dependency status.
- App auth with two users.
- Chat session create, HTTP-SSE send, history, incremental sync.
- Image and voice messages through `media_asset_id` with stable media URLs.
- Hardware dialogue projection into App-visible chat messages and sync.
- Realtime token issuance and illegal user channel rejection.
- Task list/detail/result entry, pending task business error, failed task retryable error, and cross-user denial.
- DB evidence for `backend.chat_messages` and `backend.backend_tasks`.
