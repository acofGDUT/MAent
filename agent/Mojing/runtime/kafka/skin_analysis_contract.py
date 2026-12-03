"""Helpers for producing and consuming skin_analysis.* Kafka lifecycle messages.

Business code stays broker-free here. Kafka adapters pass decoded envelopes into
these public helpers, or publish envelopes produced by them.
"""

from __future__ import annotations

from datetime import UTC, datetime
import inspect
import json
from typing import Any
import uuid

from simpleclaw.runtime.task_protocol import TaskEnvelope, TaskExecutionResult


SKIN_ANALYSIS_STATUSES = {"accepted", "progress", "completed", "failed", "cancelled"}
TERMINAL_STATUSES = {"succeeded", "failed", "cancelled"}
SKIN_ANALYSIS_TOPIC = "skin_analysis"


def utc_now() -> str:
    return datetime.now(UTC).isoformat().replace("+00:00", "Z")


def build_skin_analysis_requested_envelope(task: TaskEnvelope, *, timestamp: str | None = None) -> dict[str, Any]:
    """Build the Agent -> SkinProcessor requested envelope from a RuntimeTask."""
    payload = dict(task.payload or {})
    tenant_key = _required_text(task.tenant_key or payload.get("tenant_key"), "tenant_key")
    session_id = _required_text(
        payload.get("session_id") or payload.get("origin_session_key") or task.session_key or payload.get("session_key"),
        "session_id",
    )
    message_id = _required_text(payload.get("message_id") or payload.get("job_id"), "message_id")
    image = _required_text(payload.get("image"), "image")
    requested_at = timestamp or utc_now()
    task_id = _required_text(task.task_id, "task_id")
    extra = {
        "tool_name": "analyze_image",
        "runtime_task_type": str(task.task_type),
        "job_id": str(payload.get("job_id") or ""),
        "input_source": str(payload.get("source") or "current_turn"),
    }
    if payload.get("extra") is not None:
        if not isinstance(payload["extra"], dict):
            raise ValueError("payload.extra must be a JSON object when present")
        extra.update(dict(payload["extra"]))

    requested_payload: dict[str, Any] = {
        "task_id": task_id,
        "message_id": message_id,
        "user_id": tenant_key,
        "session_id": session_id,
        "image": image,
        "query": str(payload.get("query") or ""),
        "source": str(payload.get("source") or "current_turn"),
        "requested_by": "mojing_agent",
        "requested_at": requested_at,
        "extra": {key: value for key, value in extra.items() if value not in ("", None)},
    }
    for optional_key in ("image_id", "job_id", "tenant_key", "origin_session_key", "agent_state"):
        value = payload.get(optional_key)
        if value not in (None, ""):
            requested_payload[optional_key] = value

    return {
        "schema_version": "1.0",
        "msg_id": str(uuid.uuid4()),
        "task_id": task_id,
        "message_id": message_id,
        "idempotency_key": f"skin_analysis:{task_id}:skin_analysis.requested",
        "trace_id": _required_text(task.trace_id, "trace_id"),
        "timestamp": requested_at,
        "producer": "mojing_agent",
        "event_type": "skin_analysis.requested",
        "user_id": tenant_key,
        "session_id": session_id,
        "payload": requested_payload,
    }


class SkinAnalysisRequestedSubmitter:
    def __init__(
        self,
        publisher: Any,
        *,
        topic: str = SKIN_ANALYSIS_TOPIC,
    ) -> None:
        self.publisher = publisher
        self.topic = topic

    async def submit(self, task: TaskEnvelope) -> TaskExecutionResult:
        envelope = build_skin_analysis_requested_envelope(task)
        published = self.publisher.publish(
            envelope,
            topic=self.topic,
            key=envelope["task_id"],
        )
        if inspect.isawaitable(published):
            published = await published
        details = _publish_details(published)
        details.update(
            {
                "topic": self.topic,
                "event_type": envelope["event_type"],
                "idempotency_key": envelope["idempotency_key"],
                "trace_id": envelope["trace_id"],
                "msg_id": envelope["msg_id"],
                "external_job_id": f"skinprocessor:{envelope['payload']['message_id']}",
            }
        )
        return TaskExecutionResult.wait_external(
            summary="skin_analysis.requested published",
            details=details,
        )


def normalize_skin_analysis_status_payload(payload: dict[str, Any]) -> dict[str, Any]:
    status = str(payload.get("status") or "").strip()
    if status not in SKIN_ANALYSIS_STATUSES:
        raise ValueError(f"unsupported skin_analysis status: {status or '<missing>'}")
    if not str(payload.get("task_id") or "").strip():
        raise ValueError("task_id is required")
    extra = payload.get("extra")
    if extra is not None and not isinstance(extra, dict):
        raise ValueError("extra must be a JSON object when present")

    if status == "progress":
        _validate_progress(payload)

    normalized = dict(payload)
    if extra is not None:
        normalized["extra"] = dict(extra)
    return normalized


def build_runtime_task_progress_update(payload: dict[str, Any]) -> dict[str, Any]:
    normalized = normalize_skin_analysis_status_payload(payload)
    if normalized["status"] != "progress":
        raise ValueError("only progress payloads can build RuntimeTask progress updates")

    percent = int(normalized["progress_percent"])
    skin_analysis = {
        "status": "progress",
        "stage": str(normalized["stage"]).strip(),
        "progressPercent": percent,
        "message": str(normalized["message"]).strip(),
        "updatedAt": str(normalized["updated_at"]).strip(),
    }
    optional_field_map = {
        "external_task_id": "externalTaskId",
        "message_id": "messageId",
        "sequence": "sequence",
        "extra": "extra",
    }
    for source_key, output_key in optional_field_map.items():
        if source_key in normalized:
            value = normalized[source_key]
            skin_analysis[output_key] = dict(value) if source_key == "extra" else value

    return {
        "task": str(normalized["task_id"]).strip(),
        "kwargs": {
            "stage_code": skin_analysis["stage"],
            "progress_percent": percent,
            "current_title": skin_analysis["message"],
            "summary": skin_analysis["message"],
            "stage_name": skin_analysis["stage"],
            "output_patch": {"skinAnalysis": skin_analysis},
        },
    }


async def apply_skin_analysis_status_to_runtime_task(runtime_task_repo: Any, payload: dict[str, Any]) -> Any:
    normalized = normalize_skin_analysis_status_payload(payload)
    if normalized["status"] != "progress":
        raise ValueError("only progress RuntimeTask updates are supported in this issue")

    update = build_runtime_task_progress_update(normalized)
    return await runtime_task_repo.mark_progress(update["task"], **update["kwargs"])


class SkinAnalysisStatusConsumer:
    def __init__(self, runtime_task_repo: Any, *, status_handler: Any | None = None) -> None:
        self.runtime_task_repo = runtime_task_repo
        self.status_handler = status_handler
        self._processed_keys: set[str] = set()

    async def handle_envelope(self, envelope: dict[str, Any]) -> Any:
        if str(envelope.get("event_type") or "") == "skin_analysis.requested":
            return {"ignored": True, "reason": "request_event", "status": "requested"}
        event_type = _validate_status_envelope(envelope)
        status = event_type.removeprefix("skin_analysis.")
        dedupe_key = str(envelope.get("idempotency_key") or envelope["msg_id"])
        if dedupe_key in self._processed_keys:
            return {"ignored": True, "reason": "duplicate", "status": status}
        self._processed_keys.add(dedupe_key)

        payload = normalize_skin_analysis_status_payload(
            {
                "task_id": envelope.get("task_id"),
                "message_id": envelope.get("message_id"),
                **envelope["payload"],
                "status": status,
            }
        )
        task_id = str(payload["task_id"]).strip()
        current = await self.runtime_task_repo.get(task_id)
        if _is_terminal(current):
            return {"ignored": True, "reason": "terminal_task", "status": status}
        if _skin_analysis_status(current) == "completed" and status != "completed":
            return {"ignored": True, "reason": "skin_analysis_completed", "status": status}
        if status == "accepted":
            return await self.runtime_task_repo.mark_wait_external(
                task_id,
                external_job_id=str(payload.get("external_task_id") or "").strip() or None,
                summary="skin analysis accepted",
                output_patch=_skin_analysis_output(payload),
            )
        if status == "progress":
            return await apply_skin_analysis_status_to_runtime_task(self.runtime_task_repo, payload)
        if status == "completed":
            updated = await self.runtime_task_repo.mark_wait_external(
                task_id,
                external_job_id=str(payload.get("external_task_id") or "").strip() or None,
                summary=str(payload.get("result_summary") or "").strip() or "skin analysis completed; waiting for profile sync",
                output_patch=_skin_analysis_output(payload),
            )
            if self.status_handler is not None and hasattr(self.status_handler, "handle_completed"):
                return await self.status_handler.handle_completed(
                    envelope=envelope,
                    payload=payload,
                    runtime_task=updated,
                )
            return updated
        if status == "failed":
            error = f"{payload.get('error_code')}: {payload.get('message')}"
            if self.status_handler is not None and hasattr(self.status_handler, "handle_failed"):
                return await self.status_handler.handle_failed(
                    envelope=envelope,
                    payload=payload,
                    error=error,
                )
            return await self.runtime_task_repo.mark_failed(
                task_id,
                error,
                summary=str(payload.get("message") or "").strip() or None,
                output_patch=_skin_analysis_output(payload),
            )
        if status == "cancelled":
            if self.status_handler is not None and hasattr(self.status_handler, "handle_cancelled"):
                return await self.status_handler.handle_cancelled(
                    envelope=envelope,
                    payload=payload,
                )
            return await self.runtime_task_repo.mark_cancelled(
                task_id,
                summary=str(payload.get("cancel_reason") or "").strip() or None,
                output_patch=_skin_analysis_output(payload),
            )
        raise ValueError(f"unsupported RuntimeTask status update in this issue: {status}")


def _validate_progress(payload: dict[str, Any]) -> None:
    required = {"stage", "progress_percent", "message", "updated_at"}
    missing = sorted(key for key in required if payload.get(key) in (None, ""))
    if missing:
        raise ValueError(f"missing progress fields: {', '.join(missing)}")
    percent = int(payload["progress_percent"])
    if percent < 0 or percent > 100:
        raise ValueError("progress_percent must be between 0 and 100")
    if "state" in payload:
        raise ValueError("progress payload must not use public state")


def _validate_status_envelope(envelope: dict[str, Any]) -> str:
    required = {"schema_version", "msg_id", "task_id", "idempotency_key", "trace_id", "timestamp", "producer", "event_type", "user_id", "payload"}
    missing = sorted(key for key in required if not envelope.get(key))
    if missing:
        raise ValueError(f"missing envelope fields: {', '.join(missing)}")
    if envelope["schema_version"] != "1.0":
        raise ValueError(f"unsupported schema_version: {envelope['schema_version']}")
    event_type = str(envelope["event_type"])
    if not event_type.startswith("skin_analysis."):
        raise ValueError(f"unsupported event_type: {event_type}")
    status = event_type.removeprefix("skin_analysis.")
    if status not in SKIN_ANALYSIS_STATUSES:
        raise ValueError(f"unsupported skin_analysis status: {status}")
    if not isinstance(envelope["payload"], dict):
        raise ValueError("payload must be a JSON object")
    return event_type


def _is_terminal(row: Any) -> bool:
    if isinstance(row, dict):
        status = row.get("status")
    else:
        status = getattr(row, "status", None)
    return str(status or "").strip() in TERMINAL_STATUSES


def _skin_analysis_status(row: Any) -> str:
    if row is None:
        return ""
    output = row.get("output_json") if isinstance(row, dict) else getattr(row, "output_json", None)
    if isinstance(output, str):
        try:
            output = json.loads(output)
        except Exception:
            return ""
    if not isinstance(output, dict):
        return ""
    skin_analysis = output.get("skinAnalysis")
    if not isinstance(skin_analysis, dict):
        return ""
    return str(skin_analysis.get("status") or "").strip()


def _skin_analysis_output(payload: dict[str, Any]) -> dict[str, Any]:
    output = {
        "status": payload["status"],
        "taskId": payload["task_id"],
    }
    field_map = {
        "external_task_id": "externalTaskId",
        "message_id": "messageId",
        "accepted_at": "acceptedAt",
        "stage": "stage",
        "progress_percent": "progressPercent",
        "message": "message",
        "sequence": "sequence",
        "updated_at": "updatedAt",
        "completed_at": "completedAt",
        "business_ref_type": "businessRefType",
        "business_ref_id": "businessRefId",
        "result_summary": "resultSummary",
        "detail_url": "detailUrl",
        "trace_path": "tracePath",
        "failed_at": "failedAt",
        "error_code": "errorCode",
        "retryable": "retryable",
        "failure_stage": "failureStage",
        "cancelled_at": "cancelledAt",
        "cancel_reason": "cancelReason",
        "extra": "extra",
    }
    for source_key, output_key in field_map.items():
        if source_key in payload:
            value = payload[source_key]
            output[output_key] = dict(value) if source_key == "extra" and isinstance(value, dict) else value
    return {"skinAnalysis": output}


def _required_text(value: Any, field: str) -> str:
    text = str(value or "").strip()
    if not text:
        raise ValueError(f"{field} is required")
    return text


def _publish_details(value: Any) -> dict[str, Any]:
    if isinstance(value, dict):
        return dict(value)
    if value in (None, ""):
        return {}
    return {"broker_message_id": str(value)}
