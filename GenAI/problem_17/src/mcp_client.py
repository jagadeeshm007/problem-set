"""MCP client over Streamable HTTP (spec 2026-07-28) with OAuth 2.1 authorization. Stdlib only (urllib).

Your GenAI 10 server speaks the protocol over stdio; this is the other side, over HTTP, against a server that
requires auth. Every rule below is from the spec; the tests run a real local HTTP server that enforces them.
"""
from __future__ import annotations

from typing import Any, Callable

PROTOCOL_VERSION = "2026-07-28"
META_VERSION = "io.modelcontextprotocol/protocolVersion"
META_CAPS = "io.modelcontextprotocol/clientCapabilities"
META_CLIENT = "io.modelcontextprotocol/clientInfo"
UNSUPPORTED_PROTOCOL_VERSION = -32022


class MCPError(Exception):
    """A JSON-RPC error from the server."""

    def __init__(self, code: int, message: str, data: Any = None):
        super().__init__(f"{code}: {message}")
        self.code, self.message, self.data = code, message, data


class AuthError(Exception):
    """The authorization flow failed or looked unsafe (state/issuer mismatch, no PKCE S256, wrong resource…)."""


class MCPClient:
    """
    Transport (one HTTP POST per JSON-RPC message to `url`):
      - headers: Content-Type: application/json; Accept: application/json, text/event-stream;
        MCP-Protocol-Version: <version>; Mcp-Method: <method>; and Mcp-Name: <params name or uri> for tools/call,
        prompts/get (params["name"]) and resources/read (params["uri"])
      - every request's params carry _meta with META_VERSION (equal to the header), META_CLIENT, META_CAPS
      - requests have unique ids; notifications have no id and get HTTP 202 with no body
      - the response is either application/json (one JSON-RPC response) or text/event-stream: SSE events whose
        `data:` lines (joined by "\\n") are JSON-RPC messages; lines starting with ":" are comments (keep-alives);
        notifications/progress messages go to on_progress(params); the response with our id ends the call
      - a JSON-RPC error → MCPError (HTTP 4xx responses also carry a JSON-RPC error body). Tool failures are NOT
        errors: they are results with isError: true, returned normally
    Version negotiation: HTTP 400 with error UNSUPPORTED_PROTOCOL_VERSION and data {"supported": [...]} → switch to the
      first of `supported_versions` the server supports and retry once; none in common → MCPError.
    Authorization (only when the server answers 401):
      1. WWW-Authenticate: Bearer resource_metadata="<url>" → GET it (RFC 9728). Its "resource" must equal `url`
         (else AuthError); take authorization_servers[0] as the issuer.
      2. GET the AS metadata (RFC 8414): for issuer https://h/p it is https://h/.well-known/oauth-authorization-server/p.
         metadata["issuer"] must equal the issuer (mix-up defense) and "S256" must be in
         code_challenge_methods_supported, else AuthError.
      3. Authorization request URL: authorization_endpoint?response_type=code&client_id&redirect_uri
         &code_challenge&code_challenge_method=S256&state&resource=<url>[&scope]. Pass it to `authorize(url)`,
         which plays the browser + user and returns the redirect URL (redirect_uri?code=..&state=..&iss=..).
         error param → AuthError; state mismatch → AuthError (CSRF); iss present and != issuer → AuthError (RFC 9207).
      4. POST (form-encoded) to token_endpoint: grant_type=authorization_code, code, redirect_uri, client_id,
         code_verifier, resource=<url>. Use access_token as "Authorization: Bearer …" (never in the URL) for this
         and later requests, and retry the original request once.
      5. HTTP 403 with WWW-Authenticate error="insufficient_scope", scope="…" → re-authorize with that scope
         (step-up) and retry once.
    """

    def __init__(self, url: str, *, client_id: str, redirect_uri: str, authorize: Callable[[str], str] | None = None,
                 supported_versions: tuple[str, ...] = (PROTOCOL_VERSION, "2025-11-25")):
        raise NotImplementedError  # TODO

    def request(self, method: str, params: dict | None = None, *, on_progress: Callable[[dict], None] | None = None) -> dict:
        raise NotImplementedError  # TODO

    def notify(self, method: str, params: dict | None = None) -> None:
        raise NotImplementedError  # TODO

    def discover(self) -> dict:
        return self.request("server/discover")

    def call_tool(self, name: str, arguments: dict, on_progress: Callable[[dict], None] | None = None) -> dict:
        return self.request("tools/call", {"name": name, "arguments": arguments}, on_progress=on_progress)
