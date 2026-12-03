"""Event-driven Dream wakeup for Mojing memory ledgers."""

from __future__ import annotations

import inspect
from collections.abc import Awaitable, Callable
from typing import Any

from loguru import logger

from simpleclaw.dream import (
    DreamAdmissionContext,
    DreamAdmissionPolicy,
    DreamCandidate,
    DreamScheduler,
    DreamSignal,
)
from simpleclaw.dream.protocol import now_ms


DreamAdmissionContextFactory = Callable[
    [DreamCandidate],
    DreamAdmissionContext | Awaitable[DreamAdmissionContext],
]


class DreamWakeupService:
    """Schedule Dream jobs from concrete memory ledger events.

    The source of truth for V1 is ``agent_memory_ledgers``:
    ``status='applied'`` means memory_extract has finished, and
    ``dream_status='pending'`` means Dream has not reviewed it yet.
    """

    def __init__(
        self,
        *,
        memory_ledger_repo: Any,
        scheduler: DreamScheduler,
        admission_context_factory: DreamAdmissionContextFactory | None = None,
        batch_size: int = 20,
        policy: DreamAdmissionPolicy | None = None,
    ) -> None:
        self._memory_ledger_repo = memory_ledger_repo
        self._scheduler = scheduler
        self._admission_context_factory = admission_context_factory
        self._batch_size = max(1, min(int(batch_size or 20), 100))
        self._policy = policy or DreamAdmissionPolicy()

    async def emit_memory_ledger_applied(self, ledger_id: str) -> str:
        """Wake Dream after memory_extract marks one ledger applied."""

        ledger_id = str(ledger_id or "").strip()
        if not ledger_id:
            return "noop"
        ledger = await self._memory_ledger_repo.get_ledger(ledger_id)
        if ledger is None:
            return "missing_ledger"
        if getattr(ledger, "status", None) != "applied":
            return "ledger_not_applied"
        if getattr(ledger, "dream_status", None) != "pending":
            return "ledger_not_pending"
        return await self.try_schedule_for_tenant(
            tenant_key=str(getattr(ledger, "tenant_key", "") or ""),
            reason=f"memory ledger applied: {ledger_id}",
        )

    async def try_schedule_for_tenant(
        self,
        *,
        tenant_key: str,
        reason: str = "tenant memory ledgers pending global dream review",
    ) -> str:
        """Try one cheap tenant-global Dream scheduling pass."""

        tenant = str(tenant_key or "").strip()
        if not tenant:
            return "noop"
        ledgers = await self._list_pending_ledgers(tenant_key=tenant)
        if not ledgers:
            return "noop"
        return await self._schedule_ledgers(tenant=tenant, ledgers=ledgers, reason=reason)

    async def try_schedule_for_session(
        self,
        *,
        tenant_key: str,
        session_key: str,
        source: str = "main",
        reason: str = "memory ledgers pending dream review",
    ) -> str:
        """Compatibility entrypoint that now schedules tenant-global Dream."""

        del session_key, source
        return await self.try_schedule_for_tenant(tenant_key=tenant_key, reason=reason)

    async def _schedule_ledgers(self, *, tenant: str, ledgers: list[Any], reason: str) -> str:
        """Claim and schedule one already selected tenant-global ledger batch."""

        candidate = _candidate_from_ledgers(ledgers, reason=reason)
        context = await self._build_admission_context(candidate)
        decision = self._policy.admit(candidate, context)
        if not decision.allowed:
            await self._mark_deferred(ledgers, reason=decision.reason, candidate=candidate)
            logger.debug(
                "dream wakeup deferred: tenant={} reason={} ledgers={}",
                tenant,
                decision.reason,
                len(ledgers),
            )
            return "deferred"

        claimed = await self._claim_ledgers(ledgers, candidate)
        if not claimed:
            return "claim_lost"

        try:
            result = await self._scheduler.schedule(candidate, context=context)
        except Exception as exc:
            await self._mark_schedule_failed(claimed, error=str(exc) or exc.__class__.__name__, candidate=candidate)
            logger.warning(
                "dream wakeup schedule failed: tenant={} ledgers={} err={}",
                tenant,
                len(claimed),
                exc,
            )
            return "schedule_failed"
        if not result.admitted:
            await self._mark_deferred(claimed, reason=result.decision.reason, candidate=candidate)
            return "deferred"

        await self._mark_scheduled(
            claimed,
            candidate=candidate,
            job_id=result.job.job_id if result.job else "",
            queue_message_id=result.queue_message_id,
        )
        logger.info(
            "dream wakeup scheduled: tenant={} ledgers={} job={} queue={}",
            tenant,
            len(claimed),
            result.job.job_id if result.job else "",
            result.queue_message_id or "",
        )
        return "scheduled"

    async def _list_pending_ledgers(self, *, tenant_key: str) -> list[Any]:
        list_for_tenant = getattr(self._memory_ledger_repo, "list_applied_pending_for_tenant", None)
        if list_for_tenant is not None:
            return list(await list_for_tenant(
                tenant_key=tenant_key,
                limit=self._batch_size,
            ))
        # Test fallback for older in-memory fakes.
        items = await self._memory_ledger_repo.list_dream_pending(
            tenant_key=tenant_key,
            limit=self._batch_size,
        )
        return [
            item for item in items
            if getattr(item, "status", "") == "applied"
            and getattr(item, "dream_status", "pending") == "pending"
        ]

    async def _build_admission_context(self, candidate: DreamCandidate) -> DreamAdmissionContext:
        if self._admission_context_factory is None:
            return DreamAdmissionContext()
        context = self._admission_context_factory(candidate)
        if inspect.isawaitable(context):
            return await context
        return context

    async def _claim_ledgers(self, ledgers: list[Any], candidate: DreamCandidate) -> list[Any]:
        ids = [str(getattr(item, "ledger_id", "") or "") for item in ledgers]
        claim = getattr(self._memory_ledger_repo, "claim_pending_for_dream", None)
        metadata = {
            "dream_candidate_id": candidate.candidate_id,
            "dream_signal_type": "memory_ledger_batch_applied",
            "dream_claimed_at_ms": now_ms(),
        }
        if claim is not None:
            return list(await claim(
                ledger_ids=ids,
                candidate_id=candidate.candidate_id,
                metadata=metadata,
            ))
        claimed = []
        for ledger in ledgers:
            if getattr(ledger, "dream_status", "pending") != "pending":
                continue
            updated = await self._memory_ledger_repo.update_ledger(
                getattr(ledger, "ledger_id", ""),
                dream_status="claimed",
                metadata=metadata,
            )
            claimed.append(updated or ledger)
        return claimed

    async def _mark_deferred(self, ledgers: list[Any], *, reason: str, candidate: DreamCandidate) -> None:
        for ledger in ledgers:
            metadata = dict(getattr(ledger, "metadata", None) or {})
            metadata["dream_defer_reason"] = reason
            metadata["dream_last_candidate_id"] = candidate.candidate_id
            metadata["dream_attempt_count"] = int(metadata.get("dream_attempt_count") or 0) + 1
            await self._memory_ledger_repo.update_ledger(
                getattr(ledger, "ledger_id", ""),
                dream_status="pending",
                metadata=metadata,
            )

    async def _mark_schedule_failed(self, ledgers: list[Any], *, error: str, candidate: DreamCandidate) -> None:
        for ledger in ledgers:
            metadata = dict(getattr(ledger, "metadata", None) or {})
            metadata["dream_schedule_error"] = error
            metadata["dream_last_candidate_id"] = candidate.candidate_id
            metadata["dream_attempt_count"] = int(metadata.get("dream_attempt_count") or 0) + 1
            await self._memory_ledger_repo.update_ledger(
                getattr(ledger, "ledger_id", ""),
                dream_status="pending",
                metadata=metadata,
            )

    async def _mark_scheduled(
        self,
        ledgers: list[Any],
        *,
        candidate: DreamCandidate,
        job_id: str,
        queue_message_id: str | None,
    ) -> None:
        metadata = {
            "dream_candidate_id": candidate.candidate_id,
            "dream_job_id": job_id,
            "dream_queue_message_id": queue_message_id,
            "dream_signal_type": "memory_ledger_batch_applied",
            "dream_scheduled_at_ms": now_ms(),
        }
        for ledger in ledgers:
            await self._memory_ledger_repo.update_ledger(
                getattr(ledger, "ledger_id", ""),
                dream_status="scheduled",
                metadata=metadata,
            )


def _candidate_from_ledgers(ledgers: list[Any], *, reason: str) -> DreamCandidate:
    first = ledgers[0]
    tenant_key = str(getattr(first, "tenant_key", "") or "")
    session_keys = sorted({
        str(getattr(item, "session_key", "") or "").strip()
        for item in ledgers
        if str(getattr(item, "session_key", "") or "").strip()
    })
    sources = sorted({
        str(getattr(item, "source", "") or "main").strip() or "main"
        for item in ledgers
    })
    signal = DreamSignal(
        tenant_key=tenant_key,
        session_key=None,
        namespace="global_memory",
        signal_type="memory_ledger_batch_applied",
        reason=reason,
        subject_type="memory_ledger_batch",
        subject_id=_batch_subject_id(ledgers),
        source_type="memory_compression",
        source_id=_batch_subject_id(ledgers),
        input_cursor=_input_cursor(ledgers),
        payload={
            "memory_ledger_ids": _ledger_ids(ledgers),
            "sources": sources,
            "session_keys": session_keys,
            "message_range": _message_range(ledgers),
        },
        read_assets=[
            "memory_ledger",
            "session_messages",
            "memory_entries",
            "runtime_tasks",
            "document_versions",
        ],
        write_assets=["dream_artifact"],
    )
    return DreamCandidate.from_signal(signal, trigger="memory_threshold")


def _ledger_ids(ledgers: list[Any]) -> list[str]:
    return [str(getattr(item, "ledger_id", "") or "") for item in ledgers if str(getattr(item, "ledger_id", "") or "")]


def _batch_subject_id(ledgers: list[Any]) -> str:
    ids = _ledger_ids(ledgers)
    if len(ids) == 1:
        return ids[0]
    return f"{ids[0]}+{len(ids)}" if ids else "memory_ledger_batch"


def _message_range(ledgers: list[Any]) -> dict[str, int | None]:
    starts = [getattr(item, "message_seq_start", None) for item in ledgers]
    ends = [getattr(item, "message_seq_end", None) for item in ledgers]
    start_values = [int(value) for value in starts if value is not None]
    end_values = [int(value) for value in ends if value is not None]
    return {
        "start": min(start_values) if start_values else None,
        "end": max(end_values) if end_values else None,
    }


def _input_cursor(ledgers: list[Any]) -> str | None:
    if len(ledgers) == 1:
        cursor = str(getattr(ledgers[0], "input_cursor", "") or "").strip()
        if cursor:
            return cursor
    starts = [getattr(item, "last_consolidated_from", None) for item in ledgers]
    ends = [getattr(item, "last_consolidated_to", None) for item in ledgers]
    start_values = [int(value) for value in starts if value is not None]
    end_values = [int(value) for value in ends if value is not None]
    if start_values and end_values:
        return f"{min(start_values)}:{max(end_values)}"
    value = _message_range(ledgers)
    if value["start"] is not None and value["end"] is not None:
        return f"{value['start']}:{value['end']}"
    ids = _ledger_ids(ledgers)
    return ids[0] if ids else None
