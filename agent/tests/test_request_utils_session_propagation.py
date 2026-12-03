"""Focused tests for backend session propagation into Agent session keys."""

from __future__ import annotations

import unittest

from Mojing.api.request_utils import resolve_agent_ingress_context


class BackendSessionPropagationTest(unittest.TestCase):
    def test_agent_ingress_user_message_defaults_to_app_delivery(self) -> None:
        ctx = resolve_agent_ingress_context({
            "message_type": "user_message",
            "tenant_key": "290",
            "session_key": "session_290_abc",
            "message": "继续上一轮",
        })

        self.assertEqual(ctx["message_type"], "user_message")
        self.assertEqual(ctx["source"], "app")
        self.assertEqual(ctx["session_key"], "main:session_290_abc")
        self.assertEqual(ctx["prompt_surface"], "app")
        self.assertEqual(ctx["delivery_format"], "mojing")

    def test_agent_ingress_user_message_infers_device_context(self) -> None:
        ctx = resolve_agent_ingress_context({
            "message_type": "user_message",
            "tenant_key": "290",
            "message": "拍照分析一下",
            "deviceCode": "mirror-1",
            "delivery": {"mode": "sse", "format": "openai_compatible"},
        })

        self.assertEqual(ctx["source"], "device")
        self.assertEqual(ctx["device_code"], "mirror-1")
        self.assertEqual(ctx["prompt_surface"], "device")
        self.assertEqual(ctx["delivery_format"], "openai_compatible")

    def test_agent_ingress_keeps_explicit_hotgo_route_identifiers(self) -> None:
        ctx = resolve_agent_ingress_context({
            "message_type": "user_message",
            "user_id": "frontend-user",
            "session_id": "frontend-session",
            "message": "继续",
        })

        self.assertEqual(ctx["tenant_key"], "frontend-user")
        self.assertEqual(ctx["session_key"], "main:frontend-session")
        self.assertEqual(ctx["external_user_id"], "frontend-user")
        self.assertEqual(ctx["external_session_id"], "frontend-session")

    def test_internal_keys_are_not_guessed_as_hotgo_identifiers(self) -> None:
        ctx = resolve_agent_ingress_context({
            "message_type": "user_message",
            "tenant_key": "tenant-1",
            "session_key": "main:internal-session",
            "message": "继续",
        })

        self.assertIsNone(ctx["external_user_id"])
        self.assertIsNone(ctx["external_session_id"])

    def test_agent_ingress_user_message_accepts_explicit_origin_session(self) -> None:
        ctx = resolve_agent_ingress_context({
            "message_type": "user_message",
            "tenant_key": "290",
            "session_key": "skin_diary:290",
            "origin_session_key": "session_290_1770106399774_U992Dj",
            "message": "看看肌肤日记",
        })

        self.assertEqual(ctx["session_key"], "skin_diary:290")
        self.assertEqual(ctx["origin_session_key"], "main:session_290_1770106399774_U992Dj")

    def test_agent_ingress_system_activation_context(self) -> None:
        ctx = resolve_agent_ingress_context({
            "message_type": "system_activation",
            "source": "runtime_task",
            "tenant_key": "290",
            "session_key": "main:290",
            "activation_kind": "image_analysis_completed",
            "task_id": "task-1",
            "summary": "图片分析完成",
            "reminder_text": "提醒用户图片分析完成",
            "payload": {"job_id": "job-1"},
        })

        self.assertEqual(ctx["message_type"], "system_activation")
        self.assertEqual(ctx["source_type"], "runtime_task")
        self.assertEqual(ctx["activation_kind"], "image_analysis_completed")
        self.assertEqual(ctx["payload_json"]["job_id"], "job-1")

    def test_agent_ingress_rejects_tool_result_message_type(self) -> None:
        with self.assertRaises(ValueError):
            resolve_agent_ingress_context({"message_type": "tool_result"})


if __name__ == "__main__":
    unittest.main()
