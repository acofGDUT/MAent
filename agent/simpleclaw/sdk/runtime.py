"""Assembled Agent runtime container."""

from __future__ import annotations

from typing import Iterable

from simpleclaw.runtime.session_ingress_queue import SessionIngressQueue
from simpleclaw.runtime.session_ingress_scheduler import (
    SessionTurnExecutor,
    SessionTurnScheduler,
)
from simpleclaw.runtime.completion import (
    RuntimeCompletionActivationTerminalHandler,
    RuntimeCompletionRoutePolicy,
    RuntimeCompletionRouter,
)
from simpleclaw.runtime.services import RuntimeServices
from simpleclaw.runtime.system_activation import SystemActivationRequest
from simpleclaw.runtime.task_protocol import TaskEnvelope

from simpleclaw.sdk.definition import AgentDefinition
from simpleclaw.sdk.session import AgentSession
from simpleclaw.sdk.stores import RuntimeStoreBundle
from simpleclaw.subagent.dispatch import SubagentDispatcher
from simpleclaw.subagent.ephemeral import DefaultEphemeralSubagentRunner
from simpleclaw.subagent.executor import SubagentRunExecutor
from simpleclaw.subagent.execution import (
    SubagentExecutionAdapter,
    SubagentExecutionRouter,
    UnsupportedSubagentExecutionAdapter,
)
from simpleclaw.subagent.registry import SubagentRegistry


class AgentRuntime:
    """Runtime container assembled from AgentDefinitions and harness services."""

    def __init__(
        self,
        *,
        definitions: dict[str, AgentDefinition],
        stores: RuntimeStoreBundle,
        runtime_services: RuntimeServices,
        ingress_queue: SessionIngressQueue,
        subagent_registries: dict[str, SubagentRegistry] | None = None,
        subagent_execution_adapters: dict[str, list[SubagentExecutionAdapter]] | None = None,
        turn_executor: SessionTurnExecutor | None = None,
    ) -> None:
        self._definitions = definitions
        self._subagent_registries = dict(subagent_registries or {})
        self._subagent_execution_adapters = {
            name: list(adapters)
            for name, adapters in dict(subagent_execution_adapters or {}).items()
        }
        self._stores = stores
        self._runtime_services = runtime_services
        self._ingress_queue = ingress_queue
        self._scheduler = (
            SessionTurnScheduler(
                ingress_queue,
                turn_executor,
                on_terminal=(
                    RuntimeCompletionActivationTerminalHandler(stores.completion_event_store)
                    if stores.completion_event_store is not None
                    else None
                ),
                result_store=stores.session_turn_result_store,
            )
            if turn_executor is not None
            else None
        )

    @property
    def runtime_services(self) -> RuntimeServices:
        return self._runtime_services

    @property
    def ingress_queue(self) -> SessionIngressQueue:
        return self._ingress_queue

    @property
    def scheduler(self) -> SessionTurnScheduler | None:
        return self._scheduler

    @property
    def stores(self) -> RuntimeStoreBundle:
        return self._stores

    def agent_names(self) -> list[str]:
        return sorted(self._definitions)

    def get_agent(self, name: str) -> AgentDefinition:
        key = str(name or "").strip()
        try:
            return self._definitions[key]
        except KeyError as exc:
            raise KeyError(f"unknown agent definition: {key}") from exc

    def subagent_registry(self, agent: str) -> SubagentRegistry:
        key = str(agent or "").strip()
        if key not in self._definitions:
            raise KeyError(f"unknown agent definition: {key}")
        return self._subagent_registries.get(key, SubagentRegistry())

    def subagent_dispatcher(self, agent: str) -> SubagentDispatcher:
        store = self._stores.subagent_run_store
        if store is None:
            raise RuntimeError("subagent run store is not configured")
        return SubagentDispatcher(
            registry=self.subagent_registry(agent),
            store=store,
        )

    def subagent_executor(self, agent: str) -> SubagentRunExecutor:
        store = self._stores.subagent_run_store
        history_store = self._stores.session_history_store
        if store is None:
            raise RuntimeError("subagent run store is not configured")
        if history_store is None:
            raise RuntimeError("session history store is not configured")
        key = str(agent or "").strip()
        ephemeral_adapter = DefaultEphemeralSubagentRunner(
            parent_definition=self.get_agent(key),
            registry=self.subagent_registry(key),
            history_store=history_store,
            runtime_services=self._runtime_services,
            invocation_store=self._stores.invocation_store,
            work_item_store=self._stores.work_item_store,
            tool_state_store=self._stores.tool_state_store,
            approval_store=self._stores.tool_approval_store,
        )
        router = SubagentExecutionRouter(
            registry=self.subagent_registry(key),
            adapters=[
                *self._subagent_execution_adapters.get(key, []),
                ephemeral_adapter,
                UnsupportedSubagentExecutionAdapter(
                    kind="persistent",
                    summary="persistent subagent execution is not wired in this runtime",
                ),
                UnsupportedSubagentExecutionAdapter(
                    kind="external",
                    summary="external subagent execution is not wired in this runtime",
                ),
            ],
        )
        return SubagentRunExecutor(store=store, runner=router)

    def completion_router(
        self,
        *,
        policy: RuntimeCompletionRoutePolicy | None = None,
    ) -> RuntimeCompletionRouter:
        store = self._stores.completion_event_store
        if store is None:
            raise RuntimeError("completion event store is not configured")
        return RuntimeCompletionRouter(
            store=store,
            session_state=_RuntimeSessionStateReader(self),
            activation_sink=_RuntimeSystemActivationSink(self),
            policy=policy,
        )

    def session(
        self,
        *,
        agent: str,
        tenant_key: str,
        session_key: str,
    ) -> AgentSession:
        return AgentSession(
            runtime=self,
            definition=self.get_agent(agent),
            tenant_key=tenant_key,
            session_key=session_key,
        )

    async def start(self) -> None:
        """Connect agent-scoped MCP hubs that are configured on definitions."""
        for hub in self._iter_mcp_hubs():
            await hub.connect_all()

    async def close(self) -> None:
        for hub in self._iter_mcp_hubs():
            await hub.close()

    async def submit_task(
        self,
        task: TaskEnvelope,
        *,
        tool_name: str | None = None,
        summary: str | None = None,
    ) -> str:
        return await self._runtime_services.submit_task(
            task,
            tool_name=tool_name,
            summary=summary,
        )

    async def submit_system_activation(self, request: SystemActivationRequest):
        session = self.session(
            agent=_agent_from_activation(request, self.agent_names()),
            tenant_key=request.tenant_key,
            session_key=request.session_key,
        )
        return await session.submit_system_activation(request)

    def _iter_mcp_hubs(self) -> Iterable:
        seen: set[int] = set()
        for definition in self._definitions.values():
            hub = definition.mcp_hub
            if hub is None or id(hub) in seen:
                continue
            seen.add(id(hub))
            yield hub


def _agent_from_activation(request: SystemActivationRequest, names: list[str]) -> str:
    raw = str(request.payload_json.get("agent") or request.payload_json.get("agent_name") or "").strip()
    if raw:
        return raw
    if len(names) == 1:
        return names[0]
    raise ValueError(
        "system activation must include payload_json.agent when runtime has multiple agents"
    )


class _RuntimeSessionStateReader:
    def __init__(self, runtime: AgentRuntime) -> None:
        self._runtime = runtime

    async def is_busy(self, session_key: str) -> bool:
        scheduler = self._runtime.scheduler
        if scheduler is None:
            return False
        return await scheduler.is_busy(session_key)


class _RuntimeSystemActivationSink:
    def __init__(self, runtime: AgentRuntime) -> None:
        self._runtime = runtime

    async def enqueue(self, request: SystemActivationRequest) -> str | None:
        session = self._runtime.session(
            agent=_agent_from_activation(request, self._runtime.agent_names()),
            tenant_key=request.tenant_key,
            session_key=request.session_key,
        )
        receipt = await session.submit_system_activation(request, drain=False)
        return getattr(receipt, "ingress_id", None)
