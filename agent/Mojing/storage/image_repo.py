"""ImageRepository — 存储并检索租户上传的图片引用。"""

from __future__ import annotations

import hashlib
import json
import uuid
from datetime import datetime
from typing import Any

from Mojing.storage.database import Database


class ImageRepository:
    """PostgreSQL repository for media assets and image-analysis state."""

    def __init__(self, db: Database) -> None:
        self._db = db

    async def store(
        self,
        tenant_key: str,
        session_key: str,
        image_ref: str,
    ) -> None:
        """存储一条图片记录（每次上传时调用）。"""
        await self.create_job(
            tenant_key=tenant_key,
            session_key=session_key,
            image_ref=image_ref,
        )

    async def create_job(
        self,
        *,
        tenant_key: str,
        session_key: str,
        image_ref: str,
        message_id: str | None = None,
        focus: str = "image_full",
        status: str = "uploaded",
        owner_user_id: str | None = None,
        binding_id: str | None = None,
    ) -> dict[str, Any]:
        """创建一条图片分析业务 job，并返回可传入 runtime payload 的关键字段。"""
        image_ref = normalize_image_ref(image_ref)
        now = _now()
        job_id = uuid.uuid4().hex
        image_id = _image_id(image_ref)

        async with self._db.acquire() as conn:
            await conn.execute(
                """
                INSERT INTO agent.agent_media_assets
                    (media_id, user_id, tenant_key, session_id, message_id,
                     media_type, media_kind, media_url, image_id, focus,
                     latest_analysis_status, metadata_json, owner_user_id, binding_id,
                     created_at, updated_at, deleted)
                VALUES
                    ($1, $2, $2, $3, $4,
                     'image', 'unknown', $5, $6, $7,
                     $8, '{}'::jsonb, $9::uuid, $10::uuid, now(), now(), false)
                """,
                job_id,
                tenant_key,
                session_key,
                message_id or job_id,
                image_ref,
                image_id,
                focus,
                status,
                owner_user_id or None,
                binding_id or None,
            )
        return {
            "job_id": job_id,
            "tenant_key": tenant_key,
            "session_key": session_key,
            "message_id": message_id,
            "image_id": image_id,
            "image_ref": image_ref,
            "focus": focus,
            "status": status,
            "created_at": now,
            "updated_at": now,
        }
    async def get_latest(self, tenant_key: str) -> str | None:
        """返回该租户最近一次上传的图片 URL，若无则返回 None。"""
        async with self._db.acquire() as conn:
            row = await conn.fetchrow(
                """
                SELECT media_url
                FROM agent.agent_media_assets
                WHERE user_id = $1
                  AND media_type = 'image'
                  AND deleted = false
                ORDER BY created_at DESC
                LIMIT 1
                """,
                tenant_key,
            )
        return normalize_image_ref(row["media_url"]) if row else None

    async def get_latest_for_message(self, tenant_key: str, message_id: str) -> str | None:
        """Return the newest image registered by one user turn."""
        tenant_key = str(tenant_key or "").strip()
        message_id = str(message_id or "").strip()
        if not tenant_key or not message_id:
            return None
        async with self._db.acquire() as conn:
            row = await conn.fetchrow(
                """
                SELECT media_url
                FROM agent.agent_media_assets
                WHERE user_id = $1
                  AND message_id = $2
                  AND media_type = 'image'
                  AND deleted = false
                ORDER BY created_at DESC
                LIMIT 1
                """,
                tenant_key,
                message_id,
            )
        return normalize_image_ref(row["media_url"]) if row else None

    async def get_latest_excluding(self, tenant_key: str, exclude_refs: list[str] | None = None) -> str | None:
        """返回排除指定图片后的最近上传图片 URL，用于重拍时取原图。"""
        row = await self.get_latest_record_excluding(tenant_key, exclude_refs)
        return str(row["image_ref"]) if row else None

    async def get_latest_succeeded_record_excluding(
        self,
        tenant_key: str,
        exclude_refs: list[str] | None = None,
    ) -> dict[str, Any] | None:
        """返回最近一张已完成图片分析的图片记录。

        历史皮肤照召回只能使用已完成分析的图片，避免把护肤品图等普通上传资产
        当成可用于肤况判断的历史自拍。
        """
        return await self._get_latest_record_excluding(
            tenant_key,
            exclude_refs=exclude_refs,
            statuses=("succeeded",),
        )

    async def get_latest_analysis_record_excluding(
        self,
        tenant_key: str,
        exclude_refs: list[str] | None = None,
    ) -> dict[str, Any] | None:
        """返回最近一张已提交图片分析的图片记录。

        这个读取路径用于“刚刚上传的自拍是否清晰”等问题，只需要模型重新看到
        图片本身，不要求外部图片分析已经完成。不要包含 uploaded，避免把
        尚未被 analyze_image 选中的产品图/普通图片当作自拍候选图。
        """
        return await self._get_latest_record_excluding(
            tenant_key,
            exclude_refs=exclude_refs,
            statuses=("queued", "running", "wait_external", "succeeded"),
        )

    async def get_latest_record_excluding(
        self,
        tenant_key: str,
        exclude_refs: list[str] | None = None,
    ) -> dict[str, Any] | None:
        """返回最近图片记录，可排除本轮用户刚上传的图片。"""
        return await self._get_latest_record_excluding(tenant_key, exclude_refs=exclude_refs)

    async def _get_latest_record_excluding(
        self,
        tenant_key: str,
        *,
        exclude_refs: list[str] | None = None,
        statuses: tuple[str, ...] = (),
    ) -> dict[str, Any] | None:
        excluded = {
            normalize_image_ref(ref)
            for ref in (exclude_refs or [])
            if normalize_image_ref(ref)
        }
        clean_statuses = tuple(str(status or "").strip() for status in statuses if str(status or "").strip())

        limit = 20 if excluded else 1

        pg_params: list[Any] = [tenant_key]
        status_clause = ""
        if clean_statuses:
            pg_params.append(list(clean_statuses))
            status_clause = f" AND latest_analysis_status = ANY(${len(pg_params)}::text[])"
        pg_params.append(limit)
        async with self._db.acquire() as conn:
            rows = await conn.fetch(
                f"""
                SELECT media_id AS job_id, COALESCE(tenant_key, user_id) AS tenant_key,
                       session_id AS session_key, image_id, media_url AS image_ref,
                       latest_analysis_status AS status, request_payload_json,
                       created_at, updated_at, last_error, completed_at
                FROM agent.agent_media_assets
                WHERE user_id = $1
                  AND media_type = 'image'
                  {status_clause}
                  AND deleted = false
                ORDER BY created_at DESC
                LIMIT ${len(pg_params)}
                """,
                *pg_params,
            )
        for row in rows:
            record = _pg_image_job_record(dict(row))
            if excluded and record["image_ref"] in excluded:
                continue
            return record
        return None
    async def find_latest_job(self, tenant_key: str) -> dict[str, Any] | None:
        """返回该租户最近一条图片分析 job。"""
        return await self.get_latest_record_excluding(tenant_key)

    async def get_job_by_id(self, tenant_key: str, job_id: str) -> dict[str, Any] | None:
        """按 job_id 返回该租户的一条图片分析 job。"""
        job_id = str(job_id or "").strip()
        if not job_id:
            return None
        async with self._db.acquire() as conn:
            row = await conn.fetchrow(
                """
                SELECT media_id AS job_id, COALESCE(tenant_key, user_id) AS tenant_key,
                       session_id AS session_key, image_id, media_url AS image_ref,
                       latest_analysis_status AS status, request_payload_json,
                       created_at, updated_at, last_error, completed_at
                FROM agent.agent_media_assets
                WHERE user_id = $1
                  AND media_id = $2
                  AND deleted = false
                LIMIT 1
                """,
                tenant_key,
                job_id,
            )
        return _pg_image_job_record(dict(row)) if row else None
    async def get_latest_time(self, tenant_key: str) -> "datetime | None":
        """返回该租户最近一次上传图片的时间（UTC），若无则返回 None。"""
        async with self._db.acquire() as conn:
            row = await conn.fetchrow(
                """
                SELECT created_at
                FROM agent.agent_media_assets
                WHERE user_id = $1
                  AND media_type = 'image'
                  AND deleted = false
                ORDER BY created_at DESC
                LIMIT 1
                """,
                tenant_key,
            )
        return _parse_datetime(row["created_at"]) if row else None
    async def mark_queued(
        self,
        job_id: str,
        *,
        task_id: str,
        queue_id: str,
        payload: dict[str, Any],
    ) -> None:
        await self._update_job(
            job_id,
            status="queued",
            request_payload={
                "runtime_task_id": task_id,
                "queue_id": queue_id,
                "payload": payload,
            },
        )

    async def mark_running(self, job_id: str) -> None:
        await self._update_job(job_id, status="running", started_at=_now())

    async def mark_wait_external(
        self,
        job_id: str,
        *,
        external_job_id: str | None = None,
        response: Any = None,
    ) -> None:
        await self._update_job(
            job_id,
            status="wait_external",
            external_job_id=external_job_id,
            result_update={"trigger_response": _json_safe(response)},
        )

    async def mark_triggered(
        self,
        job_id: str,
        *,
        external_job_id: str | None = None,
        response: Any = None,
    ) -> None:
        """兼容旧调用名，实际写入 wait_external。"""
        await self.mark_wait_external(
            job_id,
            external_job_id=external_job_id,
            response=response,
        )

    async def mark_profile_available(
        self,
        job_id: str,
        *,
        profile_id: int | str | None = None,
        summary: str | None = None,
    ) -> None:
        """兼容旧调用名：图片画像结果已落库，即图片分析任务成功。"""
        await self.mark_succeeded(
            job_id,
            profile_id=profile_id,
            summary=summary,
        )

    async def mark_succeeded(
        self,
        job_id: str,
        *,
        profile_id: int | str | None = None,
        summary: str | None = None,
    ) -> None:
        await self._update_job(
            job_id,
            status="succeeded",
            completed_at=_now(),
            summary_text=summary,
            result_update={"profile_id": profile_id},
        )

    async def mark_user_md_synced(
        self,
        job_id: str,
        *,
        profile_id: int | str | None = None,
        sync_outcome: str,
    ) -> None:
        """兼容旧调用名；USER.md 同步不再写 image job。"""
        del job_id, profile_id, sync_outcome

    async def mark_failed(self, job_id: str, *, error: str) -> None:
        await self._update_job(
            job_id,
            status="failed",
            last_error=str(error or "")[:2000],
            completed_at=_now(),
        )

    async def mark_profile_available_for_profile(
        self,
        tenant_key: str,
        profile: dict[str, Any],
        *,
        summary: str | None = None,
    ) -> None:
        """兼容旧调用名：按 profile 反查 image job 并标记图片分析成功。"""
        await self.mark_succeeded_for_profile(
            tenant_key,
            profile,
            summary=summary,
        )

    async def mark_succeeded_for_profile(
        self,
        tenant_key: str,
        profile: dict[str, Any],
        *,
        summary: str | None = None,
    ) -> None:
        job = await self.find_job_for_profile(tenant_key, profile)
        if job:
            await self.mark_succeeded(
                str(job["job_id"]),
                profile_id=profile.get("profile_id"),
                summary=summary,
            )

    async def mark_user_md_synced_for_profile(
        self,
        tenant_key: str,
        profile: dict[str, Any],
        *,
        sync_outcome: str,
    ) -> None:
        """兼容旧调用名；USER.md 同步不再写 image job。"""
        del tenant_key, profile, sync_outcome

    async def mark_failed_for_profile(
        self,
        tenant_key: str,
        profile: dict[str, Any],
        *,
        error: str,
    ) -> None:
        job = await self.find_job_for_profile(tenant_key, profile)
        if job:
            await self.mark_failed(str(job["job_id"]), error=error)

    async def find_job_for_profile(
        self,
        tenant_key: str,
        profile: dict[str, Any],
    ) -> dict[str, Any] | None:
        """按 profile 可用字段反查最可能对应的 image job。"""
        candidates = _profile_job_lookup_candidates(profile)
        if not candidates:
            return None

        async with self._db.acquire() as conn:
            for clause, value in candidates:
                row = await conn.fetchrow(
                    f"""
                    SELECT media_id AS job_id, COALESCE(tenant_key, user_id) AS tenant_key,
                           session_id AS session_key, image_id, media_url AS image_ref,
                           latest_analysis_status AS status, request_payload_json,
                           created_at, updated_at, last_error, completed_at
                    FROM agent.agent_media_assets
                    WHERE user_id = $1
                      AND {clause}
                      AND deleted = false
                    ORDER BY created_at DESC
                    LIMIT 1
                    """,
                    tenant_key,
                    value,
                )
                if row is not None:
                    return _pg_image_job_record(dict(row))
        return None
    async def backdate_job(self, job_id: str, *, created_at: "datetime") -> None:
        """测试回填专用：把 job 的全部时间列整体改写为历史时刻。

        /admin/lab 历史照片回填在分析完成后调用，让 probe/snapshot 视图
        与 SelfieAgeAttentionProvider 读到的时间一致地落在目标历史日。
        """
        ts = created_at.strftime("%Y-%m-%d %H:%M:%S")
        async with self._db.acquire() as conn:
            await conn.execute(
                """
                UPDATE agent.agent_media_assets
                SET created_at = $1,
                    updated_at = $1,
                    started_at = $1,
                    completed_at = $1
                WHERE media_id = $2
                  AND deleted = false
                """,
                created_at,
                job_id,
            )
    async def _update_job(
        self,
        job_id: str,
        *,
        status: str,
        request_payload: dict[str, Any] | None = None,
        result_update: dict[str, Any] | None = None,
        summary_text: str | None = None,
        external_job_id: str | None = None,
        last_error: str | None = None,
        started_at: str | None = None,
        completed_at: str | None = None,
    ) -> None:
        await self._pg_update_job(
            job_id,
            status=status,
            request_payload=request_payload,
            result_update=result_update,
            summary_text=summary_text,
            external_job_id=external_job_id,
            last_error=last_error,
            started=started_at is not None,
            completed=completed_at is not None,
        )
    async def _merged_result_json(
        self,
        job_id: str,
        update: dict[str, Any] | None,
    ) -> dict[str, Any] | None:
        if update is None:
            return None
        async with self._db.acquire() as conn:
            row = await conn.fetchrow(
                """
                SELECT result_json
                FROM agent.agent_media_assets
                WHERE media_id = $1 AND deleted = false
                LIMIT 1
                """,
                job_id,
            )
        current = _parse_json(row["result_json"]) if row else {}
        current.update({k: v for k, v in update.items() if v is not None})
        return current
    async def _pg_update_job(
        self,
        job_id: str,
        *,
        status: str,
        request_payload: dict[str, Any] | None = None,
        result_update: dict[str, Any] | None = None,
        summary_text: str | None = None,
        external_job_id: str | None = None,
        last_error: str | None = None,
        started: bool = False,
        completed: bool = False,
    ) -> None:
        result_json = await self._merged_result_json(job_id, result_update)
        assignments = ["latest_analysis_status = $1", "updated_at = now()"]
        params: list[Any] = [status]
        if request_payload is not None:
            params.append(json.dumps(request_payload, ensure_ascii=False, default=str))
            assignments.append(f"request_payload_json = ${len(params)}::jsonb")
        if result_json is not None:
            params.append(json.dumps(result_json, ensure_ascii=False, default=str))
            assignments.append(f"result_json = ${len(params)}::jsonb")
        if summary_text is not None:
            params.append(summary_text)
            assignments.append(f"summary_text = ${len(params)}")
        if external_job_id is not None:
            params.append(external_job_id)
            assignments.append(f"latest_analysis_external_task_id = ${len(params)}")
        if last_error is not None:
            params.append(last_error)
            assignments.append(f"last_error = ${len(params)}")
        elif status != "failed":
            assignments.append("last_error = NULL")
        if started:
            assignments.append("started_at = now()")
        if completed:
            assignments.append("completed_at = now()")
        params.append(job_id)
        async with self._db.acquire() as conn:
            await conn.execute(
                f"""
                UPDATE agent.agent_media_assets
                SET {', '.join(assignments)}
                WHERE media_id = ${len(params)}
                  AND deleted = false
                """,
                *params,
            )


def _parse_datetime(value: Any) -> datetime:
    if hasattr(value, "year"):
        return value
    return datetime.strptime(str(value), "%Y-%m-%d %H:%M:%S")


def _now() -> str:
    return datetime.utcnow().strftime("%Y-%m-%d %H:%M:%S")


def normalize_image_ref(image_ref: Any) -> str:
    ref = str(image_ref or "").strip()
    if not ref:
        return ""
    if (".volces.com/" in ref or ".ivolces.com/" in ref) and "/photos/" in ref and "?" in ref:
        return ref.split("?", 1)[0]
    return ref


def _pg_image_job_record(row: dict[str, Any]) -> dict[str, Any]:
    return {
        "job_id": row.get("job_id"),
        "tenant_key": row.get("tenant_key"),
        "session_key": row.get("session_key"),
        "image_id": row.get("image_id"),
        "image_ref": normalize_image_ref(row.get("image_ref")),
        "status": row.get("status") or "uploaded",
        "request_payload": _parse_json(row.get("request_payload_json")),
        "created_at": _parse_datetime(row.get("created_at")),
        "updated_at": _parse_datetime(row.get("updated_at")),
        "last_error": row.get("last_error"),
        "completed_at": _parse_datetime(row.get("completed_at")) if row.get("completed_at") else None,
    }


def _profile_job_lookup_candidates(profile: dict[str, Any]) -> list[tuple[str, str]]:
    """Return ordered WHERE candidates for mapping a skin profile back to an image job."""
    message_id = str(profile.get("message_id") or "").strip()
    image_ref = normalize_image_ref(profile.get("image_url"))
    analysis_id = str(profile.get("analysis_id") or "").strip()

    candidates: list[tuple[str, str]] = []
    if message_id:
        candidates.append(("message_id = $2", message_id))
        candidates.append(("media_id = $2", message_id))
    if image_ref:
        candidates.append(("media_url = $2", image_ref))
    if analysis_id:
        candidates.append(("image_id = $2", analysis_id))
        if analysis_id.startswith("skin_") and len(analysis_id) > len("skin_"):
            candidates.append(("media_id = $2", analysis_id[len("skin_") :]))

    seen: set[tuple[str, str]] = set()
    deduped: list[tuple[str, str]] = []
    for item in candidates:
        if item in seen:
            continue
        seen.add(item)
        deduped.append(item)
    return deduped


def _image_id(image_ref: str) -> str:
    return hashlib.md5(image_ref.encode("utf-8")).hexdigest()


def _parse_json(raw: Any) -> dict[str, Any]:
    if raw is None:
        return {}
    if isinstance(raw, dict):
        return raw
    try:
        parsed = json.loads(raw)
    except (TypeError, json.JSONDecodeError):
        return {}
    return parsed if isinstance(parsed, dict) else {}


def _json_safe(value: Any) -> Any:
    if value is None:
        return None
    if isinstance(value, (str, int, float, bool, list, dict)):
        return value
    return str(value)
