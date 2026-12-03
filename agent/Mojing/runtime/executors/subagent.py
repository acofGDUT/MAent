"""Subagent dispatch executor."""

from __future__ import annotations

from typing import TYPE_CHECKING, Awaitable, Callable

from loguru import logger

from simpleclaw.runtime.task_protocol import TaskEnvelope, TaskExecutionResult
from simpleclaw.subagent.runtime import SubagentRunRequest

if TYPE_CHECKING:
    from Mojing.storage.subagent_store import SubagentStore


def make_subagent_dispatch_executor(
    subagent_store: "SubagentStore",
) -> Callable[[TaskEnvelope], Awaitable[TaskExecutionResult]]:
    """在后台运行一轮子 Agent 对话（如肌肤日记）。"""

    async def execute(task: TaskEnvelope) -> TaskExecutionResult:
        p = task.payload
        session_key = p["session_key"]
        tenant_key  = p["tenant_key"]
        message     = p.get("user_query") or p["message"]
        handoff_contract = _enrich_handoff_contract(p, parent_handoff_task_id=task.task_id)
        subagent = subagent_store.find_subagent(session_key)
        subagent_name = getattr(subagent, "name", "") or _subagent_name_from_session(session_key)
        subagent_run_request = SubagentRunRequest(
            tenant_key=tenant_key,
            session_key=session_key,
            subagent_name=subagent_name,
            objective=_compact_subagent_objective(message),
            run_mode="handoff",
            owner_type="runtime_task",
            owner_id=task.task_id,
            trace_id=task.trace_id,
            input_refs={
                "runtime_task_id": task.task_id,
                "origin_session_key": str(p.get("origin_session_key") or ""),
                "source": str(p.get("source") or ""),
                "source_task_id": str(p.get("source_task_id") or ""),
                "source_image_id": str(p.get("source_image_id") or ""),
                "source_image_ref": str(p.get("source_image_ref") or ""),
            },
            payload={
                "message": message,
                "handoff_contract": handoff_contract,
                "task_type": task.task_type,
                "service_role": task.service_role or "",
            },
        )

        await subagent_store.run_turn(
            session_key=session_key,
            tenant_key=tenant_key,
            message=message,
            origin_session_key=p.get("origin_session_key"),
            handoff_contract=handoff_contract,
            subagent_run_request=subagent_run_request,
            runtime_task_id=task.task_id,
        )
        logger.info(
            "executor.subagent_dispatch ok: session={} tenant={}",
            session_key, tenant_key,
        )
        return TaskExecutionResult.succeeded(
            summary="subagent dispatch completed",
        )

    return execute


def _enrich_handoff_contract(
    payload: dict,
    *,
    parent_handoff_task_id: str,
) -> dict[str, object]:
    contract = dict(payload.get("handoff_contract") or {})
    if contract:
        contract["parent_handoff_task_id"] = str(parent_handoff_task_id or "").strip()
        original = str(payload.get("original_user_query") or payload.get("message") or "").strip()
        if original:
            contract["original_user_query"] = original
        for key in ("origin_session_key", "source_task_id", "source_image_id", "source_image_ref"):
            value = str(payload.get(key) or "").strip()
            if value:
                contract[key] = value
    return contract


def _subagent_name_from_session(session_key: str) -> str:
    text = str(session_key or "").strip()
    if ":" in text:
        return text.split(":", 1)[0] or "subagent"
    return text or "subagent"


def _compact_subagent_objective(message: object, *, limit: int = 240) -> str:
    text = " ".join(str(message or "").split()).strip()
    if not text:
        return "subagent dispatch"
    return text if len(text) <= limit else text[:limit].rstrip() + "..."
