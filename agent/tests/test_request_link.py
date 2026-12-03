"""Request-link access log helper for Mojing Agent."""

from __future__ import annotations

import logging
import unittest
from types import SimpleNamespace

from loguru import logger

from Mojing.api.request_link import (
    RequestLink,
    SkipHealthAccessFilter,
    attach_http_request_link,
    bind,
    clip_text,
    format_started_note,
    format_turn_done_message,
    format_turn_interrupted_message,
    link_from_ctx,
    log,
    log_durable_tool,
    log_inline_tool,
    log_main_first_token,
    log_opener_first_token,
    log_started,
    log_turn_done,
    log_turn_failed,
    log_turn_interrupted,
    reset,
    resolve_trace_id,
    resolve_user_id,
)
from Mojing.api.request_utils import resolve_agent_ingress_context
from simpleclaw.core.timing import mark_turn_start


class _Headers(dict):
    def get(self, key, default=None):
        lowered = str(key or "").lower()
        for name, value in self.items():
            if str(name).lower() == lowered:
                return value
        return default


class _Capture:
    def __init__(self) -> None:
        self.lines: list[str] = []
        self._handler_id = None

    def __enter__(self) -> list[str]:
        self._handler_id = logger.add(lambda message: self.lines.append(str(message).rstrip()), format="{message}")
        return self.lines

    def __exit__(self, exc_type, exc, tb) -> None:
        if self._handler_id is not None:
            logger.remove(self._handler_id)


class RequestLinkHelperTest(unittest.TestCase):
    def test_line_uses_dashes_for_missing_fields(self) -> None:
        line = RequestLink().line(0, "Agent开始处理")
        self.assertEqual(line, "[TraceId:-] [UserId:-] - - - 耗时0ms - Agent开始处理")
        self.assertNotIn("[SessionId:", line)
        self.assertNotIn("main:chat_session_", line)

    def test_line_echoes_provided_method_and_path(self) -> None:
        line = RequestLink(
            trace_id="a1b2c3",
            user_id="3f2a9c1e-user",
            method="PUT",
            path="/v1/chat/completions",
        ).line(180, "Agent小模型打出第一个字")
        self.assertEqual(
            line,
            "[TraceId:a1b2c3] [UserId:3f2a9c1e-user] - PUT /v1/chat/completions 耗时180ms - Agent小模型打出第一个字",
        )
        self.assertNotIn("/agent/ingress", line)

    def test_resolve_trace_id_prefers_header_then_body_and_does_not_generate(self) -> None:
        self.assertEqual(resolve_trace_id(header=" header-1 ", body="body-1"), "header-1")
        self.assertEqual(resolve_trace_id(header="", body=" body-1 "), "body-1")
        self.assertEqual(resolve_trace_id(header="", body=""), "")

    def test_resolve_user_id_prefers_owner_then_external_and_skips_default_tenant(self) -> None:
        self.assertEqual(
            resolve_user_id({
                "owner_user_id": "owner-1",
                "external_user_id": "frontend-user",
                "tenant_key": "frontend-user",
            }),
            "owner-1",
        )
        self.assertEqual(
            resolve_user_id({"external_user_id": "frontend-user", "tenant_key": "tenant-1"}),
            "frontend-user",
        )
        self.assertEqual(resolve_user_id({"tenant_key": "__default__"}), "")

    def test_attach_http_request_link_prefers_header_over_body(self) -> None:
        ctx = {"upstream_trace_id": "body-1", "tenant_key": "user-1"}
        request = SimpleNamespace(
            headers=_Headers({"X-Trace-Id": "header-1"}),
            method="POST",
            url=SimpleNamespace(path="/agent/ingress"),
        )
        attach_http_request_link(ctx, request)
        self.assertEqual(ctx["request_trace_id"], "header-1")
        self.assertEqual(ctx["request_user_id"], "user-1")
        self.assertEqual(ctx["request_method"], "POST")
        self.assertEqual(ctx["request_path"], request.url.path)

    def test_attach_http_request_link_keeps_request_path_and_does_not_invent_ingress(self) -> None:
        ctx = {"tenant_key": "user-1"}
        request = SimpleNamespace(
            headers=_Headers(),
            method="PUT",
            url=SimpleNamespace(path="/v1/chat/completions"),
        )
        attach_http_request_link(ctx, request)
        link = link_from_ctx(ctx)
        self.assertEqual(ctx["request_path"], "/v1/chat/completions")
        self.assertEqual(link.path, request.url.path)
        self.assertNotEqual(link.path, "/agent/ingress")

        empty = {"tenant_key": "user-1"}
        attach_http_request_link(empty, SimpleNamespace(headers=_Headers(), method="", url=None))
        self.assertEqual(empty["request_path"], "")
        line = link_from_ctx(empty).line(0, "Agent开始处理")
        self.assertEqual(line, "[TraceId:-] [UserId:user-1] - - - 耗时0ms - Agent开始处理")

    def test_unbound_log_is_silent(self) -> None:
        with _Capture() as lines:
            log_started()
            log("Agent开始处理")
        self.assertEqual(lines, [])

    def test_bound_turn_lines_and_terminal_once(self) -> None:
        link = RequestLink(trace_id="t1", user_id="u1")
        token = bind(link)
        mark_turn_start()
        try:
            with _Capture() as lines:
                log_started()
                log_opener_first_token()
                log_main_first_token()
                log_inline_tool("web_search", 45)
                log_durable_tool("generate_skin_diary", 12)
                log_turn_done()
                log_turn_interrupted()
                log_turn_failed("TURN_ERROR")
        finally:
            reset(token)

        joined = "\n".join(lines)
        self.assertIn("[TraceId:t1] [UserId:u1] - - - 耗时0ms - Agent开始处理", joined)
        self.assertNotIn("/agent/ingress", joined)
        self.assertIn("Agent小模型打出第一个字", joined)
        self.assertIn("Agent主模型打出第一个字", joined)
        self.assertIn("Agent同步调用工具web_search完成", joined)
        self.assertIn("Agent调用工具generate_skin_diary已提交异步任务", joined)
        self.assertIn("Agent本轮结束 共0字", joined)
        self.assertNotIn("Agent本轮被打断", joined)
        self.assertNotIn("Agent本轮失败", joined)
        self.assertNotIn("[SessionId:", joined)
        self.assertNotIn("main:chat_session_", joined)

    def test_health_access_filter_drops_probe_keeps_ingress(self) -> None:
        filt = SkipHealthAccessFilter()
        health = logging.LogRecord(
            name="uvicorn.access",
            level=logging.INFO,
            pathname="",
            lineno=1,
            msg='%s - "%s %s HTTP/1.1" %s',
            args=("127.0.0.1:1", "GET", "/health", 200),
            exc_info=None,
        )
        ingress = logging.LogRecord(
            name="uvicorn.access",
            level=logging.INFO,
            pathname="",
            lineno=1,
            msg='%s - "%s %s HTTP/1.1" %s',
            args=("10.0.0.1:2", "POST", "/agent/ingress", 200),
            exc_info=None,
        )
        self.assertFalse(filt.filter(health))
        self.assertTrue(filt.filter(ingress))


class RequestLinkPreviewTest(unittest.TestCase):
    def test_clip_folds_whitespace_and_truncates(self) -> None:
        self.assertEqual(clip_text("今\n天   好干"), "今 天 好干")
        self.assertEqual(clip_text("啊" * 80), "啊" * 80)
        self.assertEqual(clip_text("啊" * 81), ("啊" * 80) + "…")

    def test_started_note_app_text_image_and_empty(self) -> None:
        self.assertEqual(
            format_started_note({"message": "今天皮肤好干"}),
            "小程序「今天皮肤好干」",
        )
        self.assertEqual(
            format_started_note({
                "message": "帮我看看这张",
                "media": ["https://cdn.example/a.jpg"],
            }),
            "小程序带图「帮我看看这张」",
        )
        self.assertEqual(
            format_started_note({"message": "", "media": ["https://cdn.example/a.jpg"]}),
            "小程序带图",
        )

    def test_started_note_rtc_and_button_photo(self) -> None:
        self.assertEqual(
            format_started_note({
                "message": "今天好干吗",
                "delivery_format": "openai_compatible",
                "prompt_surface": "device",
                "source": "device",
                "metadata": {"source": "volc_rtc_agent_forward"},
            }),
            "RTC「今天好干吗」",
        )
        note = format_started_note({
            "message": "用户按了拍照键，照片已拍好，请基于这张图分析。",
            "media": ["https://cdn.example/secret.jpg"],
            "prompt_surface": "device",
            "source": "device",
            "metadata": {"trigger": "hardware_button_photo"},
        })
        self.assertEqual(note, "按键拍照带图")
        self.assertNotIn("secret.jpg", note)
        self.assertNotIn("用户按了拍照键", note)

    def test_turn_done_clips_and_counts_full_length(self) -> None:
        reply = "先补水，" + ("啊" * 80)
        line = format_turn_done_message(reply)
        self.assertTrue(line.startswith("Agent本轮结束「先补水，"))
        self.assertIn("…", line)
        self.assertTrue(line.endswith(f"共{len(reply)}字"))
        self.assertEqual(format_turn_done_message(""), "Agent本轮结束 共0字")
        self.assertEqual(format_turn_done_message("今\n天"), "Agent本轮结束「今 天」共3字")

    def test_turn_interrupted_has_preview_without_count(self) -> None:
        self.assertEqual(
            format_turn_interrupted_message("先补水"),
            "Agent本轮被打断「先补水」",
        )
        self.assertEqual(format_turn_interrupted_message(""), "Agent本轮被打断")
        self.assertNotIn("共", format_turn_interrupted_message("先补水"))

    def test_link_from_ctx_keeps_started_note_and_logs_turn_preview(self) -> None:
        ctx = {
            "upstream_trace_id": "a1b2c3",
            "tenant_key": "3f2a9c1e-user",
            "message": "今天皮肤好干",
            "prompt_surface": "app",
        }
        request = SimpleNamespace(
            headers=_Headers({"X-Trace-Id": "a1b2c3"}),
            method="POST",
            url=SimpleNamespace(path="/agent/ingress"),
        )
        attach_http_request_link(ctx, request)
        link = link_from_ctx(ctx)
        self.assertIsNotNone(link)
        self.assertEqual(link.path, request.url.path)
        self.assertEqual(link.method, request.method)
        self.assertEqual(link.started_note, "小程序「今天皮肤好干」")
        token = bind(link)
        mark_turn_start()
        try:
            with _Capture() as lines:
                log_started()
                log_opener_first_token()
                log_main_first_token()
                log_inline_tool("web_search", 45)
                log_turn_done("先补水，这阵子皮肤偏干。")
        finally:
            reset(token)
        joined = "\n".join(lines)
        self.assertIn(
            "[TraceId:a1b2c3] [UserId:3f2a9c1e-user] - POST /agent/ingress 耗时0ms - Agent开始处理 小程序「今天皮肤好干」",
            joined,
        )
        self.assertIn(format_turn_done_message("先补水，这阵子皮肤偏干。"), joined)
        first_token = [line for line in lines if "第一个字" in line or "调用工具" in line]
        self.assertTrue(first_token)
        for line in first_token:
            self.assertNotIn("今天皮肤好干", line)
            self.assertNotIn("先补水", line)
        self.assertNotIn("[SessionId:", joined)
        self.assertNotIn("main:chat_session_", joined)


class RequestUtilsTraceIdTest(unittest.TestCase):
    def test_user_message_reads_upstream_trace_id(self) -> None:
        ctx = resolve_agent_ingress_context({
            "message_type": "user_message",
            "user_id": "frontend-user",
            "session_id": "chat_session_abc",
            "message": "你好",
            "upstream_trace_id": "gw-trace-1",
        })
        self.assertEqual(ctx["upstream_trace_id"], "gw-trace-1")
        self.assertEqual(ctx["external_user_id"], "frontend-user")
        self.assertEqual(ctx["session_key"], "main:chat_session_abc")


if __name__ == "__main__":
    unittest.main()
