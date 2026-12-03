"""SSE delivery adapters for accepted Mojing ingress requests."""

from __future__ import annotations

import asyncio
import json
import time
import uuid

from fastapi.responses import StreamingResponse

from Mojing.api.session_ingress import MainSessionIngressCoordinator
from Mojing.api.request_link import link_from_ctx
from Mojing.delivery.business_events import business_event


async def submit_mojing_user_ingress(
    ingress: MainSessionIngressCoordinator,
    ctx: dict,
    *,
    sse_headers: dict[str, str],
) -> StreamingResponse:
    def on_text(token: str) -> str:
        data = json.dumps({"type": "chunk", "node": "expert", "data": {"text": token, "source": "main_agent"}}, ensure_ascii=False)
        return f"data: {data}\n\n"

    def on_first_token_text(token: str) -> str:
        data = json.dumps({
            "type": "chunk",
            "node": "first_token_llm",
            "data": {"text": token, "source": "first_token_llm"},
        }, ensure_ascii=False)
        return f"data: {data}\n\n"

    def on_first_token_status(status: str, **extra) -> str:
        data = json.dumps({
            "type": "first_token_status",
            "node": "first_token_llm",
            "data": {"status": status, **extra},
        }, ensure_ascii=False)
        return f"data: {data}\n\n"

    def on_card(card: dict) -> str:
        data = json.dumps({
            "type": "business_event",
            "node": "expert",
            "data": {"event": business_event(card)},
        }, ensure_ascii=False)
        return f"data: {data}\n\n"

    def on_done() -> str:
        data = json.dumps({"type": "done", "node": None, "data": {"current_state": "expert"}}, ensure_ascii=False)
        return f"data: {data}\n\n"

    def on_error(msg: str) -> str:
        data = json.dumps({"type": "error", "node": None, "data": {"error": msg}}, ensure_ascii=False)
        return f"data: {data}\n\n"

    queue: asyncio.Queue[str | None] = asyncio.Queue(maxsize=128)
    ingress_id = await ingress.submit_user_message(
        session_key=ctx["session_key"],
        tenant_key=ctx["tenant_key"],
        message=ctx["message"],
        queue=queue,
        on_text=on_text,
        on_done=on_done,
        on_error=on_error,
        on_first_token_text=on_first_token_text,
        on_first_token_status=on_first_token_status,
        on_card=on_card,
        media=ctx["media"],
        message_id=ctx.get("message_id"),
        device_id=ctx.get("device_id"),
        device_code=ctx.get("device_code"),
        prompt_surface=ctx.get("prompt_surface", "app"),
        capture_photo_enabled=ctx.get("capture_photo_enabled", True),
        report_id=ctx.get("report_id"),
        origin_session_key=ctx.get("origin_session_key"),
        owner_user_id=ctx.get("owner_user_id"),
        binding_id=ctx.get("binding_id"),
        request_link=link_from_ctx(ctx),
        authorized_location=ctx.get("authorized_location"),
        card_id=(ctx.get("decision") or {}).get("card_id") if isinstance(ctx.get("decision"), dict) else None,
        option_id=(ctx.get("decision") or {}).get("option_id") if isinstance(ctx.get("decision"), dict) else None,
    )

    async def _event_stream():
        try:
            while True:
                item = await queue.get()
                if item is None:
                    break
                yield item.encode()
        finally:
            await ingress.cancel(ingress_id)

    return StreamingResponse(_event_stream(), media_type="text/event-stream", headers=sse_headers)


async def submit_openai_compatible_user_ingress(
    ingress: MainSessionIngressCoordinator,
    ctx: dict,
    *,
    sse_headers: dict[str, str],
) -> StreamingResponse:
    chat_id = f"chatcmpl-{uuid.uuid4().hex[:16]}"
    created_ts = int(time.time())
    model_name = ctx.get("model") or "doubao-seed-2-0-pro-260215"

    def _chunk(delta: dict, finish_reason=None) -> str:
        obj = {
            "id": chat_id,
            "object": "chat.completion.chunk",
            "created": created_ts,
            "model": model_name,
            "choices": [{"index": 0, "delta": delta, "finish_reason": finish_reason}],
        }
        return f"data: {json.dumps(obj, ensure_ascii=False)}\n\n"

    def on_text(token: str) -> str:
        return _chunk({"content": token})

    def on_done() -> str:
        return _chunk({}, finish_reason="stop") + "data: [DONE]\n\n"

    def on_error(msg: str) -> str:
        return _chunk({"content": f"[Error: {msg}]"}, finish_reason="stop") + "data: [DONE]\n\n"

    queue: asyncio.Queue[str | None] = asyncio.Queue(maxsize=128)
    ingress_id = await ingress.submit_user_message(
        session_key=ctx["session_key"],
        tenant_key=ctx["tenant_key"],
        message=ctx["message"],
        queue=queue,
        on_text=on_text,
        on_done=on_done,
        on_error=on_error,
        media=ctx["media"],
        message_id=ctx.get("message_id"),
        device_id=ctx.get("device_id"),
        device_code=ctx.get("device_code"),
        prompt_surface=ctx.get("prompt_surface", "device"),
        capture_photo_enabled=ctx.get("capture_photo_enabled", True),
        report_id=ctx.get("report_id"),
        origin_session_key=ctx.get("origin_session_key"),
        owner_user_id=ctx.get("owner_user_id"),
        binding_id=ctx.get("binding_id"),
        request_link=link_from_ctx(ctx),
        authorized_location=ctx.get("authorized_location"),
        card_id=(ctx.get("decision") or {}).get("card_id") if isinstance(ctx.get("decision"), dict) else None,
        option_id=(ctx.get("decision") or {}).get("option_id") if isinstance(ctx.get("decision"), dict) else None,
    )

    async def _event_stream():
        yield _chunk({"role": "assistant"}).encode()
        try:
            while True:
                item = await queue.get()
                if item is None:
                    break
                yield item.encode()
        finally:
            await ingress.cancel(ingress_id)

    return StreamingResponse(_event_stream(), media_type="text/event-stream", headers=sse_headers)
