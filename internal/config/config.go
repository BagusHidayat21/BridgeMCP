package config

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
)

type AuthMode string

const (
	AuthBearer AuthMode = "bearer"
	AuthOAuth  AuthMode = "oauth"
	AuthHybrid AuthMode = "hybrid"
)

type OAuthProviderMode string

const (
	OAuthProviderBuiltin  OAuthProviderMode = "builtin"
	OAuthProviderExternal OAuthProviderMode = "external"
)

const DefaultMaxBodyBytes int64 = 1024 * 1024 // 1 MiB

var AllToolNames = []string{
	"list_files",
	"read_file",
	"edit_file",
	"write_file",
	"delete_to_trash",
	"search_code",
	"run_command",
}

var MutatingTools = map[string]bool{
	"edit_file":       true,
	"write_file":      true,
	"delete_to_trash": true,
	"run_command":     true,
}

var placeholderTokens = map[string]bool{
	"": true,
	"replace_with_64_char_random_hex_token_at_least_32_chars": true,
	"ganti_dengan_64_karakter_hex_acak_minimal_32_karakter":   true,
}

type OAuthConfig struct {
	Mode                     AuthMode          `json:"mode"`
	Provider                 OAuthProviderMode `json:"provider"`
	Issuer                   string            `json:"issuer"`
	JwksURI                  string            `json:"jwksUri"`
	Audience                 string            `json:"audience"`
	ResourceURL              string            `json:"resourceUrl"`
	RequiredScopes           []string          `json:"requiredScopes"`
	AllowDynamicRegistration bool              `json:"allowDynamicRegistration"`
	AccessTokenTTLSec        int64             `json:"accessTokenTtlSec"`
	RefreshTokenTTLSec       int64             `json:"refreshTokenTtlSec"`
	OwnerSecret              string            `json:"-"`
	DataDir                  string            `json:"-"`
	JwksCacheTTLMs           int64             `json:"-"`
	ClockSkewSec             int64             `json:"-"`
}

type ApprovalConfig struct {
	Enabled   bool `json:"enabled"`
	TimeoutMs int  `json:"timeoutMs"`
}

type ToolPolicyConfig struct {
	ReadOnly      bool     `json:"readOnly"`
	DisabledTools []string `json:"disabledTools"`
}

// Snapshot is an immutable point-in-time copy of runtime configuration.
type Snapshot struct {
	Host           string
	Port           int
	AuthToken      string
	WorkspaceRoots []string
	DefaultRoot    string
	AllowedOrigins []string
	TunnelHosts    []string
	AllowedHosts   []string
	MaxBodyBytes   int64
	OAuth          OAuthConfig
	Approvals      ApprovalConfig
	ToolPolicy     ToolPolicyConfig
}

// IsToolEnabled reports whether tool is allowed under policy and read-only mode.
func (s Snapshot) IsToolEnabled(tool string) bool {
	if slices.Contains(s.ToolPolicy.DisabledTools, tool) {
		return false
	}
	if s.ToolPolicy.ReadOnly && MutatingTools[tool] {
		return false
	}
	return true
}

// IsAllowedHost checks hostHeader against static/dynamic hosts and boundPort loopback.
func (s Snapshot) IsAllowedHost(hostHeader string, boundPort int) bool {
	normalized := strings.ToLower(strings.TrimSpace(hostHeader))
	if normalized == "" {
		return false
	}
	if slices.Contains(s.AllowedHosts, normalized) {
		return true
	}
	if boundPort > 0 {
		if normalized == fmt.Sprintf("127.0.0.1:%d", boundPort) ||
			normalized == fmt.Sprintf("localhost:%d", boundPort) {
			return true
		}
	}
	return false
}

// IsAllowedOrigin reports whether origin is present in the allowlist.
func (s Snapshot) IsAllowedOrigin(origin string) bool {
	if origin == "" {
		return false
	}
	return slices.Contains(s.AllowedOrigins, origin)
}

// Options overrides env-loaded values (e.g., CLI flags).
type Options struct {
	Host string
	Port int // -1 keeps env/default value
}

// Store owns live thread-safe configuration synced atomically with .env.
type Store struct {
	mu             sync.RWMutex
	nextListenerID int
	listeners      map[int]func()

	envFilePath    string
	host           string
	port           int
	authToken      string
	workspaceRoots []string
	allowedOrigins map[string]bool
	tunnelHosts    []string
	allowedHosts   map[string]bool
	maxBodyBytes   int64
	oauth          OAuthConfig
	approvals      ApprovalConfig
	readOnly       bool
	disabledTools  map[string]bool
}

func parseAuthMode(raw string) (AuthMode, error) {
	val := strings.ToLower(strings.TrimSpace(raw))
	if val == "" {
		return AuthBearer, nil
	}
	switch AuthMode(val) {
	case AuthBearer, AuthOAuth, AuthHybrid:
		return AuthMode(val), nil
	default:
		return "", fmt.Errorf("invalid MCP_AUTH_MODE %q: use bearer, oauth, or hybrid", raw)
	}
}

func parseOAuthProvider(raw, issuer, jwksURI string) (OAuthProviderMode, error) {
	val := strings.ToLower(strings.TrimSpace(raw))
	if val == "" {
		if issuer != "" || jwksURI != "" {
			return OAuthProviderExternal, nil
		}
		return OAuthProviderBuiltin, nil
	}
	switch OAuthProviderMode(val) {
	case OAuthProviderBuiltin, OAuthProviderExternal:
		return OAuthProviderMode(val), nil
	default:
		return "", fmt.Errorf("invalid MCP_OAUTH_PROVIDER %q: use builtin or external", raw)
	}
}

func clampInt64(v, minVal, maxVal int64) int64 {
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}

func validateOptionalHTTPURL(raw, label string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("%s is not a valid URL: %s", label, trimmed)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("%s must use http:// or https://", label)
	}
	return strings.TrimRight(trimmed, "/"), nil
}

func splitCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return make([]string, 0)
	}
	seen := make(map[string]bool)
	out := make([]string, 0)
	for _, p := range strings.Split(raw, ",") {
		v := strings.TrimSpace(p)
		if v == "" || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}

func parseScopes(raw string) []string {
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t' || r == '\n'
	})
	seen := make(map[string]bool)
	out := make([]string, 0)
	for _, f := range fields {
		v := strings.TrimSpace(f)
		if v == "" || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}

func clampInt(v, minVal, maxVal int) int {
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}

// LoadOrBootstrap loads configuration from explicitEnvPath (or cwd/.env),
// creating a secure mode-0600 .env file with a fresh 256-bit token if missing.
func LoadOrBootstrap(cwd, explicitEnvPath string, opts Options) (*Store, bool, error) {
	envPath := explicitEnvPath
	if envPath == "" {
		envPath = filepath.Join(cwd, ".env")
	} else {
		abs, err := filepath.Abs(envPath)
		if err != nil {
			return nil, false, err
		}
		envPath = abs
	}

	fileVals, exists, err := ParseEnvFile(envPath)
	if err != nil {
		return nil, false, err
	}

	get := func(key, fallback string) string {
		if v, ok := os.LookupEnv(key); ok {
			return strings.TrimSpace(v)
		}
		if v, ok := fileVals[key]; ok {
			return strings.TrimSpace(v)
		}
		return fallback
	}

	port := 3847
	if portStr := get("MCP_PORT", "3847"); portStr != "" {
		if p, err := strconv.Atoi(portStr); err == nil && p >= 0 && p <= 65535 {
			port = p
		}
	}
	if opts.Port >= 0 && opts.Port <= 65535 {
		port = opts.Port
	}

	host := get("MCP_HOST", "127.0.0.1")
	if host == "" {
		host = "127.0.0.1"
	}
	if opts.Host != "" {
		host = opts.Host
	}

	authMode, err := parseAuthMode(get("MCP_AUTH_MODE", "bearer"))
	if err != nil {
		return nil, false, err
	}
	issuer, err := validateOptionalHTTPURL(get("MCP_OAUTH_ISSUER", ""), "MCP_OAUTH_ISSUER")
	if err != nil {
		return nil, false, err
	}
	jwksURI, err := validateOptionalHTTPURL(get("MCP_OAUTH_JWKS_URI", ""), "MCP_OAUTH_JWKS_URI")
	if err != nil {
		return nil, false, err
	}
	resourceURL, err := validateOptionalHTTPURL(get("MCP_OAUTH_RESOURCE_URL", ""), "MCP_OAUTH_RESOURCE_URL")
	if err != nil {
		return nil, false, err
	}
	audience := get("MCP_OAUTH_AUDIENCE", "")
	scopes := parseScopes(get("MCP_OAUTH_SCOPES", ""))
	provider, err := parseOAuthProvider(get("MCP_OAUTH_PROVIDER", ""), issuer, jwksURI)
	if err != nil {
		return nil, false, err
	}

	if (authMode == AuthOAuth || authMode == AuthHybrid) && provider == OAuthProviderExternal && issuer == "" && jwksURI == "" {
		return nil, false, fmt.Errorf("mode %q with external provider requires MCP_OAUTH_ISSUER or MCP_OAUTH_JWKS_URI", authMode)
	}

	allowDCR := true
	if raw := get("MCP_OAUTH_ALLOW_DCR", ""); raw != "" {
		allowDCR = !strings.EqualFold(raw, "false") && raw != "0"
	}
	accessTTL := int64(3600)
	if raw := get("MCP_OAUTH_ACCESS_TTL_SEC", ""); raw != "" {
		if n, err := strconv.ParseInt(raw, 10, 64); err == nil {
			accessTTL = clampInt64(n, 300, 86400)
		}
	}
	refreshTTL := int64(2592000)
	if raw := get("MCP_OAUTH_REFRESH_TTL_SEC", ""); raw != "" {
		if n, err := strconv.ParseInt(raw, 10, 64); err == nil {
			refreshTTL = clampInt64(n, 3600, 7776000)
		}
	}
	ownerSecret := get("MCP_OAUTH_OWNER_SECRET", "")
	dataDir := get("MCP_OAUTH_DATA_DIR", filepath.Join(filepath.Dir(envPath), ".mcp-oauth"))
	if !filepath.IsAbs(dataDir) {
		if abs, err := filepath.Abs(dataDir); err == nil {
			dataDir = abs
		}
	}

	token := get("MCP_AUTH_TOKEN", "")
	needsToken := len(token) < 32 || placeholderTokens[token]
	bootstrapped := false

	rootsRaw := get("MCP_WORKSPACE_ROOTS", cwd)
	roots := make([]string, 0)
	seenRoots := make(map[string]bool)
	for _, r := range splitCSV(rootsRaw) {
		abs, err := filepath.Abs(r)
		if err != nil {
			continue
		}
		if real, err := filepath.EvalSymlinks(abs); err == nil {
			abs = real
		}
		if !seenRoots[abs] {
			seenRoots[abs] = true
			roots = append(roots, abs)
		}
	}
	if len(roots) == 0 {
		absCwd, _ := filepath.Abs(cwd)
		if real, err := filepath.EvalSymlinks(absCwd); err == nil {
			absCwd = real
		}
		roots = append(roots, absCwd)
	}

	origins := make(map[string]bool)
	originsList := make([]string, 0)
	for _, o := range splitCSV(get("MCP_ALLOWED_ORIGINS", "http://localhost:3000")) {
		if o != "*" && !origins[o] {
			origins[o] = true
			originsList = append(originsList, o)
		}
	}

	tunnelHosts := make([]string, 0)
	for _, h := range splitCSV(get("MCP_TUNNEL_HOSTS", "")) {
		tunnelHosts = append(tunnelHosts, strings.ToLower(h))
	}

	allowedHosts := map[string]bool{
		fmt.Sprintf("127.0.0.1:%d", port): true,
		fmt.Sprintf("localhost:%d", port): true,
	}
	for _, h := range tunnelHosts {
		allowedHosts[h] = true
	}

	reqApproval := strings.EqualFold(get("MCP_REQUIRE_APPROVAL", "false"), "true")
	timeoutMs := 60000
	if raw := get("MCP_APPROVAL_TIMEOUT_MS", "60000"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			timeoutMs = clampInt(n, 500, 300000)
		}
	}

	readOnly := strings.EqualFold(get("MCP_READ_ONLY", "false"), "true")
	disabled := make(map[string]bool)
	for _, t := range parseScopes(strings.ToLower(get("MCP_DISABLED_TOOLS", ""))) {
		if slices.Contains(AllToolNames, t) {
			disabled[t] = true
		}
	}

	jwksTTL := int64(300000)
	if raw := get("MCP_OAUTH_JWKS_TTL_MS", "300000"); raw != "" {
		if n, err := strconv.ParseInt(raw, 10, 64); err == nil && n >= 10000 {
			jwksTTL = n
		}
	}
	clockSkew := int64(30)
	if raw := get("MCP_OAUTH_CLOCK_SKEW_SEC", "30"); raw != "" {
		if n, err := strconv.ParseInt(raw, 10, 64); err == nil && n >= 0 {
			clockSkew = n
		}
	}

	if !exists || needsToken {
		if needsToken && (authMode == AuthBearer || authMode == AuthHybrid || !exists) {
			token, err = GenerateAuthToken()
			if err != nil {
				return nil, false, err
			}
		}
		if err := PersistEnvUpdates(envPath, map[string]string{
			"MCP_PORT":                strconv.Itoa(port),
			"MCP_AUTH_MODE":           string(authMode),
			"MCP_AUTH_TOKEN":          token,
			"MCP_WORKSPACE_ROOTS":     strings.Join(roots, ","),
			"MCP_ALLOWED_ORIGINS":     strings.Join(originsList, ","),
			"MCP_TUNNEL_HOSTS":        strings.Join(tunnelHosts, ","),
			"MCP_REQUIRE_APPROVAL":    strconv.FormatBool(reqApproval),
			"MCP_APPROVAL_TIMEOUT_MS": strconv.Itoa(timeoutMs),
			"MCP_READ_ONLY":           strconv.FormatBool(readOnly),
			"MCP_DISABLED_TOOLS":      strings.Join(sortedKeys(disabled), ","),
		}); err != nil {
			return nil, false, err
		}
		bootstrapped = true
	}

	return &Store{
		listeners:      make(map[int]func()),
		envFilePath:    envPath,
		host:           host,
		port:           port,
		authToken:      token,
		workspaceRoots: roots,
		allowedOrigins: origins,
		tunnelHosts:    tunnelHosts,
		allowedHosts:   allowedHosts,
		maxBodyBytes:   DefaultMaxBodyBytes,
		oauth: OAuthConfig{
			Mode:                     authMode,
			Provider:                 provider,
			Issuer:                   issuer,
			JwksURI:                  jwksURI,
			Audience:                 audience,
			ResourceURL:              resourceURL,
			RequiredScopes:           scopes,
			AllowDynamicRegistration: allowDCR,
			AccessTokenTTLSec:        accessTTL,
			RefreshTokenTTLSec:       refreshTTL,
			OwnerSecret:              ownerSecret,
			DataDir:                  dataDir,
			JwksCacheTTLMs:           jwksTTL,
			ClockSkewSec:             clockSkew,
		},
		approvals: ApprovalConfig{
			Enabled:   reqApproval,
			TimeoutMs: timeoutMs,
		},
		readOnly:      readOnly,
		disabledTools: disabled,
	}, bootstrapped, nil
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k, v := range m {
		if v {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out
}

// Subscribe registers a callback fired whenever config changes.
func (s *Store) Subscribe(fn func()) func() {
	s.mu.Lock()
	id := s.nextListenerID
	s.nextListenerID++
	s.listeners[id] = fn
	s.mu.Unlock()
	return func() {
		s.mu.Lock()
		delete(s.listeners, id)
		s.mu.Unlock()
	}
}

func (s *Store) notify() {
	s.mu.RLock()
	cbs := make([]func(), 0, len(s.listeners))
	for _, fn := range s.listeners {
		cbs = append(cbs, fn)
	}
	s.mu.RUnlock()
	for _, fn := range cbs {
		fn()
	}
}

// Snapshot returns an immutable copy safe for lock-free reads.
func (s *Store) Snapshot() Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()

	roots := make([]string, len(s.workspaceRoots))
	copy(roots, s.workspaceRoots)
	defaultRoot := ""
	if len(roots) > 0 {
		defaultRoot = roots[0]
	}

	tunnelHosts := make([]string, len(s.tunnelHosts))
	copy(tunnelHosts, s.tunnelHosts)

	scopes := make([]string, len(s.oauth.RequiredScopes))
	copy(scopes, s.oauth.RequiredScopes)

	return Snapshot{
		Host:           s.host,
		Port:           s.port,
		AuthToken:      s.authToken,
		WorkspaceRoots: roots,
		DefaultRoot:    defaultRoot,
		AllowedOrigins: sortedKeys(s.allowedOrigins),
		TunnelHosts:    tunnelHosts,
		AllowedHosts:   sortedKeys(s.allowedHosts),
		MaxBodyBytes:   s.maxBodyBytes,
		OAuth: OAuthConfig{
			Mode:                     s.oauth.Mode,
			Provider:                 s.oauth.Provider,
			Issuer:                   s.oauth.Issuer,
			JwksURI:                  s.oauth.JwksURI,
			Audience:                 s.oauth.Audience,
			ResourceURL:              s.oauth.ResourceURL,
			RequiredScopes:           scopes,
			AllowDynamicRegistration: s.oauth.AllowDynamicRegistration,
			AccessTokenTTLSec:        s.oauth.AccessTokenTTLSec,
			RefreshTokenTTLSec:       s.oauth.RefreshTokenTTLSec,
			OwnerSecret:              s.oauth.OwnerSecret,
			DataDir:                  s.oauth.DataDir,
			JwksCacheTTLMs:           s.oauth.JwksCacheTTLMs,
			ClockSkewSec:             s.oauth.ClockSkewSec,
		},
		Approvals: s.approvals,
		ToolPolicy: ToolPolicyConfig{
			ReadOnly:      s.readOnly,
			DisabledTools: sortedKeys(s.disabledTools),
		},
	}
}

func (s *Store) IsToolEnabled(tool string) bool {
	return s.Snapshot().IsToolEnabled(tool)
}

func (s *Store) IsAllowedHost(hostHeader string, boundPort int) bool {
	return s.Snapshot().IsAllowedHost(hostHeader, boundPort)
}

func (s *Store) IsAllowedOrigin(origin string) bool {
	return s.Snapshot().IsAllowedOrigin(origin)
}
