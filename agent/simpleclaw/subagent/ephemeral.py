"""Default ephemeral subagent runner for the Runtime SDK."""

from __future__ import annotations

import json
from typing import TYPE_CHECKING, Mapping

from simpleclaw.context.builder import ContextBuilder
from simpleclaw.core.events import ErrorEvent, TextEvent
from simpleclaw.core.loop import ReactLoop
from simpleclaw.core.messages import Message
from simpleclaw.runtime.services import RuntimeServices
from simpleclaw.sdk.assembly import (
    bind_tool_context,
    bind_tool_for_context,
    build_context_builder,
    register_turn_tool_search,
)
from simpleclaw.sdk.assembler import (
    AgentTurnContext,
    load_tool_exposure_state,
    resolve_tool_availability_state,
)
from simpleclaw.sdk.definition import AgentDefinition
from simpleclaw.sdk.history import SessionHistoryStore
from simpleclaw.subagent.definition import SubagentDefinition
from simpleclaw.subagent.registry import SubagentRegistry
from simpleclaw.subagent.runtime import SubagentArtifact, SubagentRunRequest, SubagentRunResult
from simpleclaw.tools.builtin import ToolSearchTool, register_work_item_tools
from simpleclaw.tools.registry import ToolRegistry
from simpleclaw.workitem.store import WorkItemStore

if TYPE_CHECKING:
    from simpleclaw.harness.approval import ToolApprovalStore
    from simpleclaw.tools.state import ToolStateStore


class DefaultEphemeralSubagentRunner:
    """Run SDK-managed short-lived subagents with the parent agent's harness.

    This runner intentionally supports only ephemeral subagents. Persistent
    business subagents keep their existing business-owned execution path.
    """

    def __init__(
        self,
        *,
        parent_definition: AgentDefinition,
        registry: SubagentRegistry,
        history_store: SessionHistoryStore,
        runtime_services: RuntimeServices,
        invocation_store=None,
        work_item_store: WorkItemStore | None = None,
        tool_state_store: "ToolStateStore | None" = None,
        approval_store: "ToolApprovalStore | None" = None,
    ) -> None:
        self._parent_definition = parent_definition
        self._registry = registry
        self._history_store = history_store
        self._runtime_services = runtime_services
        self._invocation_store = invocation_store
        self._work_item_store = work_item_store
        self._tool_state_store = tool_state_store
        self._approval_store = approval_store

    def supports(self, definition: SubagentDefinition) -> bool:
        return definition.kind == "ephemeral"

    async def __call__(self, request: SubagentRunRequest) -> SubagentRunResult:
        definition = self._registry.require(request.subagent_name)
        return await self.execute(request, definition)

    async def execute(
        self,
        request: SubagentRunRequest,
        definition: SubagentDefinition,
    ) -> SubagentRunResult:
        if not self.supports(definition):
            return SubagentRunResult.skipped(
                request.run_id,
                summary=f"default runner only handles ephemeral subagents: {definition.kind}",
            )

        history = await self._load_history(request, definition)
        context_builder = self._build_context_builder(request, definition)
        tool_registry = await self._build_tool_registry(request, definition, context_builder)
        loop = ReactLoop(
            llm=self._parent_definition.llm,
            tool_registry=tool_registry,
            max_iterations=definition.max_turns or self._parent_definition.max_iterations,
            context_builder=context_builder,
            compressor=None,
        )
        loop.messages = history

        prompt = _build_ephemeral_prompt(request, definition)
        reply_parts: list[str] = []
        error: str | None = None
        async for event in loop.run(
            prompt,
            query=request.objective,
            persist_user_input=True,
            context_metadata={
                "subagent_run_id": request.run_id,
                "subagent_name": definition.name,
                "subagent_kind": definition.kind,
                "context_policy": definition.context_policy,
                "result_contract": definition.result_contract,
                "parent_session_key": request.input_refs.get("parent_session_key"),
                "trace_id": request.trace_id,
            },
        ):
            if isinstance(event, TextEvent):
                reply_parts.append(event.token)
            elif isinstance(event, ErrorEvent):
                error = event.message

        if self._tool_state_store is not None and tool_registry.exposure_state is not None:
            await self._tool_state_store.save_exposure(
                tenant_key=request.tenant_key,
                session_key=request.session_key,
                agent_name=_subagent_state_name(self._parent_definition, definition),
                state=tool_registry.exposure_state,
            )

        reply_text = "".join(reply_parts).strip()
        if error:
            return SubagentRunResult.failed(
                request.run_id,
                error,
                summary="ephemeral subagent failed",
            )

        artifacts = _build_artifacts(request, definition, reply_text)
        return SubagentRunResult.completed(
            request.run_id,
            summary=_summarize_reply(reply_text),
            reply_text=reply_text if definition.result_contract == "reply_text" else "",
            artifacts=artifacts,
            read_refs={
                "parent_session_key": request.input_refs.get("parent_session_key"),
                "context_policy": definition.context_policy,
            },
            metadata={
                "subagent_name": definition.name,
                "subagent_kind": definition.kind,
                "result_contract": definition.result_contract,
            },
        )

    async def _load_history(
        self,
        request: SubagentRunRequest,
        definition: SubagentDefinition,
    ) -> list[Message]:
        if definition.context_policy != "inherit_parent_history":
            return []
        parent_session_key = str(request.input_refs.get("parent_session_key") or request.session_key)
        snapshot = await self._history_store.load_messages(
            tenant_key=request.tenant_key,
            session_key=parent_session_key,
        )
        return list(snapshot.messages)

    def _build_context_builder(
        self,
        request: SubagentRunRequest,
        definition: SubagentDefinition,
    ) -> ContextBuilder:
        if definition.context_policy == "inherit_parent_system":
            return build_context_builder(
                self._parent_definition,
                tenant_key=request.tenant_key,
                session_key=request.session_key,
                work_item_store=self._work_item_store,
            )
        return ContextBuilder(
            stable_sections=[
                _ephemeral_system_prompt(definition),
            ],
            tenant_key=request.tenant_key,
            cache_lane=f"subagent:{definition.name}",
            cache_session_key=request.session_key,
        )

    async def _build_tool_registry(
        self,
        request: SubagentRunRequest,
        definition: SubagentDefinition,
        context_builder: ContextBuilder,
    ) -> ToolRegistry:
        turn_context = AgentTurnContext(
            agent_name=self._parent_definition.name,
            tenant_key=request.tenant_key,
            session_key=request.session_key,
            ingress_id=request.run_id,
            message_type="subagent_run",
            turn_kind="subagent",
            source="subagent",
            payload_json=dict(request.payload or {}),
            metadata={
                "subagent_name": definition.name,
                "subagent_kind": definition.kind,
                "parent_session_key": request.input_refs.get("parent_session_key"),
            },
        )
        exposure_state = await load_tool_exposure_state(
            self._parent_definition,
            turn_context,
            tool_state_store=self._tool_state_store,
            state_agent_name=_subagent_state_name(self._parent_definition, definition),
        )
        availability_state = await resolve_tool_availability_state(
            self._parent_definition,
            turn_context,
        )
        registry = ToolRegistry(
            runtime_services=self._runtime_services,
            tool_lifecycle=self._parent_definition.tool_lifecycle,
            permission_policy=self._parent_definition.tool_permission_policy,
            approval_store=self._approval_store,
            invocation_store=self._parent_definition.invocation_store or self._invocation_store,
            exposure_state=exposure_state,
            availability_state=availability_state,
        )
        for tool in _select_tools(self._parent_definition, definition):
            if self._parent_definition.enable_tool_search and isinstance(tool, ToolSearchTool):
                continue
            bound_tool = bind_tool_for_context(
                tool,
                agent_name=_subagent_state_name(self._parent_definition, definition),
                tenant_key=request.tenant_key,
                session_key=request.session_key,
                context_builder=context_builder,
                origin_session_key=str(request.input_refs.get("parent_session_key") or request.session_key),
            )
            registry.register(bound_tool)
        effective_work_item_store = self._parent_definition.work_item_store or (
            self._work_item_store if self._parent_definition.enable_work_items else None
        )
        if effective_work_item_store is not None:
            register_work_item_tools(registry, effective_work_item_store)
            for tool in registry.tools:
                if getattr(tool, "tool_category", "") == "runtime_governance":
                    bind_tool_context(
                        tool,
                        agent_name=_subagent_state_name(self._parent_definition, definition),
                        tenant_key=request.tenant_key,
                        session_key=request.session_key,
                        context_builder=context_builder,
                        origin_session_key=str(request.input_refs.get("parent_session_key") or request.session_key),
                    )
        if self._parent_definition.enable_tool_search:
            register_turn_tool_search(
                registry,
                agent_name=_subagent_state_name(self._parent_definition, definition),
                tenant_key=request.tenant_key,
                session_key=request.session_key,
                context_builder=context_builder,
                origin_session_key=str(
                    request.input_refs.get("parent_session_key") or request.session_key
                ),
            )
        return registry


def _subagent_state_name(
    parent_definition: AgentDefinition,
    definition: SubagentDefinition,
) -> str:
    return f"{parent_definition.name}:subagent:{definition.name}"


def _select_tools(
    parent_definition: AgentDefinition,
    subagent_definition: SubagentDefinition,
):
    policy = subagent_definition.tool_policy
    if not policy.inherit_parent_tools and not policy.allowed_tools:
        return []

    allowed = set(policy.allowed_tools or [])
    disallowed = set(policy.disallowed_tools or [])
    selected = []
    for tool in parent_definition.tools:
        if allowed:
            include = tool.name in allowed
        elif policy.inherit_parent_tools:
            include = True
        else:
            include = False
        if tool.name in disallowed:
            include = False
        if include:
            selected.append(tool)
    return selected


def _ephemeral_system_prompt(definition: SubagentDefinition) -> str:
    parts = [
        "# Ephemeral Subagent",
        "You are a short-lived worker subagent. Complete only the assigned objective.",
        "Do not ask the user follow-up questions. Do not delegate to other subagents.",
        "Return concise, factual output that the parent agent can consume.",
    ]
    if definition.description:
        parts.append(f"Description: {definition.description}")
    if definition.when_to_use:
        parts.append(f"When to use: {definition.when_to_use}")
    if definition.result_contract == "artifact_summary":
        parts.append("Output a compact summary with relevant evidence and any uncertainty.")
    return "\n\n".join(parts)


def _build_ephemeral_prompt(
    request: SubagentRunRequest,
    definition: SubagentDefinition,
) -> str:
    packet = {
        "objective": request.objective,
        "context_policy": definition.context_policy,
        "result_contract": definition.result_contract,
        "input_refs": request.input_refs,
        "payload": _safe_payload(request.payload),
    }
    return (
        "Run this subagent task and report the result to the parent agent.\n\n"
        f"Task packet:\n{json.dumps(packet, ensure_ascii=False, indent=2)}"
    )


def _safe_payload(payload: Mapping) -> dict:
    data = dict(payload or {})
    data.pop("definition", None)
    return data


def _build_artifacts(
    request: SubagentRunRequest,
    definition: SubagentDefinition,
    reply_text: str,
) -> list[SubagentArtifact]:
    if definition.result_contract != "artifact_summary":
        return []
    return [
        SubagentArtifact(
            run_id=request.run_id,
            artifact_type="summary",
            content=reply_text,
            owner_type=request.owner_type,
            owner_id=request.owner_id,
            metadata={
                "subagent_name": definition.name,
                "result_contract": definition.result_contract,
            },
            source_refs={
                "input_refs": dict(request.input_refs or {}),
            },
        )
    ]


def _summarize_reply(reply_text: str) -> str:
    text = " ".join(str(reply_text or "").split())
    if not text:
        return "ephemeral subagent completed"
    return text[:160]
