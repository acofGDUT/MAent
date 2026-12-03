"""Build one bounded tenant-global Dream workset."""

from __future__ import annotations

from typing import Any

from Mojing.subagent.dream.protocol import DreamBusinessTaskRef, DreamWorkset
from Mojing.subagent.dream.workset.assets import DreamAssetLoader
from Mojing.subagent.dream.workset.conversations import DreamConversationLoader
from Mojing.subagent.dream.workset.ledgers import collect_task_ids, ledger_evidence_values


_TERMINAL_STATUSES = {"succeeded", "failed", "cancelled"}


class DreamWorksetBuilder:
    def __init__(
        self,
        *,
        db: Any,
        session_repo: Any,
        document_repo: Any,
        runtime_task_repo: Any | None = None,
    ) -> None:
        self._conversations = DreamConversationLoader(session_repo)
        self._assets = DreamAssetLoader(db=db, document_repo=document_repo)
        self._runtime_task_repo = runtime_task_repo

    async def build(self, *, tenant_key: str, ledgers: list[Any]) -> DreamWorkset:
        conversations = await self._conversations.load(tenant_key=tenant_key, ledgers=ledgers)
        values = ledger_evidence_values(ledgers)
        values.extend(item.messages for item in conversations)
        task_ids = collect_task_ids(*values)

        business_tasks: list[DreamBusinessTaskRef] = []
        unresolved: list[str] = []
        missing: list[str] = []
        if self._runtime_task_repo is not None:
            for task_id in task_ids[:50]:
                try:
                    task = await self._runtime_task_repo.get(task_id)
                except Exception:
                    task = None
                if task is None:
                    missing.append(task_id)
                    continue
                status = _field(task, "status")
                business_tasks.append(DreamBusinessTaskRef(
                    task_id=task_id,
                    task_type=_field(task, "task_type"),
                    status=status,
                    session_key=_field(task, "session_key"),
                    business_ref_type=_field(task, "business_ref_type"),
                    business_ref_id=_field(task, "business_ref_id"),
                    summary=_field(task, "summary"),
                ))
                if status not in _TERMINAL_STATUSES:
                    unresolved.append(task_id)

        assets = await self._assets.load(tenant_key=tenant_key)
        return DreamWorkset(
            tenant_key=tenant_key,
            ledger_ids=[str(getattr(ledger, "ledger_id", "") or "") for ledger in ledgers],
            conversations=conversations,
            business_tasks=business_tasks,
            assets=assets,
            unresolved_task_ids=unresolved,
            metadata={
                "conversation_types": [item.conversation_type for item in conversations],
                "task_ids_discovered": task_ids,
                "missing_runtime_task_ids": missing,
            },
        )


def _field(value: Any, key: str) -> str:
    if isinstance(value, dict):
        return str(value.get(key) or "").strip()
    return str(getattr(value, key, "") or "").strip()
