"""Legacy role-message adapter for SimpleClaw runtime items."""

from __future__ import annotations

import json
from typing import Any

from simpleclaw.runtime.items import (
    RuntimeContentBlock,
    RuntimeFunctionCallItem,
    RuntimeFunctionOutputItem,
    RuntimeInputItem,
    RuntimeMessageItem,
)


def runtime_content_to_chat(content: str | list[RuntimeContentBlock]) -> str | list[dict[str, Any]]:
    """Degrade runtime content blocks to OpenAI-style role-message content."""

    if isinstance(content, str):
        return content

    parts: list[dict[str, Any]] = []
    for block in content:
        if block.type == "text":
            if block.text.strip():
                parts.append({"type": "text", "text": block.text})
        elif block.type == "image":
            url = block.url.strip() or block.data.strip()
            if url:
                parts.append({"type": "image_url", "image_url": {"url": url}})
        else:
            summary = _summarize_block(block)
            if summary:
                parts.append({"type": "text", "text": summary})
    return parts or ""


def runtime_items_to_chat(items: list[RuntimeInputItem]) -> list[dict[str, Any]]:
    """Degrade runtime items to legacy role-message dictionaries."""

    result: list[dict[str, Any]] = []
    pending_assistant: dict[str, Any] | None = None
    pending_assistant_id = ""

    def flush_assistant() -> None:
        nonlocal pending_assistant, pending_assistant_id
        if pending_assistant is not None:
            result.append(pending_assistant)
            pending_assistant = None
            pending_assistant_id = ""

    for item in items:
        if isinstance(item, RuntimeMessageItem):
            if item.role == "assistant":
                content = runtime_content_to_chat(item.content)
                if content == "":
                    continue
                flush_assistant()
                pending_assistant = {
                    "role": "assistant",
                    "content": content,
                }
                pending_assistant_id = item.message_id
                continue
            flush_assistant()
            chat_content_ref = item.metadata.get("chat_content_ref") if item.metadata else None
            message = {
                "role": item.role,
                "content": chat_content_ref if chat_content_ref is not None else runtime_content_to_chat(item.content),
            }
            message.update(_chat_cache_metadata(item.metadata))
            result.append(message)
            continue

        if isinstance(item, RuntimeFunctionCallItem):
            if pending_assistant is not None:
                if item.parent_message_id:
                    if pending_assistant_id != item.parent_message_id:
                        flush_assistant()
                elif (
                    pending_assistant_id
                    or (
                        pending_assistant.get("content")
                        and not pending_assistant.get("tool_calls")
                        and not item.content
                    )
                ):
                    flush_assistant()
            if pending_assistant is None:
                pending_assistant = {"role": "assistant", "content": item.content, "tool_calls": []}
                pending_assistant_id = item.parent_message_id
            pending_assistant.setdefault("tool_calls", []).append({
                "id": item.call_id,
                "type": "function",
                "function": {
                    "name": item.name,
                    "arguments": json.dumps(item.arguments, ensure_ascii=False),
                },
            })
            continue

        if isinstance(item, RuntimeFunctionOutputItem):
            flush_assistant()
            result.append({
                "role": "tool",
                "tool_call_id": item.call_id,
                "content": item.output,
            })

    flush_assistant()
    return result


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


def _chat_cache_metadata(metadata: dict[str, Any]) -> dict[str, Any]:
    if not metadata:
        return {}
    result: dict[str, Any] = {}
    mapping = {
        "cache_stable_prefix": "_cache_stable_prefix",
        "cache_dynamic_tail": "_cache_dynamic_tail",
        "cache_tenant_key": "_cache_tenant_key",
        "cache_lane": "_cache_lane",
        "cache_session_key": "_cache_session_key",
    }
    for src, dst in mapping.items():
        if src in metadata:
            result[dst] = metadata[src]
    return result
