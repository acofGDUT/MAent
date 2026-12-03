from __future__ import annotations

import unittest
import sys
import types
from types import SimpleNamespace

sys.modules.setdefault("loguru", types.SimpleNamespace(logger=types.SimpleNamespace(
    info=lambda *_, **__: None,
    debug=lambda *_, **__: None,
    warning=lambda *_, **__: None,
    error=lambda *_, **__: None,
)))
sys.modules.setdefault("yaml", types.SimpleNamespace(
    safe_load=lambda *_args, **_kwargs: {},
    safe_dump=lambda *_args, **_kwargs: "",
))
sys.modules.setdefault("aiomysql", types.SimpleNamespace(create_pool=lambda *_, **__: None))
sys.modules.setdefault("dotenv", types.SimpleNamespace(load_dotenv=lambda *_, **__: None))

from simpleclaw.dream import (
    DreamAdmissionContext,
    DreamArtifact,
    DreamCandidate,
    DreamExecutor,
    DreamResult,
    DreamScheduler,
    InMemoryDreamStore,
)
from Mojing.runtime.dream import DreamWakeupService


class _Runtime:
    def __init__(self) -> None:
        self.tasks = []
        self.summaries = []

    async def submit_task(self, task, *, summary=None):
        self.tasks.append(task)
        self.summaries.append(summary)
        return "queue-1"


class DreamRuntimeTest(unittest.IsolatedAsyncioTestCase):
    async def test_denies_when_session_busy(self) -> None:
        store = InMemoryDreamStore()
        scheduler = DreamScheduler(store=store)
        candidate = DreamCandidate(
            tenant_key="tenant-1",
            session_key="main:tenant-1",
            trigger="memory_threshold",
            reason="memory has enough deltas",
        )

        result = await scheduler.schedule(
            candidate,
            context=DreamAdmissionContext(session_busy=True),
        )

        self.assertFalse(result.decision.allowed)
        self.assertEqual(result.decision.reason, "session_busy")
        self.assertEqual(store.candidates[candidate.candidate_id].status, "skipped")
        self.assertEqual(store.jobs, {})

    async def test_admits_and_enqueues_when_idle(self) -> None:
        store = InMemoryDreamStore()
        runtime = _Runtime()
        scheduler = DreamScheduler(store=store, runtime=runtime)
        candidate = DreamCandidate(
            tenant_key="tenant-1",
            session_key="main:tenant-1",
            trigger="idle_session",
            reason="session is idle",
            input_cursor="msg:42",
        )

        result = await scheduler.schedule(candidate)

        self.assertTrue(result.admitted)
        self.assertEqual(result.queue_message_id, "queue-1")
        self.assertEqual(len(runtime.tasks), 1)
        self.assertEqual(runtime.tasks[0].task_type, "dream")
        self.assertEqual(runtime.tasks[0].scope_key, "dream:tenant-1:main:tenant-1:default")
        self.assertEqual(runtime.tasks[0].payload["input_cursor"], "msg:42")
        self.assertEqual(store.candidates[candidate.candidate_id].status, "superseded")
        self.assertEqual(store.jobs[result.job.job_id].status, "queued")  # type: ignore[union-attr]

    async def test_executor_persists_artifacts_and_marks_succeeded(self) -> None:
        store = InMemoryDreamStore()
        candidate = DreamCandidate(
            tenant_key="tenant-1",
            session_key="main:tenant-1",
            trigger="manual",
            reason="manual dream",
        )
        scheduled = await DreamScheduler(store=store).schedule(
            candidate,
            context=DreamAdmissionContext(force=True),
        )
        job = scheduled.job
        assert job is not None

        async def runner(job):
            artifact = DreamArtifact(
                job_id=job.job_id,
                artifact_type="memory_summary",
                content="User prefers lightweight routines.",
                status="validated",
            )
            return DreamResult.succeeded(
                job.job_id,
                summary="dream wrote memory summary",
                artifacts=[artifact],
            )

        result = await DreamExecutor(store=store, runner=runner).execute(job.to_task_envelope())

        self.assertEqual(result.status, "succeeded")
        self.assertEqual(store.jobs[job.job_id].status, "succeeded")
        self.assertEqual(len(store.artifacts), 1)
        artifact = next(iter(store.artifacts.values()))
        self.assertEqual(artifact.artifact_type, "memory_summary")
        self.assertEqual(artifact.status, "validated")

    async def test_executor_drains_admitted_jobs_without_runtime_queue(self) -> None:
        store = InMemoryDreamStore()
        candidate = DreamCandidate(
            tenant_key="tenant-1",
            session_key="main:tenant-1",
            trigger="manual",
            reason="manual dream",
        )
        scheduled = await DreamScheduler(store=store).schedule(
            candidate,
            context=DreamAdmissionContext(force=True),
        )
        job = scheduled.job
        assert job is not None

        async def runner(job):
            return DreamResult.succeeded(job.job_id, summary="drained dream")

        results = await DreamExecutor(store=store, runner=runner).drain_ready()

        self.assertEqual(len(results), 1)
        self.assertEqual(results[0].status, "succeeded")
        self.assertEqual(store.jobs[job.job_id].status, "succeeded")


class _FakeLedgerRepo:
    """最小化 MemoryLedgerRepository：返回固定的 pending 列表并记录 update/claim。"""

    def __init__(self, ledgers) -> None:
        self._ledgers = ledgers
        self.updates: list[tuple[str, dict]] = []

    async def get_ledger(self, ledger_id: str):
        for ledger in self._ledgers:
            if ledger.ledger_id == ledger_id:
                return ledger
        return None

    async def list_applied_pending_for_session(self, *, tenant_key: str, session_key: str, source: str = "main", limit: int = 20):
        return [
            ledger for ledger in self._ledgers
            if ledger.tenant_key == tenant_key
            and ledger.session_key == session_key
            and ledger.source == source
            and ledger.status == "applied"
            and getattr(ledger, "dream_status", "pending") == "pending"
        ][:limit]

    async def list_applied_pending_for_tenant(self, *, tenant_key: str, limit: int = 20):
        return [
            ledger for ledger in self._ledgers
            if ledger.tenant_key == tenant_key
            and ledger.status == "applied"
            and getattr(ledger, "dream_status", "pending") == "pending"
        ][:limit]

    async def claim_pending_for_dream(self, *, ledger_ids, candidate_id: str, metadata=None):
        claimed = []
        for ledger in self._ledgers:
            if ledger.ledger_id in ledger_ids and getattr(ledger, "dream_status", "pending") == "pending":
                ledger.dream_status = "claimed"
                ledger.metadata = {**getattr(ledger, "metadata", {}), **(metadata or {})}
                claimed.append(ledger)
        return claimed

    async def update_ledger(self, ledger_id: str, **kwargs):
        self.updates.append((ledger_id, kwargs))
        for ledger in self._ledgers:
            if ledger.ledger_id == ledger_id:
                if "dream_status" in kwargs:
                    ledger.dream_status = kwargs["dream_status"]
                if "metadata" in kwargs:
                    ledger.metadata = {**getattr(ledger, "metadata", {}), **(kwargs["metadata"] or {})}
                return ledger
        return None


def _ledger(**overrides):
    base = dict(
        ledger_id="led-1",
        tenant_key="tenant-1",
        session_key="main:tenant-1",
        source="main",
        status="applied",
        dream_status="pending",
        metadata={},
        input_cursor="msg:42",
        message_seq_start=1,
        message_seq_end=9,
    )
    base.update(overrides)
    return SimpleNamespace(**base)


class DreamWakeupTest(unittest.IsolatedAsyncioTestCase):
    """DreamWakeupService 的事件驱动调度闸门。"""

    def _wakeup(self, ledger_repo, *, runtime=None, context=None):
        store = InMemoryDreamStore()
        scheduler = DreamScheduler(store=store, runtime=runtime)
        async def _context_factory(_candidate):
            return context or DreamAdmissionContext()
        wakeup = DreamWakeupService(
            memory_ledger_repo=ledger_repo,
            scheduler=scheduler,
            admission_context_factory=_context_factory,
        )
        return wakeup, store

    async def test_busy_session_defers_without_scheduling(self) -> None:
        ledger_repo = _FakeLedgerRepo([_ledger()])
        wakeup, store = self._wakeup(
            ledger_repo,
            context=DreamAdmissionContext(session_busy=True),
        )

        result = await wakeup.try_schedule_for_session(
            tenant_key="tenant-1",
            session_key="main:tenant-1",
            source="main",
        )

        self.assertEqual(result, "deferred")
        self.assertEqual(store.jobs, {})
        self.assertEqual(ledger_repo._ledgers[0].dream_status, "pending")
        self.assertEqual(ledger_repo._ledgers[0].metadata["dream_defer_reason"], "session_busy")

    async def test_applied_ledger_schedules_with_memory_threshold_trigger(self) -> None:
        ledger_repo = _FakeLedgerRepo([_ledger()])
        runtime = _Runtime()
        wakeup, store = self._wakeup(ledger_repo, runtime=runtime)

        result = await wakeup.emit_memory_ledger_applied("led-1")

        self.assertEqual(result, "scheduled")
        self.assertEqual(len(store.candidates), 1)
        candidate = next(iter(store.candidates.values()))
        self.assertEqual(candidate.trigger, "memory_threshold")
        self.assertEqual(candidate.payload["signal"]["signal_type"], "memory_ledger_batch_applied")
        self.assertEqual(candidate.payload["signal"]["payload"]["memory_ledger_ids"], ["led-1"])
        self.assertEqual(ledger_repo._ledgers[0].dream_status, "scheduled")
        self.assertIn("dream_job_id", ledger_repo._ledgers[0].metadata)

    async def test_schedule_failure_rolls_claim_back_to_pending(self) -> None:
        class _FailingRuntime:
            async def submit_task(self, task, *, summary=None):
                del task, summary
                raise RuntimeError("queue offline")

        ledger_repo = _FakeLedgerRepo([_ledger()])
        wakeup, store = self._wakeup(ledger_repo, runtime=_FailingRuntime())

        result = await wakeup.emit_memory_ledger_applied("led-1")

        self.assertEqual(result, "schedule_failed")
        self.assertEqual(ledger_repo._ledgers[0].dream_status, "pending")
        self.assertEqual(ledger_repo._ledgers[0].metadata["dream_schedule_error"], "queue offline")
        self.assertEqual(len(store.jobs), 1)

    async def test_passes_admission_context_to_scheduler(self) -> None:
        ledger_repo = _FakeLedgerRepo([_ledger()])
        runtime = _Runtime()
        context = DreamAdmissionContext(metadata={"from_test": True})
        wakeup, store = self._wakeup(ledger_repo, runtime=runtime, context=context)

        result = await wakeup.try_schedule_for_session(
            tenant_key="tenant-1",
            session_key="main:tenant-1",
            source="main",
        )

        self.assertEqual(result, "scheduled")
        candidate = next(iter(store.candidates.values()))
        self.assertIsNone(candidate.session_key)
        self.assertEqual(candidate.namespace, "global_memory")

    async def test_tenant_global_batch_includes_multiple_sessions_and_sources(self) -> None:
        ledger_repo = _FakeLedgerRepo([
            _ledger(ledger_id="led-main", session_key="main:tenant-1", source="main"),
            _ledger(ledger_id="led-diary", session_key="skin_diary:tenant-1", source="skin_diary"),
            _ledger(ledger_id="led-report", session_key="deep_report:tenant-1", source="deep_report"),
        ])
        wakeup, store = self._wakeup(ledger_repo, runtime=_Runtime())

        result = await wakeup.try_schedule_for_tenant(tenant_key="tenant-1")

        self.assertEqual(result, "scheduled")
        candidate = next(iter(store.candidates.values()))
        signal_payload = candidate.payload["signal"]["payload"]
        self.assertEqual(signal_payload["memory_ledger_ids"], ["led-main", "led-diary", "led-report"])
        self.assertEqual(signal_payload["session_keys"], [
            "deep_report:tenant-1",
            "main:tenant-1",
            "skin_diary:tenant-1",
        ])
        self.assertEqual(signal_payload["sources"], ["deep_report", "main", "skin_diary"])


if __name__ == "__main__":
    unittest.main()
