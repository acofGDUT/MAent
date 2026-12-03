"""HTTP client for the external SkinVault service."""

from __future__ import annotations

from typing import Any

from loguru import logger


class SkincareCabinetServiceClient:
    """Read and mutate SkinVault-owned cabinet products through public APIs."""

    def __init__(
        self,
        *,
        base_url: str,
        timeout_s: float = 5.0,
        transport: Any | None = None,
    ) -> None:
        self._base_url = str(base_url or "").strip().rstrip("/")
        self._timeout_s = max(1.0, float(timeout_s or 5.0))
        self._transport = transport

    @property
    def enabled(self) -> bool:
        return bool(self._base_url)

    async def find_pending_by_name(
        self,
        *,
        user_id: str,
        brand: str,
        product_name: str,
    ) -> dict[str, Any] | None:
        return await self.find_latest_by_name(
            user_id=user_id,
            brand=brand,
            product_name=product_name,
        )

    async def find_latest_by_name(
        self,
        *,
        user_id: str,
        brand: str,
        product_name: str,
    ) -> dict[str, Any] | None:
        payload = await self._request_json(
            "GET",
            "/api/cabinet/products/status",
            params={
                "user_id": _required_text(user_id, "user_id"),
                "brand": _required_text(brand, "brand"),
                "product_name": _required_text(product_name, "product_name"),
            },
        )
        if not payload or payload.get("status") == "not_found":
            return None
        return _normalize_product(payload.get("product"))

    async def save_researched_product(
        self,
        *,
        user_id: str,
        brand: str,
        product_name: str,
        usage_status: str | None = None,
        image_url: str = "",
        category: str = "",
        core_efficacy: Any = None,
        core_ingredients: Any = None,
        risk_ingredients: Any = None,
        commercial_image: str = "",
        expiration_date: str | None = None,
        storage_conditions: str = "",
        specifications: str = "",
        creator: str = "research_skincare_product",
    ) -> int:
        payload = await self._request_json(
            "POST",
            "/api/cabinet/products",
            json={
                "user_id": _required_text(user_id, "user_id"),
                "brand": _required_text(brand, "brand"),
                "product_name": _required_text(product_name, "product_name"),
                "usage_status": _normalize_usage_status(usage_status) or "using",
                "user_photo": image_url,
                "category": category,
                "core_efficacy": _list(core_efficacy),
                "core_ingredients": _list(core_ingredients),
                "risk_ingredients": risk_ingredients,
                "commercial_image": commercial_image,
                "expiration_date": expiration_date,
                "storage_conditions": storage_conditions,
                "specifications": specifications,
                "source_status": "imported",
                "actor": creator,
            },
        )
        product = _normalize_product(_dict(payload).get("product"))
        if not product:
            raise RuntimeError("SkinVault did not return a cabinet product")
        return int(product.get("id") or 0)

    async def mark_in_cabinet(
        self,
        *,
        product_id: int,
        user_id: str,
        usage_status: str | None = None,
        updater: str = "confirm_skincare_cabinet_record",
    ) -> dict[str, Any] | None:
        payload = await self._request_json(
            "POST",
            f"/api/cabinet/products/{int(product_id)}/confirm",
            json={
                "user_id": _required_text(user_id, "user_id"),
                "usage_status": _normalize_usage_status(usage_status) or "using",
                "actor": updater,
            },
        )
        return _normalize_product(_dict(payload).get("product"))

    async def get(self, *, product_id: int, user_id: str) -> dict[str, Any] | None:
        payload = await self._request_json(
            "GET",
            f"/api/cabinet/products/{int(product_id)}",
            params={"user_id": _required_text(user_id, "user_id")},
            allow_not_found=True,
        )
        if not payload:
            return None
        return _normalize_product(_dict(payload).get("product"))

    async def list_in_cabinet(
        self,
        *,
        user_id: str,
        limit: int = 5,
    ) -> list[dict[str, Any]]:
        return await self.list_by_cabinet_scope(user_id=user_id, scope="in_cabinet", limit=limit)

    async def list_by_cabinet_scope(
        self,
        *,
        user_id: str,
        scope: str = "in_cabinet",
        limit: int = 5,
    ) -> list[dict[str, Any]]:
        payload = await self._request_json(
            "GET",
            "/api/cabinet/products",
            params={
                "user_id": _required_text(user_id, "user_id"),
                "scope": _normalize_scope(scope),
                "limit": str(max(1, min(int(limit or 5), 100))),
            },
        )
        products = _dict(payload).get("products")
        if not isinstance(products, list):
            return []
        return [item for item in (_normalize_product(row) for row in products) if item]

    async def _request_json(
        self,
        method: str,
        path: str,
        *,
        params: dict[str, str] | None = None,
        json: dict[str, Any] | None = None,
        allow_not_found: bool = False,
    ) -> dict[str, Any] | None:
        if not self.enabled:
            return None
        try:
            import httpx
        except ImportError as exc:
            raise RuntimeError("httpx is required for SkinVault service access") from exc

        url = f"{self._base_url}{path}"
        try:
            client_kwargs: dict[str, Any] = {"timeout": self._timeout_s}
            if self._transport is not None:
                client_kwargs["transport"] = self._transport
            async with httpx.AsyncClient(**client_kwargs) as client:
                response = await client.request(method, url, params=params, json=json)
                if allow_not_found and response.status_code == 404:
                    return None
                response.raise_for_status()
                payload = response.json()
        except httpx.TimeoutException:
            logger.warning("SkinVault service timeout: method={} path={}", method, path)
            return None
        except httpx.HTTPStatusError as exc:
            logger.warning(
                "SkinVault service HTTP error: method={} path={} status={}",
                method,
                path,
                exc.response.status_code,
            )
            return None
        except httpx.RequestError as exc:
            logger.warning("SkinVault service request failed: method={} path={} err={}", method, path, exc)
            return None
        except ValueError:
            logger.warning("SkinVault service returned invalid JSON: method={} path={}", method, path)
            return None

        return payload if isinstance(payload, dict) else None


def _normalize_product(value: Any) -> dict[str, Any] | None:
    if not isinstance(value, dict):
        return None
    result = dict(value)
    result["in_cabinet"] = 1 if bool(result.get("in_cabinet")) else 0
    if "updated_at" in result and "update_time" not in result:
        result["update_time"] = result.get("updated_at")
    return result


def _normalize_usage_status(value: str | None) -> str | None:
    text = str(value or "").strip().lower()
    if text in {"using", "unopened", "finished"}:
        return text
    return None


def _normalize_scope(value: str) -> str:
    text = str(value or "").strip()
    if text in {"in_cabinet", "researched_not_recorded", "all_researched"}:
        return text
    return "in_cabinet"


def _required_text(value: Any, field: str) -> str:
    text = str(value or "").strip()
    if not text:
        raise ValueError(f"{field} is required")
    return text


def _dict(value: Any) -> dict[str, Any]:
    return value if isinstance(value, dict) else {}


def _list(value: Any) -> list[Any]:
    return value if isinstance(value, list) else []
