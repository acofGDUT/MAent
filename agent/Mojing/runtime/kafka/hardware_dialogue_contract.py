"""Kafka contract for notifying HotGo about persisted hardware dialogue changes."""

from __future__ import annotations

from datetime import datetime, timezone
from typing import Any
from uuid import NAMESPACE_URL, uuid5


HARDWARE_DIALOGUE_TOPIC = "hardware_dialogue"
HARDWARE_DIALOGUE_CHANGED = "hardware_dialogue.changed"
HARDWARE_DIALOGUE_CHUNK = "hardware_dialogue.chunk"


def build_hardware_dialogue_changed_envelope(
    *,
    user_id: str,
    session_id: str,
    device_id: str = "",
    device_code: str = "",
    message_id: str = "",
    ingress_id: str = "",
    trace_id: str = "",
    owner_user_id: str = "",
    binding_id: str = "",
) -> dict[str, Any]:
    user_id = _required_text(user_id, "user_id")
    session_id = _required_text(session_id, "session_id")
    source_id = str(ingress_id or message_id or "").strip()
    idempotency_key = f"{HARDWARE_DIALOGUE_CHANGED}:{user_id}:{session_id}:{source_id or 'turn'}"
    event_id = str(uuid5(NAMESPACE_URL, idempotency_key))
    occurred_at = datetime.now(timezone.utc).isoformat().replace("+00:00", "Z")
    trace_id = str(trace_id or source_id or event_id).strip()
    owner_user_id = str(owner_user_id or user_id).strip()
    binding_id = str(binding_id or "").strip()
    envelope = {
        "schema_version": "1.0",
        "msg_id": event_id,
        # The common Kafka adapter requires task_id in message headers. For
        # this resource event the session is the stable partitioning key.
        "task_id": session_id,
        "idempotency_key": idempotency_key,
        "trace_id": trace_id,
        "timestamp": occurred_at,
        "producer": "mojing-agent",
        "event_type": HARDWARE_DIALOGUE_CHANGED,
        "user_id": user_id,
        "session_id": session_id,
        "message_id": str(message_id or "").strip(),
        "owner_user_id": owner_user_id,
        "binding_id": binding_id,
        "payload": {
            "user_id": user_id,
            "session_id": session_id,
            "device_id": str(device_id or "").strip(),
            "device_code": str(device_code or "").strip(),
            "message_id": str(message_id or "").strip(),
            "ingress_id": str(ingress_id or "").strip(),
            "updated_at": occurred_at,
            "owner_user_id": owner_user_id,
            "binding_id": binding_id,
        },
    }
    return envelope


class HardwareDialogueChangedPublisher:
    def __init__(self, publisher: Any, *, topic: str = HARDWARE_DIALOGUE_TOPIC) -> None:
        self.publisher = publisher
        self.topic = topic

    def publish_changed(self, **fields: Any) -> dict[str, Any]:
        envelope = build_hardware_dialogue_changed_envelope(**fields)
        return self.publisher.publish(envelope, topic=self.topic, key=envelope["session_id"])

    def publish_chunk(self, **fields: Any) -> dict[str, Any]:
        envelope = build_hardware_dialogue_chunk_envelope(**fields)
        return self.publisher.publish(envelope, topic=self.topic, key=envelope["session_id"])


def build_hardware_dialogue_chunk_envelope(
    *,
    user_id: str,
    session_id: str,
    text: str,
    final: bool = False,
    persisted: bool | None = None,
    user_text: str = "",
    device_id: str = "",
    message_id: str = "",
    ingress_id: str = "",
    seq: int = 0,
    trace_id: str = "",
    owner_user_id: str = "",
    binding_id: str = "",
) -> dict[str, Any]:
    """Build an incremental hardware dialogue text chunk for realtime streaming."""
    user_id = _required_text(user_id, "user_id")
    session_id = _required_text(session_id, "session_id")
    source_id = str(ingress_id or message_id or "").strip()
    idempotency_key = (
        f"{HARDWARE_DIALOGUE_CHUNK}:{user_id}:{session_id}:{source_id or 'turn'}:{int(seq)}:{bool(final)}"
    )
    event_id = str(uuid5(NAMESPACE_URL, idempotency_key))
    occurred_at = datetime.now(timezone.utc).isoformat().replace("+00:00", "Z")
    trace_id = str(trace_id or source_id or event_id).strip()
    owner_user_id = str(owner_user_id or user_id).strip()
    binding_id = str(binding_id or "").strip()
    envelope = {
        "schema_version": "1.0",
        "msg_id": event_id,
        "task_id": session_id,
        "idempotency_key": idempotency_key,
        "trace_id": trace_id,
        "timestamp": occurred_at,
        "producer": "mojing-agent",
        "event_type": HARDWARE_DIALOGUE_CHUNK,
        "user_id": user_id,
        "session_id": session_id,
        "message_id": str(message_id or "").strip(),
        "owner_user_id": owner_user_id,
        "binding_id": binding_id,
        "payload": {
            "user_id": user_id,
            "session_id": session_id,
            "device_id": str(device_id or "").strip(),
            "message_id": str(message_id or "").strip(),
            "ingress_id": str(ingress_id or "").strip(),
            "text": str(text or ""),
            "user_text": str(user_text or ""),
            "final": bool(final),
            "seq": int(seq or 0),
            "updated_at": occurred_at,
            "owner_user_id": owner_user_id,
            "binding_id": binding_id,
        },
    }
    if persisted is not None:
        envelope["payload"]["persisted"] = bool(persisted)
    return envelope


def _required_text(value: Any, field: str) -> str:
    text = str(value or "").strip()
    if not text:
        raise ValueError(f"{field} is required")
    return text


__all__ = [
    "HARDWARE_DIALOGUE_CHANGED",
    "HARDWARE_DIALOGUE_CHUNK",
    "HARDWARE_DIALOGUE_TOPIC",
    "HardwareDialogueChangedPublisher",
    "build_hardware_dialogue_changed_envelope",
    "build_hardware_dialogue_chunk_envelope",
]
