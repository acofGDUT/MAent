"""SDK runtime assembly helpers for Mojing."""

from __future__ import annotations

from typing import TYPE_CHECKING

from simpleclaw.sdk import AgentRuntimeBuilder, RuntimeStoreBundle

from Mojing.agent.identity.definition import build_mojing_agent_definition
from Mojing.runtime.agent_assembler import MojingAgentAssembler

if TYPE_CHECKING:
    from simpleclaw.llm.base import LLMProvider
    from simpleclaw.runtime.services import RuntimeServices
    from simpleclaw.sdk import AgentRuntime
    from Mojing.agent.main.main_agent import MainAgent


def build_mojing_sdk_runtime(
    *,
    llm: "LLMProvider",
    main_agent: "MainAgent",
    runtime_services: "RuntimeServices | None" = None,
    stores: RuntimeStoreBundle | None = None,
    tenant_state_repo: object | None = None,
) -> "AgentRuntime":
    """Build a SDK AgentRuntime for Mojing without replacing current routes."""

    builder = AgentRuntimeBuilder().add_agent(
        build_mojing_agent_definition(llm=llm),
    ).with_agent_assembler(
        MojingAgentAssembler(
            main_agent=main_agent,
            tenant_state_repo=tenant_state_repo,
        )
    )
    if stores is not None:
        builder.with_stores(stores)
    if runtime_services is not None:
        builder.with_runtime_services(runtime_services)
    return builder.build()
