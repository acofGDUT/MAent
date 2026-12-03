"""Tenant action usage counters for durable business actions."""

from __future__ import annotations

import hashlib

from Mojing.storage.database import Database


class ActionUsageRepository:
    """Read/write PostgreSQL action usage counters."""

    def __init__(self, db: Database) -> None:
        self._db = db

    async def incr_submitted(self, tenant_key: str, action_key: str) -> None:
        await self._incr(tenant_key, action_key, column="submitted_count")

    async def incr_succeeded(self, tenant_key: str, action_key: str) -> None:
        await self._incr(tenant_key, action_key, column="succeeded_count")

    async def incr_failed(self, tenant_key: str, action_key: str) -> None:
        await self._incr(tenant_key, action_key, column="failed_count")

    async def get_counts(self, tenant_key: str, action_key: str) -> dict[str, int]:
        async with self._db.acquire() as conn:
            row = await conn.fetchrow(
                """
                SELECT submitted_count, succeeded_count, failed_count
                FROM agent.agent_action_usage
                WHERE usage_id = $1
                  AND deleted = false
                LIMIT 1
                """,
                _usage_id(tenant_key, action_key),
            )
        if not row:
            return {
                "submitted_count": 0,
                "succeeded_count": 0,
                "failed_count": 0,
            }
        return {
            "submitted_count": int(row["submitted_count"] or 0),
            "succeeded_count": int(row["succeeded_count"] or 0),
            "failed_count": int(row["failed_count"] or 0),
        }
    async def _incr(self, tenant_key: str, action_key: str, *, column: str) -> None:
        if not tenant_key or not action_key:
            return
        if column not in {"submitted_count", "succeeded_count", "failed_count"}:
            return
        async with self._db.acquire() as conn:
            await conn.execute(
                f"""
                INSERT INTO agent.agent_action_usage
                    (usage_id, user_id, action_key, usage_count,
                     submitted_count, succeeded_count, failed_count,
                     metadata_json, created_at, updated_at, deleted)
                VALUES
                    ($1, $2, $3, 0,
                     0, 0, 0,
                     '{{}}'::jsonb, now(), now(), false)
                ON CONFLICT (usage_id) DO UPDATE SET
                    deleted = false,
                    updated_at = now()
                """,
                _usage_id(tenant_key, action_key),
                tenant_key,
                action_key,
            )
            await conn.execute(
                f"""
                UPDATE agent.agent_action_usage
                SET {column} = {column} + 1,
                    usage_count = usage_count + 1,
                    updated_at = now()
                WHERE usage_id = $1
                  AND deleted = false
                """,
                _usage_id(tenant_key, action_key),
            )


def _usage_id(tenant_key: str, action_key: str) -> str:
    return hashlib.sha256(f"{tenant_key}:{action_key}".encode("utf-8")).hexdigest()[:32]
