import unittest
import sys
import types

sys.modules.setdefault("yaml", types.SimpleNamespace(
    safe_load=lambda *_args, **_kwargs: {},
    safe_dump=lambda *_args, **_kwargs: "",
))
sys.modules.setdefault("loguru", types.SimpleNamespace(logger=types.SimpleNamespace(
    info=lambda *_, **__: None,
    debug=lambda *_, **__: None,
    warning=lambda *_, **__: None,
    error=lambda *_, **__: None,
)))
sys.modules.setdefault("httpx", types.SimpleNamespace(AsyncClient=object))

from simpleclaw.context import (
    AttentionPacket,
    InMemoryAttentionEmissionStore,
    ContextBuildContext,
    ContextBuilder,
    ContextSection,
    PromptSection,
)
from simpleclaw.core.messages import ToolCall, UserMessage
from simpleclaw.sdk.assembly import build_context_builder, build_tool_registry
from simpleclaw.sdk.definition import AgentDefinition
from simpleclaw.skills.base import SkillDescriptor, SkillDocument
from simpleclaw.skills.registry import SkillRegistry
from simpleclaw.tools.builtin.skill import LoadSkillTool
from Mojing.evidence import route_evidence_query


class StableProvider:
    async def collect_stable_prompt(self, ctx: ContextBuildContext) -> list[PromptSection]:
        return [PromptSection(content=f"# Stable for {ctx.tenant_key}", source="test")]


class DynamicProvider:
    async def collect_dynamic_context(self, ctx: ContextBuildContext) -> list[ContextSection]:
        return [ContextSection(content=f"# Dynamic query={ctx.query}", source="test")]


class TenantDynamicProvider:
    async def collect_dynamic_context(self, ctx: ContextBuildContext) -> list[ContextSection]:
        return [ContextSection(
            content=f"# Dynamic tenant={ctx.tenant_key} session={ctx.cache_session_key}",
            source="test",
        )]


class AttentionProvider:
    async def collect_attention(self, ctx: ContextBuildContext) -> list[AttentionPacket]:
        return [
            AttentionPacket(
                content="low priority",
                source="test_low",
                priority=90,
                placement="before_last_user",
            ),
            AttentionPacket(
                content="high priority",
                source="test_high",
                priority=10,
                placement="before_last_user",
            ),
        ]


class ChangingAttentionProvider:
    def __init__(self) -> None:
        self.value = "v1"

    async def collect_attention(self, ctx: ContextBuildContext) -> list[AttentionPacket]:
        del ctx
        return [
            AttentionPacket(
                content=f"topic reminder {self.value}",
                source="topic_reminder",
                placement="before_last_user",
                lifetime="until_changed",
            )
        ]


class MultiSubjectAttentionProvider:
    def __init__(self) -> None:
        self.values = {
            "task_a": "v1",
            "task_b": "v1",
        }

    async def collect_attention(self, ctx: ContextBuildContext) -> list[AttentionPacket]:
        del ctx
        return [
            AttentionPacket(
                content=f"{subject} {value}",
                source="runtime_task",
                placement="after_history",
                lifetime="until_changed",
                metadata={"emission_key": subject},
            )
            for subject, value in self.values.items()
        ]


class PeriodicAttentionProvider:
    async def collect_attention(self, ctx: ContextBuildContext) -> list[AttentionPacket]:
        del ctx
        return [
            AttentionPacket(
                content="periodic note",
                source="periodic_note",
                placement="before_last_user",
                lifetime="periodic",
                metadata={"interval": 2},
            )
        ]


class ContextProviderTests(unittest.IsolatedAsyncioTestCase):
    async def test_provider_sections_are_rendered_with_explicit_sections(self):
        builder = ContextBuilder(
            ["# Legacy Stable"],
            stable_prompt_providers=[StableProvider()],
            dynamic_context_providers=[DynamicProvider()],
            tenant_key="tenant_a",
        )

        messages = await builder.build_chat_projection(
            [UserMessage("hello")],
            dynamic_context_sections=[
                ContextSection(content="# Explicit Dynamic", source="test")
            ],
            query="hello",
        )

        system = messages[0]
        self.assertEqual(system["role"], "system")
        self.assertIn("# Legacy Stable", system["content"])
        self.assertIn("# Stable for tenant_a", system["content"])
        self.assertIn("# Explicit Dynamic", system["content"])
        self.assertIn("# Dynamic query=hello", system["content"])
        self.assertEqual(system["_cache_tenant_key"], "tenant_a")

    async def test_prefix_cache_identity_can_be_shared_without_sharing_dynamic_tenant(self):
        first_builder = ContextBuilder(
            ["# Shared Stable"],
            dynamic_context_providers=[TenantDynamicProvider()],
            tenant_key="tenant_a",
            cache_session_key="main:tenant_a",
            prefix_cache_tenant_key="__shared_prefix__",
            prefix_cache_session_key="__shared__",
        )
        second_builder = ContextBuilder(
            ["# Shared Stable"],
            dynamic_context_providers=[TenantDynamicProvider()],
            tenant_key="tenant_b",
            cache_session_key="main:tenant_b",
            prefix_cache_tenant_key="__shared_prefix__",
            prefix_cache_session_key="__shared__",
        )

        first = (await first_builder.build_chat_projection([UserMessage("hello")]))[0]
        second = (await second_builder.build_chat_projection([UserMessage("hello")]))[0]

        self.assertEqual(first["_cache_tenant_key"], "__shared_prefix__")
        self.assertEqual(second["_cache_tenant_key"], "__shared_prefix__")
        self.assertEqual(first["_cache_session_key"], "__shared__")
        self.assertEqual(second["_cache_session_key"], "__shared__")
        self.assertEqual(first["_cache_stable_prefix"], "# Shared Stable")
        self.assertEqual(second["_cache_stable_prefix"], "# Shared Stable")
        self.assertEqual(
            first["_cache_dynamic_tail"],
            "# Dynamic tenant=tenant_a session=main:tenant_a",
        )
        self.assertEqual(
            second["_cache_dynamic_tail"],
            "# Dynamic tenant=tenant_b session=main:tenant_b",
        )

    async def test_prefix_cache_identity_defaults_to_business_scope(self):
        builder = ContextBuilder(
            ["stable"],
            tenant_key="tenant_a",
            cache_session_key="main:tenant_a",
        )

        system = (await builder.build_chat_projection([UserMessage("hello")]))[0]

        self.assertEqual(system["_cache_tenant_key"], "tenant_a")
        self.assertEqual(system["_cache_session_key"], "main:tenant_a")

    async def test_attention_packets_are_sorted_and_inserted_before_last_user(self):
        builder = ContextBuilder(
            ["stable"],
            attention_providers=[AttentionProvider()],
            tenant_key="tenant_a",
        )

        messages = await builder.build_chat_projection([UserMessage("hello")])

        self.assertEqual(messages[1]["role"], "system")
        self.assertEqual(messages[1]["content"], "high priority")
        self.assertEqual(messages[2]["role"], "system")
        self.assertEqual(messages[2]["content"], "low priority")
        self.assertEqual(messages[3]["role"], "user")
        self.assertEqual(messages[3]["content"], "hello")

    async def test_explicit_attention_packets_are_inserted_by_placement(self):
        builder = ContextBuilder(["stable"], tenant_key="tenant_a")

        messages = await builder.build_chat_projection(
            [UserMessage("hello")],
            attention_packets=[
                AttentionPacket(
                    content="remember this",
                    source="test_reminder",
                    priority=20,
                    placement="before_last_user",
                ),
                AttentionPacket(
                    content="tail note",
                    source="test_tail",
                    priority=80,
                    placement="tail",
                ),
            ],
        )

        self.assertEqual(messages[1]["role"], "system")
        self.assertEqual(messages[1]["content"], "remember this")
        self.assertEqual(messages[2]["role"], "user")
        self.assertEqual(messages[2]["content"], "hello")
        self.assertEqual(messages[3]["role"], "system")
        self.assertEqual(messages[3]["content"], "tail note")

    async def test_until_changed_attention_is_emitted_only_when_content_changes(self):
        provider = ChangingAttentionProvider()
        builder = ContextBuilder(
            ["stable"],
            attention_providers=[provider],
            tenant_key="tenant_a",
        )

        first = await builder.build_chat_projection([UserMessage("hello")])
        second = await builder.build_chat_projection([UserMessage("again")])
        provider.value = "v2"
        third = await builder.build_chat_projection([UserMessage("changed")])

        self.assertTrue(any(m.get("content") == "topic reminder v1" for m in first))
        self.assertFalse(any(m.get("content") == "topic reminder v1" for m in second))
        self.assertTrue(any(m.get("content") == "topic reminder v2" for m in third))

    async def test_until_changed_attention_uses_subject_key(self):
        provider = MultiSubjectAttentionProvider()
        builder = ContextBuilder(
            ["stable"],
            attention_providers=[provider],
            tenant_key="tenant_a",
        )

        first = await builder.build_chat_projection([UserMessage("hello")])
        second = await builder.build_chat_projection([UserMessage("again")])
        provider.values["task_b"] = "v2"
        third = await builder.build_chat_projection([UserMessage("changed")])

        self.assertTrue(any(m.get("content") == "task_a v1" for m in first))
        self.assertTrue(any(m.get("content") == "task_b v1" for m in first))
        self.assertFalse(any(m.get("content") == "task_a v1" for m in second))
        self.assertFalse(any(m.get("content") == "task_b v1" for m in second))
        self.assertFalse(any(m.get("content") == "task_a v1" for m in third))
        self.assertTrue(any(m.get("content") == "task_b v2" for m in third))

    async def test_periodic_attention_is_emitted_on_interval(self):
        builder = ContextBuilder(
            ["stable"],
            attention_providers=[PeriodicAttentionProvider()],
            tenant_key="tenant_a",
        )

        first = await builder.build_chat_projection([UserMessage("one")])
        second = await builder.build_chat_projection([UserMessage("two")])
        third = await builder.build_chat_projection([UserMessage("three")])

        self.assertTrue(any(m.get("content") == "periodic note" for m in first))
        self.assertTrue(any(m.get("content") == "periodic note" for m in second))
        self.assertFalse(any(m.get("content") == "periodic note" for m in third))

    async def test_until_changed_attention_store_persists_across_builders(self):
        store = InMemoryAttentionEmissionStore()
        provider = ChangingAttentionProvider()

        first_builder = ContextBuilder(
            ["stable"],
            attention_providers=[provider],
            attention_emission_store=store,
            tenant_key="tenant_a",
            cache_session_key="main:tenant_a",
        )
        second_builder = ContextBuilder(
            ["stable"],
            attention_providers=[provider],
            attention_emission_store=store,
            tenant_key="tenant_a",
            cache_session_key="main:tenant_a",
        )

        first = await first_builder.build_chat_projection([UserMessage("hello")])
        second = await second_builder.build_chat_projection([UserMessage("again")])
        provider.value = "v2"
        third = await second_builder.build_chat_projection([UserMessage("changed")])

        self.assertTrue(any(m.get("content") == "topic reminder v1" for m in first))
        self.assertFalse(any(m.get("content") == "topic reminder v1" for m in second))
        self.assertTrue(any(m.get("content") == "topic reminder v2" for m in third))

        record = next(iter(store.records.values()))
        self.assertEqual(record.seen_count, 3)
        self.assertEqual(record.emitted_count, 2)

    async def test_periodic_attention_store_persists_count_across_builders(self):
        store = InMemoryAttentionEmissionStore()

        async def build_once(text: str):
            builder = ContextBuilder(
                ["stable"],
                attention_providers=[PeriodicAttentionProvider()],
                attention_emission_store=store,
                tenant_key="tenant_a",
                cache_session_key="main:tenant_a",
            )
            return await builder.build_chat_projection([UserMessage(text)])

        first = await build_once("one")
        second = await build_once("two")
        third = await build_once("three")

        self.assertTrue(any(m.get("content") == "periodic note" for m in first))
        self.assertTrue(any(m.get("content") == "periodic note" for m in second))
        self.assertFalse(any(m.get("content") == "periodic note" for m in third))

        record = next(iter(store.records.values()))
        self.assertEqual(record.seen_count, 3)
        self.assertEqual(record.emitted_count, 2)

    async def test_sdk_tool_registry_binds_load_skill_to_context_builder(self):
        skill_registry = SkillRegistry()
        skill_registry.register_document(
            SkillDocument(
                descriptor=SkillDescriptor(
                    name="test_scene",
                    description="Test scene skill.",
                    when_to_use="When the test scene starts.",
                    path="/tmp/test_scene/SKILL.md",
                    materialization="scene",
                ),
                body="Follow the test scene protocol.",
            )
        )
        definition = AgentDefinition(
            name="main_agent",
            llm=object(),
            stable_sections=["stable"],
            tools=[LoadSkillTool()],
            skill_registry=skill_registry,
            include_skill_index=True,
        )
        builder = build_context_builder(
            definition,
            tenant_key="tenant_a",
            session_key="main:tenant_a",
        )
        registry = build_tool_registry(
            definition,
            runtime_services=None,
            tenant_key="tenant_a",
            session_key="main:tenant_a",
            context_builder=builder,
        )

        result = await registry.execute(ToolCall(id="call_1", name="load_skill", arguments={"name": "test_scene"}))
        messages = await builder.build_chat_projection([UserMessage("continue")])

        self.assertTrue(result.ok)
        self.assertEqual(builder.active_skill_names, ["test_scene"])
        self.assertTrue(any("当前已激活 Skill：test_scene" in str(message.get("content", "")) for message in messages))

    async def test_historical_image_query_is_not_memory_recall(self):
        self.assertNotEqual(route_evidence_query("你再看一下我之前那张照片，我是不是有痘印？").kind, "text_memory")
        self.assertEqual(route_evidence_query("你之前给我推荐过什么？").kind, "text_memory")
        self.assertEqual(route_evidence_query("你再看一下我之前那张照片，我是不是有痘印？").kind, "historical_image")
        self.assertEqual(route_evidence_query("我刚刚上传的那张自拍怎么样呀，是否清晰呀？").kind, "recent_analysis_image")
        self.assertEqual(route_evidence_query("我刚刚上传的那张产品图怎么样？").kind, "none")
        self.assertEqual(route_evidence_query("我感觉我有点痘印，你发现了吗？").kind, "historical_image")
        self.assertEqual(route_evidence_query("我刚刚上传的那张自拍怎么样呀，是否清晰呀？", has_current_media=True).kind, "none")
        self.assertEqual(route_evidence_query("你看看我皮肤状态", has_current_media=True).kind, "none")
        self.assertEqual(route_evidence_query("你看看我之前那张照片", has_current_media=True).kind, "historical_image")
        self.assertEqual(route_evidence_query("你之前给我推荐过什么？").kind, "text_memory")
        self.assertEqual(route_evidence_query("痘印怎么淡一点？").kind, "none")


if __name__ == "__main__":
    unittest.main()
