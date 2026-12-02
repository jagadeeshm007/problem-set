# Problem 10 — Build an MCP Server from Scratch (spec 2026-07-28)

**GenAI Day 5 · Hard · ~2h**

## Why it matters
MCP is how AI apps connect to tools and data. Since the **2026-07-28** revision the protocol changed a lot: the
`initialize`/`initialized` handshake and session IDs are **gone**, servers **must** implement `server/discover`, and every
request carries its protocol version and client capabilities in `params._meta`. Most tutorials (and most model training
data) still show the old handshake. Implementing the wire protocol by hand, without an SDK, means you understand what any
MCP SDK does for you, and you can debug it when Claude Desktop or Claude Code won't load your server.

## Spec essentials (from modelcontextprotocol.io/specification/2026-07-28)
- **stdio transport**: newline-delimited JSON-RPC 2.0, no embedded newlines, logs only to stderr, exit on stdin EOF.
- **`server/discover`** → `supportedVersions`, `capabilities`, `_meta["io.modelcontextprotocol/serverInfo"]`.
- **Per-request `_meta`**: `io.modelcontextprotocol/protocolVersion` and `.../clientCapabilities` are required
  (missing → `-32602`; unsupported version → `-32022` with `data.supported`). A modern-only server answers legacy
  `initialize` with an error naming its supported versions.
- **`tools/list`**: deterministic order, `cursor`/`nextCursor` pagination, `resultType: "complete"`.
- **`tools/call`**: unknown tool = protocol error (`-32602`); bad arguments or a failing tool = **result with `isError: true`**
  (so the model sees the message and can retry). `structuredContent` for JSON results, plus the same JSON as text.

## What you implement — `src/mcp_server.py`
`MCPServer.tool` (schema from signature), `handle` (every rule in its docstring), `serve` (the stdio loop).
`build_demo()` is given. The last test spawns it as a subprocess and speaks MCP over pipes.

## Concepts
JSON-RPC 2.0 (requests, notifications, error objects) · protocol vs application errors · opaque cursors (base64) ·
stdio framing & flushing · `inspect.signature` · capability negotiation · why stdout pollution breaks MCP clients

## Interview drill
1. MCP vs plain function calling: what does MCP standardize, and what problem does it solve for N apps × M tools?
2. Tools vs resources vs prompts: when would you expose each?
3. Security: an MCP server can be malicious or be prompt-injected through tool results. What do clients and servers do about it?
   (tool annotations are untrusted, user confirmation, least privilege, auth on remote transports)
4. stdio vs Streamable HTTP transport: when do you need the HTTP one? What changed about sessions in 2026-07-28?

## Stretch
- Connect your server to Claude Code: `claude mcp add goprep -- uv run python <abs path>/problem_10/src/mcp_server.py`
  (your client must speak 2026-07-28. If it falls back to `initialize`, that's the probe rule in action. Read the stderr logs!)
- Rewrite it in **Go** (you're a Go engineer: `bufio.Scanner` + `encoding/json` is all you need) and compare.
- Add `resources/list` + `resources/read` for an analytics event catalog.
