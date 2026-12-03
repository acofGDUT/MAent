from __future__ import annotations

import asyncio
import unittest

from Mojing.api.session_ingress import (
    MainSessionIngressCoordinator,
    SystemActivationExecutionContext,
)
from simpleclaw.llm.chunks import TextChunk
from simpleclaw.runtime.items import RuntimeInputItem


class _LLM:
    async def stream_with_retry(self, messages, tools=None):
        yield TextChunk("主动")
        yield TextChunk("消息")


class _Loop:
    def __init__(self) -> None:
        self.messages: list = []
        self.history_offset = 0
        self.context_builder = None
        self.llm = _LLM()

    @property
    def absolute_message_count(self) -> int:
        return len(self.messages)

    def normalize_message_window(self) -> None:
        return None

    def _build_runtime_items_from(self, messages) -> list[RuntimeInputItem]:
        return []


class _Sessions:
    def __init__(self, loop: _Loop, *, save_error: Exception | None = None) -> None:
        self.loop = loop
        self.lock = asyncio.Lock()
        self.save_error = save_error
        self.save_calls = 0

    def get_lock(self, session_key: str):
        return self.lock

    async def get_or_create(self, session_key: str, tenant_key: str):
        return self.loop

    async def maybe_compress(self, session_key: str, tenant_key: str) -> None:
        return None

    async def commit_system_activation(self, **kwargs):
        self.save_calls += 1
        if self.save_error:
            raise self.save_error
        if self.loop.messages:
            raise AssertionError("hot session changed before durable message save")
        return {
            "message_id": "message-1",
            "seq": kwargs["seq"],
            "content": kwargs["content"],
            "created": True,
        }


class _CompletionEvents:
    async def mark_consumed_by_activation(self, **kwargs) -> None:
        raise AssertionError("activation event must be consumed by the atomic persistence operation")


class _ActivationDelivery:
    def __init__(self, loop: _Loop, lock: asyncio.Lock) -> None:
        self.loop = loop
        self.lock = lock
        self.calls: list[dict] = []

    def schedule_activation_reply(self, **kwargs) -> bool:
        if not self.loop.messages:
            raise AssertionError("HotGo called before persisted message entered hot session")
        if self.lock.locked():
            raise AssertionError("HotGo called while the session lock is held")
        self.calls.append(kwargs)
        return True


async def _noop_turn(ctx) -> None:
    return None


def _context() -> SystemActivationExecutionContext:
    return SystemActivationExecutionContext(
        ingress_id="ingress-1",
        session_key="main:session-1",
        tenant_key="tenant-1",
        activation_kind="skin_diary_completion",
        summary="肌肤日记完成",
        reminder_text="提醒用户查看",
        payload_json={
            "task_id": "task-1",
            "source_type": "runtime_task",
            "source_id": "task-1",
            "dedupe_key": "skin-diary:task-1",
        },
    )


class SystemActivationPersistenceTest(unittest.IsolatedAsyncioTestCase):
    async def test_message_save_precedes_hotgo_projection(self) -> None:
        loop = _Loop()
        sessions = _Sessions(loop)
        delivery = _ActivationDelivery(loop, sessions.lock)
        coordinator = MainSessionIngressCoordinator(
            _noop_turn,
            sessions=sessions,
            completion_event_repo=_CompletionEvents(),
            activation_delivery=delivery,
        )

        await coordinator._run_system_activation(_context())

        self.assertEqual(len(delivery.calls), 1)
        self.assertEqual(delivery.calls[0]["content"], "主动消息")
        self.assertEqual(len(loop.messages), 1)
        self.assertEqual(sessions.save_calls, 1)

    async def test_message_save_failure_does_not_update_hot_session_or_event(self) -> None:
        loop = _Loop()
        sessions = _Sessions(loop, save_error=RuntimeError("database unavailable"))
        events = _CompletionEvents()
        coordinator = MainSessionIngressCoordinator(
            _noop_turn,
            sessions=sessions,
            completion_event_repo=events,
        )

        with self.assertRaisesRegex(RuntimeError, "database unavailable"):
            await coordinator._run_system_activation(_context())

        self.assertEqual(loop.messages, [])
        self.assertEqual(sessions.save_calls, 1)


if __name__ == "__main__":
    unittest.main()
