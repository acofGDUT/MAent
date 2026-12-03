from __future__ import annotations

import json
import threading
import unittest
from http.server import BaseHTTPRequestHandler, HTTPServer

from simpleclaw.context.providers import ContextBuildContext
from simpleclaw.core.messages import ToolCall
from simpleclaw.mcp import (
    MCPContentBlock,
    MCPHub,
    MCPPolicy,
    MCPResourceBinding,
    MCPResourceDescriptor,
    MCPResourceProvider,
    MCPResourceReadResult,
    MCPServerConfig,
    MCPServerSnapshot,
    MCPToolCallResult,
    MCPToolDescriptor,
    MCPToolPolicy,
    InMemoryMCPClientSession,
    make_mcp_tool_name,
    register_mcp_tools,
)
from simpleclaw.tools.registry import ToolRegistry


class MCPHostSubstrateTest(unittest.IsolatedAsyncioTestCase):
    async def test_mcp_tool_registers_as_deferred_simpleclaw_tool(self) -> None:
        hub = _hub_with_session(
            tool=MCPToolDescriptor(
                server_id="github",
                name="search_issues",
                description="Search GitHub issues",
                input_schema={"type": "object", "properties": {"q": {"type": "string"}}},
                annotations={"readOnlyHint": True},
            ),
            result=MCPToolCallResult(content=[MCPContentBlock(type="text", text="found 2 issues")]),
        )
        await hub.connect("github")

        registry = ToolRegistry()
        proxies = register_mcp_tools(registry, hub)

        self.assertEqual([tool.name for tool in proxies], ["mcp__github__search_issues"])
        proxy = proxies[0]
        self.assertTrue(proxy.should_defer)
        self.assertFalse(proxy.always_load)
        self.assertTrue(proxy.read_only)
        self.assertFalse(proxy.destructive)
        self.assertEqual(registry.visible_tool_names(), ["mcp__github__search_issues"])

    async def test_policy_override_can_hide_or_always_load_tools(self) -> None:
        policy = MCPPolicy(tool_policies=(
            MCPToolPolicy(match="github.delete_repo", exposure="hidden"),
            MCPToolPolicy(match="github.search_issues", exposure="always", requires_approval=True),
        ))
        snapshot = MCPServerSnapshot(
            server_id="github",
            tools=[
                MCPToolDescriptor(server_id="github", name="search_issues"),
                MCPToolDescriptor(server_id="github", name="delete_repo"),
            ],
        )
        hub = MCPHub(
            [MCPServerConfig(server_id="github", transport="stdio", command="github-mcp")],
            policy=policy,
        )
        hub.register_session("github", InMemoryMCPClientSession(snapshot))
        await hub.connect("github")

        registry = ToolRegistry()
        proxies = register_mcp_tools(registry, hub)

        self.assertEqual([tool.name for tool in proxies], ["mcp__github__search_issues"])
        self.assertTrue(proxies[0].always_load)
        self.assertFalse(proxies[0].should_defer)
        self.assertTrue(proxies[0].requires_approval)

    async def test_proxy_execute_calls_hub_and_normalizes_result(self) -> None:
        result = MCPToolCallResult(
            structured_content={"issue_count": 2},
            content=[MCPContentBlock(type="text", text="found 2 issues")],
        )
        session = InMemoryMCPClientSession(
            MCPServerSnapshot(
                server_id="github",
                tools=[MCPToolDescriptor(server_id="github", name="search_issues")],
            ),
            tool_results={"search_issues": result},
        )
        hub = MCPHub([MCPServerConfig(server_id="github", transport="stdio", command="github-mcp")])
        hub.register_session("github", session)
        await hub.connect("github")
        registry = ToolRegistry()
        register_mcp_tools(registry, hub)

        tool_result = await registry.execute(ToolCall(
            id="call-1",
            name="mcp__github__search_issues",
            arguments={"q": "bug"},
        ))

        self.assertTrue(tool_result.ok)
        self.assertEqual(session.calls, [("search_issues", {"q": "bug"}, 120000)])
        payload = json.loads(tool_result.content)
        self.assertEqual(payload["source"], "mcp")
        self.assertEqual(payload["server_id"], "github")
        self.assertEqual(payload["structured_content"], {"issue_count": 2})
        self.assertEqual(payload["content"], "found 2 issues")

    async def test_resource_provider_reads_explicit_bindings(self) -> None:
        snapshot = MCPServerSnapshot(
            server_id="docs",
            resources=[
                MCPResourceDescriptor(
                    server_id="docs",
                    uri="file://api/authentication",
                    name="authentication",
                )
            ],
        )
        session = InMemoryMCPClientSession(
            snapshot,
            resources={
                "file://api/authentication": MCPResourceReadResult(
                    contents=[MCPContentBlock(type="text", text="auth docs")]
                )
            },
        )
        hub = MCPHub([MCPServerConfig(server_id="docs", transport="stdio", command="docs-mcp")])
        hub.register_session("docs", session)
        await hub.connect("docs")

        provider = MCPResourceProvider(
            hub=hub,
            bindings=[MCPResourceBinding(server_id="docs", uri="file://api/authentication")],
        )
        sections = await provider.collect_dynamic_context(ContextBuildContext(history=[]))

        self.assertEqual(len(sections), 1)
        self.assertIn("auth docs", sections[0].content)
        self.assertEqual(sections[0].metadata["server_id"], "docs")

    def test_tool_name_sanitizes_server_and_tool(self) -> None:
        self.assertEqual(
            make_mcp_tool_name("github.com", "search/issues"),
            "mcp__github_com__search_issues",
        )

    async def test_http_session_connects_lists_and_calls_tools(self) -> None:
        server = _FakeMCPHTTPServer()
        server.start()
        self.addCleanup(server.stop)

        hub = MCPHub([
            MCPServerConfig(
                server_id="local",
                transport="http",
                url=server.url,
                enable_prompts=True,
            )
        ])

        snapshot = await hub.connect("local")

        self.assertEqual(snapshot.server_name, "fake-mcp")
        self.assertEqual([tool.name for tool in snapshot.tools], ["echo"])
        self.assertEqual(snapshot.tools[0].input_schema["properties"]["text"]["type"], "string")
        self.assertEqual([resource.uri for resource in snapshot.resources], ["memory://note"])
        self.assertEqual([prompt.name for prompt in snapshot.prompts], ["summarize"])
        self.assertIn("notifications/initialized", server.methods)

        result = await hub.call_tool("local", "echo", {"text": "hello"})

        self.assertFalse(result.is_error)
        self.assertEqual(result.structured_content, {"echo": "hello"})
        self.assertEqual(result.content[0].text, "hello")

    async def test_http_session_wraps_tool_errors(self) -> None:
        server = _FakeMCPHTTPServer()
        server.start()
        self.addCleanup(server.stop)
        hub = MCPHub([
            MCPServerConfig(server_id="local", transport="http", url=server.url)
        ])
        await hub.connect("local")

        result = await hub.call_tool("local", "missing", {})

        self.assertTrue(result.is_error)
        self.assertEqual(result.meta["code"], -32601)
        self.assertEqual(result.content[0].text, "Tool 'missing' not found")


def _hub_with_session(
    *,
    tool: MCPToolDescriptor,
    result: MCPToolCallResult,
) -> MCPHub:
    snapshot = MCPServerSnapshot(server_id=tool.server_id, tools=[tool])
    hub = MCPHub([MCPServerConfig(server_id=tool.server_id, transport="stdio", command="fake")])
    hub.register_session(tool.server_id, InMemoryMCPClientSession(
        snapshot,
        tool_results={tool.name: result},
    ))
    return hub


class _FakeMCPHTTPServer:
    def __init__(self) -> None:
        self.methods: list[str] = []
        self._httpd: HTTPServer | None = None
        self._thread: threading.Thread | None = None
        self.url = ""

    def start(self) -> None:
        owner = self

        class Handler(BaseHTTPRequestHandler):
            def log_message(self, fmt: str, *args: object) -> None:
                del fmt, args

            def do_POST(self) -> None:
                length = int(self.headers.get("Content-Length", 0))
                body = self.rfile.read(length).decode("utf-8")
                request = json.loads(body or "{}")
                method = request.get("method")
                owner.methods.append(method)
                if method == "notifications/initialized":
                    self.send_response(202)
                    self.end_headers()
                    return
                response = self._handle_request(request)
                self.send_response(200)
                self.send_header("Content-Type", "application/json")
                self.end_headers()
                self.wfile.write(json.dumps(response, ensure_ascii=False).encode("utf-8"))

            def _handle_request(self, request: dict) -> dict:
                method = request.get("method")
                request_id = request.get("id")
                if method == "initialize":
                    return {
                        "jsonrpc": "2.0",
                        "id": request_id,
                        "result": {
                            "protocolVersion": "2024-11-05",
                            "capabilities": {
                                "tools": {},
                                "resources": {},
                                "prompts": {},
                            },
                            "serverInfo": {"name": "fake-mcp", "version": "0.1.0"},
                            "instructions": "fake instructions",
                        },
                    }
                if method == "tools/list":
                    return {
                        "jsonrpc": "2.0",
                        "id": request_id,
                        "result": {
                            "tools": [
                                {
                                    "name": "echo",
                                    "description": "Echo text",
                                    "inputSchema": {
                                        "type": "object",
                                        "properties": {"text": {"type": "string"}},
                                        "required": ["text"],
                                    },
                                    "annotations": {"readOnlyHint": True},
                                }
                            ]
                        },
                    }
                if method == "tools/call":
                    params = request.get("params") or {}
                    if params.get("name") != "echo":
                        return {
                            "jsonrpc": "2.0",
                            "id": request_id,
                            "error": {
                                "code": -32601,
                                "message": f"Tool '{params.get('name')}' not found",
                            },
                        }
                    text = (params.get("arguments") or {}).get("text", "")
                    return {
                        "jsonrpc": "2.0",
                        "id": request_id,
                        "result": {
                            "content": [{"type": "text", "text": text}],
                            "structuredContent": {"echo": text},
                        },
                    }
                if method == "resources/list":
                    return {
                        "jsonrpc": "2.0",
                        "id": request_id,
                        "result": {
                            "resources": [
                                {
                                    "uri": "memory://note",
                                    "name": "note",
                                    "mimeType": "text/plain",
                                }
                            ]
                        },
                    }
                if method == "prompts/list":
                    return {
                        "jsonrpc": "2.0",
                        "id": request_id,
                        "result": {
                            "prompts": [
                                {
                                    "name": "summarize",
                                    "description": "Summarize content",
                                    "arguments": [{"name": "content", "required": True}],
                                }
                            ]
                        },
                    }
                return {
                    "jsonrpc": "2.0",
                    "id": request_id,
                    "error": {"code": -32601, "message": f"Method '{method}' not found"},
                }

        self._httpd = HTTPServer(("127.0.0.1", 0), Handler)
        host, port = self._httpd.server_address
        self.url = f"http://{host}:{port}"
        self._thread = threading.Thread(target=self._httpd.serve_forever, daemon=True)
        self._thread.start()

    def stop(self) -> None:
        if self._httpd:
            self._httpd.shutdown()
            self._httpd.server_close()
        if self._thread:
            self._thread.join(timeout=2)


if __name__ == "__main__":
    unittest.main()
