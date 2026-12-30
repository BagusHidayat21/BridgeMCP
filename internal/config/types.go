package config

import (
	"fmt"
	"slices"
	"strings"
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
			normalized == fmt.Sprintf("localhost:%d", boundPort) ||
			normalized == fmt.Sprintf("[::1]:%d", boundPort) {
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
