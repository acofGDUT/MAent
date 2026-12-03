"""MCP host substrate for SimpleClaw."""

from simpleclaw.mcp.config import MCPOAuthConfig, MCPServerConfig, MCPServerScope, MCPTransport
from simpleclaw.mcp.descriptors import (
    MCPContentBlock,
    MCPPromptDescriptor,
    MCPResourceDescriptor,
    MCPResourceReadResult,
    MCPServerSnapshot,
    MCPToolCallResult,
    MCPToolDescriptor,
)
from simpleclaw.mcp.events import MCPEvent
from simpleclaw.mcp.factory import create_mcp_session
from simpleclaw.mcp.hub import MCPHub
from simpleclaw.mcp.http_session import HttpMCPClientSession, MCPRPCError
from simpleclaw.mcp.policy import (
    MCPEventPolicy,
    MCPPolicy,
    MCPResolvedToolPolicy,
    MCPResourcePolicy,
    MCPServerMatcher,
    MCPToolPolicy,
)
from simpleclaw.mcp.resources import MCPResourceBinding, MCPResourceProvider
from simpleclaw.mcp.session import InMemoryMCPClientSession, MCPClientSession
from simpleclaw.mcp.tools import MCPToolProxy, make_mcp_tool_name, register_mcp_tools

__all__ = [
    "MCPOAuthConfig",
    "MCPServerConfig",
    "MCPServerScope",
    "MCPTransport",
    "MCPContentBlock",
    "MCPPromptDescriptor",
    "MCPResourceDescriptor",
    "MCPResourceReadResult",
    "MCPServerSnapshot",
    "MCPToolCallResult",
    "MCPToolDescriptor",
    "MCPEvent",
    "create_mcp_session",
    "MCPHub",
    "HttpMCPClientSession",
    "MCPRPCError",
    "MCPEventPolicy",
    "MCPPolicy",
    "MCPResolvedToolPolicy",
    "MCPResourcePolicy",
    "MCPServerMatcher",
    "MCPToolPolicy",
    "MCPResourceBinding",
    "MCPResourceProvider",
    "InMemoryMCPClientSession",
    "MCPClientSession",
    "MCPToolProxy",
    "make_mcp_tool_name",
    "register_mcp_tools",
]
