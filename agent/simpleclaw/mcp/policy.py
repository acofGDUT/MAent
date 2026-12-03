"""Policy objects for mapping MCP capabilities into SimpleClaw governance."""

from __future__ import annotations

import fnmatch
from dataclasses import dataclass, field
from typing import Literal

from simpleclaw.mcp.config import MCPServerConfig
from simpleclaw.mcp.descriptors import MCPToolDescriptor
from simpleclaw.tools.base import ToolExecutionMode, ToolExposureScope, ToolRiskLevel


MCPToolExposure = Literal["always", "deferred", "hidden"]


@dataclass(frozen=True, slots=True)
class MCPServerMatcher:
    """Match a server by stable id, URL glob, or stdio command prefix."""

    server_id: str | None = None
    url: str | None = None
    command_prefix: tuple[str, ...] | None = None

    def matches(self, config: MCPServerConfig) -> bool:
        if self.server_id and self.server_id == config.server_id:
            return True
        if self.url and config.url and fnmatch.fnmatch(config.url, self.url):
            return True
        if self.command_prefix and config.command:
            actual = (config.command, *config.args)
            return tuple(actual[: len(self.command_prefix)]) == self.command_prefix
        return False


@dataclass(frozen=True, slots=True)
class MCPToolPolicy:
    """Governance overlay for an MCP tool after discovery."""

    match: str = "*"
    exposure: MCPToolExposure = "deferred"
    risk_level: ToolRiskLevel = "low"
    requires_approval: bool = False
    read_only: bool | None = None
    destructive: bool | None = None
    execution_mode: ToolExecutionMode = "inline"
    needs_followup: bool = True
    tool_category: str = "mcp_tool"
    exposure_scope: ToolExposureScope = "session"
    max_output_chars: int = 25000
    timeout_ms: int | None = None
    allowed_tenants: tuple[str, ...] | None = None

    def matches(self, descriptor: MCPToolDescriptor, exposed_name: str) -> bool:
        candidates = (
            descriptor.qualified_name,
            exposed_name,
            descriptor.name,
            f"{descriptor.server_id}.*",
        )
        return any(fnmatch.fnmatch(candidate, self.match) for candidate in candidates)


@dataclass(frozen=True, slots=True)
class MCPResolvedToolPolicy:
    exposure: MCPToolExposure
    risk_level: ToolRiskLevel
    requires_approval: bool
    read_only: bool
    destructive: bool
    execution_mode: ToolExecutionMode
    needs_followup: bool
    tool_category: str
    exposure_scope: ToolExposureScope
    max_output_chars: int
    timeout_ms: int | None
    allowed_tenants: tuple[str, ...] | None = None


@dataclass(frozen=True, slots=True)
class MCPResourcePolicy:
    allow_uri_patterns: tuple[str, ...] = ("*",)
    max_chars: int = 12000
    allow_binary: bool = False
    inject_mode: Literal["never", "explicit", "provider"] = "explicit"

    def allows(self, uri: str) -> bool:
        return any(fnmatch.fnmatch(uri, pattern) for pattern in self.allow_uri_patterns)


@dataclass(frozen=True, slots=True)
class MCPEventPolicy:
    allowed_event_types: tuple[str, ...] = (
        "server_connected",
        "server_failed",
        "tools_list_changed",
        "resources_list_changed",
        "resource_updated",
        "tool_progress",
        "log_message",
    )
    allow_channel_activation: bool = False
    activation_priority: Literal["low", "high"] = "low"
    preempt_policy: str = "drop_if_session_busy_or_user_arrives"

    def allows(self, event_type: str) -> bool:
        return event_type in self.allowed_event_types


@dataclass(frozen=True, slots=True)
class MCPPolicy:
    """Host-level MCP policy.

    Defaults are intentionally conservative: servers are allowed unless denied,
    but tools are deferred unless a policy says otherwise.
    """

    allow_servers: tuple[MCPServerMatcher, ...] = ()
    deny_servers: tuple[MCPServerMatcher, ...] = ()
    tool_policies: tuple[MCPToolPolicy, ...] = ()
    resource_policy: MCPResourcePolicy = field(default_factory=MCPResourcePolicy)
    event_policy: MCPEventPolicy = field(default_factory=MCPEventPolicy)
    require_project_server_approval: bool = True

    def allows_server(self, config: MCPServerConfig) -> bool:
        if any(matcher.matches(config) for matcher in self.deny_servers):
            return False
        if not self.allow_servers:
            return True
        return any(matcher.matches(config) for matcher in self.allow_servers)

    def resolve_tool(
        self,
        descriptor: MCPToolDescriptor,
        *,
        exposed_name: str,
        server_config: MCPServerConfig | None = None,
    ) -> MCPResolvedToolPolicy:
        resolved = _default_tool_policy(descriptor, server_config=server_config)
        for policy in self.tool_policies:
            if not policy.matches(descriptor, exposed_name):
                continue
            resolved = MCPResolvedToolPolicy(
                exposure=policy.exposure,
                risk_level=policy.risk_level,
                requires_approval=policy.requires_approval,
                read_only=resolved.read_only if policy.read_only is None else policy.read_only,
                destructive=resolved.destructive if policy.destructive is None else policy.destructive,
                execution_mode=policy.execution_mode,
                needs_followup=policy.needs_followup,
                tool_category=policy.tool_category,
                exposure_scope=policy.exposure_scope,
                max_output_chars=policy.max_output_chars,
                timeout_ms=policy.timeout_ms,
                allowed_tenants=policy.allowed_tenants,
            )
        return resolved


def _default_tool_policy(
    descriptor: MCPToolDescriptor,
    *,
    server_config: MCPServerConfig | None,
) -> MCPResolvedToolPolicy:
    annotations = descriptor.annotations or {}
    meta = descriptor.meta or {}
    read_only = bool(annotations.get("readOnlyHint", False))
    destructive = bool(annotations.get("destructiveHint", False))
    always_load = bool(meta.get("anthropic/alwaysLoad", False))
    if server_config is not None:
        always_load = always_load or bool(server_config.always_load)
    return MCPResolvedToolPolicy(
        exposure="always" if always_load else "deferred",
        risk_level="high" if destructive else "low",
        requires_approval=destructive,
        read_only=read_only,
        destructive=destructive,
        execution_mode="inline",
        needs_followup=True,
        tool_category="mcp_tool",
        exposure_scope="session",
        max_output_chars=25000,
        timeout_ms=server_config.tool_timeout_ms if server_config is not None else None,
    )
