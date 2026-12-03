from __future__ import annotations

import unittest

from simpleclaw.context.providers import AttentionPacket, ContextBuildContext

from Mojing.context.async_outcomes import AsyncOutcomeAttentionDispatcher


class _Provider:
    def __init__(self, source: str) -> None:
        self.source = source
        self.calls = 0

    async def collect_attention(self, ctx: ContextBuildContext) -> list[AttentionPacket]:
        del ctx
        self.calls += 1
        return [AttentionPacket(content=self.source, source=self.source)]


class AsyncOutcomeAttentionDispatcherTest(unittest.IsolatedAsyncioTestCase):
    async def test_skips_outcome_providers_for_system_activation(self) -> None:
        provider = _Provider("image_analysis_completion_state")
        dispatcher = AsyncOutcomeAttentionDispatcher([provider])

        packets = await dispatcher.collect_attention(ContextBuildContext(
            tenant_key="tenant-1",
            history=[],
            metadata={"entrypoint": "system_activation"},
        ))

        self.assertEqual(packets, [])
        self.assertEqual(provider.calls, 0)

    async def test_collects_outcome_providers_for_chat(self) -> None:
        first = _Provider("image_analysis_completion_state")
        second = _Provider("skincare_cabinet_runtime_task")
        dispatcher = AsyncOutcomeAttentionDispatcher([first, second])

        packets = await dispatcher.collect_attention(ContextBuildContext(
            tenant_key="tenant-1",
            history=[],
            metadata={"entrypoint": "chat"},
        ))

        self.assertEqual([packet.source for packet in packets], [first.source, second.source])
        self.assertEqual(first.calls, 1)
        self.assertEqual(second.calls, 1)


if __name__ == "__main__":
    unittest.main()
