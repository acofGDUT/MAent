"""Resolve RuntimeTask ids through existing business service clients."""

from __future__ import annotations

from typing import Any

from Mojing.runtime.task_types import MojingTaskType


class DreamBusinessResultResolver:
    """A single Dream-facing facade over business-owned result services."""

    def __init__(
        self,
        *,
        runtime_task_repo: Any,
        skin_profile_service: Any | None = None,
        skin_diary_service: Any | None = None,
        skincare_cabinet_service: Any | None = None,
        deep_research_service: Any | None = None,
    ) -> None:
        self._runtime_task_repo = runtime_task_repo
        self._skin_profile_service = skin_profile_service
        self._skin_diary_service = skin_diary_service
        self._skincare_cabinet_service = skincare_cabinet_service
        self._deep_research_service = deep_research_service

    async def resolve(self, *, task_id: str, tenant_key: str) -> dict[str, Any]:
        task_id = str(task_id or "").strip()
        tenant_key = str(tenant_key or "").strip()
        if not task_id or not tenant_key:
            return {"ok": False, "error": "task_id and tenant_key are required"}

        task = await self._runtime_task_repo.get(task_id)
        if task is None:
            return {"ok": False, "task_id": task_id, "error": "runtime task not found"}
        owner = _field(task, "tenant_key")
        if owner and owner != tenant_key:
            return {"ok": False, "task_id": task_id, "error": "runtime task tenant mismatch"}

        task_type = _field(task, "task_type")
        status = _field(task, "status")
        base = {
            "ok": status == "succeeded",
            "task_id": task_id,
            "task_type": task_type,
            "status": status,
            "business_ref_type": _field(task, "business_ref_type"),
            "business_ref_id": _field(task, "business_ref_id"),
            "summary": _field(task, "summary"),
            "source_refs": {
                "task_id": task_id,
                "trace_id": _field(task, "trace_id"),
                "session_key": _field(task, "session_key"),
            },
        }
        if status != "succeeded":
            return {**base, "result_available": False}

        try:
            result = await self._resolve_succeeded(task, tenant_key=tenant_key)
        except Exception as exc:
            return {**base, "ok": False, "result_available": False, "error": str(exc)}
        if result is None:
            return {**base, "ok": False, "result_available": False, "error": "business result unavailable"}
        return {**base, "ok": True, "result_available": True, "result": result}

    async def _resolve_succeeded(self, task: Any, *, tenant_key: str) -> Any:
        task_type = _field(task, "task_type")
        if task_type == MojingTaskType.IMAGE_ANALYSIS:
            if self._skin_profile_service is None:
                return None
            return await self._skin_profile_service.get_service_contents_for_task(task, tenant_key=tenant_key)

        if task_type == MojingTaskType.SKIN_DIARY_GENERATION:
            if self._skin_diary_service is None:
                return None
            return await self._skin_diary_service.get_latest_result_for_task(task, tenant_key=tenant_key)

        if task_type in {MojingTaskType.CABINET_PRODUCT_RESEARCH, MojingTaskType.CABINET_PRODUCT_RECORD}:
            product_id = _int_or_none(_field(task, "business_ref_id"))
            if self._skincare_cabinet_service is None or product_id is None:
                return None
            return await self._skincare_cabinet_service.get(product_id=product_id, user_id=tenant_key)

        if task_type == MojingTaskType.DEEP_RESEARCH:
            query = _service_query(task, tenant_key=tenant_key)
            if self._deep_research_service is None or query is None:
                return None
            return await self._deep_research_service.get_service_content(**query)

        output = _value(task, "output_json")
        return output if isinstance(output, dict) and output else None


def _service_query(task: Any, *, tenant_key: str) -> dict[str, str] | None:
    payload = _value(task, "input_json")
    payload = payload if isinstance(payload, dict) else {}
    task_id = _field(task, "task_id")
    user_id = _field(task, "tenant_key") or tenant_key
    session_id = (
        str(payload.get("source_session_id") or "").strip()
        or str(payload.get("origin_session_key") or "").strip()
        or str(payload.get("session_id") or "").strip()
        or _field(task, "session_key")
    )
    message_id = (
        str(payload.get("source_message_id") or "").strip()
        or str(payload.get("message_id") or "").strip()
        or task_id
    )
    if not task_id or not user_id or not session_id or not message_id:
        return None
    return {"task_id": task_id, "user_id": user_id, "session_id": session_id, "message_id": message_id}


def _field(value: Any, key: str) -> str:
    return str(_value(value, key) or "").strip()


def _value(value: Any, key: str) -> Any:
    if isinstance(value, dict):
        return value.get(key)
    return getattr(value, key, None)


def _int_or_none(value: Any) -> int | None:
    try:
        return int(value)
    except (TypeError, ValueError):
        return None

