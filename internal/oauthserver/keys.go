package oauthserver

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const p256CoordBytes = 32

// KeyManager manages a persisted ECDSA P-256 (ES256) signing keypair.
type KeyManager struct {
	mu      sync.RWMutex
	keyPath string
	priv    *ecdsa.PrivateKey
	kid     string
	xB64    string
	yB64    string
}

func NewKeyManager(dataDir string) (*KeyManager, error) {
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, fmt.Errorf("create oauth data dir: %w", err)
	}
	km := &KeyManager{
		keyPath: filepath.Join(dataDir, "signing.key"),
	}
	if err := km.loadOrGenerate(); err != nil {
		return nil, err
	}
	return km, nil
}

func (km *KeyManager) loadOrGenerate() error {
	raw, err := os.ReadFile(km.keyPath)
	if err == nil {
		block, _ := pem.Decode(raw)
		if block != nil {
			parsed, parseErr := x509.ParsePKCS8PrivateKey(block.Bytes)
			if parseErr == nil {
				if ec, ok := parsed.(*ecdsa.PrivateKey); ok && ec.Curve == elliptic.P256() {
					km.setKeyLocked(ec)
					return nil
				}
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("read oauth signing key: %w", err)
	}
	_, err = km.Rotate()
	return err
}

func computeECParams(pub *ecdsa.PublicKey) (kid, xB64, yB64 string) {
	xBuf := make([]byte, p256CoordBytes)
	yBuf := make([]byte, p256CoordBytes)
	pub.X.FillBytes(xBuf)
	pub.Y.FillBytes(yBuf)
	xB64 = base64.RawURLEncoding.EncodeToString(xBuf)
	yB64 = base64.RawURLEncoding.EncodeToString(yBuf)
	// RFC 7638 canonical JWK thumbprint JSON (lexicographical key order).
	canonical := fmt.Sprintf(`{"crv":"P-256","kty":"EC","x":"%s","y":"%s"}`, xB64, yB64)
	sum := sha256.Sum256([]byte(canonical))
	kid = base64.RawURLEncoding.EncodeToString(sum[:16])
	return kid, xB64, yB64
}

func (km *KeyManager) setKeyLocked(priv *ecdsa.PrivateKey) {
	kid, xB64, yB64 := computeECParams(&priv.PublicKey)
	km.priv = priv
	km.kid = kid
	km.xB64 = xB64
	km.yB64 = yB64
}

// Rotate generates a fresh P-256 keypair, persists it atomically with mode 0600,
// and replaces the active signing key immediately.
func (km *KeyManager) Rotate() (string, error) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return "", fmt.Errorf("generate ES256 key: %w", err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return "", fmt.Errorf("marshal PKCS8 key: %w", err)
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: der,
	})
	if err := atomicWriteFile(km.keyPath, pemBytes, 0o600); err != nil {
		return "", fmt.Errorf("persist oauth signing key: %w", err)
	}
	km.mu.Lock()
	km.setKeyLocked(priv)
	kid := km.kid
	km.mu.Unlock()
	return kid, nil
}

// KeyID returns the current active JWK kid.
func (km *KeyManager) KeyID() string {
	km.mu.RLock()
	defer km.mu.RUnlock()
	return km.kid
}

// JWKS returns the public JWKS JSON payload.
func (km *KeyManager) JWKS() map[string]any {
	km.mu.RLock()
	kid, x, y := km.kid, km.xB64, km.yB64
	km.mu.RUnlock()
	return map[string]any{
		"keys": []map[string]string{
			{
				"kty": "EC",
				"crv": "P-256",
				"use": "sig",
				"alg": "ES256",
				"kid": kid,
				"x":   x,
				"y":   y,
			},
		},
	}
}

// SignJWT signs claims as a compact ES256 JWT (typ: at+jwt).
func (km *KeyManager) SignJWT(claims map[string]any) (string, error) {
	km.mu.RLock()
	priv := km.priv
	kid := km.kid
	km.mu.RUnlock()
	if priv == nil {
		return "", errors.New("signing key not initialized")
	}

	hdrBytes, err := json.Marshal(map[string]string{
		"alg": "ES256",
		"typ": "at+jwt",
		"kid": kid,
	})
	if err != nil {
		return "", err
	}
	payloadBytes, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	signingInput := base64.RawURLEncoding.EncodeToString(hdrBytes) + "." + base64.RawURLEncoding.EncodeToString(payloadBytes)
	digest := sha256.Sum256([]byte(signingInput))
	r, s, err := ecdsa.Sign(rand.Reader, priv, digest[:])
	if err != nil {
		return "", err
	}
	sig := make([]byte, 2*p256CoordBytes)
	r.FillBytes(sig[:p256CoordBytes])
	s.FillBytes(sig[p256CoordBytes:])
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}

// VerifyJWT strictly verifies an ES256 compact JWT signed by the active key.
func (km *KeyManager) VerifyJWT(token string) (map[string]any, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return nil, errors.New("token is not a valid JWT")
	}

	hdrRaw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, errors.New("malformed JWT header")
	}
	var hdr struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if err := json.Unmarshal(hdrRaw, &hdr); err != nil {
		return nil, errors.New("malformed JWT header JSON")
	}
	if hdr.Alg != "ES256" {
		return nil, fmt.Errorf("unsupported JWT algorithm: %s", hdr.Alg)
	}

	km.mu.RLock()
	priv := km.priv
	activeKid := km.kid
	km.mu.RUnlock()
	if priv == nil {
		return nil, errors.New("signing key not initialized")
	}
	pub := &priv.PublicKey

	if hdr.Kid != "" && hdr.Kid != activeKid {
		return nil, errors.New("JWT signing key has been rotated or is unknown")
	}

	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || len(sig) != 2*p256CoordBytes {
		return nil, errors.New("malformed JWT signature")
	}

	signingInput := parts[0] + "." + parts[1]
	digest := sha256.Sum256([]byte(signingInput))
	r := new(big.Int).SetBytes(sig[:p256CoordBytes])
	s := new(big.Int).SetBytes(sig[p256CoordBytes:])
	if !ecdsa.Verify(pub, digest[:], r, s) {
		return nil, errors.New("invalid JWT signature")
	}

	payloadRaw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, errors.New("malformed JWT payload")
	}
	var claims map[string]any
	if err := json.Unmarshal(payloadRaw, &claims); err != nil {
		return nil, errors.New("malformed JWT payload JSON")
	}
	return claims, nil
}

func atomicWriteFile(target string, data []byte, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return err
	}
	var nonce [4]byte
	_, _ = rand.Read(nonce[:])
	tmp := fmt.Sprintf("%s.%d.%s.tmp", target, os.Getpid(), hex.EncodeToString(nonce[:]))
	if err := os.WriteFile(tmp, data, perm); err != nil {
		return err
	}
	if err := os.Chmod(tmp, perm); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, target); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
