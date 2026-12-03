"""Session turn result protocol.

This is the minimal runtime receipt for one consumed SessionIngressItem. It is
not a business result object; applications can attach richer facts through
their own stores, tool invocations, runtime tasks, or metadata.
"""

from __future__ import annotations

import asyncio
from dataclasses import dataclass, field, replace
from typing import Literal, Protocol

from simpleclaw.core.messages import AssistantMessage, Message

SessionTurnResultStatus = Literal[
    "delivered",
    "dropped",
    "superseded",
    "expired",
    "failed",
]


@dataclass(slots=True)
class SessionTurnResult:
    """Minimal causality receipt for one session turn."""

    ingress_id: str
    status: SessionTurnResultStatus
    message_delta: list[Message] = field(default_factory=list)
    error: str | None = None

    @property
    def reply_text(self) -> str:
        return "".join(
            str(message.content)
            for message in self.message_delta
            if isinstance(message, AssistantMessage)
        )


class SessionTurnResultStore(Protocol):
    """Storage contract for session turn runtime receipts."""

    async def save(self, result: SessionTurnResult) -> SessionTurnResult:
        ...

    async def get(self, ingress_id: str) -> SessionTurnResult | None:
        ...


class InMemorySessionTurnResultStore:
    """Process-local result store for SDK tests and standalone demos."""

    def __init__(self) -> None:
        self._results: dict[str, SessionTurnResult] = {}
        self._lock = asyncio.Lock()

    async def save(self, result: SessionTurnResult) -> SessionTurnResult:
        stored = replace(result, message_delta=list(result.message_delta))
        async with self._lock:
            self._results[stored.ingress_id] = stored
        return stored

    async def get(self, ingress_id: str) -> SessionTurnResult | None:
        async with self._lock:
            result = self._results.get(str(ingress_id or "").strip())
            if result is None:
                return None
            return replace(result, message_delta=list(result.message_delta))
