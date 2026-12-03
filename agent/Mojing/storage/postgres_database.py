"""PostgreSQL connection pool for Mojing Agent storage."""

from __future__ import annotations

from pathlib import Path
from typing import Any

import asyncpg


class PostgresDatabase:
    """Small asyncpg pool wrapper used by the PG migration path."""

    dialect = "postgres"

    def __init__(
        self,
        *,
        dsn: str,
        min_size: int = 1,
        max_size: int = 10,
        command_timeout: float = 30,
    ) -> None:
        self._dsn = dsn
        self._min_size = min_size
        self._max_size = max_size
        self._command_timeout = command_timeout
        self._pool: asyncpg.Pool | None = None

    async def connect(self) -> None:
        self._pool = await asyncpg.create_pool(
            dsn=self._dsn,
            min_size=self._min_size,
            max_size=self._max_size,
            command_timeout=self._command_timeout,
        )

    async def close(self) -> None:
        if self._pool is not None:
            await self._pool.close()
            self._pool = None

    def acquire(self) -> asyncpg.pool.PoolAcquireContext:
        if self._pool is None:
            raise RuntimeError("PostgresDatabase.connect() has not been called")
        return self._pool.acquire()

    async def execute(self, sql: str, *args: Any) -> str:
        async with self.acquire() as conn:
            return await conn.execute(sql, *args)

    async def fetchrow(self, sql: str, *args: Any) -> asyncpg.Record | None:
        async with self.acquire() as conn:
            return await conn.fetchrow(sql, *args)

    async def fetch(self, sql: str, *args: Any) -> list[asyncpg.Record]:
        async with self.acquire() as conn:
            return list(await conn.fetch(sql, *args))


async def ensure_agent_schema(db: PostgresDatabase, *, sql_path: str | Path | None = None) -> None:
    """Apply the Agent PG schema file.

    The SQL is idempotent by design and can be re-run at startup during the
    migration phase.
    """

    path = Path(sql_path) if sql_path is not None else _default_schema_path()
    if path.exists():
        sql = path.read_text(encoding="utf-8")
        await db.execute(sql)
    else:
        await db.execute("CREATE SCHEMA IF NOT EXISTS agent")
    await _ensure_compat_migrations(db)


async def _ensure_compat_migrations(db: PostgresDatabase) -> None:
    """Small additive migrations for early PG rollout."""

    statements = [
        "ALTER TABLE IF EXISTS agent.agent_runtime_tasks ADD COLUMN IF NOT EXISTS service_role text",
        "ALTER TABLE IF EXISTS agent.agent_document_versions ADD COLUMN IF NOT EXISTS tenant_key text",
        "ALTER TABLE IF EXISTS agent.agent_document_versions ADD COLUMN IF NOT EXISTS doc_type text",
        "ALTER TABLE IF EXISTS agent.agent_document_versions ADD COLUMN IF NOT EXISTS doc_name text",
        "ALTER TABLE IF EXISTS agent.agent_document_versions ADD COLUMN IF NOT EXISTS content_hash text",
        "ALTER TABLE IF EXISTS agent.agent_document_versions ADD COLUMN IF NOT EXISTS change_source text",
        "ALTER TABLE IF EXISTS agent.agent_document_versions ADD COLUMN IF NOT EXISTS session_id text",
        "ALTER TABLE IF EXISTS agent.agent_document_versions ADD COLUMN IF NOT EXISTS message_seq_start integer",
        "ALTER TABLE IF EXISTS agent.agent_document_versions ADD COLUMN IF NOT EXISTS message_seq_end integer",
        "ALTER TABLE IF EXISTS agent.agent_document_versions ADD COLUMN IF NOT EXISTS operator_id text",
        "ALTER TABLE IF EXISTS agent.agent_media_assets ADD COLUMN IF NOT EXISTS image_id text",
        "ALTER TABLE IF EXISTS agent.agent_media_assets ADD COLUMN IF NOT EXISTS focus text",
        "ALTER TABLE IF EXISTS agent.agent_media_assets ADD COLUMN IF NOT EXISTS request_payload_json jsonb NOT NULL DEFAULT '{}'::jsonb",
        "ALTER TABLE IF EXISTS agent.agent_media_assets ADD COLUMN IF NOT EXISTS result_json jsonb NOT NULL DEFAULT '{}'::jsonb",
        "ALTER TABLE IF EXISTS agent.agent_media_assets ADD COLUMN IF NOT EXISTS summary_text text",
        "ALTER TABLE IF EXISTS agent.agent_media_assets ADD COLUMN IF NOT EXISTS latest_analysis_external_task_id text",
        "ALTER TABLE IF EXISTS agent.agent_media_assets ADD COLUMN IF NOT EXISTS started_at timestamptz",
        "ALTER TABLE IF EXISTS agent.agent_media_assets ADD COLUMN IF NOT EXISTS completed_at timestamptz",
        "ALTER TABLE IF EXISTS agent.agent_media_assets ADD COLUMN IF NOT EXISTS last_error text",
        "ALTER TABLE IF EXISTS agent.agent_messages ADD COLUMN IF NOT EXISTS owner_user_id uuid",
        "ALTER TABLE IF EXISTS agent.agent_messages ADD COLUMN IF NOT EXISTS binding_id uuid",
        "ALTER TABLE IF EXISTS agent.agent_media_assets ADD COLUMN IF NOT EXISTS owner_user_id uuid",
        "ALTER TABLE IF EXISTS agent.agent_media_assets ADD COLUMN IF NOT EXISTS binding_id uuid",
        """
        WITH matched AS (
            SELECT m.message_id,
                   (SELECT b.user_id
                    FROM backend.user_device_bindings b
                    WHERE b.device_id::text = substring(m.session_id FROM 6)
                      AND m.created_at >= b.bound_at
                      AND (b.unbound_at IS NULL OR m.created_at < b.unbound_at)
                      AND b.deleted = false
                    ORDER BY b.bound_at DESC, b.created_at DESC
                    LIMIT 1) AS owner_user_id,
                   (SELECT b.id
                    FROM backend.user_device_bindings b
                    WHERE b.device_id::text = substring(m.session_id FROM 6)
                      AND m.created_at >= b.bound_at
                      AND (b.unbound_at IS NULL OR m.created_at < b.unbound_at)
                      AND b.deleted = false
                    ORDER BY b.bound_at DESC, b.created_at DESC
                    LIMIT 1) AS binding_id
            FROM agent.agent_messages m
            WHERE m.owner_user_id IS NULL
              AND m.binding_id IS NULL
              AND m.session_id LIKE 'main:%'
        )
        UPDATE agent.agent_messages m
        SET owner_user_id = matched.owner_user_id,
            binding_id = matched.binding_id
        FROM matched
        WHERE m.message_id = matched.message_id
          AND matched.owner_user_id IS NOT NULL
          AND matched.binding_id IS NOT NULL
        """,
        """
        WITH matched AS (
            SELECT a.media_id,
                   (SELECT b.user_id
                    FROM backend.user_device_bindings b
                    WHERE b.device_id::text = substring(a.session_id FROM 6)
                      AND a.created_at >= b.bound_at
                      AND (b.unbound_at IS NULL OR a.created_at < b.unbound_at)
                      AND b.deleted = false
                    ORDER BY b.bound_at DESC, b.created_at DESC
                    LIMIT 1) AS owner_user_id,
                   (SELECT b.id
                    FROM backend.user_device_bindings b
                    WHERE b.device_id::text = substring(a.session_id FROM 6)
                      AND a.created_at >= b.bound_at
                      AND (b.unbound_at IS NULL OR a.created_at < b.unbound_at)
                      AND b.deleted = false
                    ORDER BY b.bound_at DESC, b.created_at DESC
                    LIMIT 1) AS binding_id
            FROM agent.agent_media_assets a
            WHERE a.owner_user_id IS NULL
              AND a.binding_id IS NULL
              AND a.session_id LIKE 'main:%'
        )
        UPDATE agent.agent_media_assets a
        SET owner_user_id = matched.owner_user_id,
            binding_id = matched.binding_id
        FROM matched
        WHERE a.media_id = matched.media_id
          AND matched.owner_user_id IS NOT NULL
          AND matched.binding_id IS NOT NULL
        """,
        "ALTER TABLE IF EXISTS agent.agent_action_usage ADD COLUMN IF NOT EXISTS submitted_count integer NOT NULL DEFAULT 0",
        "ALTER TABLE IF EXISTS agent.agent_action_usage ADD COLUMN IF NOT EXISTS succeeded_count integer NOT NULL DEFAULT 0",
        "ALTER TABLE IF EXISTS agent.agent_action_usage ADD COLUMN IF NOT EXISTS failed_count integer NOT NULL DEFAULT 0",
        "ALTER TABLE IF EXISTS agent.agent_tool_invocations ADD COLUMN IF NOT EXISTS source_message_id text",
        """
        DO $$
        BEGIN
            IF to_regclass('agent.agent_messages') IS NOT NULL THEN
                CREATE INDEX IF NOT EXISTS idx_agent_messages_owner_session_time
                ON agent.agent_messages (owner_user_id, session_id, created_at)
                WHERE deleted = false AND owner_user_id IS NOT NULL;
                CREATE INDEX IF NOT EXISTS idx_agent_messages_binding_time
                ON agent.agent_messages (binding_id, created_at)
                WHERE deleted = false AND binding_id IS NOT NULL;
            END IF;
            IF to_regclass('agent.agent_media_assets') IS NOT NULL THEN
                CREATE INDEX IF NOT EXISTS idx_agent_media_owner_session_time
                ON agent.agent_media_assets (owner_user_id, session_id, created_at)
                WHERE deleted = false AND owner_user_id IS NOT NULL;
                CREATE INDEX IF NOT EXISTS idx_agent_media_binding_time
                ON agent.agent_media_assets (binding_id, created_at)
                WHERE deleted = false AND binding_id IS NOT NULL;
            END IF;
        END $$;
        """,
        """
        DO $$
        BEGIN
            IF to_regclass('agent.agent_tool_invocations') IS NOT NULL THEN
                CREATE INDEX IF NOT EXISTS idx_agent_tool_invocations_source_message
                ON agent.agent_tool_invocations (source_message_id, created_at)
                WHERE deleted = false AND source_message_id IS NOT NULL;
            END IF;
        END $$;
        """,
        """
        DO $$
        BEGIN
            IF to_regclass('agent.agent_document_block_meta') IS NOT NULL THEN
                CREATE UNIQUE INDEX IF NOT EXISTS uq_agent_document_block_meta_document_block
                ON agent.agent_document_block_meta(document_id, block_key);
            END IF;
        END $$;
        """,
    ]
    for statement in statements:
        await db.execute(statement)


def _default_schema_path() -> Path:
    return Path(__file__).resolve().parents[2] / "MD" / "mojing-agent-pg-schema-v1.sql"
