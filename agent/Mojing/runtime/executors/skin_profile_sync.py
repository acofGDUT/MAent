"""Skin profile sync executor and follow-up orchestration."""

from __future__ import annotations

from datetime import datetime
import uuid
from typing import TYPE_CHECKING, Any, Awaitable, Callable

from loguru import logger

from simpleclaw.runtime.task_protocol import TaskEnvelope, TaskExecutionResult
from Mojing.services.skin_profile_context import skin_profile_context_from_profile
from Mojing.journey.stages import DEFAULT_JOURNEY_STAGE, is_valid_journey_stage
from Mojing.runtime.activations import (
    RuntimeActivationService,
    build_image_analysis_completion_activation,
)
from Mojing.runtime.streams import MojingTaskStream
from Mojing.runtime.task_types import MojingTaskType
from Mojing.utils.skin_diary_time import SkinDiaryGenerationWindow, to_beijing_time

if TYPE_CHECKING:
    from simpleclaw.runtime.services import RuntimeServices
    from Mojing.services.skin_processor import SkinProcessorProfileService
    from Mojing.storage.document_repo import DocumentRepository
    from Mojing.storage.image_repo import ImageRepository
    from Mojing.storage.tenant_state_repo import TenantStateRepository


def make_skin_profile_sync_executor(
    *,
    skin_repo: "SkinProcessorProfileService",
    document_repo: "DocumentRepository",
    image_repo: "ImageRepository | None" = None,
    tenant_state_repo: "TenantStateRepository | None" = None,
    action_usage_repo: Any | None = None,
    runtime_task_repo: Any | None = None,
    runtime: "RuntimeServices | None" = None,
    activation_service: RuntimeActivationService | None = None,
    obligation_repo: Any | None = None,
) -> Callable[[TaskEnvelope], Awaitable[TaskExecutionResult]]:
    """把 pending 皮肤画像同步进 USER.md。"""
    from Mojing.agent.skin.skin_profile_sync import SkinProfileSyncer, SyncOutcome

    _trigger_outcomes = {
        SyncOutcome.FIRST_SEED,
        SyncOutcome.SELF_UPDATE,
        SyncOutcome.OVERWRITE,
        SyncOutcome.NO_CHANGE,
    }

    async def execute(task: TaskEnvelope) -> TaskExecutionResult:
        tenant_key = task.payload.get("tenant_key") or task.tenant_key or ""
        if not tenant_key:
            return TaskExecutionResult.failed(
                "missing tenant_key",
                summary="skin_profile_sync missing tenant_key",
            )

        syncer = SkinProfileSyncer(
            skin_repo=skin_repo,
            document_repo=document_repo,
            image_repo=image_repo,
            tenant_state_repo=tenant_state_repo,
        )
        result = await syncer.sync(
            tenant_key,
            lookup=dict(task.payload.get("skin_processor_lookup") or {}),
        )
        details = {
            "outcome": result.outcome.value,
            "profile_id": result.profile_id,
        }
        if result.outcome == SyncOutcome.NO_PENDING:
            await _finalize_source_image_analysis(
                runtime_task_repo=runtime_task_repo,
                activation_service=activation_service,
                task=task,
                success=True,
                summary="image analysis profile sync already settled",
                profile_id=result.profile_id,
                outcome=result.outcome.value,
                obligation_repo=obligation_repo,
                runtime=runtime,
                document_repo=document_repo,
                skin_profile=result.profile,
            )
            return TaskExecutionResult.noop(
                summary="skin_profile_sync no pending profile",
                details=details,
            )
        if result.outcome == SyncOutcome.NO_CHANGE:
            details["skin_diary_dispatch"] = await _maybe_enqueue_skin_diary_generation(
                tenant_key=tenant_key, profile_id=result.profile_id,
                skin_profile=result.profile,
                source_task_id=str(task.payload.get("source_task_id") or "").strip(),
                source_session_key=str(task.payload.get("session_key") or task.session_key or "").strip(),
                tenant_state_repo=tenant_state_repo, action_usage_repo=action_usage_repo,
                runtime=runtime, document_repo=document_repo, runtime_task_repo=runtime_task_repo,
            )
            await _finalize_source_image_analysis(
                runtime_task_repo=runtime_task_repo,
                activation_service=activation_service,
                task=task,
                success=True,
                summary="image analysis profile sync no change",
                profile_id=result.profile_id,
                outcome=result.outcome.value,
                obligation_repo=obligation_repo,
                runtime=runtime,
                document_repo=document_repo,
                skin_profile=result.profile,
            )
            return TaskExecutionResult.noop(
                summary="skin_profile_sync no change",
                details=details,
            )
        if result.outcome == SyncOutcome.FAILED:
            await _finalize_source_image_analysis(
                runtime_task_repo=runtime_task_repo,
                activation_service=activation_service,
                task=task,
                success=False,
                error=result.detail or "skin_profile_sync failed",
                profile_id=result.profile_id,
                outcome=result.outcome.value,
            )
            return TaskExecutionResult.failed(
                result.detail or "skin_profile_sync failed",
                summary=result.detail or "skin_profile_sync failed",
                details=details,
            )
        if result.outcome in _trigger_outcomes:
            dispatched = await _maybe_enqueue_skin_diary_generation(
                tenant_key=tenant_key,
                profile_id=result.profile_id,
                skin_profile=result.profile,
                source_task_id=str(task.payload.get("source_task_id") or "").strip(),
                source_session_key=str(task.payload.get("session_key") or task.session_key or "").strip(),
                tenant_state_repo=tenant_state_repo,
                action_usage_repo=action_usage_repo,
                runtime=runtime,
                document_repo=document_repo,
                runtime_task_repo=runtime_task_repo,
            )
            details["skin_diary_dispatch"] = dispatched
        await _finalize_source_image_analysis(
            runtime_task_repo=runtime_task_repo,
            activation_service=activation_service,
            task=task,
            success=True,
            summary=f"image analysis profile synced outcome={result.outcome.value}",
            profile_id=result.profile_id,
            outcome=result.outcome.value,
            obligation_repo=obligation_repo,
            runtime=runtime,
            document_repo=document_repo,
            skin_profile=result.profile,
        )
        return TaskExecutionResult.succeeded(
            summary=f"skin_profile_sync outcome={result.outcome.value}",
            details=details,
        )

    return execute


async def _finalize_source_image_analysis(
    *,
    runtime_task_repo: Any | None,
    activation_service: RuntimeActivationService | None = None,
    task: TaskEnvelope,
    success: bool,
    summary: str = "",
    error: str = "",
    profile_id: int | None = None,
    outcome: str = "",
    obligation_repo: Any | None = None,
    runtime: "RuntimeServices | None" = None,
    document_repo: "DocumentRepository | None" = None,
    skin_profile: dict[str, Any] | None = None,
) -> None:
    if runtime_task_repo is None:
        return
    source_task_id = str(task.payload.get("source_task_id") or "").strip()
    if not source_task_id:
        return
    if success:
        await runtime_task_repo.mark_succeeded(
            source_task_id,
            summary=summary or None,
            business_ref_type="tenant_skin_profile" if profile_id else None,
            business_ref_id=str(profile_id) if profile_id else None,
            output_json={
                "profile_id": profile_id,
                "sync_outcome": outcome,
            },
        )
        await _notify_image_analysis_succeeded(
            activation_service=activation_service,
            task=task,
            source_task_id=source_task_id,
            profile_id=profile_id,
            obligation_repo=obligation_repo,
            runtime=runtime,
            document_repo=document_repo,
            skin_profile=skin_profile,
        )
        return
    await runtime_task_repo.mark_task_failed(
        source_task_id,
        error=error or "skin_profile_sync failed",
    )


async def _notify_image_analysis_succeeded(
    *,
    activation_service: RuntimeActivationService | None,
    task: TaskEnvelope,
    source_task_id: str,
    profile_id: int | None = None,
    obligation_repo: Any | None = None,
    runtime: "RuntimeServices | None" = None,
    document_repo: "DocumentRepository | None" = None,
    skin_profile: dict[str, Any] | None = None,
) -> None:
    tenant_key = str(task.payload.get("tenant_key") or task.tenant_key or "").strip()
    if tenant_key:
        from Mojing.runtime.obligations import (
            DEPENDENCY_IMAGE_ANALYSIS_SUCCEEDED,
            dispatch_obligations_for_dependency,
        )

        try:
            await dispatch_obligations_for_dependency(
                obligation_repo=obligation_repo,
                runtime=runtime,
                tenant_key=tenant_key,
                dependency_type=DEPENDENCY_IMAGE_ANALYSIS_SUCCEEDED,
                source_session_key=str(task.payload.get("session_key") or task.session_key or ""),
                profile_id=profile_id,
                source_task_id=source_task_id,
                document_repo=document_repo,
                skin_profile_context=skin_profile_context_from_profile(skin_profile),
            )
        except Exception as exc:
            logger.warning(
                "skin_profile_sync obligation dispatch failed: tenant={} source_task_id={} err={}",
                tenant_key,
                source_task_id,
                exc,
            )
    if activation_service is None:
        return
    if not tenant_key:
        return
    request = build_image_analysis_completion_activation(
        tenant_key=tenant_key,
        source_session_key=str(task.payload.get("session_key") or task.session_key or ""),
        task_id=source_task_id,
        profile_id=str(profile_id or ""),
    )
    if request is None:
        return
    try:
        await activation_service.enqueue(request)
    except Exception as exc:
        logger.warning(
            "image_analysis completion activation enqueue failed: tenant={} task_id={} err={}",
            tenant_key,
            source_task_id,
            exc,
        )


async def _maybe_enqueue_skin_diary_generation(
    *,
    tenant_key: str,
    profile_id: int | None,
    tenant_state_repo: "TenantStateRepository | None",
    action_usage_repo: Any | None = None,
    runtime: "RuntimeServices | None",
    document_repo: "DocumentRepository | None" = None,
    skin_profile: dict[str, Any] | None = None,
    source_task_id: str = "",
    source_session_key: str = "",
    now: datetime | None = None,
    runtime_task_repo: Any | None = None,
) -> str:
    """Generate once per successful skin-analysis source, including repeat photos."""
    if (
        tenant_state_repo is None
        or runtime is None
        or document_repo is None
    ):
        return "skipped:dependency_missing"

    source_key = str(source_task_id or "").strip()
    if not source_key:
        return "skipped:missing_source_task"
    diary_task_id = uuid.uuid5(uuid.NAMESPACE_URL, f"mojing:auto-photo-diary:{tenant_key}:{source_key}").hex
    if runtime_task_repo is not None:
        existing = await runtime_task_repo.get(diary_task_id)
        if existing is not None:
            return "skipped:source_already_submitted"

    journey = await tenant_state_repo.get_journey(tenant_key)
    stage = str(journey.get("stage") or DEFAULT_JOURNEY_STAGE).strip()
    if not is_valid_journey_stage(stage):
        return "skipped:not_supported_stage"

    # Explicitly submitted photos generate on their calendar day, at any hour.
    # Keep the separate scheduled-diary window policy unchanged.
    local = to_beijing_time(now)
    slot = "morning" if local.hour < 11 else "midday" if local.hour < 18 else "evening"
    window = SkinDiaryGenerationWindow(True, local.date(), slot, "auto_photo", local)

    user_md = await document_repo.get(tenant_key, "USER.md") or ""
    if not user_md.strip():
        return "skipped:missing_user_md"

    session_key = f"skin_diary:{tenant_key}"
    business_date_text = window.business_date.isoformat()
    triggered_at_beijing = window.local_time.strftime("%Y-%m-%d %H:%M:%S")
    skin_profile_context = skin_profile_context_from_profile(skin_profile)
    task = TaskEnvelope(
        task_id=diary_task_id,
        task_type=MojingTaskType.SKIN_DIARY_GENERATION,
        payload={
            "session_key": session_key,
            "session_id": source_session_key,
            "origin_session_key": source_session_key,
            "tenant_key": tenant_key,
            "source": "skin_profile_sync",
            "action_key": "skin_diary.handoff",
            "profile_id": profile_id,
            "source_task_id": source_task_id,
            "message_id": source_task_id or "",
            "diary_date": business_date_text,
            "diary_slot": window.diary_slot,
            "generation_reason": window.generation_reason,
            "triggered_at_beijing": triggered_at_beijing,
            "user_md": user_md,
            "skin_profile": skin_profile_context,
            "query": "[系统通知] 用户刚完成了一次新的肌肤检测，皮肤画像已更新。",
            "generation_input": {
                "diary_date": business_date_text,
                "diary_slot": window.diary_slot,
                "regeneration_reason": window.generation_reason,
                "notes": (
                    f"肤况照片分析成功后自动生成，触发时间={triggered_at_beijing}"
                    + (f"，来源图片分析任务={source_task_id}" if source_task_id else "")
                ),
            },
        },
        stream=MojingTaskStream.SKIN_DIARY,
        tenant_key=tenant_key,
        session_key=session_key,
        scope_key=f"{MojingTaskType.SKIN_DIARY_GENERATION}:{tenant_key}",
        service_role="mojing:skin-profile-sync-followup",
    )
    queue_id = await runtime.submit_task(task)
    logger.info(
        "skin_profile_sync dispatched skin diary generation: tenant={} profile_id={} date={} slot={} queue_id={}",
        tenant_key, profile_id, business_date_text, window.diary_slot, queue_id,
    )
    return f"queued:{business_date_text}:{window.diary_slot}"
