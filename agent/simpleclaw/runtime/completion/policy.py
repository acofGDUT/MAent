"""Routing policy for runtime completion events."""

from __future__ import annotations

from dataclasses import dataclass
from typing import Literal, Protocol

from simpleclaw.runtime.completion.event import RuntimeCompletionEvent


RuntimeCompletionRouteDecisionAction = Literal[
    "store_only",
    "keep_pending",
    "provider_pending",
    "system_activation",
    "drop",
    "expired",
]


@dataclass(slots=True, frozen=True)
class RuntimeCompletionRouteDecision:
    action: RuntimeCompletionRouteDecisionAction
    reason: str = ""


class RuntimeCompletionRoutePolicy(Protocol):
    """Decides where a completion event should go for a session state."""

    def decide(
        self,
        event: RuntimeCompletionEvent,
        *,
        session_busy: bool,
    ) -> RuntimeCompletionRouteDecision: ...


class DefaultRuntimeCompletionRoutePolicy:
    """Default delivery semantics for async task outcomes."""

    def decide(
        self,
        event: RuntimeCompletionEvent,
        *,
        session_busy: bool,
    ) -> RuntimeCompletionRouteDecision:
        if event.is_expired():
            return RuntimeCompletionRouteDecision("expired", "completion event expired")

        policy = event.delivery_policy
        if policy == "record_only":
            return RuntimeCompletionRouteDecision("store_only", "silent completion")
        if policy == "next_turn_context":
            return RuntimeCompletionRouteDecision("provider_pending", "provider-only completion")
        if policy == "external_only":
            return RuntimeCompletionRouteDecision("store_only", "external-only completion")
        if policy == "force_notify":
            return RuntimeCompletionRouteDecision("system_activation", "activation requested")
        if policy == "notify_when_idle":
            if session_busy:
                return RuntimeCompletionRouteDecision("keep_pending", "session busy")
            return RuntimeCompletionRouteDecision("system_activation", "session idle")
        if policy == "notify_or_next_turn":
            if session_busy:
                return RuntimeCompletionRouteDecision("provider_pending", "session busy")
            return RuntimeCompletionRouteDecision("system_activation", "session idle")

        return RuntimeCompletionRouteDecision("provider_pending", "unknown policy fallback")
