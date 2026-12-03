"""Skin diary external generation executor."""

from __future__ import annotations

from typing import Any, Awaitable, Callable

from simpleclaw.runtime.task_protocol import TaskEnvelope, TaskExecutionResult


def make_skin_diary_generation_executor(
    *,
    mq_submitter: Any | None,
) -> Callable[[TaskEnvelope], Awaitable[TaskExecutionResult]]:
    """Publish a SkinDiary generation request and wait for external lifecycle events."""

    async def execute(task: TaskEnvelope) -> TaskExecutionResult:
        if mq_submitter is None:
            return TaskExecutionResult.failed(
                "skin diary Kafka submitter is not configured",
                summary="skin diary MQ submitter missing",
            )
        return await mq_submitter.submit(task)

    return execute
