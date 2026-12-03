import unittest
import sys
import types

sys.modules.setdefault("yaml", types.SimpleNamespace(
    safe_load=lambda *_args, **_kwargs: {},
    safe_dump=lambda *_args, **_kwargs: "",
))
sys.modules.setdefault("loguru", types.SimpleNamespace(logger=types.SimpleNamespace(
    info=lambda *_, **__: None,
    debug=lambda *_, **__: None,
    warning=lambda *_, **__: None,
    error=lambda *_, **__: None,
)))

from simpleclaw.context.providers import ContextBuildContext
from simpleclaw.runtime.completion import (
    InMemoryRuntimeCompletionEventStore,
    RuntimeCompletionActivationTerminalHandler,
    RuntimeCompletionAttentionProvider,
    RuntimeCompletionEvent,
    RuntimeCompletionRouter,
)
from simpleclaw.runtime.session_ingress_protocol import SessionIngressItem


class FakeSessionState:
    def __init__(self, *, busy: bool = False) -> None:
        self.busy = busy

    async def is_busy(self, session_key: str) -> bool:
        del session_key
        return self.busy


class FakeActivationSink:
    def __init__(self) -> None:
        self.requests = []

    async def enqueue(self, request):
        self.requests.append(request)
        return f"ingress_{len(self.requests)}"


def _event(**overrides) -> RuntimeCompletionEvent:
    data = {
        "tenant_key": "tenant_a",
        "session_key": "main:tenant_a",
        "task_id": "task_1",
        "task_type": "deep_report",
        "status": "succeeded",
        "summary": "deep report completed",
        "reminder_text": "tell user the report is ready",
        "dedupe_key": "deep_report:tenant_a:task_1",
    }
    data.update(overrides)
    return RuntimeCompletionEvent(**data)


class RuntimeCompletionTests(unittest.IsolatedAsyncioTestCase):
    async def test_idle_completion_routes_to_system_activation(self):
        store = InMemoryRuntimeCompletionEventStore()
        sink = FakeActivationSink()
        router = RuntimeCompletionRouter(
            store=store,
            session_state=FakeSessionState(busy=False),
            activation_sink=sink,
        )

        result = await router.publish(_event())

        self.assertEqual(result.decision.action, "system_activation")
        self.assertEqual(result.activation_ingress_id, "ingress_1")
        self.assertEqual(len(sink.requests), 1)
        stored = await store.get(result.event.event_id)
        self.assertIsNotNone(stored)
        self.assertEqual(stored.consume_status, "routed")
        self.assertEqual(stored.consumed_by, "system_activation")

    async def test_busy_completion_stays_pending_for_provider(self):
        store = InMemoryRuntimeCompletionEventStore()
        sink = FakeActivationSink()
        router = RuntimeCompletionRouter(
            store=store,
            session_state=FakeSessionState(busy=True),
            activation_sink=sink,
        )

        result = await router.publish(_event())

        self.assertEqual(result.decision.action, "provider_pending")
        self.assertEqual(sink.requests, [])
        stored = await store.get(result.event.event_id)
        self.assertIsNotNone(stored)
        self.assertEqual(stored.consume_status, "pending")

    async def test_attention_provider_consumes_pending_completion(self):
        store = InMemoryRuntimeCompletionEventStore()
        router = RuntimeCompletionRouter(
            store=store,
            session_state=FakeSessionState(busy=True),
            activation_sink=FakeActivationSink(),
        )
        published = await router.publish(_event())
        provider = RuntimeCompletionAttentionProvider(store=store)

        packets = await provider.collect_attention(ContextBuildContext(
            history=[],
            tenant_key="tenant_a",
            cache_session_key="main:tenant_a",
        ))

        self.assertEqual(len(packets), 1)
        self.assertIn("deep report completed", str(packets[0].content))
        stored = await store.get(published.event.event_id)
        self.assertIsNotNone(stored)
        self.assertEqual(stored.consume_status, "consumed")
        self.assertEqual(stored.consumed_by, "provider")

    async def test_silent_completion_is_not_emitted_by_provider(self):
        store = InMemoryRuntimeCompletionEventStore()
        router = RuntimeCompletionRouter(
            store=store,
            session_state=FakeSessionState(busy=False),
            activation_sink=FakeActivationSink(),
        )
        result = await router.publish(_event(delivery_policy="record_only"))
        provider = RuntimeCompletionAttentionProvider(store=store)

        packets = await provider.collect_attention(ContextBuildContext(
            history=[],
            tenant_key="tenant_a",
            cache_session_key="main:tenant_a",
        ))

        self.assertEqual(result.decision.action, "store_only")
        self.assertEqual(packets, [])
        stored = await store.get(result.event.event_id)
        self.assertIsNotNone(stored)
        self.assertEqual(stored.consume_status, "consumed")
        self.assertEqual(stored.consumed_by, "store")

    async def test_dedupe_key_prevents_duplicate_pending_events(self):
        store = InMemoryRuntimeCompletionEventStore()
        first = await store.upsert(_event(task_id="task_1"))
        second = await store.upsert(_event(task_id="task_2"))

        self.assertEqual(first.event_id, second.event_id)
        pending = await store.find_oldest_pending(
            tenant_key="tenant_a",
            session_key="main:tenant_a",
        )
        self.assertIsNotNone(pending)
        self.assertEqual(pending.event_id, first.event_id)

    async def test_notify_when_idle_keeps_pending_when_busy(self):
        store = InMemoryRuntimeCompletionEventStore()
        sink = FakeActivationSink()
        router = RuntimeCompletionRouter(
            store=store,
            session_state=FakeSessionState(busy=True),
            activation_sink=sink,
        )

        result = await router.publish(_event(delivery_policy="notify_when_idle"))

        self.assertEqual(result.decision.action, "keep_pending")
        self.assertEqual(sink.requests, [])
        stored = await store.get(result.event.event_id)
        self.assertIsNotNone(stored)
        self.assertEqual(stored.consume_status, "pending")

    async def test_notify_when_idle_pending_is_not_consumed_by_attention_provider(self):
        store = InMemoryRuntimeCompletionEventStore()
        router = RuntimeCompletionRouter(
            store=store,
            session_state=FakeSessionState(busy=True),
            activation_sink=FakeActivationSink(),
        )
        published = await router.publish(_event(delivery_policy="notify_when_idle"))
        provider = RuntimeCompletionAttentionProvider(store=store)

        packets = await provider.collect_attention(ContextBuildContext(
            history=[],
            tenant_key="tenant_a",
            cache_session_key="main:tenant_a",
        ))

        self.assertEqual(packets, [])
        stored = await store.get(published.event.event_id)
        self.assertIsNotNone(stored)
        self.assertEqual(stored.consume_status, "pending")
        self.assertIsNone(stored.consumed_by)

    async def test_activation_terminal_delivered_marks_completion_consumed(self):
        store = InMemoryRuntimeCompletionEventStore()
        router = RuntimeCompletionRouter(
            store=store,
            session_state=FakeSessionState(busy=False),
            activation_sink=FakeActivationSink(),
        )
        routed = await router.publish(_event())
        handler = RuntimeCompletionActivationTerminalHandler(store)
        item = SessionIngressItem.system_activation(
            session_key="main:tenant_a",
            tenant_key="tenant_a",
            payload_json={},
            source="runtime_task",
            dedupe_key="deep_report:tenant_a:task_1",
        )
        item.ingress_id = routed.activation_ingress_id

        await handler(item, "delivered")

        stored = await store.get(routed.event.event_id)
        self.assertIsNotNone(stored)
        self.assertEqual(stored.consume_status, "consumed")
        self.assertEqual(stored.consumed_by, "system_activation")

    async def test_activation_terminal_dropped_returns_completion_to_pending(self):
        store = InMemoryRuntimeCompletionEventStore()
        router = RuntimeCompletionRouter(
            store=store,
            session_state=FakeSessionState(busy=False),
            activation_sink=FakeActivationSink(),
        )
        routed = await router.publish(_event())
        handler = RuntimeCompletionActivationTerminalHandler(store)
        item = SessionIngressItem.system_activation(
            session_key="main:tenant_a",
            tenant_key="tenant_a",
            payload_json={},
            source="runtime_task",
            dedupe_key="deep_report:tenant_a:task_1",
        )
        item.ingress_id = routed.activation_ingress_id

        await handler(item, "dropped")

        stored = await store.get(routed.event.event_id)
        self.assertIsNotNone(stored)
        self.assertEqual(stored.consume_status, "pending")
        self.assertIsNone(stored.consumed_by)
        provider = RuntimeCompletionAttentionProvider(store=store)
        packets = await provider.collect_attention(ContextBuildContext(
            history=[],
            tenant_key="tenant_a",
            cache_session_key="main:tenant_a",
        ))
        self.assertEqual(len(packets), 1)


if __name__ == "__main__":
    unittest.main()
