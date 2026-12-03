from __future__ import annotations

import sys
import types
import unittest

sys.modules.setdefault("yaml", types.SimpleNamespace(
    safe_load=lambda *_args, **_kwargs: {},
    safe_dump=lambda *_args, **_kwargs: "",
))
sys.modules.setdefault("loguru", types.SimpleNamespace(logger=types.SimpleNamespace(
    info=lambda *_, **__: None,
    debug=lambda *_, **__: None,
    warning=lambda *_, **__: None,
    error=lambda *_, **__: None,
    exception=lambda *_, **__: None,
)))
sys.modules.setdefault("httpx", types.SimpleNamespace(AsyncClient=object))

from simpleclaw.context.builder import ContextBuilder
from simpleclaw.llm.chunks import TextChunk
from simpleclaw.runtime.session_ingress_protocol import SessionIngressItem
from simpleclaw.sdk import AgentDefinition, AgentTurnContext, RuntimeStoreBundle
from simpleclaw.tools.base import Tool, ToolResult
from simpleclaw.tools.registry import ToolRegistry

from Mojing.agent.identity.definition import MOJING_AGENT_NAME, build_mojing_agent_definition
from Mojing.runtime.agent_assembler import MojingAgentAssembler
from Mojing.runtime.profile import MojingRuntimeProfileResolver
from Mojing.runtime.sdk_runtime import build_mojing_sdk_runtime


class FakeLLM:
    async def stream_with_retry(self, messages, tools=None, **_kwargs):
        del messages, tools
        yield TextChunk("ok")


class FakeTenantStateRepo:
    def __init__(self, stage: str = "explore") -> None:
        self.stage = stage
        self.calls: list[str] = []

    async def get_stage(self, tenant_key: str) -> str:
        self.calls.append(tenant_key)
        return self.stage


class ContextRecordingTool(Tool):
    name = "context_recording"
    description = "records set_context calls"
    parameters = {"type": "object", "properties": {}, "required": []}

    def __init__(self) -> None:
        self.contexts: list[dict] = []

    def set_context(self, **kwargs) -> None:
        self.contexts.append(dict(kwargs))

    async def execute(self, **_) -> ToolResult:
        return ToolResult(content="ok")


class FakeMainAgent:
    def __init__(self, tool: ContextRecordingTool | None = None) -> None:
        self.tool = tool or ContextRecordingTool()
        self.context_builder_calls: list[dict] = []
        self.tool_registry_calls: list[dict] = []
        self.last_registry: ToolRegistry | None = None

    async def make_context_builder(self, tenant_key: str, stage: str = "novice", capabilities=None):
        self.context_builder_calls.append({
            "tenant_key": tenant_key,
            "stage": stage,
            "capabilities": capabilities,
        })
        return ContextBuilder(
            stable_sections=[f"tenant={tenant_key} stage={stage} surface={capabilities.prompt_surface}"],
            tenant_key=tenant_key,
        )

    def make_tool_registry(
        self,
        tenant_key: str,
        stage: str = "novice",
        capabilities=None,
        **runtime_bindings,
    ):
        self.tool_registry_calls.append({
            "tenant_key": tenant_key,
            "stage": stage,
            "capabilities": capabilities,
        })
        registry = ToolRegistry(**runtime_bindings)
        registry.register(self.tool)
        self.last_registry = registry
        return registry


def _turn_context(payload: dict, *, tenant_key: str = "tenant-1") -> AgentTurnContext:
    definition = AgentDefinition(
        name=MOJING_AGENT_NAME,
        llm=FakeLLM(),
        metadata={"definition_meta": "yes"},
    )
    item = SessionIngressItem.user_message(
        session_key=f"main:{tenant_key}",
        tenant_key=tenant_key,
        content=str(payload.get("content") or ""),
        payload_json={
            "agent": MOJING_AGENT_NAME,
            **payload,
        },
    )
    return AgentTurnContext.from_ingress(item, definition=definition)


class MojingSDKAssemblyTests(unittest.IsolatedAsyncioTestCase):
    async def test_mojing_definition_keeps_stable_agent_identity(self) -> None:
        definition = build_mojing_agent_definition(llm=FakeLLM())

        self.assertEqual(definition.name, "mojing")
        self.assertEqual(definition.metadata["business"], "mojing")

    async def test_profile_resolver_combines_payload_metadata_and_tenant_stage(self) -> None:
        repo = FakeTenantStateRepo(stage="mature")
        resolver = MojingRuntimeProfileResolver(tenant_state_repo=repo)
        ctx = _turn_context({
            "content": "看看我的皮肤",
            "media": ["https://img.example/a.jpg"],
            "message_id": "msg-1",
            "origin_session_key": "main:origin",
            "prompt_surface": "device",
            "device": {"device_id": "mirror-1", "device_code": "code-1"},
            "capabilities": {"capture_photo_enabled": False},
            "metadata": {"custom": "value"},
        })

        profile = await resolver.resolve(ctx)

        self.assertEqual(profile.tenant_key, "tenant-1")
        self.assertEqual(profile.session_key, "main:tenant-1")
        self.assertEqual(profile.origin_session_key, "main:origin")
        self.assertEqual(profile.stage, "mature")
        self.assertEqual(profile.prompt_surface, "device")
        self.assertEqual(profile.device_id, "mirror-1")
        self.assertEqual(profile.device_code, "code-1")
        self.assertTrue(profile.device_enabled)
        self.assertFalse(profile.capture_photo_enabled)
        self.assertEqual(profile.media, ["https://img.example/a.jpg"])
        self.assertEqual(profile.message_id, "msg-1")
        self.assertEqual(profile.query, "看看我的皮肤")
        self.assertEqual(repo.calls, ["tenant-1"])

    async def test_agent_assembler_reuses_main_agent_and_binds_tool_context(self) -> None:
        tool = ContextRecordingTool()
        main_agent = FakeMainAgent(tool)
        assembler = MojingAgentAssembler(
            main_agent=main_agent,  # type: ignore[arg-type]
            tenant_state_repo=FakeTenantStateRepo(stage="explore"),
        )
        definition = build_mojing_agent_definition(llm=FakeLLM())
        ctx = _turn_context({
            "content": "分析这张图",
            "media": ["image://1"],
            "message_id": "msg-2",
            "prompt_surface": "device",
            "device_id": "mirror-2",
            "capture_photo_enabled": True,
        })

        builder = await assembler.build_context_builder(definition, ctx)
        registry = await assembler.build_tool_registry(
            definition,
            ctx,
            runtime_services=None,
            context_builder=builder,
        )

        self.assertIn("context_recording", registry.tool_names)
        self.assertEqual(main_agent.context_builder_calls[0]["stage"], "explore")
        self.assertEqual(main_agent.tool_registry_calls[0]["stage"], "explore")
        self.assertTrue(main_agent.context_builder_calls[0]["capabilities"].device_enabled)
        self.assertEqual(tool.contexts[-1]["tenant_key"], "tenant-1")
        self.assertEqual(tool.contexts[-1]["session_key"], "main:tenant-1")
        self.assertEqual(tool.contexts[-1]["origin_session_key"], "main:tenant-1")
        self.assertEqual(tool.contexts[-1]["query"], "分析这张图")
        self.assertEqual(tool.contexts[-1]["media"], ["image://1"])
        self.assertEqual(tool.contexts[-1]["message_id"], "msg-2")
        self.assertEqual(tool.contexts[-1]["device_id"], "mirror-2")
        self.assertTrue(tool.contexts[-1]["capture_photo_enabled"])
        self.assertIs(tool.contexts[-1]["context_builder"], builder)

    async def test_build_mojing_sdk_runtime_assembles_agent_runtime(self) -> None:
        main_agent = FakeMainAgent()
        runtime = build_mojing_sdk_runtime(
            llm=FakeLLM(),
            main_agent=main_agent,  # type: ignore[arg-type]
            tenant_state_repo=FakeTenantStateRepo(),
            stores=RuntimeStoreBundle.in_memory(),
        )

        self.assertEqual(runtime.agent_names(), ["mojing"])
        self.assertEqual(runtime.get_agent("mojing").name, "mojing")
        self.assertIsNotNone(runtime.scheduler)

        result = await runtime.session(
            agent="mojing",
            tenant_key="tenant-1",
            session_key="main:tenant-1",
        ).submit_user_message("hello")

        self.assertEqual(result.status, "delivered", result.error)
        self.assertIsNotNone(main_agent.last_registry)
        self.assertIs(main_agent.last_registry.runtime_services, runtime.runtime_services)
        self.assertIsNotNone(main_agent.last_registry.exposure_state)
        self.assertIs(
            main_agent.last_registry.approval_store,
            runtime.stores.tool_approval_store,
        )
