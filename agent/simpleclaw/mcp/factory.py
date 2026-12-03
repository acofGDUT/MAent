"""Session factory for MCP transports."""

from __future__ import annotations

from simpleclaw.mcp.config import MCPServerConfig
from simpleclaw.mcp.http_session import HttpMCPClientSession
from simpleclaw.mcp.session import MCPClientSession


def create_mcp_session(config: MCPServerConfig) -> MCPClientSession:
    """Create a concrete MCP session from transport-level config."""
    if config.transport in {"http", "sse"}:
        return HttpMCPClientSession(config)
    if config.transport == "stdio":
        raise NotImplementedError("stdio MCP transport is not implemented yet")
    if config.transport == "ws":
        raise NotImplementedError("websocket MCP transport is not implemented yet")
    raise ValueError(f"unsupported MCP transport: {config.transport}")
