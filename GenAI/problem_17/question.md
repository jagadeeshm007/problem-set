# Problem 17 — MCP Client: Streamable HTTP, SSE, Version Negotiation, OAuth 2.1 (PKCE, Resource Indicators, Step-Up)

**Week 10 · Hard · ~3h** · spec **2026-07-28** (re-check it before evolving this problem; MCP changes often)

## Why
GenAI 10 was a server over stdio. Real deployments are remote: an agent (Claude, your LangGraph app) talks to MCP
servers over HTTP, and since 2025 those servers sit behind OAuth. "How does an MCP client get a token for a server it has
never seen?" is the 2026 version of "explain OAuth". The test file holds a working server and authorization server:
read it as the executable spec.

## What you implement — `src/mcp_client.py`
`MCPClient.request` / `notify` with everything in the class docstring:
1. Streamable HTTP: one POST per message, the required headers (`MCP-Protocol-Version`, `Mcp-Method`, `Mcp-Name`), `_meta`
2. Responses as JSON **or** an SSE stream (comments, multi-line `data:`, progress notifications, other ids ignored)
3. JSON-RPC errors vs tool errors (`isError` results); 202 for notifications
4. Protocol version negotiation on `-32022`
5. OAuth: 401 → protected-resource metadata (RFC 9728) → AS metadata (RFC 8414) → PKCE S256 + `state` + `resource`
   (RFC 8707) → code → token → retry; token reuse; 403 `insufficient_scope` → step-up; refuse unsafe flows

## Concepts
JSON-RPC over HTTP · SSE framing · stateless servers (no session ids in 2026-07-28) · headers for routing/WAFs
(`Mcp-Method`, `Mcp-Name`) · OAuth 2.1 authorization code + PKCE · audience-bound tokens (`resource`) · mix-up
attacks (issuer check, RFC 9207 `iss`) · CSRF via `state` · incremental consent (step-up scopes) · never tokens in URLs

<details><summary>Hint 1 — HTTP errors with urllib</summary>

`urllib.request.urlopen` raises `urllib.error.HTTPError` for 4xx/5xx. It IS a response: `e.code`, `e.headers`, `e.read()`.
Funnel both paths into one "status, headers, body/stream" shape.
</details>

<details><summary>Hint 2 — SSE parsing</summary>

Iterate the response line by line. `:` → skip. `data:` → append (strip one leading space). Blank line → if you collected
data, `json.loads("\n".join(data))` and dispatch. Return as soon as the response with your id arrives.
</details>

<details><summary>Hint 3 — auth flow structure</summary>

`_send(msg, retried)`: on 401, or 403 with `insufficient_scope`, run `_authorize(www_authenticate_params)` once, then resend.
Parse `WWW-Authenticate` params with `re.findall(r'(\w+)="([^"]*)"', header)`. Verifier: `secrets.token_urlsafe(32)`;
challenge = base64url(sha256(verifier)) without `=`.
</details>

## Interview drill
1. Walk through the first request to a new remote MCP server, from 401 to a successful tool call.
2. Why does the client send `resource`? What attack happens without audience-bound tokens (token passthrough/confused deputy)?
3. Why PKCE even for confidential clients? Why S256 and not plain?
4. What do the issuer check and `iss` parameter protect against when a client talks to many authorization servers?
5. Why did 2026-07-28 remove session ids and the GET stream? What does that buy server operators (load balancing, serverless)?

## Stretch
- Client ID Metadata Documents (CIMD): host a client metadata JSON and use its URL as `client_id`.
- Token refresh + expiry handling; persist tokens per (issuer, resource) in a keyring.
- Point it at your GenAI 10 server wrapped in a tiny HTTP adapter, then at a real remote MCP server.
