"""Application wiring for Mojing internal task workers."""

from __future__ import annotations

from dataclasses import dataclass
from typing import Any

from Mojing.runtime.hosting.task_worker import FinalFailureHandler, TaskExecutor, TaskWorker


@dataclass(frozen=True, slots=True)
class WorkerSpec:
    name: str
    stream: str
    executors: dict[str, TaskExecutor]


@dataclass(slots=True)
class ManagedTaskWorker:
    name: str
    worker: TaskWorker


@dataclass(slots=True)
class WorkerBundle:
    items: list[ManagedTaskWorker]


def build_task_workers(
    specs: list[WorkerSpec],
    *,
    task_queue: Any,
    consumer_group: str,
    task_state_store: Any,
    scope_locks: Any,
    action_usage_store: Any,
    final_failure_handler: FinalFailureHandler | None,
) -> WorkerBundle:
    items = [
        ManagedTaskWorker(
            name=spec.name,
            worker=TaskWorker(
                task_queue,
                spec.stream,
                consumer_group=consumer_group,
                executors=spec.executors,
                task_state_store=task_state_store,
                scope_locks=scope_locks,
                action_usage_store=action_usage_store,
                final_failure_handler=final_failure_handler,
            ),
        )
        for spec in specs
    ]
    return WorkerBundle(items=items)


__all__ = ["ManagedTaskWorker", "WorkerBundle", "WorkerSpec", "build_task_workers"]
