"""Focused tests for tool visibility, permission, validation, and scheduling."""

from __future__ import annotations

import asyncio
import json
import unittest

from simpleclaw.core.messages import ToolCall
from simpleclaw.harness.approval import InMemoryToolApprovalStore
from simpleclaw.sdk.assembler import AgentTurnContext, DefaultAgentAssembler
from simpleclaw.sdk.definition import AgentDefinition
from simpleclaw.tools.base import Tool, ToolResult
from simpleclaw.tools.builtin.edit import EditTool
from simpleclaw.tools.builtin.exec import ExecTool
from simpleclaw.tools.builtin.read import ReadTool
from simpleclaw.tools.builtin.write import WriteTool
from simpleclaw.tools.catalog import ToolAvailabilityState, ToolExposureState
from simpleclaw.tools.registry import ToolRegistry
from simpleclaw.tools.state import InMemoryToolStateStore


class _DeferredTool(Tool):
    name = "deferred"
    description = "deferred test tool"
    parameters = {
        "type": "object",
        "properties": {},
        "additionalProperties": False,
    }
    should_defer = True

    async def execute(self) -> ToolResult:
        return ToolResult(content="executed")


class _SchemaTool(Tool):
    name = "schema_tool"
    description = "schema validation test tool"
    parameters = {
        "type": "object",
        "properties": {"value": {"type": "integer"}},
        "required": ["value"],
        "additionalProperties": False,
    }

    def __init__(self) -> None:
        self.cast_count = 0
        self.execute_count = 0

    def cast_params(self, params: dict) -> dict:
        self.cast_count += 1
        return params

    async def execute(self, *, value: int) -> ToolResult:
        self.execute_count += 1
        return ToolResult(content=str(value))


class _ApprovalTool(Tool):
    name = "approval_tool"
    description = "approval test tool"
    parameters = {
        "type": "object",
        "properties": {"value": {"type": "integer"}},
        "required": ["value"],
        "additionalProperties": False,
    }
    requires_approval = True

    def __init__(self) -> None:
        self.execute_count = 0

    async def execute(self, *, value: int) -> ToolResult:
        self.execute_count += 1
        return ToolResult(content=str(value))


class _ConcurrencyTracker:
    def __init__(self) -> None:
        self.active = 0
        self.max_active = 0

    async def enter(self) -> None:
        self.active += 1
        self.max_active = max(self.max_active, self.active)
        await asyncio.sleep(0.03)
        self.active -= 1


class _TrackedTool(Tool):
    description = "concurrency test tool"
    parameters = {"type": "object", "properties": {}, "additionalProperties": False}

    def __init__(self, name: str, tracker: _ConcurrencyTracker, *, safe: bool) -> None:
        self.name = name
        self._tracker = tracker
        self.concurrency_safe = safe

    async def execute(self) -> ToolResult:
        await self._tracker.enter()
        return ToolResult(content="ok")


class _SourceAvailabilityPolicy:
    async def resolve(self, turn_context: AgentTurnContext, tools: list[Tool]) -> ToolAvailabilityState:
        del tools
        if turn_context.source == "blocked":
            return ToolAvailabilityState(disabled_tools={"deferred"})
        return ToolAvailabilityState()


class ToolGovernanceTest(unittest.IsolatedAsyncioTestCase):
    async def test_builtin_tools_declare_risk_levels(self) -> None:
        self.assertEqual(ReadTool().risk_level, "low")
        self.assertEqual(WriteTool().risk_level, "high")
        self.assertEqual(EditTool().risk_level, "high")
        self.assertEqual(ExecTool().risk_level, "high")

    async def test_hidden_deferred_tool_is_eligible_but_disabled_tool_is_not(self) -> None:
        exposure = ToolExposureState()
        availability = ToolAvailabilityState()
        registry = ToolRegistry(
            exposure_state=exposure,
            availability_state=availability,
        )
        registry.register(_DeferredTool())

        self.assertEqual(registry.schemas(), [])
        hidden_result = await registry.execute(ToolCall(id="1", name="deferred", arguments={}))
        self.assertTrue(hidden_result.ok)

        availability.disable("deferred")
        disabled_result = await registry.execute(ToolCall(id="2", name="deferred", arguments={}))
        self.assertFalse(disabled_result.ok)
        self.assertIn("Unknown tool", disabled_result.content)

    async def test_json_schema_rejects_raw_model_input_before_cast(self) -> None:
        tool = _SchemaTool()
        registry = ToolRegistry()
        registry.register(tool)

        result = await registry.execute(
            ToolCall(id="1", name="schema_tool", arguments={"value": "1", "extra": True})
        )

        self.assertFalse(result.ok)
        self.assertIn("Invalid parameters", result.content)
        self.assertEqual(tool.cast_count, 0)
        self.assertEqual(tool.execute_count, 0)

    async def test_approval_is_one_shot_and_bound_to_exact_arguments(self) -> None:
        tool = _ApprovalTool()
        approval_store = InMemoryToolApprovalStore()
        registry = ToolRegistry(approval_store=approval_store)
        registry.register(tool)

        first = await registry.execute(
            ToolCall(id="1", name="approval_tool", arguments={"value": 1})
        )
        first_payload = json.loads(first.content)
        self.assertEqual(first_payload["action"], "approval_required")
        self.assertEqual(tool.execute_count, 0)
        self.assertTrue(await approval_store.approve(
            first_payload["approval_id"],
            decided_by="user-1",
        ))

        changed = await registry.execute(
            ToolCall(id="2", name="approval_tool", arguments={"value": 2})
        )
        self.assertEqual(json.loads(changed.content)["action"], "approval_required")
        self.assertEqual(tool.execute_count, 0)

        approved = await registry.execute(
            ToolCall(id="3", name="approval_tool", arguments={"value": 1})
        )
        self.assertTrue(approved.ok)
        self.assertEqual(tool.execute_count, 1)

        consumed = await registry.execute(
            ToolCall(id="4", name="approval_tool", arguments={"value": 1})
        )
        self.assertEqual(json.loads(consumed.content)["action"], "approval_required")
        self.assertEqual(tool.execute_count, 1)

    async def test_unsafe_calls_are_serial_and_safe_calls_can_overlap(self) -> None:
        unsafe_tracker = _ConcurrencyTracker()
        unsafe_registry = ToolRegistry()
        unsafe_registry.register(_TrackedTool("unsafe_1", unsafe_tracker, safe=False))
        unsafe_registry.register(_TrackedTool("unsafe_2", unsafe_tracker, safe=False))

        await asyncio.gather(
            unsafe_registry.execute(ToolCall(id="1", name="unsafe_1", arguments={})),
            unsafe_registry.execute(ToolCall(id="2", name="unsafe_2", arguments={})),
        )
        self.assertEqual(unsafe_tracker.max_active, 1)

        safe_tracker = _ConcurrencyTracker()
        safe_registry = ToolRegistry()
        safe_registry.register(_TrackedTool("safe_1", safe_tracker, safe=True))
        safe_registry.register(_TrackedTool("safe_2", safe_tracker, safe=True))

        await asyncio.gather(
            safe_registry.execute(ToolCall(id="3", name="safe_1", arguments={})),
            safe_registry.execute(ToolCall(id="4", name="safe_2", arguments={})),
        )
        self.assertEqual(safe_tracker.max_active, 2)

    async def test_exposure_state_persists_per_session_without_cross_session_leak(self) -> None:
        store = InMemoryToolStateStore()
        state = ToolExposureState()
        state.discover("deferred")
        await store.save_exposure(
            tenant_key="tenant-1",
            session_key="session-a",
            agent_name="agent",
            state=state,
        )

        same_session = await store.load_exposure(
            tenant_key="tenant-1",
            session_key="session-a",
            agent_name="agent",
        )
        other_session = await store.load_exposure(
            tenant_key="tenant-1",
            session_key="session-b",
            agent_name="agent",
        )

        self.assertIsNotNone(same_session)
        self.assertIn("deferred", same_session.discovered_tools)  # type: ignore[union-attr]
        self.assertIsNone(other_session)

    async def test_approval_survives_registry_rebuild_and_is_session_bound(self) -> None:
        approval_store = InMemoryToolApprovalStore()
        first_tool = _ApprovalTool()
        first_tool._agent_name = "agent-a"  # type: ignore[attr-defined]
        first_tool._tenant_key = "tenant-1"  # type: ignore[attr-defined]
        first_tool._session_key = "session-a"  # type: ignore[attr-defined]
        first_registry = ToolRegistry(approval_store=approval_store)
        first_registry.register(first_tool)

        requested = await first_registry.execute(
            ToolCall(id="1", name="approval_tool", arguments={"value": 1})
        )
        approval_id = json.loads(requested.content)["approval_id"]
        self.assertFalse(await approval_store.approve(
            approval_id,
            agent_name="agent-b",
            tenant_key="tenant-1",
            session_key="session-a",
        ))
        self.assertFalse(await approval_store.approve(
            approval_id,
            tenant_key="tenant-1",
            session_key="session-b",
        ))
        self.assertTrue(await approval_store.approve(
            approval_id,
            agent_name="agent-a",
            tenant_key="tenant-1",
            session_key="session-a",
        ))

        rebuilt_tool = _ApprovalTool()
        rebuilt_tool._agent_name = "agent-a"  # type: ignore[attr-defined]
        rebuilt_tool._tenant_key = "tenant-1"  # type: ignore[attr-defined]
        rebuilt_tool._session_key = "session-a"  # type: ignore[attr-defined]
        rebuilt_registry = ToolRegistry(approval_store=approval_store)
        rebuilt_registry.register(rebuilt_tool)
        approved = await rebuilt_registry.execute(
            ToolCall(id="2", name="approval_tool", arguments={"value": 1})
        )

        self.assertTrue(approved.ok)
        self.assertEqual(rebuilt_tool.execute_count, 1)

        other_session_tool = _ApprovalTool()
        other_session_tool._agent_name = "agent-a"  # type: ignore[attr-defined]
        other_session_tool._tenant_key = "tenant-1"  # type: ignore[attr-defined]
        other_session_tool._session_key = "session-b"  # type: ignore[attr-defined]
        other_session_registry = ToolRegistry(approval_store=approval_store)
        other_session_registry.register(other_session_tool)
        other_session = await other_session_registry.execute(
            ToolCall(id="3", name="approval_tool", arguments={"value": 1})
        )
        self.assertEqual(json.loads(other_session.content)["action"], "approval_required")
        self.assertEqual(other_session_tool.execute_count, 0)

    async def test_default_assembler_builds_turn_bound_tools_from_session_exposure(self) -> None:
        state_store = InMemoryToolStateStore()
        persisted = ToolExposureState(discovered_tools={"deferred"})
        await state_store.save_exposure(
            tenant_key="tenant-1",
            session_key="session-a",
            agent_name="agent",
            state=persisted,
        )
        prototype = _DeferredTool()
        definition = AgentDefinition(
            name="agent",
            llm=object(),  # type: ignore[arg-type]
            tools=[prototype],
        )
        assembler = DefaultAgentAssembler()
        turn_a = AgentTurnContext(
            agent_name="agent",
            tenant_key="tenant-1",
            session_key="session-a",
            ingress_id="turn-a",
            message_type="user_message",
            turn_kind="user",
            source="test",
        )
        turn_b = AgentTurnContext(
            agent_name="agent",
            tenant_key="tenant-1",
            session_key="session-b",
            ingress_id="turn-b",
            message_type="user_message",
            turn_kind="user",
            source="test",
        )

        registry_a = await assembler.build_tool_registry(
            definition,
            turn_a,
            runtime_services=None,
            tool_state_store=state_store,
        )
        registry_b = await assembler.build_tool_registry(
            definition,
            turn_b,
            runtime_services=None,
            tool_state_store=state_store,
        )

        self.assertEqual(
            [schema["function"]["name"] for schema in registry_a.schemas()],
            ["deferred", "tool_search"],
        )
        self.assertEqual(
            [schema["function"]["name"] for schema in registry_b.schemas()],
            ["tool_search"],
        )
        self.assertIsNot(registry_a.tools[0], prototype)
        self.assertEqual(getattr(registry_a.tools[0], "_session_key"), "session-a")
        self.assertEqual(getattr(registry_a.tools[0], "_agent_name"), "agent")

    async def test_availability_is_recomputed_per_turn_and_tool_search_uses_snapshot(self) -> None:
        definition = AgentDefinition(
            name="agent",
            llm=object(),  # type: ignore[arg-type]
            tools=[_DeferredTool()],
            tool_availability_policy=_SourceAvailabilityPolicy(),
        )
        assembler = DefaultAgentAssembler()
        available_turn = AgentTurnContext(
            agent_name="agent",
            tenant_key="tenant-1",
            session_key="session-a",
            ingress_id="turn-a",
            message_type="user_message",
            turn_kind="user",
            source="interactive",
        )
        blocked_turn = AgentTurnContext(
            agent_name="agent",
            tenant_key="tenant-1",
            session_key="session-a",
            ingress_id="turn-b",
            message_type="runtime_event",
            turn_kind="activation",
            source="blocked",
        )

        available_registry = await assembler.build_tool_registry(
            definition,
            available_turn,
            runtime_services=None,
        )
        blocked_registry = await assembler.build_tool_registry(
            definition,
            blocked_turn,
            runtime_services=None,
        )

        self.assertEqual(
            [schema["function"]["name"] for schema in available_registry.schemas()],
            ["tool_search"],
        )
        self.assertEqual(blocked_registry.schemas(), [])

        searched = await available_registry.execute(
            ToolCall(id="search", name="tool_search", arguments={"query": "deferred"})
        )
        self.assertTrue(searched.ok)
        self.assertEqual(
            [schema["function"]["name"] for schema in available_registry.schemas()],
            ["deferred", "tool_search"],
        )


if __name__ == "__main__":
    unittest.main()
