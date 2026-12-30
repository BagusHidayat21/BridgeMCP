package security

import (
	"context"
	"encoding/base64"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"bridgemcp/internal/config"
)

// OAuthVerifyResult describes the outcome of verifying an OAuth 2.1 access token.
type OAuthVerifyResult struct {
	OK          bool
	Status      int
	ErrCode     string
	Description string
	Claims      map[string]any
}

// LocalVerifierFunc verifies tokens issued by the built-in OAuth 2.1 server.
type LocalVerifierFunc func(token string, oauth config.OAuthConfig, expectedIssuer, expectedResourceURL string) OAuthVerifyResult

// OAuthVerifier verifies OAuth 2.1 JWT access tokens against the built-in server or external JWKS / OIDC discovery.
type OAuthVerifier struct {
	mu               sync.Mutex
	client           *http.Client
	cache            *cachedJWKS
	lastForceRefresh time.Time
	localVerifier    LocalVerifierFunc
}

func NewOAuthVerifier() *OAuthVerifier {
	return &OAuthVerifier{
		client: &http.Client{Timeout: 5 * time.Second},
	}
}

// SetLocalVerifier registers the in-process verifier used when oauth.Provider == builtin.
func (v *OAuthVerifier) SetLocalVerifier(fn LocalVerifierFunc) {
	v.mu.Lock()
	v.localVerifier = fn
	v.mu.Unlock()
}

func (v *OAuthVerifier) ClearCache() {
	v.mu.Lock()
	v.cache = nil
	v.lastForceRefresh = time.Time{}
	v.mu.Unlock()
}

func extractScopes(claims map[string]any) map[string]bool {
	out := make(map[string]bool)
	if s, ok := claims["scope"].(string); ok {
		for _, tok := range strings.Fields(s) {
			out[tok] = true
		}
	}
	switch scp := claims["scp"].(type) {
	case string:
		for _, tok := range strings.Fields(scp) {
			out[tok] = true
		}
	case []any:
		for _, item := range scp {
			if tok, ok := item.(string); ok && tok != "" {
				out[tok] = true
			}
		}
	}
	return out
}

func numericClaim(claims map[string]any, key string) (int64, bool) {
	v, ok := claims[key]
	if !ok {
		return 0, false
	}
	switch n := v.(type) {
	case float64:
		return int64(n), true
	case int64:
		return n, true
	default:
		return 0, false
	}
}

// VerifyAccessToken validates JWT signature, temporal claims, issuer, audience, and scopes.
func (v *OAuthVerifier) VerifyAccessToken(ctx context.Context, token string, oauth config.OAuthConfig, expectedResourceURL string) OAuthVerifyResult {
	return v.VerifyAccessTokenWithIssuer(ctx, token, oauth, oauth.Issuer, expectedResourceURL)
}

// VerifyAccessTokenWithIssuer validates a token against either the built-in server or an external JWKS provider.
func (v *OAuthVerifier) VerifyAccessTokenWithIssuer(ctx context.Context, token string, oauth config.OAuthConfig, expectedIssuer, expectedResourceURL string) OAuthVerifyResult {
	if oauth.Provider == config.OAuthProviderBuiltin {
		v.mu.Lock()
		fn := v.localVerifier
		v.mu.Unlock()
		if fn == nil {
			return OAuthVerifyResult{Status: http.StatusUnauthorized, ErrCode: "invalid_token", Description: "Built-in OAuth verifier is not initialized"}
		}
		return fn(token, oauth, expectedIssuer, expectedResourceURL)
	}
	if !LooksLikeJWT(token) {
		return OAuthVerifyResult{Status: http.StatusUnauthorized, ErrCode: "invalid_token", Description: "Token is not a valid JWT"}
	}
	parts := strings.Split(token, ".")
	var hdr jwtHeader
	var claims map[string]any
	if err := decodeBase64URLJSON(parts[0], &hdr); err != nil {
		return OAuthVerifyResult{Status: http.StatusUnauthorized, ErrCode: "invalid_token", Description: "Malformed JWT header"}
	}
	if err := decodeBase64URLJSON(parts[1], &claims); err != nil {
		return OAuthVerifyResult{Status: http.StatusUnauthorized, ErrCode: "invalid_token", Description: "Malformed JWT payload"}
	}
	if _, ok := supportedAlgs[hdr.Alg]; !ok {
		return OAuthVerifyResult{Status: http.StatusUnauthorized, ErrCode: "invalid_token", Description: "Unsupported JWT algorithm: " + hdr.Alg}
	}

	keys, err := v.getKeys(ctx, oauth, false)
	if err != nil {
		return OAuthVerifyResult{Status: http.StatusUnauthorized, ErrCode: "invalid_token", Description: err.Error()}
	}
	candidates := selectCandidateKeys(keys, hdr)
	if len(candidates) == 0 && hdr.Kid != "" {
		if refreshed, err := v.getKeys(ctx, oauth, true); err == nil {
			candidates = selectCandidateKeys(refreshed, hdr)
		}
	}
	if len(candidates) == 0 {
		return OAuthVerifyResult{Status: http.StatusUnauthorized, ErrCode: "invalid_token", Description: "No matching signing key found in JWKS"}
	}

	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return OAuthVerifyResult{Status: http.StatusUnauthorized, ErrCode: "invalid_token", Description: "Malformed JWT signature"}
	}
	signingInput := parts[0] + "." + parts[1]
	sigValid := false
	for _, jwk := range candidates {
		pub, err := parseJWKPublicKey(jwk)
		if err != nil {
			continue
		}
		if verifyJWTSignature(hdr.Alg, signingInput, sig, pub) {
			sigValid = true
			break
		}
	}
	if !sigValid {
		return OAuthVerifyResult{Status: http.StatusUnauthorized, ErrCode: "invalid_token", Description: "Invalid JWT signature"}
	}

	nowSec := time.Now().Unix()
	exp, hasExp := numericClaim(claims, "exp")
	if !hasExp {
		return OAuthVerifyResult{Status: http.StatusUnauthorized, ErrCode: "invalid_token", Description: "JWT missing required exp claim"}
	}
	if exp+oauth.ClockSkewSec < nowSec {
		return OAuthVerifyResult{Status: http.StatusUnauthorized, ErrCode: "invalid_token", Description: "JWT has expired"}
	}
	if nbf, hasNbf := numericClaim(claims, "nbf"); hasNbf && nbf-oauth.ClockSkewSec > nowSec {
		return OAuthVerifyResult{Status: http.StatusUnauthorized, ErrCode: "invalid_token", Description: "JWT is not yet valid"}
	}

	if expectedIssuer != "" {
		tokenIss, _ := claims["iss"].(string)
		if trimSlash(tokenIss) != trimSlash(expectedIssuer) {
			return OAuthVerifyResult{Status: http.StatusUnauthorized, ErrCode: "invalid_token", Description: "JWT issuer mismatch"}
		}
	}

	expectedAud := oauth.Audience
	if expectedAud == "" {
		expectedAud = expectedResourceURL
	}
	if expectedAud != "" {
		normExpected := trimSlash(expectedAud)
		var audList []string
		switch a := claims["aud"].(type) {
		case string:
			audList = []string{trimSlash(a)}
		case []any:
			for _, item := range a {
				if s, ok := item.(string); ok {
					audList = append(audList, trimSlash(s))
				}
			}
		}
		if !slices.Contains(audList, normExpected) {
			return OAuthVerifyResult{Status: http.StatusUnauthorized, ErrCode: "invalid_token", Description: "JWT audience mismatch"}
		}
	}

	if len(oauth.RequiredScopes) > 0 {
		tokenScopes := extractScopes(claims)
		var missing []string
		for _, req := range oauth.RequiredScopes {
			if !tokenScopes[req] {
				missing = append(missing, req)
			}
		}
		if len(missing) > 0 {
			return OAuthVerifyResult{
				Status:      http.StatusForbidden,
				ErrCode:     "insufficient_scope",
				Description: "Missing required scope(s): " + strings.Join(missing, " "),
			}
		}
	}

	return OAuthVerifyResult{OK: true, Claims: claims}
}
