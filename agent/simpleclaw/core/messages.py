"""Agent 对话历史的核心消息类型。"""

from __future__ import annotations

import json
from dataclasses import dataclass, field
from typing import Any, Literal


MediaKind = Literal["image", "audio", "video", "file"]


@dataclass
class MediaRef:
    """Model-visible media produced by users, tools, or runtime adapters."""

    type: MediaKind
    url: str | None = None
    data: str | None = None
    mime_type: str | None = None
    media_id: str | None = None
    source: str | None = None
    detail: str | None = None


@dataclass
class ToolCall:
    """LLM 请求的单次工具调用。"""

    id: str
    name: str
    arguments: dict[str, Any]


def normalize_tool_arguments(value: Any) -> dict[str, Any]:
    """Normalize persisted/provider tool arguments into the framework contract."""

    if isinstance(value, dict):
        return dict(value)
    if isinstance(value, str) and value.strip():
        try:
            parsed = json.loads(value)
        except json.JSONDecodeError:
            return {"raw": value}
        return dict(parsed) if isinstance(parsed, dict) else {"value": parsed}
    return {}


@dataclass
class UserMessage:
    """来自用户的消息。"""

    content: str | list[dict[str, Any]]


@dataclass
class AssistantMessage:
    """来自助手的消息，可选地包含工具调用。"""

    content: str
    tool_calls: list[ToolCall] = field(default_factory=list)


@dataclass
class ToolResultMessage:
    """工具调用的返回结果，以原始调用 ID 作为键。"""

    call_id: str
    content: str
    media: list[MediaRef] = field(default_factory=list)


Message = UserMessage | AssistantMessage | ToolResultMessage
