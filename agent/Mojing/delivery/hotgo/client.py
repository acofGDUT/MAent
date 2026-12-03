"""HTTP client for HotGo proactive agent messages."""

from __future__ import annotations

from typing import Any

from Mojing.delivery.hotgo.contract import (
    build_hotgo_message_payload,
    parse_hotgo_message_response,
)
from Mojing.delivery.models import ProjectionRequest, ProjectionResult


class HotGoAgentMessageClient:
    def __init__(
        self,
        *,
        base_url: str,
        token: str,
        timeout_s: float = 5.0,
        transport: Any | None = None,
    ) -> None:
        self._base_url = str(base_url or "").strip().rstrip("/")
        self._token = str(token or "").strip()
        self._timeout_s = max(1.0, float(timeout_s or 5.0))
        self._transport = transport

    @property
    def enabled(self) -> bool:
        return bool(self._base_url and self._token)

    async def send(self, request: ProjectionRequest) -> ProjectionResult:
        if not self.enabled:
            raise RuntimeError("HotGo agent message projection is not configured")

        try:
            import httpx
        except ImportError as exc:
            raise RuntimeError("httpx is required for HotGo message projection") from exc

        client_kwargs: dict[str, Any] = {"timeout": self._timeout_s}
        if self._transport is not None:
            client_kwargs["transport"] = self._transport
        headers = {
            "Authorization": f"Bearer {self._token}",
            "Content-Type": "application/json",
        }
        async with httpx.AsyncClient(**client_kwargs) as client:
            response = await client.post(
                f"{self._base_url}/internal/agent/chat-messages",
                headers=headers,
                json=build_hotgo_message_payload(request),
            )
            response.raise_for_status()
            try:
                payload = response.json()
            except ValueError as exc:
                raise RuntimeError("HotGo returned invalid JSON") from exc
        return parse_hotgo_message_response(payload)
