#!/usr/bin/env bash
set -euo pipefail

CONFIG_FILE="${1:-manifest/config/config.yaml}"
RUN_ID="${2:-$(date +%Y%m%d%H%M%S)-$$}"
RUN_DIGITS="${RUN_ID//[^0-9]/}"
RUN_SUFFIX="${RUN_DIGITS: -8}"
if [[ ${#RUN_SUFFIX} -lt 8 ]]; then
  RUN_SUFFIX="$(printf '%08d' "$$")"
fi
PHONE="139${RUN_SUFFIX}"
OTHER_PHONE="138${RUN_SUFFIX}"
DEVICE_CODE="acc-08-12-device-${RUN_ID}"
MQTT_KEY="acc-08-12-mqtt-${RUN_ID}"

require_tool() {
  command -v "$1" >/dev/null || {
    echo "$1 is required" >&2
    exit 1
  }
}

config_get() {
  local path="$1"
  ruby -ryaml -e '
    data = YAML.load_file(ARGV[0])
    ARGV[1].split(".").each do |key|
      data = data.fetch(key)
    end
    print data
  ' "$CONFIG_FILE" "$path"
}

json_request() {
  local method="$1"
  local path="$2"
  local body="${3:-{}}"
  local token="${4:-}"
  if [[ -n "$token" ]]; then
    curl -sS -X "$method" "${BASE_URL}${path}" -H 'Content-Type: application/json' -H "Authorization: Bearer ${token}" -d "$body"
  else
    curl -sS -X "$method" "${BASE_URL}${path}" -H 'Content-Type: application/json' -d "$body"
  fi
}

get_request() {
  local path="$1"
  local token="${2:-}"
  if [[ -n "$token" ]]; then
    curl -sS "${BASE_URL}${path}" -H "Authorization: Bearer ${token}"
  else
    curl -sS "${BASE_URL}${path}"
  fi
}

assert_ok() {
  local response="$1"
  local label="$2"
  local code
  code="$(jq -r '.code' <<<"$response")"
  if [[ "$code" != "OK" ]]; then
    echo "FAIL ${label}: ${response}" >&2
    exit 1
  fi
  echo "OK ${label}"
}

assert_code() {
  local response="$1"
  local expected="$2"
  local label="$3"
  local code
  code="$(jq -r '.code' <<<"$response")"
  if [[ "$code" != "$expected" ]]; then
    echo "FAIL ${label}: expected ${expected}, got ${code}: ${response}" >&2
    exit 1
  fi
  echo "OK ${label}"
}

extract() {
  local response="$1"
  local filter="$2"
  jq -r "$filter" <<<"$response"
}

login_phone_user() {
  local phone="$1"
  local label="$2"
  local send login
  send="$(json_request POST /api/mojing/auth/verification-codes/send "{\"target_type\":\"phone\",\"target\":\"${phone}\",\"scene\":\"login\",\"code\":\"123456\",\"ttl_seconds\":300}")"
  assert_ok "$send" "${label} phone code send" >&2
  login="$(json_request POST /api/mojing/auth/phone-code-login "{\"phone\":\"${phone}\",\"code\":\"123456\",\"client_platform\":\"mobile_app\",\"client_id\":\"${label}-${RUN_ID}\"}")"
  assert_ok "$login" "${label} phone login" >&2
  printf '%s\n' "$login"
}

require_tool jq
require_tool ruby
require_tool curl
require_tool psql
[[ -f "$CONFIG_FILE" ]] || {
  echo "config file not found: ${CONFIG_FILE}" >&2
  exit 1
}

SERVER_ADDRESS="$(config_get server.address)"
if [[ "$SERVER_ADDRESS" == :* ]]; then
  SERVER_ADDRESS="127.0.0.1${SERVER_ADDRESS}"
fi
BASE_URL="http://${SERVER_ADDRESS}"
DB_HOST="$(config_get mojing.runtime.postgres.host)"
DB_PORT="$(config_get mojing.runtime.postgres.port)"
DB_USER="$(config_get mojing.runtime.postgres.user)"
DB_PASSWORD="$(config_get mojing.runtime.postgres.password)"
DB_NAME="$(config_get mojing.runtime.postgres.database)"

ready="$(get_request /ready)"
assert_ok "$ready" "08-12 ready"

owner_login="$(login_phone_user "$PHONE" owner)"
OWNER_TOKEN="$(extract "$owner_login" '.data.access_token')"
OWNER_USER_ID="$(extract "$owner_login" '.data.user.user_id')"
other_login="$(login_phone_user "$OTHER_PHONE" other)"
OTHER_USER_ID="$(extract "$other_login" '.data.user.user_id')"

chat_session="$(json_request POST /api/mojing/chat/sessions "{\"title\":\"Acceptance chat ${RUN_ID}\"}" "$OWNER_TOKEN")"
assert_ok "$chat_session" "08 chat session create"
CHAT_SESSION_ID="$(extract "$chat_session" '.data.session.session_id')"

sse_response="$(json_request POST "/api/mojing/chat/sessions/${CHAT_SESSION_ID}/send" "{\"content\":\"第一句 ${RUN_ID}\"}" "$OWNER_TOKEN")"
if ! grep -q 'event: token' <<<"$sse_response" || ! grep -q 'event: done' <<<"$sse_response"; then
  echo "FAIL 08 chat SSE body: ${sse_response}" >&2
  exit 1
fi
echo "OK 08 chat SSE token and done"

chat_messages="$(get_request "/api/mojing/chat/sessions/${CHAT_SESSION_ID}/messages" "$OWNER_TOKEN")"
assert_ok "$chat_messages" "08 chat history"
chat_count="$(extract "$chat_messages" '.data.messages | length')"
if [[ "$chat_count" -lt 2 ]]; then
  echo "FAIL 08 chat history count: ${chat_messages}" >&2
  exit 1
fi
echo "OK 08 chat persisted messages"

sync_messages="$(json_request POST /api/mojing/messages/sync "{\"session_id\":\"${CHAT_SESSION_ID}\",\"after_seq\":1}" "$OWNER_TOKEN")"
assert_ok "$sync_messages" "08 message sync"
if [[ "$(extract "$sync_messages" '.data.messages | length')" -lt 1 ]]; then
  echo "FAIL 08 message sync empty: ${sync_messages}" >&2
  exit 1
fi
echo "OK 08 sync after seq"

media="$(json_request POST /api/mojing/media/assets "{\"source_type\":\"app_upload\",\"media_type\":\"image\",\"object_key\":\"acceptance/08-12/${RUN_ID}/chat.jpg\",\"mime_type\":\"image/jpeg\"}" "$OWNER_TOKEN")"
assert_ok "$media" "08 image media create"
MEDIA_ID="$(extract "$media" '.data.asset.asset_id')"
MEDIA_URL="$(extract "$media" '.data.stable_url')"
image_sse="$(json_request POST "/api/mojing/chat/sessions/${CHAT_SESSION_ID}/send" "{\"content\":\"看看这张图\",\"message_type\":\"image\",\"media_asset_id\":\"${MEDIA_ID}\"}" "$OWNER_TOKEN")"
if ! grep -q 'event: done' <<<"$image_sse"; then
  echo "FAIL 08 image SSE body: ${image_sse}" >&2
  exit 1
fi
image_history="$(get_request "/api/mojing/chat/sessions/${CHAT_SESSION_ID}/messages" "$OWNER_TOKEN")"
assert_ok "$image_history" "08 image history"
if [[ "$(jq -r --arg id "$MEDIA_ID" '[.data.messages[] | select(.media_asset_id == $id and .image_url != "")] | length' <<<"$image_history")" -lt 1 ]]; then
  echo "FAIL 08 image media reference: ${image_history}" >&2
  exit 1
fi
echo "OK 08 image references media asset"

voice_media="$(json_request POST /api/mojing/media/assets "{\"source_type\":\"app_upload\",\"media_type\":\"voice\",\"object_key\":\"acceptance/08-12/${RUN_ID}/voice.m4a\",\"mime_type\":\"audio/mp4\"}" "$OWNER_TOKEN")"
assert_ok "$voice_media" "08 voice media create"
VOICE_MEDIA_ID="$(extract "$voice_media" '.data.asset.asset_id')"
voice_sse="$(json_request POST "/api/mojing/chat/sessions/${CHAT_SESSION_ID}/send" "{\"message_type\":\"voice\",\"media_asset_id\":\"${VOICE_MEDIA_ID}\"}" "$OWNER_TOKEN")"
if ! grep -q 'event: done' <<<"$voice_sse"; then
  echo "FAIL 08 voice SSE body: ${voice_sse}" >&2
  exit 1
fi
voice_history="$(get_request "/api/mojing/chat/sessions/${CHAT_SESSION_ID}/messages" "$OWNER_TOKEN")"
assert_ok "$voice_history" "08 voice history"
if [[ "$(jq -r --arg id "$VOICE_MEDIA_ID" '[.data.messages[] | select(.media_asset_id == $id and .voice_url != "")] | length' <<<"$voice_history")" -lt 1 ]]; then
  echo "FAIL 08 voice media reference: ${voice_history}" >&2
  exit 1
fi
echo "OK 08 voice references media asset"

register_device="$(json_request POST /internal/devices/register "{\"device_code\":\"${DEVICE_CODE}\",\"device_type\":\"mojing_mirror\",\"display_name\":\"Acceptance 08-12 Mirror\",\"firmware_version\":\"1.0.${RUN_SUFFIX}\",\"mqtt_device_key\":\"${MQTT_KEY}\",\"mqtt_secret_ref\":\"acceptance-secret\",\"broker_host\":\"example.iot\",\"broker_port\":1884}")"
assert_ok "$register_device" "09 device register"
DEVICE_ID="$(extract "$register_device" '.data.device_id')"
activate_device="$(json_request POST "/internal/devices/${DEVICE_ID}/activate" '{}')"
assert_ok "$activate_device" "09 device activate"
bind_device="$(json_request POST "/api/mojing/devices/${DEVICE_ID}/bind" '{"alias":"acceptance 08-12"}' "$OWNER_TOKEN")"
assert_ok "$bind_device" "09 device bind"

device_state="$(json_request POST /internal/mqtt/state "{\"device_id\":\"${DEVICE_ID}\",\"online_state\":\"online\",\"mqtt_state\":\"connected\",\"battery_percent\":88,\"signal_percent\":91,\"volume_percent\":42}")"
assert_ok "$device_state" "10 device realtime source state"
if [[ "$(extract "$device_state" '.data.runtime.battery_percent')" != "88" ]]; then
  echo "FAIL 10 device state snapshot: ${device_state}" >&2
  exit 1
fi
echo "OK 10 device state source"

realtime_command="$(json_request POST "/api/mojing/devices/${DEVICE_ID}/commands" '{"command":"volume_set","data":{"percentage":42}}' "$OWNER_TOKEN")"
assert_ok "$realtime_command" "10 command realtime source create"
REALTIME_COMMAND_ID="$(extract "$realtime_command" '.data.command_id')"
command_ack="$(json_request POST /internal/mqtt/command-responses "{\"command_id\":\"${REALTIME_COMMAND_ID}\",\"command\":\"volume_set\",\"status\":\"success\",\"message\":\"ok\",\"result\":{\"current_volume\":42},\"timestamp\":$(date +%s000)}")"
assert_ok "$command_ack" "10 command realtime source ack"
if [[ "$(extract "$command_ack" '.data.status')" != "ack_success" ]]; then
  echo "FAIL 10 command ack status: ${command_ack}" >&2
  exit 1
fi
echo "OK 10 command source"

hardware_media="$(json_request POST /api/mojing/media/assets "{\"device_id\":\"${DEVICE_ID}\",\"source_type\":\"hardware_capture\",\"media_type\":\"image\",\"object_key\":\"acceptance/08-12/${RUN_ID}/hardware.jpg\",\"mime_type\":\"image/jpeg\"}" "$OWNER_TOKEN")"
assert_ok "$hardware_media" "09 hardware media create"
HARDWARE_MEDIA_ID="$(extract "$hardware_media" '.data.asset.asset_id')"
hardware_dialogue="$(json_request POST /internal/hardware-dialogues "{\"device_id\":\"${DEVICE_ID}\",\"session_key\":\"hw-${RUN_ID}\",\"origin_session_key\":\"origin-${RUN_ID}\",\"user_text\":\"帮我看一下皮肤\",\"photo_asset_id\":\"${HARDWARE_MEDIA_ID}\",\"assistant_text\":\"照片已收到，正在分析。\",\"trace_id\":\"trace-hw-${RUN_ID}\"}")"
assert_ok "$hardware_dialogue" "09 hardware dialogue project"
HARDWARE_SESSION_ID="$(extract "$hardware_dialogue" '.data.session_id')"
hardware_sync="$(json_request POST /api/mojing/messages/sync "{\"session_id\":\"${HARDWARE_SESSION_ID}\",\"after_seq\":0}" "$OWNER_TOKEN")"
assert_ok "$hardware_sync" "09 hardware sync"
if [[ "$(jq -r --arg id "$HARDWARE_MEDIA_ID" '[.data.messages[] | select(.media_asset_id == $id)] | length' <<<"$hardware_sync")" -ne 1 ]]; then
  echo "FAIL 09 hardware media sync: ${hardware_sync}" >&2
  exit 1
fi
echo "OK 09 hardware dialogue visible through sync"

realtime="$(json_request POST /api/mojing/realtime/token '{}' "$OWNER_TOKEN")"
assert_ok "$realtime" "10 realtime token"
if [[ "$(jq -r --arg user "$OWNER_USER_ID" '.data.channels | index("user:" + $user + ":messages") != null' <<<"$realtime")" != "true" ]]; then
  echo "FAIL 10 realtime channels: ${realtime}" >&2
  exit 1
fi
denied_realtime="$(json_request POST /api/mojing/realtime/token "{\"channels\":[\"user:not-${OWNER_USER_ID}:messages\"]}" "$OWNER_TOKEN")"
assert_code "$denied_realtime" "REALTIME_CHANNEL_DENIED" "10 realtime channel denied"

TASK_COMPLETED="acc-task-completed-${RUN_ID}"
TASK_PENDING="acc-task-pending-${RUN_ID}"
TASK_FAILED="acc-task-failed-${RUN_ID}"
TASK_OTHER="acc-task-other-${RUN_ID}"
PGPASSWORD="$DB_PASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -v ON_ERROR_STOP=1 -q <<SQL
insert into backend.backend_tasks (
  id, task_id, user_id, service_domain, task_type, status, stage, status_changed_at,
  title, result_summary, content_id, render_view_id, detail_url,
  failure_code, failure_message, retryable, trace_id,
  last_event_type, last_event_msg_id, last_idempotency_key, last_event_at, last_event_sequence,
  created_at, updated_at, deleted
) values
  (gen_random_uuid(), '${TASK_COMPLETED}', '${OWNER_USER_ID}', 'skin_processor', 'skin_analysis', 'completed', null, now(),
   'Acceptance completed task', '结果摘要', 'service_content:${TASK_COMPLETED}:skin_analysis_result', 'render-view:${TASK_COMPLETED}', '/skin-analysis/tasks/${TASK_COMPLETED}',
   null, null, false, 'trace-${TASK_COMPLETED}', 'skin_analysis.completed', 'msg-${TASK_COMPLETED}', 'skin_analysis:${TASK_COMPLETED}:completed', now(), 3, now(), now(), false),
  (gen_random_uuid(), '${TASK_PENDING}', '${OWNER_USER_ID}', 'skin_processor', 'skin_analysis', 'progress', 'analyzing', now(),
   'Acceptance pending task', '处理中', null, null, null,
   null, null, false, 'trace-${TASK_PENDING}', 'skin_analysis.progress', 'msg-${TASK_PENDING}', 'skin_analysis:${TASK_PENDING}:progress', now(), 2, now(), now(), false),
  (gen_random_uuid(), '${TASK_FAILED}', '${OWNER_USER_ID}', 'skin_processor', 'skin_analysis', 'failed', null, now(),
   'Acceptance failed task', null, null, null, null,
   'SKIN_ANALYSIS_IMAGE_INVALID', '图片质量不足，请重新拍摄', true, 'trace-${TASK_FAILED}', 'skin_analysis.failed', 'msg-${TASK_FAILED}', 'skin_analysis:${TASK_FAILED}:failed', now(), 4, now(), now(), false),
  (gen_random_uuid(), '${TASK_OTHER}', '${OTHER_USER_ID}', 'skin_processor', 'skin_analysis', 'completed', null, now(),
   'Other user task', '其他用户结果', 'service_content:${TASK_OTHER}:skin_analysis_result', 'render-view:${TASK_OTHER}', '/skin-analysis/tasks/${TASK_OTHER}',
   null, null, false, 'trace-${TASK_OTHER}', 'skin_analysis.completed', 'msg-${TASK_OTHER}', 'skin_analysis:${TASK_OTHER}:completed', now(), 3, now(), now(), false)
on conflict (task_id) do update set
  user_id = excluded.user_id,
  status = excluded.status,
  result_summary = excluded.result_summary,
  content_id = excluded.content_id,
  render_view_id = excluded.render_view_id,
  detail_url = excluded.detail_url,
  failure_code = excluded.failure_code,
  failure_message = excluded.failure_message,
  retryable = excluded.retryable,
  trace_id = excluded.trace_id,
  updated_at = now(),
  deleted = false;
SQL

tasks="$(get_request /api/mojing/tasks "$OWNER_TOKEN")"
assert_ok "$tasks" "12 task list"
if [[ "$(jq -r --arg id "$TASK_COMPLETED" '[.data.tasks[] | select(.task_id == $id)] | length' <<<"$tasks")" -ne 1 ]]; then
  echo "FAIL 12 task list missing current user task: ${tasks}" >&2
  exit 1
fi
if [[ "$(jq -r --arg id "$TASK_OTHER" '[.data.tasks[] | select(.task_id == $id)] | length' <<<"$tasks")" -ne 0 ]]; then
  echo "FAIL 12 task list leaked other user task: ${tasks}" >&2
  exit 1
fi
task_detail="$(get_request "/api/mojing/tasks/${TASK_COMPLETED}" "$OWNER_TOKEN")"
assert_ok "$task_detail" "12 task detail"
task_result="$(get_request "/api/mojing/tasks/${TASK_COMPLETED}/result" "$OWNER_TOKEN")"
assert_ok "$task_result" "12 completed task result"
if [[ "$(extract "$task_result" '.data.result.content_id')" != "service_content:${TASK_COMPLETED}:skin_analysis_result" ]]; then
  echo "FAIL 12 completed result entry: ${task_result}" >&2
  exit 1
fi
pending_result="$(get_request "/api/mojing/tasks/${TASK_PENDING}/result" "$OWNER_TOKEN")"
assert_code "$pending_result" "TASK_NOT_COMPLETED" "12 pending result"
failed_result="$(get_request "/api/mojing/tasks/${TASK_FAILED}/result" "$OWNER_TOKEN")"
assert_code "$failed_result" "TASK_FAILED" "12 failed result"
if [[ "$(extract "$failed_result" '.data.failure.retryable')" != "true" ]]; then
  echo "FAIL 12 failed retryable: ${failed_result}" >&2
  exit 1
fi
other_result="$(get_request "/api/mojing/tasks/${TASK_OTHER}/result" "$OWNER_TOKEN")"
assert_code "$other_result" "TASK_NOT_FOUND" "12 other user result denied"

echo "DB evidence:"
PGPASSWORD="$DB_PASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -v ON_ERROR_STOP=1 \
  -c "select '${RUN_ID}' as run_id, '${OWNER_USER_ID}' as owner_user_id, '${DEVICE_ID}' as device_id;" \
  -c "select session_id, count(*) as message_count from backend.chat_messages where session_id in ('${CHAT_SESSION_ID}','${HARDWARE_SESSION_ID}') group by session_id order by session_id;" \
  -c "select task_id, user_id, status, content_id, render_view_id, retryable, trace_id from backend.backend_tasks where task_id in ('${TASK_COMPLETED}','${TASK_PENDING}','${TASK_FAILED}','${TASK_OTHER}') order by task_id;"

cat <<REPORT
ACCEPTANCE_08_12_REAL_OK
run_id=${RUN_ID}
base_url=${BASE_URL}
owner_user_id=${OWNER_USER_ID}
device_id=${DEVICE_ID}
chat_session_id=${CHAT_SESSION_ID}
hardware_session_id=${HARDWARE_SESSION_ID}
media_id=${MEDIA_ID}
media_url=${MEDIA_URL}
completed_task_id=${TASK_COMPLETED}
failed_task_id=${TASK_FAILED}
realtime_command_id=${REALTIME_COMMAND_ID}
REPORT
