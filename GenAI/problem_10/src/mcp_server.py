"""A Model Context Protocol (MCP) server from scratch over stdio, following spec revision 2026-07-28.

Wire format: newline-delimited JSON-RPC 2.0 messages on stdin/stdout (one JSON object per line, no
embedded newlines). Logs go to STDERR only: anything non-MCP on stdout breaks the client.

Run the demo server:  uv run python problem_10/src/mcp_server.py
"""

from __future__ import annotations

import sys
from typing import Any, Callable, TextIO

PROTOCOL_VERSION = "2026-07-28"
META_VERSION = "io.modelcontextprotocol/protocolVersion"
META_CAPS = "io.modelcontextprotocol/clientCapabilities"
META_CLIENT = "io.modelcontextprotocol/clientInfo"
META_SERVER = "io.modelcontextprotocol/serverInfo"

PARSE_ERROR = -32700
INVALID_REQUEST = -32600
METHOD_NOT_FOUND = -32601
INVALID_PARAMS = -32602
INTERNAL_ERROR = -32603
UNSUPPORTED_PROTOCOL_VERSION = -32022


class MCPServer:
    def __init__(self, name: str, version: str, page_size: int = 50, instructions: str | None = None) -> None:
        # TODO: your state
        pass

    def tool(self, name: str | None = None, description: str | None = None, input_schema: dict | None = None):
        """Decorator registering a tool. Defaults: name = function name, description = first docstring line,
        input_schema derived from the signature (str/int/float/bool params; params without defaults are required;
        "additionalProperties": False)."""
        def deco(fn: Callable) -> Callable:
            # TODO: implement
            return fn
        return deco

    def handle(self, msg: Any) -> dict | None:
        """Process ONE decoded JSON-RPC message and return the response dict (or None for notifications).

        - not a dict / jsonrpc != "2.0" / missing or non-string "method"      -> error -32600 (id null if unknown)
        - a notification (no "id"), e.g. notifications/cancelled            -> None (no response)
        - "initialize" (legacy handshake): error -32022 whose data.supported lists [PROTOCOL_VERSION]
        - every other request must carry params._meta with META_VERSION and META_CAPS:
              missing -> -32602; wrong version -> -32022 with data {"supported": [...], "requested": v}
        - "server/discover" -> {"resultType": "complete", "supportedVersions": [PROTOCOL_VERSION],
              "capabilities": {"tools": {}}, "_meta": {META_SERVER: {"name", "version"}}, "instructions"?}
        - "tools/list" -> {"resultType": "complete", "tools": [...sorted by name, page_size per page],
              "nextCursor": "<opaque>" only if more pages, "_meta": {META_SERVER: ...}}; bad cursor -> -32602
              each tool: {"name", "description", "inputSchema"}
        - "tools/call" {name, arguments}: unknown tool -> -32602 (protocol error).
              Arguments failing the inputSchema (missing required / wrong basic type / unknown key with
              additionalProperties false) or the tool raising -> a normal RESULT with "isError": true and
              content [{"type": "text", "text": "<message>"}] (the model can read it and fix the call).
              Success: {"resultType": "complete", "content": [{"type": "text", "text": ...}], "isError": false}.
              If the tool returns a dict, also put it in "structuredContent" and json.dumps it into the text block.
        - unknown method -> -32601
        Every success result also carries "_meta": {META_SERVER: {...}}."""
        # TODO: implement
        return None

    def serve(self, stdin: TextIO = sys.stdin, stdout: TextIO = sys.stdout) -> None:
        """Read lines until EOF. Blank lines are ignored. Invalid JSON -> error -32700 with id null.
        Write each response as ONE line of compact JSON and flush."""
        # TODO: implement


def build_demo() -> MCPServer:
    """The demo server used by the end-to-end test and by you with a real MCP client."""
    srv = MCPServer("goprep-demo", "1.0.0", page_size=2, instructions="Toy analytics tools for practice.")

    @srv.tool()
    def add(a: int, b: int) -> int:
        """Add two integers."""
        return a + b

    @srv.tool()
    def word_count(text: str) -> dict:
        """Count words and characters in text."""
        return {"words": len(text.split()), "chars": len(text)}

    @srv.tool(description="Divide a by b.")
    def divide(a: float, b: float) -> float:
        return a / b

    return srv


if __name__ == "__main__":
    print("goprep-demo MCP server on stdio", file=sys.stderr)
    build_demo().serve()
