"""Session-level entry points for the Runtime SDK."""

from __future__ import annotations

from typing import TYPE_CHECKING

from simpleclaw.runtime.session_ingress_protocol import SessionIngressItem, SessionIngressReceipt
from simpleclaw.runtime.session_turn_result import SessionTurnResult, SessionTurnResultStatus
from simpleclaw.runtime.system_activation import SystemActivationRequest

if TYPE_CHECKING:
    from simpleclaw.sdk.definition import AgentDefinition
    from simpleclaw.sdk.runtime import AgentRuntime


class AgentSession:
    """Tenant/session-scoped entry point into an assembled AgentRuntime."""

    def __init__(
        self,
        *,
        runtime: "AgentRuntime",
        definition: "AgentDefinition",
        tenant_key: str,
        session_key: str,
    ) -> None:
        self._runtime = runtime
        self._definition = definition
        self.tenant_key = str(tenant_key or "").strip()
        self.session_key = str(session_key or "").strip()
        if not self.tenant_key:
            raise ValueError("tenant_key is required")
        if not self.session_key:
            raise ValueError("session_key is required")

    @property
    def agent_name(self) -> str:
        return self._definition.name

    async def approve_tool_call(
        self,
        approval_id: str,
        *,
        decided_by: str | None = None,
    ) -> bool:
        store = self._runtime.stores.tool_approval_store
        if store is None:
            raise RuntimeError("tool approval store is not configured")
        return await store.approve(
            approval_id,
            decided_by=decided_by,
            agent_name=self.agent_name,
            tenant_key=self.tenant_key,
            session_key=self.session_key,
        )

    async def deny_tool_call(
        self,
        approval_id: str,
        *,
        decided_by: str | None = None,
    ) -> bool:
        store = self._runtime.stores.tool_approval_store
        if store is None:
            raise RuntimeError("tool approval store is not configured")
        return await store.deny(
            approval_id,
            decided_by=decided_by,
            agent_name=self.agent_name,
            tenant_key=self.tenant_key,
            session_key=self.session_key,
        )

    async def submit_user_message(
        self,
        content: str,
        *,
        source: str = "sdk",
        payload_json: dict | None = None,
        drain: bool = True,
    ) -> SessionTurnResult | SessionIngressReceipt:
        item = SessionIngressItem.user_message(
            session_key=self.session_key,
            tenant_key=self.tenant_key,
            content=content,
            source=source,
            payload_json={
                "agent": self.agent_name,
                **dict(payload_json or {}),
            },
        )
        queued = await self._runtime.ingress_queue.enqueue(item)
        if not drain or self._runtime.scheduler is None:
            return await self._receipt_for_ingress(queued)
        await self._runtime.scheduler.drain(self.session_key)
        return await self._result_for_ingress(queued)

    async def submit_system_activation(
        self,
        request: SystemActivationRequest,
        *,
        drain: bool = True,
    ) -> SessionTurnResult | SessionIngressReceipt:
        payload = request.to_payload()
        payload.setdefault("agent", self.agent_name)
        item = SessionIngressItem.system_activation(
            session_key=request.session_key,
            tenant_key=request.tenant_key,
            payload_json=payload,
            source=request.source_type,
            priority=request.priority,
            delivery_policy=request.delivery_policy,
            preempt_policy=request.preempt_policy,
            dedupe_key=request.dedupe_key,
            expires_at_ms=request.expires_at_ms,
            summary=request.summary,
        )
        queued = await self._runtime.ingress_queue.enqueue(item)
        if not drain or self._runtime.scheduler is None:
            return await self._receipt_for_ingress(queued)
        await self._runtime.scheduler.drain(request.session_key)
        return await self._result_for_ingress(queued)

    async def _receipt_for_ingress(self, item: SessionIngressItem) -> SessionIngressReceipt:
        stored = await self._runtime.ingress_queue.store.get(item.ingress_id)
        return SessionIngressReceipt.from_item(stored or item)

    async def _result_for_ingress(self, item: SessionIngressItem) -> SessionTurnResult:
        result_store = self._runtime.stores.session_turn_result_store
        if result_store is not None:
            result = await result_store.get(item.ingress_id)
            if result is not None:
                return result
        stored = await self._runtime.ingress_queue.store.get(item.ingress_id)
        status = stored.status if stored is not None else item.status
        error = stored.error if stored is not None else item.error
        return SessionTurnResult(
            ingress_id=item.ingress_id,
            status=_turn_result_status(status),
            error=error,
        )


def _turn_result_status(status: str) -> SessionTurnResultStatus:
    if status in {"delivered", "dropped", "superseded", "expired", "failed"}:
        return status  # type: ignore[return-value]
    return "failed"
