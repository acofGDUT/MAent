"""PostgreSQL-backed DreamStore using subagent runtime governance tables."""

from __future__ import annotations

import json
from datetime import UTC, datetime
from typing import Any

from simpleclaw.dream.protocol import (
    DreamArtifact,
    DreamCandidate,
    DreamJob,
    DreamStatus,
    now_ms,
)
from simpleclaw.dream.store import DreamStore
from Mojing.storage.database import Database


class DreamRepository(DreamStore):
    """Persist dream candidates, jobs, and artifacts in subagent runtime tables."""

    def __init__(self, db: Database) -> None:
        self._db = db

    async def save_candidate(self, candidate: DreamCandidate) -> None:
        metadata = {
            "kind": "dream_candidate",
            "scope_key": candidate.scope_key,
            "dedupe_key": candidate.dedupe_key,
            "trigger": candidate.trigger,
            "namespace": candidate.namespace,
            "source_id": candidate.source_id,
            "input_cursor": candidate.input_cursor,
        }
        await self._upsert_run(
            run_id=candidate.candidate_id,
            tenant_key=candidate.tenant_key,
            session_key=candidate.session_key or "",
            status="candidate",
            owner_type=_owner_type(candidate.source_id),
            owner_id=candidate.source_id,
            runtime_task_id=None,
            trace_id=None,
            objective=candidate.reason,
            input_refs=_input_refs(candidate.source_id, candidate.input_cursor),
            payload=candidate.payload,
            metadata=metadata,
            created_at_ms=candidate.created_at_ms,
        )

    async def update_candidate_status(
        self,
        candidate_id: str,
        status: DreamStatus,
        *,
        updated_at_ms: int | None = None,
    ) -> None:
        await self._update_run_status(
            candidate_id,
            _run_status(status),
            updated_at_ms=updated_at_ms,
        )

    async def save_job(self, job: DreamJob) -> None:
        metadata = {
            "kind": "dream_job",
            "candidate_id": job.candidate_id,
            "scope_key": job.scope_key,
            "trigger": job.trigger,
            "namespace": job.namespace,
            "source_id": job.source_id,
            "input_cursor": job.input_cursor,
        }
        await self._upsert_run(
            run_id=job.job_id,
            tenant_key=job.tenant_key,
            session_key=job.session_key or "",
            status=_run_status(job.status),
            owner_type=_owner_type(job.source_id),
            owner_id=job.source_id or job.candidate_id,
            runtime_task_id=job.job_id,
            trace_id=job.trace_id,
            objective=job.reason,
            input_refs=_input_refs(job.source_id, job.input_cursor),
            payload=job.payload,
            metadata=metadata,
            created_at_ms=job.admitted_at_ms,
        )

    async def get_job(self, job_id: str) -> DreamJob | None:
        row = await self._get_run(job_id)
        if row is None:
            return None
        metadata = _decode_json(row.get("metadata_json")) or {}
        payload = _decode_json(row.get("payload_json")) or {}
        return DreamJob(
            tenant_key=str(row.get("tenant_key") or ""),
            session_key=str(row.get("session_key") or "") or None,
            namespace=str(metadata.get("namespace") or "default"),
            trigger=str(metadata.get("trigger") or payload.get("trigger") or "manual"),  # type: ignore[arg-type]
            reason=str(row.get("objective") or "dream task"),
            candidate_id=str(metadata.get("candidate_id") or row.get("run_id") or ""),
            source_id=metadata.get("source_id"),
            input_cursor=metadata.get("input_cursor"),
            payload=dict(payload),
            status=_dream_status(str(row.get("status") or "")),
            job_id=str(row.get("run_id") or ""),
            trace_id=str(row.get("trace_id") or ""),
            admitted_at_ms=_ms(row.get("created_at")) or now_ms(),
            queued_at_ms=_ms(row.get("started_at")) if _dream_status(str(row.get("status") or "")) == "queued" else None,
            started_at_ms=_ms(row.get("started_at")),
            completed_at_ms=_ms(row.get("completed_at")),
            last_error=row.get("last_error"),
        )

    async def update_job_status(
        self,
        job_id: str,
        status: DreamStatus,
        *,
        last_error: str | None = None,
        queued_at_ms: int | None = None,
        started_at_ms: int | None = None,
        completed_at_ms: int | None = None,
    ) -> None:
        await self._update_run_status(
            job_id,
            _run_status(status),
            last_error=last_error,
            queued_at_ms=queued_at_ms,
            started_at_ms=started_at_ms,
            completed_at_ms=completed_at_ms,
        )

    async def save_artifacts(self, artifacts: list[DreamArtifact]) -> None:
        if not artifacts:
            return
        run_rows: dict[str, dict[str, Any]] = {}
        for artifact in artifacts:
            if artifact.job_id not in run_rows:
                run_rows[artifact.job_id] = await self._get_run(artifact.job_id) or {}
        async with self._db.acquire() as conn:
            for artifact in artifacts:
                run = run_rows.get(artifact.job_id) or {}
                tenant_key = str((run or {}).get("tenant_key") or "")
                owner_type = str((run or {}).get("owner_type") or "dream_job")
                owner_id = str((run or {}).get("owner_id") or artifact.job_id)
                metadata = dict(artifact.metadata or {})
                metadata.setdefault("tenant_key", tenant_key)
                metadata.setdefault("session_key", str((run or {}).get("session_key") or ""))
                metadata.setdefault("dream_job_id", artifact.job_id)
                content_json = {
                    "status": artifact.status,
                    "owner_type": owner_type,
                    "owner_id": owner_id,
                    "artifact_key": artifact.key,
                    "source_refs": metadata.get("source_refs") or {},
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
                    artifact.job_id,
                    tenant_key,
                    artifact.artifact_type,
                    artifact.key,
                    artifact.content,
                    _json_or_none(content_json) or "{}",
                    metadata.get("object_ref"),
                    _dt_pg(artifact.created_at_ms),
                    _dt_pg(artifact.updated_at_ms),
                )
    async def list_jobs(
        self,
        *,
        statuses: set[DreamStatus] | None = None,
        limit: int = 10,
    ) -> list[DreamJob]:
        selected = list(statuses or {"admitted", "queued"})
        run_statuses = sorted({_run_status(status) for status in selected})
        if not run_statuses:
            return []
        async with self._db.acquire() as conn:
            rows = await conn.fetch(
                """
                SELECT run_id
                FROM agent.agent_subagent_runs
                WHERE subagent_name='dream'
                  AND status = ANY($1::text[])
                  AND input_json->>'kind' = 'dream_job'
                  AND deleted=false
                ORDER BY created_at ASC
                LIMIT $2
                """,
                run_statuses,
                max(0, int(limit or 0)),
            )
        jobs: list[DreamJob] = []
        for row in rows:
            job = await self.get_job(str(row["run_id"]))
            if job is not None:
                jobs.append(job)
        return jobs
    async def running_scope_keys(self) -> set[str]:
        async with self._db.acquire() as conn:
            rows = await conn.fetch(
                """
                SELECT input_json
                FROM agent.agent_subagent_runs
                WHERE subagent_name='dream'
                  AND status IN ('admitted', 'running')
                  AND input_json->>'kind' = 'dream_job'
                  AND deleted=false
                """
            )
        scope_keys: set[str] = set()
        for row in rows:
            metadata = _decode_json(row["input_json"]) or {}
            scope_key = str(metadata.get("scope_key") or "").strip()
            if scope_key:
                scope_keys.add(scope_key)
        return scope_keys
    async def last_succeeded_at_ms(self, scope_key: str) -> int | None:
        async with self._db.acquire() as conn:
            row = await conn.fetchrow(
                """
                SELECT completed_at
                FROM agent.agent_subagent_runs
                WHERE subagent_name='dream'
                  AND status='completed'
                  AND input_json->>'scope_key'=$1
                  AND deleted=false
                ORDER BY completed_at DESC
                LIMIT 1
                """,
                scope_key,
            )
        return _ms(row["completed_at"]) if row else None
    async def _upsert_run(
        self,
        *,
        run_id: str,
        tenant_key: str,
        session_key: str,
        status: str,
        owner_type: str,
        owner_id: str | None,
        runtime_task_id: str | None,
        trace_id: str | None,
        objective: str,
        input_refs: dict[str, Any],
        payload: dict[str, Any],
        metadata: dict[str, Any],
        created_at_ms: int,
    ) -> None:
        now = _dt(created_at_ms)
        input_json = {
            "tenant_key": tenant_key,
            "session_key": session_key,
            "run_mode": "dream",
            "owner_type": owner_type,
            "owner_id": owner_id,
            "runtime_task_id": runtime_task_id,
            "objective": objective,
            "input_refs": input_refs,
            "payload": payload,
            "permission_profile": [
                "read_memory",
                "read_memory_ledger",
                "read_runtime_task",
                "read_document_version",
                "read_session_messages",
                "write_artifact",
            ],
            "expected_artifacts": ["memory_summary"],
            **metadata,
        }
        async with self._db.acquire() as conn:
            await conn.execute(
                """
                INSERT INTO agent.agent_subagent_runs
                    (run_id, user_id, session_id, parent_task_id, subagent_name,
                     status, input_json, output_summary, output_json, last_error,
                     trace_id, created_at, updated_at, completed_at, deleted)
                VALUES
                    ($1, $2, $3, $4, 'dream',
                     $5, $6::jsonb, NULL, '{}'::jsonb, NULL,
                     $7, $8, $8, NULL, false)
                ON CONFLICT (run_id) DO UPDATE SET
                    status=EXCLUDED.status,
                    parent_task_id=COALESCE(EXCLUDED.parent_task_id, agent.agent_subagent_runs.parent_task_id),
                    trace_id=COALESCE(EXCLUDED.trace_id, agent.agent_subagent_runs.trace_id),
                    input_json=agent.agent_subagent_runs.input_json || EXCLUDED.input_json,
                    updated_at=EXCLUDED.updated_at,
                    deleted=false
                """,
                run_id,
                tenant_key,
                session_key,
                runtime_task_id,
                status,
                _json_or_none(input_json) or "{}",
                trace_id,
                _dt_pg(created_at_ms),
            )
    async def _update_run_status(
        self,
        run_id: str,
        status: str,
        *,
        last_error: str | None = None,
        updated_at_ms: int | None = None,
        queued_at_ms: int | None = None,
        started_at_ms: int | None = None,
        completed_at_ms: int | None = None,
    ) -> None:
        output_json = await self._pg_output_json(run_id)
        if queued_at_ms:
            output_json["queued_at"] = _dt_pg(queued_at_ms).isoformat() if _dt_pg(queued_at_ms) else None
        if started_at_ms:
            output_json["started_at"] = _dt_pg(started_at_ms).isoformat() if _dt_pg(started_at_ms) else None
        completed_at = _dt_pg(completed_at_ms) if completed_at_ms else None
        async with self._db.acquire() as conn:
            await conn.execute(
                """
                UPDATE agent.agent_subagent_runs
                SET status=$1,
                    output_json=$2::jsonb,
                    last_error=COALESCE($3, last_error),
                    completed_at=COALESCE($4, completed_at),
                    updated_at=$5
                WHERE run_id=$6 AND deleted=false
                """,
                status,
                _json_or_none(output_json) or "{}",
                last_error,
                completed_at,
                _dt_pg(updated_at_ms or now_ms()),
                run_id,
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
        parsed = _decode_json(value)
        return parsed if isinstance(parsed, dict) else {}

    async def _get_run(self, run_id: str) -> dict[str, Any] | None:
        async with self._db.acquire() as conn:
            row = await conn.fetchrow(
                """
                SELECT run_id, user_id, session_id, parent_task_id, status,
                       input_json, output_json, output_summary, last_error,
                       trace_id, created_at, updated_at, completed_at
                FROM agent.agent_subagent_runs
                WHERE run_id=$1 AND deleted=false
                LIMIT 1
                """,
                run_id,
            )
        if row is None:
            return None
        input_json = _decode_json(row["input_json"]) or {}
        output_json = _decode_json(row["output_json"]) or {}
        return {
            "run_id": row["run_id"],
            "tenant_key": input_json.get("tenant_key") or row["user_id"],
            "session_key": input_json.get("session_key") or row["session_id"],
            "status": row["status"],
            "owner_type": input_json.get("owner_type"),
            "owner_id": input_json.get("owner_id"),
            "runtime_task_id": input_json.get("runtime_task_id") or row["parent_task_id"],
            "trace_id": row["trace_id"],
            "objective": input_json.get("objective"),
            "payload_json": _json_or_none(input_json.get("payload") or {}),
            "input_refs_json": _json_or_none(input_json.get("input_refs") or {}),
            "metadata_json": _json_or_none(input_json),
            "summary": row["output_summary"] or output_json.get("summary"),
            "reply_text": output_json.get("reply_text"),
            "last_error": row["last_error"],
            "created_at": row["created_at"],
            "updated_at": row["updated_at"],
            "started_at": output_json.get("started_at"),
            "completed_at": row["completed_at"],
        }
def _owner_type(source_id: str | None) -> str:
    source = str(source_id or "")
    if source.startswith("memledger_"):
        return "memory_ledger"
    return "dream_job"


def _input_refs(source_id: str | None, input_cursor: str | None) -> dict[str, Any]:
    refs: dict[str, Any] = {}
    if source_id:
        if str(source_id).startswith("memledger_"):
            refs["memory_ledger_ids"] = [source_id]
        else:
            refs["source_id"] = source_id
    if input_cursor:
        refs["input_cursor"] = input_cursor
    return refs


def _run_status(status: str) -> str:
    if status == "succeeded":
        return "completed"
    if status == "queued":
        return "admitted"
    if status in {"candidate", "admitted", "running", "failed", "skipped", "cancelled", "superseded"}:
        return status
    return "failed"


def _dream_status(status: str) -> DreamStatus:
    if status == "completed":
        return "succeeded"
    if status in {"candidate", "admitted", "running", "failed", "skipped", "cancelled", "superseded"}:
        return status  # type: ignore[return-value]
    return "failed"


def _json_or_none(value: Any) -> str | None:
    if value is None:
        return None
    return json.dumps(value, ensure_ascii=False, default=str)


def _decode_json(value: Any) -> Any:
    if isinstance(value, (bytes, bytearray)):
        value = value.decode("utf-8", errors="replace")
    if isinstance(value, str):
        try:
            return json.loads(value)
        except json.JSONDecodeError:
            return None
    return value


def _dt(ms: int | None) -> datetime | None:
    if not ms:
        return None
    return datetime.fromtimestamp(ms / 1000, tz=UTC).replace(tzinfo=None)


def _dt_pg(ms: int | None) -> datetime | None:
    if not ms:
        return None
    return datetime.fromtimestamp(ms / 1000, tz=UTC)


def _ms(value: Any) -> int | None:
    if value is None:
        return None
    if isinstance(value, datetime):
        dt = value.replace(tzinfo=UTC) if value.tzinfo is None else value.astimezone(UTC)
        return int(dt.timestamp() * 1000)
    return None
