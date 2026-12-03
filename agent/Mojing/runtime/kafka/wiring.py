"""Business Kafka channel wiring without lifecycle side effects."""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any, Callable

from loguru import logger

from Mojing.config import (
    make_agent_deep_research_mq_settings,
    make_agent_hardware_dialogue_mq_settings,
    make_agent_skin_analysis_mq_settings,
    make_agent_skin_diary_mq_settings,
    make_agent_skincare_cabinet_mq_settings,
)
from Mojing.runtime.kafka.hardware_dialogue_contract import HardwareDialogueChangedPublisher
from Mojing.runtime.kafka.deep_research_contract import DeepResearchRequestedSubmitter
from Mojing.runtime.kafka.kafka_adapter import (
    AgentKafkaMqSettings,
    KafkaEnvelopePublisher,
    KafkaStatusConsumerWorker,
    build_agent_deep_research_status_consumer,
    build_agent_kafka_publisher,
    build_agent_skin_analysis_status_consumer,
    build_agent_skin_diary_status_consumer,
    build_agent_skincare_cabinet_status_consumer,
)
from Mojing.runtime.kafka.skin_analysis_contract import SkinAnalysisRequestedSubmitter
from Mojing.runtime.kafka.skin_diary_contract import SkinDiaryRequestedSubmitter
from Mojing.runtime.kafka.skincare_cabinet_contract import SkincareCabinetRequestedSubmitter


@dataclass(slots=True)
class BusinessMqSettings:
    skin_analysis: AgentKafkaMqSettings
    skin_diary: AgentKafkaMqSettings
    deep_research: AgentKafkaMqSettings
    skincare_cabinet: AgentKafkaMqSettings
    hardware_dialogue: AgentKafkaMqSettings


@dataclass(slots=True)
class BusinessSubmitters:
    skin_analysis: Any | None = None
    skin_diary: Any | None = None
    deep_research: Any | None = None
    skincare_cabinet: Any | None = None
    hardware_dialogue: Any | None = None


@dataclass(slots=True)
class MessagingBundle:
    settings: BusinessMqSettings
    submitters: BusinessSubmitters
    publishers: list[KafkaEnvelopePublisher] = field(default_factory=list)
    consumers: list[KafkaStatusConsumerWorker] = field(default_factory=list)


def build_business_messaging() -> MessagingBundle:
    settings = BusinessMqSettings(
        skin_analysis=make_agent_skin_analysis_mq_settings(),
        skin_diary=make_agent_skin_diary_mq_settings(),
        deep_research=make_agent_deep_research_mq_settings(),
        skincare_cabinet=make_agent_skincare_cabinet_mq_settings(),
        hardware_dialogue=make_agent_hardware_dialogue_mq_settings(),
    )
    publishers: list[KafkaEnvelopePublisher] = []

    skin_analysis, publisher = _build_channel(
        "skin_analysis",
        settings.skin_analysis,
        SkinAnalysisRequestedSubmitter,
    )
    if publisher is not None:
        publishers.append(publisher)
    skin_diary, publisher = _build_channel(
        "skin_diary",
        settings.skin_diary,
        SkinDiaryRequestedSubmitter,
    )
    if publisher is not None:
        publishers.append(publisher)
    deep_research, publisher = _build_channel(
        "deep_research",
        settings.deep_research,
        DeepResearchRequestedSubmitter,
    )
    if publisher is not None:
        publishers.append(publisher)
    skincare_cabinet, publisher = _build_channel(
        "skincare_cabinet",
        settings.skincare_cabinet,
        SkincareCabinetRequestedSubmitter,
    )
    if publisher is not None:
        publishers.append(publisher)
    hardware_dialogue, publisher = _build_channel(
        "hardware_dialogue",
        settings.hardware_dialogue,
        HardwareDialogueChangedPublisher,
    )
    if publisher is not None:
        publishers.append(publisher)

    return MessagingBundle(
        settings=settings,
        submitters=BusinessSubmitters(
            skin_analysis=skin_analysis,
            skin_diary=skin_diary,
            deep_research=deep_research,
            skincare_cabinet=skincare_cabinet,
            hardware_dialogue=hardware_dialogue,
        ),
        publishers=publishers,
    )


def attach_status_consumers(
    bundle: MessagingBundle,
    *,
    runtime_task_repo: Any,
    image_analysis_handler: Any,
    skin_diary_handler: Any,
    deep_research_handler: Any,
    skincare_cabinet_handler: Any,
) -> None:
    builders = (
        (build_agent_skin_analysis_status_consumer, bundle.settings.skin_analysis, image_analysis_handler),
        (build_agent_skin_diary_status_consumer, bundle.settings.skin_diary, skin_diary_handler),
        (build_agent_deep_research_status_consumer, bundle.settings.deep_research, deep_research_handler),
        (build_agent_skincare_cabinet_status_consumer, bundle.settings.skincare_cabinet, skincare_cabinet_handler),
    )
    for builder, settings, handler in builders:
        consumer = builder(
            settings,
            runtime_task_repo=runtime_task_repo,
            status_handler=handler,
        )
        if consumer is not None:
            bundle.consumers.append(consumer)


def _build_channel(
    name: str,
    settings: AgentKafkaMqSettings,
    submitter_factory: Callable[..., Any],
) -> tuple[Any | None, KafkaEnvelopePublisher | None]:
    publisher = build_agent_kafka_publisher(settings)
    if publisher is None:
        logger.warning("{} Agent MQ producer disabled", name)
        return None, None
    submitter = submitter_factory(publisher, topic=settings.topic)
    logger.info(
        "{} Agent MQ producer configured: driver={} topic={} client_id={}",
        name,
        settings.driver,
        settings.topic,
        settings.producer_client_id,
    )
    return submitter, publisher


__all__ = [
    "BusinessMqSettings",
    "BusinessSubmitters",
    "MessagingBundle",
    "attach_status_consumers",
    "build_business_messaging",
]
