"""Agent memory storage backed by PostgreSQL."""

from __future__ import annotations

import hashlib
import json
from typing import Any

from simpleclaw.memory.base import Memory, MemoryItem
from Mojing.storage.postgres_database import PostgresDatabase


class AgentMemory(Memory):
    """PostgreSQL-backed tenant-scoped Memory implementation."""

    def __init__(self, db: PostgresDatabase, tenant_key: str, source: str = "main") -> None:
        self._db = db
        self._tenant_key = tenant_key
        self._source = source

    async def store(
        self,
        key: str,
        content: str,
        *,
        description: str = "",
        metadata: dict | None = None,
        memory_type: str = "chitchat",
    ) -> None:
        memory_id = _memory_id(self._tenant_key, self._source, key)
        token_count = len(content.split())
        memory_type = str(memory_type or "chitchat").strip() or "chitchat"
        async with self._db.acquire() as conn:
            await conn.execute(
                """
                INSERT INTO agent.agent_memory_entries
                    (memory_id, user_id, tenant_key, source, memory_type,
                     topic, description, content, token_count, metadata_json,
                     created_at, updated_at, deleted)
                VALUES
                    ($1, $2, $2, $3, $4,
                     $5, $6, $7, $8, $9::jsonb,
                     now(), now(), false)
                ON CONFLICT (memory_id) DO UPDATE SET
                    description = EXCLUDED.description,
                    content = EXCLUDED.content,
                    memory_type = EXCLUDED.memory_type,
                    token_count = EXCLUDED.token_count,
                    metadata_json = EXCLUDED.metadata_json,
                    updated_at = now(),
                    deleted = false
                """,
                memory_id,
                self._tenant_key,
                self._source,
                memory_type,
                key,
                description,
                content,
                token_count,
                json.dumps(metadata or {}, ensure_ascii=False, default=str),
            )

    async def retrieve(self, query: str = "", top_k: int = 20) -> list[MemoryItem]:
        del query
        async with self._db.acquire() as conn:
            rows = await conn.fetch(
                """
                SELECT topic, description, content
                FROM agent.agent_memory_entries
                WHERE user_id = $1
                  AND source = $2
                  AND deleted = false
                ORDER BY
                    (memory_type = 'skin') DESC,
                    COALESCE(last_referenced_at, created_at) DESC,
                    created_at DESC
                LIMIT $3
                """,
                self._tenant_key,
                self._source,
                int(top_k),
            )
        if not rows:
            return []
        await self._touch([row["topic"] for row in rows])
        return [
            MemoryItem(
                key=row["topic"],
                content=row["content"],
                description=row["description"] or "",
            )
            for row in rows
        ]

    async def delete(self, key: str) -> None:
        async with self._db.acquire() as conn:
            await conn.execute(
                """
                UPDATE agent.agent_memory_entries
                SET deleted = true,
                    updated_at = now()
                WHERE user_id = $1
                  AND source = $2
                  AND topic = $3
                  AND deleted = false
                """,
                self._tenant_key,
                self._source,
                key,
            )

    async def _touch(self, keys: list[str]) -> None:
        if not keys:
            return
        async with self._db.acquire() as conn:
            await conn.execute(
                """
                UPDATE agent.agent_memory_entries
                SET last_referenced_at = now(),
                    updated_at = now()
                WHERE user_id = $1
                  AND source = $2
                  AND topic = ANY($3::text[])
                  AND deleted = false
                """,
                self._tenant_key,
                self._source,
                keys,
            )


def _memory_id(tenant_key: str, source: str, key: str) -> str:
    return hashlib.sha256(f"{tenant_key}:{source}:{key}".encode("utf-8")).hexdigest()[:32]


def parse_json(value: Any) -> dict[str, Any]:
    if isinstance(value, dict):
        return value
    try:
        parsed = json.loads(value or "{}")
    except (TypeError, json.JSONDecodeError):
        return {}
    return parsed if isinstance(parsed, dict) else {}
