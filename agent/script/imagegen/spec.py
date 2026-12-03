"""Load the admin lab image generation defaults."""

from __future__ import annotations

from dataclasses import dataclass
from pathlib import Path
from typing import Any

import yaml

SPEC_PATH = Path(__file__).with_name("days.yaml")
OUT_DIR = Path(__file__).with_name("out")

# 生图模型与尺寸属于配置，固定在代码里（不再放 days.yaml，避免被数据文件 merge 带歪）。
# size 须 ≥3,686,400px，否则 seedream-5 会拒绝（1920x2560 = 4,915,200px）。
DEFAULT_IMAGE_MODEL = "doubao-seedream-5-0-lite-260128"
DEFAULT_SIZE = "1920x2560"


@dataclass(frozen=True)
class DaySpec:
    day: int
    skin_state: str


@dataclass(frozen=True)
class ImagegenSpec:
    image_model: str
    size: str
    persona: str
    days: list[DaySpec]


def load_spec(path: Path = SPEC_PATH) -> ImagegenSpec:
    raw = yaml.safe_load(path.read_text(encoding="utf-8")) or {}
    days_raw = raw.get("days") or []
    days = [
        DaySpec(day=int(item["day"]), skin_state=str(item.get("skin_state") or ""))
        for item in days_raw
    ]
    if not days:
        raise ValueError(f"{path} must define at least one image generation day")
    return ImagegenSpec(
        image_model=str(raw.get("image_model") or DEFAULT_IMAGE_MODEL),
        size=str(raw.get("size") or DEFAULT_SIZE),
        persona=str(raw.get("persona") or ""),
        days=days,
    )
