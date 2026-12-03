"""Attention provider for pending runtime completion events."""

from __future__ import annotations

from typing import Protocol

from simpleclaw.context.providers import AttentionPacket, AttentionPlacement, ContextBuildContext
from simpleclaw.runtime.completion.event import RuntimeCompletionDeliveryPolicy, RuntimeCompletionEvent
from simpleclaw.runtime.completion.store import RuntimeCompletionEventStore

_ATTENTION_DELIVERY_POLICIES: set[RuntimeCompletionDeliveryPolicy] = {
    "next_turn_context",
    "notify_or_next_turn",
}


class RuntimeCompletionRenderer(Protocol):
    def render(self, event: RuntimeCompletionEvent) -> str: ...


class DefaultRuntimeCompletionRenderer:
    """Plain renderer for framework-level completion reminders."""

    def render(self, event: RuntimeCompletionEvent) -> str:
        lines = [
            "【后台任务完成状态】",
            f"- 任务类型：{event.task_type}",
            f"- 任务状态：{event.status}",
            f"- 摘要：{event.summary}",
        ]
        if event.reminder_text:
            lines.append(f"- 提醒意图：{event.reminder_text}")
        if event.error:
            lines.append(f"- 错误：{event.error}")
        lines.append("请只围绕这条后台任务状态进行回应，不要把它和其他任务状态混合。")
        return "\n".join(lines)


class RuntimeCompletionAttentionProvider:
    """Inject one pending completion event as an attention packet."""

    def __init__(
        self,
        *,
        store: RuntimeCompletionEventStore,
        renderer: RuntimeCompletionRenderer | None = None,
        source: str = "runtime_completion",
        priority: int = 20,
        placement: AttentionPlacement = "after_history",
    ) -> None:
        self._store = store
        self._renderer = renderer or DefaultRuntimeCompletionRenderer()
        self._source = source
        self._priority = priority
        self._placement = placement

    async def collect_attention(self, ctx: ContextBuildContext) -> list[AttentionPacket]:
        event = await self._store.find_oldest_pending(
            tenant_key=ctx.tenant_key,
            session_key=str(ctx.metadata.get("session_key") or ctx.cache_session_key or ""),
            delivery_policies=_ATTENTION_DELIVERY_POLICIES,
        )
        if event is None:
            return []
        if event.is_expired():
            await self._store.mark_expired(event.event_id)
            return []
        content = self._renderer.render(event)
        await self._store.mark_provider_consumed(event.event_id)
        return [
            AttentionPacket(
                content=content,
                source=self._source,
                priority=self._priority,
                lifetime="one_turn",
                placement=self._placement,
                metadata={
                    "completion_event_id": event.event_id,
                    "task_id": event.task_id,
                    "task_type": event.task_type,
                    "status": event.status,
                },
            )
        ]
