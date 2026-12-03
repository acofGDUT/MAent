"""CronRepository — 读写 agent.agent_cron_jobs 表。

job 类型：
  once     — 指定时刻执行一次，执行后 status → done
  interval — 每隔 N 秒执行，持续有效
  cron     — 标准 cron 表达式（"0 8 * * *"），持续有效

run_at 语义：下次应执行的时间，调度器通过 run_at <= NOW 判断是否到期。
"""

from __future__ import annotations

import json
import uuid
from datetime import timedelta
from typing import Any

from Mojing.utils.cron_time import dt_str, now_local, now_local_str
from Mojing.storage.database import Database


class CronRepository:
    """agent.agent_cron_jobs 的 CRUD 封装。"""

    def __init__(self, db: Database) -> None:
        self._db = db

    # ------------------------------------------------------------------
    # 写入
    # ------------------------------------------------------------------

    async def add(
        self,
        *,
        tenant_key: str,
        session_key: str,
        cron_type: str,          # "once" | "interval" | "cron"
        task: str,
        run_at: datetime,
        cron_expr: str | None = None,
        interval_s: int | None = None,
    ) -> str:
        """插入新 job，返回 job_id。"""
        job_id = uuid.uuid4().hex
        payload = {
            "tenant_key": tenant_key,
            "session_key": session_key,
            "task": task,
            "interval_s": interval_s,
            "cron_expr": cron_expr,
        }
        async with self._db.acquire() as conn:
            await conn.execute(
                """
                INSERT INTO agent.agent_cron_jobs
                    (cron_job_id, user_id, job_type, status, schedule_expr,
                     next_run_at, payload_json, created_at, updated_at, deleted)
                VALUES
                    ($1, $2, $3, 'active', $4,
                     $5, $6::jsonb, now(), now(), false)
                """,
                job_id,
                tenant_key,
                cron_type,
                cron_expr,
                run_at,
                json.dumps(payload, ensure_ascii=False, default=str),
            )
        return job_id
    async def get_due_jobs(self) -> list[dict[str, Any]]:
        """返回所有当前到期且 active 的 job。"""
        async with self._db.acquire() as conn:
            rows = await conn.fetch(
                """
                SELECT cron_job_id, user_id, job_type, schedule_expr,
                       next_run_at, payload_json, last_run_at
                FROM agent.agent_cron_jobs
                WHERE status = 'active'
                  AND next_run_at <= $1
                  AND deleted = false
                ORDER BY next_run_at ASC
                LIMIT 50
                """,
                now_local(),
            )
        return _pg_rows_to_jobs([dict(row) for row in rows])
    async def release_stale_running(self, *, max_age_s: int) -> int:
        """释放长时间未完成的 running job，避免实例异常退出后永久卡死。"""
        cutoff = now_local() - timedelta(seconds=max(max_age_s, 1))
        async with self._db.acquire() as conn:
            status = await conn.execute(
                """
                UPDATE agent.agent_cron_jobs
                SET status = 'active',
                    updated_at = now()
                WHERE status = 'running'
                  AND updated_at <= $1
                  AND deleted = false
                """,
                cutoff,
            )
        return _updated_count(status)
    async def claim_due_jobs(self, *, limit: int = 50) -> list[dict[str, Any]]:
        """原子认领到期 job，防止多实例重复消费。"""
        limit = max(1, int(limit or 1))
        async with self._db.acquire() as conn:
            async with conn.transaction():
                rows = await conn.fetch(
                    """
                    SELECT cron_job_id, user_id, job_type, schedule_expr,
                           next_run_at, payload_json, last_run_at
                    FROM agent.agent_cron_jobs
                    WHERE status = 'active'
                      AND next_run_at <= $1
                      AND deleted = false
                    ORDER BY next_run_at ASC
                    LIMIT $2
                    FOR UPDATE SKIP LOCKED
                    """,
                    now_local(),
                    limit,
                )
                jobs = _pg_rows_to_jobs([dict(row) for row in rows])
                if jobs:
                    await conn.execute(
                        """
                        UPDATE agent.agent_cron_jobs
                        SET status = 'running',
                            updated_at = now()
                        WHERE cron_job_id = ANY($1::text[])
                          AND deleted = false
                        """,
                        [job["id"] for job in jobs],
                    )
                return jobs
    async def list_by_tenant(self, tenant_key: str) -> list[dict[str, Any]]:
        """返回该租户所有 active 的 job（供 cron_list 工具使用）。"""
        async with self._db.acquire() as conn:
            rows = await conn.fetch(
                """
                SELECT cron_job_id, user_id, job_type, schedule_expr,
                       next_run_at, payload_json, last_run_at
                FROM agent.agent_cron_jobs
                WHERE user_id = $1
                  AND status = 'active'
                  AND deleted = false
                ORDER BY next_run_at ASC
                """,
                tenant_key,
            )
        return [
            {
                "id": job["id"],
                "cron_type": job["cron_type"],
                "cron_expr": job["cron_expr"],
                "interval_s": job["interval_s"],
                "run_at": str(job["run_at"]) if job["run_at"] else None,
                "task": job["task"],
                "last_run_at": str(job.get("last_run_at")) if job.get("last_run_at") else None,
            }
            for job in _pg_rows_to_jobs([dict(row) for row in rows])
        ]
    async def mark_done(self, job_id: str) -> None:
        """once 类型执行完后标记为 done。"""
        async with self._db.acquire() as conn:
            await conn.execute(
                """
                UPDATE agent.agent_cron_jobs
                SET status = 'done',
                    last_run_at = now(),
                    updated_at = now()
                WHERE cron_job_id = $1
                  AND status = 'running'
                  AND deleted = false
                """,
                job_id,
            )
    async def update_next_run(self, job_id: str, next_run_at) -> None:
        """interval / cron 类型执行完后更新下次执行时间。"""
        async with self._db.acquire() as conn:
            await conn.execute(
                """
                UPDATE agent.agent_cron_jobs
                SET status = 'active',
                    next_run_at = $1,
                    last_run_at = now(),
                    updated_at = now()
                WHERE cron_job_id = $2
                  AND status = 'running'
                  AND deleted = false
                """,
                next_run_at,
                job_id,
            )
    async def release_claim(self, job_id: str) -> None:
        """释放已认领但尚未完成的 job，使其可在后续 tick 重新被消费。"""
        async with self._db.acquire() as conn:
            await conn.execute(
                """
                UPDATE agent.agent_cron_jobs
                SET status = 'active',
                    updated_at = now()
                WHERE cron_job_id = $1
                  AND status = 'running'
                  AND deleted = false
                """,
                job_id,
            )
    async def remove(self, job_id: str, tenant_key: str) -> bool:
        """删除指定 job（校验 tenant_key 防止越权）。"""
        async with self._db.acquire() as conn:
            status = await conn.execute(
                """
                UPDATE agent.agent_cron_jobs
                SET status = 'done',
                    updated_at = now()
                WHERE cron_job_id = $1
                  AND user_id = $2
                  AND status IN ('active', 'running')
                  AND deleted = false
                """,
                job_id,
                tenant_key,
            )
        return _updated_count(status) > 0
def _rows_to_jobs(rows: list[tuple[Any, ...]]) -> list[dict[str, Any]]:
    return [
        {
            "id":          r[0],
            "tenant_key":  r[1],
            "session_key": r[2],
            "cron_type":   r[3],
            "cron_expr":   r[4],
            "interval_s":  r[5],
            "run_at":      r[6],
            "task":        r[7],
        }
        for r in rows
    ]


def _pg_rows_to_jobs(rows: list[dict[str, Any]]) -> list[dict[str, Any]]:
    jobs: list[dict[str, Any]] = []
    for row in rows:
        payload = _decode_json(row.get("payload_json"))
        jobs.append({
            "id": row.get("cron_job_id"),
            "tenant_key": row.get("user_id") or payload.get("tenant_key"),
            "session_key": payload.get("session_key"),
            "cron_type": row.get("job_type"),
            "cron_expr": row.get("schedule_expr") or payload.get("cron_expr"),
            "interval_s": payload.get("interval_s"),
            "run_at": row.get("next_run_at"),
            "task": payload.get("task"),
            "last_run_at": row.get("last_run_at"),
        })
    return jobs


def _decode_json(value: Any) -> dict[str, Any]:
    if isinstance(value, dict):
        return value
    try:
        parsed = json.loads(value or "{}")
    except (TypeError, json.JSONDecodeError):
        return {}
    return parsed if isinstance(parsed, dict) else {}


def _updated_count(status: str) -> int:
    try:
        return int(str(status).split()[-1])
    except Exception:
        return 0
