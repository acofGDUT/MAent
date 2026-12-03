"""Deep report context and attention providers."""

from __future__ import annotations

from dataclasses import dataclass
from typing import TYPE_CHECKING, Any

from simpleclaw.context.providers import (
    AttentionPacket,
    ContextBuildContext,
    ContextSection,
)

from Mojing.context.providers import DocumentContextProvider, DocumentContextSpec
from Mojing.harness.readiness.base import normalize_status
from Mojing.runtime.task_types import MojingTaskType
from Mojing.services.deep_research import compact_deep_research_content

if TYPE_CHECKING:
    from Mojing.services.deep_research import DeepResearchServiceClient
    from Mojing.storage.runtime_task_repo import RuntimeTaskRepository


_ACTIVE_DEEP_RESEARCH_STATUSES = {"queued", "pending_dispatch", "running", "wait_external"}


def deep_report_document_provider(document_repo: Any) -> DocumentContextProvider:
    """Dynamic tenant documents used by the deep report sub-agent."""

    return DocumentContextProvider(
        document_repo=document_repo,
        specs=[
            DocumentContextSpec("USER.md", _plain_document),
            DocumentContextSpec("SOUL.md", _format_soul_document),
        ],
        source="deep_report_documents",
    )


@dataclass(slots=True)
class DeepReportResultContextProvider:
    """Inject the latest DeepResearch result as lightweight dynamic context."""

    runtime_task_repo: "RuntimeTaskRepository | None" = None
    deep_research_service: "DeepResearchServiceClient | None" = None
    source: str = "deep_report_result"

    async def collect_dynamic_context(
        self,
        ctx: ContextBuildContext,
    ) -> list[ContextSection]:
        latest_task = await self._latest_deep_research_task(ctx.tenant_key)
        generation_active = _task_status(latest_task) in _ACTIVE_DEEP_RESEARCH_STATUSES
        result_task = await self._result_task(
            tenant_key=ctx.tenant_key,
            latest_task=latest_task,
            generation_active=generation_active,
        )
        if result_task is None:
            return []

        content = await self._external_content(ctx.tenant_key, result_task)
        if not content:
            return []
        formatted = _format_deep_report_result(content, generation_active=generation_active)
        if not formatted.strip():
            return []
        return [ContextSection(content=formatted, source=self.source)]

    async def _latest_deep_research_task(self, tenant_key: str) -> dict[str, Any] | None:
        if self.runtime_task_repo is None:
            return None
        try:
            return await self.runtime_task_repo.find_latest_task_for(
                tenant_key=tenant_key,
                task_type=MojingTaskType.DEEP_RESEARCH,
            )
        except Exception:
            return None

    async def _latest_succeeded_deep_research_task(self, tenant_key: str) -> dict[str, Any] | None:
        if self.runtime_task_repo is None:
            return None
        finder = getattr(self.runtime_task_repo, "find_latest_succeeded_task_for", None)
        if finder is None:
            return None
        try:
            return await finder(
                tenant_key=tenant_key,
                task_type=MojingTaskType.DEEP_RESEARCH,
            )
        except Exception:
            return None

    async def _result_task(
        self,
        *,
        tenant_key: str,
        latest_task: dict[str, Any] | None,
        generation_active: bool,
    ) -> dict[str, Any] | None:
        if generation_active:
            return await self._latest_succeeded_deep_research_task(tenant_key)
        if _task_status(latest_task) == "succeeded":
            return latest_task
        return await self._latest_succeeded_deep_research_task(tenant_key)

    async def _external_content(self, tenant_key: str, task: dict[str, Any]) -> dict[str, Any]:
        compact = _compact_from_task_output(task)
        if compact:
            return compact
        if self.deep_research_service is None:
            return {}
        task_id = _text(task.get("task_id"))
        payload = _dict(task.get("payload") or task.get("payload_json") or task.get("input_json"))
        session_id = _text(
            payload.get("session_id")
            or payload.get("origin_session_key")
            or task.get("session_key")
        )
        message_id = _text(payload.get("message_id") or payload.get("source_message_id") or task.get("message_id"))
        if not task_id or not tenant_key or not session_id or not message_id:
            return {}
        raw = await self.deep_research_service.get_service_content(
            task_id=task_id,
            user_id=tenant_key,
            session_id=session_id,
            message_id=message_id,
        )
        return compact_deep_research_content(raw)


@dataclass(slots=True)
class DeepReportHandoffContractAttentionProvider:
    """Translate structured handoff contracts into one-turn execution attention."""

    source: str = "deep_report_handoff_contract"
    priority: int = 85
    placement: str = "before_last_user"

    async def collect_attention(
        self,
        ctx: ContextBuildContext,
    ) -> list[AttentionPacket]:
        contract = ctx.metadata.get("handoff_contract")
        if not isinstance(contract, dict) or not contract:
            return []
        if str(contract.get("kind") or "").strip() != "deep_report":
            return []

        intent = str(contract.get("intent") or "").strip() or "chat"
        required_tool = str(contract.get("required_tool") or "").strip()
        if required_tool != "deep_research":
            content = (
                "【当前深度报告转交】主 Agent 把用户这句话转交给深度报告助手继续回答。"
                f"当前意图是 {intent}。"
                "请基于已注入的用户画像、当前可用工具状态和用户原话回答。"
                "不要主动调用 `deep_research`。"
            )
            return [AttentionPacket(
                content=content,
                source=self.source,
                priority=self.priority,
                lifetime="one_turn",
                placement=self.placement,
                metadata={
                    "intent": intent,
                    "required_tool": required_tool,
                },
            )]

        forbid_claiming = bool(contract.get("forbid_claiming_completion_without_tool"))
        content = (
            "【当前深度报告工具任务】主 Agent 已判断用户明确需要生成、刷新或重生成深度分析报告。"
            f"当前意图是 {intent}。"
            "本轮优先目标：直接调用 `deep_research`。"
            "不要先展示已有深度报告，不要直接输出完整报告结论。"
        )
        if forbid_claiming:
            content += "在未调用 `deep_research` 前，不要说深度报告已经进入生成队列，也不要说报告已经生成。"
        content += "只有当工具返回 deferred/deduped/failed 时，才根据工具反馈自然回复。"

        return [AttentionPacket(
            content=content,
            source=self.source,
            priority=self.priority,
            lifetime="one_turn",
            placement=self.placement,
            metadata={
                "intent": intent,
                "required_tool": required_tool,
            },
        )]


def _plain_document(content: str) -> str:
    return content.strip()


def _format_soul_document(content: str) -> str:
    return (
        "【用户沟通偏好 / 红线 · SOUL.md】\n"
        "以下是该用户明确表达过的长期沟通偏好、硬拒或红线，本轮回复要遵守；"
        "若她自己重新起头某条红线，可以接，但不要绕回劝说：\n\n"
        + content.strip()
    )


def _format_deep_report_result(content: dict[str, Any], *, generation_active: bool) -> str:
    lines = ["【当前可用深度分析报告】"]
    if generation_active:
        lines.append("当前还有一份新的深度报告正在生成中；以下是最近一份已完成报告的轻量摘要。")
    title = _text(content.get("title"))
    summary = _text(content.get("summary"))
    content_date = _text(content.get("content_date"))
    version = _text(content.get("version"))
    markdown_preview = _text(content.get("content_markdown_preview"))
    selected_preview = _text(content.get("selected_content_preview"))
    if title:
        lines.append(f"- 标题：{title}")
    if content_date:
        lines.append(f"- 报告日期：{content_date}")
    if version:
        lines.append(f"- 版本：{version}")
    if summary:
        lines.append(f"- 摘要：{summary}")
    if markdown_preview:
        lines.append("\n报告正文预览：")
        lines.append(markdown_preview[:1500])
    if selected_preview:
        lines.append("\n报告裁剪内容：")
        lines.append(selected_preview[:5000])
    lines.append("\n使用要求：如果用户询问已有深度报告，可以基于以上内容回答；如果用户明确要求生成新版，仍需调用 `deep_research`。")
    return "\n".join(lines)


def _compact_from_task_output(task: dict[str, Any]) -> dict[str, Any]:
    output = _dict(task.get("output_json") or task.get("output"))
    deep_output = _dict(output.get("deepResearch"))
    content = _dict(deep_output.get("serviceContent"))
    return content


def _task_status(task: dict[str, Any] | None) -> str:
    if not task:
        return ""
    return normalize_status(task.get("status"))


def _dict(value: Any) -> dict[str, Any]:
    if isinstance(value, dict):
        return value
    return {}


def _text(value: Any) -> str:
    return str(value or "").strip()
