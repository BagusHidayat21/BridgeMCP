package security

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rsa"
	_ "crypto/sha256"
	_ "crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"bridgemcp/internal/config"
)

const minForceRefreshInterval = 10 * time.Second

// OAuthVerifyResult describes the outcome of verifying an OAuth 2.1 access token.
type OAuthVerifyResult struct {
	OK          bool
	Status      int
	ErrCode     string
	Description string
	Claims      map[string]any
}

type jwtHeader struct {
	Alg string `json:"alg"`
	Kid string `json:"kid"`
	Typ string `json:"typ"`
}

type jwkEntry struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	Use string `json:"use"`
	Alg string `json:"alg"`
	N   string `json:"n"`
	E   string `json:"e"`
	Crv string `json:"crv"`
	X   string `json:"x"`
	Y   string `json:"y"`
}

type jwksPayload struct {
	Keys []jwkEntry `json:"keys"`
}

type cachedJWKS struct {
	uri       string
	fetchedAt time.Time
	keys      []jwkEntry
}

var supportedAlgs = map[string]struct {
	hash  crypto.Hash
	pss   bool
	ecdsa bool
	eddsa bool
	salt  int
}{
	"RS256": {hash: crypto.SHA256},
	"RS384": {hash: crypto.SHA384},
	"RS512": {hash: crypto.SHA512},
	"PS256": {hash: crypto.SHA256, pss: true, salt: 32},
	"PS384": {hash: crypto.SHA384, pss: true, salt: 48},
	"PS512": {hash: crypto.SHA512, pss: true, salt: 64},
	"ES256": {hash: crypto.SHA256, ecdsa: true},
	"ES384": {hash: crypto.SHA384, ecdsa: true},
	"ES512": {hash: crypto.SHA512, ecdsa: true},
	"EdDSA": {eddsa: true},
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

func decodeBase64URLJSON(segment string, dst any) error {
	raw, err := base64.RawURLEncoding.DecodeString(segment)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, dst)
}

func trimSlash(u string) string {
	return strings.TrimRight(u, "/")
}

func (v *OAuthVerifier) resolveJWKSURI(ctx context.Context, oauth config.OAuthConfig) (string, error) {
	if oauth.JwksURI != "" {
		return oauth.JwksURI, nil
	}
	if oauth.Issuer == "" {
		return "", errors.New("OAuth issuer or JWKS URI is not configured")
	}
	base := trimSlash(oauth.Issuer)
	discovery := []string{
		base + "/.well-known/oauth-authorization-server",
		base + "/.well-known/openid-configuration",
	}
	for _, u := range discovery {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			continue
		}
		req.Header.Set("Accept", "application/json")
		resp, err := v.client.Do(req)
		if err != nil {
			continue
		}
		var doc struct {
			JwksURI string `json:"jwks_uri"`
		}
		decodeErr := json.NewDecoder(resp.Body).Decode(&doc)
		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusOK && decodeErr == nil && strings.HasPrefix(doc.JwksURI, "http") {
			return doc.JwksURI, nil
		}
	}
	return base + "/.well-known/jwks.json", nil
}

func (v *OAuthVerifier) getKeys(ctx context.Context, oauth config.OAuthConfig, force bool) ([]jwkEntry, error) {
	now := time.Now()
	ttl := time.Duration(oauth.JwksCacheTTLMs) * time.Millisecond
	if ttl < 10*time.Second {
		ttl = 5 * time.Minute
	}

	v.mu.Lock()
	expectedURI := oauth.JwksURI
	if expectedURI == "" && v.cache != nil {
		expectedURI = v.cache.uri
	}
	if !force && v.cache != nil && (expectedURI == "" || v.cache.uri == expectedURI) && now.Sub(v.cache.fetchedAt) < ttl {
		keys := v.cache.keys
		v.mu.Unlock()
		return keys, nil
	}
	if force && !v.lastForceRefresh.IsZero() && now.Sub(v.lastForceRefresh) < minForceRefreshInterval {
		var keys []jwkEntry
		if v.cache != nil {
			keys = v.cache.keys
		}
		v.mu.Unlock()
		return keys, nil
	}
	if force {
		v.lastForceRefresh = now
	}
	v.mu.Unlock()

	jwksURI, err := v.resolveJWKSURI(ctx, oauth)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, jwksURI, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := v.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("failed to fetch JWKS (%d)", resp.StatusCode)
	}
	var payload jwksPayload
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("invalid JWKS payload: %w", err)
	}

	v.mu.Lock()
	v.cache = &cachedJWKS{uri: jwksURI, fetchedAt: now, keys: payload.Keys}
	v.mu.Unlock()
	return payload.Keys, nil
}

func selectCandidateKeys(keys []jwkEntry, hdr jwtHeader) []jwkEntry {
	out := make([]jwkEntry, 0, len(keys))
	for _, k := range keys {
		if k.Use != "" && k.Use != "sig" {
			continue
		}
		if hdr.Kid != "" && k.Kid != "" && k.Kid != hdr.Kid {
			continue
		}
		if hdr.Alg != "" && k.Alg != "" && k.Alg != hdr.Alg {
			continue
		}
		out = append(out, k)
	}
	return out
}

func parseJWKPublicKey(jwk jwkEntry) (crypto.PublicKey, error) {
	switch jwk.Kty {
	case "RSA":
		nb, err := base64.RawURLEncoding.DecodeString(jwk.N)
		if err != nil {
			return nil, err
		}
		eb, err := base64.RawURLEncoding.DecodeString(jwk.E)
		if err != nil {
			return nil, err
		}
		e := 0
		for _, b := range eb {
			e = e<<8 + int(b)
		}
		if e < 3 {
			return nil, errors.New("invalid RSA exponent")
		}
		return &rsa.PublicKey{N: new(big.Int).SetBytes(nb), E: e}, nil

	case "EC":
		var curve elliptic.Curve
		switch jwk.Crv {
		case "P-256":
			curve = elliptic.P256()
		case "P-384":
			curve = elliptic.P384()
		case "P-521":
			curve = elliptic.P521()
		default:
			return nil, fmt.Errorf("unsupported EC curve: %s", jwk.Crv)
		}
		xb, err := base64.RawURLEncoding.DecodeString(jwk.X)
		if err != nil {
			return nil, err
		}
		yb, err := base64.RawURLEncoding.DecodeString(jwk.Y)
		if err != nil {
			return nil, err
		}
		return &ecdsa.PublicKey{
			Curve: curve,
			X:     new(big.Int).SetBytes(xb),
			Y:     new(big.Int).SetBytes(yb),
		}, nil

	case "OKP":
		if jwk.Crv != "Ed25519" {
			return nil, fmt.Errorf("unsupported OKP curve: %s", jwk.Crv)
		}
		xb, err := base64.RawURLEncoding.DecodeString(jwk.X)
		if err != nil || len(xb) != ed25519.PublicKeySize {
			return nil, errors.New("invalid Ed25519 public key")
		}
		return ed25519.PublicKey(xb), nil

	default:
		return nil, fmt.Errorf("unsupported JWK key type: %s", jwk.Kty)
	}
}

func verifyJWTSignature(alg, signingInput string, sig []byte, pub crypto.PublicKey) bool {
	spec, ok := supportedAlgs[alg]
	if !ok {
		return false
	}
	msg := []byte(signingInput)
	if spec.eddsa {
		ek, ok := pub.(ed25519.PublicKey)
		return ok && ed25519.Verify(ek, msg, sig)
	}

	h := spec.hash.New()
	_, _ = h.Write(msg)
	digest := h.Sum(nil)

	if spec.ecdsa {
		ek, ok := pub.(*ecdsa.PublicKey)
		if !ok {
			return false
		}
		byteSize := (ek.Curve.Params().BitSize + 7) / 8
		if len(sig) != 2*byteSize {
			return false
		}
		r := new(big.Int).SetBytes(sig[:byteSize])
		s := new(big.Int).SetBytes(sig[byteSize:])
		return ecdsa.Verify(ek, digest, r, s)
	}

	rk, ok := pub.(*rsa.PublicKey)
	if !ok {
		return false
	}
	if spec.pss {
		return rsa.VerifyPSS(rk, spec.hash, digest, sig, &rsa.PSSOptions{SaltLength: spec.salt}) == nil
	}
	return rsa.VerifyPKCS1v15(rk, spec.hash, digest, sig) == nil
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

// ResolveRequestOrigin derives the public scheme://host honoring reverse-proxy headers.
func ResolveRequestOrigin(r *http.Request, boundPort int) string {
	host := strings.TrimSpace(r.Host)
	if host == "" {
		host = fmt.Sprintf("127.0.0.1:%d", boundPort)
	}
	proto := "http"
	xfp := strings.ToLower(strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-Proto"), ",")[0]))
	if r.TLS != nil || xfp == "https" || r.Header.Get("CF-Connecting-IP") != "" {
		proto = "https"
	}
	return proto + "://" + host
}

// ResolveIssuer returns the configured issuer URL or the request origin for the built-in OAuth 2.1 server.
func ResolveIssuer(snap config.Snapshot, r *http.Request, boundPort int) string {
	if snap.OAuth.Issuer != "" {
		return trimSlash(snap.OAuth.Issuer)
	}
	if snap.OAuth.Provider == config.OAuthProviderBuiltin {
		return ResolveRequestOrigin(r, boundPort)
	}
	return ""
}

// ResolveResourceURL returns the configured resource URL or request-derived /mcp URL.
func ResolveResourceURL(snap config.Snapshot, r *http.Request, boundPort int) string {
	if snap.OAuth.ResourceURL != "" {
		return trimSlash(snap.OAuth.ResourceURL)
	}
	return ResolveRequestOrigin(r, boundPort) + "/mcp"
}

// ResolveMetadataURL returns the RFC 9728 metadata URL for the request.
func ResolveMetadataURL(r *http.Request, boundPort int) string {
	return ResolveRequestOrigin(r, boundPort) + "/.well-known/oauth-protected-resource"
}

// BuildProtectedResourceMetadata builds the RFC 9728 metadata JSON document.
func BuildProtectedResourceMetadata(snap config.Snapshot, r *http.Request, boundPort int) map[string]any {
	authServers := make([]string, 0)
	if iss := ResolveIssuer(snap, r, boundPort); iss != "" {
		authServers = append(authServers, iss)
	}
	meta := map[string]any{
		"resource":                 ResolveResourceURL(snap, r, boundPort),
		"authorization_servers":    authServers,
		"bearer_methods_supported": []string{"header"},
		"resource_name":            "BridgeMCP",
	}
	if len(snap.OAuth.RequiredScopes) > 0 {
		scopes := make([]string, len(snap.OAuth.RequiredScopes))
		copy(scopes, snap.OAuth.RequiredScopes)
		meta["scopes_supported"] = scopes
	} else if snap.OAuth.Provider == config.OAuthProviderBuiltin {
		meta["scopes_supported"] = []string{"mcp:tools"}
	}
	return meta
}

// BuildWWWAuthenticate formats the Bearer WWW-Authenticate header with RFC 9728 metadata hint.
func BuildWWWAuthenticate(metadataURL, errCode, desc, scope string) string {
	parts := []string{
		`realm="bridgemcp"`,
		fmt.Sprintf(`resource_metadata="%s"`, metadataURL),
	}
	if errCode != "" {
		parts = append(parts, fmt.Sprintf(`error="%s"`, errCode))
	}
	if desc != "" {
		safe := strings.NewReplacer(`"`, "", `\`, "").Replace(desc)
		parts = append(parts, fmt.Sprintf(`error_description="%s"`, safe))
	}
	if scope != "" {
		parts = append(parts, fmt.Sprintf(`scope="%s"`, scope))
	}
	return "Bearer " + strings.Join(parts, ", ")
}
