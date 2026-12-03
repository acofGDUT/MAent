"""Parse model-authored memory change sets into typed business objects."""

from __future__ import annotations

from typing import Any

from Mojing.subagent.dream.protocol import MemoryChangeAction, MemoryChangeSet


_OPERATIONS = {"create", "update", "merge", "delete", "noop"}


def parse_memory_changeset(value: Any) -> MemoryChangeSet:
    raw_actions = value.get("actions") if isinstance(value, dict) else None
    actions: list[MemoryChangeAction] = []
    for index, raw in enumerate(raw_actions or []):
        if not isinstance(raw, dict):
            continue
        operation = str(raw.get("operation") or "noop").strip().lower()
        if operation not in _OPERATIONS:
            continue
        actions.append(MemoryChangeAction(
            action_id=str(raw.get("action_id") or f"action-{index + 1}"),
            operation=operation,  # type: ignore[arg-type]
            target_topic=str(raw.get("target_topic") or "").strip(),
            source=str(raw.get("source") or "main").strip() or "main",
            memory_type=str(raw.get("memory_type") or "chitchat").strip() or "chitchat",
            description=str(raw.get("description") or "").strip(),
            content=str(raw.get("content") or "").strip(),
            merge_from_topics=[str(item).strip() for item in raw.get("merge_from_topics") or [] if str(item).strip()],
            evidence_refs=dict(raw.get("evidence_refs") or {}),
            reason=str(raw.get("reason") or "").strip(),
            confidence=str(raw.get("confidence") or "medium").strip() or "medium",
        ))
    return MemoryChangeSet(actions=actions)
