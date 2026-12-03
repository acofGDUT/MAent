"""Expose MCP tools as governed SimpleClaw tools."""

from __future__ import annotations

import re
from typing import Any

from simpleclaw.mcp.descriptors import MCPToolDescriptor
from simpleclaw.mcp.hub import MCPHub
from simpleclaw.mcp.normalizer import normalize_tool_result
from simpleclaw.mcp.policy import MCPPolicy, MCPResolvedToolPolicy
from simpleclaw.tools.base import Tool, ToolResult
from simpleclaw.tools.registry import ToolRegistry


class MCPToolProxy(Tool):
    """A SimpleClaw Tool that delegates execution to an MCP server."""

    def __init__(
        self,
        *,
        hub: MCPHub,
        descriptor: MCPToolDescriptor,
        exposed_name: str | None = None,
        policy: MCPResolvedToolPolicy | None = None,
    ) -> None:
        self._hub = hub
        self._descriptor = descriptor
        self._policy = policy or hub.policy.resolve_tool(
            descriptor,
            exposed_name=exposed_name or make_mcp_tool_name(descriptor.server_id, descriptor.name),
            server_config=hub.config(descriptor.server_id),
        )

        self.name = exposed_name or make_mcp_tool_name(descriptor.server_id, descriptor.name)
        self.description = _description(descriptor)
        self.parameters = descriptor.input_schema or {"type": "object", "properties": {}}
        self.needs_followup = self._policy.needs_followup
        self.execution_mode = self._policy.execution_mode
        self.tool_category = self._policy.tool_category
        self.always_load = self._policy.exposure == "always"
        self.should_defer = self._policy.exposure == "deferred"
        self.risk_level = self._policy.risk_level
        self.read_only = self._policy.read_only
        self.destructive = self._policy.destructive
        self.requires_approval = self._policy.requires_approval
        self.exposure_scope = self._policy.exposure_scope
        self.search_hint = f"MCP server {descriptor.server_id}: {descriptor.description}".strip()

    @property
    def descriptor(self) -> MCPToolDescriptor:
        return self._descriptor

    async def execute(self, **kwargs: Any) -> ToolResult:
        result = await self._hub.call_tool(
            self._descriptor.server_id,
            self._descriptor.name,
            kwargs,
            timeout_ms=self._policy.timeout_ms,
        )
        return normalize_tool_result(
            result,
            server_id=self._descriptor.server_id,
            tool_name=self._descriptor.name,
            max_output_chars=self._policy.max_output_chars,
        )


def register_mcp_tools(
    registry: ToolRegistry,
    hub: MCPHub,
    *,
    policy: MCPPolicy | None = None,
) -> list[MCPToolProxy]:
    """Register visible MCP tool proxies from current hub snapshots."""
    effective_policy = policy or hub.policy
    registered: list[MCPToolProxy] = []
    existing = set(registry.tool_names)
    for descriptor in hub.tools():
        exposed_name = make_mcp_tool_name(descriptor.server_id, descriptor.name)
        resolved = effective_policy.resolve_tool(
            descriptor,
            exposed_name=exposed_name,
            server_config=hub.config(descriptor.server_id),
        )
        if resolved.exposure == "hidden" or exposed_name in existing:
            continue
        proxy = MCPToolProxy(
            hub=hub,
            descriptor=descriptor,
            exposed_name=exposed_name,
            policy=resolved,
        )
        registry.register(proxy)
        existing.add(exposed_name)
        registered.append(proxy)
    return registered


def make_mcp_tool_name(server_id: str, tool_name: str) -> str:
    return f"mcp__{_sanitize(server_id)}__{_sanitize(tool_name)}"


def _sanitize(value: str) -> str:
    text = str(value or "").strip()
    text = re.sub(r"[^A-Za-z0-9_-]+", "_", text)
    return text.strip("_") or "unnamed"


def _description(descriptor: MCPToolDescriptor) -> str:
    title = descriptor.title or descriptor.name
    description = descriptor.description or "MCP tool"
    return f"[MCP:{descriptor.server_id}] {title}\n{description}"
