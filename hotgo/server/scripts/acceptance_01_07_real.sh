#!/usr/bin/env bash
set -euo pipefail

CONFIG_FILE="${1:-manifest/config/config.yaml}"
RUN_ID="${2:-$(date +%Y%m%d%H%M%S)-$$}"
DEVICE_CODE="acc-device-${RUN_ID}"
MQTT_KEY="acc-mqtt-${RUN_ID}"
PHONE="139${RUN_ID//[^0-9]/}"
PHONE="${PHONE:0:11}"
EMAIL="acc-${RUN_ID}@example.com"
USERNAME="acc_user_${RUN_ID//[^a-zA-Z0-9]/_}"
PASSWORD="AccPassw0rd!"

require_jq() {
  command -v jq >/dev/null || {
    echo "jq is required" >&2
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

require_config() {
  [[ -f "$CONFIG_FILE" ]] || {
    echo "config file not found: ${CONFIG_FILE}" >&2
    exit 1
  }
  command -v ruby >/dev/null || {
    echo "ruby is required to read ${CONFIG_FILE}" >&2
    exit 1
  }
}

json_request() {
  local method="$1"
  local path="$2"
  local body="${3:-{}}"
  local token="${4:-}"
  local response
  if [[ -n "$token" ]]; then
    response="$(curl -sS -X "$method" "${BASE_URL}${path}" -H 'Content-Type: application/json' -H "Authorization: Bearer ${token}" -d "$body")"
  else
    response="$(curl -sS -X "$method" "${BASE_URL}${path}" -H 'Content-Type: application/json' -d "$body")"
  fi
  printf '%s\n' "$response"
}

get_request() {
  local path="$1"
  local token="${2:-}"
  local response
  if [[ -n "$token" ]]; then
    response="$(curl -sS "${BASE_URL}${path}" -H "Authorization: Bearer ${token}")"
  else
    response="$(curl -sS "${BASE_URL}${path}")"
  fi
  printf '%s\n' "$response"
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

require_jq
require_config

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

health="$(get_request /health)"
assert_ok "$health" "01 health"
ready="$(get_request /ready)"
assert_ok "$ready" "01 ready"
version="$(get_request /version)"
assert_ok "$version" "01 version"

send_phone="$(json_request POST /api/mojing/auth/verification-codes/send "{\"target_type\":\"phone\",\"target\":\"${PHONE}\",\"scene\":\"login\",\"code\":\"123456\",\"ttl_seconds\":300}")"
assert_ok "$send_phone" "02 phone code send"
phone_login="$(json_request POST /api/mojing/auth/phone-code-login "{\"phone\":\"${PHONE}\",\"code\":\"123456\",\"client_platform\":\"mobile_app\",\"client_id\":\"ios-${RUN_ID}\"}")"
assert_ok "$phone_login" "02 phone otp login"
PHONE_TOKEN="$(extract "$phone_login" '.data.access_token')"
PHONE_REFRESH="$(extract "$phone_login" '.data.refresh_token')"
PHONE_USER_ID="$(extract "$phone_login" '.data.user.user_id')"

phone_replay="$(json_request POST /api/mojing/auth/phone-code-login "{\"phone\":\"${PHONE}\",\"code\":\"123456\",\"client_platform\":\"mobile_app\"}")"
assert_code "$phone_replay" "AUTH_OTP_REPLAYED" "02 phone otp replay"

expired_phone="${PHONE%?}8"
send_expired="$(json_request POST /api/mojing/auth/verification-codes/send "{\"target_type\":\"phone\",\"target\":\"${expired_phone}\",\"scene\":\"login\",\"code\":\"123456\",\"ttl_seconds\":-1}")"
assert_ok "$send_expired" "02 expired code send"
expired_login="$(json_request POST /api/mojing/auth/phone-code-login "{\"phone\":\"${expired_phone}\",\"code\":\"123456\",\"client_platform\":\"mobile_app\"}")"
assert_code "$expired_login" "AUTH_OTP_EXPIRED" "02 expired otp"

send_email="$(json_request POST /api/mojing/auth/verification-codes/send "{\"target_type\":\"email\",\"target\":\"${EMAIL}\",\"scene\":\"login\",\"code\":\"654321\",\"ttl_seconds\":300}")"
assert_ok "$send_email" "02 email code send"
email_login="$(json_request POST /api/mojing/auth/email-code-login "{\"email\":\"${EMAIL}\",\"code\":\"654321\",\"client_platform\":\"mobile_app\",\"client_id\":\"android-${RUN_ID}\"}")"
assert_ok "$email_login" "02 email otp login"
EMAIL_TOKEN="$(extract "$email_login" '.data.access_token')"

password_register="$(json_request POST /api/mojing/auth/password-register "{\"username\":\"${USERNAME}\",\"password\":\"${PASSWORD}\",\"client_platform\":\"mobile_app\"}")"
assert_ok "$password_register" "02 password register"
password_login="$(json_request POST /api/mojing/auth/password-login "{\"username\":\"${USERNAME}\",\"password\":\"${PASSWORD}\",\"client_platform\":\"mobile_app\"}")"
assert_ok "$password_login" "02 password login"
PASSWORD_TOKEN="$(extract "$password_login" '.data.access_token')"
PASSWORD_USER_ID="$(extract "$password_login" '.data.user.user_id')"
OWNER_TOKEN="$PASSWORD_TOKEN"
OWNER_USER_ID="$PASSWORD_USER_ID"

wechat_login="$(json_request POST /api/mojing/auth/wechat-miniprogram-login "{\"code\":\"wx-${RUN_ID}\",\"openid\":\"openid-${RUN_ID}\",\"client_platform\":\"wechat_miniprogram\"}")"
assert_ok "$wechat_login" "02 wechat miniprogram login"

me="$(get_request /api/mojing/auth/me "$PHONE_TOKEN")"
assert_ok "$me" "02 current user context"
profile="$(json_request POST /api/mojing/user/profile "{\"nickname\":\"Acceptance ${RUN_ID}\"}" "$PHONE_TOKEN")"
assert_ok "$profile" "02 profile update"
refresh="$(json_request POST /api/mojing/auth/refresh "{\"refresh_token\":\"${PHONE_REFRESH}\"}")"
assert_ok "$refresh" "02 refresh"
REFRESHED_TOKEN="$(extract "$refresh" '.data.access_token')"
logout="$(json_request POST /api/mojing/auth/logout '{}' "$REFRESHED_TOKEN")"
assert_ok "$logout" "02 logout"
after_logout="$(get_request /api/mojing/auth/me "$REFRESHED_TOKEN")"
assert_code "$after_logout" "AUTH_TOKEN_INVALID" "02 logout invalidates token"

register_device="$(json_request POST /internal/devices/register "{\"device_code\":\"${DEVICE_CODE}\",\"device_type\":\"mojing_mirror\",\"display_name\":\"Acceptance Mirror\",\"firmware_version\":\"1.0.${RUN_ID}\",\"mqtt_device_key\":\"${MQTT_KEY}\",\"mqtt_secret_ref\":\"acceptance-secret\",\"broker_host\":\"anfekax.iot.gz.baidubce.com\",\"broker_port\":1884}")"
assert_ok "$register_device" "03 device register"
DEVICE_ID="$(extract "$register_device" '.data.device_id')"
activate_device="$(json_request POST "/internal/devices/${DEVICE_ID}/activate" '{}')"
assert_ok "$activate_device" "03 device activate"
bind_device="$(json_request POST "/api/mojing/devices/${DEVICE_ID}/bind" '{"alias":"main mirror"}' "$OWNER_TOKEN")"
assert_ok "$bind_device" "03 bind current user"
my_devices="$(get_request /api/mojing/devices/my "$OWNER_TOKEN")"
assert_ok "$my_devices" "03 my mirrors"
default_device="$(json_request POST "/api/mojing/devices/${DEVICE_ID}/default" '{}' "$OWNER_TOKEN")"
assert_ok "$default_device" "03 default mirror"
conflict_bind="$(json_request POST "/api/mojing/devices/${DEVICE_ID}/bind" '{}' "$EMAIL_TOKEN")"
assert_code "$conflict_bind" "DEVICE_BOUND_CONFLICT" "03 binding conflict"

presence="$(json_request POST /internal/mqtt/presence "{\"mqtt_device_key\":\"${MQTT_KEY}\",\"online_state\":\"online\",\"mqtt_state\":\"connected\"}")"
assert_ok "$presence" "04 mqtt presence"
state="$(json_request POST /internal/mqtt/state "{\"mqtt_device_key\":\"${MQTT_KEY}\",\"battery_percent\":91,\"signal_percent\":88,\"volume_percent\":33,\"brightness_percent\":44,\"color_temp_percent\":55}")"
assert_ok "$state" "04 mqtt state"
snapshot="$(get_request "/api/mojing/devices/${DEVICE_ID}/snapshot" "$OWNER_TOKEN")"
assert_ok "$snapshot" "04 app snapshot"

command="$(json_request POST "/api/mojing/devices/${DEVICE_ID}/commands" '{"command":"volume_set","data":{"percentage":37}}' "$OWNER_TOKEN")"
assert_ok "$command" "05 command accepted"
COMMAND_ID="$(extract "$command" '.data.command_id')"
COMMAND_TOPIC="$(extract "$command" '.data.downlink.topic')"
COMMAND_CMD="$(extract "$command" '.data.downlink.payload.cmd')"
if [[ "$COMMAND_TOPIC" != "\$iot/${MQTT_KEY}/user/command" || "$COMMAND_CMD" != "volume_set" ]]; then
  echo "FAIL 05 downlink contract: ${command}" >&2
  exit 1
fi
echo "OK 05 old mqtt downlink contract"
command_response="$(json_request POST /internal/mqtt/command-responses "{\"mqtt_device_key\":\"${MQTT_KEY}\",\"command_id\":\"${COMMAND_ID}\",\"command\":\"volume_set\",\"status\":\"success\",\"message\":\"volume set\",\"result\":{\"current_volume\":37},\"timestamp\":$(($(date +%s) * 1000))}")"
assert_ok "$command_response" "05 command response"
duplicate_response="$(json_request POST /internal/mqtt/command-responses "{\"mqtt_device_key\":\"${MQTT_KEY}\",\"command_id\":\"${COMMAND_ID}\",\"command\":\"volume_set\",\"status\":\"success\",\"message\":\"duplicate ack\",\"result\":{\"current_volume\":37},\"timestamp\":$(($(date +%s) * 1000))}")"
assert_ok "$duplicate_response" "05 duplicate ack idempotent"
duplicate_flag="$(extract "$duplicate_response" '.data.duplicate')"
if [[ "$duplicate_flag" != "true" ]]; then
  echo "FAIL 05 duplicate ack flag: ${duplicate_response}" >&2
  exit 1
fi
command_status="$(get_request "/api/mojing/devices/${DEVICE_ID}/commands/${COMMAND_ID}" "$OWNER_TOKEN")"
assert_ok "$command_status" "05 command status query"
invalid_command="$(json_request POST "/api/mojing/devices/${DEVICE_ID}/commands" '{"command":"bad_cmd","data":{}}' "$OWNER_TOKEN")"
assert_code "$invalid_command" "DEVICE_COMMAND_INVALID" "05 invalid command"
unauthorized_command="$(json_request POST "/api/mojing/devices/${DEVICE_ID}/commands" '{"command":"volume_set","data":{"percentage":1}}' "$EMAIL_TOKEN")"
assert_code "$unauthorized_command" "DEVICE_NOT_BOUND" "05 command permission"
missing_command_id_response="$(json_request POST /internal/mqtt/command-responses "{\"mqtt_device_key\":\"${MQTT_KEY}\",\"command\":\"volume_set\",\"status\":\"success\",\"result\":{}}")"
assert_code "$missing_command_id_response" "DEVICE_COMMAND_RESPONSE_INVALID" "05 response without command_id"
failed_command="$(json_request POST "/api/mojing/devices/${DEVICE_ID}/commands" '{"command":"volume_set","data":{"percentage":38}}' "$OWNER_TOKEN")"
assert_ok "$failed_command" "05 failed command accepted"
FAILED_COMMAND_ID="$(extract "$failed_command" '.data.command_id')"
failed_response="$(json_request POST /internal/mqtt/command-responses "{\"mqtt_device_key\":\"${MQTT_KEY}\",\"command_id\":\"${FAILED_COMMAND_ID}\",\"command\":\"volume_set\",\"status\":\"failed\",\"message\":\"hardware rejected\",\"result\":{},\"timestamp\":$(($(date +%s) * 1000))}")"
assert_ok "$failed_response" "05 failed ack mapped"
failed_status="$(extract "$failed_response" '.data.status')"
if [[ "$failed_status" != "ack_failed" ]]; then
  echo "FAIL 05 failed ack status: ${failed_response}" >&2
  exit 1
fi
timeout_command="$(json_request POST "/api/mojing/devices/${DEVICE_ID}/commands" '{"command":"volume_set","data":{"percentage":39}}' "$OWNER_TOKEN")"
assert_ok "$timeout_command" "05 timeout command accepted"
TIMEOUT_COMMAND_ID="$(extract "$timeout_command" '.data.command_id')"
timeout_response="$(json_request POST "/internal/commands/${TIMEOUT_COMMAND_ID}/timeout" '{}')"
assert_ok "$timeout_response" "05 timeout mapped"

media="$(json_request POST /api/mojing/media/assets "{\"device_id\":\"${DEVICE_ID}\",\"source_type\":\"app_upload\",\"media_type\":\"image\",\"object_key\":\"acceptance/${RUN_ID}/face.jpg\",\"mime_type\":\"image/jpeg\",\"byte_size\":1024}" "$OWNER_TOKEN")"
assert_ok "$media" "06 media create"
MEDIA_ID="$(extract "$media" '.data.asset.asset_id')"
MEDIA_URL="$(extract "$media" '.data.stable_url')"
UPLOAD_URL="$(extract "$media" '.data.upload_url')"
if [[ "$MEDIA_URL" == "$UPLOAD_URL" || "$MEDIA_URL" != */media/assets/* ]]; then
  echo "FAIL 06 stable/upload URL separation: ${media}" >&2
  exit 1
fi
media_get="$(get_request "/api/mojing/media/assets/${MEDIA_ID}" "$OWNER_TOKEN")"
assert_ok "$media_get" "06 media owner read"

agent_capture="$(json_request POST /internal/agent/device-commands "{\"device_id\":\"${DEVICE_ID}\",\"command\":\"capture_photo\",\"trace_id\":\"trace-${RUN_ID}\",\"session_key\":\"agent-session-${RUN_ID}\",\"params\":{\"quality\":\"high\"}}")"
assert_ok "$agent_capture" "07 agent capture accepted"
AGENT_COMMAND_ID="$(extract "$agent_capture" '.data.command_id')"
PHOTO_ID="$(extract "$agent_capture" '.data.photo_id')"
agent_hw_response="$(json_request POST /internal/mqtt/command-responses "{\"mqtt_device_key\":\"${MQTT_KEY}\",\"command_id\":\"${AGENT_COMMAND_ID}\",\"command\":\"capture_photo\",\"status\":\"success\",\"message\":\"photo uploaded\",\"result\":{\"photo_id\":\"${PHOTO_ID}\",\"object_key\":\"hardware/${RUN_ID}/${PHOTO_ID}.jpg\",\"photo_url\":\"https://object-storage.example/${PHOTO_ID}.jpg\"},\"timestamp\":$(($(date +%s) * 1000))}")"
assert_ok "$agent_hw_response" "07 hardware photo response"
PHOTO_READY_URL="$(extract "$agent_hw_response" '.data.photo_ready.photo_url')"
if [[ "$PHOTO_READY_URL" != */media/assets/* ]]; then
  echo "FAIL 07 photo_ready stable URL: ${agent_hw_response}" >&2
  exit 1
fi
public_photo="$(curl -sS "$PHOTO_READY_URL")"
assert_ok "$public_photo" "07 public stable photo URL"

unbind_device="$(json_request DELETE "/api/mojing/devices/${DEVICE_ID}/bind" '{}' "$OWNER_TOKEN")"
assert_ok "$unbind_device" "03 unbind and user_unbind compensation"

echo "DB evidence:"
PGPASSWORD="$DB_PASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -v ON_ERROR_STOP=1 \
  -c "select '${RUN_ID}' as run_id, '${OWNER_USER_ID}' as owner_user_id, '${DEVICE_ID}' as device_id;" \
  -c "select command_id, command_name, status, mqtt_topic, mqtt_qos, result_ready, result_asset_id is not null as has_result_asset from backend.device_commands where command_id in ('${COMMAND_ID}','${AGENT_COMMAND_ID}') order by created_at;" \
  -c "select id, media_type, source_type, object_key, media_url from backend.media_assets where id in ('${MEDIA_ID}', (select result_asset_id from backend.device_commands where command_id='${AGENT_COMMAND_ID}')) order by created_at;"

cat <<REPORT
ACCEPTANCE_01_07_REAL_OK
run_id=${RUN_ID}
base_url=${BASE_URL}
owner_user_id=${OWNER_USER_ID}
device_id=${DEVICE_ID}
mqtt_key=${MQTT_KEY}
app_command_id=${COMMAND_ID}
agent_command_id=${AGENT_COMMAND_ID}
photo_ready_url=${PHOTO_READY_URL}
REPORT
