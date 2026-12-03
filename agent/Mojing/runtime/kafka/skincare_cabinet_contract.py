"""Agent-side contract for publishing skincare_cabinet.requested Kafka messages."""

from __future__ import annotations

from datetime import UTC, datetime
import inspect
from typing import Any
import uuid

from simpleclaw.runtime.task_protocol import TaskEnvelope, TaskExecutionResult


SKINCARE_CABINET_TOPIC = "skincare_cabinet"
SKINCARE_CABINET_STATUSES = {"accepted", "progress", "completed", "failed", "cancelled"}


def utc_now() -> str:
    return datetime.now(UTC).isoformat().replace("+00:00", "Z")


def build_skincare_cabinet_requested_envelope(task: TaskEnvelope, *, timestamp: str | None = None) -> dict[str, Any]:
    """Build the Mojing Agent -> SkinVault requested envelope."""
    payload = dict(task.payload or {})
    task_id = _required_text(task.task_id, "task_id")
    user_id = _required_text(payload.get("user_id") or payload.get("userId") or task.tenant_key, "user_id")
    session_id = _text(
        payload.get("session_id")
        or payload.get("source_session_id")
        or payload.get("origin_session_key")
        or payload.get("session_key")
        or task.session_key
    )
    message_id = _text(payload.get("message_id") or payload.get("source_message_id") or task_id)
    brand = _text(payload.get("brand"))
    product_name = _text(payload.get("productName") or payload.get("product_name"))
    image_url = _text(payload.get("imageUrl") or payload.get("image_url") or payload.get("userPhoto") or payload.get("user_photo"))
    if not image_url and not (brand and product_name):
        raise ValueError("skincare_cabinet.requested requires imageUrl or brand + productName")

    requested_at = timestamp or utc_now()
    requested_payload: dict[str, Any] = {
        "requested_by": "mojing_agent",
        "requested_at": requested_at,
        "user_id": user_id,
        "session_id": session_id,
        "message_id": message_id,
        "source_session_id": session_id,
        "source_message_id": message_id,
        "source": str(payload.get("source") or "agent_runtime"),
    }
    if brand:
        requested_payload["brand"] = brand
    if product_name:
        requested_payload["productName"] = product_name
    if image_url:
        requested_payload["imageUrl"] = image_url
    usage_status = _normalize_usage_status(payload.get("usage_status") or payload.get("usageStatus"))
    if usage_status:
        requested_payload["usage_status"] = usage_status
    source_media_ids = _source_media_ids(payload)
    if source_media_ids:
        requested_payload["source_media_ids"] = source_media_ids

    return {
        "schema_version": "1.0",
        "msg_id": str(uuid.uuid4()),
        "task_id": task_id,
        "message_id": message_id,
        "idempotency_key": f"skincare_cabinet:{task_id}:skincare_cabinet.requested",
        "trace_id": _required_text(task.trace_id or payload.get("trace_id"), "trace_id"),
        "timestamp": requested_at,
        "producer": "mojing_agent",
        "event_type": "skincare_cabinet.requested",
        "user_id": user_id,
        "session_id": session_id or None,
        "payload": requested_payload,
    }


class SkincareCabinetRequestedSubmitter:
    def __init__(self, publisher: Any, *, topic: str = SKINCARE_CABINET_TOPIC) -> None:
        self.publisher = publisher
        self.topic = topic

    async def submit(self, task: TaskEnvelope) -> TaskExecutionResult:
        envelope = build_skincare_cabinet_requested_envelope(task)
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
                "external_job_id": f"skincare_cabinet:{envelope['task_id']}",
            }
        )
        return TaskExecutionResult.wait_external(
            summary="skincare_cabinet.requested published",
            details=details,
        )


class SkincareCabinetStatusConsumer:
    def __init__(self, runtime_task_repo: Any, *, status_handler: Any | None = None) -> None:
        self.runtime_task_repo = runtime_task_repo
        self.status_handler = status_handler
        self._processed_keys: set[str] = set()

    async def handle_envelope(self, envelope: dict[str, Any]) -> Any:
        event_type = _required_text(envelope.get("event_type"), "event_type")
        if not event_type.startswith("skincare_cabinet."):
            raise ValueError(f"unsupported skincare_cabinet event_type: {event_type}")
        if event_type == "skincare_cabinet.requested":
            return {"ignored": True, "reason": "request_event", "status": "requested"}
        status = event_type.removeprefix("skincare_cabinet.")
        if status not in SKINCARE_CABINET_STATUSES:
            raise ValueError(f"unsupported skincare_cabinet status: {status}")

        dedupe_key = str(envelope.get("idempotency_key") or envelope.get("msg_id") or "").strip()
        if dedupe_key and dedupe_key in self._processed_keys:
            return {"ignored": True, "reason": "duplicate", "status": status}
        if dedupe_key:
            self._processed_keys.add(dedupe_key)

        payload = dict(envelope.get("payload") or {})
        task_id = _required_text(payload.get("task_id") or envelope.get("task_id"), "task_id")
        external_task_id = _text(payload.get("external_task_id") or payload.get("service_task_id")) or None
        output_patch = {"skincareCabinet": _skincare_cabinet_output(envelope, payload, status)}

        if status == "accepted":
            return await self.runtime_task_repo.mark_wait_external(
                task_id,
                external_job_id=external_task_id,
                summary="skincare cabinet accepted",
                output_patch=output_patch,
            )
        if status == "progress":
            message = _text(payload.get("message")) or "skincare cabinet progress"
            return await self.runtime_task_repo.mark_progress(
                task_id,
                stage_code=_text(payload.get("stage")) or "progress",
                progress_percent=_int(payload.get("progress_percent"), default=0),
                current_title=message,
                summary=message,
                stage_name=_text(payload.get("stage")) or "progress",
                output_patch=output_patch,
            )
        if status == "completed":
            if self.status_handler is not None and hasattr(self.status_handler, "handle_completed"):
                return await self.status_handler.handle_completed(
                    envelope=envelope,
                    payload=payload,
                    output_patch=output_patch,
                )
            result_id = _text(payload.get("business_ref_id") or payload.get("content_id"))
            return await self.runtime_task_repo.mark_succeeded(
                task_id,
                summary=_text(payload.get("result_summary")) or "skincare cabinet completed",
                business_ref_type=_text(payload.get("business_ref_type")) or "skincare_cabinet_product",
                business_ref_id=result_id or None,
                output_json=output_patch,
            )
        if status == "failed":
            error = f"{payload.get('error_code') or 'SKINCARE_CABINET_FAILED'}: {payload.get('message') or ''}".strip()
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
                summary=_text(payload.get("message")) or "skincare cabinet failed",
                output_patch=output_patch,
            )
        if status == "cancelled":
            reason = _text(payload.get("cancel_reason")) or "skincare cabinet cancelled"
            if self.status_handler is not None and hasattr(self.status_handler, "handle_cancelled"):
                return await self.status_handler.handle_cancelled(
                    envelope=envelope,
                    payload=payload,
                    output_patch=output_patch,
                )
            return await self.runtime_task_repo.mark_cancelled(task_id, summary=reason, output_patch=output_patch)
        raise ValueError(f"unsupported skincare_cabinet status: {status}")


def _skincare_cabinet_output(envelope: dict[str, Any], payload: dict[str, Any], status: str) -> dict[str, Any]:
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
    ):
        if key in payload:
            output[key] = payload[key]
    return output


def _source_media_ids(payload: dict[str, Any]) -> list[str]:
    values = (payload.get("source_media_ids"), payload.get("sourceMediaIds"), payload.get("image_id"), payload.get("imageId"))
    result: list[str] = []
    for value in values:
        if isinstance(value, list):
            result.extend(str(item).strip() for item in value if str(item or "").strip())
        elif str(value or "").strip():
            result.append(str(value).strip())
    return list(dict.fromkeys(result))


def _normalize_usage_status(value: Any) -> str:
    text = str(value or "").strip().lower()
    return text if text in {"using", "unopened", "finished"} else ""


def _required_text(value: Any, field: str) -> str:
    text = _text(value)
    if not text:
        raise ValueError(f"{field} is required")
    return text


def _text(value: Any) -> str:
    return str(value or "").strip()


def _int(value: Any, *, default: int = 0) -> int:
    try:
        return int(float(value))
    except (TypeError, ValueError):
        return default
