"""Coordinate skincare_cabinet lifecycle events with Mojing runtime tasks."""

from __future__ import annotations

from typing import Any

from loguru import logger

from Mojing.runtime.obligations import (
    DEPENDENCY_CABINET_PRODUCT_RESEARCH_SUCCEEDED,
    dispatch_obligations_for_dependency,
)
from Mojing.services.skincare_cabinet import SkincareCabinetServiceClient


class SkincareCabinetCompletionCoordinator:
    """Turn SkinVault lifecycle events into RuntimeTask outcomes."""

    def __init__(
        self,
        *,
        runtime_task_repo: Any,
        skincare_cabinet_service: SkincareCabinetServiceClient | None = None,
        runtime: Any | None = None,
        obligation_repo: Any | None = None,
        document_repo: Any | None = None,
    ) -> None:
        self.runtime_task_repo = runtime_task_repo
        self.skincare_cabinet_service = skincare_cabinet_service
        self.runtime = runtime
        self.obligation_repo = obligation_repo
        self.document_repo = document_repo

    async def handle_completed(
        self,
        *,
        envelope: dict[str, Any],
        payload: dict[str, Any],
        output_patch: dict[str, Any],
    ) -> Any:
        task_id = _text(payload.get("task_id") or envelope.get("task_id"))
        task = await self._get_task(task_id)
        product = await self._find_product(envelope=envelope, payload=payload, task=task)
        product_id = int(product.get("id") or 0) if product else 0
        result_summary = _text(payload.get("result_summary") or payload.get("message")) or "skincare cabinet completed"
        if product:
            output_patch = dict(output_patch)
            cabinet_output = dict(output_patch.get("skincareCabinet") or {})
            cabinet_output["product"] = _compact_product(product)
            output_patch["skincareCabinet"] = cabinet_output
            brand = _text(product.get("brand"))
            product_name = _text(product.get("product_name"))
            if brand or product_name:
                result_summary = (
                    f"{brand} {product_name} 的资料已整理完成，已加入护肤柜。"
                    if int(product.get("in_cabinet") or 0) == 1
                    else f"skincare cabinet product available: {brand} {product_name}"
                ).strip()

        updated = await self.runtime_task_repo.mark_succeeded(
            task_id,
            summary=result_summary,
            business_ref_type="skincare_cabinet_product" if product_id else (_text(payload.get("business_ref_type")) or "service_content"),
            business_ref_id=str(product_id) if product_id else (_text(payload.get("business_ref_id") or payload.get("content_id")) or None),
            output_json=output_patch,
        )
        if product_id:
            await self._dispatch_obligations(task=updated, envelope=envelope, payload=payload, product_id=product_id)
        return updated

    async def handle_failed(
        self,
        *,
        envelope: dict[str, Any],
        payload: dict[str, Any],
        error: str,
        output_patch: dict[str, Any],
    ) -> Any:
        del envelope
        task_id = _text(payload.get("task_id")) or _text(payload.get("external_task_id"))
        return await self.runtime_task_repo.mark_failed(
            task_id,
            error,
            summary=_text(payload.get("message")) or "skincare cabinet failed",
            output_patch=output_patch,
        )

    async def handle_cancelled(
        self,
        *,
        envelope: dict[str, Any],
        payload: dict[str, Any],
        output_patch: dict[str, Any],
    ) -> Any:
        del envelope
        task_id = _text(payload.get("task_id")) or _text(payload.get("external_task_id"))
        return await self.runtime_task_repo.mark_cancelled(
            task_id,
            summary=_text(payload.get("cancel_reason")) or "skincare cabinet cancelled",
            output_patch=output_patch,
        )

    async def _get_task(self, task_id: str) -> Any:
        getter = getattr(self.runtime_task_repo, "get", None)
        if callable(getter):
            try:
                return await getter(task_id)
            except Exception:
                return None
        return None

    async def _find_product(
        self,
        *,
        envelope: dict[str, Any],
        payload: dict[str, Any],
        task: Any,
    ) -> dict[str, Any] | None:
        if self.skincare_cabinet_service is None or not self.skincare_cabinet_service.enabled:
            return None
        task_payload = _dict(_field(task, "payload"))
        user_id = _text(
            payload.get("user_id")
            or envelope.get("user_id")
            or task_payload.get("userId")
            or task_payload.get("user_id")
            or _field(task, "tenant_key")
        )
        brand = _text(payload.get("brand") or task_payload.get("brand"))
        product_name = _text(payload.get("productName") or payload.get("product_name") or task_payload.get("productName") or task_payload.get("product_name"))
        if not user_id or not brand or not product_name:
            return None
        try:
            return await self.skincare_cabinet_service.find_latest_by_name(
                user_id=user_id,
                brand=brand,
                product_name=product_name,
            )
        except Exception as exc:
            logger.warning("skincare cabinet product lookup failed: task_id={} err={}", _text(payload.get("task_id") or envelope.get("task_id")), exc)
            return None

    async def _dispatch_obligations(
        self,
        *,
        task: Any,
        envelope: dict[str, Any],
        payload: dict[str, Any],
        product_id: int,
    ) -> None:
        if self.obligation_repo is None or self.runtime is None:
            return
        tenant_key = _text(payload.get("user_id") or envelope.get("user_id") or _field(task, "tenant_key"))
        if not tenant_key:
            return
        await dispatch_obligations_for_dependency(
            obligation_repo=self.obligation_repo,
            runtime=self.runtime,
            tenant_key=tenant_key,
            dependency_type=DEPENDENCY_CABINET_PRODUCT_RESEARCH_SUCCEEDED,
            source_session_key=_text(_field(task, "session_key") or payload.get("session_id") or envelope.get("session_id")),
            source_task_id=_text(payload.get("task_id") or envelope.get("task_id") or _field(task, "task_id")),
            dependency_business_ref_type="skincare_cabinet_product",
            dependency_business_ref_id=str(product_id),
            document_repo=self.document_repo,
        )


def _compact_product(product: dict[str, Any]) -> dict[str, Any]:
    return {
        key: product.get(key)
        for key in (
            "id",
            "brand",
            "product_name",
            "category",
            "core_efficacy",
            "core_ingredients",
            "risk_ingredients",
            "in_cabinet",
            "usage_status",
            "updated_at",
            "update_time",
        )
        if product.get(key) not in (None, "")
    }


def _field(row: Any, key: str) -> Any:
    if isinstance(row, dict):
        return row.get(key)
    return getattr(row, key, None)


def _dict(value: Any) -> dict[str, Any]:
    return value if isinstance(value, dict) else {}


def _text(value: Any) -> str:
    return str(value or "").strip()
