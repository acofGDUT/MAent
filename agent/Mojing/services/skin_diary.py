"""HTTP client for the external SkinDiary service."""

from __future__ import annotations

from typing import Any

from loguru import logger


class SkinDiaryServiceClient:
    """Read SkinDiary-owned service contents through its public API."""

    def __init__(
        self,
        *,
        base_url: str,
        timeout_s: float = 5.0,
        transport: Any | None = None,
    ) -> None:
        self._base_url = str(base_url or "").strip().rstrip("/")
        self._timeout_s = max(1.0, float(timeout_s or 5.0))
        self._transport = transport

    @property
    def enabled(self) -> bool:
        return bool(self._base_url)

    async def get_service_contents_by_request(
        self,
        *,
        task_id: str,
        user_id: str,
        session_id: str,
        message_id: str,
    ) -> dict[str, Any]:
        if not self.enabled:
            return {"ok": False, "matched": False, "count": 0, "service_contents": [], "disabled": True}

        params = {
            "task_id": _required_text(task_id, "task_id"),
            "user_id": _required_text(user_id, "user_id"),
            "session_id": _required_text(session_id, "session_id"),
            "message_id": _required_text(message_id, "message_id"),
        }
        try:
            import httpx
        except ImportError:
            return _failure("dependency_missing", "httpx is required")

        try:
            client_kwargs: dict[str, Any] = {"timeout": self._timeout_s}
            if self._transport is not None:
                client_kwargs["transport"] = self._transport
            async with httpx.AsyncClient(**client_kwargs) as client:
                response = await client.get(f"{self._base_url}/service-contents/by-request", params=params)
                response.raise_for_status()
                payload = response.json()
        except httpx.TimeoutException:
            return _failure("timeout", "SkinDiary service query timed out")
        except httpx.HTTPStatusError as exc:
            return _failure("http_error", f"SkinDiary service returned HTTP {exc.response.status_code}")
        except httpx.RequestError as exc:
            logger.warning("SkinDiary service query failed: {}", exc)
            return _failure("request_error", "SkinDiary service query failed")
        except ValueError:
            return _failure("invalid_response", "SkinDiary service returned invalid JSON")

        if not isinstance(payload, dict):
            return _failure("invalid_response", "SkinDiary service response must be a JSON object")
        return payload

    async def get_latest_result_for_task(
        self,
        task: Any,
        *,
        tenant_key: str,
    ) -> dict[str, Any] | None:
        query = _service_query_from_task(task, tenant_key=tenant_key)
        if query is None:
            return None
        response = await self.get_service_contents_by_request(**query)
        if not response.get("ok"):
            return None
        return latest_result_from_service_contents(response.get("service_contents"))


def latest_result_from_service_contents(contents: Any) -> dict[str, Any] | None:
    if not isinstance(contents, list) or not contents:
        return None
    row = next(
        (
            item for item in contents
            if isinstance(item, dict)
            and _dict(item.get("content")).get("content_type") == "skin_diary"
        ),
        None,
    )
    if row is None:
        row = next((item for item in contents if isinstance(item, dict)), None)
    if not isinstance(row, dict):
        return None

    content = _dict(row.get("content"))
    data = _dict(row.get("data"))
    identity = _dict(row.get("identity"))
    timestamps = _dict(row.get("timestamps"))
    content_json = _dict(data.get("content_json"))
    display = _dict(content_json.get("display"))
    result_payload = _dict(content_json.get("result"))
    if not display:
        display = _dict(result_payload.get("display_result")) or result_payload

    return {
        "result_id": identity.get("id") or row.get("id") or "",
        "version": data.get("version") or "",
        "state": result_payload.get("state") or display.get("state") or content.get("state") or "",
        "summary": content.get("summary") or display.get("summary") or result_payload.get("summary") or "",
        "analyzed_at": result_payload.get("analyzed_at") or timestamps.get("created_at") or "",
        "diary_date": content.get("content_date") or result_payload.get("diary_date") or "",
        "diary_slot": content.get("content_slot") or result_payload.get("diary_slot") or "",
        "generation_reason": content.get("generation_reason") or result_payload.get("generation_reason") or "",
        "morning_steps": _list(display.get("morning_steps") or result_payload.get("morning_steps")),
        "evening_steps": _list(display.get("evening_steps") or result_payload.get("evening_steps")),
        "chips": _list(display.get("chips") or result_payload.get("chips")),
        "raw_service_content": row,
    }


def _service_query_from_task(task: Any, *, tenant_key: str) -> dict[str, str] | None:
    if task is None:
        return None
    payload = _task_payload(task)
    task_id = _task_text(task, "task_id")
    user_id = _task_text(task, "tenant_key") or _task_text(task, "user_id") or tenant_key
    session_id = (
        _text(payload.get("session_id"))
        or _text(payload.get("origin_session_key"))
        or _task_text(task, "session_key")
        or _text(payload.get("session_key"))
    )
    message_id = _text(payload.get("message_id")) or task_id
    if not task_id or not user_id or not session_id or not message_id:
        return None
    return {
        "task_id": task_id,
        "user_id": user_id,
        "session_id": session_id,
        "message_id": message_id,
    }


def _task_payload(task: Any) -> dict[str, Any]:
    value = _task_value(task, "payload")
    if not isinstance(value, dict):
        value = _task_value(task, "input_json")
    return value if isinstance(value, dict) else {}


def _task_text(task: Any, key: str) -> str:
    return _text(_task_value(task, key))


def _task_value(task: Any, key: str) -> Any:
    if isinstance(task, dict):
        return task.get(key)
    return getattr(task, key, None)


def _dict(value: Any) -> dict[str, Any]:
    return value if isinstance(value, dict) else {}


def _list(value: Any) -> list[dict]:
    return value if isinstance(value, list) else []


def _text(value: Any) -> str:
    return str(value or "").strip()


def _required_text(value: Any, field: str) -> str:
    text = str(value or "").strip()
    if not text:
        raise ValueError(f"{field} is required")
    return text


def _failure(status: str, error: str) -> dict[str, Any]:
    return {"ok": False, "matched": False, "count": 0, "service_contents": [], "status": status, "error": error}
