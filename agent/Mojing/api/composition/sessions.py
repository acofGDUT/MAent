"""Dream, memory, and session-store composition for Mojing."""

from __future__ import annotations

from dataclasses import dataclass
from typing import Any, Callable

from loguru import logger

from simpleclaw.context.compressor import ContextCompressor
from simpleclaw.dream import DreamScheduler

from Mojing.agent.memory.memory_extract import make_memory_extract_submitter
from Mojing.api.composition.agents import AgentBundle
from Mojing.api.composition.infrastructure import InfrastructureBundle
from Mojing.runtime.dream import DreamWakeupService, MojingDreamAdmissionContextBuilder
from Mojing.runtime.streams import MojingTaskStream
from Mojing.runtime.task_types import MojingTaskType
from Mojing.storage.session_store import SessionStore
from Mojing.storage.subagent_store import SubagentStore


@dataclass(slots=True)
class SessionBundle:
    sessions: SessionStore
    subagent_store: SubagentStore
    dream_scheduler: DreamScheduler
    dream_wakeup: DreamWakeupService


def build_sessions(
    infra: InfrastructureBundle,
    agents: AgentBundle,
    *,
    ingress_getter: Callable[[], Any | None],
) -> SessionBundle:
    dream_scheduler = DreamScheduler(
        store=infra.dream_repo,
        runtime=infra.runtime,
        stream=MojingTaskStream.BACKGROUND,
        task_type=MojingTaskType.DREAM,
    )
    dream_admission = MojingDreamAdmissionContextBuilder(ingress_getter=ingress_getter)
    dream_wakeup = DreamWakeupService(
        memory_ledger_repo=infra.memory_ledger_repo,
        scheduler=dream_scheduler,
        admission_context_factory=dream_admission.build,
    )

    main_compressor = ContextCompressor(max_tokens=2200, target_tokens=1000, min_keep_tokens=600)
    main_memory_extractor = make_memory_extract_submitter(
        runtime=infra.runtime,
        source="main",
        memory_ledger_store=infra.memory_ledger_repo,
    )
    subagent_compressor = ContextCompressor(max_tokens=2200, target_tokens=1000, min_keep_tokens=600)
    subagent_memory_extractors = {
        subagent.memory_source(): make_memory_extract_submitter(
            runtime=infra.runtime,
            source=subagent.memory_source(),
            memory_ledger_store=infra.memory_ledger_repo,
        )
        for subagent in agents.subagents
    }

    sessions = SessionStore(
        llm=infra.llm,
        main_agent=agents.main_agent,
        session_repo=infra.session_repo,
        tenant_state_repo=infra.tenant_state_repo,
        compressor=main_compressor,
        memory_extractor=main_memory_extractor,
        memory_ledger_store=infra.memory_ledger_repo,
    )
    logger.info("SessionStore 就绪")

    subagent_store = SubagentStore(
        llm=infra.llm,
        subagents=agents.subagents,
        session_repo=infra.session_repo,
        session_store=sessions,
        postprocess_runtime=infra.runtime,
        compressor=subagent_compressor,
        memory_extractors=subagent_memory_extractors,
        memory_ledger_store=infra.memory_ledger_repo,
        subagent_runtime_repo=infra.subagent_runtime_repo,
        dream_wakeup=dream_wakeup,
        card_delivery=infra.delivery.activation_service,
    )
    logger.info("SubagentStore 就绪：subagents={}", [agent.name for agent in agents.subagents])
    return SessionBundle(
        sessions=sessions,
        subagent_store=subagent_store,
        dream_scheduler=dream_scheduler,
        dream_wakeup=dream_wakeup,
    )


__all__ = ["SessionBundle", "build_sessions"]
