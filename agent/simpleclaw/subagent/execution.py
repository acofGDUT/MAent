"""Execution adapters and router for governed subagent runs."""

from __future__ import annotations

from typing import Protocol

from simpleclaw.subagent.definition import SubagentDefinition, SubagentKind
from simpleclaw.subagent.registry import SubagentRegistry
from simpleclaw.subagent.runtime import SubagentRunRequest, SubagentRunResult


class SubagentExecutionAdapter(Protocol):
    """Execute one subagent run for definitions it supports."""

    def supports(self, definition: SubagentDefinition) -> bool:
        ...

    async def execute(
        self,
        request: SubagentRunRequest,
        definition: SubagentDefinition,
    ) -> SubagentRunResult:
        ...


class SubagentExecutionRouter:
    """Route subagent runs to the first adapter that supports the definition."""

    def __init__(
        self,
        *,
        registry: SubagentRegistry,
        adapters: list[SubagentExecutionAdapter],
    ) -> None:
        self._registry = registry
        self._adapters = list(adapters)

    async def __call__(self, request: SubagentRunRequest) -> SubagentRunResult:
        definition = self._registry.require(request.subagent_name)
        for adapter in self._adapters:
            if adapter.supports(definition):
                return await adapter.execute(request, definition)
        return SubagentRunResult.skipped(
            request.run_id,
            summary=f"no subagent execution adapter for kind={definition.kind} name={definition.name}",
        )


class UnsupportedSubagentExecutionAdapter:
    """Explicit placeholder adapter for not-yet-wired subagent kinds."""

    def __init__(self, *, kind: SubagentKind, summary: str | None = None) -> None:
        self._kind = kind
        self._summary = summary

    def supports(self, definition: SubagentDefinition) -> bool:
        return definition.kind == self._kind

    async def execute(
        self,
        request: SubagentRunRequest,
        definition: SubagentDefinition,
    ) -> SubagentRunResult:
        return SubagentRunResult.skipped(
            request.run_id,
            summary=self._summary or f"subagent kind is not wired in this runtime: {definition.kind}",
        )

