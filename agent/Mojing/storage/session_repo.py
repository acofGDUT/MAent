"""会话仓库 — 读写 agent.agent_sessions 与 agent.agent_messages 表。

使用 PostgreSQL agent schema 中的会话与消息表。

last_consolidated
-----------------
agent_sessions.last_consolidated_seq 是定义 LLM 工作窗口的指针：
仅 seq >= last_consolidated 的消息才会送入模型。
指针之前的消息已被提取到 agent_memory_entries，不再属于活跃上下文。
"""

from __future__ import annotations

import json
from datetime import datetime
from typing import Any

from Mojing.storage.database import Database
from Mojing.storage.postgres_database import PostgresDatabase
from simpleclaw.context.compressor import estimate_content_tokens


class SessionRepository:
    """从 PostgreSQL 读写会话消息历史。"""

    def __init__(self, db: Database | PostgresDatabase) -> None:
        self._db = db

    # ------------------------------------------------------------------
    # 加载
    # ------------------------------------------------------------------

    async def load_messages(
        self,
        tenant_key: str,
        session_key: str,
        *,
        device_scoped: bool = False,
    ) -> tuple[list[dict], int]:
        """返回该会话的 (messages, last_consolidated)。

        messages          — 按 seq ASC 排序的全部已存储消息（OpenAI 字典格式）
        last_consolidated — 来自 agent_sessions 的工作窗口起始指针
        """
        return await self._pg_load_messages(
            tenant_key,
            session_key,
            device_scoped=device_scoped,
        )
    async def _pg_load_messages(
        self,
        tenant_key: str,
        session_key: str,
        *,
        device_scoped: bool = False,
    ) -> tuple[list[dict], int]:
        async with self._db.acquire() as conn:
            if device_scoped:
                session_row = None
            else:
                session_row = await conn.fetchrow(
                    """
                    SELECT last_consolidated_seq
                    FROM agent.agent_sessions
                    WHERE user_id = $1
                      AND session_id = $2
                      AND deleted = false
                    LIMIT 1
                    """,
                    tenant_key,
                    session_key,
                )
            if device_scoped:
                rows = await conn.fetch(
                    """
                    SELECT message_json
                    FROM agent.agent_messages
                    WHERE session_id = $1
                      AND owner_user_id::text = $2
                      AND deleted = false
                    ORDER BY seq ASC
                    """,
                    session_key,
                    tenant_key,
                )
            else:
                rows = await conn.fetch(
                    """
                    SELECT message_json
                    FROM agent.agent_messages
                    WHERE user_id = $1
                      AND session_id = $2
                      AND deleted = false
                    ORDER BY seq ASC
                    """,
                    tenant_key,
                    session_key,
                )

        messages: list[dict] = []
        for row in rows:
            raw = row["message_json"]
            if not raw:
                continue
            try:
                msg = json.loads(raw) if isinstance(raw, str) else raw
                if isinstance(msg, dict):
                    messages.append(msg)
            except Exception:
                pass
        if device_scoped:
            return messages, 0
        last_consolidated = int(session_row["last_consolidated_seq"] or 0) if session_row else 0
        return messages, last_consolidated

    async def get_last_user_message_at(
        self,
        tenant_key: str,
        session_key: str,
    ) -> datetime | None:
        """返回该会话最后一条用户消息的时间（UTC），无则返回 None。

        用于判断 session 静默时长——不被后台写回/consolidation 误重置。
        复用 idx_messages_role 索引。
        """
        async with self._db.acquire() as conn:
            row = await conn.fetchrow(
                """
                SELECT MAX(created_at) AS last_user_message_at
                FROM agent.agent_messages
                WHERE user_id = $1
                  AND session_id = $2
                  AND role = 'user'
                  AND deleted = false
                """,
                tenant_key,
                session_key,
            )
        return row["last_user_message_at"] if row else None

    async def upsert_hotgo_delivery_target(
        self,
        *,
        tenant_key: str,
        session_key: str,
        external_user_id: str,
        external_session_id: str,
    ) -> tuple[int, int]:
        tenant_key = str(tenant_key or "").strip()
        session_key = str(session_key or "").strip()
        external_user_id = str(external_user_id or "").strip()
        external_session_id = str(external_session_id or "").strip()
        target = json.dumps({
            "user_id": external_user_id,
            "session_id": external_session_id,
        }, ensure_ascii=False)
        if not tenant_key or not session_key or not external_user_id or not external_session_id:
            raise ValueError("HotGo delivery target fields must be non-empty")
        async with self._db.acquire() as conn:
            await conn.execute(
                """
                INSERT INTO agent.agent_sessions
                    (session_id, user_id, tenant_key, session_type, is_primary,
                     last_consolidated_seq, metadata_json, created_at, updated_at, deleted)
                VALUES
                    ($1, $2, $2, 'main', true,
                     0, jsonb_build_object('delivery', jsonb_build_object('hotgo', $3::jsonb)),
                     now(), now(), false)
                ON CONFLICT (session_id) DO UPDATE SET
                    metadata_json = COALESCE(agent.agent_sessions.metadata_json, '{}'::jsonb)
                        || jsonb_build_object(
                            'delivery',
                            COALESCE(agent.agent_sessions.metadata_json->'delivery', '{}'::jsonb)
                                || jsonb_build_object('hotgo', $3::jsonb)
                        ),
                    updated_at = now(),
                    deleted = false
                """,
                session_key,
                tenant_key,
                target,
            )

    async def get_hotgo_delivery_target(
        self,
        *,
        tenant_key: str,
        session_key: str,
    ) -> dict[str, str] | None:
        async with self._db.acquire() as conn:
            row = await conn.fetchrow(
                """
                SELECT
                    metadata_json #>> '{delivery,hotgo,user_id}' AS external_user_id,
                    metadata_json #>> '{delivery,hotgo,session_id}' AS external_session_id
                FROM agent.agent_sessions
                WHERE user_id = $1
                  AND session_id = $2
                  AND deleted = false
                LIMIT 1
                """,
                tenant_key,
                session_key,
            )
        if row is None:
            return None
        external_user_id = str(row["external_user_id"] or "").strip()
        external_session_id = str(row["external_session_id"] or "").strip()
        if not external_user_id or not external_session_id:
            return None
        return {
            "external_user_id": external_user_id,
            "external_session_id": external_session_id,
        }

    async def commit_system_activation(
        self,
        *,
        tenant_key: str,
        session_key: str,
        seq: int,
        content: str,
        activation_kind: str,
        task_id: str,
        source_id: str,
        trace_id: str,
        dedupe_key: str,
        ingress_id: str | None = None,
    ) -> dict[str, Any]:
        """Atomically persist one activation message and consume its event."""
        content = str(content or "").strip()
        dedupe_key = str(dedupe_key or "").strip()
        if not tenant_key or not session_key or not content or not dedupe_key:
            raise ValueError("system activation message fields must be non-empty")
        seq = max(0, int(seq))
        message_id = _message_id(tenant_key, session_key, seq)
        message = {
            "role": "assistant",
            "content": content,
            "metadata": {
                "entrypoint": "system_activation",
                "activation_kind": activation_kind,
                "task_id": task_id,
                "source_id": source_id,
                "dedupe_key": dedupe_key,
            },
        }
        message_json = json.dumps(message, ensure_ascii=False, default=str)
        persisted: dict[str, Any]

        async with self._db.acquire() as conn:
            async with conn.transaction():
                await conn.execute(
                    """
                    INSERT INTO agent.agent_sessions
                        (session_id, user_id, tenant_key, session_type, is_primary,
                         last_consolidated_seq, created_at, updated_at, deleted)
                    VALUES ($1, $2, $2, 'main', true, 0, now(), now(), false)
                    ON CONFLICT (session_id) DO UPDATE SET
                        updated_at = now(),
                        deleted = false
                    """,
                    session_key,
                    tenant_key,
                )
                await conn.execute(
                    "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))",
                    f"system_activation:{tenant_key}:{dedupe_key}",
                )
                existing = await conn.fetchrow(
                    """
                    SELECT message_id, seq, text_content
                    FROM agent.agent_messages
                    WHERE user_id = $1
                      AND session_id = $2
                      AND message_type = 'system_activation'
                      AND message_json->'metadata'->>'dedupe_key' = $3
                      AND deleted = false
                    ORDER BY seq ASC
                    LIMIT 1
                    """,
                    tenant_key,
                    session_key,
                    dedupe_key,
                )
                if existing is not None:
                    persisted = {
                        "message_id": str(existing["message_id"]),
                        "seq": int(existing["seq"]),
                        "content": str(existing["text_content"] or content),
                        "created": False,
                    }
                else:
                    inserted = await conn.fetchrow(
                        """
                        INSERT INTO agent.agent_messages
                            (message_id, user_id, tenant_key, session_id, seq,
                             role, message_type, source_type, source_id,
                             activation_kind, runtime_task_id, text_content,
                             content_json, message_json, tokens_estimate,
                             visible_to_user, trace_id, created_at, updated_at, deleted)
                        VALUES
                            ($1, $2, $2, $3, $4,
                             'assistant', 'system_activation', 'system', $5,
                             $6, $7, $8,
                             $9::jsonb, $9::jsonb, $10,
                             true, $11, now(), now(), false)
                        ON CONFLICT (session_id, seq) DO NOTHING
                        RETURNING message_id
                        """,
                        message_id,
                        tenant_key,
                        session_key,
                        seq,
                        source_id or None,
                        activation_kind,
                        task_id or None,
                        content,
                        message_json,
                        _estimate_message_tokens(message),
                        trace_id or None,
                    )
                    if inserted is None:
                        raise RuntimeError(
                            f"activation message sequence conflict: session={session_key} seq={seq}"
                        )
                    persisted = {
                        "message_id": message_id,
                        "seq": seq,
                        "content": content,
                        "created": True,
                    }

                await conn.execute(
                    """
                    UPDATE agent.agent_completion_events
                    SET status = 'activated',
                        consumed_by = 'system_activation',
                        consumed_at = now(),
                        activation_ingress_id = COALESCE($1, activation_ingress_id),
                        updated_at = now()
                    WHERE user_id = $2
                      AND dedupe_key = $3
                      AND status = 'pending'
                      AND deleted = false
                    """,
                    ingress_id,
                    tenant_key,
                    dedupe_key,
                )
        return persisted

    async def append_messages(
        self,
        tenant_key: str,
        session_key: str,
        new_messages: list[dict],
        start_seq: int,
        last_consolidated: int = 0,
        owner_user_id: str | None = None,
        binding_id: str | None = None,
    ) -> None:
        """仅追加本轮新产生的消息。

        对于长会话比全量保存更高效。
        last_consolidated 同步写入 agent_sessions，确保指针持久化。
        """
        if not new_messages:
            return start_seq, 0

        return await self._pg_append_messages(
            tenant_key=tenant_key,
            session_key=session_key,
            new_messages=new_messages,
            start_seq=start_seq,
            last_consolidated=last_consolidated,
            owner_user_id=owner_user_id,
            binding_id=binding_id,
        )

    async def messages_persisted(
        self,
        *,
        tenant_key: str,
        session_key: str,
        start_seq: int,
        message_count: int,
    ) -> bool:
        """Confirm that every message expected for a turn was actually inserted.

        ``agent_messages`` currently ignores ``(session_id, seq)`` conflicts.
        Checking deterministic message ids prevents such a conflict from being
        mistaken for a successful durable turn.
        """
        if message_count <= 0:
            return False
        expected_ids = [
            _message_id(tenant_key, session_key, start_seq + offset)
            for offset in range(message_count)
        ]
        async with self._db.acquire() as conn:
            row = await conn.fetchrow(
                """
                SELECT count(1) AS persisted_count
                FROM agent.agent_messages
                WHERE session_id = $1
                  AND message_id = ANY($2::text[])
                  AND deleted = false
                """,
                session_key,
                expected_ids,
            )
        return int(row["persisted_count"] or 0) == len(expected_ids)
    async def _pg_append_messages(
        self,
        *,
        tenant_key: str,
        session_key: str,
        new_messages: list[dict],
        start_seq: int,
        last_consolidated: int,
        owner_user_id: str | None,
        binding_id: str | None,
    ) -> tuple[int, int]:
        async with self._db.acquire() as conn:
            async with conn.transaction():
                await conn.execute(
                    """
                    INSERT INTO agent.agent_sessions
                        (session_id, user_id, tenant_key, session_type, is_primary,
                         last_consolidated_seq, created_at, updated_at, deleted)
                    VALUES
                        ($1, $2, $2, 'main', false, $3, now(), now(), false)
                    ON CONFLICT (session_id) DO UPDATE SET
                        last_consolidated_seq = EXCLUDED.last_consolidated_seq,
                        updated_at = now(),
                        deleted = false
                    """,
                    session_key,
                    tenant_key,
                    int(last_consolidated or 0),
                )

                actual_start_seq = int(start_seq)
                if owner_user_id:
                    await conn.execute(
                        "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))",
                        f"hardware_messages:{session_key}",
                    )
                    row = await conn.fetchrow(
                        "SELECT COALESCE(max(seq) + 1, 0) AS next_seq FROM agent.agent_messages WHERE session_id = $1",
                        session_key,
                    )
                    actual_start_seq = int(row["next_seq"] or 0)

                for i, msg in enumerate(new_messages):
                    seq = int(actual_start_seq + i)
                    role = str(msg.get("role") or "")
                    tool_call_id = msg.get("tool_call_id")
                    tool_name = None
                    tool_calls = msg.get("tool_calls") or []
                    if tool_calls:
                        fn = (tool_calls[0].get("function") or {})
                        tool_name = fn.get("name")
                    msg_json = json.dumps(msg, ensure_ascii=False)
                    tokens_estimate = _estimate_message_tokens(msg)
                    message_id = _message_id(tenant_key, session_key, seq)
                    await conn.execute(
                        """
                        INSERT INTO agent.agent_messages
                            (message_id, user_id, tenant_key, session_id, seq,
                             role, message_type, source_type, tool_call_id, tool_name,
                             text_content, content_json, message_json, tokens_estimate,
                             visible_to_user, owner_user_id, binding_id,
                             created_at, updated_at, deleted)
                        VALUES
                            ($1, $2, $2, $3, $4,
                             $5, $6, $7, $8, $9,
                             $10, $11::jsonb, $11::jsonb, $12,
                             true, $13::uuid, $14::uuid, now(), now(), false)
                        ON CONFLICT (session_id, seq) DO NOTHING
                        """,
                        message_id,
                        tenant_key,
                        session_key,
                        seq,
                        role,
                        _message_type(msg),
                        _source_type(msg),
                        tool_call_id,
                        tool_name,
                        _text_content(msg),
                        msg_json,
                        tokens_estimate,
                        owner_user_id or None,
                        binding_id or None,
                    )
                return actual_start_seq, len(new_messages)

    # ------------------------------------------------------------------
    # 更新 consolidated 指针（冷路径压缩后调用）
    # ------------------------------------------------------------------

    async def update_consolidated(
        self,
        tenant_key: str,
        session_key: str,
        last_consolidated: int,
    ) -> None:
        """冷路径压缩后推进工作窗口指针。

        当记忆被提取、旧消息被淘汰时，仅需执行此写操作——不从数据库删除任何消息。
        """
        async with self._db.acquire() as conn:
            await conn.execute(
                """
                UPDATE agent.agent_sessions
                SET last_consolidated_seq = $1,
                    updated_at = now()
                WHERE user_id = $2
                  AND session_id = $3
                  AND deleted = false
                """,
                int(last_consolidated or 0),
                tenant_key,
                session_key,
            )
def _estimate_message_tokens(msg: dict[str, Any]) -> int:
    total = estimate_content_tokens(msg.get("content") or "")
    for tc in msg.get("tool_calls") or []:
        fn = tc.get("function") or {}
        total += estimate_content_tokens(fn.get("arguments") or "")
    return max(total, 1)


def _message_id(tenant_key: str, session_key: str, seq: int) -> str:
    return f"{tenant_key}:{session_key}:{seq}"


def _message_type(msg: dict[str, Any]) -> str:
    role = str(msg.get("role") or "").strip()
    if role == "tool":
        return "tool_result"
    if role == "assistant":
        return "assistant_reply"
    if role == "user":
        return "user_message"
    if role == "system":
        return "system"
    return role or "message"


_FIRST_TOKEN_CONTEXT_PREFIX = "【已发送给用户的第一气泡，可以延续这条消息继续输出】"


def _source_type(msg: dict[str, Any]) -> str | None:
    role = str(msg.get("role") or "").strip()
    if role == "user":
        return "app"
    if role == "tool":
        return "tool"
    if role == "assistant":
        return "agent"
    if role == "system":
        return "system"
    return None


def _text_content(msg: dict[str, Any]) -> str | None:
    content = msg.get("content")
    if isinstance(content, str):
        text = content.strip()
        if str(msg.get("role") or "").strip() == "assistant" and text.startswith(_FIRST_TOKEN_CONTEXT_PREFIX):
            # First-token opener is a hidden LLM-only context marker. Persist only
            # the user-visible opener text, never the internal control prefix.
            text = text.removeprefix(_FIRST_TOKEN_CONTEXT_PREFIX).lstrip()
        return text or None
    return None
