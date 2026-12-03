"""Device command tool for Mojing hardware control."""

from __future__ import annotations

import json
import logging
import uuid
from typing import TYPE_CHECKING, Any

try:
    from loguru import logger
except ImportError:  # pragma: no cover - local fallback for minimal test environments
    class _FallbackLogger:
        _logger = logging.getLogger(__name__)

        def info(self, message: str, *args: Any) -> None:
            self._logger.info(message.format(*args))

        def warning(self, message: str, *args: Any) -> None:
            self._logger.warning(message.format(*args))

    logger = _FallbackLogger()

from simpleclaw.core.messages import MediaRef
from simpleclaw.tools.base import Tool, ToolResult

from Mojing.storage.image_repo import normalize_image_ref

if TYPE_CHECKING:
    from Mojing.storage.action_usage_repo import ActionUsageRepository
    from Mojing.storage.image_repo import ImageRepository


_CAPTURE_USAGE_ACTION_KEY = "device.capture_photo"
SUPPORTED_COMMANDS = frozenset(
    {
        "volume_up",
        "volume_down",
        "volume_set",
        "capture_photo",
        "light_color_temp",
        "light_brightness_up",
        "light_brightness_down",
        "light_brightness_set",
        "light_preset_mode",
        "set_idle_timeout",
        "leaveRoom",
    }
)

_COLOR_TEMP_MODES = frozenset({"cool", "warm", "mixed"})
_LIGHT_PRESET_MODES = frozenset(
    {
        "commute",
        "energetic",
        "dating",
        "streaming",
        "skincare",
        "banquet",
        "makeup_removal",
        "reading",
    }
)


class DeviceCommandTool(Tool):
    """向魔镜设备发送硬件控制指令。"""

    name = "device_command"
    description = (
        "向魔镜设备发送硬件控制指令（音量、灯光、空闲倒计时、拍照、退出 RTC 房间）。"
        "只提供 command 和可选 params；不要填写 device_id。"
        "params 必须严格使用 MQTT 契约字段："
        "volume_set → {\"percentage\":0-100}；"
        "light_brightness_set → {\"percentage\":0-100}（0=关灯）；"
        "light_color_temp → {\"mode\":\"cool|warm|mixed\"} 或 {\"percentage\":0-100}，二选一；"
        "light_preset_mode → {\"mode\":\"commute|energetic|dating|streaming|skincare|banquet|makeup_removal|reading\"}；"
        "用户要通勤光、元气光、约会光、直播光、护肤光、晚宴/晚艳光、卸妆光、阅读光时，"
        "优先调用 light_preset_mode，不要用其他灯光替代，也不要拆成亮度+色温；"
        "volume_up/down、light_brightness_up/down → {\"step\":1-100}；"
        "capture_photo → {} 或 {\"quality\":\"low|medium|high\"}；"
        "set_idle_timeout → {\"minutes\":1-1440}；"
        "leaveRoom → {}，当前 RTC 房间由后端确定。"
    )
    parameters = {
        "type": "object",
        "properties": {
            "command": {
                "type": "string",
                "enum": sorted(SUPPORTED_COMMANDS),
                "description": (
                    "指令代码。标准值：volume_up、volume_down、volume_set、"
                    "light_brightness_up、light_brightness_down、light_brightness_set、"
                    "light_color_temp、light_preset_mode、set_idle_timeout、capture_photo、leaveRoom。"
                    "场景灯光必须用 light_preset_mode：通勤=commute，元气=energetic，"
                    "约会=dating，直播=streaming，护肤=skincare，晚宴/晚艳=banquet，"
                    "卸妆=makeup_removal，阅读=reading。"
                ),
            },
            "params": {
                "type": "object",
                "description": (
                    "可选参数，字段名必须与后端 MQTT 一致。"
                    "volume_set: percentage；light_brightness_set: percentage；"
                    "light_color_temp: mode(cool/warm/mixed)；"
                    "light_preset_mode: mode(commute/energetic/dating/streaming/skincare/banquet/makeup_removal/reading)；"
                    "set_idle_timeout: minutes；step 类: step；leaveRoom 不需要参数。"
                ),
            },
        },
        "required": ["command"],
    }
    needs_followup = True
    tool_category = "sync_write"

    def __init__(
        self,
        *,
        api_url: str,
        timeout_s: float = 10.0,
        image_repo: "ImageRepository | None" = None,
        action_usage_repo: "ActionUsageRepository | None" = None,
    ) -> None:
        self._api_url = api_url.strip()
        self._timeout_s = max(1.0, float(timeout_s))
        self._image_repo = image_repo
        self._action_usage_repo = action_usage_repo
        self._device_id: str | None = None
        self._session_key = ""
        self._tenant_key = ""
        self._origin_session_key: str | None = None
        self._message_id: str | None = None
        self._capture_photo_enabled = True

    def set_context(
        self,
        *,
        tenant_key: str = "",
        device_id: int | str | None = None,
        session_key: str = "",
        origin_session_key: str | None = None,
        message_id: str | None = None,
        capture_photo_enabled: bool = True,
        **_: Any,
    ) -> None:
        self._device_id = _normalize_device_id(device_id)
        self._tenant_key = str(tenant_key or "").strip()
        self._session_key = str(session_key or "").strip()
        self._origin_session_key = str(origin_session_key or "").strip() or None
        self._message_id = message_id
        self._capture_photo_enabled = bool(capture_photo_enabled)
        self._owner_user_id = str(_.get("owner_user_id") or "").strip() or None
        self._binding_id = str(_.get("binding_id") or "").strip() or None

    def validate_params(self, params: dict[str, Any]) -> list[str]:
        command = str(params.get("command") or "").strip()
        if not command:
            return ["command is required"]
        opt_params = params.get("params")
        if opt_params is not None and not isinstance(opt_params, dict):
            return ["params must be an object when provided"]
        normalized_command, normalized_params = normalize_device_command(command, opt_params)
        if normalized_command not in SUPPORTED_COMMANDS:
            return [f"unsupported command: {command}"]
        return _validate_command_params(normalized_command, normalized_params)

    async def execute(self, command: str = "", params: dict[str, Any] | None = None) -> ToolResult:
        command = str(command or "").strip()
        if not self._device_id:
            return _failure_result(
                "missing_device",
                "缺少设备信息，没法确认要控制哪台魔镜设备。",
                message_focus="没有拿到设备信息。请自然告诉用户这次没能找到设备，让她稍后再试。",
            )

        normalized_command, normalized_params = normalize_device_command(command, params)
        if normalized_command not in SUPPORTED_COMMANDS:
            return _failure_result(
                "unsupported_command",
                f"不支持的指令: {command}",
                message_focus="这次设备指令类型不支持。请用朋友口吻告诉用户没弄成，可以换种说法再试。",
            )
        validation_errors = _validate_command_params(normalized_command, normalized_params)
        if validation_errors:
            return _failure_result(
                "invalid_params",
                "；".join(validation_errors),
                message_focus="这次设备参数不符合要求，指令没有发出去。请自然告诉用户换一种说法再试。",
            )
        if normalized_command == "capture_photo" and not self._capture_photo_enabled:
            return _failure_result(
                "capture_photo_disabled",
                "当前内部回图轮不允许再次触发拍照。",
                message_focus="不要再次拍照。请只基于当前图片完成回应。",
            )

        command_id = f"agent_{uuid.uuid4().hex}"
        body: dict[str, Any] = {
            "device_id": self._device_id,
            "command_id": command_id,
            "command": normalized_command,
            "params": normalized_params,
            "session_key": self._session_key,
            "origin_session_key": self._origin_session_key or self._session_key,
        }

        logger.info(
            "device_command POST {} session_key={} message_id={} command_id={} command={} device_id={} params={}",
            self._api_url,
            self._session_key,
            self._message_id or "",
            command_id,
            normalized_command,
            self._device_id,
            normalized_params,
        )

        try:
            import httpx
        except ImportError:
            return _failure_result(
                "dependency_missing",
                "设备控制工具缺少 httpx 依赖。",
                message_focus="设备控制工具缺少运行依赖。请告诉用户这次设备指令没有真正发出去。",
            )

        try:
            async with httpx.AsyncClient(timeout=self._timeout_s) as client:
                response = await client.post(self._api_url, json=body)
        except httpx.TimeoutException:
            return _failure_result(
                "timeout",
                "设备控制服务请求超时。",
                message_focus="设备指令超时了。请告诉用户设备可能没及时响应，可以稍后再试。",
            )
        except httpx.RequestError as exc:
            logger.warning("device_command request failed: {}", exc)
            return _failure_result(
                "request_error",
                "无法连接到设备控制服务。",
                message_focus="这次没连上设备控制服务。请用轻松一点的语气告诉用户稍后再试。",
            )

        try:
            response.raise_for_status()
        except httpx.HTTPStatusError as exc:
            return _failure_result(
                "http_error",
                f"设备控制服务返回 HTTP {exc.response.status_code}。",
                message_focus="设备控制服务返回错误。请告诉用户这次指令没有成功，让她稍后再试。",
            )

        try:
            result = response.json()
        except json.JSONDecodeError:
            return _failure_result(
                "invalid_response",
                "设备控制服务响应不是有效 JSON。",
                message_focus="设备控制服务返回内容异常。请告诉用户这次没有确认执行成功。",
            )

        if not isinstance(result, dict) or result.get("code") != "OK":
            code = str(result.get("code") or "INVALID_RESPONSE") if isinstance(result, dict) else "INVALID_RESPONSE"
            message = str(result.get("message") or "设备控制服务返回异常。") if isinstance(result, dict) else "设备控制服务返回异常。"
            return _failure_result(
                "device_error",
                message,
                code=code,
                message_focus="设备指令没有执行成功。请用朋友口吻告诉用户，不要暴露技术细节。",
            )

        data = result.get("data")
        if not isinstance(data, dict):
            return _failure_result(
                "invalid_response",
                "设备控制服务没有返回指令结果。",
                message_focus="设备控制服务返回内容异常。请告诉用户这次没有确认执行成功。",
            )
        if normalized_command == "capture_photo":
            return await self._finalize_capture_result(
                _capture_photo_result(data, command=normalized_command, params=normalized_params)
            )

        status = str(data.get("status") or "").strip()
        if status != "ack_success":
            return _command_failure_result(data, command=normalized_command)
        return ToolResult(
            content=json.dumps(
                {
                    "ok": True,
                    "action": "executed",
                    "status": status,
                    "command_id": str(data.get("command_id") or command_id),
                    "command": normalized_command,
                    "params": normalized_params,
                    "message_focus": "设备已经确认执行成功。请用自然简短的话告诉用户已经弄好了。",
                },
                ensure_ascii=False,
            )
        )

    async def _finalize_capture_result(self, result: ToolResult) -> ToolResult:
        payload = _parse_result_object(result.content)
        if payload is None or str(payload.get("action") or "") != "photo_ready":
            return result

        image_ref = normalize_image_ref(str(payload.get("photo_url") or ""))
        if not image_ref:
            return result

        if self._image_repo is not None and self._tenant_key and self._session_key:
            try:
                job = await self._image_repo.create_job(
                    tenant_key=self._tenant_key,
                    session_key=self._session_key,
                    image_ref=image_ref,
                    message_id=self._message_id,
                    status="uploaded",
                    owner_user_id=self._owner_user_id,
                    binding_id=self._binding_id,
                )
                payload["image_job_id"] = str(job.get("job_id") or "") or None
                payload["image_registered"] = True
            except Exception as exc:
                payload["image_registered"] = False
                logger.warning(
                    "capture_photo image registration failed: tenant={} session={} err={}",
                    self._tenant_key,
                    self._session_key,
                    exc,
                )

        if self._action_usage_repo is not None and self._tenant_key:
            try:
                await self._action_usage_repo.incr_succeeded(
                    self._tenant_key,
                    _CAPTURE_USAGE_ACTION_KEY,
                )
            except Exception as exc:
                logger.warning(
                    "capture_photo usage increment failed: tenant={} err={}",
                    self._tenant_key,
                    exc,
                )

        result.content = json.dumps(payload, ensure_ascii=False)
        return result


def _capture_photo_result(
    data: dict[str, Any],
    *,
    command: str,
    params: dict[str, Any],
) -> ToolResult:
    command_id = str(data.get("command_id") or "").strip()
    status = str(data.get("status") or "").strip()
    photo_url = normalize_image_ref(str(data.get("photo_url") or ""))
    result_ready = bool(data.get("result_ready"))
    if status == "ack_success" and result_ready and photo_url:
        return ToolResult(
            content=json.dumps(
                {
                    "ok": True,
                    "action": "photo_ready",
                    "status": status,
                    "command_id": command_id,
                    "command": command,
                    "params": params,
                    "photo_url": photo_url,
                    "message_focus": (
                        "照片已经返回。不要再次调用 capture_photo；"
                        "请基于随工具结果返回的图片继续分析。"
                    ),
                },
                ensure_ascii=False,
            ),
            media=[
                MediaRef(
                    type="image",
                    url=photo_url,
                    media_id=command_id,
                    source="device_command.capture_photo",
                )
            ],
        )
    action = "photo_timeout" if status == "timeout" else "photo_failed"
    error = str(data.get("error_message") or data.get("error_code") or "图片没有成功返回")
    payload = {
        "ok": False,
        "action": action,
        "status": status or "invalid_response",
        "command_id": command_id,
        "command": command,
        "params": params,
        "error": error,
        "message_focus": (
            "拍照等待超时，图片没有返回。请自然告诉用户这张图片暂时没回来；不要再次调用 capture_photo。"
            if action == "photo_timeout"
            else "硬件没有成功完成拍照。请自然告诉用户这张没拍下来；不要再次调用 capture_photo。"
        ),
    }
    return ToolResult(content=json.dumps(payload, ensure_ascii=False), ok=False)


def _parse_result_object(content: str) -> dict[str, Any] | None:
    try:
        value = json.loads(content)
    except (TypeError, json.JSONDecodeError):
        return None
    return value if isinstance(value, dict) else None


def normalize_device_command(
    command: str,
    params: dict[str, Any] | None,
) -> tuple[str, dict[str, Any]]:
    """Normalize only the current HotGo MQTT command contract."""
    raw_command = str(command or "").strip()
    merged: dict[str, Any] = dict(params or {})
    merged = _coerce_numeric_fields(raw_command, merged)
    merged = _swap_hardware_voice_color_temp_mode(raw_command, merged)
    merged = _apply_command_defaults(raw_command, merged)
    return raw_command, merged


def _swap_hardware_voice_color_temp_mode(command: str, params: dict[str, Any]) -> dict[str, Any]:
    """硬件语音侧暖/冷光参数对调（仅 light_color_temp 的 mode）。

    固件自带 mode→percentage 解析表：warm=10、mixed=50、cool=100。
    硬件语音要求 warm→100、cool→10（mixed 不变），因此下发前把 warm↔cool 互换；
    percentage 为绝对值，不做任何处理。仅影响硬件语音（agent 工具）链路，
    APP 端走 app API 的 CreateDeviceCommand，不受影响。
    """
    if command != "light_color_temp" or "mode" not in params:
        return params
    out = dict(params)
    mode = str(out["mode"] or "").strip()
    if mode == "warm":
        out["mode"] = "cool"
    elif mode == "cool":
        out["mode"] = "warm"
    return out


def _coerce_numeric_fields(command: str, params: dict[str, Any]) -> dict[str, Any]:
    out = dict(params)
    if command in {"volume_set", "light_brightness_set", "light_color_temp"} and "percentage" in out:
        out["percentage"] = _coerce_int(out["percentage"])
    if command in {"volume_up", "volume_down", "light_brightness_up", "light_brightness_down"} and "step" in out:
        out["step"] = _coerce_int(out["step"])
    if command == "set_idle_timeout" and "minutes" in out:
        out["minutes"] = _coerce_int(out["minutes"])
    if command == "capture_photo" and "quality" in out:
        out["quality"] = str(out["quality"] or "").strip().lower()
    if command in {"light_color_temp", "light_preset_mode"} and "mode" in out:
        out["mode"] = str(out["mode"] or "").strip()
    return out


def _apply_command_defaults(command: str, params: dict[str, Any]) -> dict[str, Any]:
    out = dict(params)
    if command in {"volume_up", "volume_down", "light_brightness_up", "light_brightness_down"}:
        out.setdefault("step", 5)
    if command == "capture_photo":
        out.setdefault("quality", "medium")
    if command == "leaveRoom":
        out.setdefault("reason", "agent_user_request")
    return out


def _validate_command_params(command: str, params: dict[str, Any]) -> list[str]:
    if command in {"volume_up", "volume_down", "light_brightness_up", "light_brightness_down"}:
        return _validate_int_range(params, "step", 1, 100)
    if command in {"volume_set", "light_brightness_set"}:
        return _validate_int_range(params, "percentage", 0, 100)
    if command == "capture_photo":
        quality = str(params.get("quality") or "")
        return [] if quality in {"low", "medium", "high"} else ["quality must be low, medium, or high"]
    if command == "light_color_temp":
        has_mode = bool(str(params.get("mode") or "").strip())
        has_percentage = "percentage" in params
        if has_mode == has_percentage:
            return ["light_color_temp requires exactly one of mode or percentage"]
        if has_mode and str(params["mode"]) not in _COLOR_TEMP_MODES:
            return ["mode must be cool, warm, or mixed"]
        return _validate_int_range(params, "percentage", 0, 100) if has_percentage else []
    if command == "light_preset_mode":
        mode = str(params.get("mode") or "")
        return [] if mode in _LIGHT_PRESET_MODES else ["unsupported preset mode"]
    if command == "set_idle_timeout":
        return _validate_int_range(params, "minutes", 1, 1440)
    if command == "leaveRoom":
        return []
    return []


def _validate_int_range(params: dict[str, Any], key: str, low: int, high: int) -> list[str]:
    value = params.get(key)
    if isinstance(value, bool) or not isinstance(value, int) or value < low or value > high:
        return [f"{key} must be an integer between {low} and {high}"]
    return []


def _coerce_int(value: Any) -> Any:
    if isinstance(value, bool):
        return value
    try:
        number = int(value)
    except (TypeError, ValueError):
        return value
    return number


def _normalize_device_id(value: int | str | None) -> str | None:
    if value is None or str(value).strip() == "":
        return None
    return str(value).strip()


def _command_failure_result(data: dict[str, Any], *, command: str) -> ToolResult:
    status = str(data.get("status") or "invalid_response").strip()
    error = str(data.get("error_message") or data.get("error_code") or f"设备返回状态：{status}")
    return _failure_result(
        status,
        error,
        code=str(data.get("error_code") or "") or None,
        message_focus="设备没有确认执行成功。请如实告诉用户这次没弄成，不要暴露技术细节。",
        extra={"command_id": data.get("command_id"), "command": command},
    )


def _failure_result(
    status: str,
    error: str,
    *,
    message_focus: str,
    code: str | None = None,
    extra: dict[str, Any] | None = None,
) -> ToolResult:
    payload: dict[str, Any] = {
        "ok": False,
        "action": "error",
        "status": status,
        "error": error,
        "message_focus": message_focus,
    }
    if code is not None:
        payload["code"] = code
    if extra:
        payload.update(extra)
    return ToolResult(content=json.dumps(payload, ensure_ascii=False), ok=False)
