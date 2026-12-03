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

from simpleclaw.core.messages import AssistantMessage, UserMessage
from simpleclaw.llm.adapters.chat import runtime_items_to_chat
from simpleclaw.llm.chunks import TextChunk, ToolCallChunk
from simpleclaw.runtime.task_protocol import TaskEnvelope
from simpleclaw.runtime.completion import RuntimeCompletionEvent
from simpleclaw.runtime.system_activation import SystemActivationRequest
from simpleclaw.subagent.runtime import SubagentRunRequest, SubagentRunResult
from simpleclaw.context.builder import ContextBuilder
from simpleclaw.sdk import (
    AgentDefinition,
    AgentRuntimeBuilder,
    AgentTurnContext,
    SubagentDefinition,
    SubagentDispatchRequest,
    SubagentToolPolicy,
)
from simpleclaw.subagent.base import SubagentBase
from simpleclaw.tools.base import Tool, ToolResult
from simpleclaw.tools.registry import ToolRegistry


class FakeLLM:
    def __init__(self, replies: list[str]) -> None:
        self.replies = list(replies)
        self.calls: list[list[dict]] = []
        self.tool_schemas: list[list[dict]] = []

    async def stream_with_retry(self, messages, tools=None, **_kwargs):
        self.calls.append(runtime_items_to_chat(list(messages)))
        self.tool_schemas.append(list(tools or []))
        reply = self.replies.pop(0) if self.replies else "ok"
        yield TextChunk(reply)


class FailingLLM:
    async def stream_with_retry(self, messages, tools=None, **_kwargs):
        del messages, tools
        if False:
            yield TextChunk("")
        raise RuntimeError("llm exploded")


class ToolCallingLLM:
    async def stream_with_retry(self, messages, tools=None, **_kwargs):
        del tools
        messages = runtime_items_to_chat(list(messages))
        if any(msg.get("role") == "tool" for msg in messages):
            yield TextChunk("tool observed")
            return
        yield ToolCallChunk(id="call_1", name="context_echo", arguments={})


class ContextEchoTool(Tool):
    name = "context_echo"
    description = "echo bound runtime context"
    parameters = {"type": "object", "properties": {}, "required": []}

    def __init__(self) -> None:
        self.seen: list[tuple[str | None, str | None]] = []

    async def execute(self, **_) -> ToolResult:
        tenant_key = getattr(self, "_tenant_key", None)
        session_key = getattr(self, "_session_key", None)
        self.seen.append((tenant_key, session_key))
        return ToolResult(content=f"{tenant_key}:{session_key}")


class ProfileAwareAssembler:
    def __init__(self) -> None:
        self.turn_contexts: list[AgentTurnContext] = []

    async def build_context_builder(
        self,
        definition: AgentDefinition,
        turn_context: AgentTurnContext,
        **_,
    ) -> ContextBuilder:
        del definition
        self.turn_contexts.append(turn_context)
        surface = str(turn_context.metadata.get("surface") or "app")
        return ContextBuilder(
            stable_sections=[f"You are running on {surface} surface."],
            tenant_key=turn_context.tenant_key,
            cache_lane=turn_context.agent_name,
            cache_session_key=turn_context.session_key,
        )

    async def build_tool_registry(
        self,
        definition: AgentDefinition,
        turn_context: AgentTurnContext,
        **_,
    ) -> ToolRegistry:
        del definition, turn_context
        return ToolRegistry()


class FakeMemory:
    def __init__(self) -> None:
        self.calls: list[tuple[str, int]] = []

    async def as_section(self, query: str = "", top_k: int = 20) -> str:
        self.calls.append((query, top_k))
        return "# Memory\n\n- skin — remembered dry skin preference"


class FakeSubagent(SubagentBase):
    @property
    def name(self) -> str:
        return "skin_diary"

    def session_key_for(self, tenant_key: str) -> str:
        return f"skin_diary:{tenant_key}"

    def matches(self, session_key: str) -> bool:
        return session_key.startswith("skin_diary:")

    async def make_context_builder(self, tenant_key: str) -> ContextBuilder:
        del tenant_key
        return ContextBuilder(stable_sections=["skin diary subagent"])

    def make_tool_registry(self, tenant_key: str) -> ToolRegistry:
        del tenant_key
        return ToolRegistry()


class FakeEphemeralSubagent(SubagentBase):
    @property
    def name(self) -> str:
        return "research_worker"

    @property
    def kind(self):
        return "ephemeral"

    @property
    def description(self) -> str:
        return "parallel research worker"

    @property
    def when_to_use(self) -> str:
        return "Use for isolated background research."

    @property
    def tool_policy(self) -> SubagentToolPolicy:
        return SubagentToolPolicy(inherit_parent_tools=True, disallowed_tools=["notify_user"])

    @property
    def max_turns(self) -> int:
        return 12


class FakePersistentExecutionAdapter:
    def supports(self, definition: SubagentDefinition) -> bool:
        return definition.kind == "persistent"

    async def execute(
        self,
        request: SubagentRunRequest,
        definition: SubagentDefinition,
    ) -> SubagentRunResult:
        return SubagentRunResult.completed(
            request.run_id,
            summary=f"persistent handled by {definition.name}",
            reply_text="persistent done",
            metadata={"adapter": "fake_persistent"},
        )


class SDKSessionRuntimeTest(unittest.IsolatedAsyncioTestCase):
    async def test_runtime_submit_task_facade_accepts_summary(self) -> None:
        runtime = AgentRuntimeBuilder().add_agent(
            AgentDefinition(
                name="demo",
                llm=FakeLLM(["unused"]),
                stable_sections=["You are a concise test agent."],
            )
        ).build()
        task = TaskEnvelope(
            task_type="dream",
            payload={"tenant_key": "tenant-1"},
            stream="background",
            tenant_key="tenant-1",
            session_key="main:tenant-1",
        )

        queue_id = await runtime.submit_task(task, summary="dream admitted: idle session")
        record = await runtime.stores.task_state_store.get(task.task_id)

        self.assertEqual(queue_id, "mem-1")
        self.assertIsNotNone(record)
        self.assertEqual(record.summary, "dream admitted: idle session")

    async def test_submit_user_message_runs_default_turn_and_persists_history(self) -> None:
        llm = FakeLLM(["hello back"])
        runtime = AgentRuntimeBuilder().add_agent(
            AgentDefinition(
                name="demo",
                llm=llm,
                stable_sections=["You are a concise test agent."],
            )
        ).build()
        session = runtime.session(agent="demo", tenant_key="tenant-1", session_key="main:tenant-1")

        result = await session.submit_user_message("hello")
        stored = await runtime.ingress_queue.store.get(result.ingress_id)
        snapshot = await runtime.stores.session_history_store.load_messages(
            tenant_key="tenant-1",
            session_key="main:tenant-1",
        )

        self.assertIsNotNone(runtime.scheduler)
        self.assertEqual(result.status, "delivered")
        self.assertEqual(result.reply_text, "hello back")
        self.assertEqual(len(result.message_delta), 2)
        self.assertEqual(stored.status, "delivered")  # type: ignore[union-attr]
        self.assertEqual(len(snapshot.messages), 2)
        self.assertIsInstance(snapshot.messages[0], UserMessage)
        self.assertEqual(snapshot.messages[0].content, "hello")
        self.assertIsInstance(snapshot.messages[1], AssistantMessage)
        self.assertEqual(snapshot.messages[1].content, "hello back")

    async def test_runtime_completion_attention_is_sdk_assembled(self) -> None:
        llm = FakeLLM(["completion noted"])
        runtime = AgentRuntimeBuilder().add_agent(
            AgentDefinition(
                name="demo",
                llm=llm,
                stable_sections=["You are a concise test agent."],
                enable_runtime_completions=True,
            )
        ).build()
        event = RuntimeCompletionEvent(
            tenant_key="tenant-1",
            session_key="main:tenant-1",
            task_id="task-1",
            task_type="deep_report",
            status="succeeded",
            summary="deep report is ready",
            reminder_text="tell user the report is ready",
            dedupe_key="deep_report:tenant-1:task-1",
            delivery_policy="notify_or_next_turn",
        )
        await runtime.stores.completion_event_store.upsert(event)
        session = runtime.session(agent="demo", tenant_key="tenant-1", session_key="main:tenant-1")

        result = await session.submit_user_message("any updates?")
        stored = await runtime.stores.completion_event_store.get(event.event_id)

        self.assertEqual(result.status, "delivered")
        self.assertTrue(any(
            "后台任务完成状态" in str(message.get("content"))
            for message in llm.calls[0]
        ))
        self.assertIsNotNone(stored)
        self.assertEqual(stored.consume_status, "consumed")
        self.assertEqual(stored.consumed_by, "provider")

    async def test_runtime_completion_router_uses_sdk_activation_ingress(self) -> None:
        runtime = AgentRuntimeBuilder().add_agent(
            AgentDefinition(
                name="demo",
                llm=FakeLLM(["activation should not drain"]),
                stable_sections=["You are a concise test agent."],
            )
        ).build()
        router = runtime.completion_router()

        routed = await router.publish(RuntimeCompletionEvent(
            tenant_key="tenant-1",
            session_key="main:tenant-1",
            task_id="task-1",
            task_type="deep_report",
            status="succeeded",
            summary="deep report is ready",
            reminder_text="tell user the report is ready",
            dedupe_key="deep_report:tenant-1:task-1",
            delivery_policy="notify_or_next_turn",
        ))
        ingress = await runtime.ingress_queue.store.get(routed.activation_ingress_id)
        stored = await runtime.stores.completion_event_store.get(routed.event.event_id)

        self.assertEqual(routed.decision.action, "system_activation")
        self.assertIsNotNone(ingress)
        self.assertEqual(ingress.status, "queued")  # type: ignore[union-attr]
        self.assertEqual(ingress.message_type, "system_activation")  # type: ignore[union-attr]
        self.assertIsNotNone(stored)
        self.assertEqual(stored.consume_status, "routed")

        await runtime.scheduler.drain("main:tenant-1")
        consumed = await runtime.stores.completion_event_store.get(routed.event.event_id)
        self.assertIsNotNone(consumed)
        self.assertEqual(consumed.consume_status, "consumed")
        self.assertEqual(consumed.consumed_by, "system_activation")

    async def test_submit_user_message_without_drain_returns_queued_receipt(self) -> None:
        runtime = AgentRuntimeBuilder().add_agent(
            AgentDefinition(
                name="demo",
                llm=FakeLLM(["should not run yet"]),
                stable_sections=["You are a concise test agent."],
            )
        ).build()
        session = runtime.session(agent="demo", tenant_key="tenant-1", session_key="main:tenant-1")

        receipt = await session.submit_user_message("hello", drain=False)
        stored = await runtime.ingress_queue.store.get(receipt.ingress_id)
        snapshot = await runtime.stores.session_history_store.load_messages(
            tenant_key="tenant-1",
            session_key="main:tenant-1",
        )

        self.assertEqual(receipt.status, "queued")
        self.assertEqual(receipt.message_type, "user_message")
        self.assertEqual(stored.status, "queued")  # type: ignore[union-attr]
        self.assertEqual(snapshot.messages, [])

    async def test_tool_context_binding_does_not_mutate_definition_tool(self) -> None:
        tool = ContextEchoTool()
        runtime = AgentRuntimeBuilder().add_agent(
            AgentDefinition(
                name="demo",
                llm=ToolCallingLLM(),
                stable_sections=["You are a concise test agent."],
                tools=[tool],
            )
        ).build()

        session_a = runtime.session(agent="demo", tenant_key="tenant-a", session_key="main:tenant-a")
        session_b = runtime.session(agent="demo", tenant_key="tenant-b", session_key="main:tenant-b")
        result_a = await session_a.submit_user_message("call tool")
        result_b = await session_b.submit_user_message("call tool")

        self.assertEqual(result_a.status, "delivered")
        self.assertEqual(result_b.status, "delivered")
        self.assertEqual(tool.seen, [
            ("tenant-a", "main:tenant-a"),
            ("tenant-b", "main:tenant-b"),
        ])
        self.assertFalse(hasattr(tool, "_tenant_key"))
        self.assertFalse(hasattr(tool, "_session_key"))

    async def test_memory_factory_is_assembled_into_dynamic_context(self) -> None:
        llm = FakeLLM(["memory aware"])
        memory = FakeMemory()
        factory_calls: list[dict] = []

        def memory_factory(*, tenant_key: str, session_key: str, agent_name: str):
            factory_calls.append({
                "tenant_key": tenant_key,
                "session_key": session_key,
                "agent_name": agent_name,
            })
            return memory

        runtime = AgentRuntimeBuilder().add_agent(
            AgentDefinition(
                name="demo",
                llm=llm,
                stable_sections=["You are a concise test agent."],
                memory_factory=memory_factory,
                memory_top_k=3,
                memory_context_source="test_memory",
            )
        ).build()
        session = runtime.session(agent="demo", tenant_key="tenant-1", session_key="main:tenant-1")

        result = await session.submit_user_message("dry skin")

        self.assertEqual(result.status, "delivered")
        self.assertEqual(factory_calls, [{
            "tenant_key": "tenant-1",
            "session_key": "main:tenant-1",
            "agent_name": "demo",
        }])
        self.assertEqual(memory.calls, [("dry skin", 3)])
        system_messages = [msg for msg in llm.calls[0] if msg.get("role") == "system"]
        self.assertEqual(len(system_messages), 1)
        self.assertIn("remembered dry skin preference", system_messages[0]["content"])

    async def test_custom_agent_assembler_can_use_turn_metadata(self) -> None:
        llm = FakeLLM(["profile aware"])
        assembler = ProfileAwareAssembler()
        runtime = AgentRuntimeBuilder().add_agent(
            AgentDefinition(
                name="demo",
                llm=llm,
                stable_sections=["This should be replaced by custom assembler."],
                metadata={"business": "test"},
            )
        ).with_agent_assembler(assembler).build()
        session = runtime.session(agent="demo", tenant_key="tenant-1", session_key="main:tenant-1")

        result = await session.submit_user_message(
            "hello",
            payload_json={
                "metadata": {"surface": "device"},
                "origin_session_key": "main:origin",
            },
        )

        self.assertEqual(result.status, "delivered")
        self.assertEqual(len(assembler.turn_contexts), 1)
        self.assertEqual(assembler.turn_contexts[0].agent_name, "demo")
        self.assertEqual(assembler.turn_contexts[0].tenant_key, "tenant-1")
        self.assertEqual(assembler.turn_contexts[0].session_key, "main:tenant-1")
        self.assertEqual(assembler.turn_contexts[0].metadata["business"], "test")
        self.assertEqual(assembler.turn_contexts[0].metadata["surface"], "device")
        system_messages = [msg for msg in llm.calls[0] if msg.get("role") == "system"]
        self.assertEqual(len(system_messages), 1)
        self.assertIn("device surface", system_messages[0]["content"])

    async def test_work_items_are_assembled_into_prompt_attention_and_tools(self) -> None:
        llm = FakeLLM(["ready"])
        runtime = AgentRuntimeBuilder().add_agent(
            AgentDefinition(
                name="demo",
                llm=llm,
                stable_sections=["You are a concise test agent."],
                enable_work_items=True,
            )
        ).build()
        session = runtime.session(agent="demo", tenant_key="tenant-1", session_key="main:tenant-1")

        result = await session.submit_user_message("plan a complex task")

        self.assertEqual(result.status, "delivered")
        self.assertIsNotNone(runtime.stores.work_item_store)
        system_messages = [msg for msg in llm.calls[0] if msg.get("role") == "system"]
        self.assertEqual(len(system_messages), 1)
        self.assertIn("WorkItem 治理规则", system_messages[0]["content"])
        tool_names = [
            schema.get("function", {}).get("name")
            for schema in llm.tool_schemas[0]
        ]
        self.assertIn("create_work_item", tool_names)
        self.assertIn("update_checklist", tool_names)
        self.assertIn("attach_evidence", tool_names)
        self.assertIn("complete_work_item", tool_names)

    async def test_subagent_base_is_wrapped_into_runtime_registry(self) -> None:
        subagent = FakeSubagent()
        runtime = AgentRuntimeBuilder().add_agent(
            AgentDefinition(
                name="demo",
                llm=FakeLLM(["ok"]),
                subagents=[subagent],
            )
        ).build()

        registry = runtime.subagent_registry("demo")
        definition = registry.require("skin_diary")

        self.assertEqual(registry.names(), ["skin_diary"])
        self.assertEqual(definition.kind, "persistent")
        self.assertIs(definition.adapter, subagent)
        self.assertEqual(definition.session_key_for("tenant-1"), "skin_diary:tenant-1")
        self.assertIs(registry.find_by_session_key("skin_diary:tenant-1"), definition)

    async def test_ephemeral_subagent_base_is_wrapped_into_runtime_registry(self) -> None:
        subagent = FakeEphemeralSubagent()
        runtime = AgentRuntimeBuilder().add_agent(
            AgentDefinition(
                name="demo",
                llm=FakeLLM(["ok"]),
                subagents=[subagent],
            )
        ).build()

        definition = runtime.subagent_registry("demo").require("research_worker")
        descriptor = definition.to_descriptor()

        self.assertEqual(definition.kind, "ephemeral")
        self.assertIs(definition.adapter, subagent)
        self.assertEqual(definition.context_policy, "inherit_parent_summary")
        self.assertEqual(definition.result_contract, "artifact_summary")
        self.assertEqual(definition.default_run_mode, "background")
        self.assertEqual(definition.max_turns, 12)
        self.assertEqual(descriptor["tool_policy"]["disallowed_tools"], ["notify_user"])
        self.assertIsNone(definition.session_key_for("tenant-1"))
        self.assertFalse(definition.matches_session_key("research_worker:tenant-1"))

    async def test_explicit_subagent_definition_is_registered(self) -> None:
        runtime = AgentRuntimeBuilder().add_agent(
            AgentDefinition(
                name="demo",
                llm=FakeLLM(["ok"]),
                subagents=[
                    SubagentDefinition(
                        name="research_worker",
                        description="parallel research worker",
                        when_to_use="Use for independent background research.",
                        kind="ephemeral",
                        default_run_mode="background",
                        context_policy="inherit_parent_summary",
                        result_contract="artifact_summary",
                        tool_policy=SubagentToolPolicy(
                            inherit_parent_tools=True,
                            disallowed_tools=["notify_user"],
                        ),
                        max_turns=12,
                    )
                ],
            )
        ).build()

        descriptor = runtime.subagent_registry("demo").descriptors()[0]

        self.assertEqual(descriptor["name"], "research_worker")
        self.assertEqual(descriptor["kind"], "ephemeral")
        self.assertEqual(descriptor["context_policy"], "inherit_parent_summary")
        self.assertEqual(descriptor["result_contract"], "artifact_summary")
        self.assertTrue(descriptor["tool_policy"]["inherit_parent_tools"])
        self.assertEqual(descriptor["tool_policy"]["disallowed_tools"], ["notify_user"])

    async def test_duplicate_subagent_definitions_are_rejected_at_build_time(self) -> None:
        builder = AgentRuntimeBuilder().add_agent(
            AgentDefinition(
                name="demo",
                llm=FakeLLM(["ok"]),
                subagents=[
                    FakeSubagent(),
                    SubagentDefinition(name="skin_diary", kind="external", result_contract="external"),
                ],
            )
        )

        with self.assertRaisesRegex(ValueError, "duplicate subagent definition"):
            builder.build()

    async def test_ephemeral_subagent_dispatch_creates_admitted_run(self) -> None:
        runtime = AgentRuntimeBuilder().add_agent(
            AgentDefinition(
                name="demo",
                llm=FakeLLM(["ok"]),
                subagents=[
                    SubagentDefinition(
                        name="research_worker",
                        kind="ephemeral",
                        default_run_mode="background",
                        context_policy="inherit_parent_summary",
                        result_contract="artifact_summary",
                        tool_policy=SubagentToolPolicy(inherit_parent_tools=True),
                    )
                ],
            )
        ).build()

        run = await runtime.subagent_dispatcher("demo").dispatch(
            SubagentDispatchRequest(
                tenant_key="tenant-1",
                parent_session_key="main:tenant-1",
                subagent_name="research_worker",
                objective="research sunscreen product claims",
                source="main_agent",
                input_refs={"cursor": "12:18"},
            )
        )
        stored = await runtime.stores.subagent_run_store.get_run(run.run_id)  # type: ignore[union-attr]

        self.assertEqual(run.status, "admitted")
        self.assertEqual(run.session_key, "main:tenant-1")
        self.assertEqual(run.run_mode, "background")
        self.assertEqual(run.delivery_policy, "best_effort")
        self.assertEqual(run.expected_artifacts, ["summary"])
        self.assertEqual(run.input_refs["parent_session_key"], "main:tenant-1")
        self.assertEqual(run.input_refs["context_policy"], "inherit_parent_summary")
        self.assertEqual(run.payload["subagent_kind"], "ephemeral")
        self.assertIsNotNone(stored)
        self.assertEqual(stored.run_id, run.run_id)  # type: ignore[union-attr]

    async def test_persistent_subagent_dispatch_targets_own_session(self) -> None:
        runtime = AgentRuntimeBuilder().add_agent(
            AgentDefinition(
                name="demo",
                llm=FakeLLM(["ok"]),
                subagents=[
                    SubagentDefinition.from_base(
                        FakeSubagent(),
                        result_contract="runtime_task_completion",
                    )
                ],
            )
        ).build()

        run = await runtime.subagent_dispatcher("demo").dispatch(
            SubagentDispatchRequest(
                tenant_key="tenant-1",
                parent_session_key="main:tenant-1",
                subagent_name="skin_diary",
                objective="generate today's skin diary",
                owner_type="runtime_task",
                owner_id="task_1",
            )
        )

        self.assertEqual(run.status, "admitted")
        self.assertEqual(run.session_key, "skin_diary:tenant-1")
        self.assertEqual(run.delivery_policy, "must_run")
        self.assertEqual(run.owner_type, "runtime_task")
        self.assertEqual(run.owner_id, "task_1")
        self.assertEqual(run.payload["result_contract"], "runtime_task_completion")

    async def test_ephemeral_subagent_executor_produces_artifact_summary(self) -> None:
        llm = FakeLLM(["Scope: sunscreen claims\nResult: evidence is mixed"])
        runtime = AgentRuntimeBuilder().add_agent(
            AgentDefinition(
                name="demo",
                llm=llm,
                stable_sections=["You are the parent agent."],
                subagents=[
                    SubagentDefinition(
                        name="research_worker",
                        description="parallel research worker",
                        when_to_use="Use for isolated research.",
                        kind="ephemeral",
                        default_run_mode="background",
                        context_policy="inherit_parent_summary",
                        result_contract="artifact_summary",
                        tool_policy=SubagentToolPolicy(inherit_parent_tools=False),
                    )
                ],
            )
        ).build()
        run = await runtime.subagent_dispatcher("demo").dispatch(
            SubagentDispatchRequest(
                tenant_key="tenant-1",
                parent_session_key="main:tenant-1",
                subagent_name="research_worker",
                objective="research sunscreen product claims",
                source="main_agent",
            )
        )

        result = await runtime.subagent_executor("demo").execute(run.run_id)
        stored = await runtime.stores.subagent_run_store.get_run(run.run_id)  # type: ignore[union-attr]

        self.assertEqual(result.status, "completed")
        self.assertEqual(result.reply_text, "")
        self.assertEqual(result.summary, "Scope: sunscreen claims Result: evidence is mixed")
        self.assertEqual(len(result.artifacts), 1)
        self.assertEqual(result.artifacts[0].artifact_type, "summary")
        self.assertIn("evidence is mixed", result.artifacts[0].content)
        self.assertEqual(stored.status, "completed")  # type: ignore[union-attr]
        system_messages = [msg for msg in llm.calls[0] if msg.get("role") == "system"]
        self.assertEqual(len(system_messages), 1)
        self.assertIn("Ephemeral Subagent", system_messages[0]["content"])
        user_messages = [msg for msg in llm.calls[0] if msg.get("role") == "user"]
        self.assertEqual(len(user_messages), 1)
        self.assertIn("research sunscreen product claims", user_messages[0]["content"])

    async def test_default_subagent_executor_skips_persistent_subagent(self) -> None:
        runtime = AgentRuntimeBuilder().add_agent(
            AgentDefinition(
                name="demo",
                llm=FakeLLM(["should not run"]),
                subagents=[SubagentDefinition.from_base(FakeSubagent())],
            )
        ).build()
        run = await runtime.subagent_dispatcher("demo").dispatch(
            SubagentDispatchRequest(
                tenant_key="tenant-1",
                parent_session_key="main:tenant-1",
                subagent_name="skin_diary",
                objective="generate diary",
            )
        )

        result = await runtime.subagent_executor("demo").execute(run.run_id)

        self.assertEqual(result.status, "skipped")
        self.assertIn("persistent subagent execution is not wired", result.summary)

    async def test_custom_persistent_adapter_runs_through_subagent_executor_router(self) -> None:
        runtime = (
            AgentRuntimeBuilder()
            .add_agent(
                AgentDefinition(
                    name="demo",
                    llm=FakeLLM(["should not run"]),
                    subagents=[SubagentDefinition.from_base(FakeSubagent())],
                )
            )
            .with_subagent_execution_adapter("demo", FakePersistentExecutionAdapter())
            .build()
        )
        run = await runtime.subagent_dispatcher("demo").dispatch(
            SubagentDispatchRequest(
                tenant_key="tenant-1",
                parent_session_key="main:tenant-1",
                subagent_name="skin_diary",
                objective="generate diary",
            )
        )

        result = await runtime.subagent_executor("demo").execute(run.run_id)

        self.assertEqual(result.status, "completed")
        self.assertEqual(result.reply_text, "persistent done")
        self.assertEqual(result.summary, "persistent handled by skin_diary")
        self.assertEqual(result.metadata["adapter"], "fake_persistent")

    async def test_system_activation_uses_same_ingress_scheduler_path(self) -> None:
        runtime = AgentRuntimeBuilder().add_agent(
            AgentDefinition(
                name="demo",
                llm=FakeLLM(["activation handled"]),
                stable_sections=["You are a concise test agent."],
            )
        ).build()
        session = runtime.session(agent="demo", tenant_key="tenant-1", session_key="main:tenant-1")
        request = SystemActivationRequest(
            tenant_key="tenant-1",
            session_key="main:tenant-1",
            activation_kind="test_activation",
            summary="test activation",
            reminder_text="Please handle the background update.",
        )

        result = await session.submit_system_activation(request)
        stored = await runtime.ingress_queue.store.get(result.ingress_id)
        snapshot = await runtime.stores.session_history_store.load_messages(
            tenant_key="tenant-1",
            session_key="main:tenant-1",
        )

        self.assertEqual(result.status, "delivered")
        self.assertEqual(result.reply_text, "activation handled")
        self.assertEqual(len(result.message_delta), 2)
        self.assertEqual(stored.status, "delivered")  # type: ignore[union-attr]
        self.assertEqual(len(snapshot.messages), 2)
        self.assertIsInstance(snapshot.messages[0], UserMessage)
        self.assertEqual(snapshot.messages[0].content, "Please handle the background update.")
        self.assertEqual(snapshot.messages[1].content, "activation handled")

    async def test_best_effort_system_activation_returns_dropped_result_when_session_busy(self) -> None:
        runtime = AgentRuntimeBuilder().add_agent(
            AgentDefinition(
                name="demo",
                llm=FakeLLM(["should not run"]),
                stable_sections=["You are a concise test agent."],
            )
        ).build()
        session = runtime.session(agent="demo", tenant_key="tenant-1", session_key="main:tenant-1")
        self.assertIsNotNone(runtime.scheduler)
        await runtime.scheduler._set_busy("main:tenant-1", True)  # type: ignore[union-attr]
        request = SystemActivationRequest(
            tenant_key="tenant-1",
            session_key="main:tenant-1",
            activation_kind="test_activation",
            summary="test activation",
            reminder_text="Please handle the background update.",
        )

        result = await session.submit_system_activation(request)
        stored = await runtime.ingress_queue.store.get(result.ingress_id)

        self.assertEqual(result.status, "dropped")
        self.assertEqual(result.message_delta, [])
        self.assertIsNone(result.error)
        self.assertEqual(stored.status, "dropped")  # type: ignore[union-attr]

        await runtime.scheduler._set_busy("main:tenant-1", False)  # type: ignore[union-attr]

    async def test_submit_user_message_returns_failed_result_when_executor_fails(self) -> None:
        runtime = AgentRuntimeBuilder().add_agent(
            AgentDefinition(
                name="demo",
                llm=FailingLLM(),
                stable_sections=["You are a concise test agent."],
            )
        ).build()
        session = runtime.session(agent="demo", tenant_key="tenant-1", session_key="main:tenant-1")

        result = await session.submit_user_message("hello")
        stored = await runtime.ingress_queue.store.get(result.ingress_id)
        snapshot = await runtime.stores.session_history_store.load_messages(
            tenant_key="tenant-1",
            session_key="main:tenant-1",
        )

        self.assertEqual(result.status, "failed")
        self.assertIn("llm exploded", result.error or "")
        self.assertEqual(len(result.message_delta), 1)
        self.assertIsInstance(result.message_delta[0], UserMessage)
        self.assertEqual(stored.status, "failed")  # type: ignore[union-attr]
        self.assertEqual(len(snapshot.messages), 1)


if __name__ == "__main__":
    unittest.main()
