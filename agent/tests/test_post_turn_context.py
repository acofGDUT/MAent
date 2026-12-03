"""Regression tests for bounded post-turn context payloads."""

from __future__ import annotations

import unittest

from Mojing.runtime.post_turn import build_recent_qa_context, enqueue_post_turn_tasks
from simpleclaw.core.messages import AssistantMessage, ToolResultMessage, UserMessage


class _Runtime:
    def __init__(self) -> None:
        self.tasks = []

    async def submit_task(self, task):
        self.tasks.append(task)
        return f"queue:{task.task_type}"


class _Container:
    def __init__(self) -> None:
        self.runtime = _Runtime()


class PostTurnContextTest(unittest.IsolatedAsyncioTestCase):
    def test_recent_qa_context_keeps_only_latest_three_completed_pairs(self) -> None:
        messages = [
            UserMessage("第一轮"),
            AssistantMessage("第一答"),
            UserMessage("第二轮"),
            AssistantMessage("第二答"),
            UserMessage("第三轮"),
            AssistantMessage("", tool_calls=[]),
            ToolResultMessage(call_id="call-1", content="工具结果不应进入上下文"),
            AssistantMessage("第三答"),
            UserMessage([
                {"type": "text", "text": "第四轮"},
                {"type": "image_url", "image_url": {"url": "https://example.com/a.png"}},
            ]),
            AssistantMessage(
                "【已发送给用户的第一气泡，可以延续这条消息继续输出】\n收到图片了。"
            ),
            AssistantMessage("第四答"),
        ]

        recent = build_recent_qa_context(messages)

        self.assertEqual([item["user"].splitlines()[0] for item in recent], [
            "第二轮",
            "第三轮",
            "第四轮",
        ])
        self.assertEqual(recent[1]["assistant"], "第三答")
        self.assertIn("[用户上传了图片]", recent[2]["user"])
        self.assertEqual(recent[2]["assistant"], "收到图片了。\n第四答")
        self.assertNotIn("工具结果", str(recent))

    async def test_postprocess_payload_excludes_runtime_task_and_tool_payloads(self) -> None:
        container = _Container()
        recursive_task = {
            "task_type": "postprocess",
            "input_json": {
                "runtime_tasks": [
                    {"task_type": "postprocess", "input_json": {"runtime_tasks": []}},
                ],
            },
        }

        await enqueue_post_turn_tasks(
            container,
            tenant_key="tenant-1",
            session_key="main:tenant-1",
            user_message="当前问题",
            assistant_reply="当前回答",
            recent_qa=[{"user": "上一问", "assistant": "上一答"}],
            tool_calls=[{"tool_name": "analyze_image"}],
            tool_results=[{"result": "ok"}],
            tool_invocations=[{"status": "succeeded"}],
            runtime_tasks=[recursive_task],
        )

        tasks = {task.task_type: task for task in container.runtime.tasks}
        postprocess_payload = tasks["postprocess"].payload
        obligation_payload = tasks["obligation_extract"].payload

        self.assertEqual(
            postprocess_payload["recent_qa"],
            [{"user": "上一问", "assistant": "上一答"}],
        )
        self.assertNotIn("runtime_tasks", postprocess_payload)
        self.assertNotIn("tool_calls", postprocess_payload)
        self.assertNotIn("tool_results", postprocess_payload)
        self.assertNotIn("tool_invocations", postprocess_payload)

        self.assertNotIn("runtime_tasks", obligation_payload)
        self.assertNotIn("tool_calls", obligation_payload)
        execution_facts = obligation_payload["execution_facts"]
        self.assertNotIn("input_json", execution_facts["runtime_tasks"][0])
        self.assertNotIn("output_json", execution_facts["runtime_tasks"][0])
        self.assertNotIn("runtime_tasks", str(execution_facts["runtime_tasks"][0]))

    async def test_obligation_execution_facts_keep_only_dependency_whitelist(self) -> None:
        container = _Container()
        await enqueue_post_turn_tasks(
            container,
            tenant_key="tenant-1",
            session_key="main:tenant-1",
            user_message="分析完帮我生成深度报告",
            assistant_reply="已经提交分析，完成后会生成深度报告。",
            tool_results=[{
                "tool_name": "analyze_image",
                "result": (
                    '{"task_id":"image-task-1","job_id":"job-1",'
                    '"large_result":{"raw":"must-not-survive"}}'
                ),
            }],
            tool_invocations=[{
                "tool_name": "analyze_image",
                "status": "submitted",
                "runtime_task_id": "image-task-1",
                "input_json": {"must_not_survive": True},
            }],
            runtime_tasks=[{
                "task_id": "dispatch-1",
                "task_type": "subagent_dispatch",
                "status": "running",
                "input_json": {
                    "action_key": "deep_report.handoff",
                    "session_key": "deep_report:tenant-1",
                    "nested_payload": {"must_not_survive": True},
                },
                "output_json": {"must_not_survive": True},
            }],
        )

        obligation = next(
            task for task in container.runtime.tasks
            if task.task_type == "obligation_extract"
        )
        facts = obligation.payload["execution_facts"]

        self.assertEqual(facts["tool_results"][0]["task_id"], "image-task-1")
        self.assertEqual(facts["tool_results"][0]["job_id"], "job-1")
        self.assertNotIn("large_result", str(facts))
        self.assertNotIn("input_json", str(facts))
        self.assertNotIn("output_json", str(facts))
        self.assertEqual(
            facts["runtime_tasks"][0]["target_session_key"],
            "deep_report:tenant-1",
        )


if __name__ == "__main__":
    unittest.main()
