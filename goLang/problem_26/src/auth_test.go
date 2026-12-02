package auth

import (
	"crypto"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

var (
	b64     = base64.RawURLEncoding
	rsaKey  *rsa.PrivateKey
	now     = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	hsKey   = []byte("a-32-byte-secret-for-hs256-tests")
	opts    = VerifyOptions{Issuer: "https://auth.example.in", Audience: "orders-api", Now: now, Leeway: 30 * time.Second}
	keysets KeySet
)

func init() {
	rsaKey, _ = rsa.GenerateKey(rand.Reader, 2048)
	keysets = KeySet{"rsa1": {Alg: "RS256", RSA: &rsaKey.PublicKey}, "hs1": {Alg: "HS256", Secret: hsKey}}
}

func enc(v any) string { b, _ := json.Marshal(v); return b64.EncodeToString(b) }

func sign(header, claims map[string]any, how string, secret []byte) string {
	in := enc(header) + "." + enc(claims)
	h := sha256.Sum256([]byte(in))
	var sig []byte
	switch how {
	case "rsa":
		sig, _ = rsa.SignPKCS1v15(rand.Reader, rsaKey, crypto.SHA256, h[:])
	case "hmac":
		m := hmac.New(sha256.New, secret)
		m.Write([]byte(in))
		sig = m.Sum(nil)
	}
	return in + "." + b64.EncodeToString(sig)
}

func claims(mod func(map[string]any)) map[string]any {
	c := map[string]any{"iss": opts.Issuer, "sub": "user:alice", "aud": "orders-api",
		"exp": now.Add(5 * time.Minute).Unix(), "iat": now.Unix(), "scope": "orders:read orders:write"}
	if mod != nil {
		mod(c)
	}
	return c
}

func TestVerifyValid(t *testing.T) {
	tok := sign(map[string]any{"alg": "RS256", "kid": "rsa1", "typ": "JWT"}, claims(nil), "rsa", nil)
	c, err := Verify(tok, keysets, opts)
	if err != nil {
		t.Fatal(err)
	}
	if c.Subject != "user:alice" || c.Issuer != opts.Issuer || len(c.Audience) != 1 || c.Audience[0] != "orders-api" ||
		!c.ExpiresAt.Equal(now.Add(5*time.Minute)) || c.Scope != "orders:read orders:write" {
		t.Fatalf("claims = %+v", c)
	}
	// HS256 with an HS key, aud as an array, nbf in the past
	tok = sign(map[string]any{"alg": "HS256", "kid": "hs1"}, claims(func(c map[string]any) {
		c["aud"] = []string{"billing", "orders-api"}
		c["nbf"] = now.Add(-time.Minute).Unix()
	}), "hmac", hsKey)
	if c, err = Verify(tok, keysets, opts); err != nil || len(c.Audience) != 2 || c.NotBefore.IsZero() {
		t.Fatalf("HS256 + aud array: %+v %v", c, err)
	}
	// expired 10s ago, but within 30s leeway
	tok = sign(map[string]any{"alg": "RS256", "kid": "rsa1"}, claims(func(c map[string]any) { c["exp"] = now.Add(-10 * time.Second).Unix() }), "rsa", nil)
	if _, err := Verify(tok, keysets, opts); err != nil {
		t.Fatalf("within leeway: %v", err)
	}
}

func TestVerifyRejects(t *testing.T) {
	pubDER, _ := x509.MarshalPKIXPublicKey(&rsaKey.PublicKey)
	pubPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER})
	rs := map[string]any{"alg": "RS256", "kid": "rsa1"}
	good := sign(rs, claims(nil), "rsa", nil)
	parts := strings.Split(good, ".")
	tampered := parts[0] + "." + enc(claims(func(c map[string]any) { c["sub"] = "user:admin" })) + "." + parts[2]

	cases := []struct {
		name string
		tok  string
		want error
	}{
		{"two parts", parts[0] + "." + parts[1], ErrMalformed},
		{"bad base64", "@@@." + parts[1] + "." + parts[2], ErrMalformed},
		{"payload not json", parts[0] + "." + b64.EncodeToString([]byte("nope")) + "." + parts[2], ErrMalformed},
		{"alg none", enc(map[string]any{"alg": "none", "kid": "rsa1"}) + "." + enc(claims(nil)) + ".", ErrAlg},
		{"RS256→HS256 key confusion", sign(map[string]any{"alg": "HS256", "kid": "rsa1"}, claims(nil), "hmac", pubPEM), ErrAlg},
		{"alg differs from the key", sign(map[string]any{"alg": "RS256", "kid": "hs1"}, claims(nil), "rsa", nil), ErrAlg},
		{"unknown kid", sign(map[string]any{"alg": "RS256", "kid": "rotated-away"}, claims(nil), "rsa", nil), ErrUnknownKey},
		{"tampered payload", tampered, ErrSignature},
		{"wrong hmac secret", sign(map[string]any{"alg": "HS256", "kid": "hs1"}, claims(nil), "hmac", []byte("guess")), ErrSignature},
		{"expired beyond leeway", sign(rs, claims(func(c map[string]any) { c["exp"] = now.Add(-31 * time.Second).Unix() }), "rsa", nil), ErrExpired},
		{"not yet valid", sign(rs, claims(func(c map[string]any) { c["nbf"] = now.Add(time.Minute).Unix() }), "rsa", nil), ErrNotYetValid},
		{"missing exp", sign(rs, claims(func(c map[string]any) { delete(c, "exp") }), "rsa", nil), ErrInvalidClaims},
		{"wrong issuer", sign(rs, claims(func(c map[string]any) { c["iss"] = "https://evil.example" }), "rsa", nil), ErrInvalidClaims},
		{"wrong audience", sign(rs, claims(func(c map[string]any) { c["aud"] = []string{"billing"} }), "rsa", nil), ErrInvalidClaims},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Verify(tc.tok, keysets, opts); !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestPKCE(t *testing.T) {
	// RFC 7636 Appendix B
	if got := CodeChallengeS256("dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"); got != "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM" {
		t.Fatalf("challenge = %q", got)
	}
	re := regexp.MustCompile(`^[A-Za-z0-9\-._~]{43,128}$`)
	v1, v2 := NewCodeVerifier(), NewCodeVerifier()
	if !re.MatchString(v1) || v1 == v2 {
		t.Fatalf("verifiers %q %q: must be 43–128 unreserved chars and random", v1, v2)
	}
	ch := CodeChallengeS256(v1)
	if !VerifyPKCE(v1, ch) {
		t.Fatal("matching verifier rejected")
	}
	if VerifyPKCE(v2, ch) || VerifyPKCE("short", CodeChallengeS256("short")) || VerifyPKCE(strings.Repeat("a", 129), CodeChallengeS256(strings.Repeat("a", 129))) {
		t.Fatal("bad verifier accepted")
	}
	bad := strings.Repeat("a", 42) + "/"
	if VerifyPKCE(bad, CodeChallengeS256(bad)) {
		t.Fatal("verifier with a reserved character accepted")
	}
}

func docsSchema() Schema {
	return Schema{
		"user":  {},
		"group": {"member": {This: true}},
		"folder": {
			"owner":  {This: true},
			"viewer": {This: true, Computed: []string{"owner"}},
		},
		"doc": {
			"parent": {This: true},
			"owner":  {This: true},
			"editor": {This: true, Computed: []string{"owner"}},
			"viewer": {This: true, Computed: []string{"editor"}, TupleToUserset: []TTU{{Tupleset: "parent", Computed: "viewer"}}},
		},
	}
}

func TestZanzibar(t *testing.T) {
	s := NewStore(docsSchema())
	s.Write(
		Tuple{"group:eng", "member", "user:alice"},
		Tuple{"group:eng", "member", "group:interns#member"},
		Tuple{"group:interns", "member", "user:ivan"},
		Tuple{"folder:plans", "viewer", "group:eng#member"},
		Tuple{"folder:plans", "owner", "user:fatima"},
		Tuple{"doc:roadmap", "parent", "folder:plans"},
		Tuple{"doc:roadmap", "owner", "user:olga"},
		Tuple{"doc:salary", "editor", "user:hr"},
		Tuple{"group:a", "member", "group:b#member"},
		Tuple{"group:b", "member", "group:a#member"},
		Tuple{"group:a", "member", "user:x"},
	)
	cases := []struct {
		obj, rel, user string
		want           bool
	}{
		{"doc:roadmap", "viewer", "user:alice", true},  // doc → parent folder → viewer group → member
		{"doc:roadmap", "viewer", "user:ivan", true},   // nested group
		{"doc:roadmap", "viewer", "user:fatima", true}, // folder owner ⇒ folder viewer ⇒ doc viewer
		{"doc:roadmap", "editor", "user:olga", true},   // owner ⇒ editor
		{"doc:roadmap", "viewer", "user:olga", true},   // owner ⇒ editor ⇒ viewer
		{"doc:roadmap", "editor", "user:alice", false},
		{"doc:roadmap", "owner", "user:fatima", false}, // permissions don't flow UP to owner
		{"doc:salary", "viewer", "user:hr", true},
		{"doc:salary", "viewer", "user:alice", false},
		{"group:b", "member", "user:x", true}, // via the cycle
		{"group:a", "member", "user:y", false},
		{"group:b", "member", "user:y", false},
	}
	for _, c := range cases {
		got, err := s.Check(c.obj, c.rel, c.user)
		if err != nil || got != c.want {
			t.Errorf("Check(%s#%s@%s) = %v, %v; want %v", c.obj, c.rel, c.user, got, err, c.want)
		}
	}
	for _, bad := range [][2]string{{"doc:roadmap", "admin"}, {"spaceship:x", "viewer"}} {
		if _, err := s.Check(bad[0], bad[1], "user:alice"); !errors.Is(err, ErrUnknownRelation) {
			t.Errorf("Check(%s#%s) err = %v, want ErrUnknownRelation", bad[0], bad[1], err)
		}
	}
}

func TestZanzibarDeepChainIsFast(t *testing.T) {
	s := NewStore(docsSchema())
	// 200 nested groups g0 ⊂ g1 ⊂ ... with a diamond at every level
	for i := range 200 {
		s.Write(Tuple{"group:g" + itoa(i+1), "member", "group:g" + itoa(i) + "#member"},
			Tuple{"group:h" + itoa(i+1), "member", "group:g" + itoa(i) + "#member"},
			Tuple{"group:g" + itoa(i+1), "member", "group:h" + itoa(i+1) + "#member"})
	}
	s.Write(Tuple{"group:g0", "member", "user:deep"})
	done := make(chan bool)
	go func() {
		ok, _ := s.Check("group:g200", "member", "user:deep")
		no, _ := s.Check("group:g200", "member", "user:nobody")
		done <- ok && !no
	}()
	select {
	case ok := <-done:
		if !ok {
			t.Fatal("wrong answer on the deep chain")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Check took >2s: memoize visited (object, relation) pairs instead of re-exploring diamonds")
	}
}

func itoa(i int) string { return strconv.Itoa(i) }
