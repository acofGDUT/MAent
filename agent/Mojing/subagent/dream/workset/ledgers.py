"""Extract durable references from memory ledgers and conversation messages."""

from __future__ import annotations

import json
from typing import Any


_TASK_KEYS = {"task_id", "runtime_task_id", "source_task_id", "parent_task_id"}


def collect_task_ids(*values: Any) -> list[str]:
    found: list[str] = []
    seen: set[str] = set()

    def visit(value: Any) -> None:
        if isinstance(value, str):
            text = value.strip()
            if text.startswith("{") or text.startswith("["):
                try:
                    visit(json.loads(text))
                except json.JSONDecodeError:
                    pass
            return
        if isinstance(value, list):
            for item in value:
                visit(item)
            return
        if not isinstance(value, dict):
            return
        for key, item in value.items():
            if key in _TASK_KEYS:
                text = str(item or "").strip()
                if text and text not in seen:
                    seen.add(text)
                    found.append(text)
            visit(item)

    for value in values:
        visit(value)
    return found


def ledger_evidence_values(ledgers: list[Any]) -> list[Any]:
    values: list[Any] = []
    for ledger in ledgers:
        values.extend([
            getattr(ledger, "source_chunk", None),
            getattr(ledger, "memory_actions", None),
            getattr(ledger, "business_snapshot", None),
            getattr(ledger, "metadata", None),
        ])
    return values
