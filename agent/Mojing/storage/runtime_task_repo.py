"""Compatibility import for the PostgreSQL runtime task repository."""

from __future__ import annotations

from Mojing.storage.postgres_runtime_task_repo import PostgresRuntimeTaskRepository


RuntimeTaskRepository = PostgresRuntimeTaskRepository

__all__ = ["RuntimeTaskRepository", "PostgresRuntimeTaskRepository"]
