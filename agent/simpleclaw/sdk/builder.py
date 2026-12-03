"""Builder for assembling AgentRuntime from declarative definitions."""

from __future__ import annotations

from dataclasses import replace
from typing import TYPE_CHECKING

from simpleclaw.runtime.session_ingress_queue import SessionIngressQueue
from simpleclaw.runtime.session_ingress_scheduler import SessionTurnExecutor
from simpleclaw.runtime.services import RuntimeServices

from simpleclaw.sdk.assembly import build_subagent_registry
from simpleclaw.sdk.definition import AgentDefinition
from simpleclaw.sdk.runtime import AgentRuntime
from simpleclaw.sdk.stores import RuntimeStoreBundle
from simpleclaw.sdk.turn_executor import DefaultSessionTurnExecutor

if TYPE_CHECKING:
    from simpleclaw.sdk.assembler import AgentAssembler
    from simpleclaw.runtime.task_queue import InMemoryTaskQueue, RedisTaskQueue
    from simpleclaw.runtime.task_state import RuntimeTaskStore
    from simpleclaw.runtime.completion import RuntimeCompletionEventStore
    from simpleclaw.sdk.history import SessionHistoryStore
    from simpleclaw.subagent.execution import SubagentExecutionAdapter
    from simpleclaw.subagent.store import SubagentRunStore
    from simpleclaw.harness.approval import ToolApprovalStore
    from simpleclaw.tools.invocation import ToolInvocationStore
    from simpleclaw.tools.state import ToolStateStore
    from simpleclaw.workitem.store import WorkItemStore


class AgentRuntimeBuilder:
    """Collect definitions and infrastructure, then build AgentRuntime."""

    def __init__(self) -> None:
        self._definitions: dict[str, AgentDefinition] = {}
        self._stores: RuntimeStoreBundle | None = None
        self._runtime_services: RuntimeServices | None = None
        self._turn_executor: SessionTurnExecutor | None = None
        self._agent_assembler: "AgentAssembler | None" = None
        self._subagent_execution_adapters: dict[str, list["SubagentExecutionAdapter"]] = {}

    def add_agent(self, definition: AgentDefinition) -> "AgentRuntimeBuilder":
        if definition.name in self._definitions:
            raise ValueError(f"duplicate agent definition: {definition.name}")
        self._definitions[definition.name] = definition
        return self

    def with_stores(self, stores: RuntimeStoreBundle) -> "AgentRuntimeBuilder":
        self._stores = stores
        return self

    def with_task_queue(
        self,
        task_queue: "InMemoryTaskQueue | RedisTaskQueue",
        *,
        task_state_store: "RuntimeTaskStore | None" = None,
        action_usage_store: object | None = None,
    ) -> "AgentRuntimeBuilder":
        current = self._stores or RuntimeStoreBundle.in_memory()
        self._stores = replace(
            current,
            task_queue=task_queue,
            task_state_store=task_state_store if task_state_store is not None else current.task_state_store,
            action_usage_store=action_usage_store if action_usage_store is not None else current.action_usage_store,
        )
        return self

    def with_runtime_services(self, services: RuntimeServices) -> "AgentRuntimeBuilder":
        self._runtime_services = services
        return self

    def with_invocation_store(self, store: "ToolInvocationStore | None") -> "AgentRuntimeBuilder":
        current = self._stores or RuntimeStoreBundle.in_memory()
        self._stores = replace(current, invocation_store=store)
        return self

    def with_work_item_store(self, store: "WorkItemStore | None") -> "AgentRuntimeBuilder":
        current = self._stores or RuntimeStoreBundle.in_memory()
        self._stores = replace(current, work_item_store=store)
        return self

    def with_session_history_store(self, store: "SessionHistoryStore | None") -> "AgentRuntimeBuilder":
        current = self._stores or RuntimeStoreBundle.in_memory()
        self._stores = replace(current, session_history_store=store)
        return self

    def with_subagent_run_store(self, store: "SubagentRunStore | None") -> "AgentRuntimeBuilder":
        current = self._stores or RuntimeStoreBundle.in_memory()
        self._stores = replace(current, subagent_run_store=store)
        return self

    def with_completion_event_store(
        self,
        store: "RuntimeCompletionEventStore | None",
    ) -> "AgentRuntimeBuilder":
        current = self._stores or RuntimeStoreBundle.in_memory()
        self._stores = replace(current, completion_event_store=store)
        return self

    def with_tool_state_store(self, store: "ToolStateStore | None") -> "AgentRuntimeBuilder":
        current = self._stores or RuntimeStoreBundle.in_memory()
        self._stores = replace(current, tool_state_store=store)
        return self

    def with_tool_approval_store(self, store: "ToolApprovalStore | None") -> "AgentRuntimeBuilder":
        current = self._stores or RuntimeStoreBundle.in_memory()
        self._stores = replace(current, tool_approval_store=store)
        return self

    def with_turn_executor(self, executor: SessionTurnExecutor) -> "AgentRuntimeBuilder":
        self._turn_executor = executor
        return self

    def with_agent_assembler(self, assembler: "AgentAssembler") -> "AgentRuntimeBuilder":
        """Use a custom per-turn assembler for default SDK turn execution.

        Applications with business-specific runtime profiles can use this hook
        to decide how ContextBuilder and ToolRegistry are built for each turn.
        It is ignored when with_turn_executor() supplies a fully custom turn
        executor.
        """
        self._agent_assembler = assembler
        return self

    def with_subagent_execution_adapter(
        self,
        agent: str,
        adapter: "SubagentExecutionAdapter",
    ) -> "AgentRuntimeBuilder":
        key = str(agent or "").strip()
        if not key:
            raise ValueError("agent is required for subagent execution adapter")
        self._subagent_execution_adapters.setdefault(key, []).append(adapter)
        return self

    def build(self) -> AgentRuntime:
        if not self._definitions:
            raise ValueError("AgentRuntimeBuilder requires at least one AgentDefinition")

        stores = self._stores or RuntimeStoreBundle.in_memory()
        runtime_services = self._runtime_services or RuntimeServices(
            task_queue=stores.task_queue,
            task_state_store=stores.task_state_store,
            action_usage_store=stores.action_usage_store,
        )
        fallback_stores = RuntimeStoreBundle.in_memory()
        session_ingress_store = stores.session_ingress_store or fallback_stores.session_ingress_store
        if session_ingress_store is None:
            raise RuntimeError("session ingress store is not configured")
        session_history_store = stores.session_history_store or fallback_stores.session_history_store
        session_turn_result_store = stores.session_turn_result_store or fallback_stores.session_turn_result_store
        completion_event_store = stores.completion_event_store or fallback_stores.completion_event_store
        subagent_run_store = stores.subagent_run_store or fallback_stores.subagent_run_store
        tool_state_store = stores.tool_state_store or fallback_stores.tool_state_store
        tool_approval_store = stores.tool_approval_store or fallback_stores.tool_approval_store
        work_item_store = stores.work_item_store or fallback_stores.work_item_store
        stores = replace(
            stores,
            session_ingress_store=session_ingress_store,
            session_history_store=session_history_store,
            session_turn_result_store=session_turn_result_store,
            completion_event_store=completion_event_store,
            subagent_run_store=subagent_run_store,
            tool_state_store=tool_state_store,
            tool_approval_store=tool_approval_store,
            work_item_store=work_item_store,
        )
        turn_executor = self._turn_executor or DefaultSessionTurnExecutor(
            definitions=self._definitions,
            stores=stores,
            runtime_services=runtime_services,
            assembler=self._agent_assembler,
        )
        subagent_registries = {
            name: build_subagent_registry(definition)
            for name, definition in self._definitions.items()
        }

        return AgentRuntime(
            definitions=dict(self._definitions),
            stores=stores,
            runtime_services=runtime_services,
            ingress_queue=SessionIngressQueue(session_ingress_store),
            subagent_registries=subagent_registries,
            subagent_execution_adapters=self._subagent_execution_adapters,
            turn_executor=turn_executor,
        )
