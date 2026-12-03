"""Runtime task protocol helpers shared by PostgreSQL storage."""

from __future__ import annotations

from datetime import datetime
import json
from typing import Any

from simpleclaw.runtime.task_protocol import RuntimeTaskRecord, TaskEnvelope


WAIT_EXTERNAL_ALIASES = {
    "wait_external",
    "wait_external_owned",
    "triggered",
    "external",
    "waiting_external",
}


def task_id(task: TaskEnvelope | str) -> str:
    return task.task_id if isinstance(task, TaskEnvelope) else str(task)


def normalize_status(value: Any) -> str:
    status = str(value or "").strip().lower()
    if status in WAIT_EXTERNAL_ALIASES:
        return "wait_external"
    if status == "noop":
        return "succeeded"
    return status or "queued"


def initial_business_ref(task: TaskEnvelope) -> tuple[str | None, str | None]:
    payload = dict(task.payload or {})
    ref_type = optional_str(payload.get("business_ref_type"))
    ref_id = optional_str(payload.get("business_ref_id"))
    if ref_type or ref_id:
        return ref_type, ref_id
    if str(task.task_type or "").strip() == "image_analysis":
        job_id = optional_str(payload.get("job_id"))
        if job_id:
            return "image_analysis_job", job_id
    return None, None


def json_or_none(value: dict[str, Any] | None) -> str | None:
    if value is None:
        return None
    return json.dumps(value, ensure_ascii=False, default=str)


def claimed_by_host_patterns(hosts: list[str] | tuple[str, ...] | None) -> list[str]:
    patterns: list[str] = []
    for host in hosts or ():
        text = str(host or "").strip()
        if text:
            patterns.append(f"%:{text}:%")
    return patterns


def parse_json(value: Any) -> dict[str, Any]:
    if isinstance(value, dict):
        return value
    try:
        parsed = json.loads(value or "{}")
    except (TypeError, json.JSONDecodeError):
        return {}
    return parsed if isinstance(parsed, dict) else {}


def dict_from_item(item: dict[str, Any]) -> dict[str, Any]:
    out = dict(item)
    out["status"] = normalize_status(out.get("status"))
    out["payload"] = parse_json(out.pop("payload_json", None))
    out["output"] = parse_json(out.pop("output_json", None))
    for key in ("created_at", "updated_at", "completed_at"):
        value = out.get(key)
        if isinstance(value, datetime):
            out[key] = value.strftime("%Y-%m-%d %H:%M:%S")
    return out


def record_from_item(item: dict[str, Any]) -> RuntimeTaskRecord:
    data = dict_from_item(item)
    return RuntimeTaskRecord(
        task_id=str(data.get("task_id") or ""),
        task_type=str(data.get("task_type") or ""),
        status=normalize_status(data.get("status")),  # type: ignore[arg-type]
        tenant_key=optional_str(data.get("tenant_key")),
        session_key=optional_str(data.get("session_key")),
        trace_id=optional_str(data.get("trace_id")),
        tool_name=optional_str(data.get("tool_name")),
        queue_message_id=optional_str(data.get("queue_message_id")),
        external_job_id=optional_str(data.get("external_job_id")),
        business_ref_type=optional_str(data.get("business_ref_type")),
        business_ref_id=optional_str(data.get("business_ref_id")),
        summary=optional_str(data.get("summary")),
        error=optional_str(data.get("last_error")),
        input_json=dict(data.get("payload") or {}),
        output_json=dict(data.get("output") or {}) or None,
        created_at_ms=datetime_ms(data.get("created_at")),
        updated_at_ms=datetime_ms(data.get("updated_at")),
    )


def datetime_ms(value: Any) -> int:
    if isinstance(value, datetime):
        return int(value.timestamp() * 1000)
    text = str(value or "").strip()
    if not text:
        return 0
    for fmt in ("%Y-%m-%d %H:%M:%S", "%Y-%m-%d %H:%M"):
        try:
            return int(datetime.strptime(text, fmt).timestamp() * 1000)
        except ValueError:
            continue
    return 0


def optional_str(value: Any) -> str | None:
    text = str(value or "").strip()
    return text or None
