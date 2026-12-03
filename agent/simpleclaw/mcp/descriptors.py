"""MCP capability descriptors used by the SimpleClaw host layer.

These objects are intentionally small, storage-agnostic snapshots. The MCP
transport/session layer may use any SDK, but the rest of SimpleClaw should only
depend on these normalized descriptors.
"""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any


@dataclass(frozen=True, slots=True)
class MCPToolDescriptor:
    """One tool exposed by an MCP server."""

    server_id: str
    name: str
    description: str = ""
    input_schema: dict[str, Any] = field(default_factory=dict)
    output_schema: dict[str, Any] | None = None
    title: str | None = None
    annotations: dict[str, Any] = field(default_factory=dict)
    meta: dict[str, Any] = field(default_factory=dict)

    @property
    def qualified_name(self) -> str:
        return f"{self.server_id}.{self.name}"


@dataclass(frozen=True, slots=True)
class MCPResourceDescriptor:
    """One resource exposed by an MCP server."""

    server_id: str
    uri: str
    name: str = ""
    description: str = ""
    mime_type: str | None = None
    size: int | None = None
    meta: dict[str, Any] = field(default_factory=dict)


@dataclass(frozen=True, slots=True)
class MCPPromptDescriptor:
    """One prompt template exposed by an MCP server."""

    server_id: str
    name: str
    description: str = ""
    title: str | None = None
    arguments: list[dict[str, Any]] = field(default_factory=list)
    meta: dict[str, Any] = field(default_factory=dict)


@dataclass(frozen=True, slots=True)
class MCPServerSnapshot:
    """Latest capability snapshot for one connected MCP server."""

    server_id: str
    server_name: str = ""
    instructions: str = ""
    capabilities: dict[str, Any] = field(default_factory=dict)
    tools: list[MCPToolDescriptor] = field(default_factory=list)
    resources: list[MCPResourceDescriptor] = field(default_factory=list)
    prompts: list[MCPPromptDescriptor] = field(default_factory=list)
    status: str = "connected"
    error: str | None = None


@dataclass(frozen=True, slots=True)
class MCPContentBlock:
    """Normalized MCP content block returned by a tool or resource read."""

    type: str
    text: str | None = None
    mime_type: str | None = None
    data: str | None = None
    uri: str | None = None
    name: str | None = None
    meta: dict[str, Any] = field(default_factory=dict)


@dataclass(frozen=True, slots=True)
class MCPToolCallResult:
    """Normalized result from MCP tools/call."""

    content: list[MCPContentBlock] = field(default_factory=list)
    structured_content: dict[str, Any] | None = None
    is_error: bool = False
    meta: dict[str, Any] = field(default_factory=dict)


@dataclass(frozen=True, slots=True)
class MCPResourceReadResult:
    """Normalized result from MCP resources/read."""

    contents: list[MCPContentBlock] = field(default_factory=list)
    meta: dict[str, Any] = field(default_factory=dict)
