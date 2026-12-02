package auth

// PKCE (RFC 7636), required by OAuth 2.1 and MCP authorization for every client.
//
// NewCodeVerifier: 32 bytes from crypto/rand, base64url without padding (43 chars).
// CodeChallengeS256: BASE64URL-NOPAD(SHA256(ASCII(verifier))).
// VerifyPKCE (what the authorization server does at the token endpoint): the verifier must be 43–128 chars
// of [A-Z a-z 0-9 - . _ ~] and its S256 challenge must equal the stored challenge (constant-time compare).

func NewCodeVerifier() string {
	// TODO: implement
	return ""
}

func CodeChallengeS256(verifier string) string {
	// TODO: implement
	return ""
}

func VerifyPKCE(verifier, storedChallenge string) bool {
	// TODO: implement
	return false
}
