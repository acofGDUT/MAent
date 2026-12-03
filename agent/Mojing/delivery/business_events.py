"""Compatibility adapter from existing tool semantics to HotGo business events.

Presentation fields deliberately do not cross the new transport boundary.
The deterministic ID permits SSE and background delivery to replay one event.
"""
from __future__ import annotations

import hashlib
import json
from typing import Any


def business_event(card: dict[str, Any]) -> dict[str, Any]:
    kind = card["card_kind"]
    task = dict(card.get("task") or {})
    status = task.get("status", "active")
    event_type = {"info": "info.created", "decision": "decision.requested",
                  "task": "task.status_changed", "result": "task.status_changed"}[kind]
    if kind == "task" and status == "active" and not task.get("progress_percent") and not task.get("stage"):
        event_type = "task.created"
    payload: dict[str, Any] = {
        "title": card["title"], "summary": card.get("body", ""),
    }
    if kind in {"task", "result"}:
        payload.update({k: v for k, v in task.items() if k != "task_id"})
        payload["status"] = "queued" if event_type == "task.created" else status
        if card.get("result"):
            payload["result"] = {k: v for k, v in card["result"].items() if k != "detail_url"}
    if kind == "decision":
        payload["options"] = card.get("options", [])
    event = {
        "schema_version": "1", "event_type": event_type,
        "source_kind": card["source_kind"], "entity_id": card["card_id"],
        "task_id": task.get("task_id", ""), "payload": payload,
    }
    digest = hashlib.sha256(json.dumps(event, sort_keys=True, ensure_ascii=False).encode()).hexdigest()
    event["event_id"] = "business:" + digest
    return event
