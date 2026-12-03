"""Skin analysis external service executor."""

from __future__ import annotations

from typing import TYPE_CHECKING, Any, Awaitable, Callable

from loguru import logger

from simpleclaw.runtime.task_protocol import TaskEnvelope, TaskExecutionResult

if TYPE_CHECKING:
    from Mojing.storage.image_repo import ImageRepository


def make_image_analysis_executor(
    image_repo: "ImageRepository | None" = None,
    mq_submitter: Any | None = None,
) -> Callable[[TaskEnvelope], Awaitable[TaskExecutionResult]]:
    """Submit image analysis through skin_analysis.requested MQ only."""

    async def execute(task: TaskEnvelope) -> TaskExecutionResult:
        payload = task.payload
        job_id = str(payload.get("job_id") or "").strip()

        if image_repo is not None and job_id:
            try:
                await image_repo.mark_running(job_id)
            except Exception as exc:
                logger.warning("executor.image_analysis mark_running failed: {}", exc)

        if mq_submitter is None:
            error = "skin_analysis MQ submitter is not configured"
            if image_repo is not None and job_id:
                try:
                    await image_repo.mark_failed(job_id, error=error)
                except Exception as mark_exc:
                    logger.warning("executor.image_analysis mark_failed failed: {}", mark_exc)
            return TaskExecutionResult.failed(
                error,
                summary=error,
                details={
                    "error_code": "MQ_SUBMITTER_NOT_CONFIGURED",
                    "retryable": False,
                    "trace_id": task.trace_id,
                },
            )

        return await _submit_skin_analysis_requested(
            task,
            image_repo=image_repo,
            job_id=job_id,
            mq_submitter=mq_submitter,
        )

    return execute


async def _submit_skin_analysis_requested(
    task: TaskEnvelope,
    *,
    image_repo: Any | None,
    job_id: str,
    mq_submitter: Any,
) -> TaskExecutionResult:
    try:
        result = await mq_submitter.submit(task)
    except Exception as exc:
        if image_repo is not None and job_id:
            try:
                await image_repo.mark_failed(job_id, error=str(exc))
            except Exception as mark_exc:
                logger.warning("executor.image_analysis mark_failed failed: {}", mark_exc)
        return TaskExecutionResult.failed(
            str(exc),
            summary=f"skin_analysis.requested publish failed: {exc}",
            details={
                "error_code": "MQ_PUBLISH_FAILED",
                "retryable": True,
                "trace_id": task.trace_id,
            },
        )

    details = dict(result.details or {})
    external_job_id = details.get("external_job_id")
    if image_repo is not None and job_id:
        try:
            await image_repo.mark_wait_external(
                job_id,
                external_job_id=str(external_job_id or "") or None,
                response=details,
            )
        except Exception as exc:
            logger.warning("executor.image_analysis mark_wait_external failed: {}", exc)
    logger.info(
        "executor.image_analysis mq_published: tenant={} task_id={} msg_id={}",
        task.tenant_key or task.payload.get("tenant_key") or "",
        task.task_id,
        details.get("msg_id") or details.get("broker_message_id") or "",
    )
    return result
