"""Compatibility import for the PostgreSQL completion event repository."""

from __future__ import annotations

from Mojing.storage.postgres_completion_event_repo import PostgresCompletionEventRepository


CompletionEventRepository = PostgresCompletionEventRepository

__all__ = ["CompletionEventRepository", "PostgresCompletionEventRepository"]
