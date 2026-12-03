"""Stable prompt provider for WorkItem governance rules."""

from __future__ import annotations

from dataclasses import dataclass

from simpleclaw.context.providers import ContextBuildContext, PromptSection


_WORK_ITEM_RULES = """# WorkItem 治理规则

只在任务需要显式状态治理时使用 WorkItem 工具。

当用户提出一个多步骤、可追踪、目标明确的任务，并且任务具有用户可见交付物、外部副作用、跨轮延续、恢复需求，或需要完成证据时，可以创建 WorkItem。

不要为普通聊天、一次性解释、简单只读查询、工具探索，或每一个很小的 checklist 步骤创建 WorkItem。

WorkItem 用于治理任务承诺和执行状态。Checklist 用于记录当前局部执行步骤。Evidence 用于证明任务进展或完成；不能仅因为模型认为任务完成，就把 WorkItem 标记为 completed。

WorkItem 状态不会直接控制你的下一步动作。它只负责保存任务事实，使用户和运行时可以检查、修补、恢复和验证任务。"""


@dataclass(slots=True)
class WorkItemPromptProvider:
    """Prompt rules explaining when the model should use WorkItem tools."""

    source: str = "work_item_governance_prompt"

    async def collect_stable_prompt(
        self,
        ctx: ContextBuildContext,
    ) -> list[PromptSection]:
        del ctx
        return [PromptSection(content=_WORK_ITEM_RULES, source=self.source)]
