"""MCP prompt descriptors and materialization helpers.

MCP prompts are task templates exposed by servers. They are not stable agent
prompts and should be invoked explicitly by a command, skill, or session ingress.
"""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any


@dataclass(frozen=True, slots=True)
class MCPPromptInvocation:
    server_id: str
    prompt_name: str
    arguments: dict[str, Any] = field(default_factory=dict)
    requested_by: str = "user"

    @property
    def command_name(self) -> str:
        return f"mcp__{self.server_id}__{self.prompt_name}"
