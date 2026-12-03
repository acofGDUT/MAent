"""Session ingress queue facade."""

from __future__ import annotations

from collections.abc import Awaitable, Callable

from simpleclaw.runtime.session_ingress_protocol import SessionIngressItem
from simpleclaw.runtime.session_ingress_state import SessionIngressStore

SessionIngressAdmissionHook = Callable[[SessionIngressItem], Awaitable[str | None]]


class SessionIngressQueue:
    """Thin queue facade over the configured ingress store.

    这层保持轻量：负责入队，以及为 scheduler 提供队列读写入口。
    真正的 idle/busy 判断和 turn dispatch 由 SessionTurnScheduler 负责。
    """

    def __init__(self, store: SessionIngressStore) -> None:
        self._store = store
        self._admission_hooks: list[SessionIngressAdmissionHook] = []

    @property
    def store(self) -> SessionIngressStore:
        return self._store

    def add_admission_hook(self, hook: SessionIngressAdmissionHook) -> None:
        """Register a pre-consumption admission hook for newly enqueued items.

        Hooks return a drop summary when an item should become terminal
        immediately after enqueue. This keeps best-effort system activations
        from remaining consumable when they arrive while the session is busy.
        """

        self._admission_hooks.append(hook)

    async def enqueue(self, item: SessionIngressItem) -> SessionIngressItem:
        stored = await self._store.enqueue(item)
        for hook in self._admission_hooks:
            drop_summary = await hook(stored)
            if drop_summary is None:
                continue
            dropped = await self._store.mark_dropped(stored.ingress_id, summary=drop_summary)
            return dropped or stored
        return stored

    async def get_next_queued(self, session_key: str) -> SessionIngressItem | None:
        return await self._store.get_next_queued(session_key)

    async def claim_next_queued(
        self,
        session_key: str,
        *,
        summary: str | None = None,
    ) -> SessionIngressItem | None:
        return await self._store.claim_next_queued(session_key, summary=summary)
