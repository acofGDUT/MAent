"""MCP client session protocol.

The first implementation target is a protocol boundary, not a specific SDK.
Adapters for stdio/HTTP MCP clients can implement this protocol later while
the rest of SimpleClaw remains unchanged.
"""

from __future__ import annotations

from typing import Any, Protocol

from simpleclaw.mcp.descriptors import (
    MCPPromptDescriptor,
    MCPResourceDescriptor,
    MCPResourceReadResult,
    MCPServerSnapshot,
    MCPToolCallResult,
    MCPToolDescriptor,
)


class MCPClientSession(Protocol):
    """Minimal session surface used by MCPHub."""

    async def initialize(self) -> MCPServerSnapshot: ...

    async def list_tools(self) -> list[MCPToolDescriptor]: ...

    async def call_tool(
        self,
        name: str,
        arguments: dict[str, Any],
        *,
        timeout_ms: int | None = None,
    ) -> MCPToolCallResult: ...

    async def list_resources(self) -> list[MCPResourceDescriptor]: ...

    async def read_resource(self, uri: str) -> MCPResourceReadResult: ...

    async def list_prompts(self) -> list[MCPPromptDescriptor]: ...

    async def close(self) -> None: ...


class InMemoryMCPClientSession:
    """Small test adapter for exercising the host layer without a real server."""

    def __init__(
        self,
        snapshot: MCPServerSnapshot,
        *,
        tool_results: dict[str, MCPToolCallResult] | None = None,
        resources: dict[str, MCPResourceReadResult] | None = None,
    ) -> None:
        self.snapshot = snapshot
        self.tool_results = dict(tool_results or {})
        self.resources = dict(resources or {})
        self.calls: list[tuple[str, dict[str, Any], int | None]] = []
        self.closed = False

    async def initialize(self) -> MCPServerSnapshot:
        return self.snapshot

    async def list_tools(self) -> list[MCPToolDescriptor]:
        return list(self.snapshot.tools)

    async def call_tool(
        self,
        name: str,
        arguments: dict[str, Any],
        *,
        timeout_ms: int | None = None,
    ) -> MCPToolCallResult:
        self.calls.append((name, dict(arguments), timeout_ms))
        if name not in self.tool_results:
            return MCPToolCallResult(is_error=True, content=[])
        return self.tool_results[name]

    async def list_resources(self) -> list[MCPResourceDescriptor]:
        return list(self.snapshot.resources)

    async def read_resource(self, uri: str) -> MCPResourceReadResult:
        return self.resources.get(uri, MCPResourceReadResult(contents=[]))

    async def list_prompts(self) -> list[MCPPromptDescriptor]:
        return list(self.snapshot.prompts)

    async def close(self) -> None:
        self.closed = True
