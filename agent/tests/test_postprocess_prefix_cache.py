from __future__ import annotations

import pytest

from Mojing.agent.background.postprocess import PostprocessHook
from Mojing.agent.shared import (
    MOJING_SHARED_PREFIX_CACHE_SESSION_KEY,
    MOJING_SHARED_PREFIX_CACHE_TENANT_KEY,
)
from simpleclaw.harness.hooks import TurnContext
from simpleclaw.llm.chunks import TextChunk
from simpleclaw.runtime.items import RuntimeMessageItem


class _DocumentRepo:
    def __init__(self) -> None:
        self.docs = {
            ("tenant-a", "USER.md"): "## style\n\n- concise",
            ("tenant-b", "USER.md"): "## style\n\n- detailed",
        }

    async def get(self, tenant_key: str, doc_name: str) -> str | None:
        return self.docs.get((tenant_key, doc_name))


class _RecordingLLM:
    def __init__(self) -> None:
        self.calls: list[list] = []

    async def stream_with_retry(self, messages, tools=None, **kwargs):
        del tools, kwargs
        self.calls.append(messages)
        yield TextChunk("done")


@pytest.mark.asyncio
async def test_main_postprocess_shares_only_stable_prefix_across_tenants():
    llm = _RecordingLLM()
    hook = PostprocessHook(llm=llm, document_repo=_DocumentRepo())  # type: ignore[arg-type]

    for tenant_key in ("tenant-a", "tenant-b"):
        await hook.on_turn_end(TurnContext(
            tenant_key=tenant_key,
            session_key=f"main:{tenant_key}",
            user_message="hello",
            assistant_reply="hi",
        ))

    assert len(llm.calls) == 2
    first_system = llm.calls[0][0]
    second_system = llm.calls[1][0]
    assert isinstance(first_system, RuntimeMessageItem)
    assert isinstance(second_system, RuntimeMessageItem)
    assert first_system.metadata["cache_lane"] == "main_postprocess"
    assert first_system.metadata["cache_tenant_key"] == MOJING_SHARED_PREFIX_CACHE_TENANT_KEY
    assert second_system.metadata["cache_tenant_key"] == MOJING_SHARED_PREFIX_CACHE_TENANT_KEY
    assert first_system.metadata["cache_session_key"] == MOJING_SHARED_PREFIX_CACHE_SESSION_KEY
    assert second_system.metadata["cache_session_key"] == MOJING_SHARED_PREFIX_CACHE_SESSION_KEY
    assert first_system.metadata["cache_stable_prefix"] == second_system.metadata["cache_stable_prefix"]
    assert "concise" not in first_system.metadata["cache_stable_prefix"]
    assert "detailed" not in second_system.metadata["cache_stable_prefix"]
