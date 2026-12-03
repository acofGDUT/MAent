"""Assembly helpers that map AgentDefinition into harness primitives."""

from __future__ import annotations

import copy
import inspect
from typing import TYPE_CHECKING

from simpleclaw.context.builder import ContextBuilder
from simpleclaw.context.providers import MemoryDynamicContextProvider
from simpleclaw.mcp import MCPResourceProvider, register_mcp_tools
from simpleclaw.runtime.completion import RuntimeCompletionAttentionProvider
from simpleclaw.runtime.services import RuntimeServices
from simpleclaw.subagent.registry import SubagentRegistry
from simpleclaw.tools.base import Tool
from simpleclaw.tools.builtin import ToolSearchTool, register_tool_search, register_work_item_tools
from simpleclaw.tools.registry import ToolRegistry
from simpleclaw.workitem import WorkItemAttentionProvider, WorkItemPromptProvider

from simpleclaw.sdk.definition import AgentDefinition

if TYPE_CHECKING:
    from simpleclaw.harness.approval import ToolApprovalStore
    from simpleclaw.memory.base import Memory
    from simpleclaw.runtime.completion import RuntimeCompletionEventStore
    from simpleclaw.tools.catalog import ToolAvailabilityState, ToolExposureState
    from simpleclaw.tools.invocation import ToolInvocationStore
    from simpleclaw.workitem.store import WorkItemStore


def build_context_builder(
    definition: AgentDefinition,
    *,
    tenant_key: str,
    session_key: str,
    work_item_store: "WorkItemStore | None" = None,
    completion_event_store: "RuntimeCompletionEventStore | None" = None,
) -> ContextBuilder:
    stable_prompt_providers = list(definition.stable_prompt_providers)
    dynamic_providers = list(definition.dynamic_context_providers)
    attention_providers = list(definition.attention_providers)
    effective_work_item_store = _effective_work_item_store(definition, work_item_store)
    if effective_work_item_store is not None:
        stable_prompt_providers.append(WorkItemPromptProvider())
        attention_providers.append(WorkItemAttentionProvider(effective_work_item_store))
    if definition.enable_runtime_completions and completion_event_store is not None:
        attention_providers.append(RuntimeCompletionAttentionProvider(
            store=completion_event_store,
            renderer=definition.runtime_completion_renderer,
        ))
    memory_provider = _build_memory_provider(
        definition,
        tenant_key=tenant_key,
        session_key=session_key,
    )
    if memory_provider is not None:
        dynamic_providers.append(memory_provider)
    if definition.mcp_hub is not None and definition.mcp_resource_bindings:
        dynamic_providers.append(MCPResourceProvider(
            hub=definition.mcp_hub,
            bindings=list(definition.mcp_resource_bindings),
        ))

    return ContextBuilder(
        stable_sections=list(definition.stable_sections),
        stable_prompt_providers=stable_prompt_providers,
        dynamic_context_providers=dynamic_providers,
        attention_providers=attention_providers,
        attention_emission_store=definition.attention_emission_store,
        skill_registry=definition.skill_registry,
        include_skill_index=definition.include_skill_index,
        tenant_key=tenant_key,
        cache_lane=definition.effective_cache_lane,
        cache_session_key=session_key,
    )


def build_subagent_registry(definition: AgentDefinition) -> SubagentRegistry:
    """Build the capability registry for an agent definition."""

    return SubagentRegistry(definition.subagents)


def _build_memory_provider(
    definition: AgentDefinition,
    *,
    tenant_key: str,
    session_key: str,
) -> MemoryDynamicContextProvider | None:
    factory = definition.memory_factory
    if factory is None:
        return None
    memory = _call_memory_factory(
        factory,
        tenant_key=tenant_key,
        session_key=session_key,
        agent_name=definition.name,
        cache_lane=definition.effective_cache_lane,
    )
    if memory is None:
        return None
    return MemoryDynamicContextProvider(
        memory=memory,
        top_k=definition.memory_top_k,
        source=definition.memory_context_source,
    )


def _call_memory_factory(factory, **kwargs) -> "Memory | None":
    """Call memory factories with stable keyword names and a small positional fallback."""

    try:
        signature = inspect.signature(factory)
    except (TypeError, ValueError):
        return factory(**kwargs)

    params = list(signature.parameters.values())
    if any(param.kind == inspect.Parameter.VAR_KEYWORD for param in params):
        return factory(**kwargs)

    accepted = {
        param.name
        for param in params
        if param.kind in {
            inspect.Parameter.KEYWORD_ONLY,
            inspect.Parameter.POSITIONAL_OR_KEYWORD,
        }
    }
    call_kwargs = {key: value for key, value in kwargs.items() if key in accepted}

    missing_required_positionals = [
        param
        for param in params
        if param.kind in {
            inspect.Parameter.POSITIONAL_ONLY,
            inspect.Parameter.POSITIONAL_OR_KEYWORD,
        }
        and param.default is inspect.Parameter.empty
        and param.name not in call_kwargs
    ]
    if missing_required_positionals:
        fallback_values = [
            kwargs["tenant_key"],
            kwargs["session_key"],
            kwargs["agent_name"],
            kwargs["cache_lane"],
        ]
        args = fallback_values[:len(missing_required_positionals)]
        return factory(*args, **call_kwargs)

    return factory(**call_kwargs)


def build_tool_registry(
    definition: AgentDefinition,
    *,
    runtime_services: RuntimeServices | None,
    tenant_key: str,
    session_key: str,
    context_builder: ContextBuilder | None = None,
    origin_session_key: str | None = None,
    invocation_store: "ToolInvocationStore | None" = None,
    work_item_store: "WorkItemStore | None" = None,
    exposure_state: "ToolExposureState | None" = None,
    availability_state: "ToolAvailabilityState | None" = None,
    approval_store: "ToolApprovalStore | None" = None,
) -> ToolRegistry:
    registry = ToolRegistry(
        runtime_services=runtime_services,
        tool_lifecycle=definition.tool_lifecycle,
        permission_policy=definition.tool_permission_policy,
        approval_store=approval_store,
        invocation_store=definition.invocation_store or invocation_store,
        exposure_state=exposure_state,
        availability_state=availability_state,
    )
    for tool in definition.tools:
        # tool_search owns references to one concrete catalog and exposure state;
        # create it after this turn's registry has been assembled.
        if definition.enable_tool_search and isinstance(tool, ToolSearchTool):
            continue
        bound_tool = bind_tool_for_context(
            tool,
            agent_name=definition.name,
            tenant_key=tenant_key,
            session_key=session_key,
            context_builder=context_builder,
            origin_session_key=origin_session_key or session_key,
        )
        registry.register(bound_tool)
    if definition.mcp_hub is not None:
        existing_names = set(registry.tool_names)
        register_mcp_tools(registry, definition.mcp_hub)
        for tool in registry.tools:
            if tool.name not in existing_names:
                bind_tool_context(
                    tool,
                    agent_name=definition.name,
                    tenant_key=tenant_key,
                    session_key=session_key,
                    context_builder=context_builder,
                    origin_session_key=origin_session_key or session_key,
                )
    effective_work_item_store = _effective_work_item_store(definition, work_item_store)
    if effective_work_item_store is not None:
        register_work_item_tools(registry, effective_work_item_store)
        for tool in registry.tools:
            if getattr(tool, "tool_category", "") == "runtime_governance":
                bind_tool_context(
                    tool,
                    agent_name=definition.name,
                    tenant_key=tenant_key,
                    session_key=session_key,
                    context_builder=context_builder,
                    origin_session_key=origin_session_key or session_key,
                )
    if definition.enable_tool_search:
        register_turn_tool_search(
            registry,
            agent_name=definition.name,
            tenant_key=tenant_key,
            session_key=session_key,
            context_builder=context_builder,
            origin_session_key=origin_session_key or session_key,
        )
    return registry


def register_turn_tool_search(
    registry: ToolRegistry,
    *,
    agent_name: str,
    tenant_key: str,
    session_key: str,
    context_builder: ContextBuilder | None = None,
    origin_session_key: str | None = None,
) -> None:
    """Create tool_search against the current turn's catalog and state."""

    exposure_state = registry.exposure_state
    if exposure_state is None or "tool_search" in registry.tool_names:
        return
    eligible = set(registry.eligible_tool_names())
    has_deferred = any(
        descriptor.should_defer and descriptor.name in eligible
        for descriptor in registry.catalog.descriptors()
    )
    if not has_deferred:
        return
    register_tool_search(registry, exposure_state)
    tool = registry.catalog.get("tool_search")
    if tool is not None:
        bind_tool_context(
            tool,
            agent_name=agent_name,
            tenant_key=tenant_key,
            session_key=session_key,
            context_builder=context_builder,
            origin_session_key=origin_session_key or session_key,
        )


def _effective_work_item_store(
    definition: AgentDefinition,
    store: "WorkItemStore | None",
) -> "WorkItemStore | None":
    if definition.work_item_store is not None:
        return definition.work_item_store
    if definition.enable_work_items:
        return store
    return None


def bind_tool_for_context(
    tool: Tool,
    *,
    agent_name: str | None = None,
    tenant_key: str,
    session_key: str,
    context_builder: ContextBuilder | None = None,
    origin_session_key: str | None = None,
) -> Tool:
    """Return a session-bound tool instance without mutating the definition tool.

    AgentDefinition.tools can be shared across sessions. Binding tenant/session
    context directly onto those original instances would make concurrent sessions
    race on _tenant_key/_session_key. A shallow copy keeps configuration and
    backing clients shared while making runtime context attributes request-local.
    """

    bound = clone_tool_for_context(tool)
    bind_tool_context(
        bound,
        agent_name=agent_name,
        tenant_key=tenant_key,
        session_key=session_key,
        context_builder=context_builder,
        origin_session_key=origin_session_key,
    )
    return bound


def clone_tool_for_context(tool: Tool) -> Tool:
    cloner = getattr(tool, "clone_for_context", None)
    if callable(cloner):
        cloned = cloner()
    else:
        cloned = copy.copy(tool)
    if cloned is tool:
        raise RuntimeError(f"Tool '{tool.name}' clone_for_context returned the original instance")
    return cloned


def bind_tool_context(
    tool: Tool,
    *,
    agent_name: str | None = None,
    tenant_key: str,
    session_key: str,
    context_builder: ContextBuilder | None = None,
    origin_session_key: str | None = None,
) -> None:
    """Attach tenant/session facts to a tool before it enters the registry.

    Existing business tools often expose set_context(); generic tools are still
    observable by ToolExecutionRuntime through the private context attributes.
    """

    setattr(tool, "_agent_name", agent_name)
    setattr(tool, "_tenant_key", tenant_key)
    setattr(tool, "_session_key", session_key)
    setattr(tool, "_origin_session_key", origin_session_key or session_key)
    if context_builder is not None:
        setattr(tool, "_context_builder", context_builder)

    setter = getattr(tool, "set_context", None)
    if not callable(setter):
        return

    kwargs = {
        "agent_name": agent_name,
        "tenant_key": tenant_key,
        "session_key": session_key,
        "origin_session_key": origin_session_key or session_key,
        "context_builder": context_builder,
    }
    try:
        signature = inspect.signature(setter)
        if any(param.kind == inspect.Parameter.VAR_KEYWORD for param in signature.parameters.values()):
            accepted = set(kwargs)
        else:
            accepted = {
                name
                for name in signature.parameters
                if name != "self"
            }
    except (TypeError, ValueError):
        accepted = set(kwargs)
    try:
        setter(**{key: value for key, value in kwargs.items() if key in accepted})
    except TypeError:
        # Some legacy tools only accept positional or partial context. The private
        # attributes above still keep ToolExecutionRuntime correctly wired.
        return
