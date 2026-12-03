"""Framework-level tool permission and approval protocol."""

from __future__ import annotations

import asyncio
import hashlib
import json
import time
import uuid
from dataclasses import dataclass
from typing import Any, Literal, Protocol

from simpleclaw.harness.lifecycle import ToolInvocationContext


ToolPermissionBehavior = Literal["allow", "ask", "deny"]
ToolApprovalStatus = Literal["pending", "approved", "denied", "consumed"]


@dataclass(frozen=True, slots=True)
class ToolPermissionDecision:
    """Framework permission result for one concrete tool invocation."""

    behavior: ToolPermissionBehavior
    reason: str = ""

    @classmethod
    def allow(cls, reason: str = "") -> "ToolPermissionDecision":
        return cls(behavior="allow", reason=reason)

    @classmethod
    def ask(cls, reason: str = "") -> "ToolPermissionDecision":
        return cls(behavior="ask", reason=reason)

    @classmethod
    def deny(cls, reason: str = "") -> "ToolPermissionDecision":
        return cls(behavior="deny", reason=reason)


class ToolPermissionPolicy(Protocol):
    """Pluggable policy; applications may add context-specific decisions."""

    async def check(self, ctx: ToolInvocationContext) -> ToolPermissionDecision: ...


class ToolApprovalStore(Protocol):
    """Storage boundary for pending and one-shot approved requests."""

    async def request(
        self,
        ctx: ToolInvocationContext,
        *,
        reason: str,
    ) -> "ToolApprovalRequest": ...

    async def consume_approved(
        self,
        ctx: ToolInvocationContext,
    ) -> "ToolApprovalRequest | None": ...

    async def approve(
        self,
        approval_id: str,
        *,
        decided_by: str | None = None,
        agent_name: str | None = None,
        tenant_key: str | None = None,
        session_key: str | None = None,
    ) -> bool: ...

    async def deny(
        self,
        approval_id: str,
        *,
        decided_by: str | None = None,
        agent_name: str | None = None,
        tenant_key: str | None = None,
        session_key: str | None = None,
    ) -> bool: ...


class MetadataToolPermissionPolicy:
    """Minimal default policy that makes ``requires_approval`` executable."""

    async def check(self, ctx: ToolInvocationContext) -> ToolPermissionDecision:
        if bool(getattr(ctx.tool, "requires_approval", False)):
            return ToolPermissionDecision.ask(
                f"Tool '{ctx.tool_name}' requires user approval before execution"
            )
        return ToolPermissionDecision.allow()


@dataclass(slots=True)
class ToolApprovalRequest:
    approval_id: str
    tool_name: str
    params: dict[str, Any]
    reason: str
    agent_name: str | None
    tenant_key: str | None
    session_key: str | None
    created_at: float
    status: ToolApprovalStatus = "pending"
    decided_by: str | None = None
    decided_at: float | None = None
    _fingerprint: str = ""

    def to_payload(self) -> dict[str, Any]:
        return {
            "approval_id": self.approval_id,
            "tool": self.tool_name,
            "agent": self.agent_name,
            "arguments": dict(self.params),
            "reason": self.reason,
            "status": self.status,
        }


class InMemoryToolApprovalStore:
    """Small single-process approval store with one-shot grants.

    A grant is bound to the runtime lane, tool name, and canonical arguments.
    Retrying with changed arguments creates a different approval request.
    Production applications may replace this with a durable implementation.
    """

    def __init__(self) -> None:
        self._requests: dict[str, ToolApprovalRequest] = {}
        self._by_fingerprint: dict[str, str] = {}
        self._lock = asyncio.Lock()

    async def request(
        self,
        ctx: ToolInvocationContext,
        *,
        reason: str,
    ) -> ToolApprovalRequest:
        fingerprint = _approval_fingerprint(ctx)
        async with self._lock:
            existing_id = self._by_fingerprint.get(fingerprint)
            existing = self._requests.get(existing_id or "")
            if existing is not None and existing.status in {"pending", "approved"}:
                return existing

            request = ToolApprovalRequest(
                approval_id=uuid.uuid4().hex,
                tool_name=ctx.tool_name,
                params=dict(ctx.params),
                reason=reason,
                agent_name=ctx.agent_name,
                tenant_key=ctx.tenant_key,
                session_key=ctx.session_key,
                created_at=time.time(),
                _fingerprint=fingerprint,
            )
            self._requests[request.approval_id] = request
            self._by_fingerprint[fingerprint] = request.approval_id
            return request

    async def consume_approved(
        self,
        ctx: ToolInvocationContext,
    ) -> ToolApprovalRequest | None:
        fingerprint = _approval_fingerprint(ctx)
        async with self._lock:
            approval_id = self._by_fingerprint.get(fingerprint)
            request = self._requests.get(approval_id or "")
            if request is None or request.status != "approved":
                return None
            request.status = "consumed"
            self._by_fingerprint.pop(fingerprint, None)
            return request

    async def approve(
        self,
        approval_id: str,
        *,
        decided_by: str | None = None,
        agent_name: str | None = None,
        tenant_key: str | None = None,
        session_key: str | None = None,
    ) -> bool:
        return await self._decide(
            approval_id,
            status="approved",
            decided_by=decided_by,
            agent_name=agent_name,
            tenant_key=tenant_key,
            session_key=session_key,
        )

    async def deny(
        self,
        approval_id: str,
        *,
        decided_by: str | None = None,
        agent_name: str | None = None,
        tenant_key: str | None = None,
        session_key: str | None = None,
    ) -> bool:
        return await self._decide(
            approval_id,
            status="denied",
            decided_by=decided_by,
            agent_name=agent_name,
            tenant_key=tenant_key,
            session_key=session_key,
        )

    async def get(self, approval_id: str) -> ToolApprovalRequest | None:
        async with self._lock:
            return self._requests.get(approval_id)

    async def _decide(
        self,
        approval_id: str,
        *,
        status: Literal["approved", "denied"],
        decided_by: str | None,
        agent_name: str | None,
        tenant_key: str | None,
        session_key: str | None,
    ) -> bool:
        async with self._lock:
            request = self._requests.get(str(approval_id or "").strip())
            if request is None or request.status != "pending":
                return False
            if agent_name is not None and request.agent_name != str(agent_name or "").strip():
                return False
            if tenant_key is not None and request.tenant_key != str(tenant_key or "").strip():
                return False
            if session_key is not None and request.session_key != str(session_key or "").strip():
                return False
            request.status = status
            request.decided_by = decided_by
            request.decided_at = time.time()
            if status == "denied":
                self._by_fingerprint.pop(request._fingerprint, None)
            return True


def _approval_fingerprint(ctx: ToolInvocationContext) -> str:
    canonical = json.dumps(
        {
            "tenant_key": ctx.tenant_key,
            "session_key": ctx.session_key,
            "origin_session_key": ctx.origin_session_key,
            "tool": ctx.tool_name,
            "agent_name": ctx.agent_name,
            "params": ctx.params,
        },
        ensure_ascii=False,
        sort_keys=True,
        separators=(",", ":"),
        default=str,
    )
    return hashlib.sha256(canonical.encode("utf-8")).hexdigest()
