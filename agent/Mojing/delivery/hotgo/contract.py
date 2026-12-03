"""Request and response contract for HotGo agent messages."""

from __future__ import annotations

from typing import Any

from Mojing.delivery.models import ProjectionRequest, ProjectionResult
from Mojing.delivery.cards import normalize_card
from Mojing.delivery.business_events import business_event


def build_hotgo_message_payload(request: ProjectionRequest) -> dict[str, Any]:
    payload: dict[str, Any] = {
        "user_id": _required(request.user_id, "user_id"),
        "session_id": _required(request.session_id, "session_id"),
        "content": _required(request.content, "content"),
        "idempotency_key": _required(request.idempotency_key, "idempotency_key"),
        "source_type": _required(request.source_type, "source_type"),
    }
    if request.source_id:
        payload["source_id"] = request.source_id
    if request.trace_id:
        payload["trace_id"] = request.trace_id
    if request.card is not None:
        payload["event"] = business_event(normalize_card(request.card, required=True))
    return payload


def parse_hotgo_message_response(payload: Any) -> ProjectionResult:
    if not isinstance(payload, dict):
        raise ValueError("HotGo response must be a JSON object")
    if str(payload.get("code") or "").strip() != "OK":
        raise ValueError(f"HotGo response code is not OK: {payload.get('code')!r}")
    data = payload.get("data")
    if not isinstance(data, dict):
        raise ValueError("HotGo response data must be a JSON object")
    return ProjectionResult(
        session_id=_required(data.get("session_id"), "data.session_id"),
        message_id=_required(data.get("message_id"), "data.message_id"),
        message_seq=int(data.get("message_seq") or 0),
        created=bool(data.get("created")),
        raw_response=dict(payload),
    )


def _required(value: Any, field: str) -> str:
    text = str(value or "").strip()
    if not text:
        raise ValueError(f"{field} is required")
    return text
