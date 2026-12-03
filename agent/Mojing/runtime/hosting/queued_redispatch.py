"""Redeliver queued runtime tasks that never received a Redis message id."""

from __future__ import annotations

import asyncio
from typing import Any

from loguru import logger

from simpleclaw.runtime.task_protocol import TaskEnvelope
from Mojing.storage.runtime_task_helpers import datetime_ms


class QueuedRedispatcher:
    """Scan ``queued`` rows with an empty ``queue_message_id`` and enqueue them.

    The claim status is ``pending_dispatch``. A second scanner skips rows that
    are already claimed, and a crash after the claim is picked up again once
    the row is older than ``min_age_s``.
    """

    def __init__(
        self,
        *,
        task_repo: Any,
        task_queue: Any,
        interval_s: float = 15.0,
        min_age_s: float = 30.0,
        batch_size: int = 20,
    ) -> None:
        self._repo = task_repo
        self._queue = task_queue
        self._interval_s = max(1.0, float(interval_s))
        self._min_age_s = max(0.0, float(min_age_s))
        self._batch_size = max(1, min(int(batch_size), 100))
        self._stop = asyncio.Event()

    def stop(self) -> None:
        self._stop.set()

    async def run(self) -> None:
        while not self._stop.is_set():
            try:
                await self.run_once()
            except Exception:
                logger.exception("Queued redispatch scan failed")
            try:
                await asyncio.wait_for(self._stop.wait(), timeout=self._interval_s)
            except asyncio.TimeoutError:
                continue

    async def run_once(self) -> int:
        rows = await self._repo.claim_missing_queue_message(
            min_age_s=self._min_age_s,
            limit=self._batch_size,
        )
        delivered = 0
        for row in rows or []:
            if await self._deliver(row):
                delivered += 1
        if delivered:
            logger.info("Redispatched queued tasks missing a queue message id: {}", delivered)
        return delivered

    async def _deliver(self, row: dict[str, Any]) -> bool:
        task_id = str(row.get("task_id") or "").strip()
        if not task_id:
            return False
        enqueued = False
        try:
            envelope = envelope_from_row(row)
            if not envelope.stream or not envelope.task_type:
                raise ValueError(f"task {task_id} is missing stream or task_type")
            message_id = str(await self._queue.enqueue(envelope) or "").strip()
            if not message_id:
                raise RuntimeError(f"task {task_id} enqueue returned an empty message id")
            enqueued = True
            finished = await self._repo.finish_redispatch(task_id, message_id)
            if not finished:
                logger.warning(
                    "Redispatch enqueued task {} as {} but did not attach the message id",
                    task_id,
                    message_id,
                )
            return bool(finished)
        except Exception:
            logger.exception("Queued redispatch failed for task {}", task_id)
            if enqueued:
                return False
            try:
                await self._repo.release_redispatch(task_id)
            except Exception:
                logger.exception("Queued redispatch release failed for task {}", task_id)
            return False


def envelope_from_row(row: dict[str, Any]) -> TaskEnvelope:
    payload = row.get("payload")
    if not isinstance(payload, dict):
        payload = {}
    created_at_ms = datetime_ms(row.get("created_at"))
    return TaskEnvelope(
        task_type=str(row.get("task_type") or ""),
        payload=dict(payload),
        stream=str(row.get("stream_name") or ""),
        tenant_key=row.get("tenant_key"),
        session_key=row.get("session_key"),
        scope_key=row.get("scope_key"),
        trace_id=str(row.get("trace_id") or ""),
        task_id=str(row.get("task_id") or ""),
        attempt=int(row.get("attempt") or 0),
        max_attempts=int(row.get("max_attempts") or 3),
        created_at_ms=created_at_ms,
        service_role=row.get("service_role"),
    )


__all__ = ["QueuedRedispatcher", "envelope_from_row"]
