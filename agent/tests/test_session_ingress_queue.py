from __future__ import annotations

import sys
import types
import unittest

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

from simpleclaw.runtime.session_ingress_protocol import (
    SessionIngressDispatchResult,
    SessionIngressItem,
)
from simpleclaw.runtime.session_ingress_queue import SessionIngressQueue
from simpleclaw.runtime.session_ingress_scheduler import SessionTurnScheduler
from simpleclaw.runtime.session_ingress_state import InMemorySessionIngressStore
from simpleclaw.runtime.session_turn_result import InMemorySessionTurnResultStore, SessionTurnResult


class SessionIngressQueueAdmissionTest(unittest.IsolatedAsyncioTestCase):
    async def test_best_effort_system_activation_drops_on_enqueue_when_session_busy(self) -> None:
        store = InMemorySessionIngressStore()
        queue = SessionIngressQueue(store)
        delivered: list[str] = []

        async def execute_turn(item: SessionIngressItem) -> SessionIngressDispatchResult:
            delivered.append(item.ingress_id)
            return SessionIngressDispatchResult.delivered()

        scheduler = SessionTurnScheduler(queue, execute_turn)
        await scheduler._set_busy("main:tenant-1", True)

        item = SessionIngressItem.system_activation(
            session_key="main:tenant-1",
            tenant_key="tenant-1",
            source="runtime_task:completed",
            payload_json={"reminder_text": "后台任务好了"},
        )

        stored = await queue.enqueue(item)
        persisted = await store.get(stored.ingress_id)

        self.assertEqual(stored.status, "dropped")
        self.assertIsNotNone(persisted)
        self.assertEqual(persisted.status, "dropped")  # type: ignore[union-attr]
        self.assertIn("session was busy", persisted.summary or "")  # type: ignore[union-attr]

        await scheduler._set_busy("main:tenant-1", False)
        drained = await scheduler.drain("main:tenant-1")

        self.assertEqual(drained, 0)
        self.assertEqual(delivered, [])

    async def test_must_run_user_message_does_not_drop_on_enqueue_when_session_busy(self) -> None:
        store = InMemorySessionIngressStore()
        queue = SessionIngressQueue(store)

        async def execute_turn(item: SessionIngressItem) -> SessionIngressDispatchResult:
            del item
            return SessionIngressDispatchResult.delivered()

        scheduler = SessionTurnScheduler(queue, execute_turn)
        await scheduler._set_busy("main:tenant-1", True)

        item = SessionIngressItem.user_message(
            session_key="main:tenant-1",
            tenant_key="tenant-1",
            content="你好",
        )

        stored = await queue.enqueue(item)

        self.assertEqual(stored.status, "queued")

    async def test_claim_next_queued_marks_dispatching_atomically(self) -> None:
        store = InMemorySessionIngressStore()
        queue = SessionIngressQueue(store)
        item = SessionIngressItem.user_message(
            session_key="main:tenant-1",
            tenant_key="tenant-1",
            content="你好",
        )
        queued = await queue.enqueue(item)

        claimed = await queue.claim_next_queued(
            "main:tenant-1",
            summary="dispatching session turn",
        )
        second = await queue.claim_next_queued("main:tenant-1")
        persisted = await store.get(queued.ingress_id)

        self.assertIsNotNone(claimed)
        self.assertEqual(claimed.ingress_id, queued.ingress_id)  # type: ignore[union-attr]
        self.assertEqual(claimed.status, "dispatching")  # type: ignore[union-attr]
        self.assertIsNone(second)
        self.assertEqual(persisted.status, "dispatching")  # type: ignore[union-attr]

    async def test_turn_result_status_projects_to_ingress_terminal_status(self) -> None:
        for result_status in ("delivered", "dropped", "superseded", "expired", "failed"):
            store = InMemorySessionIngressStore()
            result_store = InMemorySessionTurnResultStore()
            queue = SessionIngressQueue(store)

            async def execute_turn(item: SessionIngressItem) -> SessionTurnResult:
                return SessionTurnResult(
                    ingress_id=item.ingress_id,
                    status=result_status,  # type: ignore[arg-type]
                    error="boom" if result_status == "failed" else None,
                )

            scheduler = SessionTurnScheduler(queue, execute_turn, result_store=result_store)
            item = SessionIngressItem.user_message(
                session_key="main:tenant-1",
                tenant_key="tenant-1",
                content="你好",
            )

            queued = await queue.enqueue(item)
            drained = await scheduler.drain("main:tenant-1")
            persisted = await store.get(queued.ingress_id)
            result = await result_store.get(queued.ingress_id)

            self.assertEqual(persisted.status, result_status)  # type: ignore[union-attr]
            self.assertEqual(result.status, result_status)  # type: ignore[union-attr]
            self.assertEqual(drained, 1 if result_status == "delivered" else 0)


if __name__ == "__main__":
    unittest.main()
