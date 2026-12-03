"""Storage protocol and in-memory implementation for runtime completions."""

from __future__ import annotations

import asyncio
import time
from dataclasses import replace
from typing import Protocol

from simpleclaw.runtime.completion.event import (
    RuntimeCompletionConsumeStatus,
    RuntimeCompletionDeliveryPolicy,
    RuntimeCompletionEvent,
)


def _now_ms() -> int:
    return int(time.time() * 1000)


class RuntimeCompletionEventStore(Protocol):
    """Storage contract for async task completion delivery facts."""

    async def upsert(self, event: RuntimeCompletionEvent) -> RuntimeCompletionEvent: ...

    async def get(self, event_id: str) -> RuntimeCompletionEvent | None: ...

    async def find_by_activation_ingress_id(
        self,
        ingress_id: str,
    ) -> RuntimeCompletionEvent | None: ...

    async def find_oldest_pending(
        self,
        *,
        session_key: str,
        tenant_key: str | None = None,
        delivery_policies: set[RuntimeCompletionDeliveryPolicy] | None = None,
    ) -> RuntimeCompletionEvent | None: ...

    async def mark_activation_queued(
        self,
        event_id: str,
        *,
        ingress_id: str | None = None,
    ) -> RuntimeCompletionEvent | None: ...

    async def mark_stored(self, event_id: str) -> RuntimeCompletionEvent | None: ...

    async def mark_activation_consumed(
        self,
        event_id: str,
        *,
        ingress_id: str | None = None,
    ) -> RuntimeCompletionEvent | None: ...

    async def mark_provider_consumed(self, event_id: str) -> RuntimeCompletionEvent | None: ...

    async def mark_pending(
        self,
        event_id: str,
        *,
        reason: str | None = None,
    ) -> RuntimeCompletionEvent | None: ...

    async def mark_dropped(
        self,
        event_id: str,
        *,
        reason: str | None = None,
    ) -> RuntimeCompletionEvent | None: ...

    async def mark_expired(self, event_id: str) -> RuntimeCompletionEvent | None: ...


class InMemoryRuntimeCompletionEventStore:
    """Process-local completion event store for tests and local SDK runs."""

    def __init__(self) -> None:
        self._events: dict[str, RuntimeCompletionEvent] = {}
        self._lock = asyncio.Lock()

    async def upsert(self, event: RuntimeCompletionEvent) -> RuntimeCompletionEvent:
        async with self._lock:
            existing = self._find_existing_locked(event)
            if existing is not None and existing.consume_status in {
                "consumed",
                "dropped",
                "expired",
            }:
                return existing
            stored = replace(
                event,
                event_id=existing.event_id if existing is not None else event.event_id,
                created_at_ms=existing.created_at_ms if existing is not None else event.created_at_ms,
                updated_at_ms=_now_ms(),
            )
            self._events[stored.event_id] = stored
            return stored

    async def get(self, event_id: str) -> RuntimeCompletionEvent | None:
        async with self._lock:
            return self._events.get(str(event_id or "").strip())

    async def find_by_activation_ingress_id(
        self,
        ingress_id: str,
    ) -> RuntimeCompletionEvent | None:
        key = str(ingress_id or "").strip()
        if not key:
            return None
        async with self._lock:
            for event in self._events.values():
                if event.activation_ingress_id == key:
                    return event
        return None

    async def find_oldest_pending(
        self,
        *,
        session_key: str,
        tenant_key: str | None = None,
        delivery_policies: set[RuntimeCompletionDeliveryPolicy] | None = None,
    ) -> RuntimeCompletionEvent | None:
        session = str(session_key or "").strip()
        tenant = str(tenant_key or "").strip()
        policies = set(delivery_policies or set())
        async with self._lock:
            candidates = [
                event
                for event in self._events.values()
                if event.consume_status == "pending"
                and event.session_key == session
                and (not tenant or event.tenant_key == tenant)
                and (not policies or event.delivery_policy in policies)
            ]
            candidates.sort(key=lambda event: (event.created_at_ms, event.updated_at_ms, event.event_id))
            return candidates[0] if candidates else None

    async def mark_activation_queued(
        self,
        event_id: str,
        *,
        ingress_id: str | None = None,
    ) -> RuntimeCompletionEvent | None:
        return await self._mark(
            event_id,
            "routed",
            consumed_by="system_activation",
            activation_ingress_id=ingress_id,
        )

    async def mark_stored(self, event_id: str) -> RuntimeCompletionEvent | None:
        return await self._mark(event_id, "consumed", consumed_by="store")

    async def mark_activation_consumed(
        self,
        event_id: str,
        *,
        ingress_id: str | None = None,
    ) -> RuntimeCompletionEvent | None:
        return await self._mark(
            event_id,
            "consumed",
            consumed_by="system_activation",
            activation_ingress_id=ingress_id,
        )

    async def mark_provider_consumed(self, event_id: str) -> RuntimeCompletionEvent | None:
        return await self._mark(event_id, "consumed", consumed_by="provider")

    async def mark_pending(
        self,
        event_id: str,
        *,
        reason: str | None = None,
    ) -> RuntimeCompletionEvent | None:
        key = str(event_id or "").strip()
        async with self._lock:
            event = self._events.get(key)
            if event is None:
                return None
            updated = replace(
                event,
                consume_status="pending",
                consumed_by=None,
                error=reason if reason is not None else event.error,
                updated_at_ms=_now_ms(),
            )
            self._events[key] = updated
            return updated

    async def mark_dropped(
        self,
        event_id: str,
        *,
        reason: str | None = None,
    ) -> RuntimeCompletionEvent | None:
        return await self._mark(event_id, "dropped", consumed_by="drop", error=reason)

    async def mark_expired(self, event_id: str) -> RuntimeCompletionEvent | None:
        return await self._mark(event_id, "expired", consumed_by="expiry")

    def _find_existing_locked(self, event: RuntimeCompletionEvent) -> RuntimeCompletionEvent | None:
        if event.event_id in self._events:
            return self._events[event.event_id]
        dedupe = str(event.dedupe_key or "").strip()
        if not dedupe:
            return None
        for item in self._events.values():
            if item.tenant_key == event.tenant_key and item.dedupe_key == dedupe:
                return item
        return None

    async def _mark(
        self,
        event_id: str,
        consume_status: RuntimeCompletionConsumeStatus,
        *,
        consumed_by: str | None = None,
        activation_ingress_id: str | None = None,
        error: str | None = None,
    ) -> RuntimeCompletionEvent | None:
        key = str(event_id or "").strip()
        async with self._lock:
            event = self._events.get(key)
            if event is None:
                return None
            updated = replace(
                event,
                consume_status=consume_status,
                consumed_by=consumed_by if consumed_by is not None else event.consumed_by,
                activation_ingress_id=activation_ingress_id or event.activation_ingress_id,
                error=error if error is not None else event.error,
                updated_at_ms=_now_ms(),
            )
            self._events[key] = updated
            return updated
