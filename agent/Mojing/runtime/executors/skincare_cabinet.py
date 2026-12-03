"""Skincare cabinet runtime executors."""

from __future__ import annotations

import inspect
from typing import Awaitable, Callable

from simpleclaw.runtime.task_protocol import TaskEnvelope, TaskExecutionResult


def make_cabinet_product_research_executor(
    *,
    mq_submitter: object | None = None,
) -> Callable[[TaskEnvelope], Awaitable[TaskExecutionResult]]:
    """Publish skincare_cabinet.requested to Kafka and wait for SkinVault status events."""

    async def execute(task: TaskEnvelope) -> TaskExecutionResult:
        if mq_submitter is None:
            return TaskExecutionResult.failed(
                "skincare cabinet Kafka submitter is disabled",
                summary="skincare cabinet Kafka submitter is disabled",
            )
        submitted = mq_submitter.submit(task)  # type: ignore[attr-defined]
        if inspect.isawaitable(submitted):
            return await submitted
        return submitted

    return execute


def make_cabinet_product_record_executor(
    *,
    cabinet_repo,
) -> Callable[[TaskEnvelope], Awaitable[TaskExecutionResult]]:
    """把已调研产品正式加入护肤柜，用于 cold path obligation 自动履约。"""

    async def execute(task: TaskEnvelope) -> TaskExecutionResult:
        payload = dict(task.payload or {})
        tenant_key = str(task.tenant_key or payload.get("tenant_key") or "").strip()
        product_id_raw = payload.get("product_id")
        try:
            product_id = int(product_id_raw)
        except Exception:
            return TaskExecutionResult.failed(
                "missing product_id",
                summary="cabinet product record missing product_id",
            )
        if product_id <= 0 or not tenant_key:
            return TaskExecutionResult.failed(
                "invalid product_id or tenant_key",
                summary="cabinet product record invalid input",
            )

        user_id = tenant_key
        existing = await cabinet_repo.get(product_id=product_id, user_id=user_id)
        if existing is None:
            return TaskExecutionResult.failed(
                "skincare cabinet product not found",
                summary="cabinet product record product not found",
                details={"product_id": product_id},
            )
        if int(existing.get("in_cabinet") or 0) == 1:
            return TaskExecutionResult.noop(
                summary="cabinet product already in cabinet",
                details={"product_id": product_id, "in_cabinet": 1},
            )

        usage_status = str(payload.get("usage_status") or "").strip() or None
        updated = await cabinet_repo.mark_in_cabinet(
            product_id=product_id,
            user_id=user_id,
            usage_status=usage_status,
        )
        if updated is None:
            return TaskExecutionResult.failed(
                "failed to update skincare cabinet product",
                summary="cabinet product record update failed",
                details={"product_id": product_id},
            )
        return TaskExecutionResult.succeeded(
            summary="cabinet product recorded in cabinet",
            details={
                "product_id": product_id,
                "in_cabinet": 1,
                "brand": updated.get("brand"),
                "product_name": updated.get("product_name"),
            },
        )

    return execute
