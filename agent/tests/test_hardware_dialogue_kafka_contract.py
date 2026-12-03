from __future__ import annotations

import pytest

from Mojing.runtime.kafka.hardware_dialogue_contract import (
    HARDWARE_DIALOGUE_CHANGED,
    HARDWARE_DIALOGUE_CHUNK,
    HardwareDialogueChangedPublisher,
    build_hardware_dialogue_chunk_envelope,
    build_hardware_dialogue_changed_envelope,
)


class FakePublisher:
    def __init__(self) -> None:
        self.calls: list[tuple[dict, str, str]] = []

    def publish(self, envelope: dict, *, topic: str, key: str) -> dict:
        self.calls.append((envelope, topic, key))
        return {"topic": topic, "key": key}


def test_hardware_dialogue_event_uses_session_as_partition_key() -> None:
    kafka = FakePublisher()
    publisher = HardwareDialogueChangedPublisher(kafka, topic="hardware_dialogue-test")

    result = publisher.publish_changed(
        user_id="user-1",
        session_id="main:device-1",
        device_id="device-1",
        message_id="message-1",
        ingress_id="ingress-1",
        trace_id="trace-1",
    )

    envelope, topic, key = kafka.calls[0]
    assert result == {"topic": "hardware_dialogue-test", "key": "main:device-1"}
    assert topic == "hardware_dialogue-test"
    assert key == "main:device-1"
    assert envelope["event_type"] == HARDWARE_DIALOGUE_CHANGED
    assert envelope["user_id"] == "user-1"
    assert envelope["session_id"] == "main:device-1"
    assert envelope["payload"]["device_id"] == "device-1"


def test_hardware_dialogue_event_carries_immutable_ownership() -> None:
    envelope = build_hardware_dialogue_changed_envelope(
        user_id="user-1",
        owner_user_id="user-1",
        binding_id="binding-1",
        session_id="main:device-1",
    )
    assert envelope["owner_user_id"] == "user-1"
    assert envelope["binding_id"] == "binding-1"
    assert envelope["payload"]["owner_user_id"] == "user-1"
    assert envelope["payload"]["binding_id"] == "binding-1"


def test_hardware_dialogue_event_id_is_stable_for_same_ingress() -> None:
    fields = {
        "user_id": "user-1",
        "session_id": "main:device-1",
        "ingress_id": "ingress-1",
    }
    first = build_hardware_dialogue_changed_envelope(**fields)
    second = build_hardware_dialogue_changed_envelope(**fields)

    assert first["msg_id"] == second["msg_id"]
    assert first["idempotency_key"] == second["idempotency_key"]


def test_hardware_dialogue_event_requires_user_and_session() -> None:
    with pytest.raises(ValueError, match="user_id is required"):
        build_hardware_dialogue_changed_envelope(user_id="", session_id="main:device-1")


def test_final_chunk_exposes_persistence_result() -> None:
    envelope = build_hardware_dialogue_chunk_envelope(
        user_id="user-2",
        session_id="main:device-1",
        device_id="device-1",
        ingress_id="ingress-1",
        text="done",
        final=True,
        persisted=False,
        seq=3,
    )

    assert envelope["event_type"] == HARDWARE_DIALOGUE_CHUNK
    assert envelope["payload"]["final"] is True
    assert envelope["payload"]["persisted"] is False
    assert envelope["payload"]["ingress_id"] == "ingress-1"
