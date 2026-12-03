"""Session history store protocol used by the Runtime SDK."""

from __future__ import annotations

import asyncio
from dataclasses import dataclass
from typing import Protocol

from simpleclaw.core.messages import Message


@dataclass(slots=True)
class SessionHistorySnapshot:
    """A loaded session message window.

    history_offset is the absolute sequence represented by messages[0]. The
    default in-memory store keeps a full window, so the offset is usually 0.
    """

    messages: list[Message]
    history_offset: int = 0
    consolidated_from: int = 0


class SessionHistoryStore(Protocol):
    """Storage contract for SDK-managed session message history."""

    async def load_messages(
        self,
        *,
        tenant_key: str,
        session_key: str,
    ) -> SessionHistorySnapshot:
        ...

    async def append_messages(
        self,
        *,
        tenant_key: str,
        session_key: str,
        messages: list[Message],
        start_seq: int | None = None,
        history_offset: int | None = None,
    ) -> None:
        ...


class InMemorySessionHistoryStore:
    """Process-local history store for SDK tests and standalone demos."""

    def __init__(self) -> None:
        self._messages: dict[tuple[str, str], list[Message]] = {}
        self._offsets: dict[tuple[str, str], int] = {}
        self._lock = asyncio.Lock()

    async def load_messages(
        self,
        *,
        tenant_key: str,
        session_key: str,
    ) -> SessionHistorySnapshot:
        key = _key(tenant_key, session_key)
        async with self._lock:
            return SessionHistorySnapshot(
                messages=list(self._messages.get(key) or []),
                history_offset=int(self._offsets.get(key) or 0),
            )

    async def append_messages(
        self,
        *,
        tenant_key: str,
        session_key: str,
        messages: list[Message],
        start_seq: int | None = None,
        history_offset: int | None = None,
    ) -> None:
        if not messages:
            return
        key = _key(tenant_key, session_key)
        async with self._lock:
            existing = list(self._messages.get(key) or [])
            offset = int(self._offsets.get(key) or 0)
            if history_offset is not None and int(history_offset) > offset:
                drop = min(int(history_offset) - offset, len(existing))
                existing = existing[drop:]
                offset = int(history_offset)
            if start_seq is None:
                existing.extend(messages)
            else:
                local_start = max(0, int(start_seq) - offset)
                existing = existing[:local_start] + list(messages)
            self._messages[key] = existing
            self._offsets[key] = offset


def _key(tenant_key: str, session_key: str) -> tuple[str, str]:
    return (str(tenant_key or ""), str(session_key or ""))

