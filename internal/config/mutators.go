package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var validHostRE = regexp.MustCompile(`^[a-z0-9.-]+(?::\d{1,5})?$`)

// OAuthPatch describes partial updates to OAuth 2.1 configuration.
type OAuthPatch struct {
	Mode                     *string
	Provider                 *string
	Issuer                   *string
	JwksURI                  *string
	Audience                 *string
	ResourceURL              *string
	RequiredScopes           *string
	AllowDynamicRegistration *bool
	AccessTokenTTLSec        *int64
	RefreshTokenTTLSec       *int64
	OwnerSecret              *string
}

// RotateToken generates a new 256-bit token, persists it atomically, and notifies listeners.
func (s *Store) RotateToken() (string, error) {
	next, err := GenerateAuthToken()
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	s.authToken = next
	envPath := s.envFilePath
	s.mu.Unlock()

	if err := PersistEnvUpdates(envPath, map[string]string{"MCP_AUTH_TOKEN": next}); err != nil {
		return "", err
	}
	s.notify()
	return next, nil
}

// UpdateToolPolicy toggles read-only mode and/or an individual tool.
func (s *Store) UpdateToolPolicy(readOnly *bool, tool string, enabled *bool) (ToolPolicyConfig, error) {
	s.mu.Lock()
	if readOnly != nil {
		s.readOnly = *readOnly
	}
	if tool != "" {
		normalized := strings.ToLower(strings.TrimSpace(tool))
		if !slices.Contains(AllToolNames, normalized) {
			s.mu.Unlock()
			return ToolPolicyConfig{}, fmt.Errorf("unknown tool name: %s", tool)
		}
		nextEnabled := s.disabledTools[normalized]
		if enabled != nil {
			nextEnabled = *enabled
		}
		if nextEnabled {
			delete(s.disabledTools, normalized)
		} else {
			s.disabledTools[normalized] = true
		}
	}
	ro := s.readOnly
	disabled := sortedKeys(s.disabledTools)
	envPath := s.envFilePath
	s.mu.Unlock()

	if err := PersistEnvUpdates(envPath, map[string]string{
		"MCP_READ_ONLY":      strconv.FormatBool(ro),
		"MCP_DISABLED_TOOLS": strings.Join(disabled, ","),
	}); err != nil {
		return ToolPolicyConfig{}, err
	}
	s.notify()
	return ToolPolicyConfig{ReadOnly: ro, DisabledTools: disabled}, nil
}

// UpdateApproval updates HITL approval toggle and timeout.
func (s *Store) UpdateApproval(enabled *bool, timeoutMs *int) (ApprovalConfig, error) {
	s.mu.Lock()
	if enabled != nil {
		s.approvals.Enabled = *enabled
	}
	if timeoutMs != nil {
		s.approvals.TimeoutMs = clampInt(*timeoutMs, 5000, 300000)
	}
	cfg := s.approvals
	envPath := s.envFilePath
	s.mu.Unlock()

	if err := PersistEnvUpdates(envPath, map[string]string{
		"MCP_REQUIRE_APPROVAL":    strconv.FormatBool(cfg.Enabled),
		"MCP_APPROVAL_TIMEOUT_MS": strconv.Itoa(cfg.TimeoutMs),
	}); err != nil {
		return ApprovalConfig{}, err
	}
	s.notify()
	return cfg, nil
}

// UpdateOAuth validates and applies partial OAuth 2.1 updates.
func (s *Store) UpdateOAuth(patch OAuthPatch) (OAuthConfig, error) {
	s.mu.Lock()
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
	s.mu.Unlock()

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
	s.notify()
	return out, nil
}

// AddWorkspaceRoot resolves and appends a workspace directory.
func (s *Store) AddWorkspaceRoot(rawDir string) (string, error) {
	trimmed := strings.TrimSpace(rawDir)
	if trimmed == "" || strings.ContainsRune(trimmed, '\x00') {
		return "", errors.New("invalid folder path")
	}
	abs, err := filepath.Abs(trimmed)
	if err != nil {
		return "", err
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", fmt.Errorf("folder not found: %s", abs)
	}
	info, err := os.Stat(real)
	if err != nil || !info.IsDir() {
		return "", fmt.Errorf("path is not a directory: %s", real)
	}

	s.mu.Lock()
	if slices.Contains(s.workspaceRoots, real) {
		s.mu.Unlock()
		return real, nil
	}
	s.workspaceRoots = append(s.workspaceRoots, real)
	joined := strings.Join(s.workspaceRoots, ",")
	envPath := s.envFilePath
	s.mu.Unlock()

	if err := PersistEnvUpdates(envPath, map[string]string{"MCP_WORKSPACE_ROOTS": joined}); err != nil {
		return "", err
	}
	s.notify()
	return real, nil
}

// RemoveWorkspaceRoot removes a workspace directory (must keep at least one).
func (s *Store) RemoveWorkspaceRoot(rawDir string) error {
	target := strings.TrimSpace(rawDir)
	s.mu.Lock()
	if len(s.workspaceRoots) <= 1 {
		s.mu.Unlock()
		return errors.New("at least one workspace root must remain active")
	}
	idx := slices.Index(s.workspaceRoots, target)
	if idx == -1 {
		s.mu.Unlock()
		return errors.New("folder not found in workspace roots")
	}
	s.workspaceRoots = append(s.workspaceRoots[:idx], s.workspaceRoots[idx+1:]...)
	joined := strings.Join(s.workspaceRoots, ",")
	envPath := s.envFilePath
	s.mu.Unlock()

	if err := PersistEnvUpdates(envPath, map[string]string{"MCP_WORKSPACE_ROOTS": joined}); err != nil {
		return err
	}
	s.notify()
	return nil
}

func normalizeTunnelHost(rawInput string) (string, error) {
	trimmed := strings.TrimSpace(rawInput)
	if trimmed == "" || strings.ContainsRune(trimmed, '\x00') || strings.ContainsAny(trimmed, " \t\r\n") {
		return "", errors.New("invalid tunnel hostname")
	}
	toParse := trimmed
	if !strings.Contains(trimmed, "://") {
		toParse = "https://" + trimmed
	}
	u, err := url.Parse(toParse)
	if err != nil {
		return "", fmt.Errorf("invalid hostname format: %s", trimmed)
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return "", errors.New("hostname must be a domain or http/https URL")
	}
	host := strings.ToLower(u.Host)
	hostnameOnly := strings.ToLower(u.Hostname())
	if hostnameOnly == "" || strings.Contains(hostnameOnly, "*") ||
		hostnameOnly == "localhost" || hostnameOnly == "127.0.0.1" || hostnameOnly == "::1" {
		return "", errors.New("use a valid public domain (not localhost or wildcard)")
	}
	if !validHostRE.MatchString(host) || !strings.Contains(hostnameOnly, ".") {
		return "", fmt.Errorf("invalid hostname: %s", host)
	}
	return host, nil
}

// AddTunnelHost validates and persists a custom tunnel hostname.
func (s *Store) AddTunnelHost(rawHost string) (string, error) {
	host, err := normalizeTunnelHost(rawHost)
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	if slices.Contains(s.tunnelHosts, host) {
		s.mu.Unlock()
		return host, nil
	}
	s.tunnelHosts = append(s.tunnelHosts, host)
	s.allowedHosts[host] = true
	joined := strings.Join(s.tunnelHosts, ",")
	envPath := s.envFilePath
	s.mu.Unlock()

	if err := PersistEnvUpdates(envPath, map[string]string{"MCP_TUNNEL_HOSTS": joined}); err != nil {
		return "", err
	}
	s.notify()
	return host, nil
}

// RemoveTunnelHost deletes a custom tunnel hostname from the allowlist.
func (s *Store) RemoveTunnelHost(rawHost string) (string, error) {
	target := strings.ToLower(strings.TrimSpace(rawHost))
	s.mu.Lock()
	idx := slices.Index(s.tunnelHosts, target)
	if idx == -1 {
		s.mu.Unlock()
		return "", errors.New("tunnel hostname not found in list")
	}
	s.tunnelHosts = append(s.tunnelHosts[:idx], s.tunnelHosts[idx+1:]...)
	delete(s.allowedHosts, target)
	joined := strings.Join(s.tunnelHosts, ",")
	envPath := s.envFilePath
	s.mu.Unlock()

	if err := PersistEnvUpdates(envPath, map[string]string{"MCP_TUNNEL_HOSTS": joined}); err != nil {
		return "", err
	}
	s.notify()
	return target, nil
}

func normalizeAllowedOrigin(rawInput string) (string, error) {
	trimmed := strings.TrimSpace(rawInput)
	if trimmed == "" || strings.ContainsRune(trimmed, '\x00') ||
		strings.ContainsAny(trimmed, " \t\r\n") || strings.Contains(trimmed, "*") {
		return "", errors.New("invalid origin (wildcard * is not allowed)")
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("invalid origin format: %s (include http:// or https://)", trimmed)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", errors.New("origin must use http:// or https://")
	}
	return u.Scheme + "://" + u.Host, nil
}

// AddAllowedOrigin validates and persists an allowed CORS origin.
func (s *Store) AddAllowedOrigin(rawOrigin string) (string, error) {
	origin, err := normalizeAllowedOrigin(rawOrigin)
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	if s.allowedOrigins[origin] {
		s.mu.Unlock()
		return origin, nil
	}
	s.allowedOrigins[origin] = true
	joined := strings.Join(sortedKeys(s.allowedOrigins), ",")
	envPath := s.envFilePath
	s.mu.Unlock()

	if err := PersistEnvUpdates(envPath, map[string]string{"MCP_ALLOWED_ORIGINS": joined}); err != nil {
		return "", err
	}
	s.notify()
	return origin, nil
}

// RemoveAllowedOrigin deletes a CORS origin from the allowlist.
func (s *Store) RemoveAllowedOrigin(rawOrigin string) (string, error) {
	target := strings.TrimSpace(rawOrigin)
	s.mu.Lock()
	if !s.allowedOrigins[target] {
		s.mu.Unlock()
		return "", errors.New("origin not found in list")
	}
	delete(s.allowedOrigins, target)
	joined := strings.Join(sortedKeys(s.allowedOrigins), ",")
	envPath := s.envFilePath
	s.mu.Unlock()

	if err := PersistEnvUpdates(envPath, map[string]string{"MCP_ALLOWED_ORIGINS": joined}); err != nil {
		return "", err
	}
	s.notify()
	return target, nil
}

// SetDynamicTunnelHost updates runtime-only AllowedHosts without persisting to .env.
func (s *Store) SetDynamicTunnelHost(nextHost, prevHost string) {
	s.mu.Lock()
	if prev := strings.ToLower(strings.TrimSpace(prevHost)); prev != "" && !slices.Contains(s.tunnelHosts, prev) {
		delete(s.allowedHosts, prev)
	}
	if next := strings.ToLower(strings.TrimSpace(nextHost)); next != "" {
		s.allowedHosts[next] = true
	}
	s.mu.Unlock()
	s.notify()
}
