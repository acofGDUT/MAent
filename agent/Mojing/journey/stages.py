"""Shared journey stage constants and normalization."""

from __future__ import annotations

DEFAULT_JOURNEY_STAGE = "novice"
JOURNEY_STAGE_NOVICE = "novice"
JOURNEY_STAGE_EXPLORE = "explore"
JOURNEY_STAGE_MATURE = "mature"
VALID_JOURNEY_STAGES: tuple[str, ...] = (
    JOURNEY_STAGE_NOVICE,
    JOURNEY_STAGE_EXPLORE,
    JOURNEY_STAGE_MATURE,
)
VALID_JOURNEY_STAGE_SET = frozenset(VALID_JOURNEY_STAGES)


def normalize_journey_stage(value: object, *, default: str = DEFAULT_JOURNEY_STAGE) -> str:
    stage = str(value or "").strip().lower()
    if stage in VALID_JOURNEY_STAGE_SET:
        return stage
    fallback = str(default or DEFAULT_JOURNEY_STAGE).strip().lower()
    return fallback if fallback in VALID_JOURNEY_STAGE_SET else DEFAULT_JOURNEY_STAGE


def is_valid_journey_stage(value: object) -> bool:
    return str(value or "").strip().lower() in VALID_JOURNEY_STAGE_SET
