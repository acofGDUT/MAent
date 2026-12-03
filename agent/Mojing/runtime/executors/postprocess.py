"""Post-turn document postprocess executors."""

from __future__ import annotations

from typing import TYPE_CHECKING, Awaitable, Callable

from loguru import logger

from simpleclaw.runtime.task_protocol import TaskEnvelope, TaskExecutionResult

if TYPE_CHECKING:
    from simpleclaw.harness.hooks import PostrunHook


def make_postprocess_executor(
    hook: "PostrunHook",
) -> Callable[[TaskEnvelope], Awaitable[TaskExecutionResult]]:
    """PostprocessHook：用 LLM 重写 USER.md。"""
    from simpleclaw.harness.hooks import TurnContext
    from Mojing.storage.document_repo import document_write_context

    async def execute(task: TaskEnvelope) -> TaskExecutionResult:
        p = task.payload
        ctx = TurnContext(
            tenant_key=p["tenant_key"],
            session_key=p["session_key"],
            user_message=p.get("user_message", ""),
            assistant_reply=p.get("assistant_reply", ""),
            media=list(p.get("media") or []),
            first_token_reply=p.get("first_token_reply", ""),
            main_assistant_reply=p.get("main_assistant_reply", ""),
            recent_qa=list(p.get("recent_qa") or []),
            postprocess_hints=list(p.get("postprocess_hints") or []),
            tool_calls=list(p.get("tool_calls") or []),
            tool_results=list(p.get("tool_results") or []),
            tool_invocations=list(p.get("tool_invocations") or []),
            runtime_tasks=list(p.get("runtime_tasks") or []),
        )
        with document_write_context(
            change_source=str(task.task_type or "postprocess"),
            source_task_id=task.task_id,
            session_key=ctx.session_key,
            trace_id=task.trace_id,
            change_summary=f"{task.task_type} document update",
            operator_id=task.service_role or "agent",
        ):
            result = await hook.on_turn_end(ctx)
        logger.info(
            "executor.postprocess {}: tenant={} session={} summary={}",
            result.status,
            p["tenant_key"],
            p["session_key"],
            result.summary or "(none)",
        )
        return result

    return execute
