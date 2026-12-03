"""Agent-side contract for publishing skin_diary.requested Kafka messages."""

from __future__ import annotations

from datetime import UTC, datetime
import inspect
from typing import Any
import uuid

from simpleclaw.runtime.task_protocol import TaskEnvelope, TaskExecutionResult
from Mojing.delivery.cards import async_status_card, task_card


SKIN_DIARY_TOPIC = "skin_diary"
SKIN_DIARY_STATUSES = {"accepted", "progress", "completed", "failed", "cancelled"}


def utc_now() -> str:
    return datetime.now(UTC).isoformat().replace("+00:00", "Z")


def build_skin_diary_requested_envelope(task: TaskEnvelope, *, timestamp: str | None = None) -> dict[str, Any]:
    """Build the Mojing Agent -> SkinDiaryTool requested envelope."""
    payload = dict(task.payload or {})
    tenant_key = _required_text(task.tenant_key or payload.get("tenant_key"), "tenant_key")
    session_id = _required_text(
        payload.get("session_id") or payload.get("origin_session_key") or task.session_key or payload.get("session_key"),
        "session_id",
    )
    task_id = _required_text(task.task_id, "task_id")
    message_id = str(payload.get("message_id") or task_id).strip()
    user_md = _required_text(payload.get("user_md") or payload.get("profile_md"), "user_md")
    requested_at = timestamp or utc_now()
    context = dict(payload.get("context") or {})
    for key in ("skin_profile", "image_analysis", "weather", "cabinet", "crop", "recent_messages"):
        if key in payload and key not in context:
            context[key] = payload[key]

    requested_payload: dict[str, Any] = {
        "task_id": task_id,
        "message_id": message_id,
        "user_id": tenant_key,
        "session_id": session_id,
        "requested_by": "mojing_agent",
        "requested_at": requested_at,
        "user_md": user_md,
        "context": context,
        "source": str(payload.get("source") or "agent_runtime"),
        "card": task_card(
            card_id=f"skin_diary:task:{task_id}",
            source_kind="skin_diary",
            title="肌肤日记",
            body="正在生成肌肤日记，完成后可在这里查看。",
            task_id=task_id,
            external_task_id=f"skin_diary:{task_id}",
            status="active",
            progress_percent=0,
            retryable=True,
        ),
    }
    for optional_key in ("query", "user_request", "diary_date", "diary_slot", "tenant_key", "origin_session_key"):
        value = payload.get(optional_key)
        if value not in (None, ""):
            requested_payload[optional_key] = value
    if payload.get("extra") is not None:
        if not isinstance(payload["extra"], dict):
            raise ValueError("payload.extra must be a JSON object when present")
        requested_payload["extra"] = dict(payload["extra"])

    return {
        "schema_version": "1.0",
        "msg_id": str(uuid.uuid4()),
        "task_id": task_id,
        "message_id": message_id,
        "idempotency_key": f"skin_diary:{task_id}:skin_diary.requested",
        "trace_id": _required_text(task.trace_id, "trace_id"),
        "timestamp": requested_at,
        "producer": "mojing_agent",
        "event_type": "skin_diary.requested",
        "user_id": tenant_key,
        "session_id": session_id,
        "payload": requested_payload,
    }


class SkinDiaryRequestedSubmitter:
    def __init__(
        self,
        publisher: Any,
        *,
        topic: str = SKIN_DIARY_TOPIC,
    ) -> None:
        self.publisher = publisher
        self.topic = topic

    async def submit(self, task: TaskEnvelope) -> TaskExecutionResult:
        envelope = build_skin_diary_requested_envelope(task)
        published = self.publisher.publish(
            envelope,
            topic=self.topic,
            key=envelope["task_id"],
        )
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
                "external_job_id": f"skin_diary:{envelope['payload']['task_id']}",
            }
        )
        return TaskExecutionResult.wait_external(
            summary="skin_diary.requested published",
            details=details,
        )


class SkinDiaryStatusConsumer:
    def __init__(self, runtime_task_repo: Any, *, status_handler: Any | None = None) -> None:
        self.runtime_task_repo = runtime_task_repo
        self.status_handler = status_handler
        self._processed_keys: set[str] = set()

    async def handle_envelope(self, envelope: dict[str, Any]) -> Any:
        event_type = _required_text(envelope.get("event_type"), "event_type")
        if not event_type.startswith("skin_diary."):
            raise ValueError(f"unsupported skin_diary event_type: {event_type}")
        if event_type == "skin_diary.requested":
            return {"ignored": True, "reason": "request_event", "status": "requested"}
        status = event_type.removeprefix("skin_diary.")
        if status not in SKIN_DIARY_STATUSES:
            raise ValueError(f"unsupported skin_diary status: {status}")

        dedupe_key = str(envelope.get("idempotency_key") or envelope.get("msg_id") or "").strip()
        if dedupe_key and dedupe_key in self._processed_keys:
            return {"ignored": True, "reason": "duplicate", "status": status}
        if dedupe_key:
            self._processed_keys.add(dedupe_key)

        payload = dict(envelope.get("payload") or {})
        task_id = _required_text(payload.get("task_id") or envelope.get("task_id"), "task_id")
        external_task_id = str(payload.get("external_task_id") or "").strip() or None
        if payload.get("card") is None:
            payload["card"] = async_status_card(
                source_kind="skin_diary",
                title="肌肤日记",
                task_id=task_id,
                status=status,
                body=str(payload.get("result_summary") or payload.get("message") or "").strip(),
                progress_percent=_int(payload.get("progress_percent"), default=0),
                stage=str(payload.get("stage") or "").strip(),
                external_task_id=external_task_id or "",
                result_id=str(payload.get("business_ref_id") or "").strip(),
                content_id=str(payload.get("content_id") or "").strip(),
                detail_url=str(payload.get("detail_url") or "").strip(),
                retryable=bool(payload.get("retryable", status != "cancelled")),
            )
        output_patch = {"skinDiary": _skin_diary_output(envelope, payload, status)}

        if status == "accepted":
            return await self.runtime_task_repo.mark_wait_external(
                task_id,
                external_job_id=external_task_id,
                summary="skin diary accepted",
                output_patch=output_patch,
            )
        if status == "progress":
            return await self.runtime_task_repo.mark_progress(
                task_id,
                stage_code=str(payload.get("stage") or "progress"),
                progress_percent=_int(payload.get("progress_percent"), default=0),
                current_title=str(payload.get("message") or "skin diary progress"),
                summary=str(payload.get("message") or "skin diary progress"),
                stage_name=str(payload.get("stage") or "progress"),
                output_patch=output_patch,
            )
        if status == "completed":
            result_id = str(payload.get("business_ref_id") or "").strip()
            if self.status_handler is not None and hasattr(self.status_handler, "handle_completed"):
                return await self.status_handler.handle_completed(
                    envelope=envelope,
                    payload=payload,
                    output_patch=output_patch,
                )
            return await self.runtime_task_repo.mark_succeeded(
                task_id,
                summary=str(payload.get("result_summary") or "").strip() or "skin diary completed",
                business_ref_type=str(payload.get("business_ref_type") or "skin_diary_result"),
                business_ref_id=result_id or None,
                output_json=output_patch,
            )
        if status == "failed":
            error = f"{payload.get('error_code') or 'SKIN_DIARY_FAILED'}: {payload.get('message') or ''}".strip()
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
                summary=str(payload.get("message") or "").strip() or "skin diary failed",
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
                summary=str(payload.get("cancel_reason") or "").strip() or "skin diary cancelled",
                output_patch=output_patch,
            )
        raise ValueError(f"unsupported skin_diary status: {status}")


def _required_text(value: Any, field: str) -> str:
    text = str(value or "").strip()
    if not text:
        raise ValueError(f"{field} is required")
    return text


def _skin_diary_output(envelope: dict[str, Any], payload: dict[str, Any], status: str) -> dict[str, Any]:
    output = {
        "status": status,
        "eventType": envelope.get("event_type"),
        "messageId": envelope.get("message_id"),
        "externalTaskId": payload.get("external_task_id"),
        "updatedAt": envelope.get("timestamp"),
    }
    for key in (
        "stage",
        "message",
        "result_summary",
        "business_ref_type",
        "business_ref_id",
        "error_code",
        "failure_stage",
        "retryable",
        "cancel_reason",
        "extra",
        "card",
        "progress_percent",
    ):
        if key in payload:
            output[key] = payload[key]
    return output


def _int(value: Any, *, default: int = 0) -> int:
    try:
        return int(float(value))
    except (TypeError, ValueError):
        return default
