"""MCP resource helpers for SimpleClaw context providers."""

from __future__ import annotations

from dataclasses import dataclass

from simpleclaw.context.providers import ContextBuildContext, ContextSection, DynamicContextProvider
from simpleclaw.mcp.hub import MCPHub
from simpleclaw.mcp.normalizer import render_resource_result


@dataclass(frozen=True, slots=True)
class MCPResourceBinding:
    """A business-approved resource that may enter model context."""

    server_id: str
    uri: str
    title: str | None = None
    max_chars: int = 12000
    source: str = "mcp_resource"


@dataclass(slots=True)
class MCPResourceProvider(DynamicContextProvider):
    """Inject explicitly bound MCP resources as dynamic context."""

    hub: MCPHub
    bindings: list[MCPResourceBinding]

    async def collect_dynamic_context(
        self,
        ctx: ContextBuildContext,
    ) -> list[ContextSection]:
        del ctx
        sections: list[ContextSection] = []
        for binding in self.bindings:
            policy = self.hub.policy.resource_policy
            if not policy.allows(binding.uri) or policy.inject_mode == "never":
                continue
            result = await self.hub.read_resource(binding.server_id, binding.uri)
            rendered = render_resource_result(
                result,
                max_chars=min(binding.max_chars, policy.max_chars),
            )
            if not rendered.strip():
                continue
            title = binding.title or binding.uri
            sections.append(ContextSection(
                content=f"# MCP Resource: {title}\n\n{rendered}",
                source=binding.source,
                metadata={"server_id": binding.server_id, "uri": binding.uri},
            ))
        return sections
