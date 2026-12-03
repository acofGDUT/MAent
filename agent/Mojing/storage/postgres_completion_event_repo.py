"""PostgreSQL completion events shared by system activations and providers."""

from __future__ import annotations

import hashlib
import json
from datetime import datetime
from typing import Any

from simpleclaw.runtime import SystemActivationRequest
from Mojing.storage.postgres_database import PostgresDatabase


_SELECT_COLUMNS = """
    event_id,
    COALESCE(tenant_key, user_id) AS tenant_key,
    session_id AS session_key,
    task_id,
    task_type,
    activation_kind,
    status,
    source_session_id AS source_session_key,
    business_ref_type,
    business_ref_id,
    summary,
    reminder_text,
    dedupe_key,
    payload_json,
    activation_ingress_id,
    consumed_by,
    consumed_at,
    created_at,
    updated_at
"""


class PostgresCompletionEventRepository:
    """Durable notification handoff using agent.agent_completion_events."""

    def __init__(self, db: PostgresDatabase) -> None:
        self._db = db

    async def upsert_from_activation(
        self,
        request: SystemActivationRequest,
        *,
        ingress_id: str | None = None,
    ) -> dict[str, Any] | None:
        tenant_key = str(request.tenant_key or "").strip()
        dedupe_key = str(request.dedupe_key or "").strip()
        task_id = str(request.task_id or "").strip()
        if not tenant_key or not dedupe_key or not task_id:
            return None
        event_id = _event_id(tenant_key, dedupe_key)
        task_type = _task_type_from_activation(request.activation_kind) or str(request.activation_kind or "system_activation")
        payload = {
            **dict(request.payload_json or {}),
            "activation_kind": request.activation_kind,
            "task_id": task_id,
            "source_type": str(request.source_type),
            "source_id": request.effective_source_id,
            "source_session_key": request.source_session_key,
            "business_ref_type": request.business_ref_type,
            "business_ref_id": request.business_ref_id,
        }
        async with self._db.acquire() as conn:
            await conn.execute(
                """
                INSERT INTO agent.agent_completion_events
                    (event_id, user_id, tenant_key, session_id, source_session_id,
                     task_id, task_type, activation_kind, status,
                     business_ref_type, business_ref_id, summary, reminder_text,
                     dedupe_key, trace_id, payload_json, activation_ingress_id,
                     created_at, updated_at, deleted)
                VALUES
                    ($1, $2, $2, $3, $4,
                     $5, $6, $7, 'pending',
                     $8, $9, $10, $11,
                     $12, $13, $14::jsonb, $15,
                     now(), now(), false)
                ON CONFLICT (event_id) DO UPDATE SET
                    session_id = EXCLUDED.session_id,
                    source_session_id = EXCLUDED.source_session_id,
                    task_id = EXCLUDED.task_id,
                    task_type = EXCLUDED.task_type,
                    activation_kind = EXCLUDED.activation_kind,
                    business_ref_type = EXCLUDED.business_ref_type,
                    business_ref_id = EXCLUDED.business_ref_id,
                    summary = EXCLUDED.summary,
                    reminder_text = EXCLUDED.reminder_text,
                    trace_id = COALESCE(EXCLUDED.trace_id, agent.agent_completion_events.trace_id),
                    payload_json = EXCLUDED.payload_json,
                    activation_ingress_id = COALESCE(EXCLUDED.activation_ingress_id, agent.agent_completion_events.activation_ingress_id),
                    status = CASE
                        WHEN agent.agent_completion_events.status IN ('activated', 'provider_consumed') THEN agent.agent_completion_events.status
                        ELSE 'pending'
                    END,
                    updated_at = now(),
                    deleted = false
                """,
                event_id,
                tenant_key,
                request.session_key,
                request.source_session_key,
                task_id,
                task_type,
                request.activation_kind,
                request.business_ref_type,
                request.business_ref_id,
                request.summary,
                request.reminder_text,
                dedupe_key,
                _payload_trace_id(payload),
                json.dumps(payload, ensure_ascii=False, default=str),
                ingress_id,
            )
        return await self.find_by_dedupe(tenant_key=tenant_key, dedupe_key=dedupe_key)

    async def attach_ingress(
        self,
        *,
        tenant_key: str,
        dedupe_key: str | None,
        ingress_id: str,
    ) -> None:
        if not tenant_key or not dedupe_key or not ingress_id:
            return
        async with self._db.acquire() as conn:
            await conn.execute(
                """
                UPDATE agent.agent_completion_events
                SET activation_ingress_id = $1,
                    updated_at = now()
                WHERE user_id = $2
                  AND dedupe_key = $3
                  AND deleted = false
                """,
                ingress_id,
                tenant_key,
                dedupe_key,
            )

    async def mark_consumed_by_provider(self, *, event_id: str) -> None:
        if not event_id:
            return
        async with self._db.acquire() as conn:
            await conn.execute(
                """
                UPDATE agent.agent_completion_events
                SET status = 'provider_consumed',
                    consumed_by = 'provider',
                    consumed_at = now(),
                    updated_at = now()
                WHERE event_id = $1
                  AND status = 'pending'
                  AND deleted = false
                """,
                event_id,
            )

    async def find_by_dedupe(
        self,
        *,
        tenant_key: str,
        dedupe_key: str,
    ) -> dict[str, Any] | None:
        async with self._db.acquire() as conn:
            row = await conn.fetchrow(
                f"""
                SELECT {_SELECT_COLUMNS}
                FROM agent.agent_completion_events
                WHERE user_id = $1
                  AND dedupe_key = $2
                  AND deleted = false
                LIMIT 1
                """,
                tenant_key,
                dedupe_key,
            )
        return _dict_from_row(dict(row)) if row else None

    async def find_oldest_pending(
        self,
        *,
        tenant_key: str,
        session_key: str | None = None,
        activation_kinds: tuple[str, ...] | list[str],
    ) -> dict[str, Any] | None:
        kinds = [str(k or "").strip() for k in activation_kinds if str(k or "").strip()]
        if not tenant_key or not kinds:
            return None
        where = ["user_id = $1", "status = 'pending'", "deleted = false"]
        params: list[Any] = [tenant_key]
        if session_key:
            params.append(session_key)
            where.append(f"session_id = ${len(params)}")
        params.append(kinds)
        where.append(f"activation_kind = ANY(${len(params)}::text[])")
        async with self._db.acquire() as conn:
            row = await conn.fetchrow(
                f"""
                SELECT {_SELECT_COLUMNS}
                FROM agent.agent_completion_events
                WHERE {" AND ".join(where)}
                ORDER BY created_at ASC, updated_at ASC
                LIMIT 1
                """,
                *params,
            )
        return _dict_from_row(dict(row)) if row else None

def _event_id(tenant_key: str, dedupe_key: str) -> str:
    return hashlib.sha256(f"{tenant_key}:{dedupe_key}".encode("utf-8")).hexdigest()[:32]


def _task_type_from_activation(activation_kind: str) -> str | None:
    kind = str(activation_kind or "").strip()
    if kind.endswith("_completion"):
        return kind.removesuffix("_completion")
    if kind.endswith("_failure"):
        return kind.removesuffix("_failure")
    return None


def _payload_trace_id(payload: dict[str, Any]) -> str | None:
    value = payload.get("trace_id") or payload.get("traceId")
    text = str(value or "").strip()
    return text or None


def _dict_from_row(row: dict[str, Any]) -> dict[str, Any]:
    out = dict(row)
    payload = out.get("payload_json")
    if isinstance(payload, dict):
        out["payload"] = payload
    else:
        try:
            parsed = json.loads(payload or "{}")
        except (TypeError, json.JSONDecodeError):
            parsed = {}
        out["payload"] = parsed if isinstance(parsed, dict) else {}
    out.pop("payload_json", None)
    for key in ("created_at", "updated_at", "consumed_at"):
        value = out.get(key)
        if isinstance(value, datetime):
            out[key] = value.strftime("%Y-%m-%d %H:%M:%S")
    return out
