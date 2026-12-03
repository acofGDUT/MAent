"""/admin/lab Memory 监控面板的 PostgreSQL 查询函数。"""

from __future__ import annotations

import json
from typing import Any


def _format_dt(value: Any) -> str:
    if value is None:
        return ""
    if hasattr(value, "strftime"):
        return value.strftime("%Y-%m-%d %H:%M:%S")
    return str(value)


def _parse_json(value: Any) -> dict[str, Any]:
    if isinstance(value, dict):
        return value
    if isinstance(value, str):
        try:
            parsed = json.loads(value)
            return parsed if isinstance(parsed, dict) else {}
        except (TypeError, ValueError):
            return {}
    return {}


async def memory_entries(db: Any, tenant_key: str) -> list[dict[str, Any]]:
    async with db.acquire() as conn:
        rows = await conn.fetch(
            """
            SELECT topic, description, content, source, memory_type,
                   created_at, updated_at
              FROM agent.agent_memory_entries
             WHERE user_id = $1
               AND deleted = false
             ORDER BY source, topic
            """,
            tenant_key,
        )
    return [
        {
            "topic": str(row["topic"] or ""),
            "description": str(row["description"] or ""),
            "content": str(row["content"] or ""),
            "source": str(row["source"] or ""),
            "memory_type": str(row["memory_type"] or "chitchat"),
            "is_skin": str(row["memory_type"] or "").strip() == "skin",
            "created_at": _format_dt(row["created_at"]),
            "updated_at": _format_dt(row["updated_at"]),
        }
        for row in rows
    ]


async def memory_ledgers(db: Any, tenant_key: str) -> list[dict[str, Any]]:
    async with db.acquire() as conn:
        rows = await conn.fetch(
            """
            SELECT ledger_id, status, dream_status, metadata_json, created_at
              FROM agent.agent_memory_ledgers
             WHERE user_id = $1
               AND deleted = false
             ORDER BY created_at ASC
            """,
            tenant_key,
        )
    out: list[dict[str, Any]] = []
    for row in rows:
        metadata = _parse_json(row["metadata_json"])
        out.append({
            "ledger_id": str(row["ledger_id"] or ""),
            "status": str(row["status"] or ""),
            "dream_status": str(row["dream_status"] or ""),
            "guardrail": metadata.get("guardrail"),
            "created_at": _format_dt(row["created_at"]),
        })
    return out


async def dream_artifacts(db: Any, tenant_key: str) -> list[dict[str, Any]]:
    async with db.acquire() as conn:
        rows = await conn.fetch(
            """
            SELECT title, content_json, content_text, created_at
              FROM agent.agent_subagent_artifacts
             WHERE user_id = $1
               AND deleted = false
               AND COALESCE(title, content_json->>'artifact_key', '') LIKE 'memory-ledger:%'
             ORDER BY created_at ASC
            """,
            tenant_key,
        )
    out: list[dict[str, Any]] = []
    for row in rows:
        content_json = _parse_json(row["content_json"])
        artifact_key = str(row["title"] or content_json.get("artifact_key") or "")
        status = str(content_json.get("status") or "")
        out.append({
            "artifact_key": artifact_key,
            "status": status,
            "applied": status == "applied",
            "content": str(row["content_text"] or ""),
            "created_at": _format_dt(row["created_at"]),
        })
    return out


async def memory_snapshot(container: Any, tenant_key: str) -> dict[str, Any]:
    """组合快照：记忆条目 + ledgers + dream artifacts + USER.md。"""
    user_doc = await container.doc_repo.get(tenant_key, "USER.md")
    return {
        "entries": await memory_entries(container.db, tenant_key),
        "ledgers": await memory_ledgers(container.db, tenant_key),
        "artifacts": await dream_artifacts(container.db, tenant_key),
        "user_doc": user_doc or "",
    }
