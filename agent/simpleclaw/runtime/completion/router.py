"""Router for runtime completion events."""

from __future__ import annotations

from dataclasses import dataclass
from typing import Protocol

from simpleclaw.runtime.completion.event import RuntimeCompletionEvent
from simpleclaw.runtime.completion.policy import (
    DefaultRuntimeCompletionRoutePolicy,
    RuntimeCompletionRouteDecision,
    RuntimeCompletionRoutePolicy,
)
from simpleclaw.runtime.completion.store import RuntimeCompletionEventStore
from simpleclaw.runtime.session_ingress_protocol import SessionIngressItem
from simpleclaw.runtime.system_activation import SystemActivationRequest


class SessionStateReader(Protocol):
    async def is_busy(self, session_key: str) -> bool: ...


class SystemActivationSink(Protocol):
    async def enqueue(self, request: SystemActivationRequest) -> str | None: ...


@dataclass(slots=True)
class RuntimeCompletionRouteResult:
    event: RuntimeCompletionEvent
    decision: RuntimeCompletionRouteDecision
    activation_ingress_id: str | None = None


class RuntimeCompletionRouter:
    """Publishes completion events and routes user-visible outcomes."""

    def __init__(
        self,
        *,
        store: RuntimeCompletionEventStore,
        session_state: SessionStateReader,
        activation_sink: SystemActivationSink | None = None,
        policy: RuntimeCompletionRoutePolicy | None = None,
    ) -> None:
        self._store = store
        self._session_state = session_state
        self._activation_sink = activation_sink
        self._policy = policy or DefaultRuntimeCompletionRoutePolicy()

    @property
    def store(self) -> RuntimeCompletionEventStore:
        return self._store

    async def publish(self, event: RuntimeCompletionEvent) -> RuntimeCompletionRouteResult:
        stored = await self._store.upsert(event)
        session_busy = await self._session_state.is_busy(stored.session_key)
        decision = self._policy.decide(stored, session_busy=session_busy)

        if decision.action == "expired":
            updated = await self._store.mark_expired(stored.event_id)
            return RuntimeCompletionRouteResult(updated or stored, decision)

        if decision.action == "drop":
            updated = await self._store.mark_dropped(stored.event_id, reason=decision.reason)
            return RuntimeCompletionRouteResult(updated or stored, decision)

        if decision.action == "store_only":
            updated = await self._store.mark_stored(stored.event_id)
            return RuntimeCompletionRouteResult(updated or stored, decision)

        if decision.action == "provider_pending":
            return RuntimeCompletionRouteResult(stored, decision)

        if decision.action == "keep_pending":
            return RuntimeCompletionRouteResult(stored, decision)

        if decision.action == "system_activation":
            if self._activation_sink is None:
                fallback = RuntimeCompletionRouteDecision(
                    "provider_pending",
                    "activation sink not configured",
                )
                return RuntimeCompletionRouteResult(stored, fallback)
            ingress_id = await self._activation_sink.enqueue(stored.to_activation_request())
            updated = await self._store.mark_activation_queued(
                stored.event_id,
                ingress_id=ingress_id,
            )
            return RuntimeCompletionRouteResult(
                updated or stored,
                decision,
                activation_ingress_id=ingress_id,
            )

        return RuntimeCompletionRouteResult(stored, decision)


class RuntimeCompletionActivationTerminalHandler:
    """Reconcile activation ingress terminal states back to completion events."""

    def __init__(self, store: RuntimeCompletionEventStore) -> None:
        self._store = store

    async def __call__(self, item: SessionIngressItem, status: str) -> None:
        event = await self._store.find_by_activation_ingress_id(item.ingress_id)
        if event is None:
            return

        if status == "delivered":
            await self._store.mark_activation_consumed(
                event.event_id,
                ingress_id=item.ingress_id,
            )
            return

        if status == "expired":
            await self._store.mark_expired(event.event_id)
            return

        if status in {"dropped", "superseded"}:
            await self._store.mark_pending(
                event.event_id,
                reason=f"activation ingress {status}",
            )
            return

        if status == "failed":
            await self._store.mark_dropped(
                event.event_id,
                reason=item.error or "activation ingress failed",
            )
