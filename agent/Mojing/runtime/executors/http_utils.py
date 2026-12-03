"""HTTP response helpers for runtime executors."""

from __future__ import annotations

from typing import Any

import httpx


def _response_body_preview(response: httpx.Response, *, limit: int = 800) -> str:
    text = ""
    try:
        text = response.text
    except Exception:
        return ""
    text = " ".join(str(text or "").split())
    if len(text) > limit:
        return text[:limit] + "...[truncated]"
    return text


def _safe_json_dict(response: httpx.Response) -> dict[str, Any]:
    try:
        data = response.json()
    except Exception:
        return {}
    return data if isinstance(data, dict) else {}
