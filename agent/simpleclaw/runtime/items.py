"""Runtime input items for SimpleClaw.

These dataclasses are the framework-level protocol between context assembly
and model providers. They intentionally describe runtime semantics instead of
provider-specific API payloads.
"""

from __future__ import annotations

import json
from dataclasses import dataclass, field
from typing import Any, Literal

from simpleclaw.core.messages import AssistantMessage, MediaRef, normalize_tool_arguments


RuntimeMessageRole = Literal["system", "user", "assistant"]
RuntimeContentKind = Literal["text", "image", "audio", "video", "file"]
RuntimeItemKind = Literal["message", "function_call", "function_call_output"]


@dataclass(slots=True)
class RuntimeContentBlock:
    """A model-visible content block."""

    type: RuntimeContentKind
    text: str = ""
    url: str = ""
    data: str = ""
    mime_type: str = ""
    media_id: str = ""
    source: str = ""
    detail: str = ""


@dataclass(slots=True)
class RuntimeMessageItem:
    """A user/system/assistant message item."""

    role: RuntimeMessageRole
    content: str | list[RuntimeContentBlock]
    metadata: dict[str, Any] = field(default_factory=dict)
    item_type: RuntimeItemKind = "message"
    message_id: str = ""


@dataclass(slots=True)
class RuntimeFunctionCallItem:
    """A model tool call item."""

    call_id: str
    name: str
    arguments: dict[str, Any]
    content: str = ""
    status: str = "completed"
    metadata: dict[str, Any] = field(default_factory=dict)
    item_type: RuntimeItemKind = "function_call"
    parent_message_id: str = ""


@dataclass(slots=True)
class RuntimeFunctionOutputItem:
    """A tool output item, optionally carrying media as tool-owned evidence."""

    call_id: str
    output: str
    media: list[MediaRef] = field(default_factory=list)
    status: str = "completed"
    metadata: dict[str, Any] = field(default_factory=dict)
    item_type: RuntimeItemKind = "function_call_output"


RuntimeInputItem = RuntimeMessageItem | RuntimeFunctionCallItem | RuntimeFunctionOutputItem


def assistant_message_to_runtime_items(
    message: AssistantMessage,
    *,
    message_id: str,
) -> list[RuntimeInputItem]:
    """Flatten one assistant message while preserving tool-call ownership."""

    result: list[RuntimeInputItem] = []
    if message.content:
        result.append(RuntimeMessageItem(
            role="assistant",
            content=message.content,
            message_id=message_id,
        ))
    result.extend(
        RuntimeFunctionCallItem(
            call_id=call.id,
            name=call.name,
            arguments=normalize_tool_arguments(call.arguments),
            parent_message_id=message_id,
        )
        for call in message.tool_calls
    )
    return result


def text_block(text: str) -> RuntimeContentBlock:
    return RuntimeContentBlock(type="text", text=str(text or ""))


def media_to_content_block(media: MediaRef) -> RuntimeContentBlock:
    return RuntimeContentBlock(
        type=media.type,
        url=str(media.url or ""),
        data=str(media.data or ""),
        mime_type=str(media.mime_type or ""),
        media_id=str(media.media_id or ""),
        source=str(media.source or ""),
        detail=str(media.detail or ""),
    )


def chat_content_to_runtime(content: Any) -> str | list[RuntimeContentBlock]:
    """Convert OpenAI-style chat content into runtime content blocks."""

    if isinstance(content, str):
        return content
    if isinstance(content, dict):
        content = [content]
    if not isinstance(content, list):
        return json.dumps(content, ensure_ascii=False)

    blocks: list[RuntimeContentBlock] = []
    for item in content:
        if not isinstance(item, dict):
            text = str(item or "").strip()
            if text:
                blocks.append(text_block(text))
            continue

        item_type = item.get("type")
        if item_type in {"text", "input_text"}:
            text = str(item.get("text") or "").strip()
            if text:
                blocks.append(text_block(text))
            continue

        if item_type in {"image_url", "input_image"} or "image_url" in item:
            image = item.get("image_url")
            if isinstance(image, dict):
                url = str(image.get("url") or "").strip()
            else:
                url = str(image or "").strip()
            if url:
                blocks.append(RuntimeContentBlock(type="image", url=url))
            continue

        text = json.dumps(item, ensure_ascii=False)
        if text:
            blocks.append(text_block(text))

    return blocks or ""


def runtime_items_have_cache_metadata(items: list[RuntimeInputItem]) -> bool:
    return bool(items and isinstance(items[0], RuntimeMessageItem) and _cache_stable_prefix(items[0]))


def extract_runtime_prompt_parts(items: list[RuntimeInputItem]) -> tuple[str, str, str, str, str]:
    if not items:
        return "default", "__default__", "", "", ""
    first = items[0]
    if not isinstance(first, RuntimeMessageItem) or first.role != "system":
        return "default", "__default__", "", "", ""
    metadata = first.metadata or {}
    lane = str(metadata.get("cache_lane") or "default")
    tenant_key = str(metadata.get("cache_tenant_key") or "__default__")
    session_key = str(metadata.get("cache_session_key") or "")
    stable_prefix = str(metadata.get("cache_stable_prefix") or "")
    dynamic_tail = str(metadata.get("cache_dynamic_tail") or "")
    return lane, tenant_key, session_key, stable_prefix, dynamic_tail


def runtime_tail_after_cache(items: list[RuntimeInputItem], dynamic_tail: str) -> list[RuntimeInputItem]:
    tail: list[RuntimeInputItem] = []
    if dynamic_tail.strip():
        tail.append(RuntimeMessageItem(role="system", content=dynamic_tail))
    tail.extend(items[1:])
    return tail


def tool_media_content(output: str, media: list[MediaRef]) -> list[RuntimeContentBlock]:
    """Build model-visible semantic content for tool-owned media.

    The returned content is still runtime content. Provider adapters decide how
    to lower it for concrete model APIs.
    """
    payload = _parse_json_object(output) or {}
    focus = str(payload.get("message_focus") or "").strip()
    action = str(payload.get("action") or "").strip()
    text = focus or "工具返回了新的媒体，请结合这些媒体继续完成当前任务。"
    if action:
        text += f"\n工具动作：{action}"

    blocks = [text_block(f"【工具结果媒体】\n{text}")]
    unsupported: list[str] = []
    for item in media:
        if item.type == "image":
            block = media_to_content_block(item)
            if block.url.strip() or block.data.strip():
                blocks.append(block)
                continue
        unsupported.append(_summarize_media(item))

    if unsupported:
        blocks.append(text_block("未直接注入的媒体：\n" + "\n".join(f"- {line}" for line in unsupported)))
    return blocks


def _parse_json_object(content: str) -> dict[str, Any] | None:
    try:
        value = json.loads(content)
    except Exception:
        return None
    return value if isinstance(value, dict) else None


def _summarize_media(media: MediaRef) -> str:
    parts = [f"type={media.type}"]
    if media.media_id:
        parts.append(f"id={media.media_id}")
    if media.source:
        parts.append(f"source={media.source}")
    if media.detail:
        parts.append(str(media.detail))
    return " ".join(parts)


def _cache_stable_prefix(item: RuntimeMessageItem) -> str:
    return str((item.metadata or {}).get("cache_stable_prefix") or "")
