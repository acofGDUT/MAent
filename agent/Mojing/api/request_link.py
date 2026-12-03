"""Access-log identity for one Agent user turn: TraceId + UserId."""

from __future__ import annotations

import logging
from contextvars import ContextVar, Token
from dataclasses import dataclass, field

from loguru import logger

from simpleclaw.core.timing import elapsed_ms as turn_elapsed_ms

_MISSING = "-"
_DEFAULT_TENANT = "__default__"
_CLIP_CHARS = 80
_BUTTON_PHOTO_MESSAGE = "用户按了拍照键，照片已拍好，请基于这张图分析。"


@dataclass(slots=True)
class RequestLink:
    trace_id: str = ""
    user_id: str = ""
    ip: str = ""
    method: str = ""
    path: str = ""
    started_note: str = ""
    terminal_logged: bool = field(default=False, compare=False)

    def line(self, elapsed_ms: int, message: str) -> str:
        return (
            f"[TraceId:{_dash(self.trace_id)}] [UserId:{_dash(self.user_id)}] "
            f"{_dash(self.ip)} {_dash(self.method)} {_dash(self.path)} "
            f"耗时{max(int(elapsed_ms), 0)}ms - {message}"
        )


_current: ContextVar[RequestLink | None] = ContextVar("mojing_request_link", default=None)


def _dash(value: str | None) -> str:
    text = str(value or "").strip()
    return text if text else _MISSING


def fold_text(value: str | None) -> str:
    return " ".join(str(value or "").split())


def clip_text(value: str | None, *, limit: int = _CLIP_CHARS) -> str:
    text = fold_text(value)
    if len(text) <= limit:
        return text
    return f"{text[:limit]}…"


def quoted_preview(value: str | None) -> str:
    text = clip_text(value)
    return f"「{text}」" if text else ""


def resolve_started_channel(ctx: dict) -> str:
    meta = ctx.get("metadata") if isinstance(ctx.get("metadata"), dict) else {}
    trigger = str(meta.get("trigger") or "").strip()
    meta_source = str(meta.get("source") or "").strip()
    delivery = str(ctx.get("delivery_format") or "").strip()
    surface = str(ctx.get("prompt_surface") or "").strip()
    source = str(ctx.get("source") or "").strip()
    if trigger == "hardware_button_photo":
        return "按键拍照"
    if delivery == "openai_compatible" or meta_source == "volc_rtc_agent_forward":
        return "RTC"
    if surface == "device" or source == "device":
        return "硬件"
    return "小程序"


def format_started_note(ctx: dict) -> str:
    channel = resolve_started_channel(ctx)
    media = ctx.get("media") if isinstance(ctx.get("media"), list) else []
    has_media = any(str(item or "").strip() for item in media)
    note = channel + ("带图" if has_media else "")
    if channel != "按键拍照":
        message = fold_text(ctx.get("message"))
        if message != _BUTTON_PHOTO_MESSAGE:
            note += quoted_preview(message)
    return note


def format_started_message(note: str | None = None) -> str:
    text = str(note or "").strip()
    return f"Agent开始处理 {text}" if text else "Agent开始处理"


def format_turn_done_message(reply: str | None = None) -> str:
    folded = fold_text(reply)
    preview = quoted_preview(folded)
    if preview:
        return f"Agent本轮结束{preview}共{len(folded)}字"
    return f"Agent本轮结束 共{len(folded)}字"


def format_turn_interrupted_message(reply: str | None = None) -> str:
    preview = quoted_preview(reply)
    return f"Agent本轮被打断{preview}" if preview else "Agent本轮被打断"


def resolve_trace_id(*, header: str | None = None, body: str | None = None) -> str:
    for value in (header, body):
        text = str(value or "").strip()
        if text:
            return text
    return ""


def resolve_user_id(ctx: dict) -> str:
    for key in ("owner_user_id", "external_user_id", "tenant_key"):
        text = str(ctx.get(key) or "").strip()
        if text and text != _DEFAULT_TENANT:
            return text
    return ""


def attach_http_request_link(ctx: dict, request) -> None:
    """Copy TraceId, UserId, method, and path from this HTTP request.

    Method and path are whatever arrived on ``request``. They are never
    filled in as POST /agent/ingress. Empty values render as ``-``.
    Agent has no client IP here, so IP stays empty and also renders as ``-``.
    """
    ctx["request_trace_id"] = resolve_trace_id(
        header=_header(request, "X-Trace-Id"),
        body=ctx.get("upstream_trace_id"),
    )
    ctx["request_user_id"] = resolve_user_id(ctx)
    ctx["request_method"] = str(getattr(request, "method", "") or "").strip()
    url = getattr(request, "url", None)
    ctx["request_path"] = str(getattr(url, "path", "") or "").strip() if url is not None else ""


def link_from_ctx(ctx: dict) -> RequestLink | None:
    trace_id = str(ctx.get("request_trace_id") or "").strip()
    user_id = str(ctx.get("request_user_id") or "").strip()
    if not trace_id and not user_id:
        return None
    return RequestLink(
        trace_id=trace_id,
        user_id=user_id,
        method=str(ctx.get("request_method") or "").strip(),
        path=str(ctx.get("request_path") or "").strip(),
        started_note=format_started_note(ctx),
    )


def _header(request, name: str) -> str:
    headers = getattr(request, "headers", None)
    if headers is None:
        return ""
    getter = getattr(headers, "get", None)
    if not callable(getter):
        return ""
    for key in (name, name.lower(), name.upper()):
        value = getter(key)
        if value:
            return str(value).strip()
    return ""


def bind(link: RequestLink) -> Token[RequestLink | None]:
    link.terminal_logged = False
    return _current.set(link)


def reset(token: Token[RequestLink | None]) -> None:
    _current.reset(token)


def current() -> RequestLink | None:
    return _current.get()


def log(message: str, *, elapsed_ms: int | None = None) -> None:
    link = _current.get()
    if link is None:
        return
    if elapsed_ms is None:
        ms = turn_elapsed_ms()
        if ms < 0:
            ms = 0
    else:
        ms = max(int(elapsed_ms), 0)
    logger.info(link.line(ms, message))


def log_started() -> None:
    link = _current.get()
    note = link.started_note if link is not None else ""
    log(format_started_message(note), elapsed_ms=0)


def log_opener_first_token() -> None:
    log("Agent小模型打出第一个字")


def log_main_first_token() -> None:
    log("Agent主模型打出第一个字")


def log_inline_tool(name: str, elapsed_ms: int) -> None:
    text = str(name or "").strip() or "unknown"
    log(f"Agent同步调用工具{text}完成", elapsed_ms=elapsed_ms)


def log_durable_tool(name: str, elapsed_ms: int) -> None:
    text = str(name or "").strip() or "unknown"
    log(f"Agent调用工具{text}已提交异步任务", elapsed_ms=elapsed_ms)


def _log_terminal(message: str) -> None:
    link = _current.get()
    if link is None or link.terminal_logged:
        return
    link.terminal_logged = True
    log(message)


def log_turn_done(reply: str | None = None) -> None:
    _log_terminal(format_turn_done_message(reply))


def log_turn_interrupted(reply: str | None = None) -> None:
    _log_terminal(format_turn_interrupted_message(reply))


def log_turn_failed(code: str = "TURN_ERROR") -> None:
    text = str(code or "").strip() or "TURN_ERROR"
    _log_terminal(f"Agent本轮失败({text})")


class SkipHealthAccessFilter(logging.Filter):
    def filter(self, record: logging.LogRecord) -> bool:
        try:
            message = record.getMessage()
        except Exception:
            message = str(getattr(record, "msg", "") or "")
        return "/health" not in message


def install_health_access_filter() -> None:
    access = logging.getLogger("uvicorn.access")
    if any(isinstance(item, SkipHealthAccessFilter) for item in access.filters):
        return
    access.addFilter(SkipHealthAccessFilter())
