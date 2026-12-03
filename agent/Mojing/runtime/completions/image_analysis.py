"""Coordinate skin_analysis Kafka completion events with Mojing runtime tasks."""

from __future__ import annotations

from datetime import datetime
from typing import Any

from loguru import logger

from simpleclaw.runtime.task_protocol import TaskEnvelope

from Mojing.runtime.streams import MojingTaskStream
from Mojing.runtime.task_types import MojingTaskType


class ImageAnalysisCompletionCoordinator:
    """Turn external skin_analysis lifecycle events into Mojing runtime work."""

    def __init__(
        self,
        *,
        runtime_task_repo: Any,
        image_repo: Any | None,
        skin_profile_repo: Any,
        runtime: Any | None,
    ) -> None:
        self.runtime_task_repo = runtime_task_repo
        self.image_repo = image_repo
        self.skin_profile_repo = skin_profile_repo
        self.runtime = runtime

    async def handle_completed(
        self,
        *,
        envelope: dict[str, Any],
        payload: dict[str, Any],
        runtime_task: Any | None = None,
    ) -> dict[str, Any]:
        task_id = _text(payload.get("task_id"))
        task = runtime_task or await self.runtime_task_repo.get(task_id)
        if task is not None and not _payload(task):
            task = await self.runtime_task_repo.get(task_id) or task
        task_payload = _payload(task)
        tenant_key = _text(
            payload.get("tenant_key")
            or envelope.get("user_id")
            or _field(task, "tenant_key")
            or task_payload.get("tenant_key")
        )
        if not task_id or not tenant_key:
            return {"ok": False, "reason": "missing_task_or_tenant", "task_id": task_id}

        profile = await self._find_profile(
            tenant_key=tenant_key,
            task=task,
            task_payload=task_payload,
            payload=payload,
            business_ref_id=_text(payload.get("business_ref_id")),
        )
        if profile is None:
            logger.info(
                "skin_analysis.completed received before profile visible: tenant={} task_id={}",
                tenant_key,
                task_id,
            )
            return {"ok": False, "reason": "profile_not_visible", "task_id": task_id}

        profile_id = profile.get("profile_id")
        await self._mark_image_succeeded(
            tenant_key=tenant_key,
            profile=profile,
            payload=payload,
            task_payload=task_payload,
        )
        queued = await self._enqueue_skin_profile_sync(
            tenant_key=tenant_key,
            profile_id=profile_id,
            source_task_id=task_id,
            task=task,
            task_payload=task_payload,
        )
        return {
            "ok": bool(queued),
            "action": "skin_profile_sync_queued" if queued else "skin_profile_sync_not_queued",
            "task_id": task_id,
            "profile_id": profile_id,
        }

    async def handle_failed(
        self,
        *,
        envelope: dict[str, Any],
        payload: dict[str, Any],
        error: str,
    ) -> Any:
        del envelope
        task_id = _text(payload.get("task_id"))
        await self._mark_image_failed(payload, error=error)
        return await self.runtime_task_repo.mark_failed(
            task_id,
            error,
            summary=_text(payload.get("message")) or "skin analysis failed",
            output_patch={"skinAnalysis": _skin_analysis_status_output(payload, "failed")},
        )

    async def handle_cancelled(
        self,
        *,
        envelope: dict[str, Any],
        payload: dict[str, Any],
    ) -> Any:
        del envelope
        task_id = _text(payload.get("task_id"))
        reason = _text(payload.get("cancel_reason")) or "skin analysis cancelled"
        await self._mark_image_failed(payload, error=reason)
        return await self.runtime_task_repo.mark_cancelled(
            task_id,
            summary=reason,
            output_patch={"skinAnalysis": _skin_analysis_status_output(payload, "cancelled")},
        )

    async def _find_profile(
        self,
        *,
        tenant_key: str,
        task: Any,
        task_payload: dict[str, Any],
        payload: dict[str, Any],
        business_ref_id: str | None = None,
    ) -> dict[str, Any] | None:
        created_at = _created_since(task)
        return await self.skin_profile_repo.find_profile_since(
            tenant_key=tenant_key,
            since=created_at,
            task_id=_text(payload.get("task_id") or task_payload.get("task_id") or _field(task, "task_id")) or None,
            session_id=_text(
                payload.get("session_id")
                or payload.get("source_session_id")
                or task_payload.get("session_id")
                or task_payload.get("origin_session_key")
                or task_payload.get("session_key")
                or _field(task, "session_key")
            ) or None,
            image_id=_text(payload.get("image_id") or task_payload.get("image_id")) or None,
            image_ref=_text(
                payload.get("image")
                or payload.get("image_ref")
                or task_payload.get("image")
                or task_payload.get("image_ref")
            ) or None,
            message_id=_text(payload.get("message_id") or task_payload.get("message_id")) or None,
            business_ref_id=business_ref_id or None,
        )

    async def _mark_image_succeeded(
        self,
        *,
        tenant_key: str,
        profile: dict[str, Any],
        payload: dict[str, Any],
        task_payload: dict[str, Any],
    ) -> None:
        if self.image_repo is None:
            return
        job_id = _text(payload.get("job_id") or task_payload.get("job_id"))
        try:
            if job_id:
                await self.image_repo.mark_succeeded(job_id, profile_id=profile.get("profile_id"))
            else:
                await self.image_repo.mark_succeeded_for_profile(tenant_key, profile)
        except Exception as exc:
            logger.warning("skin_analysis.completed image job mark_succeeded failed: {}", exc)

    async def _mark_image_failed(self, payload: dict[str, Any], *, error: str) -> None:
        if self.image_repo is None:
            return
        job_id = _text(payload.get("job_id"))
        if not job_id:
            task_id = _text(payload.get("task_id"))
            try:
                task = await self.runtime_task_repo.get(task_id)
                job_id = _text(_payload(task).get("job_id"))
            except Exception:
                job_id = ""
        if not job_id:
            return
        try:
            await self.image_repo.mark_failed(job_id, error=error)
        except Exception as exc:
            logger.warning("skin_analysis failure image job mark_failed failed: {}", exc)

    async def _enqueue_skin_profile_sync(
        self,
        *,
        tenant_key: str,
        profile_id: Any,
        source_task_id: str,
        task: Any,
        task_payload: dict[str, Any],
    ) -> bool:
        if self.runtime is None:
            return False
        session_key = _text(
            _field(task, "session_key")
            or task_payload.get("session_key")
            or task_payload.get("origin_session_key")
            or f"main:{tenant_key}"
        )
        trace_id = _text(_field(task, "trace_id"))
        task_kwargs: dict[str, Any] = {
            "task_type": MojingTaskType.SKIN_PROFILE_SYNC,
            "payload": {
                "tenant_key": tenant_key,
                "session_key": session_key,
                "profile_id": profile_id,
                "source": "skin_analysis_kafka",
                "source_task_id": source_task_id,
                "skin_processor_lookup": {
                    "task_id": source_task_id,
                    "user_id": tenant_key,
                    "session_id": _text(
                        task_payload.get("session_id")
                        or task_payload.get("origin_session_key")
                        or task_payload.get("session_key")
                        or session_key
                    ),
                    "message_id": _text(task_payload.get("message_id") or source_task_id),
                },
            },
            "stream": MojingTaskStream.POSTPROCESS,
            "tenant_key": tenant_key,
            "session_key": session_key,
            "scope_key": f"postprocess:{tenant_key}:USER.md",
            "service_role": "mojing:skin-profile-sync:auto",
        }
        if trace_id:
            task_kwargs["trace_id"] = trace_id
        sync_task = TaskEnvelope(**task_kwargs)
        try:
            queue_id = await self.runtime.submit_task(
                sync_task,
                summary="auto sync image analysis profile to USER.md",
            )
        except Exception as exc:
            logger.warning(
                "skin_analysis.completed enqueue skin_profile_sync failed: tenant={} profile={} err={}",
                tenant_key,
                profile_id,
                exc,
            )
            return False
        logger.info(
            "skin_analysis.completed enqueued skin_profile_sync: tenant={} profile={} queue_id={}",
            tenant_key,
            profile_id,
            queue_id,
        )
        return True


def _field(row: Any, key: str) -> Any:
    if isinstance(row, dict):
        return row.get(key)
    return getattr(row, key, None)


def _payload(row: Any) -> dict[str, Any]:
    value = _field(row, "payload") or _field(row, "payload_json") or _field(row, "input_json")
    return value if isinstance(value, dict) else {}


def _created_since(row: Any) -> Any:
    value = _field(row, "created_at")
    if value:
        return value
    created_at_ms = _field(row, "created_at_ms")
    if created_at_ms:
        try:
            return datetime.fromtimestamp(int(created_at_ms) / 1000)
        except (TypeError, ValueError, OSError):
            pass
    return "1970-01-01 00:00:00"


def _text(value: Any) -> str:
    return str(value or "").strip()


def _skin_analysis_status_output(payload: dict[str, Any], status: str) -> dict[str, Any]:
    output = {"status": status, "taskId": _text(payload.get("task_id"))}
    for key in (
        "external_task_id",
        "message_id",
        "failed_at",
        "error_code",
        "message",
        "retryable",
        "failure_stage",
        "cancelled_at",
        "cancel_reason",
        "extra",
    ):
        if key in payload:
            output[key] = payload[key]
    return output
