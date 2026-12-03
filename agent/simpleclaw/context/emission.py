"""Attention emission persistence protocol.

The framework owns the lifetime semantics. Applications own the storage
backend: MySQL, Redis, logs, or the in-memory implementation here.
"""

from __future__ import annotations

import time
from dataclasses import dataclass, field, replace
from typing import Any, Protocol


def now_ms() -> int:
    return int(time.time() * 1000)


@dataclass(slots=True)
class AttentionEmissionRecord:
    """Persistent cursor for one attention packet stream."""

    key: str
    tenant_key: str = "__default__"
    session_key: str = ""
    cache_lane: str = "agent"
    source: str = "attention"
    placement: str = "before_last_user"
    role: str = "system"
    signature: str = ""
    seen_count: int = 0
    emitted_count: int = 0
    last_seen_at_ms: int = field(default_factory=now_ms)
    last_emitted_at_ms: int | None = None
    metadata: dict[str, Any] = field(default_factory=dict)


class AttentionEmissionStore(Protocol):
    """Storage contract for attention lifetime cursors."""

    async def get(self, key: str) -> AttentionEmissionRecord | None:
        ...

    async def save(self, record: AttentionEmissionRecord) -> AttentionEmissionRecord:
        ...


class InMemoryAttentionEmissionStore:
    """Process-local store for tests and single-process runtimes."""

    def __init__(self) -> None:
        self.records: dict[str, AttentionEmissionRecord] = {}

    async def get(self, key: str) -> AttentionEmissionRecord | None:
        return self.records.get(str(key or "").strip())

    async def save(self, record: AttentionEmissionRecord) -> AttentionEmissionRecord:
        stored = replace(record, metadata=dict(record.metadata or {}))
        self.records[stored.key] = stored
        return stored
