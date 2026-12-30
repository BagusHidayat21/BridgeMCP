package config

import (
	"fmt"
	"strconv"
	"strings"
)

// RotateToken generates a new 256-bit token, persists it atomically, and notifies listeners.
func (s *Store) RotateToken() (string, error) {
	next, err := GenerateAuthToken()
	if err != nil {
		return "", err
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	s.mu.RLock()
	envPath := s.envFilePath
	s.mu.RUnlock()

	if err := PersistEnvUpdates(envPath, map[string]string{"MCP_AUTH_TOKEN": next}); err != nil {
		return "", err
	}

	s.mu.Lock()
	s.authToken = next
	s.mu.Unlock()

	s.notify()
	return next, nil
}

// UpdateOAuth validates and applies partial OAuth 2.1 updates.
func (s *Store) UpdateOAuth(patch OAuthPatch) (OAuthConfig, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	s.mu.RLock()
	nextMode := s.oauth.Mode
	nextProvider := s.oauth.Provider
	nextIssuer := s.oauth.Issuer
	nextJwksURI := s.oauth.JwksURI
	nextAudience := s.oauth.Audience
	nextResourceURL := s.oauth.ResourceURL
	nextScopes := make([]string, len(s.oauth.RequiredScopes))
	copy(nextScopes, s.oauth.RequiredScopes)
	nextAllowDCR := s.oauth.AllowDynamicRegistration
	nextAccessTTL := s.oauth.AccessTokenTTLSec
	nextRefreshTTL := s.oauth.RefreshTokenTTLSec
	nextOwnerSecret := s.oauth.OwnerSecret
	dataDir := s.oauth.DataDir
	token := s.authToken
	envPath := s.envFilePath
	s.mu.RUnlock()

	var err error
	if patch.Mode != nil {
		nextMode, err = parseAuthMode(*patch.Mode)
		if err != nil {
			return OAuthConfig{}, err
		}
	}
	if patch.Issuer != nil {
		nextIssuer, err = validateOptionalHTTPURL(*patch.Issuer, "Issuer URL")
		if err != nil {
			return OAuthConfig{}, err
		}
	}
	if patch.JwksURI != nil {
		nextJwksURI, err = validateOptionalHTTPURL(*patch.JwksURI, "JWKS URI")
		if err != nil {
			return OAuthConfig{}, err
		}
	}
	if patch.Provider != nil {
		nextProvider, err = parseOAuthProvider(*patch.Provider, nextIssuer, nextJwksURI)
		if err != nil {
			return OAuthConfig{}, err
		}
	}
	if nextProvider == "" {
		nextProvider = OAuthProviderBuiltin
	}
	if patch.ResourceURL != nil {
		nextResourceURL, err = validateOptionalHTTPURL(*patch.ResourceURL, "Resource URL")
		if err != nil {
			return OAuthConfig{}, err
		}
	}
	if patch.Audience != nil {
		nextAudience = strings.TrimSpace(*patch.Audience)
	}
	if patch.RequiredScopes != nil {
		nextScopes = parseScopes(*patch.RequiredScopes)
	}
	if patch.AllowDynamicRegistration != nil {
		nextAllowDCR = *patch.AllowDynamicRegistration
	}
	if patch.AccessTokenTTLSec != nil {
		nextAccessTTL = clampInt64(*patch.AccessTokenTTLSec, 300, 86400)
	}
	if patch.RefreshTokenTTLSec != nil {
		nextRefreshTTL = clampInt64(*patch.RefreshTokenTTLSec, 3600, 7776000)
	}
	if patch.OwnerSecret != nil {
		nextOwnerSecret = strings.TrimSpace(*patch.OwnerSecret)
	}

	if (nextMode == AuthOAuth || nextMode == AuthHybrid) && nextProvider == OAuthProviderExternal && nextIssuer == "" && nextJwksURI == "" {
		return OAuthConfig{}, fmt.Errorf("mode %q with external provider requires Issuer URL or JWKS URI", nextMode)
	}
	if (nextMode == AuthBearer || nextMode == AuthHybrid) && len(token) < 32 {
		token, err = GenerateAuthToken()
		if err != nil {
			return OAuthConfig{}, err
		}
	}

	envUpdates := map[string]string{
		"MCP_AUTH_MODE":             string(nextMode),
		"MCP_AUTH_TOKEN":            token,
		"MCP_OAUTH_PROVIDER":        string(nextProvider),
		"MCP_OAUTH_ISSUER":          nextIssuer,
		"MCP_OAUTH_JWKS_URI":        nextJwksURI,
		"MCP_OAUTH_AUDIENCE":        nextAudience,
		"MCP_OAUTH_RESOURCE_URL":    nextResourceURL,
		"MCP_OAUTH_SCOPES":          strings.Join(nextScopes, ","),
		"MCP_OAUTH_ALLOW_DCR":       strconv.FormatBool(nextAllowDCR),
		"MCP_OAUTH_ACCESS_TTL_SEC":  strconv.FormatInt(nextAccessTTL, 10),
		"MCP_OAUTH_REFRESH_TTL_SEC": strconv.FormatInt(nextRefreshTTL, 10),
	}
	if patch.OwnerSecret != nil {
		envUpdates["MCP_OAUTH_OWNER_SECRET"] = nextOwnerSecret
	}
	if err := PersistEnvUpdates(envPath, envUpdates); err != nil {
		return OAuthConfig{}, err
	}

	s.mu.Lock()
	s.authToken = token
	s.oauth.Mode = nextMode
	s.oauth.Provider = nextProvider
	s.oauth.Issuer = nextIssuer
	s.oauth.JwksURI = nextJwksURI
	s.oauth.Audience = nextAudience
	s.oauth.ResourceURL = nextResourceURL
	s.oauth.RequiredScopes = nextScopes
	s.oauth.AllowDynamicRegistration = nextAllowDCR
	s.oauth.AccessTokenTTLSec = nextAccessTTL
	s.oauth.RefreshTokenTTLSec = nextRefreshTTL
	s.oauth.OwnerSecret = nextOwnerSecret
	out := OAuthConfig{
		Mode:                     s.oauth.Mode,
		Provider:                 s.oauth.Provider,
		Issuer:                   s.oauth.Issuer,
		JwksURI:                  s.oauth.JwksURI,
		Audience:                 s.oauth.Audience,
		ResourceURL:              s.oauth.ResourceURL,
		RequiredScopes:           append(make([]string, 0, len(nextScopes)), nextScopes...),
		AllowDynamicRegistration: s.oauth.AllowDynamicRegistration,
		AccessTokenTTLSec:        s.oauth.AccessTokenTTLSec,
		RefreshTokenTTLSec:       s.oauth.RefreshTokenTTLSec,
		OwnerSecret:              s.oauth.OwnerSecret,
		DataDir:                  dataDir,
		JwksCacheTTLMs:           s.oauth.JwksCacheTTLMs,
		ClockSkewSec:             s.oauth.ClockSkewSec,
	}
	s.mu.Unlock()

	s.notify()
	return out, nil
}
