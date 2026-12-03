"""Post-turn runtime task enqueue helpers."""

from __future__ import annotations

import asyncio
import json
from typing import Any

from loguru import logger

from simpleclaw.core.messages import AssistantMessage, ToolResultMessage, UserMessage
from simpleclaw.runtime.task_protocol import TaskEnvelope
from Mojing.runtime.streams import MojingTaskStream


_RECENT_QA_LIMIT = 3
_RECENT_USER_CHARS = 2000
_RECENT_ASSISTANT_CHARS = 4000
_FIRST_TOKEN_CONTEXT_PREFIX = "【已发送给用户的第一气泡，可以延续这条消息继续输出】"


def build_recent_qa_context(messages: list, *, limit: int = _RECENT_QA_LIMIT) -> list[dict[str, str]]:
    """Return the latest completed QA pairs in chronological order.

    Tool messages are intentionally excluded. This context is a bounded
    disambiguation snapshot for postprocess, not another copy of task history.
    """
    pairs: list[dict[str, str]] = []
    current_user = ""
    assistant_parts: list[str] = []

    def flush() -> None:
        nonlocal current_user, assistant_parts
        assistant = "\n".join(part for part in assistant_parts if part).strip()
        if current_user and assistant:
            pairs.append({
                "user": current_user[-_RECENT_USER_CHARS:],
                "assistant": assistant[-_RECENT_ASSISTANT_CHARS:],
            })
        current_user = ""
        assistant_parts = []

    for message in messages:
        if isinstance(message, UserMessage):
            flush()
            current_user = _message_content_text(message.content)
        elif isinstance(message, AssistantMessage):
            text = str(message.content or "").strip()
            if text.startswith(_FIRST_TOKEN_CONTEXT_PREFIX):
                text = text.removeprefix(_FIRST_TOKEN_CONTEXT_PREFIX).lstrip()
            if current_user and text:
                assistant_parts.append(text)
        elif isinstance(message, ToolResultMessage):
            continue
    flush()

    bounded_limit = max(0, min(int(limit or 0), _RECENT_QA_LIMIT))
    return pairs[-bounded_limit:] if bounded_limit else []


async def enqueue_post_turn_tasks(
    c,
    *,
    tenant_key: str,
    session_key: str,
    user_message: str,
    assistant_reply: str,
    first_token_reply: str = "",
    main_assistant_reply: str = "",
    media: list[str] | None = None,
    tool_calls: list[dict] | None = None,
    tool_results: list[dict] | None = None,
    tool_invocations: list[dict] | None = None,
    runtime_tasks: list[dict] | None = None,
    recent_qa: list[dict] | None = None,
) -> None:
    """Queue postprocess and obligation extraction for a completed main turn."""
    common_payload = {
        "tenant_key": tenant_key,
        "session_key": session_key,
        "user_message": user_message,
        "assistant_reply": assistant_reply,
        "first_token_reply": first_token_reply,
        "main_assistant_reply": main_assistant_reply or assistant_reply,
    }
    postprocess_payload = {
        **common_payload,
        "recent_qa": _normalize_recent_qa(recent_qa),
    }
    obligation_payload = {
        **common_payload,
        # Deterministic obligation checks consume these bounded facts. Cold
        # Path never renders them into the model prompt.
        "execution_facts": {
            "media": list(media or [])[:8],
            "tool_results": _compact_tool_results(tool_results),
            "tool_invocations": _compact_tool_invocations(tool_invocations),
            "runtime_tasks": _compact_runtime_tasks(runtime_tasks),
        },
    }
    tasks = [
        TaskEnvelope(
            task_type="postprocess",
            payload=postprocess_payload,
            stream=MojingTaskStream.POSTPROCESS,
            tenant_key=tenant_key,
            session_key=session_key,
            scope_key=f"postprocess:{tenant_key}:USER.md",
            service_role="mojing:post-turn",
        ),
        TaskEnvelope(
            task_type="obligation_extract",
            payload=obligation_payload,
            stream=MojingTaskStream.OBLIGATION_EXTRACT,
            tenant_key=tenant_key,
            session_key=session_key,
            scope_key=f"obligation_extract:{tenant_key}",
            service_role="mojing:post-turn",
        ),
    ]

    results = await asyncio.gather(
        *[c.runtime.submit_task(t) for t in tasks],
        return_exceptions=True,
    )
    for task, result in zip(tasks, results):
        if isinstance(result, Exception):
            logger.warning(
                "post-turn enqueue failed: type={} tenant={} session={} err={}",
                task.task_type, tenant_key, session_key, result,
            )
        else:
            logger.info(
                "post-turn queued: type={} tenant={} session={} queue_id={}",
                task.task_type, tenant_key, session_key, result,
            )


def _normalize_recent_qa(items: list[dict] | None) -> list[dict[str, str]]:
    normalized: list[dict[str, str]] = []
    for item in list(items or [])[-_RECENT_QA_LIMIT:]:
        if not isinstance(item, dict):
            continue
        user = str(item.get("user") or "").strip()[-_RECENT_USER_CHARS:]
        assistant = str(item.get("assistant") or "").strip()[-_RECENT_ASSISTANT_CHARS:]
        if user and assistant:
            normalized.append({"user": user, "assistant": assistant})
    return normalized


def _message_content_text(content: Any) -> str:
    if isinstance(content, str):
        return content.strip()
    if not isinstance(content, list):
        return str(content or "").strip()

    parts: list[str] = []
    for item in content:
        if not isinstance(item, dict):
            if item:
                parts.append(str(item))
            continue
        if item.get("type") in {"image_url", "input_image"} or "image_url" in item:
            parts.append("[用户上传了图片]")
            continue
        text = item.get("text") or item.get("content")
        if text:
            parts.append(str(text))
    return "\n".join(part.strip() for part in parts if part.strip()).strip()


def _compact_tool_invocations(items: list[dict] | None) -> list[dict[str, str]]:
    keys = (
        "tool_name",
        "status",
        "runtime_task_id",
        "business_ref_type",
        "business_ref_id",
    )
    return [
        {key: str(item.get(key) or "") for key in keys}
        for item in list(items or [])[:20]
        if isinstance(item, dict)
    ]


def _compact_tool_results(items: list[dict] | None) -> list[dict[str, str]]:
    compact: list[dict[str, str]] = []
    for item in list(items or [])[:20]:
        if not isinstance(item, dict):
            continue
        parsed = _parse_result_payload(item.get("result") or item.get("content"))
        compact.append({
            "tool_name": str(item.get("tool_name") or parsed.get("tool") or ""),
            "task_id": str(parsed.get("task_id") or ""),
            "runtime_task_id": str(parsed.get("runtime_task_id") or ""),
            "business_ref_type": str(parsed.get("business_ref_type") or ""),
            "business_ref_id": str(parsed.get("business_ref_id") or ""),
            "job_id": str(parsed.get("job_id") or ""),
            "status": str(parsed.get("status") or parsed.get("action") or ""),
        })
    return compact


def _compact_runtime_tasks(items: list[dict] | None) -> list[dict[str, str]]:
    compact: list[dict[str, str]] = []
    for item in list(items or [])[:30]:
        if not isinstance(item, dict):
            continue
        input_json = item.get("input_json")
        if not isinstance(input_json, dict):
            input_json = item.get("payload") if isinstance(item.get("payload"), dict) else {}
        compact.append({
            "task_id": str(item.get("task_id") or ""),
            "task_type": str(item.get("task_type") or ""),
            "session_key": str(item.get("session_key") or ""),
            "tool_name": str(item.get("tool_name") or ""),
            "status": str(item.get("status") or ""),
            "business_ref_type": str(item.get("business_ref_type") or ""),
            "business_ref_id": str(item.get("business_ref_id") or ""),
            "action_key": str(input_json.get("action_key") or ""),
            "source": str(input_json.get("source") or ""),
            "target_session_key": str(input_json.get("session_key") or ""),
            "job_id": str(input_json.get("job_id") or ""),
            "message_id": str(input_json.get("message_id") or ""),
        })
    return compact


def _parse_result_payload(value: Any) -> dict[str, Any]:
    if isinstance(value, dict):
        return value
    if not isinstance(value, str) or not value.strip():
        return {}
    try:
        parsed = json.loads(value)
    except json.JSONDecodeError:
        return {}
    return parsed if isinstance(parsed, dict) else {}
