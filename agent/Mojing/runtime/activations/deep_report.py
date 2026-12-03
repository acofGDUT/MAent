from __future__ import annotations

from simpleclaw.runtime import SystemActivationRequest
from Mojing.delivery.cards import result_card
from Mojing.runtime.activations.targeting import resolve_main_activation_session


def build_deep_report_completion_activation(
    *,
    tenant_key: str,
    source_session_key: str,
    task_id: str,
    report_id: str = "",
) -> SystemActivationRequest | None:
    tenant_key = str(tenant_key or "").strip()
    task_id = str(task_id or "").strip()
    if not tenant_key or not task_id:
        return None

    report_id = str(report_id or "").strip()
    payload_json = {}
    if report_id:
        payload_json["card"] = result_card(
            card_id=f"deep_report:result:{task_id}",
            source_kind="deep_report",
            title="深度报告",
            body="深度报告已生成，可查看完整内容。",
            task_id=task_id,
            result_id=report_id,
            content_id=report_id,
            variant="summary_collapsed",
        )
    return SystemActivationRequest(
        session_key=resolve_main_activation_session(
            tenant_key=tenant_key,
            source_session_key=source_session_key,
        ),
        tenant_key=tenant_key,
        activation_kind="deep_report_completion",
        task_id=task_id,
        summary="深度分析报告已生成，可提醒用户查看结果",
        reminder_text=(
            "系统触发：深度分析报告已经生成完成。"
            "只做深度分析报告完成的状态确认，提醒用户可前往「我的报告」页面或深度分析报告会话查看结果。"
            "不要提图片分析、肌肤日记或其他任务的完成/处理中/失败状态，不要作阶段汇总。"
            "不要调用任何工具，不要创建新任务，不要主动追加新的分析流程。"
        ),
        source_session_key=source_session_key,
        business_ref_type="deep_report",
        business_ref_id=report_id or None,
        dedupe_key=f"deep_report_completion:{tenant_key}:{task_id}",
        payload_json=payload_json,
    )
