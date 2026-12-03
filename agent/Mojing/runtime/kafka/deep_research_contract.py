"""Agent-side contract for publishing deep_research.requested Kafka messages."""

from __future__ import annotations

from datetime import UTC, datetime
import inspect
from typing import Any
import uuid

from simpleclaw.runtime.task_protocol import TaskEnvelope, TaskExecutionResult
from Mojing.delivery.cards import async_status_card, task_card


DEEP_RESEARCH_TOPIC = "deep_research"
DEEP_RESEARCH_STATUSES = {"accepted", "progress", "completed", "failed", "cancelled"}


def utc_now() -> str:
    return datetime.now(UTC).isoformat().replace("+00:00", "Z")


def build_deep_research_requested_envelope(task: TaskEnvelope, *, timestamp: str | None = None) -> dict[str, Any]:
    """Build the Mojing Agent -> DeepResearch requested envelope."""
    payload = dict(task.payload or {})
    task_id = _required_text(task.task_id, "task_id")
    tenant_key = _required_text(payload.get("user_id") or payload.get("tenant_key") or task.tenant_key, "user_id")
    session_id = _required_text(
        payload.get("session_id")
        or payload.get("origin_session_key")
        or payload.get("session_key")
        or task.session_key,
        "session_id",
    )
    message_id = str(payload.get("message_id") or task_id).strip()
    user_query = _required_text(payload.get("user_query"), "user_query")
    user_md = _required_text(payload.get("user_md"), "user_md")
    source_image_url = _required_text(payload.get("source_image_url"), "source_image_url")
    image_analysis_task_id = _required_text(
        payload.get("image_analysis_task_id") or payload.get("source_task_id"),
        "image_analysis_task_id",
    )
    requested_at = timestamp or utc_now()

    requested_payload: dict[str, Any] = {
        "task_id": task_id,
        "user_id": tenant_key,
        "user_query": user_query,
        "user_md": user_md,
        "source_image_url": source_image_url,
        "image_analysis_task_id": image_analysis_task_id,
        "requested_at": requested_at,
        "requested_by": "mojing_agent",
        "task_type": "deep_report",
        "session_id": session_id,
        "source_session_id": session_id,
        "message_id": message_id,
        "source_message_id": message_id,
        "source": str(payload.get("source") or "agent_runtime"),
        "card": task_card(
            card_id=f"deep_report:task:{task_id}",
            source_kind="deep_report",
            title="深度报告",
            body="正在生成深度报告，完成后可在这里查看。",
            task_id=task_id,
            external_task_id=f"deep_research:{task_id}",
            status="active",
            progress_percent=0,
            retryable=True,
        ),
    }
    for optional_key in (
        "tenant_key",
        "origin_session_key",
        "extra",
        "response_language",
        "parent_handoff_task_id",
        "original_user_query",
        "trace_id",
    ):
        value = payload.get(optional_key)
        if value not in (None, ""):
            requested_payload[optional_key] = value

    return {
        "schema_version": "1.0",
        "msg_id": str(uuid.uuid4()),
        "task_id": task_id,
        "message_id": message_id,
        "idempotency_key": f"deep_research:{task_id}:deep_research.requested",
        "trace_id": _required_text(task.trace_id or payload.get("trace_id"), "trace_id"),
        "timestamp": requested_at,
        "producer": "mojing_agent",
        "event_type": "deep_research.requested",
        "user_id": tenant_key,
        "session_id": session_id,
        "payload": requested_payload,
    }


class DeepResearchRequestedSubmitter:
    def __init__(self, publisher: Any, *, topic: str = DEEP_RESEARCH_TOPIC) -> None:
        self.publisher = publisher
        self.topic = topic

    async def submit(self, task: TaskEnvelope) -> TaskExecutionResult:
        envelope = build_deep_research_requested_envelope(task)
        published = self.publisher.publish(envelope, topic=self.topic, key=envelope["task_id"])
        if inspect.isawaitable(published):
            published = await published
        details = dict(published) if isinstance(published, dict) else {}
        details.update(
            {
                "topic": self.topic,
                "event_type": envelope["event_type"],
                "idempotency_key": envelope["idempotency_key"],
                "trace_id": envelope["trace_id"],
                "msg_id": envelope["msg_id"],
                "external_job_id": f"deep_research:{envelope['payload']['task_id']}",
            }
        )
        return TaskExecutionResult.wait_external(
            summary="deep_research.requested published",
            details=details,
        )


class DeepResearchStatusConsumer:
    def __init__(self, runtime_task_repo: Any, *, status_handler: Any | None = None) -> None:
        self.runtime_task_repo = runtime_task_repo
        self.status_handler = status_handler
        self._processed_keys: set[str] = set()

    async def handle_envelope(self, envelope: dict[str, Any]) -> Any:
        event_type = _required_text(envelope.get("event_type"), "event_type")
        if not event_type.startswith("deep_research."):
            raise ValueError(f"unsupported deep_research event_type: {event_type}")
        if event_type == "deep_research.requested":
            return {"ignored": True, "reason": "request_event", "status": "requested"}
        status = event_type.removeprefix("deep_research.")
        if status not in DEEP_RESEARCH_STATUSES:
            raise ValueError(f"unsupported deep_research status: {status}")

        dedupe_key = str(envelope.get("idempotency_key") or envelope.get("msg_id") or "").strip()
        if dedupe_key and dedupe_key in self._processed_keys:
            return {"ignored": True, "reason": "duplicate", "status": status}
        if dedupe_key:
            self._processed_keys.add(dedupe_key)

        payload = dict(envelope.get("payload") or {})
        task_id = _required_text(payload.get("task_id") or envelope.get("task_id"), "task_id")
        external_task_id = str(payload.get("external_task_id") or payload.get("service_task_id") or "").strip() or None
        if payload.get("card") is None:
            payload["card"] = _status_card(payload, task_id=task_id, status=status, external_task_id=external_task_id or "")
        output_patch = {"deepResearch": _deep_research_output(envelope, payload, status)}

        if status == "accepted":
            return await self.runtime_task_repo.mark_wait_external(
                task_id,
                external_job_id=external_task_id,
                summary="deep research accepted",
                output_patch=output_patch,
            )
        if status == "progress":
            message = str(payload.get("message") or "deep research progress")
            return await self.runtime_task_repo.mark_progress(
                task_id,
                stage_code=str(payload.get("stage") or "progress"),
                progress_percent=_int(payload.get("progress_percent"), default=0),
                current_title=message,
                summary=message,
                stage_name=str(payload.get("stage") or "progress"),
                output_patch=output_patch,
            )
        if status == "completed":
            if self.status_handler is not None and hasattr(self.status_handler, "handle_completed"):
                return await self.status_handler.handle_completed(
                    envelope=envelope,
                    payload=payload,
                    output_patch=output_patch,
                )
            result_id = str(payload.get("business_ref_id") or payload.get("content_id") or "").strip()
            return await self.runtime_task_repo.mark_succeeded(
                task_id,
                summary=str(payload.get("result_summary") or "").strip() or "deep research completed",
                business_ref_type=str(payload.get("business_ref_type") or "deep_report_result"),
                business_ref_id=result_id or None,
                output_json=output_patch,
            )
        if status == "failed":
            error = f"{payload.get('error_code') or 'DEEP_RESEARCH_FAILED'}: {payload.get('message') or ''}".strip()
            if self.status_handler is not None and hasattr(self.status_handler, "handle_failed"):
                return await self.status_handler.handle_failed(
                    envelope=envelope,
                    payload=payload,
                    error=error,
                    output_patch=output_patch,
                )
            return await self.runtime_task_repo.mark_failed(
                task_id,
                error,
                summary=str(payload.get("message") or "").strip() or "deep research failed",
                output_patch=output_patch,
            )
        if status == "cancelled":
            if self.status_handler is not None and hasattr(self.status_handler, "handle_cancelled"):
                return await self.status_handler.handle_cancelled(
                    envelope=envelope,
                    payload=payload,
                    output_patch=output_patch,
                )
            return await self.runtime_task_repo.mark_cancelled(
                task_id,
                summary=str(payload.get("cancel_reason") or "").strip() or "deep research cancelled",
                output_patch=output_patch,
            )
        raise ValueError(f"unsupported deep_research status: {status}")


def _deep_research_output(envelope: dict[str, Any], payload: dict[str, Any], status: str) -> dict[str, Any]:
    output = {
        "status": status,
        "eventType": envelope.get("event_type"),
        "messageId": envelope.get("message_id"),
        "externalTaskId": payload.get("external_task_id") or payload.get("service_task_id"),
        "updatedAt": envelope.get("timestamp"),
    }
    for key in (
        "stage",
        "message",
        "progress_percent",
        "result_summary",
        "content_id",
        "business_ref_type",
        "business_ref_id",
        "error_code",
        "failure_stage",
        "retryable",
        "cancel_reason",
        "extra",
        "card",
    ):
        if key in payload:
            output[key] = payload[key]
    return output


def _status_card(payload: dict[str, Any], *, task_id: str, status: str, external_task_id: str) -> dict[str, Any]:
    return async_status_card(
        source_kind="deep_report",
        title="深度报告",
        task_id=task_id,
        status=status,
        body=str(payload.get("result_summary") or payload.get("message") or "").strip(),
        progress_percent=_int(payload.get("progress_percent"), default=0),
        stage=str(payload.get("stage") or "").strip(),
        external_task_id=external_task_id,
        result_id=str(payload.get("business_ref_id") or "").strip(),
        content_id=str(payload.get("content_id") or "").strip(),
        detail_url=str(payload.get("detail_url") or "").strip(),
        retryable=bool(payload.get("retryable", status != "cancelled")),
    )


def _required_text(value: Any, field: str) -> str:
    text = str(value or "").strip()
    if not text:
        raise ValueError(f"{field} is required")
    return text


def _int(value: Any, *, default: int = 0) -> int:
    try:
        return int(float(value))
    except (TypeError, ValueError):
        return default
