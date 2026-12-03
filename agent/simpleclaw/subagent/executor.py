"""Subagent executor adapter for governed subagent runs."""

from __future__ import annotations

from collections.abc import Awaitable, Callable
from typing import Protocol

from simpleclaw.subagent.runtime import (
    SubagentRunRequest,
    SubagentRunResult,
    SubagentRunStatus,
)
from simpleclaw.subagent.store import SubagentRunStore


class SubagentRunHandler(Protocol):
    async def __call__(self, request: SubagentRunRequest) -> SubagentRunResult:
        ...


class SubagentRunExecutor:
    """Execute governed subagent runs using an application-provided handler.

    The framework owns lifecycle transitions and artifact persistence. The
    handler owns the actual subagent behavior, for example loading history,
    building context, running ReactLoop, and returning a SubagentRunResult.
    """

    def __init__(
        self,
        *,
        store: SubagentRunStore,
        runner: SubagentRunHandler | Callable[[SubagentRunRequest], Awaitable[SubagentRunResult]],
    ) -> None:
        self._store = store
        self._runner = runner

    async def execute(self, request_or_run_id: SubagentRunRequest | str) -> SubagentRunResult:
        if isinstance(request_or_run_id, SubagentRunRequest):
            request = request_or_run_id
            existing = await self._store.get_run(request.run_id)
            if existing is None:
                await self._store.save_run(request)
            else:
                request = existing
        else:
            request = await self._store.get_run(str(request_or_run_id))
            if request is None:
                return SubagentRunResult.failed(str(request_or_run_id), "subagent run not found")

        await self._store.update_run_status(request.run_id, "running")
        try:
            result = await self._runner(request)
        except Exception as exc:
            error = str(exc) or exc.__class__.__name__
            result = SubagentRunResult.failed(request.run_id, error, summary="subagent run failed")

        await self._store.complete_run(result)
        return result

    async def drain_ready(
        self,
        *,
        limit: int = 10,
        statuses: set[SubagentRunStatus] | None = None,
    ) -> list[SubagentRunResult]:
        """Execute admitted subagent runs directly from the store."""
        runs = await self._store.list_runs(statuses=set(statuses or {"admitted"}), limit=limit)
        results: list[SubagentRunResult] = []
        for run in runs:
            results.append(await self.execute(run))
        return results

