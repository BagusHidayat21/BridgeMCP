package security

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bridgemcp/internal/config"
)

func TestResolveSafePathAndDenylist(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()

	if _, err := ResolveSafePath("hello.txt", []string{root}, root); err != nil {
		t.Fatalf("expected valid relative path, got %v", err)
	}
	if _, err := ResolveSafePath("../escape.txt", []string{root}, root); err == nil {
		t.Fatalf("expected traversal to be blocked")
	}
	if _, err := ResolveSafePath(".env", []string{root}, root); err == nil {
		t.Fatalf("expected .env to be blocked")
	}
	if _, err := ResolveSafePath("certs/server.pem", []string{root}, root); err == nil {
		t.Fatalf("expected .pem to be blocked")
	}
	if _, err := ResolveSafePath(".mcp-oauth/signing.key", []string{root}, root); err == nil {
		t.Fatalf("expected .mcp-oauth/signing.key to be blocked")
	}
	if _, err := ResolveSafePath(".mcp-oauth/state.json", []string{root}, root); err == nil {
		t.Fatalf("expected .mcp-oauth/state.json to be blocked")
	}

	secretFile := filepath.Join(outside, "secret.txt")
	_ = os.WriteFile(secretFile, []byte("no"), 0o600)
	linkPath := filepath.Join(root, "link.txt")
	if err := os.Symlink(secretFile, linkPath); err == nil {
		if _, err := ResolveSafePath("link.txt", []string{root}, root); err == nil {
			t.Fatalf("expected symlink escape to be blocked")
		}
	}
}

func TestRedactSecretsAndExecGuard(t *testing.T) {
	hex64 := strings.Repeat("a1b2c3d4", 8)
	raw := "ghp_1234567890abcdefghij bmcp_cli_0123456789abcdef0123456789abcdef " + hex64 + " postgres://user:pass@localhost/db Bearer abcdefghijklmnopqrstuvwxyz123456"
	red := RedactSecrets(raw)
	if strings.Contains(red, "ghp_") || strings.Contains(red, "bmcp_cli_") || strings.Contains(red, hex64) || strings.Contains(red, ":pass@") || strings.Contains(red, "abcdefghijklmnopqrstuvwxyz") {
		t.Fatalf("secrets were not redacted: %s", red)
	}
	if _, err := SafeRunCommand(context.Background(), "sh", []string{"-c", "echo hi"}, t.TempDir(), 5000); err == nil {
		t.Fatalf("expected unallowed binary to fail")
	}
	if _, err := SafeRunCommand(context.Background(), "git", []string{"-c", "core.pager=cat", "status"}, t.TempDir(), 5000); err == nil {
		t.Fatalf("expected git -c to be blocked")
	}
	if _, err := SafeRunCommand(context.Background(), "node", []string{"-e", "process.exit(0)"}, t.TempDir(), 5000); err == nil {
		t.Fatalf("expected node -e to be blocked")
	}
}

func TestLoopbackAndCSRFGuards(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:3847/", nil)
	r.RemoteAddr = "127.0.0.1:54321"
	r.Host = "127.0.0.1:3847"
	if !IsLocalLoopbackRequest(r, 3847) {
		t.Fatalf("expected valid loopback request")
	}
	if IsValidLocalMutation(r, 3847) {
		t.Fatalf("expected mutation without console header to fail")
	}
	r.Header.Set("X-BridgeMCP-Console", "1")
	if !IsValidLocalMutation(r, 3847) {
		t.Fatalf("expected mutation with console header to pass")
	}
	r.Header.Set("X-Forwarded-For", "1.2.3.4")
	if IsLocalLoopbackRequest(r, 3847) {
		t.Fatalf("expected forwarded request to be blocked")
	}
}

func b64JSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func TestOAuthVerifierRS256ES256EdDSA(t *testing.T) {
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	edPub, edPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	ecBytes := (ecKey.Curve.Params().BitSize + 7) / 8
	ecX := make([]byte, ecBytes)
	ecY := make([]byte, ecBytes)
	ecKey.PublicKey.X.FillBytes(ecX)
	ecKey.PublicKey.Y.FillBytes(ecY)

	jwks := jwksPayload{
		Keys: []jwkEntry{
			{
				Kty: "RSA", Kid: "rsa-1", Use: "sig", Alg: "RS256",
				N: base64.RawURLEncoding.EncodeToString(rsaKey.PublicKey.N.Bytes()),
				E: base64.RawURLEncoding.EncodeToString(big.NewInt(int64(rsaKey.PublicKey.E)).Bytes()),
			},
			{
				Kty: "EC", Kid: "ec-1", Use: "sig", Alg: "ES256", Crv: "P-256",
				X: base64.RawURLEncoding.EncodeToString(ecX),
				Y: base64.RawURLEncoding.EncodeToString(ecY),
			},
			{
				Kty: "OKP", Kid: "ed-1", Use: "sig", Alg: "EdDSA", Crv: "Ed25519",
				X: base64.RawURLEncoding.EncodeToString(edPub),
			},
		},
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(jwks)
	}))
	defer srv.Close()

	oauthCfg := config.OAuthConfig{
		Mode:           config.AuthOAuth,
		Issuer:         "https://issuer.test",
		JwksURI:        srv.URL,
		Audience:       "https://mcp.test/mcp",
		RequiredScopes: []string{"mcp:read"},
		JwksCacheTTLMs: 60000,
		ClockSkewSec:   30,
	}
	claims := map[string]any{
		"iss":   "https://issuer.test",
		"aud":   "https://mcp.test/mcp",
		"exp":   time.Now().Add(time.Minute).Unix(),
		"scope": "mcp:read other",
	}

	verifier := NewOAuthVerifier()

	// RS256
	si := b64JSON(t, jwtHeader{Alg: "RS256", Kid: "rsa-1"}) + "." + b64JSON(t, claims)
	h := sha256.Sum256([]byte(si))
	sig, err := rsa.SignPKCS1v15(rand.Reader, rsaKey, crypto.SHA256, h[:])
	if err != nil {
		t.Fatal(err)
	}
	tok := si + "." + base64.RawURLEncoding.EncodeToString(sig)
	if res := verifier.VerifyAccessToken(context.Background(), tok, oauthCfg, ""); !res.OK {
		t.Fatalf("RS256 failed: %+v", res)
	}

	// ES256
	si = b64JSON(t, jwtHeader{Alg: "ES256", Kid: "ec-1"}) + "." + b64JSON(t, claims)
	h = sha256.Sum256([]byte(si))
	rr, ss, err := ecdsa.Sign(rand.Reader, ecKey, h[:])
	if err != nil {
		t.Fatal(err)
	}
	esSig := make([]byte, 2*ecBytes)
	rr.FillBytes(esSig[:ecBytes])
	ss.FillBytes(esSig[ecBytes:])
	tok = si + "." + base64.RawURLEncoding.EncodeToString(esSig)
	if res := verifier.VerifyAccessToken(context.Background(), tok, oauthCfg, ""); !res.OK {
		t.Fatalf("ES256 failed: %+v", res)
	}

	// EdDSA
	si = b64JSON(t, jwtHeader{Alg: "EdDSA", Kid: "ed-1"}) + "." + b64JSON(t, claims)
	edSig := ed25519.Sign(edPriv, []byte(si))
	tok = si + "." + base64.RawURLEncoding.EncodeToString(edSig)
	if res := verifier.VerifyAccessToken(context.Background(), tok, oauthCfg, ""); !res.OK {
		t.Fatalf("EdDSA failed: %+v", res)
	}

	// Missing scope -> 403
	badClaims := map[string]any{
		"iss": "https://issuer.test",
		"aud": "https://mcp.test/mcp",
		"exp": time.Now().Add(time.Minute).Unix(),
	}
	si = b64JSON(t, jwtHeader{Alg: "EdDSA", Kid: "ed-1"}) + "." + b64JSON(t, badClaims)
	tok = si + "." + base64.RawURLEncoding.EncodeToString(ed25519.Sign(edPriv, []byte(si)))
	if res := verifier.VerifyAccessToken(context.Background(), tok, oauthCfg, ""); res.OK || res.Status != http.StatusForbidden {
		t.Fatalf("expected 403 insufficient_scope, got %+v", res)
	}
}
