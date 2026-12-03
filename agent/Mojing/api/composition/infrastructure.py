"""Infrastructure dependencies for the Mojing application composition root."""

from __future__ import annotations

from dataclasses import dataclass
from typing import Any

from loguru import logger

from simpleclaw.llm.volcengine import VolcengineLLM
from simpleclaw.runtime.scope_lock import ScopeLockRegistry
from simpleclaw.runtime.services import RuntimeServices
from simpleclaw.tools.registry import ToolRegistry

from Mojing.config import (
    make_agent_postgres_kwargs,
    make_volcengine_search_api_key,
    make_volcengine_search_url,
    make_deep_research_service_base_url,
    make_deep_research_service_timeout_s,
    make_hook_llm_config,
    make_llm_config,
    make_skin_diary_service_base_url,
    make_skin_diary_service_timeout_s,
    make_skin_processor_service_base_url,
    make_skin_processor_service_timeout_s,
    make_skincare_cabinet_service_base_url,
    make_skincare_cabinet_service_timeout_s,
    make_task_consumer_group,
    make_task_queue,
    make_task_stream_prefix,
    make_weather_timeout_s,
)
from Mojing.api.composition.delivery import DeliveryBundle, build_delivery
from Mojing.runtime.kafka.wiring import MessagingBundle, build_business_messaging
from Mojing.services.deep_research import DeepResearchServiceClient
from Mojing.services.skin_diary import SkinDiaryServiceClient
from Mojing.services.skin_processor import SkinProcessorProfileService
from Mojing.services.skincare_cabinet import SkincareCabinetServiceClient
from Mojing.services.weather import VolcengineWeatherSearchService
from Mojing.storage.action_usage_repo import ActionUsageRepository
from Mojing.storage.cron_repo import CronRepository
from Mojing.storage.document_repo import DocumentRepository
from Mojing.storage.dream_repo import DreamRepository
from Mojing.storage.image_repo import ImageRepository
from Mojing.storage.hardware_ownership_repo import HardwareOwnershipRepository
from Mojing.storage.llm_cache_repo import LLMCacheRepository
from Mojing.storage.memory_ledger_repo import MemoryLedgerRepository
from Mojing.storage.obligation_repo import ObligationRepository
from Mojing.storage.postgres_completion_event_repo import PostgresCompletionEventRepository
from Mojing.storage.postgres_database import PostgresDatabase, ensure_agent_schema
from Mojing.storage.postgres_runtime_task_repo import PostgresRuntimeTaskRepository
from Mojing.storage.postgres_tool_invocation_repo import PostgresToolInvocationRepository
from Mojing.storage.session_repo import SessionRepository
from Mojing.storage.subagent_runtime_repo import SubagentRuntimeRepository
from Mojing.storage.tenant_state_repo import TenantStateRepository


@dataclass(slots=True)
class InfrastructureBundle:
    db: PostgresDatabase
    registry: ToolRegistry
    llm: VolcengineLLM
    hook_llm: VolcengineLLM
    session_repo: SessionRepository
    llm_cache_repo: LLMCacheRepository
    document_repo: DocumentRepository
    obligation_repo: ObligationRepository
    image_repo: ImageRepository
    hardware_ownership_repo: HardwareOwnershipRepository
    skincare_cabinet_service: SkincareCabinetServiceClient
    skin_profile_service: SkinProcessorProfileService
    tenant_state_repo: TenantStateRepository
    tool_invocation_repo: PostgresToolInvocationRepository
    action_usage_repo: ActionUsageRepository
    subagent_runtime_repo: SubagentRuntimeRepository
    cron_repo: CronRepository
    runtime_task_repo: PostgresRuntimeTaskRepository
    memory_ledger_repo: MemoryLedgerRepository
    completion_event_repo: PostgresCompletionEventRepository
    dream_repo: DreamRepository
    weather_service: VolcengineWeatherSearchService
    skin_diary_service: SkinDiaryServiceClient
    deep_research_service: DeepResearchServiceClient
    messaging: MessagingBundle
    task_queue: Any
    task_consumer_group: str
    runtime: RuntimeServices
    task_scope_locks: ScopeLockRegistry
    delivery: DeliveryBundle


async def build_infrastructure() -> InfrastructureBundle:
    db = PostgresDatabase(**make_agent_postgres_kwargs())
    await db.connect()
    await ensure_agent_schema(db)
    logger.info("PostgreSQL Agent schema 已连接并确认完毕")

    registry = ToolRegistry()
    llm_cache_repo = LLMCacheRepository(db)
    llm = VolcengineLLM(
        make_llm_config(),
        cache_repo=llm_cache_repo,
        prefix_cache_lane="agent",
    )
    hook_llm = VolcengineLLM(
        make_hook_llm_config(),
        cache_repo=llm_cache_repo,
        prefix_cache_lane="hook",
    )

    session_repo = SessionRepository(db)
    document_repo = DocumentRepository(db)
    obligation_repo = ObligationRepository(db)
    image_repo = ImageRepository(db)
    hardware_ownership_repo = HardwareOwnershipRepository(db)
    skincare_cabinet_service = SkincareCabinetServiceClient(
        base_url=make_skincare_cabinet_service_base_url(),
        timeout_s=make_skincare_cabinet_service_timeout_s(),
    )
    skin_profile_service = SkinProcessorProfileService(
        db,
        base_url=make_skin_processor_service_base_url(),
        timeout_s=make_skin_processor_service_timeout_s(),
    )
    tenant_state_repo = TenantStateRepository(db)
    tool_invocation_repo = PostgresToolInvocationRepository(db)
    action_usage_repo = ActionUsageRepository(db)
    subagent_runtime_repo = SubagentRuntimeRepository(db)
    cron_repo = CronRepository(db)
    runtime_task_repo = PostgresRuntimeTaskRepository(db)
    memory_ledger_repo = MemoryLedgerRepository(db)
    completion_event_repo = PostgresCompletionEventRepository(db)
    dream_repo = DreamRepository(db)

    weather_service = VolcengineWeatherSearchService(
        api_url=make_volcengine_search_url(),
        api_key=make_volcengine_search_api_key(),
        timeout_s=make_weather_timeout_s(),
    )
    skin_diary_service = SkinDiaryServiceClient(
        base_url=make_skin_diary_service_base_url(),
        timeout_s=make_skin_diary_service_timeout_s(),
    )
    deep_research_service = DeepResearchServiceClient(
        base_url=make_deep_research_service_base_url(),
        timeout_s=make_deep_research_service_timeout_s(),
    )

    messaging = build_business_messaging()
    task_queue = make_task_queue()
    task_consumer_group = make_task_consumer_group()
    runtime = RuntimeServices(
        task_queue=task_queue,
        task_state_store=runtime_task_repo,
        action_usage_store=action_usage_repo,
    )
    task_scope_locks = ScopeLockRegistry()
    registry.set_runtime_services(runtime)
    delivery = await build_delivery(session_repo=session_repo)

    logger.info(
        "TaskQueue configured: type={} stream_prefix={} consumer_group={}",
        task_queue.__class__.__name__,
        make_task_stream_prefix(),
        task_consumer_group,
    )
    return InfrastructureBundle(
        db=db,
        registry=registry,
        llm=llm,
        hook_llm=hook_llm,
        session_repo=session_repo,
        llm_cache_repo=llm_cache_repo,
        document_repo=document_repo,
        obligation_repo=obligation_repo,
        image_repo=image_repo,
        hardware_ownership_repo=hardware_ownership_repo,
        skincare_cabinet_service=skincare_cabinet_service,
        skin_profile_service=skin_profile_service,
        tenant_state_repo=tenant_state_repo,
        tool_invocation_repo=tool_invocation_repo,
        action_usage_repo=action_usage_repo,
        subagent_runtime_repo=subagent_runtime_repo,
        cron_repo=cron_repo,
        runtime_task_repo=runtime_task_repo,
        memory_ledger_repo=memory_ledger_repo,
        completion_event_repo=completion_event_repo,
        dream_repo=dream_repo,
        weather_service=weather_service,
        skin_diary_service=skin_diary_service,
        deep_research_service=deep_research_service,
        messaging=messaging,
        task_queue=task_queue,
        task_consumer_group=task_consumer_group,
        runtime=runtime,
        task_scope_locks=task_scope_locks,
        delivery=delivery,
    )


__all__ = ["InfrastructureBundle", "build_infrastructure"]
