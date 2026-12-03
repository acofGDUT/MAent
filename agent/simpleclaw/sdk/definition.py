"""Declarative agent definitions for the Runtime SDK."""

from __future__ import annotations

from collections.abc import Callable
from dataclasses import dataclass, field
from typing import TYPE_CHECKING

from simpleclaw.context.providers import (
    AttentionProvider,
    DynamicContextProvider,
    StablePromptProvider,
)

if TYPE_CHECKING:
    from simpleclaw.context.compressor import ContextCompressor
    from simpleclaw.context.emission import AttentionEmissionStore
    from simpleclaw.harness.approval import ToolPermissionPolicy
    from simpleclaw.harness.lifecycle import ToolLifecycle
    from simpleclaw.llm.base import LLMProvider
    from simpleclaw.memory.base import Memory
    from simpleclaw.mcp import MCPHub, MCPResourceBinding
    from simpleclaw.runtime.completion import RuntimeCompletionRenderer
    from simpleclaw.skills import SkillRegistry
    from simpleclaw.subagent.base import SubagentBase
    from simpleclaw.subagent.definition import SubagentDefinition
    from simpleclaw.tools.base import Tool
    from simpleclaw.tools.invocation import ToolInvocationStore
    from simpleclaw.tools.state import ToolAvailabilityPolicy
    from simpleclaw.workitem.store import WorkItemStore


@dataclass(slots=True)
class AgentDefinition:
    """A declarative description of one agent lane.

    This object is intentionally not executable. It declares what harness
    capabilities the agent needs; the SDK builder/assembly layer turns those
    declarations into ContextBuilder, ToolRegistry, RuntimeServices, MCP
    proxies, and session entries.
    """

    name: str
    llm: "LLMProvider"
    stable_sections: list[str] = field(default_factory=list)

    stable_prompt_providers: list[StablePromptProvider] = field(default_factory=list)
    dynamic_context_providers: list[DynamicContextProvider] = field(default_factory=list)
    attention_providers: list[AttentionProvider] = field(default_factory=list)
    attention_emission_store: "AttentionEmissionStore | None" = None
    enable_runtime_completions: bool = False
    runtime_completion_renderer: "RuntimeCompletionRenderer | None" = None

    # Long-term memory read path. The factory is called at session assembly time
    # so applications can bind tenant/session scoped stores without making
    # AgentDefinition itself tenant-specific.
    memory_factory: Callable[..., "Memory | None"] | None = None
    memory_top_k: int = 20
    memory_context_source: str = "memory"

    enable_work_items: bool = False
    work_item_store: "WorkItemStore | None" = None

    tools: list["Tool"] = field(default_factory=list)
    tool_lifecycle: "ToolLifecycle | None" = None
    tool_permission_policy: "ToolPermissionPolicy | None" = None
    tool_availability_policy: "ToolAvailabilityPolicy | None" = None
    enable_tool_search: bool = True
    initial_exposed_tools: set[str] = field(default_factory=set)
    disabled_tools: set[str] = field(default_factory=set)
    invocation_store: "ToolInvocationStore | None" = None

    skill_registry: "SkillRegistry | None" = None
    include_skill_index: bool = False

    mcp_hub: "MCPHub | None" = None
    mcp_resource_bindings: list["MCPResourceBinding"] = field(default_factory=list)

    subagents: list["SubagentBase | SubagentDefinition"] = field(default_factory=list)
    compressor: "ContextCompressor | None" = None

    cache_lane: str | None = None
    max_iterations: int = 20
    metadata: dict = field(default_factory=dict)

    def __post_init__(self) -> None:
        name = str(self.name or "").strip()
        if not name:
            raise ValueError("AgentDefinition.name is required")
        self.name = name
        self.stable_sections = [s for s in self.stable_sections if str(s or "").strip()]
        if self.max_iterations <= 0:
            raise ValueError("AgentDefinition.max_iterations must be positive")
        if self.memory_top_k <= 0:
            raise ValueError("AgentDefinition.memory_top_k must be positive")
        self.memory_context_source = str(self.memory_context_source or "memory").strip() or "memory"
        self.initial_exposed_tools = _clean_names(self.initial_exposed_tools)
        self.disabled_tools = _clean_names(self.disabled_tools)

    @property
    def effective_cache_lane(self) -> str:
        return str(self.cache_lane or self.name).strip() or "agent"


def _clean_names(values: set[str]) -> set[str]:
    return {
        str(value or "").strip()
        for value in values
        if str(value or "").strip()
    }
