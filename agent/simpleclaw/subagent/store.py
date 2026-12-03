"""Subagent runtime store contracts and in-memory implementation."""

from __future__ import annotations

from abc import ABC, abstractmethod
from typing import Any

from simpleclaw.subagent.runtime import (
    SubagentArtifact,
    SubagentRunRequest,
    SubagentRunResult,
    SubagentRunStatus,
)


class SubagentRunStore(ABC):
    """Persistence contract for governed subagent runs."""

    @abstractmethod
    async def save_run(
        self,
        request: SubagentRunRequest,
        *,
        runtime_task_id: str | None = None,
    ) -> None:
        ...

    @abstractmethod
    async def get_run(self, run_id: str) -> SubagentRunRequest | None:
        ...

    @abstractmethod
    async def update_run_status(
        self,
        run_id: str,
        status: SubagentRunStatus,
        *,
        summary: str | None = None,
        last_error: str | None = None,
        metadata: dict[str, Any] | None = None,
    ) -> None:
        ...

    @abstractmethod
    async def complete_run(self, result: SubagentRunResult) -> None:
        ...

    @abstractmethod
    async def save_artifacts(self, artifacts: list[SubagentArtifact]) -> None:
        ...

    async def list_runs(
        self,
        *,
        statuses: set[SubagentRunStatus] | None = None,
        limit: int = 10,
    ) -> list[SubagentRunRequest]:
        """Return runs ready for framework-managed draining.

        Persistent stores should override this for indexed queries. The default
        keeps older custom stores source-compatible.
        """
        del statuses, limit
        return []

    async def running_scope_keys(self) -> set[str]:
        """Return currently active run scopes for admission/dedupe policy."""
        return set()


class InMemorySubagentRunStore(SubagentRunStore):
    """Small in-memory store for tests, SDK demos, and local runtimes."""

    def __init__(self) -> None:
        self.runs: dict[str, SubagentRunRequest] = {}
        self.runtime_task_ids: dict[str, str] = {}
        self.results: dict[str, SubagentRunResult] = {}
        self.artifacts: dict[str, SubagentArtifact] = {}
        self.status_metadata: dict[str, dict[str, Any]] = {}

    async def save_run(
        self,
        request: SubagentRunRequest,
        *,
        runtime_task_id: str | None = None,
    ) -> None:
        self.runs[request.run_id] = request
        if runtime_task_id:
            self.runtime_task_ids[request.run_id] = runtime_task_id

    async def get_run(self, run_id: str) -> SubagentRunRequest | None:
        return self.runs.get(run_id)

    async def update_run_status(
        self,
        run_id: str,
        status: SubagentRunStatus,
        *,
        summary: str | None = None,
        last_error: str | None = None,
        metadata: dict[str, Any] | None = None,
    ) -> None:
        request = self.runs.get(run_id)
        if request is None:
            return
        self.runs[run_id] = request.with_status(status)
        patch: dict[str, Any] = {}
        if summary is not None:
            patch["summary"] = summary
        if last_error is not None:
            patch["last_error"] = last_error
        if metadata is not None:
            patch["metadata"] = dict(metadata)
        if patch:
            existing = dict(self.status_metadata.get(run_id) or {})
            existing.update(patch)
            self.status_metadata[run_id] = existing

    async def complete_run(self, result: SubagentRunResult) -> None:
        self.results[result.run_id] = result
        await self.update_run_status(
            result.run_id,
            result.status,
            summary=result.summary,
            last_error=result.last_error,
            metadata=result.metadata,
        )
        if result.artifacts:
            await self.save_artifacts(result.artifacts)

    async def save_artifacts(self, artifacts: list[SubagentArtifact]) -> None:
        for artifact in artifacts:
            self.artifacts[artifact.artifact_id] = artifact

    async def list_runs(
        self,
        *,
        statuses: set[SubagentRunStatus] | None = None,
        limit: int = 10,
    ) -> list[SubagentRunRequest]:
        selected = set(statuses or {"admitted"})
        runs = [run for run in self.runs.values() if run.status in selected]
        runs.sort(key=lambda run: run.created_at_ms)
        return runs[: max(0, int(limit or 0))]

    async def running_scope_keys(self) -> set[str]:
        return {
            run.scope_key
            for run in self.runs.values()
            if run.status in {"admitted", "running"}
        }
