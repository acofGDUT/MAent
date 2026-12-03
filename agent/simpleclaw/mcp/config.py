"""MCP server configuration for the SimpleClaw host layer."""

from __future__ import annotations

import os
import re
from dataclasses import dataclass, field
from typing import Literal


MCPTransport = Literal["stdio", "http", "sse", "ws"]
MCPServerScope = Literal["global", "app", "tenant", "session"]


@dataclass(frozen=True, slots=True)
class MCPOAuthConfig:
    client_id: str | None = None
    client_secret_ref: str | None = None
    callback_port: int | None = None
    auth_server_metadata_url: str | None = None
    scopes: str | None = None


@dataclass(frozen=True, slots=True)
class MCPServerConfig:
    """How one MCP server is loaded.

    Business meaning, tool risk, and resource/event consumption policy belong
    in policy objects, not in this transport-level config.
    """

    server_id: str
    transport: MCPTransport = "stdio"
    name: str | None = None
    scope: MCPServerScope = "app"
    enabled: bool = True

    # stdio
    command: str | None = None
    args: list[str] = field(default_factory=list)
    env: dict[str, str] = field(default_factory=dict)
    cwd: str | None = None

    # remote
    url: str | None = None
    headers: dict[str, str] = field(default_factory=dict)
    headers_helper: str | None = None
    oauth: MCPOAuthConfig | None = None

    # lifecycle and capability switches
    connect_timeout_ms: int = 5000
    tool_timeout_ms: int = 120000
    reconnect: bool = True
    always_load: bool = False
    enable_tools: bool = True
    enable_resources: bool = True
    enable_prompts: bool = False
    enable_notifications: bool = True
    enable_sampling: bool = False
    enable_elicitation: bool = False

    # tenant/session metadata for host-level isolation
    tenant_key: str | None = None
    session_key: str | None = None
    tags: list[str] = field(default_factory=list)

    def validate(self) -> list[str]:
        errors: list[str] = []
        if not _clean(self.server_id):
            errors.append("server_id is required")
        if self.transport == "stdio":
            if not _clean(self.command):
                errors.append("stdio MCP server requires command")
        elif self.transport in {"http", "sse", "ws"}:
            if not _clean(self.url):
                errors.append(f"{self.transport} MCP server requires url")
        else:
            errors.append(f"unsupported MCP transport: {self.transport}")
        return errors

    def expanded(self, environ: dict[str, str] | None = None) -> "MCPServerConfig":
        """Return a copy with ${VAR} and ${VAR:-default} expanded."""
        env = environ if environ is not None else os.environ
        return MCPServerConfig(
            server_id=self.server_id,
            transport=self.transport,
            name=self.name,
            scope=self.scope,
            enabled=self.enabled,
            command=_expand_optional(self.command, env),
            args=[expand_env_vars(arg, env) for arg in self.args],
            env={key: expand_env_vars(value, env) for key, value in self.env.items()},
            cwd=_expand_optional(self.cwd, env),
            url=_expand_optional(self.url, env),
            headers={key: expand_env_vars(value, env) for key, value in self.headers.items()},
            headers_helper=_expand_optional(self.headers_helper, env),
            oauth=self.oauth,
            connect_timeout_ms=self.connect_timeout_ms,
            tool_timeout_ms=self.tool_timeout_ms,
            reconnect=self.reconnect,
            always_load=self.always_load,
            enable_tools=self.enable_tools,
            enable_resources=self.enable_resources,
            enable_prompts=self.enable_prompts,
            enable_notifications=self.enable_notifications,
            enable_sampling=self.enable_sampling,
            enable_elicitation=self.enable_elicitation,
            tenant_key=self.tenant_key,
            session_key=self.session_key,
            tags=list(self.tags),
        )


_ENV_PATTERN = re.compile(r"\$\{([A-Za-z_][A-Za-z0-9_]*)(?::-([^}]*))?\}")


def expand_env_vars(value: str, environ: dict[str, str] | None = None) -> str:
    env = environ if environ is not None else os.environ

    def _replace(match: re.Match[str]) -> str:
        name = match.group(1)
        default = match.group(2)
        if name in env:
            return env[name]
        if default is not None:
            return default
        raise ValueError(f"environment variable is not set: {name}")

    return _ENV_PATTERN.sub(_replace, value)


def _expand_optional(value: str | None, env: dict[str, str]) -> str | None:
    if value is None:
        return None
    return expand_env_vars(value, env)


def _clean(value: object) -> str:
    return str(value or "").strip()
