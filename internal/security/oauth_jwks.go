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
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"

	"bridgemcp/internal/config"
)

const (
	minForceRefreshInterval = 10 * time.Second
	maxJWKSBodyBytes        = 1 << 20 // 1 MiB
)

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
		decodeErr := json.NewDecoder(io.LimitReader(resp.Body, maxJWKSBodyBytes)).Decode(&doc)
		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusOK && decodeErr == nil {
			if parsed, err := url.Parse(doc.JwksURI); err == nil && parsed.Host != "" && (parsed.Scheme == "https" || parsed.Scheme == "http") {
				return doc.JwksURI, nil
			}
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
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxJWKSBodyBytes)).Decode(&payload); err != nil {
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
