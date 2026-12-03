"""Proactive message delivery dependencies."""

from __future__ import annotations

from dataclasses import dataclass
from typing import Any

from loguru import logger

from Mojing.config import (
    make_hotgo_agent_message_base_url,
    make_hotgo_agent_message_enabled,
    make_hotgo_agent_message_max_attempts,
    make_hotgo_agent_message_timeout_s,
    make_hotgo_agent_projection_token,
)
from Mojing.delivery import ActivationDeliveryService
from Mojing.delivery.hotgo import HotGoAgentMessageClient


@dataclass(slots=True)
class DeliveryBundle:
    activation_service: ActivationDeliveryService
    hotgo_client: HotGoAgentMessageClient
    projection_enabled: bool


async def build_delivery(*, session_repo: Any) -> DeliveryBundle:
    hotgo_client = HotGoAgentMessageClient(
        base_url=make_hotgo_agent_message_base_url(),
        token=make_hotgo_agent_projection_token(),
        timeout_s=make_hotgo_agent_message_timeout_s(),
    )
    requested = make_hotgo_agent_message_enabled()
    projection_enabled = requested and hotgo_client.enabled
    if requested and not projection_enabled:
        logger.warning(
            "HotGo proactive message projection requested but URL/token configuration is incomplete"
        )

    activation_service = ActivationDeliveryService(
        session_repo=session_repo,
        hotgo_client=hotgo_client,
        projection_enabled=projection_enabled,
        max_attempts=make_hotgo_agent_message_max_attempts(),
    )
    return DeliveryBundle(
        activation_service=activation_service,
        hotgo_client=hotgo_client,
        projection_enabled=projection_enabled,
    )


__all__ = ["DeliveryBundle", "build_delivery"]
