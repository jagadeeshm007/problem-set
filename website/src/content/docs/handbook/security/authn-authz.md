---
title: "Authentication and authorisation: passwords, OAuth 2.1, OIDC, JWTs and access models"
description: "What every engineer should know about identity: modern password rules (NIST SP 800-63B rev. 4), MFA, sessions vs tokens, OAuth 2.1 and OpenID Connect, JWT pitfalls, and RBAC, ABAC and relationship-based authorisation."
lastReviewed: "2026-12-03"
sidebar:
  order: 3
  label: "Authn & authz"
---

**TL;DR** — **Authentication** proves who someone is; **authorisation** decides what they may do. Use proven protocols
and libraries for the first, and design the second deliberately: authorisation bugs are the most common serious
vulnerability in web apps and APIs.

## Passwords, the modern way
NIST's SP 800-63B (revision 4) changed a lot of old advice. Highlights for password verifiers:
- Single-factor passwords at least **15 characters**; allow at least **64**.
- **No composition rules** (no "must contain a symbol").
- **No periodic forced changes**; force a change only on evidence of compromise.
- Check against **blocklists** of common and breached passwords.
- **No security questions.**
Store passwords with a slow, salted password hash (Argon2id, scrypt or bcrypt), and prefer passkeys/MFA where possible.

## Sessions vs tokens
- **Server sessions** (random ID in a secure, HttpOnly cookie): easy to revoke, simple, great for web apps.
- **Self-contained tokens** (JWTs): verifiable without a lookup, good between services; hard to revoke before expiry, so
  keep them short-lived.

## OAuth 2.1 and OpenID Connect
- **OAuth** delegates *access*: an app gets a token to call an API on a user's behalf. OAuth 2.1 consolidates best
  practice: **authorization code flow with PKCE** for all clients, no implicit flow, exact redirect URI matching.
- **OpenID Connect** adds *authentication* on top: an ID token that says who the user is. Use it for "Sign in with…" and SSO.
- Bind tokens to their **audience** (the API they're for) and validate that audience on the API side.

## JWT pitfalls
Verify the signature with an algorithm **fixed by the server** (never trust the token's `alg` header: the "none" and
RS256→HS256 confusion attacks), check `exp`, `nbf`, `iss` and `aud`, look keys up by `kid` from a trusted JWKS, and don't
put secrets in the payload (it's only encoded, not encrypted).

## Authorisation models
| Model | Idea | Fits |
|---|---|---|
| **RBAC** | Permissions attached to roles; users get roles | Most business apps |
| **ABAC** | Rules over attributes of user, resource and context | Fine-grained policies (region, time, sensitivity) |
| **ReBAC** | Permissions from relationships (owner of folder ⇒ viewer of its docs) | Sharing models like Google Drive; Zanzibar-style systems |
Whatever the model: **deny by default**, enforce on the server for every request and object, and test the negative cases.

## Interview questions
1. Why did NIST stop recommending periodic password changes?
2. Walk through the OAuth authorization code flow with PKCE. What does PKCE protect against?
3. How would you model "editors of a folder can edit every document in it"?

## Practice in this repo
- JWT verification, PKCE (RFC 7636 test vector) and a Zanzibar-style authoriser: [Go 26](/problem-set/problems/go/problem-26/).
- OAuth 2.1 client with PKCE, resource indicators and step-up: [GenAI 17](/problem-set/problems/genai/problem-17/).

## Sources
- NIST, [SP 800-63B (revision 4): Authentication and Authenticator Management](https://pages.nist.gov/800-63-4/sp800-63b.html).
- [OAuth 2.1 draft](https://oauth.net/2.1/) and [OpenID Connect](https://openid.net/developers/how-connect-works/).
- Google, *Zanzibar: Google's Consistent, Global Authorization System* (USENIX ATC 2019).
