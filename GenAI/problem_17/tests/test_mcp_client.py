import base64
import hashlib
import json
import pathlib
import secrets
import sys
import threading
import urllib.parse
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import pytest

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1] / "src"))
import mcp_client as mc  # noqa: E402

# ---------------------------------------------------------------------------------------------------------------
# A local MCP server + authorization server that enforces the 2026-07-28 rules. Read it: it's the spec, executable.
# ---------------------------------------------------------------------------------------------------------------


class World:
    def __init__(self, *, auth=False, versions=("2026-07-28",), issuer_override=None, wrong_resource=False, no_s256=False):
        self.auth, self.versions = auth, versions
        self.issuer_override, self.wrong_resource, self.no_s256 = issuer_override, wrong_resource, no_s256
        self.requests = []       # (lowercased headers, body)
        self.authorize_urls = []
        self.codes = {}          # code -> (challenge, resource, scope, client_id, redirect_uri)
        self.tokens = {}         # token -> scope
        self.base = ""

    @property
    def mcp_url(self):
        return self.base + "/mcp"

    @property
    def issuer(self):
        return self.base + "/as"


def rpc_error(id_, code, msg, data=None):
    e = {"code": code, "message": msg}
    if data is not None:
        e["data"] = data
    return {"jsonrpc": "2.0", "id": id_, "error": e}


def make_handler(w: World):
    class H(BaseHTTPRequestHandler):
        def log_message(self, *a):
            pass

        def send_json(self, status, obj, headers=()):
            body = json.dumps(obj).encode()
            self.send_response(status)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(body)))
            for k, v in headers:
                self.send_header(k, v)
            self.end_headers()
            self.wfile.write(body)

        def do_GET(self):
            p = urllib.parse.urlparse(self.path)
            if p.query and ("access_token" in p.query or "token" in p.query):
                return self.send_json(400, {"error": "tokens must never be sent in the URL"})
            if p.path == "/.well-known/oauth-protected-resource/mcp":
                return self.send_json(200, {"resource": w.mcp_url + ("/other" if w.wrong_resource else ""),
                                            "authorization_servers": [w.issuer], "scopes_supported": ["tools:read", "tools:deploy"]})
            if p.path == "/.well-known/oauth-authorization-server/as":
                return self.send_json(200, {"issuer": w.issuer_override or w.issuer,
                                            "authorization_endpoint": w.issuer + "/authorize",
                                            "token_endpoint": w.issuer + "/token",
                                            "code_challenge_methods_supported": ["plain"] if w.no_s256 else ["S256"],
                                            "authorization_response_iss_parameter_supported": True})
            if p.path == "/mcp":
                return self.send_json(405, {"error": "GET stream removed in 2026-07-28; use POST"})
            self.send_json(404, {"error": "not found"})

        def do_POST(self):
            n = int(self.headers.get("Content-Length", 0))
            raw = self.rfile.read(n)
            if self.path == "/as/token":
                return self.token(urllib.parse.parse_qs(raw.decode()))
            if self.path != "/mcp":
                return self.send_json(404, {})
            msg = json.loads(raw)
            w.requests.append(({k.lower(): v for k, v in self.headers.items()}, msg))  # header names are case-insensitive
            id_ = msg.get("id")
            if self.headers.get("Content-Type", "").split(";")[0] != "application/json":
                return self.send_json(415, rpc_error(id_, -32600, "Content-Type must be application/json"))
            acc = self.headers.get("Accept", "")
            if "application/json" not in acc or "text/event-stream" not in acc:
                return self.send_json(406, rpc_error(id_, -32600, "Accept must list application/json and text/event-stream"))
            method = msg.get("method")
            if self.headers.get("Mcp-Method") != method:
                return self.send_json(400, rpc_error(id_, -32020, "Mcp-Method header missing or mismatched"))
            params = msg.get("params") or {}
            want_name = params.get("uri") if method == "resources/read" else params.get("name")
            if method in ("tools/call", "prompts/get", "resources/read") and self.headers.get("Mcp-Name") != want_name:
                return self.send_json(400, rpc_error(id_, -32020, "Mcp-Name header missing or mismatched"))
            ver = self.headers.get("MCP-Protocol-Version")
            meta = params.get("_meta") or {}
            if ver not in w.versions:
                return self.send_json(400, rpc_error(id_, -32022, "Unsupported protocol version", {"supported": list(w.versions), "requested": ver}))
            if meta.get(mc.META_VERSION) != ver or mc.META_CLIENT not in meta or mc.META_CAPS not in meta:
                return self.send_json(400, rpc_error(id_, -32020, "_meta must carry protocolVersion (== header), clientInfo, clientCapabilities"))
            if w.auth:
                authz = self.headers.get("Authorization", "")
                tok = authz.removeprefix("Bearer ") if authz.startswith("Bearer ") else None
                if tok not in w.tokens:
                    return self.send_json(401, rpc_error(id_, -32001, "unauthorized"), [
                        ("WWW-Authenticate", f'Bearer resource_metadata="{w.base}/.well-known/oauth-protected-resource/mcp", scope="tools:read"')])
                if method == "tools/call" and params.get("name") == "deploy" and "tools:deploy" not in w.tokens[tok].split():
                    return self.send_json(403, rpc_error(id_, -32001, "forbidden"), [
                        ("WWW-Authenticate", 'Bearer error="insufficient_scope", scope="tools:read tools:deploy", '
                                             f'resource_metadata="{w.base}/.well-known/oauth-protected-resource/mcp"')])
            if id_ is None:  # notification
                self.send_response(202)
                self.send_header("Content-Length", "0")
                self.end_headers()
                return
            if method == "server/discover":
                return self.send_json(200, {"jsonrpc": "2.0", "id": id_, "result": {
                    "resultType": "complete", "supportedVersions": list(w.versions), "capabilities": {"tools": {}},
                    "serverInfo": {"name": "test", "version": "1"}}})
            if method == "tools/call":
                name, args = params["name"], params.get("arguments", {})
                if name == "slow_count":
                    return self.sse(id_, args["n"], params.get("_meta", {}).get("progressToken"))
                if name == "fail":
                    return self.send_json(200, {"jsonrpc": "2.0", "id": id_, "result": {
                        "resultType": "complete", "isError": True, "content": [{"type": "text", "text": "disk full"}]}})
                return self.send_json(200, {"jsonrpc": "2.0", "id": id_, "result": {
                    "resultType": "complete", "content": [{"type": "text", "text": f"{name} ok"}]}})
            return self.send_json(404, rpc_error(id_, -32601, f"Method not found: {method}"))

        def sse(self, id_, n, token):
            self.send_response(200)
            self.send_header("Content-Type", "text/event-stream")
            self.send_header("Cache-Control", "no-cache")
            self.end_headers()

            def event(obj, multiline=False):
                data = json.dumps(obj, indent=1 if multiline else None)
                self.wfile.write(("".join(f"data: {line}\n" for line in data.split("\n")) + "\n").encode())
                self.wfile.flush()

            self.wfile.write(b": keep-alive\n\n")
            for i in range(1, n + 1):
                event({"jsonrpc": "2.0", "method": "notifications/progress",
                       "params": {"progressToken": token, "progress": i, "total": n}}, multiline=(i == 2))
                self.wfile.write(b": still working\n\n")
            event({"jsonrpc": "2.0", "id": "someone-else", "result": {"resultType": "complete"}})  # not ours: ignore
            event({"jsonrpc": "2.0", "id": id_, "result": {"resultType": "complete", "content": [{"type": "text", "text": str(n)}]}},
                  multiline=True)

        def token(self, form):
            f = {k: v[0] for k, v in form.items()}
            code = w.codes.pop(f.get("code"), None)
            if f.get("grant_type") != "authorization_code" or code is None:
                return self.send_json(400, {"error": "invalid_grant"})
            challenge, resource, scope, client_id, redirect_uri = code
            verifier = f.get("code_verifier", "")
            calc = base64.urlsafe_b64encode(hashlib.sha256(verifier.encode()).digest()).rstrip(b"=").decode()
            if calc != challenge:
                return self.send_json(400, {"error": "invalid_grant", "error_description": "PKCE verification failed"})
            if f.get("resource") != resource or f.get("client_id") != client_id or f.get("redirect_uri") != redirect_uri:
                return self.send_json(400, {"error": "invalid_target"})
            tok = secrets.token_urlsafe(16)
            w.tokens[tok] = scope
            self.send_json(200, {"access_token": tok, "token_type": "Bearer", "expires_in": 3600, "scope": scope})

    return H


@pytest.fixture
def world_factory():
    servers = []

    def make(**kw):
        w = World(**kw)
        srv = ThreadingHTTPServer(("127.0.0.1", 0), make_handler(w))
        w.base = f"http://127.0.0.1:{srv.server_address[1]}"
        threading.Thread(target=srv.serve_forever, daemon=True).start()
        servers.append(srv)
        return w

    yield make
    for s in servers:
        s.shutdown()


def browser(w: World, *, tamper_state=False, iss=None, deny=False):
    """Plays the user's browser + consent screen: validates the authorization request, issues a code."""

    def authorize(url):
        w.authorize_urls.append(url)
        p = urllib.parse.urlparse(url)
        assert f"{p.scheme}://{p.netloc}{p.path}" == w.issuer + "/authorize"
        q = {k: v[0] for k, v in urllib.parse.parse_qs(p.query).items()}
        assert q["response_type"] == "code" and q["code_challenge_method"] == "S256"
        assert len(q["code_challenge"]) == 43 and len(q["state"]) >= 16
        assert q["resource"] == w.mcp_url, "RFC 8707: the resource parameter must name the MCP server"
        cb = q["redirect_uri"]
        if deny:
            return cb + "?" + urllib.parse.urlencode({"error": "access_denied", "state": q["state"]})
        code = secrets.token_urlsafe(12)
        w.codes[code] = (q["code_challenge"], q["resource"], q.get("scope", ""), q["client_id"], cb)
        return cb + "?" + urllib.parse.urlencode({"code": code, "state": "evil" * 5 if tamper_state else q["state"],
                                                  "iss": iss or w.issuer})

    return authorize


def client(w, **kw):
    return mc.MCPClient(w.mcp_url, client_id="go-prep-cli", redirect_uri="http://127.0.0.1:9999/callback", **kw)


def test_discover_sends_the_required_headers_and_meta(world_factory):
    w = world_factory()
    c = client(w)
    res = c.discover()
    assert res["serverInfo"]["name"] == "test"
    c.discover()
    (h1, m1), (h2, m2) = w.requests
    assert h1["mcp-protocol-version"] == "2026-07-28" and h1["mcp-method"] == "server/discover"
    assert m1["jsonrpc"] == "2.0" and m1["id"] != m2["id"]


def test_sse_stream_progress_comments_and_multiline_data(world_factory):
    w = world_factory()
    seen = []
    res = client(w).call_tool("slow_count", {"n": 3}, on_progress=seen.append)
    assert res["content"][0]["text"] == "3"
    assert [p["progress"] for p in seen] == [1, 2, 3]
    assert w.requests[-1][0]["mcp-name"] == "slow_count"


def test_tool_errors_are_results_and_rpc_errors_raise(world_factory):
    w = world_factory()
    c = client(w)
    r = c.call_tool("fail", {})
    assert r["isError"] is True and r["content"][0]["text"] == "disk full"
    with pytest.raises(mc.MCPError) as e:
        c.request("tools/teleport", {"name": "x"})
    assert e.value.code == -32601


def test_mcp_name_for_resources(world_factory):
    w = world_factory()
    with pytest.raises(mc.MCPError) as e:  # the server doesn't implement resources/read → -32601, AFTER header checks
        client(w).request("resources/read", {"uri": "file:///notes.md"})
    assert e.value.code == -32601
    assert w.requests[-1][0]["mcp-name"] == "file:///notes.md"


def test_notification_gets_202(world_factory):
    w = world_factory()
    assert client(w).notify("notifications/cancelled", {"requestId": 7, "reason": "user"}) is None
    h, m = w.requests[-1]
    assert "id" not in m and h["mcp-method"] == "notifications/cancelled"


def test_version_negotiation(world_factory):
    old = world_factory(versions=("2025-11-25",))
    c = client(old)
    assert c.discover()["supportedVersions"] == ["2025-11-25"]
    c.discover()
    versions = [h["mcp-protocol-version"] for h, _ in old.requests]
    assert versions == ["2026-07-28", "2025-11-25", "2025-11-25"], "negotiate once, then stick to the agreed version"
    ancient = world_factory(versions=("1999-01-01",))
    with pytest.raises(mc.MCPError) as e:
        client(ancient).discover()
    assert e.value.code == mc.UNSUPPORTED_PROTOCOL_VERSION


def test_oauth_discovery_pkce_and_token_reuse(world_factory):
    w = world_factory(auth=True)
    c = client(w, authorize=browser(w))
    assert c.discover()["serverInfo"]["name"] == "test"
    assert c.call_tool("echo", {})["content"][0]["text"] == "echo ok"
    assert len(w.authorize_urls) == 1, "the token must be reused, not a new login per request"
    authed = [h for h, _ in w.requests if h.get("authorization", "").startswith("Bearer ")]
    assert len(authed) == 2


def test_step_up_authorization_on_insufficient_scope(world_factory):
    w = world_factory(auth=True)
    c = client(w, authorize=browser(w))
    c.discover()
    assert c.call_tool("deploy", {"env": "prod"})["content"][0]["text"] == "deploy ok"
    assert len(w.authorize_urls) == 2
    scope = urllib.parse.parse_qs(urllib.parse.urlparse(w.authorize_urls[1]).query)["scope"][0]
    assert "tools:deploy" in scope.split()


@pytest.mark.parametrize("kind", ["state", "iss", "denied", "issuer_metadata", "resource", "no_s256", "no_authorize"])
def test_unsafe_auth_flows_are_refused(world_factory, kind):
    w = world_factory(auth=True, issuer_override="https://evil.example/as" if kind == "issuer_metadata" else None,
                      wrong_resource=(kind == "resource"), no_s256=(kind == "no_s256"))
    authorize = None if kind == "no_authorize" else browser(
        w, tamper_state=(kind == "state"), iss="https://evil.example/as" if kind == "iss" else None, deny=(kind == "denied"))
    with pytest.raises(mc.AuthError):
        client(w, authorize=authorize).discover()
    assert not w.tokens, "no token may be obtained in an unsafe flow"
