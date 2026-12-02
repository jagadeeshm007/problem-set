# Problem 26 — Auth from First Principles: JWT Verification, PKCE, Zanzibar Authorization

**Week 8 · Medium-Hard · ~3h**

## Why
You've run Keycloak + Vault in the agentic RAG project, and MCP now requires OAuth 2.1 with PKCE. Interviews probe
whether you know what a resource server must check, and why: "what's wrong with trusting the `alg` header?",
"why PKCE if we have a client secret?", "how does Google Docs decide who can view a file in a shared folder?".
Here you implement each piece with the stdlib only.

## What you implement
| File | What |
|---|---|
| `src/jwt.go` | `Verify`: RS256/HS256 signature, kid lookup, **the key decides the algorithm**, exp/nbf with leeway, iss, aud (string or array) |
| `src/pkce.go` | `NewCodeVerifier`, `CodeChallengeS256` (checked against the RFC 7636 test vector), `VerifyPKCE` |
| `src/zanzibar.go` | A relationship-based authorizer: tuples, union rewrites (`This`, computed usersets, tuple-to-userset), nested + cyclic groups |

## Concepts
JWS compact serialization · base64url without padding · `alg: none` and RS256→HS256 key confusion · JWKS + `kid`
rotation · NumericDate and clock skew · audience restriction (RFC 8707 resource indicators in MCP) · PKCE S256 ·
constant-time comparison · ReBAC vs RBAC vs ABAC · Zanzibar (Google, 2019), SpiceDB/OpenFGA · userset rewrites ·
graph search with memoization

<details><summary>Hint 1 — JWT order of checks</summary>

Split into 3 parts → decode header → look up kid → compare header alg with **key.Alg** → verify the signature over
the ORIGINAL base64 text `parts[0]+"."+parts[1]` → only then trust the claims. Decode exp/nbf as `*int64` so a missing
exp is detectable. aud: try `string`, then `[]string`.
</details>

<details><summary>Hint 2 — PKCE</summary>

`base64.RawURLEncoding`, `sha256.Sum256`, `crypto/subtle.ConstantTimeCompare`. A regexp is fine for the verifier's charset.
</details>

<details><summary>Hint 3 — Check</summary>

Recursive DFS over (object, relation): the direct subjects (a userset subject `group:eng#member` recurses), then
each computed relation on the same object, then for each TTU the objects in `tupleset` and `computed` on them.
One `visited` set per Check fixes cycles AND diamonds. Why is returning `false` for an already-visited node safe
here? (Everything is a union: any `true` anywhere on the path already makes the root `true`.)
</details>

## Interview drill
1. Walk through validating an access token at a resource server. What if the IdP rotates its signing key?
2. Explain the RS256→HS256 confusion attack in one minute. Which libraries were vulnerable, and why?
3. PKCE: which attack does it stop? Why do public clients (SPAs, CLIs, MCP clients) need it?
4. JWT vs opaque tokens + introspection: revocation, size, privacy, latency.
5. Model "a doc's viewers are its editors plus viewers of its folder" in RBAC. Then in Zanzibar. Which scales better?
6. What's the "new enemy" problem in Zanzibar, and how do zookies solve it?

## Stretch
- Fetch and cache a JWKS by URL with `kid`-miss refresh (rate-limited).
- Add intersection and exclusion rewrites (`viewer AND NOT blocked`). Is memoizing `false` still safe?
- `Expand(object, relation)` returning the userset tree, which is useful for "who can see this?" UIs.
- ES256 (`crypto/ecdsa`): note the JOSE signature is r||s, not ASN.1 DER.
