"""PostgreSQL storage for Agent tool invocation tracing."""

from __future__ import annotations

from datetime import datetime
import json
from typing import Any

from simpleclaw.tools.invocation import ToolInvocationCompletion, ToolInvocationRecord
from Mojing.storage.postgres_database import PostgresDatabase


_SELECT_COLUMNS = """
    invocation_id,
    COALESCE(tenant_key, user_id) AS tenant_key,
    session_id AS session_key,
    message_seq,
    source_message_id,
    tool_call_id,
    tool_name,
    tool_category,
    execution_mode,
    status,
    input_json,
    output_summary,
    runtime_task_id,
    business_ref_type,
    business_ref_id,
    trace_id,
    last_error,
    created_at,
    updated_at,
    completed_at
"""


class PostgresToolInvocationRepository:
    """Persist tool invocation linkage into agent.agent_tool_invocations."""

    def __init__(self, db: PostgresDatabase) -> None:
        self._db = db

    async def record_started(self, record: ToolInvocationRecord) -> None:
        async with self._db.acquire() as conn:
            await conn.execute(
                """
                INSERT INTO agent.agent_tool_invocations
                    (invocation_id, user_id, tenant_key, session_id, tool_call_id,
                     tool_name, tool_category, execution_mode, status,
                     input_json, output_summary, runtime_task_id,
                     business_ref_type, business_ref_id, trace_id, last_error,
                     source_message_id,
                     created_at, updated_at, deleted)
                VALUES
                    ($1, $2, $2, $3, $4,
                     $5, $6, $7, $8,
                     COALESCE($9::jsonb, '{}'::jsonb), $10, $11,
                     $12, $13, $14, $15,
                     $16,
                     now(), now(), false)
                ON CONFLICT (invocation_id) DO UPDATE SET
                    status = EXCLUDED.status,
                    input_json = EXCLUDED.input_json,
                    tool_name = EXCLUDED.tool_name,
                    tool_category = EXCLUDED.tool_category,
                    execution_mode = EXCLUDED.execution_mode,
                    source_message_id = EXCLUDED.source_message_id,
                    updated_at = now(),
                    deleted = false
                """,
                record.invocation_id,
                record.tenant_key,
                record.session_key,
                record.tool_call_id,
                record.tool_name,
                record.tool_category,
                record.execution_mode,
                record.status,
                _json_dumps(record.input_json),
                record.output_summary,
                record.runtime_task_id,
                record.business_ref_type,
                record.business_ref_id,
                record.trace_id,
                record.last_error,
                record.source_message_id,
            )

    async def mark_completed(
        self,
        invocation_id: str,
        completion: ToolInvocationCompletion,
    ) -> None:
        assignments = [
            "status = $1",
            "updated_at = now()",
            "completed_at = now()",
        ]
        params: list[Any] = [completion.status]
        optional_fields = {
            "output_summary": completion.output_summary,
            "runtime_task_id": completion.runtime_task_id,
            "business_ref_type": completion.business_ref_type,
            "business_ref_id": completion.business_ref_id,
            "trace_id": completion.trace_id,
            "last_error": completion.last_error,
        }
        for column, value in optional_fields.items():
            if value is None:
                continue
            params.append(value)
            assignments.append(f"{column} = ${len(params)}")
        params.append(invocation_id)
        async with self._db.acquire() as conn:
            await conn.execute(
                f"""
                UPDATE agent.agent_tool_invocations
                SET {', '.join(assignments)}
                WHERE invocation_id = ${len(params)}
                  AND deleted = false
                """,
                *params,
            )

    async def find_latest_for_tools(
        self,
        *,
        tenant_key: str,
        tool_names: tuple[str, ...],
    ) -> dict[str, Any] | None:
        tenant_key = str(tenant_key or "").strip()
        names = [str(name or "").strip() for name in tool_names if str(name or "").strip()]
        if not tenant_key or not names:
            return None
        async with self._db.acquire() as conn:
            row = await conn.fetchrow(
                f"""
                SELECT {_SELECT_COLUMNS}
                FROM agent.agent_tool_invocations
                WHERE user_id = $1
                  AND tool_name = ANY($2::text[])
                  AND deleted = false
                ORDER BY created_at DESC, updated_at DESC
                LIMIT 1
                """,
                tenant_key,
                names,
            )
        return _dict_with_json(dict(row)) if row else None

    async def list_recent_for_session(
        self,
        *,
        tenant_key: str,
        session_key: str,
        since_ms: int | None = None,
        limit: int = 20,
    ) -> list[dict[str, Any]]:
        tenant_key = str(tenant_key or "").strip()
        session_key = str(session_key or "").strip()
        if not tenant_key or not session_key:
            return []
        limit = max(1, min(int(limit or 20), 100))
        where = ["user_id = $1", "session_id = $2", "deleted = false"]
        params: list[Any] = [tenant_key, session_key]
        if since_ms is not None:
            params.append(datetime.utcfromtimestamp(int(since_ms) / 1000))
            where.append(f"created_at >= ${len(params)}")
        params.append(limit)
        async with self._db.acquire() as conn:
            rows = await conn.fetch(
                f"""
                SELECT {_SELECT_COLUMNS}
                FROM agent.agent_tool_invocations
                WHERE {" AND ".join(where)}
                ORDER BY created_at ASC, updated_at ASC
                LIMIT ${len(params)}
                """,
                *params,
            )
        return [_dict_with_json(dict(row)) for row in rows]


def _json_dumps(value: Any) -> str | None:
    if value is None:
        return None
    return json.dumps(value, ensure_ascii=False, default=str)


def _dict_with_json(row: dict[str, Any]) -> dict[str, Any]:
    value = row.get("input_json")
    if isinstance(value, str):
        try:
            parsed = json.loads(value)
        except json.JSONDecodeError:
            parsed = None
        row["input_json"] = parsed if isinstance(parsed, dict) else value
    for key in ("created_at", "updated_at", "completed_at"):
        raw = row.get(key)
        if isinstance(raw, datetime):
            row[key] = raw.strftime("%Y-%m-%d %H:%M:%S")
    return row
