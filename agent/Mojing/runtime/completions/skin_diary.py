"""Coordinate skin_diary lifecycle events with Mojing runtime activations."""

from __future__ import annotations

from typing import Any

from loguru import logger

from Mojing.runtime.activations import (
    RuntimeActivationService,
    build_runtime_task_failure_activation,
    build_skin_diary_completion_activation,
)
from Mojing.runtime.task_types import MojingTaskType


class SkinDiaryCompletionCoordinator:
    """Turn external skin_diary lifecycle events into RuntimeTask outcomes."""

    def __init__(
        self,
        *,
        runtime_task_repo: Any,
        activation_service: RuntimeActivationService | None = None,
        journey_progression: Any | None = None,
    ) -> None:
        self.runtime_task_repo = runtime_task_repo
        self.activation_service = activation_service
        self.journey_progression = journey_progression

    async def handle_completed(
        self,
        *,
        envelope: dict[str, Any],
        payload: dict[str, Any],
        output_patch: dict[str, Any],
    ) -> Any:
        task_id = _text(payload.get("task_id") or envelope.get("task_id"))
        result_id = _text(payload.get("business_ref_id"))
        result_ref_type = _text(payload.get("business_ref_type")) or "skin_diary_result"
        result_summary = _text(payload.get("result_summary")) or "skin diary completed"
        updated = await self.runtime_task_repo.mark_succeeded(
            task_id,
            summary=result_summary,
            business_ref_type=result_ref_type,
            business_ref_id=result_id or None,
            output_json=output_patch,
        )
        await self._publish_skin_diary_generated_event(envelope=envelope, payload=payload, task=updated)
        await self._enqueue_completion_activation(
            envelope=envelope,
            payload=payload,
            task=updated,
            result_ref_type=result_ref_type,
            result_id=result_id,
            result_summary=result_summary,
        )
        return updated

    async def _publish_skin_diary_generated_event(
        self,
        *,
        envelope: dict[str, Any],
        payload: dict[str, Any],
        task: Any,
    ) -> None:
        if self.journey_progression is None:
            return
        tenant_key = _tenant_key(envelope=envelope, payload=payload, task=task)
        if not tenant_key:
            return
        try:
            await self.journey_progression.record_skin_diary_generated(tenant_key)
        except Exception as exc:
            logger.warning(
                "skin_diary journey event publish failed: tenant={} err={}",
                tenant_key,
                exc,
            )

    async def handle_failed(
        self,
        *,
        envelope: dict[str, Any],
        payload: dict[str, Any],
        error: str,
        output_patch: dict[str, Any],
    ) -> Any:
        task_id = _text(payload.get("task_id") or envelope.get("task_id"))
        updated = await self.runtime_task_repo.mark_failed(
            task_id,
            error,
            summary=_text(payload.get("message")) or "skin diary failed",
            output_patch=output_patch,
        )
        await self._enqueue_failure_activation(envelope=envelope, payload=payload, task=updated, error=error)
        return updated

    async def handle_cancelled(
        self,
        *,
        envelope: dict[str, Any],
        payload: dict[str, Any],
        output_patch: dict[str, Any],
    ) -> Any:
        task_id = _text(payload.get("task_id") or envelope.get("task_id"))
        reason = _text(payload.get("cancel_reason")) or "skin diary cancelled"
        updated = await self.runtime_task_repo.mark_cancelled(
            task_id,
            summary=reason,
            output_patch=output_patch,
        )
        await self._enqueue_failure_activation(envelope=envelope, payload=payload, task=updated, error=reason)
        return updated

    async def _enqueue_completion_activation(
        self,
        *,
        envelope: dict[str, Any],
        payload: dict[str, Any],
        task: Any,
        result_ref_type: str,
        result_id: str,
        result_summary: str,
    ) -> None:
        if self.activation_service is None:
            return
        tenant_key = _tenant_key(envelope=envelope, payload=payload, task=task)
        task_id = _text(payload.get("task_id") or envelope.get("task_id") or _field(task, "task_id"))
        if not tenant_key or not task_id:
            return
        request = build_skin_diary_completion_activation(
            tenant_key=tenant_key,
            source_session_key=_source_session_key(envelope=envelope, payload=payload, task=task, tenant_key=tenant_key),
            task_id=task_id,
            result_ref_type=result_ref_type,
            result_id=result_id,
            result_summary=result_summary,
        )
        if request is None:
            return
        try:
            await self.activation_service.enqueue(request)
        except Exception as exc:
            logger.warning(
                "skin_diary completion activation enqueue failed: tenant={} task_id={} err={}",
                tenant_key,
                task_id,
                exc,
            )

    async def _enqueue_failure_activation(
        self,
        *,
        envelope: dict[str, Any],
        payload: dict[str, Any],
        task: Any,
        error: str,
    ) -> None:
        if self.activation_service is None:
            return
        tenant_key = _tenant_key(envelope=envelope, payload=payload, task=task)
        task_id = _text(payload.get("task_id") or envelope.get("task_id") or _field(task, "task_id"))
        if not tenant_key or not task_id:
            return
        request = build_runtime_task_failure_activation(
            tenant_key=tenant_key,
            source_session_key=_source_session_key(envelope=envelope, payload=payload, task=task, tenant_key=tenant_key),
            task_id=task_id,
            task_type=MojingTaskType.SKIN_DIARY_GENERATION,
            error=error,
        )
        if request is None:
            return
        try:
            await self.activation_service.enqueue(request)
        except Exception as exc:
            logger.warning(
                "skin_diary failure activation enqueue failed: tenant={} task_id={} err={}",
                tenant_key,
                task_id,
                exc,
            )


def _tenant_key(*, envelope: dict[str, Any], payload: dict[str, Any], task: Any) -> str:
    return _text(
        payload.get("tenant_key")
        or payload.get("user_id")
        or envelope.get("user_id")
        or _field(task, "tenant_key")
    )


def _source_session_key(
    *,
    envelope: dict[str, Any],
    payload: dict[str, Any],
    task: Any,
    tenant_key: str,
) -> str:
    return _text(
        payload.get("origin_session_key")
        or payload.get("source_session_id")
        or payload.get("session_id")
        or envelope.get("session_id")
        or _field(task, "session_key")
    ) or f"skin_diary:{tenant_key}"


def _field(row: Any, key: str) -> Any:
    if isinstance(row, dict):
        return row.get(key)
    return getattr(row, key, None)


def _text(value: Any) -> str:
    return str(value or "").strip()
