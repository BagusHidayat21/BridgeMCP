package security

import (
	"crypto/sha256"
	"crypto/subtle"
	"strings"
)

// VerifyBearerToken compares the Authorization Bearer token using constant-time SHA-256 digests.
func VerifyBearerToken(authHeader, expectedToken string) bool {
	incoming := ExtractBearerToken(authHeader)
	if incoming == "" || expectedToken == "" {
		return false
	}
	h1 := sha256.Sum256([]byte(incoming))
	h2 := sha256.Sum256([]byte(expectedToken))
	return subtle.ConstantTimeCompare(h1[:], h2[:]) == 1
}

// ExtractBearerToken returns the Bearer token value or "" if absent (case-insensitive per RFC 9110).
func ExtractBearerToken(authHeader string) string {
	scheme, rest, ok := strings.Cut(strings.TrimSpace(authHeader), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(rest)
}

// MaskToken obscures a token for display in UI/notifications.
func MaskToken(token string) string {
	if token == "" {
		return "(not set)"
	}
	if len(token) <= 8 {
		return "••••••••"
	}
	return token[:4] + "••••••••••••" + token[len(token)-4:]
}

// LooksLikeJWT returns true when token has three non-empty dot-separated parts.
func LooksLikeJWT(token string) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return false
	}
	return parts[0] != "" && parts[1] != "" && parts[2] != ""
}
