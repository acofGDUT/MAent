"""Helpers for passing image-analysis profile context to downstream tools."""

from __future__ import annotations

from datetime import date, datetime
import json
from typing import Any

from loguru import logger

from Mojing.runtime.task_types import MojingTaskType


async def resolve_latest_skin_profile_context(
    *,
    tenant_key: str,
    runtime_task_repo: Any | None,
    skin_profile_repo: Any | None,
    source_task_id: str = "",
) -> dict[str, Any]:
    """Resolve the latest completed image-analysis profile for SkinDiary input."""
    tenant_key = _text(tenant_key)
    if not tenant_key or runtime_task_repo is None or skin_profile_repo is None:
        return {}

    task = await _resolve_image_analysis_task(
        tenant_key=tenant_key,
        runtime_task_repo=runtime_task_repo,
        source_task_id=source_task_id,
    )
    if task is None:
        return {}

    profile = await _fetch_profile_for_task(
        tenant_key=tenant_key,
        skin_profile_repo=skin_profile_repo,
        task=task,
        source_task_id=source_task_id,
    )
    context = skin_profile_context_from_profile(profile)
    task_id = _text(_field(task, "task_id") or source_task_id)
    if context and task_id:
        context.setdefault("image_analysis_task_id", task_id)
    return context


def skin_profile_context_from_profile(profile: dict[str, Any] | None) -> dict[str, Any]:
    """Convert a SkinProcessor profile row into a stable SkinDiary context blob."""
    if not isinstance(profile, dict):
        return {}
    signals = _json_value(profile.get("signals_json"), default=[])
    return {
        "profile_id": _text(profile.get("profile_id")),
        "analysis_id": _text(profile.get("analysis_id")),
        "service_task_id": _text(profile.get("service_task_id")),
        "content_id": _text(profile.get("content_id")),
        "image_url": _text(profile.get("image_url")),
        "source_image_url": _text(profile.get("image_url")),
        "signals": signals if isinstance(signals, list) else [],
        "skin_attribute": _json_value(profile.get("skin_attribute_json"), default={}),
        "overall_state": profile.get("overall_state"),
        "advantages": _json_value(profile.get("advantages_json"), default=[]),
        "radar_dimensions": _json_value(profile.get("radar_dimensions_json"), default=[]),
        "created_at": _format_json_value(profile.get("created_at")),
        "updated_at": _format_json_value(profile.get("updated_at")),
    }


async def _resolve_image_analysis_task(
    *,
    tenant_key: str,
    runtime_task_repo: Any,
    source_task_id: str,
) -> Any | None:
    task_id = _text(source_task_id)
    if task_id and hasattr(runtime_task_repo, "get"):
        try:
            task = await runtime_task_repo.get(task_id)
        except Exception as exc:
            logger.warning("resolve skin profile context get task failed: task_id={} err={}", task_id, exc)
            task = None
        if task is not None:
            return task

    finder = getattr(runtime_task_repo, "find_latest_succeeded_task_for", None)
    if callable(finder):
        try:
            return await finder(tenant_key=tenant_key, task_type=MojingTaskType.IMAGE_ANALYSIS)
        except Exception as exc:
            logger.warning("resolve latest succeeded image analysis task failed: tenant={} err={}", tenant_key, exc)
    return None


async def _fetch_profile_for_task(
    *,
    tenant_key: str,
    skin_profile_repo: Any,
    task: Any,
    source_task_id: str,
) -> dict[str, Any] | None:
    payload = _payload(task)
    task_id = _text(source_task_id or payload.get("task_id") or _field(task, "task_id"))
    session_id = _text(
        payload.get("session_id")
        or payload.get("origin_session_key")
        or payload.get("session_key")
        or _field(task, "session_key")
    )
    message_id = _text(payload.get("message_id") or task_id)
    if not task_id or not session_id or not message_id:
        return None
    finder = getattr(skin_profile_repo, "find_profile_since", None)
    if not callable(finder):
        return None
    try:
        return await finder(
            tenant_key=tenant_key,
            since=_created_since(task),
            task_id=task_id,
            session_id=session_id,
            message_id=message_id,
        )
    except Exception as exc:
        logger.warning(
            "resolve skin profile context fetch profile failed: tenant={} task_id={} err={}",
            tenant_key,
            task_id,
            exc,
        )
        return None


def _payload(task: Any) -> dict[str, Any]:
    raw = _field(task, "payload") or _field(task, "input_json") or {}
    if isinstance(raw, dict):
        return raw
    try:
        parsed = json.loads(raw or "{}")
    except (TypeError, json.JSONDecodeError):
        return {}
    return parsed if isinstance(parsed, dict) else {}


def _created_since(task: Any) -> Any:
    return _field(task, "created_at") or _field(task, "updated_at") or "1970-01-01 00:00:00"


def _field(value: Any, key: str) -> Any:
    if isinstance(value, dict):
        return value.get(key)
    return getattr(value, key, None)


def _json_value(raw: Any, *, default: Any) -> Any:
    if raw is None:
        return default
    if isinstance(raw, (dict, list)):
        return raw
    try:
        return json.loads(raw)
    except (json.JSONDecodeError, TypeError):
        return default


def _format_json_value(value: Any) -> Any:
    if isinstance(value, (datetime, date)):
        return value.isoformat()
    return value


def _text(value: Any) -> str:
    return str(value or "").strip()
