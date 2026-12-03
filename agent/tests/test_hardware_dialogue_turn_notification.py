from __future__ import annotations

import unittest
from types import SimpleNamespace

from Mojing.api.turn_runner import (
    _finalize_hardware_turn,
    _publish_hardware_dialogue_changed,
)


class FakeHardwarePublisher:
    def __init__(self, error: Exception | None = None) -> None:
        self.error = error
        self.calls: list[dict[str, str]] = []

    def publish_changed(self, **fields: str) -> None:
        self.calls.append(fields)
        if self.error is not None:
            raise self.error


class OrderedHardwarePublisher:
    def __init__(self, events: list[str]) -> None:
        self.events = events

    def publish_changed(self, **_fields: str) -> None:
        self.events.append("changed")


class OrderedSessions:
    def __init__(self, events: list[str], error: Exception | None = None) -> None:
        self.events = events
        self.error = error

    async def save_turn(self, *_args, **_kwargs) -> bool:
        self.events.append("save")
        if self.error is not None:
            raise self.error
        return True


class OrderedChunkBatcher:
    def __init__(self, events: list[str]) -> None:
        self.events = events

    def flush(self, *, final: bool, persisted: bool | None = None) -> None:
        if final:
            self.events.append(f"final:{persisted}")


class CapturingChunkBatcher:
    def __init__(self) -> None:
        self.calls: list[dict[str, bool | None]] = []

    def flush(self, *, final: bool, persisted: bool | None = None) -> None:
        self.calls.append({"final": final, "persisted": persisted})


class HardwareDialogueTurnNotificationTests(unittest.IsolatedAsyncioTestCase):
    async def test_persists_before_final_chunk_and_changed_event(self) -> None:
        events: list[str] = []
        container = SimpleNamespace(
            sessions=OrderedSessions(events),
            hardware_dialogue_mq_publisher=OrderedHardwarePublisher(events),
        )

        saved = await _finalize_hardware_turn(
            container,
            chunk_batcher=OrderedChunkBatcher(events),
            session_key="main:device-1",
            tenant_key="user-1",
            messages_before=2,
            capabilities=SimpleNamespace(device_enabled=True, prompt_surface="device"),
            device_id="device-1",
            ingress_id="ingress-1",
        )

        self.assertTrue(saved)
        self.assertEqual(events, ["save", "final:True", "changed"])

    async def test_save_failure_still_finishes_stream_without_changed_event(self) -> None:
        events: list[str] = []
        container = SimpleNamespace(
            sessions=OrderedSessions(events, RuntimeError("db unavailable")),
            hardware_dialogue_mq_publisher=OrderedHardwarePublisher(events),
        )

        saved = await _finalize_hardware_turn(
            container,
            chunk_batcher=OrderedChunkBatcher(events),
            session_key="main:device-1",
            tenant_key="user-1",
            messages_before=2,
            capabilities=SimpleNamespace(device_enabled=True, prompt_surface="device"),
        )

        self.assertFalse(saved)
        self.assertEqual(events, ["save", "final:False"])

    async def test_failed_persistence_verification_does_not_publish_changed(self) -> None:
        events: list[str] = []

        class NotPersistedSessions:
            async def save_turn(self, *_args, **_kwargs) -> bool:
                events.append("save")
                return False

        container = SimpleNamespace(
            sessions=NotPersistedSessions(),
            hardware_dialogue_mq_publisher=OrderedHardwarePublisher(events),
        )

        saved = await _finalize_hardware_turn(
            container,
            chunk_batcher=OrderedChunkBatcher(events),
            session_key="main:device-1",
            tenant_key="user-2",
            messages_before=2,
            capabilities=SimpleNamespace(device_enabled=True, prompt_surface="device"),
        )

        self.assertFalse(saved)
        self.assertEqual(events, ["save", "final:False"])

    async def test_final_chunk_exposes_persistence_result(self) -> None:
        batcher = CapturingChunkBatcher()

        class NotPersistedSessions:
            async def save_turn(self, *_args, **_kwargs) -> bool:
                return False

        container = SimpleNamespace(
            sessions=NotPersistedSessions(),
            hardware_dialogue_mq_publisher=FakeHardwarePublisher(),
        )

        await _finalize_hardware_turn(
            container,
            chunk_batcher=batcher,
            session_key="main:device-1",
            tenant_key="user-2",
            messages_before=0,
            capabilities=SimpleNamespace(device_enabled=True, prompt_surface="device"),
        )

        self.assertEqual(batcher.calls, [{"final": True, "persisted": False}])

    async def test_publishes_committed_device_turn(self) -> None:
        publisher = FakeHardwarePublisher()
        container = SimpleNamespace(hardware_dialogue_mq_publisher=publisher)

        await _publish_hardware_dialogue_changed(
            container,
            user_id="user-1",
            session_id="main:device-1",
            device_id="device-1",
            device_code="MJ-1",
            message_id="message-1",
            ingress_id="ingress-1",
        )

        self.assertEqual(len(publisher.calls), 1)
        self.assertEqual(publisher.calls[0]["trace_id"], "ingress-1")
        self.assertEqual(publisher.calls[0]["session_id"], "main:device-1")

    async def test_notification_failure_does_not_fail_committed_turn(self) -> None:
        publisher = FakeHardwarePublisher(RuntimeError("kafka unavailable"))
        container = SimpleNamespace(hardware_dialogue_mq_publisher=publisher)

        await _publish_hardware_dialogue_changed(
            container,
            user_id="user-1",
            session_id="main:device-1",
            ingress_id="ingress-1",
        )

        self.assertEqual(len(publisher.calls), 1)


if __name__ == "__main__":
    unittest.main()
