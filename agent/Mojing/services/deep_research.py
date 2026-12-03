"""HTTP client for the external DeepResearch service."""

from __future__ import annotations

import json
from typing import Any

from loguru import logger


class DeepResearchServiceClient:
    """Read DeepResearch-owned selected content through its public API."""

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

    async def get_service_content(
        self,
        *,
        task_id: str,
        user_id: str,
        session_id: str,
        message_id: str,
    ) -> dict[str, Any] | None:
        if not self.enabled:
            return None
        params = {
            "task_id": _required_text(task_id, "task_id"),
            "user_id": _required_text(user_id, "user_id"),
            "session_id": _required_text(session_id, "session_id"),
            "message_id": _required_text(message_id, "message_id"),
        }
        try:
            import httpx
        except ImportError:
            logger.warning("DeepResearch service query skipped: httpx is required")
            return None

        try:
            client_kwargs: dict[str, Any] = {"timeout": self._timeout_s}
            if self._transport is not None:
                client_kwargs["transport"] = self._transport
            async with httpx.AsyncClient(**client_kwargs) as client:
                response = await client.get(f"{self._base_url}/api/deep-report/selected-content", params=params)
                if response.status_code == 404:
                    return None
                response.raise_for_status()
                payload = response.json()
        except httpx.TimeoutException:
            logger.warning("DeepResearch service query timed out: task_id={}", task_id)
            return None
        except httpx.HTTPStatusError as exc:
            logger.warning("DeepResearch service query HTTP error: task_id={} status={}", task_id, exc.response.status_code)
            return None
        except httpx.RequestError as exc:
            logger.warning("DeepResearch service query failed: task_id={} err={}", task_id, exc)
            return None
        except ValueError:
            logger.warning("DeepResearch service returned invalid JSON: task_id={}", task_id)
            return None

        return payload if isinstance(payload, dict) else None


def compact_deep_research_content(payload: dict[str, Any] | None) -> dict[str, Any]:
    """Return a runtime-safe summary of DeepResearch selected content."""
    if not isinstance(payload, dict):
        return {}
    data = _dict(payload.get("data"))
    content_json = _dict(data.get("content_json") or payload.get("content_json"))
    summary = _selected_summary(content_json)

    compact: dict[str, Any] = {}
    for key, value in (
        ("report_id", payload.get("report_id")),
        ("content_id", payload.get("content_id")),
        ("status", payload.get("status")),
        ("summary", summary),
    ):
        if value not in (None, ""):
            compact[key] = value
    if content_json:
        compact["selected_content_json"] = content_json
        compact["selected_content_preview"] = json.dumps(content_json, ensure_ascii=False)[:5000]
    return compact


def _selected_summary(content_json: dict[str, Any]) -> str:
    overview = _dict(content_json.get("overview_json"))
    decode = _dict(content_json.get("decode_json"))
    secret = _dict(content_json.get("secret_json"))

    skin_attribute = _dict(overview.get("skinAttribute"))
    stage = _text(skin_attribute.get("stage") or skin_attribute.get("skinAgeStage"))
    tone = _text(skin_attribute.get("tone") or skin_attribute.get("skinTone"))
    skin_type = _text(skin_attribute.get("skinType") or skin_attribute.get("type"))

    signal_names: list[str] = []
    signals = decode.get("signals")
    if isinstance(signals, list):
        for item in signals[:5]:
            if isinstance(item, dict):
                name = _text(item.get("name") or item.get("label"))
                if name:
                    signal_names.append(name)

    parts: list[str] = []
    profile_bits = " / ".join(bit for bit in (stage, tone, skin_type) if bit)
    if profile_bits:
        parts.append(profile_bits)
    if signal_names:
        parts.append("重点信号：" + "、".join(signal_names))
    morning_title = _text(secret.get("morningTitle"))
    evening_title = _text(secret.get("eveningTitle"))
    if morning_title or evening_title:
        parts.append("包含晨间/晚间护理建议")
    return "；".join(parts)


def _dict(value: Any) -> dict[str, Any]:
    return value if isinstance(value, dict) else {}


def _text(value: Any) -> str:
    return str(value or "").strip()


def _required_text(value: Any, field: str) -> str:
    text = _text(value)
    if not text:
        raise ValueError(f"{field} is required")
    return text
