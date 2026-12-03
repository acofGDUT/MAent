"""Session turn scheduler for ingress-driven main session execution."""

from __future__ import annotations

import asyncio
from typing import Awaitable, Callable

from simpleclaw.runtime.scope_lock import ScopeLockRegistry
from simpleclaw.runtime.session_ingress_protocol import (
    SessionIngressDispatchResult,
    SessionIngressItem,
)
from simpleclaw.runtime.session_ingress_queue import SessionIngressQueue
from simpleclaw.runtime.session_turn_result import SessionTurnResult, SessionTurnResultStore

_TURN_RESULT_TO_INGRESS_MARKER = {
    "delivered": "mark_delivered",
    "dropped": "mark_dropped",
    "superseded": "mark_superseded",
    "expired": "mark_expired",
    "failed": "mark_failed",
}

SessionTurnExecutor = Callable[
    [SessionIngressItem],
    Awaitable[SessionIngressDispatchResult | SessionTurnResult | None],
]
IngressTerminalCallback = Callable[[SessionIngressItem, str], Awaitable[None]]


class SessionTurnScheduler:
    """Drain session ingress items into a real turn runner.

    规则保持极简：

      - 同一个 session_key 永远单消费者
      - 用户消息优先于系统激活消息
      - session busy 时不抢占
      - 过期 / 被更新同类 dedupe_key 覆盖的激活消息不再执行
    """

    def __init__(
        self,
        ingress_queue: SessionIngressQueue,
        execute_turn: SessionTurnExecutor,
        *,
        drain_locks: ScopeLockRegistry | None = None,
        on_terminal: IngressTerminalCallback | None = None,
        result_store: SessionTurnResultStore | None = None,
    ) -> None:
        self._queue = ingress_queue
        self._execute_turn = execute_turn
        self._drain_locks = drain_locks or ScopeLockRegistry()
        self._on_terminal = on_terminal
        self._result_store = result_store
        self._busy_sessions: set[str] = set()
        self._busy_lock = asyncio.Lock()
        self._queue.add_admission_hook(self.should_drop_on_enqueue)

    async def is_idle(self, session_key: str) -> bool:
        async with self._busy_lock:
            return session_key not in self._busy_sessions

    async def is_busy(self, session_key: str) -> bool:
        return not await self.is_idle(session_key)

    async def should_drop_on_enqueue(self, item: SessionIngressItem) -> str | None:
        if item.delivery_policy != "best_effort":
            return None
        if item.preempt_policy not in {
            "drop_if_session_busy",
            "drop_if_session_busy_or_user_arrives",
        }:
            return None
        if await self.is_busy(item.session_key):
            return "best-effort ingress dropped because session was busy at submission"
        return None

    async def drain(self, session_key: str) -> int:
        delivered = 0
        async with self._drain_locks.hold(f"session_ingress:{session_key}"):
            while True:
                if await self.is_busy(session_key):
                    return delivered

                item = await self._queue.claim_next_queued(
                    session_key,
                    summary="dispatching session turn",
                )
                if item is None:
                    return delivered

                if item.is_expired():
                    await self._queue.store.mark_expired(
                        item.ingress_id,
                        summary="session ingress expired before dispatch",
                    )
                    await self._notify_terminal(item, "expired")
                    continue

                if await self._is_superseded(item):
                    await self._queue.store.mark_superseded(
                        item.ingress_id,
                        summary="newer queued ingress with same dedupe_key exists",
                    )
                    await self._notify_terminal(item, "superseded")
                    continue

                if await self._is_preempted(item):
                    await self._queue.store.mark_dropped(
                        item.ingress_id,
                        summary="best-effort ingress dropped because a newer user message arrived",
                    )
                    await self._notify_terminal(item, "dropped")
                    continue

                await self._set_busy(session_key, True)
                try:
                    result = await self._execute_turn(item)
                except Exception as exc:
                    error = str(exc) or exc.__class__.__name__
                    await self._save_result(SessionTurnResult(
                        ingress_id=item.ingress_id,
                        status="failed",
                        error=error,
                    ))
                    await self._queue.store.mark_failed(
                        item.ingress_id,
                        error,
                        summary="session turn execution failed",
                    )
                    await self._notify_terminal(item, "failed")
                else:
                    if isinstance(result, SessionTurnResult):
                        await self._save_result(result)
                        delivered_delta = await self._mark_from_turn_result(item, result)
                        delivered += delivered_delta
                        await self._notify_terminal(item, result.status)
                        continue

                    outcome = result or SessionIngressDispatchResult.delivered()
                    if outcome.status == "dropped":
                        await self._save_result(SessionTurnResult(
                            ingress_id=item.ingress_id,
                            status="dropped",
                        ))
                        await self._queue.store.mark_dropped(
                            item.ingress_id,
                            summary=outcome.summary or "session turn dropped by executor",
                        )
                        await self._notify_terminal(item, "dropped")
                    else:
                        await self._save_result(SessionTurnResult(
                            ingress_id=item.ingress_id,
                            status="delivered",
                        ))
                        await self._queue.store.mark_delivered(
                            item.ingress_id,
                            summary=outcome.summary or f"{item.turn_kind} delivered",
                        )
                        await self._notify_terminal(item, "delivered")
                        delivered += 1
                finally:
                    await self._set_busy(session_key, False)

    async def _is_superseded(self, item: SessionIngressItem) -> bool:
        if item.dedupe_key is None:
            return False
        newer = await self._queue.store.find_newer_queued(
            session_key=item.session_key,
            dedupe_key=item.dedupe_key,
            after_created_at_ms=item.created_at_ms,
            exclude_ingress_id=item.ingress_id,
        )
        return newer is not None

    async def _is_preempted(self, item: SessionIngressItem) -> bool:
        if item.delivery_policy != "best_effort":
            return False
        if item.preempt_policy not in {
            "drop_if_user_arrives",
            "drop_if_session_busy_or_user_arrives",
        }:
            return False
        newer_user_message = await self._queue.store.find_newer_user_message(
            session_key=item.session_key,
            after_created_at_ms=item.created_at_ms,
            exclude_ingress_id=item.ingress_id,
        )
        return newer_user_message is not None

    async def _set_busy(self, session_key: str, busy: bool) -> None:
        async with self._busy_lock:
            if busy:
                self._busy_sessions.add(session_key)
            else:
                self._busy_sessions.discard(session_key)

    async def _notify_terminal(self, item: SessionIngressItem, status: str) -> None:
        if self._on_terminal is None:
            return
        await self._on_terminal(item, status)

    async def _save_result(self, result: SessionTurnResult) -> None:
        if self._result_store is None:
            return
        await self._result_store.save(result)

    async def _mark_from_turn_result(
        self,
        item: SessionIngressItem,
        result: SessionTurnResult,
    ) -> int:
        marker_name = _TURN_RESULT_TO_INGRESS_MARKER.get(result.status)
        if marker_name is None:
            await self._queue.store.mark_failed(
                item.ingress_id,
                f"unsupported session turn result status: {result.status}",
                summary="session turn execution failed",
            )
            return 0

        if result.status == "failed":
            await self._queue.store.mark_failed(
                item.ingress_id,
                result.error or "session turn failed",
                summary="session turn execution failed",
            )
            return 0

        marker = getattr(self._queue.store, marker_name)
        await marker(
            item.ingress_id,
            summary=_turn_result_summary(item, result),
        )
        return 1 if result.status == "delivered" else 0


def _turn_result_summary(item: SessionIngressItem, result: SessionTurnResult) -> str:
    if result.status == "delivered":
        return f"{item.turn_kind} delivered"
    return f"session turn {result.status}"
