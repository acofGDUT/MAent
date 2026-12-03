"""Load main and governed subagent conversations for one Dream workset."""

from __future__ import annotations

from collections.abc import Iterable
from typing import Any

from Mojing.subagent.catalog import SubagentDescriptor, dream_conversation_subagents
from Mojing.subagent.dream.protocol import DreamConversationSlice


_MAX_MESSAGES_PER_CONVERSATION = 80


class DreamConversationLoader:
    def __init__(
        self,
        session_repo: Any,
        *,
        max_messages: int = _MAX_MESSAGES_PER_CONVERSATION,
        subagents: Iterable[SubagentDescriptor] | None = None,
    ) -> None:
        self._session_repo = session_repo
        self._max_messages = max(1, int(max_messages or _MAX_MESSAGES_PER_CONVERSATION))
        self._subagents = tuple(subagents) if subagents is not None else dream_conversation_subagents()

    async def load(self, *, tenant_key: str, ledgers: list[Any]) -> list[DreamConversationSlice]:
        ranges = _ranges_by_session(ledgers)
        canonical = {f"main:{tenant_key}": "main"}
        canonical.update({
            descriptor.session_key_for(tenant_key): descriptor.dream_conversation_type
            for descriptor in self._subagents
        })
        for ledger in ledgers:
            session_key = str(getattr(ledger, "session_key", "") or "").strip()
            if session_key:
                canonical.setdefault(session_key, self._conversation_type(session_key))

        slices: list[DreamConversationSlice] = []
        for session_key, conversation_type in canonical.items():
            try:
                messages, last_consolidated = await self._session_repo.load_messages(tenant_key, session_key)
            except Exception:
                continue
            if not messages:
                continue

            start, end = ranges.get(session_key, (None, None))
            if conversation_type == "main" and start is not None:
                selected = messages[max(0, start): min(len(messages), int(end or start) + 1)]
                selected_start = max(0, start)
                truncated = len(selected) > self._max_messages
            else:
                selected = list(messages)
                truncated = len(selected) > self._max_messages
                selected_start = max(0, len(selected) - self._max_messages)
                selected = selected[selected_start:]

            if len(selected) > self._max_messages:
                selected_start += len(selected) - self._max_messages
                selected = selected[-self._max_messages:]
            selected_end = selected_start + len(selected) - 1 if selected else selected_start
            slices.append(DreamConversationSlice(
                conversation_type=conversation_type,
                session_key=session_key,
                messages=[dict(message) for message in selected if isinstance(message, dict)],
                start_seq=selected_start,
                end_seq=selected_end,
                last_consolidated=int(last_consolidated or 0),
                truncated=truncated,
            ))
        return slices

    def _conversation_type(self, session_key: str) -> str:
        for descriptor in self._subagents:
            if descriptor.matches_session(session_key):
                return descriptor.dream_conversation_type
        return "main"


def _ranges_by_session(ledgers: list[Any]) -> dict[str, tuple[int | None, int | None]]:
    ranges: dict[str, tuple[int | None, int | None]] = {}
    for ledger in ledgers:
        session_key = str(getattr(ledger, "session_key", "") or "").strip()
        if not session_key:
            continue
        start = getattr(ledger, "message_seq_start", None)
        end = getattr(ledger, "message_seq_end", None)
        previous = ranges.get(session_key)
        if previous is None:
            ranges[session_key] = (start, end)
            continue
        old_start, old_end = previous
        starts = [int(value) for value in (old_start, start) if value is not None]
        ends = [int(value) for value in (old_end, end) if value is not None]
        ranges[session_key] = (min(starts) if starts else None, max(ends) if ends else None)
    return ranges
