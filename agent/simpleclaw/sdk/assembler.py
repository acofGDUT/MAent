"""Agent assembly extension points for the Runtime SDK.

The default SDK path can assemble simple agents directly from AgentDefinition.
Business agents can provide an AgentAssembler when context/tools must be
derived from per-turn state that is not part of the framework contract.
"""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import TYPE_CHECKING, Any, Protocol, Sequence

from simpleclaw.sdk.assembly import build_context_builder, build_tool_registry
from simpleclaw.tools.catalog import ToolAvailabilityState, ToolExposureState
from simpleclaw.tools.state import DefaultToolAvailabilityPolicy

if TYPE_CHECKING:
    from simpleclaw.context.builder import ContextBuilder
    from simpleclaw.runtime.completion import RuntimeCompletionEventStore
    from simpleclaw.runtime.services import RuntimeServices
    from simpleclaw.runtime.session_ingress_protocol import SessionIngressItem
    from simpleclaw.sdk.definition import AgentDefinition
    from simpleclaw.tools.invocation import ToolInvocationStore
    from simpleclaw.tools.base import Tool
    from simpleclaw.harness.approval import ToolApprovalStore
    from simpleclaw.tools.state import ToolStateStore
    from simpleclaw.tools.registry import ToolRegistry
    from simpleclaw.workitem.store import WorkItemStore


@dataclass(frozen=True, slots=True)
class AgentTurnContext:
    """Framework-level context for assembling one agent turn.

    This intentionally contains generic runtime facts plus untyped payload and
    metadata bags. Business layers may derive a typed runtime profile from it
    without adding business-specific fields to the SDK.
    """

    agent_name: str
    tenant_key: str
    session_key: str
    ingress_id: str
    message_type: str
    turn_kind: str
    source: str
    payload_json: dict[str, Any] = field(default_factory=dict)
    metadata: dict[str, Any] = field(default_factory=dict)

    @classmethod
    def from_ingress(
        cls,
        item: "SessionIngressItem",
        *,
        definition: "AgentDefinition",
    ) -> "AgentTurnContext":
        tenant_key = str(item.tenant_key or "")
        payload = dict(item.payload_json or {})
        payload_metadata = payload.get("metadata")
        metadata = {
            "agent": definition.name,
            "tenant_key": tenant_key,
            "session_key": item.session_key,
            "ingress_id": item.ingress_id,
            "message_type": item.message_type,
            "turn_kind": item.turn_kind,
            "source": item.source,
            **dict(definition.metadata or {}),
            **(dict(payload_metadata) if isinstance(payload_metadata, dict) else {}),
        }
        return cls(
            agent_name=definition.name,
            tenant_key=tenant_key,
            session_key=item.session_key,
            ingress_id=item.ingress_id,
            message_type=item.message_type,
            turn_kind=item.turn_kind,
            source=item.source,
            payload_json=payload,
            metadata=metadata,
        )


class AgentAssembler(Protocol):
    """Build per-turn harness primitives for an AgentDefinition."""

    async def build_context_builder(
        self,
        definition: "AgentDefinition",
        turn_context: AgentTurnContext,
        *,
        work_item_store: "WorkItemStore | None" = None,
        completion_event_store: "RuntimeCompletionEventStore | None" = None,
    ) -> "ContextBuilder":
        ...

    async def build_tool_registry(
        self,
        definition: "AgentDefinition",
        turn_context: AgentTurnContext,
        *,
        runtime_services: "RuntimeServices | None",
        context_builder: "ContextBuilder | None" = None,
        invocation_store: "ToolInvocationStore | None" = None,
        work_item_store: "WorkItemStore | None" = None,
        tool_state_store: "ToolStateStore | None" = None,
        approval_store: "ToolApprovalStore | None" = None,
    ) -> "ToolRegistry":
        ...


class DefaultAgentAssembler:
    """Default static AgentDefinition assembler used by the SDK."""

    async def build_context_builder(
        self,
        definition: "AgentDefinition",
        turn_context: AgentTurnContext,
        *,
        work_item_store: "WorkItemStore | None" = None,
        completion_event_store: "RuntimeCompletionEventStore | None" = None,
    ) -> "ContextBuilder":
        return build_context_builder(
            definition,
            tenant_key=turn_context.tenant_key,
            session_key=turn_context.session_key,
            work_item_store=work_item_store,
            completion_event_store=completion_event_store,
        )

    async def build_tool_registry(
        self,
        definition: "AgentDefinition",
        turn_context: AgentTurnContext,
        *,
        runtime_services: "RuntimeServices | None",
        context_builder: "ContextBuilder | None" = None,
        invocation_store: "ToolInvocationStore | None" = None,
        work_item_store: "WorkItemStore | None" = None,
        tool_state_store: "ToolStateStore | None" = None,
        approval_store: "ToolApprovalStore | None" = None,
    ) -> "ToolRegistry":
        origin_session_key = _optional_str(turn_context.payload_json.get("origin_session_key"))
        exposure_state = await load_tool_exposure_state(
            definition,
            turn_context,
            tool_state_store=tool_state_store,
        )
        availability_state = await resolve_tool_availability_state(definition, turn_context)
        return build_tool_registry(
            definition,
            runtime_services=runtime_services,
            tenant_key=turn_context.tenant_key,
            session_key=turn_context.session_key,
            context_builder=context_builder,
            origin_session_key=origin_session_key or turn_context.session_key,
            invocation_store=invocation_store,
            work_item_store=work_item_store,
            exposure_state=exposure_state,
            availability_state=availability_state,
            approval_store=approval_store,
        )


def _optional_str(value: object) -> str:
    return str(value).strip() if value is not None else ""


async def load_tool_exposure_state(
    definition: "AgentDefinition",
    turn_context: AgentTurnContext,
    *,
    tool_state_store: "ToolStateStore | None",
    state_agent_name: str | None = None,
) -> ToolExposureState:
    state = None
    if tool_state_store is not None:
        state = await tool_state_store.load_exposure(
            tenant_key=turn_context.tenant_key,
            session_key=turn_context.session_key,
            agent_name=state_agent_name or definition.name,
        )
    if state is None:
        state = ToolExposureState()
    state.expose(*definition.initial_exposed_tools)
    return state


async def resolve_tool_availability_state(
    definition: "AgentDefinition",
    turn_context: AgentTurnContext,
    *,
    tools: "Sequence[Tool] | None" = None,
) -> ToolAvailabilityState:
    policy = definition.tool_availability_policy or DefaultToolAvailabilityPolicy()
    state = await policy.resolve(
        turn_context,
        definition.tools if tools is None else tools,
    )
    if not isinstance(state, ToolAvailabilityState):
        raise TypeError("tool availability policy must return ToolAvailabilityState")
    state.disable(*definition.disabled_tools)
    return state
