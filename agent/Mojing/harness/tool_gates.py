"""Mojing before-tool gates."""

from __future__ import annotations

from simpleclaw.harness.lifecycle import ToolGateDecision, ToolInvocationContext

from Mojing.harness.readiness import (
    CapabilityDecision,
    DeepReportReadiness,
    ImageAnalysisReadiness,
    SkinDiaryGenerationReadiness,
)

_IMAGE_ANALYSIS_TOOL = "analyze_image"
_DEEP_REPORT_TOOLS = {"deep_report_chat", "deep_research"}
_DEDUPED_REASONS = {
    "deep_report_running",
    "image_analysis_running",
    "skin_diary_generation_running",
}
_SKIN_DIARY_GENERATION_TOOL = "generate_skin_diary"
_SKIN_DIARY_HANDOFF_TOOL = "notify_skin_diary_chat"


class ImageAnalysisGate:
    """Gate image analysis submission behind active task checks."""

    def __init__(self, readiness: ImageAnalysisReadiness) -> None:
        self._readiness = readiness

    async def before_tool(self, ctx: ToolInvocationContext) -> ToolGateDecision | None:
        if ctx.tool_name != _IMAGE_ANALYSIS_TOOL:
            return None
        tenant_key = str(ctx.tenant_key or ctx.metadata.get("tenant_key") or "").strip()
        decision = await self._readiness.check_analyze_image_submission(tenant_key)
        if decision.allowed:
            return None
        return _to_gate_decision(decision)


class DeepReportGate:
    """Gate deep report delegation/generation behind readiness checks."""

    def __init__(self, readiness: DeepReportReadiness) -> None:
        self._readiness = readiness

    async def before_tool(self, ctx: ToolInvocationContext) -> ToolGateDecision | None:
        if ctx.tool_name not in _DEEP_REPORT_TOOLS:
            return None
        tenant_key = str(ctx.tenant_key or ctx.metadata.get("tenant_key") or "").strip()
        if ctx.tool_name == "deep_research":
            decision = await self._readiness.check_deep_research_generation(tenant_key)
        else:
            decision = await self._readiness.check_deep_report_handoff(tenant_key)
        if decision.allowed:
            return None
        return _to_gate_decision(decision)


class SkinDiaryGenerationGate:
    """Gate skin diary generation behind objective readiness checks."""

    def __init__(self, readiness: SkinDiaryGenerationReadiness) -> None:
        self._readiness = readiness

    async def before_tool(self, ctx: ToolInvocationContext) -> ToolGateDecision | None:
        if ctx.tool_name == _SKIN_DIARY_HANDOFF_TOOL:
            intent = str(ctx.params.get("intent") or "chat").strip()
            if intent != "handoff":
                return None
        elif ctx.tool_name != _SKIN_DIARY_GENERATION_TOOL:
            return None
        tenant_key = str(ctx.tenant_key or ctx.metadata.get("tenant_key") or "").strip()
        if ctx.tool_name == _SKIN_DIARY_HANDOFF_TOOL:
            decision = await self._readiness.check_skin_diary_handoff(tenant_key)
        else:
            decision = await self._readiness.check_generate_skin_diary(
                tenant_key,
                generation_input=ctx.params,
            )
        if decision.allowed:
            return None
        return _to_gate_decision(decision)


def _to_gate_decision(decision: CapabilityDecision) -> ToolGateDecision:
    action = "deduped" if _is_deduped_decision(decision) else "deferred"
    return ToolGateDecision.deny(
        action=action,
        reason=decision.reason,
        phase=decision.phase,
        message_focus=decision.message_focus,
        facts={"capability": decision.capability},
        ok=True,
    )


def _is_deduped_decision(decision: CapabilityDecision) -> bool:
    if decision.reason == "image_analysis_running":
        return decision.capability == "image_analysis"
    return decision.reason in _DEDUPED_REASONS
