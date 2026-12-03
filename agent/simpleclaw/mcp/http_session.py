"""HTTP JSON-RPC MCP client session.

This adapter is intentionally SDK-agnostic. It gives SimpleClaw a concrete
transport for MCP servers while keeping MCPHub and business code dependent only
on normalized descriptors and results.
"""

from __future__ import annotations

import json
from itertools import count
from typing import Any

import httpx

from simpleclaw.mcp.config import MCPServerConfig
from simpleclaw.mcp.descriptors import (
    MCPContentBlock,
    MCPPromptDescriptor,
    MCPResourceDescriptor,
    MCPResourceReadResult,
    MCPServerSnapshot,
    MCPToolCallResult,
    MCPToolDescriptor,
)
from simpleclaw.mcp.normalizer import coerce_resource_read_result, coerce_tool_call_result


class MCPRPCError(RuntimeError):
    """JSON-RPC error returned by an MCP server."""

    def __init__(self, *, code: int, message: str, data: Any = None) -> None:
        super().__init__(message)
        self.code = code
        self.message = message
        self.data = data


class HttpMCPClientSession:
    """MCPClientSession implementation for HTTP and streamable HTTP servers."""

    def __init__(self, config: MCPServerConfig, *, client: httpx.AsyncClient | None = None) -> None:
        if config.transport not in {"http", "sse"}:
            raise ValueError(f"HTTP MCP session requires http/sse transport, got {config.transport}")
        if not config.url:
            raise ValueError("HTTP MCP session requires config.url")
        self.config = config.expanded()
        self._client = client or httpx.AsyncClient()
        self._owns_client = client is None
        self._request_ids = count(1)
        self._session_id: str | None = None
        self._closed = False
        self._server_name = self.config.name or self.config.server_id
        self._instructions = ""
        self._capabilities: dict[str, Any] = {}

    async def initialize(self) -> MCPServerSnapshot:
        result = await self._rpc(
            "initialize",
            {
                "protocolVersion": "2024-11-05",
                "capabilities": {},
                "clientInfo": {"name": "simpleclaw", "version": "0.1.0"},
            },
            timeout_ms=self.config.connect_timeout_ms,
        )
        server_info = _as_dict(result.get("serverInfo"))
        self._server_name = str(server_info.get("name") or self.config.name or self.config.server_id)
        self._instructions = str(result.get("instructions") or "")
        self._capabilities = _as_dict(result.get("capabilities"))
        await self._send_initialized()
        return MCPServerSnapshot(
            server_id=self.config.server_id,
            server_name=self._server_name,
            instructions=self._instructions,
            capabilities=dict(self._capabilities),
        )

    async def list_tools(self) -> list[MCPToolDescriptor]:
        result = await self._rpc("tools/list", {}, timeout_ms=self.config.connect_timeout_ms)
        return [_coerce_tool_descriptor(self.config.server_id, item) for item in result.get("tools") or []]

    async def call_tool(
        self,
        name: str,
        arguments: dict[str, Any],
        *,
        timeout_ms: int | None = None,
    ) -> MCPToolCallResult:
        try:
            result = await self._rpc(
                "tools/call",
                {"name": name, "arguments": dict(arguments or {})},
                timeout_ms=timeout_ms or self.config.tool_timeout_ms,
            )
        except MCPRPCError as exc:
            return MCPToolCallResult(
                content=[MCPContentBlock(type="text", text=exc.message)],
                is_error=True,
                meta={"code": exc.code, "data": exc.data},
            )
        return coerce_tool_call_result(result)

    async def list_resources(self) -> list[MCPResourceDescriptor]:
        try:
            result = await self._rpc("resources/list", {}, timeout_ms=self.config.connect_timeout_ms)
        except MCPRPCError as exc:
            if exc.code == -32601:
                return []
            raise
        return [_coerce_resource_descriptor(self.config.server_id, item) for item in result.get("resources") or []]

    async def read_resource(self, uri: str) -> MCPResourceReadResult:
        try:
            result = await self._rpc(
                "resources/read",
                {"uri": uri},
                timeout_ms=self.config.tool_timeout_ms,
            )
        except MCPRPCError as exc:
            return MCPResourceReadResult(
                contents=[MCPContentBlock(type="text", text=exc.message)],
                meta={"is_error": True, "code": exc.code, "data": exc.data},
            )
        return coerce_resource_read_result(result)

    async def list_prompts(self) -> list[MCPPromptDescriptor]:
        try:
            result = await self._rpc("prompts/list", {}, timeout_ms=self.config.connect_timeout_ms)
        except MCPRPCError as exc:
            if exc.code == -32601:
                return []
            raise
        return [_coerce_prompt_descriptor(self.config.server_id, item) for item in result.get("prompts") or []]

    async def close(self) -> None:
        self._closed = True
        if self._owns_client:
            await self._client.aclose()

    async def _send_initialized(self) -> None:
        try:
            await self._notify("notifications/initialized", {}, timeout_ms=self.config.connect_timeout_ms)
        except Exception:
            # Some simple MCP servers do not implement notifications. The host
            # can still continue when initialize/tools calls are functional.
            return

    async def _rpc(
        self,
        method: str,
        params: dict[str, Any],
        *,
        timeout_ms: int | None,
    ) -> dict[str, Any]:
        request_id = next(self._request_ids)
        envelope = await self._send(
            {"jsonrpc": "2.0", "id": request_id, "method": method, "params": params},
            timeout_ms=timeout_ms,
        )
        if "error" in envelope:
            error = _as_dict(envelope.get("error"))
            raise MCPRPCError(
                code=int(error.get("code") or -32000),
                message=str(error.get("message") or "MCP request failed"),
                data=error.get("data"),
            )
        return _as_dict(envelope.get("result"))

    async def _notify(self, method: str, params: dict[str, Any], *, timeout_ms: int | None) -> None:
        await self._send(
            {"jsonrpc": "2.0", "method": method, "params": params},
            timeout_ms=timeout_ms,
            allow_empty=True,
        )

    async def _send(
        self,
        payload: dict[str, Any],
        *,
        timeout_ms: int | None,
        allow_empty: bool = False,
    ) -> dict[str, Any]:
        if self._closed:
            raise RuntimeError("MCP HTTP session is closed")
        timeout_sec = (timeout_ms or self.config.tool_timeout_ms) / 1000
        headers = {
            "Accept": "application/json, text/event-stream",
            **self.config.headers,
        }
        if self._session_id:
            headers["Mcp-Session-Id"] = self._session_id
        try:
            response = await self._client.post(
                self.config.url or "",
                json=payload,
                headers=headers,
                timeout=timeout_sec,
            )
        except httpx.RequestError as exc:
            raise RuntimeError(f"MCP HTTP request failed: {exc}") from exc

        session_id = response.headers.get("Mcp-Session-Id")
        if session_id:
            self._session_id = session_id

        raw = response.text
        content_type = response.headers.get("Content-Type", "")
        if response.status_code >= 400 and not raw.strip():
            raise RuntimeError(f"MCP HTTP request failed with status {response.status_code}")
        return _decode_http_payload(raw, content_type, allow_empty=allow_empty)


def _decode_http_payload(raw: str, content_type: str, *, allow_empty: bool) -> dict[str, Any]:
    text = raw.strip()
    if not text and allow_empty:
        return {}
    if "text/event-stream" in content_type or text.startswith("event:") or text.startswith("data:"):
        return _decode_sse_payload(text, allow_empty=allow_empty)
    data = json.loads(text or "{}")
    if isinstance(data, list):
        return _as_dict(data[-1] if data else {})
    return _as_dict(data)


def _decode_sse_payload(text: str, *, allow_empty: bool) -> dict[str, Any]:
    payloads: list[str] = []
    current: list[str] = []
    for line in text.splitlines():
        if not line.strip():
            if current:
                payloads.append("\n".join(current))
                current = []
            continue
        if line.startswith("data:"):
            current.append(line[5:].strip())
    if current:
        payloads.append("\n".join(current))
    for payload in reversed(payloads):
        if payload and payload != "[DONE]":
            data = json.loads(payload)
            if isinstance(data, dict):
                return data
    if allow_empty:
        return {}
    return {}


def _coerce_tool_descriptor(server_id: str, value: Any) -> MCPToolDescriptor:
    data = _as_dict(value)
    return MCPToolDescriptor(
        server_id=server_id,
        name=str(data.get("name") or ""),
        description=str(data.get("description") or ""),
        input_schema=_as_dict(data.get("inputSchema") or data.get("input_schema")),
        output_schema=_optional_dict(data.get("outputSchema") or data.get("output_schema")),
        title=data.get("title"),
        annotations=_as_dict(data.get("annotations")),
        meta=_as_dict(data.get("_meta") or data.get("meta")),
    )


def _coerce_resource_descriptor(server_id: str, value: Any) -> MCPResourceDescriptor:
    data = _as_dict(value)
    return MCPResourceDescriptor(
        server_id=server_id,
        uri=str(data.get("uri") or ""),
        name=str(data.get("name") or ""),
        description=str(data.get("description") or ""),
        mime_type=data.get("mimeType") or data.get("mime_type"),
        size=data.get("size"),
        meta=_as_dict(data.get("_meta") or data.get("meta")),
    )


def _coerce_prompt_descriptor(server_id: str, value: Any) -> MCPPromptDescriptor:
    data = _as_dict(value)
    return MCPPromptDescriptor(
        server_id=server_id,
        name=str(data.get("name") or ""),
        description=str(data.get("description") or ""),
        title=data.get("title"),
        arguments=list(data.get("arguments") or []),
        meta=_as_dict(data.get("_meta") or data.get("meta")),
    )


def _optional_dict(value: Any) -> dict[str, Any] | None:
    if value is None:
        return None
    return _as_dict(value)


def _as_dict(value: Any) -> dict[str, Any]:
    if isinstance(value, dict):
        return dict(value)
    if hasattr(value, "model_dump"):
        return dict(value.model_dump())
    if hasattr(value, "__dict__"):
        return dict(value.__dict__)
    return {}
