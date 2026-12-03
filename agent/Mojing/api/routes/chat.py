"""Chat 路由：/agent/ingress"""
from __future__ import annotations

from fastapi import APIRouter, Request
from fastapi.responses import JSONResponse, StreamingResponse
from loguru import logger

from Mojing.api.ingress_delivery import (
    submit_mojing_user_ingress,
    submit_openai_compatible_user_ingress,
)
from Mojing.api.request_link import attach_http_request_link
from Mojing.api.session_ingress import MainSessionIngressCoordinator
from Mojing.api.request_utils import resolve_agent_ingress_context

router = APIRouter()

_SSE_HEADERS = {
    "Cache-Control": "no-cache",
    "X-Accel-Buffering": "no",
    "Connection": "keep-alive",
}


def _get_container(request: Request):
    return request.app.state.container


def _get_main_session_ingress(c) -> MainSessionIngressCoordinator:
    coordinator = getattr(c, "main_session_ingress", None)
    if coordinator is None:
        raise RuntimeError("main_session_ingress is not initialized")
    return coordinator


# ---------------------------------------------------------------------------
# 副作用：用户上传图片时只记录资产，不自动派发分析任务
# ---------------------------------------------------------------------------

async def _record_uploaded_images(
    c,
    *,
    tenant_key: str,
    session_key: str,
    origin_session_key: str | None = None,
    media: list[str],
    message_id: str | None,
    query: str,
    owner_user_id: str | None = None,
    binding_id: str | None = None,
) -> None:
    del origin_session_key, query
    if not media or c.image_repo is None:
        return
    for image_ref in media:
        if not isinstance(image_ref, str) or not image_ref.strip():
            continue
        try:
            await c.image_repo.create_job(
                tenant_key=tenant_key,
                session_key=session_key,
                image_ref=image_ref,
                message_id=message_id,
                status="uploaded",
                owner_user_id=owner_user_id,
                binding_id=binding_id,
            )
        except Exception as exc:
            logger.warning("image_repo.create_job 失败：{}", exc)
            continue


async def _register_hotgo_delivery_route(c, ctx: dict) -> None:
    if not str(ctx.get("session_key") or "").startswith("main:"):
        return
    external_user_id = str(ctx.get("external_user_id") or "").strip()
    external_session_id = str(ctx.get("external_session_id") or "").strip()
    if not external_user_id or not external_session_id:
        return
    delivery = getattr(c, "delivery", None)
    if delivery is None:
        return
    try:
        await delivery.activation_service.register_hotgo_route(
            tenant_key=ctx["tenant_key"],
            internal_session_key=ctx["session_key"],
            external_user_id=external_user_id,
            external_session_id=external_session_id,
        )
    except Exception as exc:
        # Route refresh must not block the user's normal SSE request.
        logger.warning(
            "HotGo delivery route registration failed: tenant={} session={} err={}",
            ctx.get("tenant_key"),
            ctx.get("session_key"),
            exc,
        )


# ---------------------------------------------------------------------------
# Routes
# ---------------------------------------------------------------------------

@router.post("/agent/ingress", response_model=None)
async def agent_ingress(request: Request) -> StreamingResponse | JSONResponse:
    """Unified Mojing agent ingress endpoint.

    V0.1 supports:
      - user_message: app/device input, returned over SSE
      - system_activation: background activation, returned as a queued receipt
    """
    c = _get_container(request)
    try:
        payload = await request.json()
    except Exception:
        return JSONResponse({"ok": False, "error": "Request body must be valid JSON"}, status_code=400)

    try:
        ctx = resolve_agent_ingress_context(payload)
    except ValueError as exc:
        return JSONResponse({"ok": False, "error": str(exc)}, status_code=400)

    ingress = _get_main_session_ingress(c)
    if ctx["message_type"] == "system_activation":
        reminder_text = str(ctx.get("reminder_text") or "").strip()
        if not reminder_text:
            return JSONResponse(
                {"ok": False, "error": "Missing required field: reminder_text"},
                status_code=400,
            )
        ingress_id = await ingress.submit_system_activation(
            session_key=ctx["session_key"],
            tenant_key=ctx["tenant_key"],
            activation_kind=ctx["activation_kind"],
            task_id=ctx["task_id"],
            summary=ctx["summary"],
            reminder_text=reminder_text,
            source_type=ctx["source_type"],
            source_id=ctx.get("source_id"),
            source_session_key=ctx.get("source_session_key"),
            business_ref_type=ctx.get("business_ref_type"),
            business_ref_id=ctx.get("business_ref_id"),
            priority=ctx.get("priority", "low"),
            delivery_policy=ctx.get("delivery_policy", "best_effort"),
            preempt_policy=ctx.get("preempt_policy", "drop_if_session_busy_or_user_arrives"),
            dedupe_key=ctx.get("dedupe_key"),
            payload_json=ctx.get("payload_json") or {},
        )
        return JSONResponse({
            "ok": True,
            "message_type": "system_activation",
            "status": "queued",
            "ingress_id": ingress_id,
            "tenant_key": ctx["tenant_key"],
            "session_key": ctx["session_key"],
        })

    if ctx.get("prompt_surface") == "device":
        device_id = str(ctx.get("device_id") or "").strip()
        expected_session = f"main:{device_id}" if device_id else ""
        if not device_id or ctx.get("session_key") != expected_session:
            return JSONResponse(
                {"ok": False, "error": "Invalid hardware device/session context"},
                status_code=400,
            )
        ownership = await c.hardware_ownership_repo.resolve_active(device_id)
        if ownership is None:
            return JSONResponse(
                {"ok": False, "error": "No active user binding for hardware device"},
                status_code=409,
            )
        # Server-side binding is authoritative.  Caller-provided user fields
        # must never decide who owns hardware history.
        ctx["tenant_key"] = ownership.owner_user_id
        ctx["owner_user_id"] = ownership.owner_user_id
        ctx["binding_id"] = ownership.binding_id

    message = ctx["message"]
    if not message and not ctx["media"]:
        return JSONResponse({"ok": False, "error": "Missing required field: message"}, status_code=400)
    if ctx.get("delivery_mode") != "sse":
        return JSONResponse(
            {"ok": False, "error": "Only delivery.mode=sse is supported for user_message in V0.1"},
            status_code=400,
        )

    attach_http_request_link(ctx, request)

    await _register_hotgo_delivery_route(c, ctx)

    await _record_uploaded_images(
        c,
        tenant_key=ctx["tenant_key"],
        session_key=ctx["session_key"],
        origin_session_key=ctx.get("origin_session_key"),
        media=ctx["media"],
        message_id=ctx.get("message_id"),
        query=message,
        owner_user_id=ctx.get("owner_user_id"),
        binding_id=ctx.get("binding_id"),
    )

    delivery_format = str(ctx.get("delivery_format") or "mojing")
    if delivery_format == "openai_compatible":
        return await submit_openai_compatible_user_ingress(
            ingress,
            ctx,
            sse_headers=_SSE_HEADERS,
        )
    if delivery_format not in {"mojing", "mojing_sse"}:
        return JSONResponse(
            {"ok": False, "error": f"Unsupported delivery.format: {delivery_format}"},
            status_code=400,
        )
    return await submit_mojing_user_ingress(
        ingress,
        ctx,
        sse_headers=_SSE_HEADERS,
    )
