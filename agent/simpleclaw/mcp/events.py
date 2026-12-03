"""Normalized MCP events for SimpleClaw runtime consumption."""

from __future__ import annotations

import time
import uuid
from dataclasses import dataclass, field
from typing import Any, Literal


MCPEventType = Literal[
    "server_connected",
    "server_failed",
    "tools_list_changed",
    "resources_list_changed",
    "prompts_list_changed",
    "resource_updated",
    "tool_progress",
    "log_message",
    "channel_message",
    "elicitation_requested",
]


def _now_ms() -> int:
    return int(time.time() * 1000)


@dataclass(frozen=True, slots=True)
class MCPEvent:
    event_type: MCPEventType
    server_id: str
    payload: dict[str, Any] = field(default_factory=dict)
    tenant_key: str | None = None
    session_key: str | None = None
    event_id: str = field(default_factory=lambda: f"mcpevt_{uuid.uuid4().hex}")
    created_at_ms: int = field(default_factory=_now_ms)
