"""Deterministic writer for Dream memory change sets."""

from __future__ import annotations

from typing import Any

from Mojing.subagent.dream.protocol import MemoryChangeSet
from Mojing.storage.memory_repo import AgentMemory


class MemoryChangeSetWriter:
    def __init__(self, db: Any) -> None:
        self._db = db

    async def apply(
        self,
        *,
        tenant_key: str,
        changeset: MemoryChangeSet,
        full_mutation_allowed: bool,
    ) -> dict[str, Any]:
        results: list[dict[str, Any]] = []
        for action in changeset.actions:
            allowed = full_mutation_allowed or (action.memory_type == "skin" and action.source == "main")
            if not allowed:
                results.append({"action_id": action.action_id, "status": "rejected", "reason": "mutation_disabled"})
                continue
            memory = AgentMemory(self._db, tenant_key=tenant_key, source=action.source)
            if action.operation == "noop":
                results.append({"action_id": action.action_id, "status": "noop"})
                continue
            if action.operation == "delete":
                await memory.delete(action.target_topic)
                results.append({"action_id": action.action_id, "status": "applied", "operation": "delete"})
                continue
            if not action.target_topic or not action.description or not action.content:
                results.append({"action_id": action.action_id, "status": "rejected", "reason": "missing_memory_fields"})
                continue
            await memory.store(
                action.target_topic,
                action.content,
                description=action.description,
                memory_type=action.memory_type,
                metadata={
                    "change_source": "dream_subagent",
                    "action_id": action.action_id,
                    "reason": action.reason,
                    "confidence": action.confidence,
                    "evidence_refs": action.evidence_refs,
                },
            )
            if action.operation == "merge":
                for topic in action.merge_from_topics:
                    if topic != action.target_topic:
                        await memory.delete(topic)
            results.append({"action_id": action.action_id, "status": "applied", "operation": action.operation})
        return {
            "ok": all(item["status"] != "rejected" for item in results),
            "results": results,
            "applied_count": sum(1 for item in results if item["status"] == "applied"),
        }
