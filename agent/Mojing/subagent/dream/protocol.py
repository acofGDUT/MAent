"""Business-layer protocol objects for tenant-global Dream governance."""

from __future__ import annotations

from dataclasses import asdict, dataclass, field
from typing import Any, Literal


DreamConversationType = str


@dataclass(slots=True)
class DreamConversationSlice:
    conversation_type: DreamConversationType
    session_key: str
    messages: list[dict[str, Any]] = field(default_factory=list)
    start_seq: int | None = None
    end_seq: int | None = None
    last_consolidated: int = 0
    truncated: bool = False

    def to_dict(self) -> dict[str, Any]:
        return asdict(self)


@dataclass(slots=True)
class DreamBusinessTaskRef:
    task_id: str
    task_type: str = ""
    status: str = ""
    session_key: str = ""
    business_ref_type: str = ""
    business_ref_id: str = ""
    summary: str = ""

    def to_dict(self) -> dict[str, Any]:
        return asdict(self)


@dataclass(slots=True)
class DreamAssetSnapshot:
    memory_entries: list[dict[str, Any]] = field(default_factory=list)
    user_md: str = ""
    soul_md: str = ""
    document_metadata: dict[str, dict[str, Any]] = field(default_factory=dict)

    def to_dict(self) -> dict[str, Any]:
        return asdict(self)


@dataclass(slots=True)
class DreamWorkset:
    tenant_key: str
    ledger_ids: list[str]
    conversations: list[DreamConversationSlice] = field(default_factory=list)
    business_tasks: list[DreamBusinessTaskRef] = field(default_factory=list)
    assets: DreamAssetSnapshot = field(default_factory=DreamAssetSnapshot)
    unresolved_task_ids: list[str] = field(default_factory=list)
    metadata: dict[str, Any] = field(default_factory=dict)

    def to_dict(self) -> dict[str, Any]:
        return {
            "tenant_key": self.tenant_key,
            "ledger_ids": list(self.ledger_ids),
            "conversations": [item.to_dict() for item in self.conversations],
            "business_tasks": [item.to_dict() for item in self.business_tasks],
            "assets": self.assets.to_dict(),
            "unresolved_task_ids": list(self.unresolved_task_ids),
            "metadata": dict(self.metadata),
        }


MemoryChangeOperation = Literal["create", "update", "merge", "delete", "noop"]


@dataclass(slots=True)
class MemoryChangeAction:
    action_id: str
    operation: MemoryChangeOperation
    target_topic: str = ""
    source: str = "main"
    memory_type: str = "chitchat"
    description: str = ""
    content: str = ""
    merge_from_topics: list[str] = field(default_factory=list)
    evidence_refs: dict[str, Any] = field(default_factory=dict)
    reason: str = ""
    confidence: str = "medium"

    def to_dict(self) -> dict[str, Any]:
        return asdict(self)


@dataclass(slots=True)
class MemoryChangeSet:
    actions: list[MemoryChangeAction] = field(default_factory=list)

    def to_dict(self) -> dict[str, Any]:
        return {"actions": [action.to_dict() for action in self.actions]}
