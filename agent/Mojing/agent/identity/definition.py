"""SDK AgentDefinition entry point for Mojing."""

from __future__ import annotations

from typing import TYPE_CHECKING, Any

from simpleclaw.sdk import AgentDefinition

if TYPE_CHECKING:
    from simpleclaw.llm.base import LLMProvider


MOJING_AGENT_NAME = "mojing"


def build_mojing_agent_definition(
    *,
    llm: "LLMProvider",
    metadata: dict[str, Any] | None = None,
) -> AgentDefinition:
    """Build the stable SDK identity for the Mojing business agent.

    Runtime stage, prompt surface, device capabilities, and other Mojing
    business facts are intentionally resolved by MojingAgentAssembler per turn.
    """

    return AgentDefinition(
        name=MOJING_AGENT_NAME,
        llm=llm,
        metadata={
            "business": "mojing",
            **dict(metadata or {}),
        },
    )
