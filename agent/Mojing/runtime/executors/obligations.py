"""Obligation extraction executors."""

from __future__ import annotations

from typing import TYPE_CHECKING, Any, Awaitable, Callable

from loguru import logger

from simpleclaw.runtime.task_protocol import TaskEnvelope, TaskExecutionResult
from Mojing.services.skin_profile_context import resolve_latest_skin_profile_context
from Mojing.runtime.task_types import MojingTaskType

if TYPE_CHECKING:
    from simpleclaw.harness.hooks import PostrunHook
    from simpleclaw.runtime.services import RuntimeServices


def make_obligation_extract_executor(
    hook: "PostrunHook",
    *,
    runtime_task_repo: Any | None = None,
    obligation_repo: Any | None = None,
    runtime: "RuntimeServices | None" = None,
    skin_profile_repo: Any | None = None,
    document_repo: Any | None = None,
) -> Callable[[TaskEnvelope], Awaitable[TaskExecutionResult]]:
    """ColdPathHook：逐轮提取用户待办 / agent 承诺。

    runtime_task_repo 参数保留给旧调用点兼容；这里不能做 latest-wins，
    因为旧轮可能包含用户明确交代的后续动作。
    """
    from simpleclaw.harness.hooks import TurnContext

    async def execute(task: TaskEnvelope) -> TaskExecutionResult:
        p = task.payload
        execution_facts = p.get("execution_facts")
        if not isinstance(execution_facts, dict):
            # Drain tasks queued by the previous payload contract during a
            # rolling deploy without reintroducing it for newly queued work.
            execution_facts = {
                "media": p.get("media"),
                "tool_calls": p.get("tool_calls"),
                "tool_results": p.get("tool_results"),
                "tool_invocations": p.get("tool_invocations"),
                "runtime_tasks": p.get("runtime_tasks"),
            }
        ctx = TurnContext(
            tenant_key=p["tenant_key"],
            session_key=p["session_key"],
            user_message=p.get("user_message", ""),
            assistant_reply=p.get("assistant_reply", ""),
            media=list(execution_facts.get("media") or []),
            first_token_reply=p.get("first_token_reply", ""),
            main_assistant_reply=p.get("main_assistant_reply", ""),
            postprocess_hints=list(p.get("postprocess_hints") or []),
            tool_calls=list(execution_facts.get("tool_calls") or []),
            tool_results=list(execution_facts.get("tool_results") or []),
            tool_invocations=list(execution_facts.get("tool_invocations") or []),
            runtime_tasks=list(execution_facts.get("runtime_tasks") or []),
        )
        result = await hook.on_turn_end(ctx)
        if result.status == "succeeded":
            try:
                await _dispatch_ready_image_obligations(
                    runtime_task_repo=runtime_task_repo,
                    obligation_repo=obligation_repo,
                    runtime=runtime,
                    skin_profile_repo=skin_profile_repo,
                    document_repo=document_repo,
                    tenant_key=p["tenant_key"],
                    source_session_key=p["session_key"],
                )
            except Exception as exc:
                logger.warning(
                    "obligation_extract dependency compensation failed: tenant={} session={} err={}",
                    p["tenant_key"],
                    p["session_key"],
                    exc,
                )
        logger.info(
            "executor.obligation_extract {}: tenant={} session={} summary={}",
            result.status,
            p["tenant_key"],
            p["session_key"],
            result.summary or "(none)",
        )
        return result

    return execute


def make_structured_memory_executor(
    hook: "PostrunHook",
    *,
    runtime_task_repo: Any | None = None,
    obligation_repo: Any | None = None,
    runtime: "RuntimeServices | None" = None,
    skin_profile_repo: Any | None = None,
    document_repo: Any | None = None,
) -> Callable[[TaskEnvelope], Awaitable[TaskExecutionResult]]:
    """Legacy alias for queued structured_memory tasks."""
    return make_obligation_extract_executor(
        hook,
        runtime_task_repo=runtime_task_repo,
        obligation_repo=obligation_repo,
        runtime=runtime,
        skin_profile_repo=skin_profile_repo,
        document_repo=document_repo,
    )


async def _dispatch_ready_image_obligations(
    *,
    runtime_task_repo: Any | None,
    obligation_repo: Any | None,
    runtime: "RuntimeServices | None",
    skin_profile_repo: Any | None,
    document_repo: Any | None,
    tenant_key: str,
    source_session_key: str,
) -> list[dict[str, Any]]:
    """Dispatch newly extracted obligations when the dependency is already true."""
    tenant_key = str(tenant_key or "").strip()
    if (
        not tenant_key
        or runtime_task_repo is None
        or obligation_repo is None
        or runtime is None
    ):
        return []

    latest = await runtime_task_repo.find_latest_task_for(
        tenant_key=tenant_key,
        task_type=MojingTaskType.IMAGE_ANALYSIS,
    )
    if str((latest or {}).get("status") or "").strip().lower() != "succeeded":
        return []

    profile_id = None
    if str((latest or {}).get("business_ref_type") or "") == "tenant_skin_profile":
        profile_id = (latest or {}).get("business_ref_id")
    if not profile_id and skin_profile_repo is not None:
        profile = await skin_profile_repo.get_latest(tenant_key)
        profile_id = (profile or {}).get("profile_id")
    source_task_id = str((latest or {}).get("task_id") or "")
    skin_profile_context = await resolve_latest_skin_profile_context(
        tenant_key=tenant_key,
        runtime_task_repo=runtime_task_repo,
        skin_profile_repo=skin_profile_repo,
        source_task_id=source_task_id,
    )
    if not profile_id:
        profile_id = skin_profile_context.get("profile_id")

    from Mojing.runtime.obligations import (
        DEPENDENCY_IMAGE_ANALYSIS_SUCCEEDED,
        dispatch_obligations_for_dependency,
    )

    return await dispatch_obligations_for_dependency(
        obligation_repo=obligation_repo,
        runtime=runtime,
        tenant_key=tenant_key,
        dependency_type=DEPENDENCY_IMAGE_ANALYSIS_SUCCEEDED,
        source_session_key=str((latest or {}).get("session_key") or source_session_key or ""),
        profile_id=profile_id,
        source_task_id=source_task_id,
        document_repo=document_repo,
        skin_profile_context=skin_profile_context,
    )
