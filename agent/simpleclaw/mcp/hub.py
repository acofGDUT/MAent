"""MCPHub manages MCP sessions and capability snapshots."""

from __future__ import annotations

from collections.abc import Callable
from typing import Any

from simpleclaw.mcp.config import MCPServerConfig
from simpleclaw.mcp.descriptors import (
    MCPPromptDescriptor,
    MCPResourceDescriptor,
    MCPResourceReadResult,
    MCPServerSnapshot,
    MCPToolCallResult,
    MCPToolDescriptor,
)
from simpleclaw.mcp.events import MCPEvent
from simpleclaw.mcp.factory import create_mcp_session
from simpleclaw.mcp.policy import MCPPolicy
from simpleclaw.mcp.session import MCPClientSession


MCPSessionFactory = Callable[[MCPServerConfig], MCPClientSession]


class MCPHub:
    """Connection and discovery registry for MCP servers.

    The hub is deliberately transport-agnostic. Real stdio/http adapters are
    supplied as session factories; tests and business runtimes can inject their
    own session implementations.
    """

    def __init__(
        self,
        configs: list[MCPServerConfig] | None = None,
        *,
        policy: MCPPolicy | None = None,
        session_factory: MCPSessionFactory | None = None,
    ) -> None:
        self._configs: dict[str, MCPServerConfig] = {}
        self._sessions: dict[str, MCPClientSession] = {}
        self._snapshots: dict[str, MCPServerSnapshot] = {}
        self._events: list[MCPEvent] = []
        self._policy = policy or MCPPolicy()
        self._session_factory = session_factory or create_mcp_session
        for config in configs or []:
            self.add_config(config)

    @property
    def policy(self) -> MCPPolicy:
        return self._policy

    @property
    def events(self) -> list[MCPEvent]:
        return list(self._events)

    def add_config(self, config: MCPServerConfig) -> None:
        errors = config.validate()
        if errors:
            raise ValueError("; ".join(errors))
        self._configs[config.server_id] = config

    def config(self, server_id: str) -> MCPServerConfig | None:
        return self._configs.get(server_id)

    def register_session(self, server_id: str, session: MCPClientSession) -> None:
        if server_id not in self._configs:
            raise KeyError(f"unknown MCP server: {server_id}")
        self._sessions[server_id] = session

    async def connect(self, server_id: str) -> MCPServerSnapshot:
        config = self._require_config(server_id)
        if not config.enabled:
            raise RuntimeError(f"MCP server is disabled: {server_id}")
        if not self._policy.allows_server(config):
            raise PermissionError(f"MCP server is blocked by policy: {server_id}")
        session = self._sessions.get(server_id)
        if session is None:
            if self._session_factory is None:
                raise RuntimeError("MCPHub has no session factory")
            session = self._session_factory(config)
            self._sessions[server_id] = session

        try:
            snapshot = await session.initialize()
        except Exception as exc:
            failed = MCPServerSnapshot(
                server_id=server_id,
                server_name=config.name or server_id,
                status="failed",
                error=str(exc),
            )
            self._snapshots[server_id] = failed
            self._emit("server_failed", server_id, {"error": str(exc)})
            raise

        snapshot = await self.refresh(server_id, base_snapshot=snapshot)
        self._emit("server_connected", server_id, {"status": snapshot.status})
        return snapshot

    async def connect_all(self) -> list[MCPServerSnapshot]:
        snapshots: list[MCPServerSnapshot] = []
        for server_id in list(self._configs):
            config = self._configs[server_id]
            if not config.enabled or not self._policy.allows_server(config):
                continue
            snapshots.append(await self.connect(server_id))
        return snapshots

    async def refresh(
        self,
        server_id: str,
        *,
        base_snapshot: MCPServerSnapshot | None = None,
    ) -> MCPServerSnapshot:
        config = self._require_config(server_id)
        session = self._require_session(server_id)
        base = base_snapshot or self._snapshots.get(server_id) or MCPServerSnapshot(
            server_id=server_id,
            server_name=config.name or server_id,
        )

        tools = await session.list_tools() if config.enable_tools else []
        resources = await session.list_resources() if config.enable_resources else []
        prompts = await session.list_prompts() if config.enable_prompts else []
        snapshot = MCPServerSnapshot(
            server_id=server_id,
            server_name=base.server_name or config.name or server_id,
            instructions=base.instructions,
            capabilities=dict(base.capabilities or {}),
            tools=list(tools),
            resources=list(resources),
            prompts=list(prompts),
            status="connected",
            error=None,
        )
        self._snapshots[server_id] = snapshot
        return snapshot

    def snapshot(self, server_id: str) -> MCPServerSnapshot | None:
        return self._snapshots.get(server_id)

    def snapshots(self) -> list[MCPServerSnapshot]:
        return list(self._snapshots.values())

    def tools(self, server_id: str | None = None) -> list[MCPToolDescriptor]:
        snapshots = [self._snapshots[server_id]] if server_id else self._snapshots.values()
        tools: list[MCPToolDescriptor] = []
        for snapshot in snapshots:
            tools.extend(snapshot.tools)
        return tools

    def resources(self, server_id: str | None = None) -> list[MCPResourceDescriptor]:
        snapshots = [self._snapshots[server_id]] if server_id else self._snapshots.values()
        resources: list[MCPResourceDescriptor] = []
        for snapshot in snapshots:
            resources.extend(snapshot.resources)
        return resources

    def prompts(self, server_id: str | None = None) -> list[MCPPromptDescriptor]:
        snapshots = [self._snapshots[server_id]] if server_id else self._snapshots.values()
        prompts: list[MCPPromptDescriptor] = []
        for snapshot in snapshots:
            prompts.extend(snapshot.prompts)
        return prompts

    async def call_tool(
        self,
        server_id: str,
        tool_name: str,
        arguments: dict[str, Any],
        *,
        timeout_ms: int | None = None,
    ) -> MCPToolCallResult:
        session = self._require_session(server_id)
        return await session.call_tool(tool_name, arguments, timeout_ms=timeout_ms)

    async def read_resource(self, server_id: str, uri: str) -> MCPResourceReadResult:
        session = self._require_session(server_id)
        return await session.read_resource(uri)

    async def handle_list_changed(self, server_id: str, capability: str) -> MCPServerSnapshot:
        snapshot = await self.refresh(server_id)
        event_type = {
            "tools": "tools_list_changed",
            "resources": "resources_list_changed",
            "prompts": "prompts_list_changed",
        }.get(capability, "tools_list_changed")
        self._emit(event_type, server_id, {"capability": capability})
        return snapshot

    async def close(self) -> None:
        for session in list(self._sessions.values()):
            await session.close()
        self._sessions.clear()

    def _require_config(self, server_id: str) -> MCPServerConfig:
        config = self._configs.get(server_id)
        if config is None:
            raise KeyError(f"unknown MCP server: {server_id}")
        return config

    def _require_session(self, server_id: str) -> MCPClientSession:
        session = self._sessions.get(server_id)
        if session is None:
            raise RuntimeError(f"MCP server is not connected: {server_id}")
        return session

    def _emit(self, event_type: str, server_id: str, payload: dict[str, Any]) -> None:
        config = self._configs.get(server_id)
        self._events.append(MCPEvent(
            event_type=event_type,  # type: ignore[arg-type]
            server_id=server_id,
            payload=payload,
            tenant_key=config.tenant_key if config else None,
            session_key=config.session_key if config else None,
        ))
