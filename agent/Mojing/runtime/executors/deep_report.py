"""Deep report external service executor."""

from __future__ import annotations

import inspect
from typing import Awaitable, Callable

from simpleclaw.runtime.task_protocol import TaskEnvelope, TaskExecutionResult


def make_deep_research_executor(
    submitter: object | None = None,
) -> Callable[[TaskEnvelope], Awaitable[TaskExecutionResult]]:
    """Publish deep_research.requested to Kafka and wait for external status events."""

    async def execute(task: TaskEnvelope) -> TaskExecutionResult:
        if submitter is None:
            return TaskExecutionResult.failed(
                "deep research Kafka submitter is disabled",
                summary="deep research Kafka submitter is disabled",
            )
        submitted = submitter.submit(task)  # type: ignore[attr-defined]
        if inspect.isawaitable(submitted):
            return await submitted
        return submitted

    return execute
