"""Session and turn state used by the tool-governance pipeline."""

from __future__ import annotations

import asyncio
from dataclasses import dataclass
from typing import TYPE_CHECKING, Protocol, Sequence

from simpleclaw.tools.base import Tool
from simpleclaw.tools.catalog import ToolAvailabilityState, ToolExposureState

if TYPE_CHECKING:
    from simpleclaw.sdk.assembler import AgentTurnContext


class ToolAvailabilityPolicy(Protocol):
    """Resolve a fresh availability snapshot for one turn."""

    async def resolve(
        self,
        turn_context: "AgentTurnContext",
        tools: Sequence[Tool],
    ) -> ToolAvailabilityState: ...


@dataclass(slots=True)
class DefaultToolAvailabilityPolicy:
    """Default policy: all tools are eligible except explicit static disables."""

    disabled_tools: set[str]

    def __init__(self, disabled_tools: set[str] | None = None) -> None:
        self.disabled_tools = set(disabled_tools or set())

    async def resolve(
        self,
        turn_context: "AgentTurnContext",
        tools: Sequence[Tool],
    ) -> ToolAvailabilityState:
        del turn_context, tools
        return ToolAvailabilityState(disabled_tools=set(self.disabled_tools))


class ToolStateStore(Protocol):
    """Persistence boundary for session-scoped tool exposure state."""

    async def load_exposure(
        self,
        *,
        tenant_key: str,
        session_key: str,
        agent_name: str,
    ) -> ToolExposureState | None: ...

    async def save_exposure(
        self,
        *,
        tenant_key: str,
        session_key: str,
        agent_name: str,
        state: ToolExposureState,
    ) -> None: ...


class InMemoryToolStateStore:
    """Process-local ToolStateStore suitable for development and tests."""

    def __init__(self) -> None:
        self._states: dict[tuple[str, str, str], ToolExposureState] = {}
        self._lock = asyncio.Lock()

    async def load_exposure(
        self,
        *,
        tenant_key: str,
        session_key: str,
        agent_name: str,
    ) -> ToolExposureState | None:
        key = _state_key(tenant_key, session_key, agent_name)
        async with self._lock:
            state = self._states.get(key)
            return _clone_exposure(state) if state is not None else None

    async def save_exposure(
        self,
        *,
        tenant_key: str,
        session_key: str,
        agent_name: str,
        state: ToolExposureState,
    ) -> None:
        key = _state_key(tenant_key, session_key, agent_name)
        async with self._lock:
            self._states[key] = _clone_exposure(state)


def _state_key(tenant_key: str, session_key: str, agent_name: str) -> tuple[str, str, str]:
    return (
        str(tenant_key or "").strip(),
        str(session_key or "").strip(),
        str(agent_name or "").strip(),
    )


def _clone_exposure(state: ToolExposureState) -> ToolExposureState:
    return ToolExposureState(
        exposed_tools=set(state.exposed_tools),
        discovered_tools=set(state.discovered_tools),
        version=state.version,
    )
