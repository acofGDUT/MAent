"""PostgreSQL persistence for governed subagent runs and artifacts."""

from __future__ import annotations

import json
from datetime import UTC, datetime
from typing import Any

from simpleclaw.subagent.runtime import (
    SubagentArtifact,
    SubagentRunRequest,
    SubagentRunResult,
    SubagentRunStatus,
    now_ms,
)
from Mojing.storage.database import Database


class SubagentRuntimeRepository:
    """Persist subagent runtime governance records."""

    def __init__(self, db: Database) -> None:
        self._db = db

    async def create_run(
        self,
        request: SubagentRunRequest,
        *,
        runtime_task_id: str | None = None,
    ) -> None:
        input_json = {
            "tenant_key": request.tenant_key,
            "session_key": request.session_key,
            "run_mode": request.run_mode,
            "owner_type": request.owner_type,
            "owner_id": request.owner_id,
            "runtime_task_id": runtime_task_id,
            "objective": request.objective,
            "input_refs": request.input_refs,
            "payload": request.payload,
            "permission_profile": request.permission_profile,
            "expected_artifacts": request.expected_artifacts,
            "dedupe_key": request.effective_dedupe_key,
        }
        async with self._db.acquire() as conn:
            await conn.execute(
                """
                INSERT INTO agent.agent_subagent_runs
                    (run_id, user_id, session_id, parent_task_id, subagent_name,
                     status, input_json, output_summary, output_json, last_error,
                     trace_id, created_at, updated_at, completed_at, deleted)
                VALUES
                    ($1, $2, $3, $4, $5,
                     $6, $7::jsonb, NULL, '{}'::jsonb, NULL,
                     $8, $9, $9, NULL, false)
                ON CONFLICT (run_id) DO UPDATE SET
                    status = EXCLUDED.status,
                    parent_task_id = COALESCE(EXCLUDED.parent_task_id, agent.agent_subagent_runs.parent_task_id),
                    input_json = agent.agent_subagent_runs.input_json || EXCLUDED.input_json,
                    updated_at = EXCLUDED.updated_at,
                    deleted = false
                """,
                request.run_id,
                request.tenant_key,
                request.session_key,
                runtime_task_id,
                request.subagent_name,
                request.status,
                _json_or_none(input_json) or "{}",
                request.trace_id,
                _dt_pg(request.created_at_ms),
            )
    async def mark_run_status(
        self,
        run_id: str,
        status: SubagentRunStatus,
        *,
        summary: str | None = None,
        last_error: str | None = None,
        metadata: dict[str, Any] | None = None,
    ) -> None:
        run_id = str(run_id or "").strip()
        if not run_id:
            return
        completed_at = _dt_pg(now_ms()) if status in {"completed", "failed", "skipped", "cancelled", "superseded"} else None
        output_json = await self._pg_output_json(run_id)
        if status == "running":
            output_json.setdefault("started_at", datetime.fromtimestamp(now_ms() / 1000, tz=UTC).isoformat())
        if summary is not None:
            output_json["summary"] = summary
        if metadata is not None:
            output_json["metadata"] = metadata
        async with self._db.acquire() as conn:
            await conn.execute(
                """
                UPDATE agent.agent_subagent_runs
                SET status=$1,
                    output_summary=COALESCE($2, output_summary),
                    output_json=$3::jsonb,
                    last_error=COALESCE($4, last_error),
                    updated_at=now(),
                    completed_at=COALESCE($5, completed_at)
                WHERE run_id=$6 AND deleted=false
                """,
                status,
                summary,
                _json_or_none(output_json) or "{}",
                last_error,
                completed_at,
                run_id,
            )
    async def complete_run(self, result: SubagentRunResult) -> None:
        status = result.status
        summary = result.summary
        metadata = dict(result.metadata or {})
        if result.read_refs:
            metadata["read_refs"] = result.read_refs
        if result.write_refs:
            metadata["write_refs"] = result.write_refs
        if result.tool_invocations:
            metadata["tool_invocations"] = result.tool_invocations
        if result.side_effects:
            metadata["side_effects"] = result.side_effects
        output_json = await self._pg_output_json(result.run_id)
        output_json.update({
            "summary": summary,
            "reply_text": result.reply_text or None,
            "metadata": metadata,
        })
        async with self._db.acquire() as conn:
            await conn.execute(
                """
                UPDATE agent.agent_subagent_runs
                SET status=$1,
                    output_summary=$2,
                    output_json=$3::jsonb,
                    last_error=$4,
                    completed_at=$5,
                    updated_at=now()
                WHERE run_id=$6 AND deleted=false
                """,
                status,
                summary,
                _json_or_none(output_json) or "{}",
                result.last_error,
                _dt_pg(result.completed_at_ms),
                result.run_id,
            )
        if result.artifacts:
            await self.save_artifacts(result.artifacts)
    async def save_artifacts(self, artifacts: list[SubagentArtifact]) -> None:
        if not artifacts:
            return
        async with self._db.acquire() as conn:
            for artifact in artifacts:
                metadata = dict(artifact.metadata or {})
                tenant_key = str(metadata.get("tenant_key") or "")
                content_json = {
                    "status": artifact.status,
                    "owner_type": artifact.owner_type,
                    "owner_id": artifact.owner_id,
                    "artifact_key": artifact.key,
                    "source_refs": artifact.source_refs,
                    "metadata": metadata,
                }
                await conn.execute(
                    """
                    INSERT INTO agent.agent_subagent_artifacts
                        (artifact_id, run_id, user_id, artifact_type, title,
                         content_text, content_json, object_ref,
                         created_at, updated_at, deleted)
                    VALUES
                        ($1, $2, $3, $4, $5,
                         $6, $7::jsonb, $8,
                         $9, $10, false)
                    ON CONFLICT (artifact_id) DO UPDATE SET
                        content_text=EXCLUDED.content_text,
                        content_json=EXCLUDED.content_json,
                        object_ref=EXCLUDED.object_ref,
                        updated_at=EXCLUDED.updated_at,
                        deleted=false
                    """,
                    artifact.artifact_id,
                    artifact.run_id,
                    tenant_key,
                    artifact.artifact_type,
                    artifact.key,
                    artifact.content,
                    _json_or_none(content_json) or "{}",
                    metadata.get("object_ref"),
                    _dt_pg(artifact.created_at_ms),
                    _dt_pg(artifact.updated_at_ms),
                )
    async def _pg_output_json(self, run_id: str) -> dict[str, Any]:
        async with self._db.acquire() as conn:
            row = await conn.fetchrow(
                """
                SELECT output_json
                FROM agent.agent_subagent_runs
                WHERE run_id=$1 AND deleted=false
                LIMIT 1
                """,
                run_id,
            )
        if not row:
            return {}
        value = row["output_json"]
        if isinstance(value, dict):
            return value
        if isinstance(value, str):
            try:
                parsed = json.loads(value)
                return parsed if isinstance(parsed, dict) else {}
            except json.JSONDecodeError:
                return {}
        return {}


def _json_or_none(value: Any) -> str | None:
    if value is None:
        return None
    return json.dumps(value, ensure_ascii=False, default=str)


def _dt(ms: int | None) -> datetime | None:
    if not ms:
        return None
    return datetime.fromtimestamp(ms / 1000, tz=UTC).replace(tzinfo=None)


def _dt_pg(ms: int | None) -> datetime | None:
    if not ms:
        return None
    return datetime.fromtimestamp(ms / 1000, tz=UTC)
