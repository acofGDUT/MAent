"""DocumentRepository — 从 agent.agent_documents 读取按用户存储的文档。

表结构关键字段：
  user_id, document_type (e.g. "user"), document_name (e.g. "USER.md"), content_markdown
  唯一键：(user_id, document_type, document_name)

doc_name → doc_type 映射：
  USER.md      → user
  SOUL.md      → soul
  其他          → doc
"""

from __future__ import annotations

import contextvars
import hashlib
import json
from contextlib import contextmanager
from dataclasses import dataclass
from datetime import UTC, datetime
from typing import Any

from loguru import logger

from Mojing.storage.database import Database

_DOC_TYPE_MAP = {
    "USER.md":       "user",
    "SOUL.md":       "soul",
    "SKIN_DIARY_TODO.md": "skin_diary_todo",
}


def _doc_type(doc_name: str) -> str:
    return _DOC_TYPE_MAP.get(doc_name, "doc")


@dataclass(slots=True)
class DocumentWriteContext:
    """Lightweight provenance for document side effects."""

    change_source: str | None = None
    source_task_id: str | None = None
    session_key: str | None = None
    trace_id: str | None = None
    message_seq_start: int | None = None
    message_seq_end: int | None = None
    change_summary: str | None = None
    operator_id: str | None = None


_DOCUMENT_WRITE_CONTEXT: contextvars.ContextVar[DocumentWriteContext | None] = (
    contextvars.ContextVar("mojing_document_write_context", default=None)
)


@contextmanager
def document_write_context(
    *,
    change_source: str | None = None,
    source_task_id: str | None = None,
    session_key: str | None = None,
    trace_id: str | None = None,
    message_seq_start: int | None = None,
    message_seq_end: int | None = None,
    change_summary: str | None = None,
    operator_id: str | None = None,
):
    """Attach provenance to all document writes in the current async context."""

    token = _DOCUMENT_WRITE_CONTEXT.set(DocumentWriteContext(
        change_source=change_source,
        source_task_id=source_task_id,
        session_key=session_key,
        trace_id=trace_id,
        message_seq_start=message_seq_start,
        message_seq_end=message_seq_end,
        change_summary=change_summary,
        operator_id=operator_id,
    ))
    try:
        yield
    finally:
        _DOCUMENT_WRITE_CONTEXT.reset(token)


class DocumentRepository:
    """对 agent.agent_documents 的轻量读写封装层。"""

    def __init__(self, db: Database) -> None:
        self._db = db

    async def get(self, tenant_key: str, doc_name: str) -> str | None:
        """返回文档内容，若文档不存在则返回 None。"""
        async with self._db.acquire() as conn:
            row = await conn.fetchrow(
                """
                SELECT content_markdown
                FROM agent.agent_documents
                WHERE user_id = $1
                  AND document_name = $2
                  AND deleted = false
                ORDER BY updated_at DESC
                LIMIT 1
                """,
                tenant_key,
                doc_name,
            )
        return row["content_markdown"] if row else None
    async def get_metadata(self, tenant_key: str, doc_name: str) -> dict[str, Any] | None:
        """Return lightweight document metadata without loading large content."""
        async with self._db.acquire() as conn:
            row = await conn.fetchrow(
                """
                SELECT metadata_json, updated_at, created_at
                FROM agent.agent_documents
                WHERE user_id = $1
                  AND document_name = $2
                  AND deleted = false
                ORDER BY updated_at DESC
                LIMIT 1
                """,
                tenant_key,
                doc_name,
            )
        if row is None:
            return None
        metadata = _parse_json(row["metadata_json"])
        item = {
            "content_hash": metadata.get("content_hash"),
            "updated_at": row["updated_at"],
            "created_at": row["created_at"],
        }
        return _format_datetime_fields(item, ("updated_at", "created_at"))
    async def list_versions_by_source_tasks(
        self,
        *,
        tenant_key: str,
        source_task_ids: list[str] | tuple[str, ...],
        limit: int = 20,
    ) -> list[dict[str, Any]]:
        """Return document versions produced by known runtime task ids."""
        tenant_key = str(tenant_key or "").strip()
        task_ids = [str(task_id or "").strip() for task_id in source_task_ids if str(task_id or "").strip()]
        if not tenant_key or not task_ids:
            return []
        task_ids = task_ids[:50]
        limit = max(1, min(int(limit or 20), 100))
        async with self._db.acquire() as conn:
            rows = await conn.fetch(
                """
                SELECT version_id, document_id AS doc_id, COALESCE(tenant_key, user_id) AS tenant_key,
                       doc_type, doc_name, version AS version_no, content_hash,
                       change_summary, change_source, source_task_id,
                       session_id AS session_key, trace_id, message_seq_start,
                       message_seq_end, operator_id, created_at
                FROM agent.agent_document_versions
                WHERE user_id = $1
                  AND source_task_id = ANY($2::text[])
                  AND deleted = false
                ORDER BY created_at DESC, version DESC
                LIMIT $3
                """,
                tenant_key,
                task_ids,
                limit,
            )
        return [_format_version_row(dict(row)) for row in rows]
    async def list_recent_versions_for_session(
        self,
        *,
        tenant_key: str,
        session_key: str,
        limit: int = 10,
    ) -> list[dict[str, Any]]:
        """Return recent document versions associated with one session."""
        tenant_key = str(tenant_key or "").strip()
        session_key = str(session_key or "").strip()
        if not tenant_key or not session_key:
            return []
        limit = max(1, min(int(limit or 10), 50))
        async with self._db.acquire() as conn:
            rows = await conn.fetch(
                """
                SELECT version_id, document_id AS doc_id, COALESCE(tenant_key, user_id) AS tenant_key,
                       doc_type, doc_name, version AS version_no, content_hash,
                       change_summary, change_source, source_task_id,
                       session_id AS session_key, trace_id, message_seq_start,
                       message_seq_end, operator_id, created_at
                FROM agent.agent_document_versions
                WHERE user_id = $1
                  AND session_id = $2
                  AND deleted = false
                ORDER BY created_at DESC, version DESC
                LIMIT $3
                """,
                tenant_key,
                session_key,
                limit,
            )
        return [_format_version_row(dict(row)) for row in rows]
    async def set(
        self,
        tenant_key: str,
        doc_name: str,
        content: str,
        *,
        change_source: str | None = None,
        source_task_id: str | None = None,
        session_key: str | None = None,
        trace_id: str | None = None,
        message_seq_start: int | None = None,
        message_seq_end: int | None = None,
        change_summary: str | None = None,
        operator_id: str | None = None,
    ) -> None:
        """插入或更新一条文档记录（由后处理写入器调用）。"""
        now = datetime.now(UTC).strftime("%Y-%m-%d %H:%M:%S")
        doc_type = _doc_type(doc_name)
        content_hash = hashlib.md5(content.encode("utf-8")).hexdigest()
        ctx = _DOCUMENT_WRITE_CONTEXT.get()
        meta = DocumentWriteContext(
            change_source=change_source or (ctx.change_source if ctx else None) or "document_repo",
            source_task_id=source_task_id or (ctx.source_task_id if ctx else None),
            session_key=session_key or (ctx.session_key if ctx else None),
            trace_id=trace_id or (ctx.trace_id if ctx else None),
            message_seq_start=message_seq_start if message_seq_start is not None else (ctx.message_seq_start if ctx else None),
            message_seq_end=message_seq_end if message_seq_end is not None else (ctx.message_seq_end if ctx else None),
            change_summary=change_summary or (ctx.change_summary if ctx else None),
            operator_id=operator_id or (ctx.operator_id if ctx else None) or "agent",
        )

        await self._pg_set(
            tenant_key=tenant_key,
            doc_name=doc_name,
            doc_type=doc_type,
            content=content,
            content_hash=content_hash,
            meta=meta,
        )
    async def _pg_set(
        self,
        *,
        tenant_key: str,
        doc_name: str,
        doc_type: str,
        content: str,
        content_hash: str,
        meta: DocumentWriteContext,
    ) -> None:
        document_id = _document_id(tenant_key, doc_type, doc_name)
        metadata = {
            "content_hash": content_hash,
            "format": "markdown",
            "change_source": _trim(meta.change_source, 64),
            "session_key": _trim(meta.session_key, 256),
            "message_seq_start": meta.message_seq_start,
            "message_seq_end": meta.message_seq_end,
            "operator_id": _trim(meta.operator_id, 255),
        }
        async with self._db.acquire() as conn:
            async with conn.transaction():
                row = await conn.fetchrow(
                    """
                    SELECT version, metadata_json
                    FROM agent.agent_documents
                    WHERE document_id = $1 AND deleted = false
                    LIMIT 1
                    """,
                    document_id,
                )
                if row and _parse_json(row["metadata_json"]).get("content_hash") == content_hash:
                    return
                next_version = int(row["version"] or 0) + 1 if row else 1
                await conn.execute(
                    """
                    INSERT INTO agent.agent_documents
                        (document_id, user_id, tenant_key, document_type, document_name,
                         content_markdown, content_json, version, source_task_id,
                         metadata_json, created_at, updated_at, deleted)
                    VALUES
                        ($1, $2, $2, $3, $4,
                         $5, '{}'::jsonb, $6, $7,
                         $8::jsonb, now(), now(), false)
                    ON CONFLICT (document_id) DO UPDATE SET
                        content_markdown = EXCLUDED.content_markdown,
                        version = EXCLUDED.version,
                        source_task_id = EXCLUDED.source_task_id,
                        metadata_json = EXCLUDED.metadata_json,
                        updated_at = now(),
                        deleted = false
                    """,
                    document_id,
                    tenant_key,
                    doc_type,
                    doc_name,
                    content,
                    next_version,
                    _trim(meta.source_task_id, 64),
                    json.dumps(metadata, ensure_ascii=False, default=str),
                )
                await conn.execute(
                    """
                    INSERT INTO agent.agent_document_versions
                        (version_id, document_id, user_id, tenant_key, doc_type, doc_name,
                         version, content_markdown, content_hash, change_summary,
                         change_source, source_task_id, session_id, trace_id,
                         message_seq_start, message_seq_end, operator_id,
                         created_at, updated_at, deleted)
                    VALUES
                        ($1, $2, $3, $3, $4, $5,
                         $6, $7, $8, $9,
                         $10, $11, $12, $13,
                         $14, $15, $16,
                         now(), now(), false)
                    ON CONFLICT (version_id) DO NOTHING
                    """,
                    f"{document_id}:{next_version}",
                    document_id,
                    tenant_key,
                    doc_type,
                    doc_name,
                    next_version,
                    content,
                    content_hash,
                    _trim(meta.change_summary, 512),
                    _trim(meta.change_source, 64),
                    _trim(meta.source_task_id, 64),
                    _trim(meta.session_key, 256),
                    _trim(meta.trace_id, 64),
                    meta.message_seq_start,
                    meta.message_seq_end,
                    _trim(meta.operator_id, 255),
                )


def _trim(value: str | None, limit: int) -> str | None:
    if value is None:
        return None
    text = str(value).strip()
    return text[:limit] if text else None


def _format_version_row(row: dict[str, Any]) -> dict[str, Any]:
    for key in ("created_at",):
        value = row.get(key)
        if isinstance(value, datetime):
            row[key] = value.strftime("%Y-%m-%d %H:%M:%S")
    return row


def _document_id(tenant_key: str, doc_type: str, doc_name: str) -> str:
    return hashlib.sha256(f"{tenant_key}:{doc_type}:{doc_name}".encode("utf-8")).hexdigest()[:32]


def _parse_json(value: Any) -> dict[str, Any]:
    if isinstance(value, dict):
        return value
    try:
        parsed = json.loads(value or "{}")
    except (TypeError, json.JSONDecodeError):
        return {}
    return parsed if isinstance(parsed, dict) else {}


def _format_datetime_fields(item: dict[str, Any], keys: tuple[str, ...]) -> dict[str, Any]:
    for key in keys:
        value = item.get(key)
        if isinstance(value, datetime):
            item[key] = value.strftime("%Y-%m-%d %H:%M:%S")
    return item
