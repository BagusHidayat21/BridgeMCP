package oauthserver

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"bridgemcp/internal/config"
)

var (
	pkceVerifierRE = regexp.MustCompile(`^[A-Za-z0-9\-._~]{43,128}$`)
	customSchemeRE = regexp.MustCompile(`^[a-z][a-z0-9+.-]*$`)
	blockedSchemes = map[string]bool{
		"http":       true,
		"https":      true,
		"javascript": true,
		"data":       true,
		"vbscript":   true,
		"file":       true,
		"blob":       true,
		"about":      true,
	}
)

func sha256Hex(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func constantTimeEqualSHA256(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	h1 := sha256.Sum256([]byte(a))
	h2 := sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(h1[:], h2[:]) == 1
}

func isLoopbackHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	return h == "127.0.0.1" || h == "localhost" || h == "::1"
}

func numericClaimInt64(claims map[string]any, key string) int64 {
	switch v := claims[key].(type) {
	case float64:
		return int64(v)
	case int64:
		return v
	default:
		return 0
	}
}

func trimSlash(u string) string {
	return strings.TrimRight(u, "/")
}

// ValidateRedirectURI enforces strict redirect URI rules (HTTPS, HTTP loopback only, or native custom scheme).
func ValidateRedirectURI(raw string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || len(trimmed) > 512 || strings.ContainsRune(trimmed, '\x00') {
		return errors.New("redirect_uri is empty or too long")
	}
	if strings.Contains(trimmed, "#") {
		return errors.New("redirect_uri must not contain a fragment")
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Scheme == "" {
		return errors.New("redirect_uri must be an absolute URI")
	}
	if u.User != nil {
		return errors.New("redirect_uri must not contain userinfo")
	}
	scheme := strings.ToLower(u.Scheme)
	switch scheme {
	case "https":
		if u.Host == "" {
			return errors.New("https redirect_uri requires a host")
		}
		return nil
	case "http":
		if !isLoopbackHost(u.Hostname()) {
			return errors.New("http redirect_uri is only allowed for loopback hosts (127.0.0.1, ::1, localhost)")
		}
		return nil
	default:
		if blockedSchemes[scheme] || !customSchemeRE.MatchString(scheme) {
			return fmt.Errorf("unsupported redirect_uri scheme: %s", scheme)
		}
		return nil
	}
}

// MatchesRegisteredRedirectURI checks exact match or RFC 8252 §7.3 loopback port flexibility.
func MatchesRegisteredRedirectURI(registered []string, requested string) bool {
	if slices.Contains(registered, requested) {
		return true
	}
	reqU, err := url.Parse(requested)
	if err != nil || strings.ToLower(reqU.Scheme) != "http" || !isLoopbackHost(reqU.Hostname()) {
		return false
	}
	for _, reg := range registered {
		regU, err := url.Parse(reg)
		if err != nil || strings.ToLower(regU.Scheme) != "http" {
			continue
		}
		if strings.EqualFold(regU.Hostname(), reqU.Hostname()) &&
			regU.Path == reqU.Path &&
			regU.RawQuery == reqU.RawQuery &&
			regU.Fragment == "" && reqU.Fragment == "" {
			return true
		}
	}
	return false
}

// VerifyPKCES256 validates an RFC 7636 S256 code_verifier against code_challenge.
func VerifyPKCES256(verifier, challenge string) bool {
	if !pkceVerifierRE.MatchString(verifier) || challenge == "" {
		return false
	}
	sum := sha256.Sum256([]byte(verifier))
	computed := base64.RawURLEncoding.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare([]byte(computed), []byte(challenge)) == 1
}

// VerifyOwnerSecret validates the owner passphrase (or falls back to the BridgeMCP Bearer token).
func VerifyOwnerSecret(candidate string, snap config.Snapshot) bool {
	trimmed := strings.TrimSpace(candidate)
	if trimmed == "" {
		return false
	}
	if snap.OAuth.OwnerSecret != "" {
		return constantTimeEqualSHA256(trimmed, snap.OAuth.OwnerSecret)
	}
	return constantTimeEqualSHA256(trimmed, snap.AuthToken)
}

func appendQueryParams(baseURI string, params map[string]string) string {
	u, err := url.Parse(baseURI)
	if err != nil {
		return baseURI
	}
	q := u.Query()
	for k, v := range params {
		if v != "" {
			q.Set(k, v)
		}
	}
	u.RawQuery = q.Encode()
	return u.String()
}

func (s *Server) normalizeRequestedScopes(raw string, snap config.Snapshot) []string {
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ' ' || r == ',' || r == '\t' || r == '\n'
	})
	seen := make(map[string]bool)
	out := make([]string, 0)
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f != "" && !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	if len(out) == 0 {
		if len(snap.OAuth.RequiredScopes) > 0 {
			out = append(out, snap.OAuth.RequiredScopes...)
		} else {
			out = append(out, defaultScope)
		}
	}
	return out
}
