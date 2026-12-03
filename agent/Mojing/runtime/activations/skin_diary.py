from __future__ import annotations

import time

from simpleclaw.runtime import SystemActivationRequest
from Mojing.delivery.cards import result_card
from Mojing.runtime.activations.targeting import resolve_main_activation_session


def build_skin_diary_completion_activation(
    *,
    tenant_key: str,
    source_session_key: str,
    task_id: str,
    result_ref_type: str = "skin_diary_result",
    result_id: str = "",
    result_summary: str = "",
    expires_after_s: int = 600,
) -> SystemActivationRequest | None:
    tenant_key = str(tenant_key or "").strip()
    task_id = str(task_id or "").strip()
    if not tenant_key or not task_id:
        return None

    result_ref_type = str(result_ref_type or "skin_diary_result").strip() or "skin_diary_result"
    result_id = str(result_id or "").strip()
    result_summary = str(result_summary or "").strip()
    expires_at_ms = int(time.time() * 1000) + max(60, int(expires_after_s)) * 1000
    payload_json = {}
    if result_id:
        payload_json["card"] = result_card(
            card_id=f"skin_diary:result:{task_id}",
            source_kind="skin_diary",
            title="肌肤日记",
            body=result_summary or "今日肌肤日记已生成，可查看护肤安排。",
            task_id=task_id,
            result_id=result_id,
            content_id=result_id,
            variant="summary_collapsed",
        )
    return SystemActivationRequest(
        session_key=resolve_main_activation_session(
            tenant_key=tenant_key,
            source_session_key=source_session_key,
        ),
        tenant_key=tenant_key,
        activation_kind="skin_diary_completion",
        task_id=task_id,
        summary=result_summary or "肌肤日记已生成",
        reminder_text=(
            "系统触发：刚刚这次肌肤日记已经生成完成。"
            "只做肌肤日记完成的状态确认，自然告诉用户今天的肌肤日记已经好了，可以去【肌肤日记】页面看今天的护肤安排或这次更新结果。"
            "不要复述图片分析、深度分析报告或其他任务状态，不要作阶段汇总。"
            "不要调用任何工具，不要创建新任务，不要主动追加新的分析流程。"
        ),
        source_session_key=source_session_key,
        business_ref_type=result_ref_type,
        business_ref_id=result_id or None,
        expires_at_ms=expires_at_ms,
        dedupe_key=f"skin_diary_completion:{tenant_key}:{task_id}",
        payload_json=payload_json,
    )
