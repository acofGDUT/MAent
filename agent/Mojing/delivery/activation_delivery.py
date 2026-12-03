"""Project persisted System Activation replies to HotGo."""

from __future__ import annotations

import asyncio
from typing import Any

from loguru import logger

from Mojing.delivery.models import ProjectionRequest


class ActivationDeliveryService:
    def __init__(
        self,
        *,
        session_repo: Any,
        hotgo_client: Any,
        projection_enabled: bool,
        max_attempts: int = 3,
        shutdown_timeout_s: float = 10.0,
    ) -> None:
        self._session_repo = session_repo
        self._hotgo_client = hotgo_client
        self._projection_enabled = bool(projection_enabled)
        self._max_attempts = max(1, int(max_attempts or 3))
        self._shutdown_timeout_s = max(0.1, float(shutdown_timeout_s or 10.0))
        self._pending_tasks: set[asyncio.Task[None]] = set()
        self._closing = False

    @property
    def pending_count(self) -> int:
        return len(self._pending_tasks)

    def schedule_activation_reply(
        self,
        *,
        tenant_key: str,
        internal_session_key: str,
        content: str,
        source_id: str,
        trace_id: str,
        dedupe_key: str,
        card: dict[str, Any] | None = None,
    ) -> bool:
        """Schedule projection without extending the Session Scheduler turn."""
        if not self._projection_enabled:
            return False
        if self._closing:
            logger.warning(
                "HotGo projection rejected because delivery service is stopping: tenant={} session={}",
                tenant_key,
                internal_session_key,
            )
            return False

        task = asyncio.create_task(
            self._deliver_safely(
                tenant_key=tenant_key,
                internal_session_key=internal_session_key,
                content=content,
                source_id=source_id,
                trace_id=trace_id,
                dedupe_key=dedupe_key,
                card=card,
            ),
            name=f"hotgo-projection:{dedupe_key or source_id}",
        )
        self._pending_tasks.add(task)
        task.add_done_callback(self._pending_tasks.discard)
        return True

    async def stop(self) -> None:
        """Stop accepting projections and drain currently scheduled requests."""
        self._closing = True
        pending = tuple(self._pending_tasks)
        if not pending:
            return

        finished, unfinished = await asyncio.wait(
            pending,
            timeout=self._shutdown_timeout_s,
        )
        self._pending_tasks.difference_update(finished)
        for task in unfinished:
            task.cancel()
        if unfinished:
            await asyncio.gather(*unfinished, return_exceptions=True)
            self._pending_tasks.difference_update(unfinished)
            logger.warning(
                "HotGo projection shutdown cancelled pending tasks: count={}",
                len(unfinished),
            )

    async def _deliver_safely(self, **kwargs: Any) -> None:
        try:
            delivered = await self.project_activation_reply(**kwargs)
        except Exception as exc:
            logger.exception(
                "HotGo proactive message projection crashed: tenant={} session={} err={}",
                kwargs.get("tenant_key"),
                kwargs.get("internal_session_key"),
                exc,
            )
            return
        if not delivered:
            logger.error(
                "HotGo proactive message projection was not delivered: tenant={} session={} dedupe_key={}",
                kwargs.get("tenant_key"),
                kwargs.get("internal_session_key"),
                kwargs.get("dedupe_key"),
            )

    async def register_hotgo_route(
        self,
        *,
        tenant_key: str,
        internal_session_key: str,
        external_user_id: str,
        external_session_id: str,
    ) -> None:
        await self._session_repo.upsert_hotgo_delivery_target(
            tenant_key=tenant_key,
            session_key=internal_session_key,
            external_user_id=external_user_id,
            external_session_id=external_session_id,
        )

    async def project_activation_reply(
        self,
        *,
        tenant_key: str,
        internal_session_key: str,
        content: str,
        source_id: str,
        trace_id: str,
        dedupe_key: str,
        card: dict[str, Any] | None = None,
    ) -> bool:
        if not self._projection_enabled:
            return False
        target = await self._session_repo.get_hotgo_delivery_target(
            tenant_key=tenant_key,
            session_key=internal_session_key,
        )
        if target is None:
            logger.warning(
                "HotGo projection skipped because session delivery target is missing: tenant={} session={}",
                tenant_key,
                internal_session_key,
            )
            return False
        effective_dedupe = str(dedupe_key or "").strip() or (
            f"system_activation:{tenant_key}:{internal_session_key}:{source_id}"
        )
        request = ProjectionRequest(
            user_id=target["external_user_id"],
            session_id=target["external_session_id"],
            content=content,
            idempotency_key=effective_dedupe,
            source_type="system_activation",
            source_id=source_id,
            trace_id=trace_id or None,
            card=card,
        )
        for attempt in range(1, self._max_attempts + 1):
            try:
                await self._hotgo_client.send(request)
                return True
            except Exception as exc:
                logger.warning(
                    "HotGo proactive message projection failed: tenant={} session={} attempt={}/{} err={}",
                    tenant_key,
                    internal_session_key,
                    attempt,
                    self._max_attempts,
                    exc,
                )
                if attempt < self._max_attempts:
                    await asyncio.sleep(min(0.25 * (2 ** (attempt - 1)), 2.0))
        return False
