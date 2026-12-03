"""Agent-owned document block sync metadata storage."""

from __future__ import annotations

import hashlib
import json
from typing import Any

from Mojing.storage.database import Database


class DocumentBlockMetaRepository:
    """Persist sync cursors for generated sections inside Agent documents."""

    def __init__(self, db: Database) -> None:
        self._db = db

    async def get_block_meta(
        self,
        *,
        tenant_key: str,
        document_name: str,
        block_name: str,
    ) -> dict[str, Any] | None:
        await self._ensure_table()
        async with self._db.acquire() as conn:
            row = await conn.fetchrow(
                """
                SELECT source_ref_id, sync_status, metadata_json, updated_at
                FROM agent.agent_document_block_meta
                WHERE document_id = $1
                  AND user_id = $2
                  AND block_key = $3
                LIMIT 1
                """,
                _document_id(tenant_key, document_name),
                tenant_key,
                block_name,
            )
        if row is None:
            return None
        metadata = _parse_json(row["metadata_json"]) or {}
        return {
            **metadata,
            "source_ref_id": row["source_ref_id"],
            "sync_status": row["sync_status"],
            "updated_at": row["updated_at"],
        }

    async def upsert_block_meta(
        self,
        *,
        tenant_key: str,
        document_name: str,
        block_name: str,
        block_type: str,
        source_ref_type: str,
        source_ref_id: int | str | None,
        sync_status: str,
        metadata: dict[str, Any],
    ) -> None:
        await self._ensure_table()
        source_ref_id_text = str(source_ref_id or "").strip()
        async with self._db.acquire() as conn:
            await conn.execute(
                """
                INSERT INTO agent.agent_document_block_meta
                    (block_id, document_id, user_id, block_key, block_type,
                     source_ref_type, source_ref_id, sync_status, metadata_json,
                     created_at, updated_at)
                VALUES
                    ($1, $2, $3, $4, $5,
                     $6, $7, $8, $9::jsonb,
                     now(), now())
                ON CONFLICT (document_id, block_key) DO UPDATE SET
                    block_type = EXCLUDED.block_type,
                    source_ref_type = EXCLUDED.source_ref_type,
                    source_ref_id = EXCLUDED.source_ref_id,
                    sync_status = EXCLUDED.sync_status,
                    metadata_json = agent.agent_document_block_meta.metadata_json || EXCLUDED.metadata_json,
                    updated_at = now()
                """,
                _block_id(tenant_key, document_name, block_name),
                _document_id(tenant_key, document_name),
                tenant_key,
                block_name,
                block_type,
                source_ref_type,
                source_ref_id_text,
                sync_status,
                json.dumps(dict(metadata), ensure_ascii=False),
            )

    async def _ensure_table(self) -> None:
        async with self._db.acquire() as conn:
            await conn.execute(
                """
                CREATE TABLE IF NOT EXISTS agent.agent_document_block_meta (
                    block_id text PRIMARY KEY,
                    document_id text NOT NULL,
                    user_id text NOT NULL,
                    block_key text NOT NULL,
                    block_type text,
                    source_task_id text,
                    source_ref_type text,
                    source_ref_id text,
                    sync_status text NOT NULL DEFAULT 'synced',
                    metadata_json jsonb NOT NULL DEFAULT '{}'::jsonb,
                    created_at timestamptz NOT NULL DEFAULT now(),
                    updated_at timestamptz NOT NULL DEFAULT now()
                )
                """
            )
            await conn.execute(
                """
                CREATE UNIQUE INDEX IF NOT EXISTS uq_agent_document_block_meta_document_block
                ON agent.agent_document_block_meta(document_id, block_key)
                """
            )


def _document_id(tenant_key: str, document_name: str) -> str:
    return hashlib.sha256(f"{tenant_key}:user:{document_name}".encode("utf-8")).hexdigest()[:32]


def _block_id(tenant_key: str, document_name: str, block_name: str) -> str:
    return hashlib.sha256(f"{tenant_key}:{document_name}:{block_name}".encode("utf-8")).hexdigest()[:32]


def _parse_json(raw: Any) -> Any:
    if raw is None or isinstance(raw, (dict, list)):
        return raw
    try:
        return json.loads(raw)
    except (json.JSONDecodeError, TypeError):
        return None
