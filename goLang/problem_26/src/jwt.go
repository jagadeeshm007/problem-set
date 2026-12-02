// Package auth: the parts of OAuth 2.1 / OIDC you must get right as a resource server and as a client,
// plus a Zanzibar-style authorizer. Stdlib only, so you see every byte.
package auth

import (
	"crypto/rsa"
	"errors"
	"time"
)

var (
	ErrMalformed     = errors.New("jwt: malformed")
	ErrAlg           = errors.New("jwt: algorithm not allowed for this key")
	ErrUnknownKey    = errors.New("jwt: unknown key id")
	ErrSignature     = errors.New("jwt: bad signature")
	ErrExpired       = errors.New("jwt: expired")
	ErrNotYetValid   = errors.New("jwt: not valid yet")
	ErrInvalidClaims = errors.New("jwt: invalid claims") // wrong iss/aud, missing exp
)

// Key is one entry of the issuer's JWKS. The KEY decides the algorithm: Alg is "RS256" (RSA set) or "HS256" (Secret set).
type Key struct {
	Alg    string
	RSA    *rsa.PublicKey
	Secret []byte
}

type KeySet map[string]Key // kid → key

type VerifyOptions struct {
	Issuer   string        // required exact match of "iss"
	Audience string        // must appear in "aud" (a JSON string OR an array of strings)
	Now      time.Time     // the verification time
	Leeway   time.Duration // clock skew allowed for exp and nbf
}

type Claims struct {
	Issuer    string
	Subject   string
	Audience  []string
	ExpiresAt time.Time
	NotBefore time.Time // zero if absent
	Scope     string    // space-separated
}

// Verify checks a compact JWS (header.payload.signature, base64url without padding) and returns its claims.
// Order matters for security; at minimum:
//   - malformed structure/base64/JSON → ErrMalformed
//   - the header's kid must exist in keys (ErrUnknownKey), and the header's alg must EQUAL that key's Alg
//     (ErrAlg). Never let the token choose the algorithm: that is how "alg":"none" and RS256→HS256
//     key-confusion attacks work.
//   - signature over "header.payload" (RS256 = RSASSA-PKCS1-v1_5 + SHA-256; HS256 = HMAC-SHA256 compared in
//     constant time) → ErrSignature
//   - exp is required; Now > exp+Leeway → ErrExpired; Now < nbf-Leeway → ErrNotYetValid
//   - iss / aud mismatch → ErrInvalidClaims
//
// exp/nbf are NumericDate: seconds since the epoch.
func Verify(token string, keys KeySet, opts VerifyOptions) (Claims, error) {
	// TODO: implement
	return Claims{}, ErrMalformed
}
