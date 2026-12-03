"""Journey progression orchestration.

This module owns business stage changes and hot-swapping active session overlays.
Runtime completion handlers should only report business facts to this service.
"""

from __future__ import annotations

from dataclasses import dataclass
from typing import Any

from loguru import logger

from Mojing.journey.rules import record_journey_event


@dataclass(frozen=True, slots=True)
class JourneyProgressionResult:
    tenant_key: str
    event: str
    stage_before: str
    stage_after: str
    overlay_swapped: int = 0

    @property
    def promoted(self) -> bool:
        return self.stage_before != self.stage_after


class JourneyProgressionService:
    """Record journey events and refresh active session prompt overlays."""

    def __init__(
        self,
        *,
        tenant_state_repo: Any,
        sessions: Any | None = None,
    ) -> None:
        self._tenant_state_repo = tenant_state_repo
        self._sessions = sessions

    async def record_skin_diary_generated(self, tenant_key: str) -> JourneyProgressionResult | None:
        return await self.record_event(tenant_key, "skin_diary_generated")

    async def record_event(self, tenant_key: str, event: str) -> JourneyProgressionResult | None:
        tenant_key = str(tenant_key or "").strip()
        event = str(event or "").strip()
        if not tenant_key or not event:
            return None

        stage_before, stage_after = await record_journey_event(
            self._tenant_state_repo,
            tenant_key,
            event,
        )
        overlay_swapped = 0
        if stage_after != stage_before and self._sessions is not None:
            overlay_swapped = await self._sessions.swap_tenant_overlay(tenant_key, stage_after)
            logger.info(
                "journey progressed: tenant={} event={} {} -> {} overlay_swapped={}",
                tenant_key,
                event,
                stage_before,
                stage_after,
                overlay_swapped,
            )
        else:
            logger.info(
                "journey event recorded: tenant={} event={} stage={}",
                tenant_key,
                event,
                stage_after,
            )
        return JourneyProgressionResult(
            tenant_key=tenant_key,
            event=event,
            stage_before=stage_before,
            stage_after=stage_after,
            overlay_swapped=overlay_swapped,
        )
