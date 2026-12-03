"""Repository for delayed agent obligations.

An obligation is not a runtime task. It is a durable promise/request that can
be dispatched into a runtime task after its dependency becomes true.
"""

from __future__ import annotations

import json
import hashlib
from typing import Any

from Mojing.storage.database import Database


_PG_SELECT_COLUMNS = """
    obligation_id, COALESCE(tenant_key, user_id) AS tenant_key, session_id AS session_key,
    status, action_type, dependency_type, payload_json, evidence_json,
    dispatched_task_id, dedupe_key, created_at, updated_at
"""


class ObligationRepository:
    """PostgreSQL repository for delayed agent obligations."""

    def __init__(self, db: Database) -> None:
        self._db = db

    async def create_pending(
        self,
        *,
        tenant_key: str,
        session_key: str,
        action_type: str,
        dependency_type: str | None = None,
        payload: dict[str, Any] | None = None,
        evidence: dict[str, Any] | list[Any] | None = None,
        dedupe_key: str,
    ) -> dict[str, Any] | None:
        tenant_key = str(tenant_key or "").strip()
        action_type = str(action_type or "").strip()
        dedupe_key = str(dedupe_key or "").strip()
        if not tenant_key or not action_type or not dedupe_key:
            return None

        obligation_id = _pg_obligation_id(tenant_key, dedupe_key)
        async with self._db.acquire() as conn:
            await conn.execute(
                """
                INSERT INTO agent.agent_obligations
                    (obligation_id, user_id, tenant_key, session_id, status, action_type,
                     dependency_type, payload_json, evidence_json, dispatched_task_id,
                     dedupe_key, created_at, updated_at, deleted)
                VALUES
                    ($1, $2, $2, $3, 'pending', $4,
                     $5, $6::jsonb, $7::jsonb, NULL,
                     $8, now(), now(), false)
                ON CONFLICT (obligation_id) DO NOTHING
                """,
                obligation_id,
                tenant_key,
                str(session_key or "").strip() or f"main:{tenant_key}",
                action_type,
                str(dependency_type or "").strip() or None,
                _json_or_none(payload or {}) or "{}",
                _json_or_none(evidence or {}) or "{}",
                dedupe_key,
            )
        return await self.get(obligation_id)
    async def get(self, obligation_id: str) -> dict[str, Any] | None:
        obligation_id = str(obligation_id or "").strip()
        if not obligation_id:
            return None
        return await self._pg_fetch_one(
            """
            SELECT {cols}
            FROM agent.agent_obligations
            WHERE obligation_id = $1
              AND deleted = false
            LIMIT 1
            """,
            obligation_id,
        )
    async def get_by_dedupe_key(
        self,
        *,
        tenant_key: str,
        dedupe_key: str,
    ) -> dict[str, Any] | None:
        tenant_key = str(tenant_key or "").strip()
        dedupe_key = str(dedupe_key or "").strip()
        if not tenant_key or not dedupe_key:
            return None
        return await self._pg_fetch_one(
            """
            SELECT {cols}
            FROM agent.agent_obligations
            WHERE user_id = $1
              AND dedupe_key = $2
              AND deleted = false
            LIMIT 1
            """,
            tenant_key,
            dedupe_key,
        )
    async def list_pending_for_dependency(
        self,
        *,
        tenant_key: str,
        dependency_type: str,
        action_type: str | None = None,
        limit: int = 20,
    ) -> list[dict[str, Any]]:
        tenant_key = str(tenant_key or "").strip()
        dependency_type = str(dependency_type or "").strip()
        if not tenant_key or not dependency_type:
            return []
        limit = max(1, min(int(limit or 20), 100))
        params: list[Any] = [tenant_key, dependency_type]
        action_clause = ""
        if action_type:
            params.append(str(action_type).strip())
            action_clause = f" AND action_type = ${len(params)}"
        params.append(limit)
        return await self._pg_fetch_many(
            f"""
            SELECT {{cols}}
            FROM agent.agent_obligations
            WHERE user_id = $1
              AND status = 'pending'
              AND dependency_type = $2
              {action_clause}
              AND deleted = false
            ORDER BY created_at ASC
            LIMIT ${len(params)}
            """,
            *params,
        )
    async def find_pending_action(
        self,
        *,
        tenant_key: str,
        session_key: str | None,
        action_type: str,
        dependency_type: str | None = None,
    ) -> dict[str, Any] | None:
        tenant_key = str(tenant_key or "").strip()
        action_type = str(action_type or "").strip()
        if not tenant_key or not action_type:
            return None
        params: list[Any] = [tenant_key, action_type]
        session_clause = ""
        if session_key:
            params.append(str(session_key).strip())
            session_clause = f" AND session_id = ${len(params)}"
        dependency_clause = ""
        if dependency_type:
            params.append(str(dependency_type).strip())
            dependency_clause = f" AND dependency_type = ${len(params)}"
        return await self._pg_fetch_one(
            f"""
            SELECT {{cols}}
            FROM agent.agent_obligations
            WHERE user_id = $1
              AND action_type = $2
              AND status = 'pending'
              {session_clause}
              {dependency_clause}
              AND deleted = false
            ORDER BY created_at ASC
            LIMIT 1
            """,
            *params,
        )
    async def mark_dispatched_if_pending(
        self,
        *,
        obligation_id: str,
        dispatched_task_id: str,
    ) -> bool:
        obligation_id = str(obligation_id or "").strip()
        dispatched_task_id = str(dispatched_task_id or "").strip()
        if not obligation_id or not dispatched_task_id:
            return False
        async with self._db.acquire() as conn:
            status = await conn.execute(
                """
                UPDATE agent.agent_obligations
                SET status = 'dispatched',
                    dispatched_task_id = $1,
                    updated_at = now()
                WHERE obligation_id = $2
                  AND status = 'pending'
                  AND deleted = false
                """,
                dispatched_task_id,
                obligation_id,
            )
        return _updated_count(status) > 0
    async def revert_dispatched_to_pending(
        self,
        *,
        obligation_id: str,
        dispatched_task_id: str,
    ) -> bool:
        obligation_id = str(obligation_id or "").strip()
        dispatched_task_id = str(dispatched_task_id or "").strip()
        if not obligation_id or not dispatched_task_id:
            return False
        async with self._db.acquire() as conn:
            status = await conn.execute(
                """
                UPDATE agent.agent_obligations
                SET status = 'pending',
                    dispatched_task_id = NULL,
                    updated_at = now()
                WHERE obligation_id = $1
                  AND status = 'dispatched'
                  AND dispatched_task_id = $2
                  AND deleted = false
                """,
                obligation_id,
                dispatched_task_id,
            )
        return _updated_count(status) > 0
    async def cancel_pending(
        self,
        *,
        tenant_key: str,
        session_key: str | None,
        action_type: str,
    ) -> int:
        tenant_key = str(tenant_key or "").strip()
        action_type = str(action_type or "").strip()
        if not tenant_key or not action_type:
            return 0
        params: list[Any] = [tenant_key, action_type]
        session_clause = ""
        if session_key:
            params.append(str(session_key).strip())
            session_clause = f" AND session_id = ${len(params)}"
        async with self._db.acquire() as conn:
            status = await conn.execute(
                f"""
                UPDATE agent.agent_obligations
                SET status = 'cancelled',
                    updated_at = now()
                WHERE user_id = $1
                  AND action_type = $2
                  AND status = 'pending'
                  {session_clause}
                  AND deleted = false
                """,
                *params,
            )
        return _updated_count(status)
    async def cancel_pending_obligation(self, *, obligation_id: str) -> bool:
        obligation_id = str(obligation_id or "").strip()
        if not obligation_id:
            return False
        async with self._db.acquire() as conn:
            status = await conn.execute(
                """
                UPDATE agent.agent_obligations
                SET status = 'cancelled',
                    updated_at = now()
                WHERE obligation_id = $1
                  AND status = 'pending'
                  AND deleted = false
                """,
                obligation_id,
            )
        return _updated_count(status) > 0
    async def list_recent(
        self,
        *,
        tenant_key: str = "",
        limit: int = 50,
    ) -> list[dict[str, Any]]:
        limit = max(1, min(int(limit or 50), 200))
        pg_params: list[Any] = []
        where = "WHERE deleted = false"
        if tenant_key:
            pg_params.append(str(tenant_key).strip())
            where += f" AND user_id = ${len(pg_params)}"
        pg_params.append(limit)
        return await self._pg_fetch_many(
            f"""
            SELECT {{cols}}
            FROM agent.agent_obligations
            {where}
            ORDER BY created_at DESC
            LIMIT ${len(pg_params)}
            """,
            *pg_params,
        )
    async def _pg_fetch_one(self, sql_template: str, *params: Any) -> dict[str, Any] | None:
        rows = await self._pg_fetch_many(sql_template, *params)
        return rows[0] if rows else None

    async def _pg_fetch_many(self, sql_template: str, *params: Any) -> list[dict[str, Any]]:
        sql = sql_template.format(cols=_PG_SELECT_COLUMNS)
        async with self._db.acquire() as conn:
            rows = await conn.fetch(sql, *params)
        return [_dict_from_row(dict(row)) for row in rows]


def _dict_from_row(row: dict[str, Any]) -> dict[str, Any]:
    row["payload"] = _decode_json(row.pop("payload_json", None)) or {}
    row["evidence"] = _decode_json(row.pop("evidence_json", None)) or {}
    return row


def _json_or_none(value: Any) -> str | None:
    if value is None:
        return None
    return json.dumps(value, ensure_ascii=False)


def _decode_json(value: Any) -> Any:
    if isinstance(value, (bytes, bytearray)):
        value = value.decode("utf-8", errors="replace")
    if isinstance(value, str):
        try:
            return json.loads(value)
        except Exception:
            return None
    return value


def _pg_obligation_id(tenant_key: str, dedupe_key: str) -> str:
    return hashlib.sha256(f"{tenant_key}:{dedupe_key}".encode("utf-8")).hexdigest()[:32]


def _updated_count(status: str) -> int:
    try:
        return int(str(status).split()[-1])
    except Exception:
        return 0
