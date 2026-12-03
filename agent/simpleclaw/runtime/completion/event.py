"""Runtime completion event protocol.

RuntimeCompletionEvent is the framework-level fact emitted when an async
runtime task reaches an outcome. It deliberately does not model worker/MQ
execution; it only describes the completed fact that may later be routed to a
provider reminder or a system activation.
"""

from __future__ import annotations

import hashlib
import time
import uuid
from dataclasses import asdict, dataclass, field
from typing import Any, Literal

from simpleclaw.runtime.system_activation import SystemActivationRequest


RuntimeCompletionStatus = Literal[
    "succeeded",  # 后台任务成功完成，业务结果可用。
    "failed",     # 后台任务最终失败，通常需要错误摘要或重试建议。
    "cancelled",  # 后台任务被用户、系统或业务策略取消。
    "timed_out",  # 后台任务执行超时；不同于 completion event 过期未消费。
]
RuntimeCompletionConsumeStatus = Literal[
    "pending",   # 完成事实已记录，仍等待被路由或消费。
    "routed",    # 完成事实已被路由到某个出口，例如 system activation。
    "consumed",  # 完成事实已被某个出口消费，例如 attention/provider 或 activation。
    "dropped",   # 完成事实被策略丢弃，不再进入模型或用户可见出口。
    "expired",   # 完成事实超过有效期，未被消费。
]
RuntimeCompletionDeliveryPolicy = Literal[
    "record_only",        # 只记录完成事实，不进入模型上下文，也不主动提醒用户。
    "next_turn_context",  # 不主动唤醒；在下一轮上下文中作为 attention/provider 注入。
    "notify_when_idle",   # session 空闲时主动提醒；忙时保持 pending，等待后续再路由。
    "notify_or_next_turn",# 空闲时主动提醒；忙时降级为下一轮上下文注入。
    "force_notify",       # 始终尝试主动提醒；是否抢占由 session ingress/scheduler 决定。
    "external_only",      # 只给外部系统/UI 消费，不进入模型上下文或 system activation。
]


def _now_ms() -> int:
    return int(time.time() * 1000)


def make_completion_event_id(
    *,
    tenant_key: str,
    dedupe_key: str | None = None,
) -> str:
    tenant = str(tenant_key or "").strip()
    dedupe = str(dedupe_key or "").strip()
    if tenant and dedupe:
        return hashlib.sha256(f"{tenant}:{dedupe}".encode("utf-8")).hexdigest()[:32]
    return uuid.uuid4().hex


@dataclass(slots=True)
class RuntimeCompletionEvent:
    """A completed async runtime fact waiting for session delivery."""

    tenant_key: str
    session_key: str
    task_id: str
    task_type: str
    status: RuntimeCompletionStatus
    summary: str
    reminder_text: str
    source_session_key: str | None = None
    source_type: str = "runtime_task"
    source_id: str | None = None
    business_ref_type: str | None = None
    business_ref_id: str | None = None
    trace_id: str | None = None
    dedupe_key: str | None = None
    delivery_policy: RuntimeCompletionDeliveryPolicy = "notify_or_next_turn"
    payload_json: dict[str, Any] = field(default_factory=dict)
    consume_status: RuntimeCompletionConsumeStatus = "pending"
    activation_kind: str | None = None
    activation_ingress_id: str | None = None
    consumed_by: str | None = None
    error: str | None = None
    event_id: str = ""
    created_at_ms: int = field(default_factory=_now_ms)
    updated_at_ms: int = field(default_factory=_now_ms)
    expires_at_ms: int | None = None

    def __post_init__(self) -> None:
        self.tenant_key = str(self.tenant_key or "").strip()
        self.session_key = str(self.session_key or "").strip()
        self.task_id = str(self.task_id or "").strip()
        self.task_type = str(self.task_type or "").strip()
        self.summary = str(self.summary or "").strip()
        self.reminder_text = str(self.reminder_text or "").strip()
        self.source_type = str(self.source_type or "runtime_task").strip() or "runtime_task"
        if self.source_id is None:
            self.source_id = self.task_id
        if self.activation_kind is None:
            suffix = "completion" if self.status == "succeeded" else self.status
            self.activation_kind = f"{self.task_type}_{suffix}" if self.task_type else suffix
        if not self.event_id:
            self.event_id = make_completion_event_id(
                tenant_key=self.tenant_key,
                dedupe_key=self.dedupe_key,
            )
        if not self.tenant_key:
            raise ValueError("RuntimeCompletionEvent.tenant_key is required")
        if not self.session_key:
            raise ValueError("RuntimeCompletionEvent.session_key is required")
        if not self.task_id:
            raise ValueError("RuntimeCompletionEvent.task_id is required")
        if not self.task_type:
            raise ValueError("RuntimeCompletionEvent.task_type is required")

    @property
    def effective_source_id(self) -> str:
        return str(self.source_id or self.task_id or "").strip()

    def is_expired(self, now_ms: int | None = None) -> bool:
        if self.expires_at_ms is None:
            return False
        return (now_ms if now_ms is not None else _now_ms()) >= self.expires_at_ms

    def to_activation_request(self) -> SystemActivationRequest:
        payload = dict(self.payload_json or {})
        payload.update({
            "completion_event_id": self.event_id,
            "completion_status": self.status,
            "task_id": self.task_id,
            "task_type": self.task_type,
            "trace_id": self.trace_id,
        })
        return SystemActivationRequest(
            session_key=self.session_key,
            tenant_key=self.tenant_key,
            activation_kind=str(self.activation_kind or ""),
            task_id=self.task_id,
            summary=self.summary,
            reminder_text=self.reminder_text,
            source_type="runtime_task",
            source_id=self.effective_source_id,
            source_session_key=self.source_session_key,
            business_ref_type=self.business_ref_type,
            business_ref_id=self.business_ref_id,
            dedupe_key=self.dedupe_key or self.event_id,
            expires_at_ms=self.expires_at_ms,
            persist_completion_event=False,
            payload_json=payload,
        )

    def to_dict(self) -> dict[str, Any]:
        return asdict(self)
