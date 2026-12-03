"""Mojing AgentAssembler implementation for SDK runtime wiring."""

from __future__ import annotations

from typing import TYPE_CHECKING

from simpleclaw.sdk import AgentTurnContext
from simpleclaw.sdk.assembly import register_turn_tool_search
from simpleclaw.sdk.assembler import (
    load_tool_exposure_state,
    resolve_tool_availability_state,
)

from Mojing.runtime.profile import MojingRuntimeProfile, MojingRuntimeProfileResolver

if TYPE_CHECKING:
    from simpleclaw.context.builder import ContextBuilder
    from simpleclaw.harness.approval import ToolApprovalStore
    from simpleclaw.runtime.completion import RuntimeCompletionEventStore
    from simpleclaw.runtime.services import RuntimeServices
    from simpleclaw.sdk import AgentDefinition
    from simpleclaw.tools.invocation import ToolInvocationStore
    from simpleclaw.tools.registry import ToolRegistry
    from simpleclaw.tools.state import ToolStateStore
    from simpleclaw.workitem.store import WorkItemStore
    from Mojing.agent.main.main_agent import MainAgent


class MojingAgentAssembler:
    """Bridge SDK assembly to Mojing's existing MainAgent harness."""

    def __init__(
        self,
        *,
        main_agent: "MainAgent",
        profile_resolver: MojingRuntimeProfileResolver | None = None,
        tenant_state_repo: object | None = None,
    ) -> None:
        self._main_agent = main_agent
        self._profile_resolver = profile_resolver or MojingRuntimeProfileResolver(
            tenant_state_repo=tenant_state_repo,
        )
        self._profiles: dict[str, MojingRuntimeProfile] = {}

    async def resolve_profile(self, turn_context: AgentTurnContext) -> MojingRuntimeProfile:
        profile = await self._profile_resolver.resolve(turn_context)
        self._profiles[turn_context.ingress_id] = profile
        return profile

    async def build_context_builder(
        self,
        definition: "AgentDefinition",
        turn_context: AgentTurnContext,
        *,
        work_item_store: "WorkItemStore | None" = None,
        completion_event_store: "RuntimeCompletionEventStore | None" = None,
    ) -> "ContextBuilder":
        del definition, work_item_store, completion_event_store
        profile = await self.resolve_profile(turn_context)
        return await self._main_agent.make_context_builder(
            profile.tenant_key,
            stage=profile.stage,
            capabilities=profile.capabilities,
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
        del work_item_store
        profile = self._profiles.pop(turn_context.ingress_id, None)
        if profile is None:
            profile = await self.resolve_profile(turn_context)
            self._profiles.pop(turn_context.ingress_id, None)
        exposure_state = await load_tool_exposure_state(
            definition,
            turn_context,
            tool_state_store=tool_state_store,
        )
        registry = self._main_agent.make_tool_registry(
            profile.tenant_key,
            stage=profile.stage,
            capabilities=profile.capabilities,
            runtime_services=runtime_services,
            invocation_store=definition.invocation_store or invocation_store,
            permission_policy=definition.tool_permission_policy,
            approval_store=approval_store,
            exposure_state=exposure_state,
        )
        registry.set_availability_state(
            await resolve_tool_availability_state(
                definition,
                turn_context,
                tools=registry.tools,
            )
        )
        self._bind_turn_context(
            registry,
            profile,
            agent_name=definition.name,
            context_builder=context_builder,
        )
        if definition.enable_tool_search:
            register_turn_tool_search(
                registry,
                agent_name=definition.name,
                tenant_key=profile.tenant_key,
                session_key=profile.session_key,
                context_builder=context_builder,
                origin_session_key=profile.origin_session_key,
            )
        return registry

    @staticmethod
    def _bind_turn_context(
        registry: "ToolRegistry",
        profile: MojingRuntimeProfile,
        *,
        agent_name: str,
        context_builder: "ContextBuilder | None",
    ) -> None:
        for tool in registry.tools:
            setattr(tool, "_agent_name", agent_name)
            setattr(tool, "_tenant_key", profile.tenant_key)
            setattr(tool, "_session_key", profile.session_key)
            setattr(tool, "_origin_session_key", profile.origin_session_key)
            setattr(tool, "_context_builder", context_builder)
            if not hasattr(tool, "set_context"):
                continue
            tool.set_context(
                tenant_key=profile.tenant_key,
                session_key=profile.session_key,
                origin_session_key=profile.origin_session_key,
                query=profile.query,
                media=list(profile.media),
                message_id=profile.message_id,
                device_id=profile.device_id,
                device_code=profile.device_code,
                capture_photo_enabled=profile.capture_photo_enabled,
                context_builder=context_builder,
            )
