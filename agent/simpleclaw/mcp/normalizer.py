"""Map MCP results into SimpleClaw tool/context outputs."""

from __future__ import annotations

import json
from typing import Any

from simpleclaw.mcp.descriptors import MCPContentBlock, MCPResourceReadResult, MCPToolCallResult
from simpleclaw.tools.base import ToolResult


def normalize_tool_result(
    result: MCPToolCallResult,
    *,
    server_id: str,
    tool_name: str,
    max_output_chars: int = 25000,
) -> ToolResult:
    """Convert an MCP tool result to a model-visible SimpleClaw ToolResult."""
    payload: dict[str, Any] = {
        "ok": not result.is_error,
        "source": "mcp",
        "server_id": server_id,
        "tool_name": tool_name,
    }
    if result.structured_content is not None:
        payload["structured_content"] = result.structured_content

    rendered = _render_blocks(result.content)
    if rendered:
        payload["content"] = rendered
    if result.meta:
        payload["meta"] = result.meta

    content = json.dumps(payload, ensure_ascii=False)
    truncated = False
    if max_output_chars > 0 and len(content) > max_output_chars:
        content = content[:max_output_chars] + "\n...[truncated MCP tool output]"
        truncated = True

    return ToolResult(
        content=content,
        ok=not result.is_error,
        metadata={
            "source": "mcp",
            "server_id": server_id,
            "tool_name": tool_name,
            "truncated": truncated,
        },
    )


def render_resource_result(
    result: MCPResourceReadResult,
    *,
    max_chars: int = 12000,
) -> str:
    rendered = _render_blocks(result.contents)
    if max_chars > 0 and len(rendered) > max_chars:
        return rendered[:max_chars] + "\n...[truncated MCP resource]"
    return rendered


def coerce_tool_call_result(value: Any) -> MCPToolCallResult:
    """Best-effort conversion from SDK-shaped objects/dicts into our result."""
    if isinstance(value, MCPToolCallResult):
        return value
    data = _as_dict(value)
    return MCPToolCallResult(
        content=[_coerce_block(block) for block in data.get("content") or []],
        structured_content=data.get("structuredContent") or data.get("structured_content"),
        is_error=bool(data.get("isError") or data.get("is_error")),
        meta=dict(data.get("_meta") or data.get("meta") or {}),
    )


def coerce_resource_read_result(value: Any) -> MCPResourceReadResult:
    if isinstance(value, MCPResourceReadResult):
        return value
    data = _as_dict(value)
    return MCPResourceReadResult(
        contents=[_coerce_block(block) for block in data.get("contents") or []],
        meta=dict(data.get("_meta") or data.get("meta") or {}),
    )


def _render_blocks(blocks: list[MCPContentBlock]) -> str:
    rendered: list[str] = []
    for block in blocks:
        if block.type == "text" and block.text is not None:
            rendered.append(block.text)
        elif block.type == "resource":
            rendered.append(f"[resource] {block.uri or block.name or ''}".strip())
        elif block.type in {"image", "audio"}:
            label = block.mime_type or block.type
            rendered.append(f"[{block.type}: {label}]")
        elif block.text:
            rendered.append(block.text)
        else:
            rendered.append(json.dumps(block.meta or {"type": block.type}, ensure_ascii=False))
    return "\n".join(part for part in rendered if part)


def _coerce_block(value: Any) -> MCPContentBlock:
    if isinstance(value, MCPContentBlock):
        return value
    data = _as_dict(value)
    return MCPContentBlock(
        type=str(data.get("type") or "text"),
        text=data.get("text"),
        mime_type=data.get("mimeType") or data.get("mime_type"),
        data=data.get("data") or data.get("blob"),
        uri=data.get("uri"),
        name=data.get("name"),
        meta={key: val for key, val in data.items() if key not in {
            "type",
            "text",
            "mimeType",
            "mime_type",
            "data",
            "blob",
            "uri",
            "name",
        }},
    )


def _as_dict(value: Any) -> dict[str, Any]:
    if isinstance(value, dict):
        return dict(value)
    if hasattr(value, "model_dump"):
        return dict(value.model_dump())
    if hasattr(value, "__dict__"):
        return dict(value.__dict__)
    return {}
