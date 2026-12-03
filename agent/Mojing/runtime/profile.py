"""Mojing per-turn runtime profile for SDK assembly."""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import TYPE_CHECKING, Any

from Mojing.agent.shared.capabilities import AgentCapabilities, capabilities_from_device_context
from Mojing.journey.stages import (
    DEFAULT_JOURNEY_STAGE,
    is_valid_journey_stage,
    normalize_journey_stage,
)

if TYPE_CHECKING:
    from simpleclaw.sdk import AgentTurnContext


@dataclass(frozen=True, slots=True)
class MojingRuntimeProfile:
    """Business profile resolved from one SDK turn context."""

    tenant_key: str
    session_key: str
    origin_session_key: str
    stage: str = DEFAULT_JOURNEY_STAGE
    prompt_surface: str = "app"
    device_id: int | str | None = None
    device_code: str | None = None
    device_enabled: bool = False
    capture_photo_enabled: bool = True
    media: list[str] = field(default_factory=list)
    message_id: str | None = None
    query: str = ""

    @property
    def capabilities(self) -> AgentCapabilities:
        return AgentCapabilities(
            device_enabled=self.device_enabled,
            capture_photo_enabled=self.capture_photo_enabled,
            prompt_surface=self.prompt_surface,
        )

    def as_context_metadata(self) -> dict[str, Any]:
        return {
            "tenant_key": self.tenant_key,
            "session_key": self.session_key,
            "origin_session_key": self.origin_session_key,
            "stage": self.stage,
            "prompt_surface": self.prompt_surface,
            "device_id": self.device_id,
            "device_code": self.device_code,
            "device_enabled": self.device_enabled,
            "capture_photo_enabled": self.capture_photo_enabled,
            "media": list(self.media),
            "message_id": self.message_id,
            "query": self.query,
        }


class MojingRuntimeProfileResolver:
    """Resolve Mojing business profile from SDK turn context and tenant state."""

    def __init__(self, *, tenant_state_repo: object | None = None) -> None:
        self._tenant_state_repo = tenant_state_repo

    async def resolve(self, turn_context: "AgentTurnContext") -> MojingRuntimeProfile:
        payload = dict(turn_context.payload_json or {})
        metadata = dict(turn_context.metadata or {})
        tenant_key = str(turn_context.tenant_key or payload.get("tenant_key") or "").strip()
        session_key = str(turn_context.session_key or payload.get("session_key") or "").strip()

        stage = await self._resolve_stage(tenant_key, payload=payload, metadata=metadata)
        device = _dict_value(payload.get("device"))
        capabilities_payload = _dict_value(payload.get("capabilities"))

        device_id = _first_value(
            payload.get("device_id"),
            device.get("device_id"),
            metadata.get("device_id"),
        )
        device_code = _optional_str(_first_value(
            payload.get("device_code"),
            device.get("device_code"),
            metadata.get("device_code"),
        )) or None
        prompt_surface = _optional_str(_first_value(
            payload.get("prompt_surface"),
            metadata.get("prompt_surface"),
            payload.get("surface"),
            metadata.get("surface"),
        )) or "app"
        capture_photo_enabled = _bool_value(
            _first_value(
                payload.get("capture_photo_enabled"),
                capabilities_payload.get("capture_photo_enabled"),
                metadata.get("capture_photo_enabled"),
            ),
            default=True,
        )
        caps = capabilities_from_device_context(
            device_id=device_id,
            device_code=device_code,
            prompt_surface=prompt_surface,
            capture_photo_enabled=capture_photo_enabled,
        )

        origin_session_key = _optional_str(_first_value(
            payload.get("origin_session_key"),
            metadata.get("origin_session_key"),
            payload.get("session_id"),
        )) or session_key
        media = _string_list(_first_value(payload.get("media"), payload.get("images"), metadata.get("media")))
        message_id = _optional_str(_first_value(
            payload.get("message_id"),
            metadata.get("message_id"),
        )) or None
        query = _optional_str(_first_value(
            payload.get("query"),
            payload.get("content"),
            payload.get("message"),
            payload.get("text"),
            metadata.get("query"),
        ))

        return MojingRuntimeProfile(
            tenant_key=tenant_key,
            session_key=session_key,
            origin_session_key=origin_session_key,
            stage=stage,
            prompt_surface=caps.prompt_surface,
            device_id=device_id,
            device_code=device_code,
            device_enabled=caps.device_enabled,
            capture_photo_enabled=caps.capture_photo_enabled,
            media=media,
            message_id=message_id,
            query=query,
        )

    async def _resolve_stage(
        self,
        tenant_key: str,
        *,
        payload: dict[str, Any],
        metadata: dict[str, Any],
    ) -> str:
        explicit = _normalize_stage(_first_value(
            payload.get("stage"),
            payload.get("journey_stage"),
            metadata.get("stage"),
            metadata.get("journey_stage"),
        ))
        if explicit:
            return explicit
        repo = self._tenant_state_repo
        if repo is not None and hasattr(repo, "get_stage") and tenant_key:
            try:
                return normalize_journey_stage(await repo.get_stage(tenant_key))
            except Exception:
                return DEFAULT_JOURNEY_STAGE
        return DEFAULT_JOURNEY_STAGE


def _normalize_stage(value: object) -> str:
    stage = _optional_str(value).lower()
    return stage if is_valid_journey_stage(stage) else ""


def _dict_value(value: object) -> dict[str, Any]:
    return dict(value) if isinstance(value, dict) else {}


def _optional_str(value: object) -> str:
    return str(value).strip() if value is not None else ""


def _first_value(*values: object) -> object:
    for value in values:
        if value is None:
            continue
        if isinstance(value, str) and not value.strip():
            continue
        return value
    return None


def _bool_value(value: object, *, default: bool) -> bool:
    if value is None:
        return default
    if isinstance(value, bool):
        return value
    text = str(value).strip().lower()
    if text in {"1", "true", "yes", "y", "on"}:
        return True
    if text in {"0", "false", "no", "n", "off"}:
        return False
    return default


def _string_list(value: object) -> list[str]:
    if value is None:
        return []
    if isinstance(value, str):
        item = value.strip()
        return [item] if item else []
    if isinstance(value, list):
        return [str(item).strip() for item in value if str(item or "").strip()]
    return []
