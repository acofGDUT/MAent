"""Compatibility import for the Agent PostgreSQL database wrapper."""

from __future__ import annotations

from Mojing.storage.postgres_database import PostgresDatabase, ensure_agent_schema


Database = PostgresDatabase
ensure_schema = ensure_agent_schema

__all__ = ["Database", "PostgresDatabase", "ensure_schema", "ensure_agent_schema"]
