"""Item-based model input adapter for SimpleClaw runtime items."""

from __future__ import annotations

import json
from typing import Any

from simpleclaw.runtime.items import (
    RuntimeContentBlock,
    RuntimeFunctionCallItem,
    RuntimeFunctionOutputItem,
    RuntimeInputItem,
    RuntimeMessageItem,
    tool_media_content,
)


def runtime_content_to_responses(content: str | list[RuntimeContentBlock]) -> str | list[dict[str, Any]]:
    """Map runtime content blocks to Responses-style content blocks."""

    if isinstance(content, str):
        return content

    parts: list[dict[str, Any]] = []
    for block in content:
        if block.type == "text":
            if block.text.strip():
                parts.append({"type": "input_text", "text": block.text})
        elif block.type == "image":
            url = block.url.strip() or block.data.strip()
            if url:
                parts.append({"type": "input_image", "image_url": url})
        elif block.type == "file":
            url = block.url.strip()
            if url:
                parts.append({"type": "input_file", "file_url": url})
            else:
                parts.append({"type": "input_text", "text": _summarize_block(block)})
        else:
            parts.append({"type": "input_text", "text": _summarize_block(block)})
    return parts or ""


def runtime_items_to_responses(items: list[RuntimeInputItem]) -> list[dict[str, Any]]:
    """Map runtime items to Responses-style input items."""

    result: list[dict[str, Any]] = []
    for item in items:
        if isinstance(item, RuntimeMessageItem):
            content = runtime_content_to_responses(item.content)
            if content == "":
                continue
            result.append({
                "type": "message",
                "role": item.role,
                "content": content,
            })
            continue

        if isinstance(item, RuntimeFunctionCallItem):
            result.append({
                "type": "function_call",
                "call_id": item.call_id,
                "name": item.name,
                "arguments": json.dumps(item.arguments, ensure_ascii=False),
                "status": item.status,
            })
            continue

        if isinstance(item, RuntimeFunctionOutputItem):
            output: str | list[dict[str, Any]] = item.output
            if item.media:
                output = _tool_output_content_array(item.output, item.media)
            result.append({
                "type": "function_call_output",
                "call_id": item.call_id,
                "output": output,
                "status": item.status,
            })

    return result


def _tool_output_content_array(output: str, media: list) -> list[dict[str, Any]]:
    content = tool_media_content(output, media)
    return runtime_content_to_responses(content) if isinstance(content, list) else [{"type": "input_text", "text": content}]


def _summarize_block(block: RuntimeContentBlock) -> str:
    parts = [f"type={block.type}"]
    if block.media_id:
        parts.append(f"id={block.media_id}")
    if block.source:
        parts.append(f"source={block.source}")
    if block.detail:
        parts.append(block.detail)
    if block.url:
        parts.append(block.url)
    return " ".join(parts)
