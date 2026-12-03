"""Mojing runtime executor factories."""

from Mojing.runtime.executors.deep_report import make_deep_research_executor
from Mojing.runtime.executors.obligations import (
    make_obligation_extract_executor,
    make_structured_memory_executor,
)
from Mojing.runtime.executors.postprocess import make_postprocess_executor
from Mojing.runtime.executors.skin_analysis import make_image_analysis_executor
from Mojing.runtime.executors.skin_diary import make_skin_diary_generation_executor
from Mojing.runtime.executors.skin_profile_sync import (
    _maybe_enqueue_skin_diary_generation,
    make_skin_profile_sync_executor,
)
from Mojing.runtime.executors.skincare_cabinet import (
    make_cabinet_product_record_executor,
    make_cabinet_product_research_executor,
)
from Mojing.runtime.executors.subagent import make_subagent_dispatch_executor

__all__ = [
    "_maybe_enqueue_skin_diary_generation",
    "make_cabinet_product_record_executor",
    "make_cabinet_product_research_executor",
    "make_deep_research_executor",
    "make_image_analysis_executor",
    "make_obligation_extract_executor",
    "make_postprocess_executor",
    "make_skin_diary_generation_executor",
    "make_skin_profile_sync_executor",
    "make_structured_memory_executor",
    "make_subagent_dispatch_executor",
]
