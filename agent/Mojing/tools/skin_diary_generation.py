"""Agent-side durable tool for requesting external SkinDiary generation."""

from __future__ import annotations

import json
from typing import Any

from loguru import logger

from simpleclaw.runtime.task_protocol import TaskEnvelope, make_trace_id
from simpleclaw.tools.base import Tool, ToolResult

from Mojing.services.skin_profile_context import resolve_latest_skin_profile_context
from Mojing.runtime.streams import MojingTaskStream
from Mojing.runtime.task_types import MojingTaskType
from Mojing.runtime.tool_runtime.results import tool_submitted
from Mojing.delivery.cards import task_card
from Mojing.storage.document_repo import DocumentRepository


class GenerateSkinDiaryTool(Tool):
    """Submit a skin diary generation RuntimeTask for the external SkinDiary service."""

    name = "generate_skin_diary"
    description = (
        "Generate or refresh the user's skin diary after the current skin analysis prerequisites are ready. "
        "This submits an asynchronous task and does not return the final diary immediately."
    )
    parameters = {
        "type": "object",
        "properties": {
            "diary_date": {
                "type": "string",
                "description": "Optional business date in YYYY-MM-DD when the user explicitly specifies it.",
            },
            "diary_slot": {
                "type": "string",
                "description": "Optional diary slot, such as morning, midday, evening, or manual.",
            },
            "regeneration_reason": {
                "type": "string",
                "description": "Required when refreshing an existing diary; summarize why a new version is needed.",
            },
        },
        "required": [],
    }

    needs_followup = True
    execution_mode = "durable"
    durable_action = "submitted"
    tool_category = "async_task"

    def __init__(
        self,
        *,
        document_repo: DocumentRepository,
        runtime_task_repo: Any | None = None,
        skin_profile_repo: Any | None = None,
        estimated_total_min: int = 3,
    ) -> None:
        self._document_repo = document_repo
        self._runtime_task_repo = runtime_task_repo
        self._skin_profile_repo = skin_profile_repo
        self._estimated_total_min = max(1, int(estimated_total_min))
        self._tenant_key = "__default__"
        self._session_key = "skin_diary:__default__"
        self._origin_session_key = ""
        self._query = ""
        self._message_id: str | None = None
        self._handoff_contract: dict[str, Any] = {}

    def set_context(
        self,
        *,
        tenant_key: str = "",
        session_key: str = "",
        origin_session_key: str = "",
        query: str = "",
        message_id: str | None = None,
        handoff_contract: dict[str, Any] | None = None,
        **_,
    ) -> None:
        if tenant_key:
            self._tenant_key = tenant_key
        if session_key:
            self._session_key = session_key
        self._origin_session_key = str(origin_session_key or "").strip()
        self._query = str(query or "").strip()
        self._message_id = message_id
        self._handoff_contract = dict(handoff_contract or {})

    async def prepare_task(self, **params: Any) -> TaskEnvelope | ToolResult:
        tenant_key = str(self._tenant_key or "").strip()
        if not tenant_key or tenant_key == "__default__":
            return ToolResult(
                content=json.dumps({"ok": False, "error": "missing tenant context"}, ensure_ascii=False),
                ok=False,
            )

        user_md = await self._document_repo.get(tenant_key, "USER.md") or ""
        if not user_md.strip():
            return ToolResult(
                content=json.dumps({"ok": False, "error": "missing USER.md"}, ensure_ascii=False),
                ok=False,
            )

        trace_id = make_trace_id()
        session_id = self._origin_session_key or self._session_key or f"skin_diary:{tenant_key}"
        message_id = str(self._message_id or "").strip()
        generation_input = _generation_input(params)
        payload: dict[str, Any] = {
            "tenant_key": tenant_key,
            "user_id": tenant_key,
            "session_key": self._session_key,
            "session_id": session_id,
            "origin_session_key": self._origin_session_key,
            "message_id": message_id,
            "query": self._query,
            "user_md": user_md,
            "generation_input": generation_input,
            "source": "skin_diary_subagent",
            "action_key": "skin_diary.handoff",
        }
        if generation_input.get("diary_date"):
            payload["diary_date"] = generation_input["diary_date"]
        if generation_input.get("diary_slot"):
            payload["diary_slot"] = generation_input["diary_slot"]
        if generation_input.get("regeneration_reason"):
            payload["generation_reason"] = generation_input["regeneration_reason"]
        source_task_id = str(self._handoff_contract.get("source_task_id") or "").strip()
        if source_task_id:
            payload["source_task_id"] = source_task_id
        skin_profile_context = await resolve_latest_skin_profile_context(
            tenant_key=tenant_key,
            runtime_task_repo=self._runtime_task_repo,
            skin_profile_repo=self._skin_profile_repo,
            source_task_id=source_task_id,
        )
        if skin_profile_context:
            payload["skin_profile"] = skin_profile_context
            payload.setdefault("profile_id", skin_profile_context.get("profile_id"))

        return TaskEnvelope(
            task_type=MojingTaskType.SKIN_DIARY_GENERATION,
            payload=payload,
            stream=MojingTaskStream.SKIN_DIARY,
            tenant_key=tenant_key,
            session_key=self._session_key,
            scope_key=f"{MojingTaskType.SKIN_DIARY_GENERATION}:{tenant_key}",
            trace_id=trace_id,
            service_role="mojing:skin-diary",
        )

    async def on_task_submitted(self, task: TaskEnvelope, queue_id: str) -> None:
        logger.info(
            "generate_skin_diary queued: tenant={} session_key={} task_id={} queue_id={}",
            self._tenant_key,
            self._session_key,
            task.task_id,
            queue_id,
        )

    def durable_result(self, task: TaskEnvelope, queue_id: str) -> ToolResult:
        return tool_submitted(
            tool=self.name,
            task_id=task.task_id,
            queue_id=queue_id,
            estimated_minutes=self._estimated_total_min,
            where="肌肤日记卡片",
            message_focus=(
                f"新版肌肤日记已提交生成，预计 {self._estimated_total_min} 分钟内完成。"
                "请告诉用户正在生成中；不要说结果已经生成完成。"
            ),
            card=task_card(
                card_id=f"skin_diary:task:{task.task_id}",
                source_kind="skin_diary",
                title="肌肤日记",
                body="正在生成肌肤日记，完成后可在这里查看。",
                task_id=task.task_id,
                status="active",
                progress_percent=0,
                retryable=True,
            ),
        )


def _generation_input(params: dict[str, Any]) -> dict[str, str]:
    result: dict[str, str] = {}
    for key in ("diary_date", "diary_slot", "regeneration_reason"):
        value = str(params.get(key) or "").strip()
        if value:
            result[key] = value
    return result
