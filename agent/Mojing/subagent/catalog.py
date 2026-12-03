"""Business subagent metadata used by dispatch and background governance."""

from __future__ import annotations

from dataclasses import dataclass
from typing import Literal


SubagentMode = Literal["chat", "background"]


@dataclass(frozen=True, slots=True)
class SubagentDescriptor:
    """Static identity and governance policy for one business subagent."""

    name: str
    mode: SubagentMode
    session_prefix: str | None
    memory_source: str | None
    include_in_dream: bool = False

    @property
    def dream_conversation_type(self) -> str:
        return f"{self.name}_subagent"

    def session_key_for(self, tenant_key: str) -> str:
        if self.session_prefix is None:
            raise ValueError(f"background subagent {self.name!r} has no chat session")
        return f"{self.session_prefix}{tenant_key}"

    def matches_session(self, session_key: str) -> bool:
        return self.session_prefix is not None and session_key.startswith(self.session_prefix)


SUBAGENT_CATALOG: tuple[SubagentDescriptor, ...] = (
    SubagentDescriptor(
        name="skin_diary",
        mode="chat",
        session_prefix="skin_diary:",
        memory_source="skin_diary",
        include_in_dream=True,
    ),
    SubagentDescriptor(
        name="deep_report",
        mode="chat",
        session_prefix="deep_report:",
        memory_source="deep_report",
        include_in_dream=True,
    ),
    SubagentDescriptor(
        name="dream",
        mode="background",
        session_prefix=None,
        memory_source=None,
        include_in_dream=False,
    ),
)


def get_subagent_descriptor(name: str) -> SubagentDescriptor:
    for descriptor in SUBAGENT_CATALOG:
        if descriptor.name == name:
            return descriptor
    raise KeyError(f"unknown business subagent: {name}")


def dream_conversation_subagents() -> tuple[SubagentDescriptor, ...]:
    return tuple(
        descriptor
        for descriptor in SUBAGENT_CATALOG
        if descriptor.mode == "chat" and descriptor.include_in_dream
    )


__all__ = [
    "SUBAGENT_CATALOG",
    "SubagentDescriptor",
    "SubagentMode",
    "dream_conversation_subagents",
    "get_subagent_descriptor",
]
