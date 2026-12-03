"""Agent and tool-registry composition for Mojing."""

from __future__ import annotations

from dataclasses import dataclass
from typing import Any

from loguru import logger

from simpleclaw.llm.volcengine import VolcengineLLM
from simpleclaw.tools.builtin.skill import LoadSkillTool, UnloadSkillTool

from Mojing.agent.main.first_token import FirstTokenAgent
from Mojing.agent.main.main_agent import MainAgent
from Mojing.api.composition.infrastructure import InfrastructureBundle
from Mojing.config import (
    make_device_command_timeout_s,
    make_device_command_url,
    make_device_status_timeout_s,
    make_device_status_url,
    make_first_token_enabled,
    make_first_token_llm_config,
    make_first_token_timeout_s,
)
from Mojing.journey.stages import (
    JOURNEY_STAGE_EXPLORE,
    JOURNEY_STAGE_MATURE,
    JOURNEY_STAGE_NOVICE,
    VALID_JOURNEY_STAGE_SET,
)
from Mojing.storage.memory_repo import AgentMemory
from Mojing.subagent.deep_report import DeepReportSubagent
from Mojing.subagent.skin_diary import SkinDiarySubagent
from Mojing.tools.cron_tools import (
    CronAddCronTool,
    CronAddIntervalTool,
    CronAddOnceTool,
    CronListTool,
    CronRemoveTool,
)
from Mojing.tools.deep_report_chat import DeepReportChatTool
from Mojing.tools.device_command import DeviceCommandTool
from Mojing.tools.device_status import DeviceStatusTool
from Mojing.tools.image_tools import AnalyzeImageTool
from Mojing.tools.notify_skin_diary import NotifySkinDiaryChatTool
from Mojing.tools.retrieve_evidence import RetrieveEvidenceTool
from Mojing.tools.runtime_status import CheckRuntimeStatusTool
from Mojing.tools.skincare_cabinet import (
    ConfirmSkincareCabinetRecordTool,
    ListSkincareCabinetProductsTool,
    LookupSkincareCabinetProductStatusTool,
    ResearchSkincareProductTool,
)
from Mojing.tools.weather import QueryWeatherTool


@dataclass(slots=True)
class AgentBundle:
    main_agent: MainAgent
    first_token_agent: FirstTokenAgent | None
    skin_diary_subagent: SkinDiarySubagent
    deep_report_subagent: DeepReportSubagent
    subagents: list[Any]


def build_agents(infra: InfrastructureBundle) -> AgentBundle:
    skin_diary_subagent = SkinDiarySubagent(
        db=infra.db,
        document_repo=infra.document_repo,
        llm=infra.llm,
        hook_llm=infra.hook_llm,
        obligation_repo=infra.obligation_repo,
        session_repo=infra.session_repo,
        llm_cache_repo=infra.llm_cache_repo,
        image_repo=infra.image_repo,
        runtime_task_repo=infra.runtime_task_repo,
        skincare_cabinet_repo=infra.skincare_cabinet_service,
        weather_service=infra.weather_service,
        skin_diary_service=infra.skin_diary_service,
        skin_profile_repo=infra.skin_profile_service,
    )
    deep_report_subagent = DeepReportSubagent(
        db=infra.db,
        document_repo=infra.document_repo,
        llm=infra.llm,
        hook_llm=infra.hook_llm,
        obligation_repo=infra.obligation_repo,
        session_repo=infra.session_repo,
        llm_cache_repo=infra.llm_cache_repo,
        runtime_task_repo=infra.runtime_task_repo,
        image_repo=infra.image_repo,
        skin_profile_repo=infra.skin_profile_service,
        deep_research_service=infra.deep_research_service,
    )

    all_stages = VALID_JOURNEY_STAGE_SET
    novice_only = frozenset({JOURNEY_STAGE_NOVICE})
    explore_and_above = frozenset({JOURNEY_STAGE_EXPLORE, JOURNEY_STAGE_MATURE})

    def runtime_status_tool(*, include_deep_report: bool, include_skin_diary: bool) -> CheckRuntimeStatusTool:
        return CheckRuntimeStatusTool(
            runtime_task_repo=infra.runtime_task_repo,
            image_repo=infra.image_repo,
            include_deep_report=include_deep_report,
            include_skin_diary=include_skin_diary,
        )

    device_command_url = make_device_command_url()
    device_command_timeout_s = make_device_command_timeout_s()
    device_status_url = make_device_status_url()
    device_status_timeout_s = make_device_status_timeout_s()
    main_agent = MainAgent(
        db=infra.db,
        document_repo=infra.document_repo,
        image_repo=infra.image_repo,
        base_registry=infra.registry,
        runtime_task_repo=infra.runtime_task_repo,
        action_usage_repo=infra.action_usage_repo,
        completion_event_repo=infra.completion_event_repo,
        skincare_cabinet_repo=infra.skincare_cabinet_service,
        skin_profile_repo=infra.skin_profile_service,
        tenant_state_repo=infra.tenant_state_repo,
        tool_invocation_store=infra.tool_invocation_repo,
        tool_factories=[
            lambda tenant_key: RetrieveEvidenceTool(
                llm=infra.llm,
                memory=AgentMemory(infra.db, tenant_key=tenant_key, source="main"),
                image_repo=infra.image_repo,
            ),
            lambda _: AnalyzeImageTool(
                image_repo=infra.image_repo,
                runtime_task_repo=infra.runtime_task_repo,
            ),
            lambda _: LoadSkillTool(),
            lambda _: UnloadSkillTool(),
            lambda _: ResearchSkincareProductTool(image_repo=infra.image_repo),
            lambda _: ListSkincareCabinetProductsTool(cabinet_repo=infra.skincare_cabinet_service),
            lambda _: LookupSkincareCabinetProductStatusTool(
                cabinet_repo=infra.skincare_cabinet_service,
                runtime_task_repo=infra.runtime_task_repo,
            ),
            lambda _: ConfirmSkincareCabinetRecordTool(cabinet_repo=infra.skincare_cabinet_service),
            lambda _: QueryWeatherTool(weather_service=infra.weather_service),
            lambda _: CronAddOnceTool(infra.cron_repo),
            lambda _: CronAddIntervalTool(infra.cron_repo),
            lambda _: CronAddCronTool(infra.cron_repo),
            lambda _: CronListTool(infra.cron_repo),
            lambda _: CronRemoveTool(infra.cron_repo),
        ],
        device_tool_factories=[
            lambda _: DeviceCommandTool(
                api_url=device_command_url,
                timeout_s=device_command_timeout_s,
                image_repo=infra.image_repo,
                action_usage_repo=infra.action_usage_repo,
            ),
            lambda _: DeviceStatusTool(
                api_url=device_status_url,
                timeout_s=device_status_timeout_s,
            ),
        ],
        staged_tool_factories=[
            (novice_only, lambda _: runtime_status_tool(include_deep_report=False, include_skin_diary=True)),
            (explore_and_above, lambda _: runtime_status_tool(include_deep_report=True, include_skin_diary=True)),
            (all_stages, lambda _: NotifySkinDiaryChatTool(
                runtime_task_repo=infra.runtime_task_repo,
                image_repo=infra.image_repo,
            )),
            (explore_and_above, lambda _: DeepReportChatTool(
                image_repo=infra.image_repo,
                runtime_task_repo=infra.runtime_task_repo,
            )),
        ],
    )
    logger.info("MainAgent 就绪")

    first_token_agent = (
        FirstTokenAgent(
            llm=VolcengineLLM(
                make_first_token_llm_config(),
                cache_repo=infra.llm_cache_repo,
                prefix_cache_lane="first_token",
            ),
            cache_repo=infra.llm_cache_repo,
            timeout_s=make_first_token_timeout_s(),
            enabled=True,
        )
        if make_first_token_enabled()
        else None
    )
    logger.info("FirstTokenAgent {}", "enabled" if first_token_agent else "disabled")
    return AgentBundle(
        main_agent=main_agent,
        first_token_agent=first_token_agent,
        skin_diary_subagent=skin_diary_subagent,
        deep_report_subagent=deep_report_subagent,
        subagents=[skin_diary_subagent, deep_report_subagent],
    )


__all__ = ["AgentBundle", "build_agents"]
