"""Dispatch policy for asynchronous outcome attention providers."""

from __future__ import annotations

from dataclasses import dataclass

from simpleclaw.context.providers import (
    AttentionPacket,
    AttentionProvider,
    ContextBuildContext,
)


@dataclass(slots=True)
class AsyncOutcomeAttentionDispatcher:
    """Keep asynchronous outcome providers out of System Activation prompts.

    A System Activation already carries its target outcome as an explicit
    attention packet. Running asynchronous outcome providers for the same
    build could duplicate that fact or inject an unrelated task outcome.
    """

    providers: list[AttentionProvider]

    async def collect_attention(
        self,
        ctx: ContextBuildContext,
    ) -> list[AttentionPacket]:
        if str(ctx.metadata.get("entrypoint") or "").strip() == "system_activation":
            return []

        packets: list[AttentionPacket] = []
        for provider in self.providers:
            packets.extend(await provider.collect_attention(ctx))
        return packets
