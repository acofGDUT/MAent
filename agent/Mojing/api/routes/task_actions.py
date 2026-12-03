"""Authenticated task operations for HotGo; never accept client task payloads."""
from __future__ import annotations

import hmac
import os
import uuid

from fastapi import APIRouter, HTTPException, Request

router = APIRouter()
STREAMS = {
    "deep_research": "deep_research",
    "skin_diary_generation": "skin_diary",
    "cabinet_product_research": "cabinet_product",
}


async def perform_task_action(container, *, tenant_key, task_id, action, idempotency_key):
    repo = container.runtime_task_repo
    # Serialize all operations on the original task across Agent processes.
    async with container.db.acquire() as conn:
        async with conn.transaction():
            await conn.execute("SELECT pg_advisory_xact_lock(hashtext($1))", f"task-action:{tenant_key}:{task_id}")
            original = await repo.get(task_id)
            if original is None or original.tenant_key != tenant_key:
                raise HTTPException(404, "TASK_NOT_FOUND")
            if original.task_type not in STREAMS:
                raise HTTPException(409, "TASK_ACTION_UNSUPPORTED")
            if action == "cancel":
                if original.status == "succeeded":
                    raise HTTPException(409, "TASK_ALREADY_COMPLETED")
                if original.status not in {"cancelled", "failed"}:
                    await repo.mark_cancelled(task_id, summary="用户取消了任务")
                return {"task_id": task_id, "status": "cancelled" if original.status != "failed" else "failed"}
            if action != "retry" or original.status not in {"failed", "cancelled"}:
                raise HTTPException(409, "TASK_NOT_RETRYABLE")
            retry_id = uuid.uuid5(uuid.NAMESPACE_URL, f"mojing:{tenant_key}:{task_id}:{idempotency_key}").hex
            existing = await repo.get(retry_id)
            enqueue_failed = (existing is not None and existing.status == "failed"
                and getattr(existing, "summary", None) == "runtime task enqueue failed"
                and not getattr(existing, "queue_message_id", None))
            if existing is not None and not enqueue_failed:
                return {"task_id": retry_id, "status": existing.status, "replay": True}
            task = await repo.get_retry_envelope(task_id)
            if task is None or task.tenant_key != tenant_key:
                raise HTTPException(404, "TASK_NOT_FOUND")
            task.task_id = retry_id
            await container.runtime.submit_task(task, tool_name=original.tool_name, summary="用户重试任务")
            return {"task_id": retry_id, "status": "queued", "replay": False}


@router.post("/internal/tasks/{task_id}/{action}")
async def task_action(task_id: str, action: str, request: Request):
    token = os.getenv("MOJING_AGENT_PROJECTION_TOKEN") or os.getenv("HOTGO_AGENT_PROJECTION_TOKEN") or ""
    supplied = request.headers.get("authorization", "")
    if not token or not hmac.compare_digest(supplied, f"Bearer {token}"):
        raise HTTPException(401, "SERVICE_AUTH_INVALID")
    try:
        body = await request.json()
    except ValueError:
        raise HTTPException(400, "TASK_ACTION_INVALID")
    if not isinstance(body, dict):
        raise HTTPException(400, "TASK_ACTION_INVALID")
    tenant = str(body.get("user_id") or "").strip()
    key = str(body.get("idempotency_key") or "").strip()
    if not tenant or not key or len(key) > 200 or action not in {"retry", "cancel"}:
        raise HTTPException(400, "TASK_ACTION_INVALID")
    return await perform_task_action(request.app.state.container, tenant_key=tenant,
        task_id=task_id, action=action, idempotency_key=key)
