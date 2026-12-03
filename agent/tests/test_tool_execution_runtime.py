"""Tests for unified tool execution runtime."""

from __future__ import annotations

import json
import unittest

from simpleclaw.core.messages import ToolCall
from simpleclaw.harness.lifecycle import ToolGateDecision, ToolInvocationContext, ToolLifecycle
from simpleclaw.runtime.task_protocol import TaskEnvelope
from simpleclaw.tools.base import Tool, ToolResult
from simpleclaw.tools.registry import ToolRegistry


class _FakeRuntimeServices:
    def __init__(self) -> None:
        self.submitted: list[TaskEnvelope] = []

    async def submit_task(self, task: TaskEnvelope) -> str:
        self.submitted.append(task)
        return "queue-1"


class _InvocationStore:
    def __init__(self) -> None:
        self.started = []

    async def record_started(self, record) -> None:
        self.started.append(record)

    async def mark_completed(self, invocation_id, completion) -> None:
        return None


class _InlineJsonTool(Tool):
    name = "inline_json"
    description = "return structured json"
    parameters = {"type": "object", "properties": {}, "required": []}

    async def execute(self, **_) -> ToolResult:
        return ToolResult(content=json.dumps({"action": "deduped"}))


class _ValidatedTool(Tool):
    name = "validated"
    description = "validate params"
    parameters = {"type": "object", "properties": {"value": {"type": "string"}}, "required": ["value"]}

    def validate_params(self, params: dict) -> list[str]:
        return [] if params.get("value") else ["value is required"]

    async def execute(self, **_) -> ToolResult:
        return ToolResult(content="ok")


class _DurableTool(Tool):
    name = "durable"
    description = "submit a durable task"
    parameters = {"type": "object", "properties": {}, "required": []}
    execution_mode = "durable"

    async def prepare_task(self, **_) -> TaskEnvelope:
        return TaskEnvelope(
            task_type="durable",
            payload={"x": 1},
            stream="test_stream",
            tenant_key="tenant-1",
        )


class _DenyHook:
    def __init__(self) -> None:
        self.seen: list[ToolInvocationContext] = []

    async def before_tool(self, ctx: ToolInvocationContext) -> ToolGateDecision:
        self.seen.append(ctx)
        return ToolGateDecision.deny(
            action="deferred",
            reason="need_context",
            phase="prerequisite_missing",
            message_focus="ask for context first",
            facts={"tenant_key": ctx.tenant_key},
        )


class ToolExecutionRuntimeTest(unittest.IsolatedAsyncioTestCase):
    async def test_structured_success_action_is_ok(self) -> None:
        registry = ToolRegistry()
        registry.register(_InlineJsonTool())

        result = await registry.execute(ToolCall(id="1", name="inline_json", arguments={}))

        self.assertTrue(result.ok)
        self.assertEqual(json.loads(result.content)["action"], "deduped")

    async def test_validation_error_returns_hint(self) -> None:
        registry = ToolRegistry()
        registry.register(_ValidatedTool())

        result = await registry.execute(ToolCall(id="1", name="validated", arguments={}))

        self.assertFalse(result.ok)
        self.assertIn("Invalid parameters", result.content)
        self.assertIn("try a different approach", result.content)

    async def test_invocation_record_keeps_source_message_id(self) -> None:
        store = _InvocationStore()
        registry = ToolRegistry(invocation_store=store)
        tool = _ValidatedTool()
        tool._tenant_key = "user-1"  # type: ignore[attr-defined]
        tool._session_key = "chat-1"  # type: ignore[attr-defined]
        tool._message_id = "message-1"  # type: ignore[attr-defined]
        registry.register(tool)

        result = await registry.execute(
            ToolCall(id="call-1", name="validated", arguments={"value": "ok"})
        )

        self.assertTrue(result.ok)
        self.assertEqual(store.started[0].source_message_id, "message-1")

    async def test_durable_tool_submits_task_once(self) -> None:
        runtime = _FakeRuntimeServices()
        registry = ToolRegistry(runtime_services=runtime)  # type: ignore[arg-type]
        registry.register(_DurableTool())

        result = await registry.execute(ToolCall(id="1", name="durable", arguments={}))

        self.assertTrue(result.ok)
        self.assertEqual(len(runtime.submitted), 1)
        payload = json.loads(result.content)
        self.assertEqual(payload["action"], "queued")
        self.assertEqual(payload["queue_id"], "queue-1")

    async def test_bound_request_link_logs_inline_and_durable_without_params(self) -> None:
        from Mojing.api.request_link import RequestLink, bind, reset
        from loguru import logger

        lines: list[str] = []
        handler_id = logger.add(lambda message: lines.append(str(message).rstrip()), format="{message}")
        token = bind(RequestLink(trace_id="t1", user_id="u1"))
        try:
            inline_registry = ToolRegistry()
            inline_registry.register(_InlineJsonTool())
            await inline_registry.execute(ToolCall(id="1", name="inline_json", arguments={"secret": "nope"}))

            runtime = _FakeRuntimeServices()
            durable_registry = ToolRegistry(runtime_services=runtime)  # type: ignore[arg-type]
            durable_registry.register(_DurableTool())
            await durable_registry.execute(ToolCall(id="1", name="durable", arguments={"secret": "nope"}))
        finally:
            reset(token)
            logger.remove(handler_id)

        joined = "\n".join(lines)
        self.assertIn("Agent同步调用工具inline_json完成", joined)
        self.assertIn("Agent调用工具durable已提交异步任务", joined)
        self.assertNotIn("secret", joined)
        self.assertNotIn("nope", joined)

    async def test_before_tool_gate_short_circuits_before_durable_submit(self) -> None:
        runtime = _FakeRuntimeServices()
        hook = _DenyHook()
        registry = ToolRegistry(
            runtime_services=runtime,  # type: ignore[arg-type]
            tool_lifecycle=ToolLifecycle(before_tool_hooks=[hook]),
        )
        tool = _DurableTool()
        tool._tenant_key = "tenant-1"  # type: ignore[attr-defined]
        registry.register(tool)

        result = await registry.execute(ToolCall(id="1", name="durable", arguments={}))

        self.assertTrue(result.ok)
        self.assertEqual(len(runtime.submitted), 0)
        self.assertEqual(hook.seen[0].tenant_key, "tenant-1")
        payload = json.loads(result.content)
        self.assertEqual(payload["action"], "deferred")
        self.assertEqual(payload["reason"], "need_context")
        self.assertEqual(payload["message_focus"], "ask for context first")

    async def test_unknown_tool_is_failure(self) -> None:
        result = await ToolRegistry().execute(ToolCall(id="1", name="missing", arguments={}))

        self.assertFalse(result.ok)
        self.assertIn("Unknown tool", result.content)


if __name__ == "__main__":
    unittest.main()
