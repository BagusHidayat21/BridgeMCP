package oauthserver

import "time"

const (
	maxDynamicClients = 64
	maxPendingAuths   = 32
	maxAuthCodes      = 256
	pendingAuthTTL    = 5 * time.Minute
	authCodeTTL       = 60 * time.Second
	maxSecretAttempts = 5
	defaultScope      = "mcp:tools"
)

// OAuthError represents a standards-compliant OAuth 2.1 error response.
type OAuthError struct {
	Status      int
	Code        string `json:"error"`
	Description string `json:"error_description,omitempty"`
}

// Client represents a registered OAuth 2.1 client (dynamic or manually created).
type Client struct {
	ClientID                string   `json:"client_id"`
	ClientSecretHash        string   `json:"client_secret_hash,omitempty"`
	ClientName              string   `json:"client_name"`
	RedirectURIs            []string `json:"redirect_uris"`
	GrantTypes              []string `json:"grant_types"`
	ResponseTypes           []string `json:"response_types"`
	TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
	Scopes                  []string `json:"scopes"`
	Dynamic                 bool     `json:"dynamic"`
	CreatedAt               string   `json:"created_at"`
	LastUsedAt              string   `json:"last_used_at,omitempty"`
}

// ClientSummary is a UI-safe client view (omits secret hash).
type ClientSummary struct {
	ClientID                string   `json:"clientId"`
	ClientName              string   `json:"clientName"`
	RedirectURIs            []string `json:"redirectUris"`
	TokenEndpointAuthMethod string   `json:"tokenEndpointAuthMethod"`
	Scopes                  []string `json:"scopes"`
	Dynamic                 bool     `json:"dynamic"`
	CreatedAt               string   `json:"createdAt"`
	LastUsedAt              string   `json:"lastUsedAt,omitempty"`
}

// RegisterClientRequest describes RFC 7591 / manual client registration input.
type RegisterClientRequest struct {
	ClientName              string   `json:"client_name"`
	RedirectURIs            []string `json:"redirect_uris"`
	GrantTypes              []string `json:"grant_types"`
	ResponseTypes           []string `json:"response_types"`
	TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
	Scope                   string   `json:"scope"`
}

// RefreshSession tracks a rotated refresh token family entry (only hashed tokens are persisted).
type RefreshSession struct {
	TokenHash       string `json:"token_hash"`
	FamilyID        string `json:"family_id"`
	ClientID        string `json:"client_id"`
	ClientName      string `json:"client_name"`
	Issuer          string `json:"issuer"`
	Resource        string `json:"resource"`
	Scope           string `json:"scope"`
	Subject         string `json:"subject"`
	ActiveAccessJTI string `json:"active_access_jti,omitempty"`
	AccessExpiresAt int64  `json:"access_expires_at,omitempty"`
	CreatedAt       string `json:"created_at"`
	ExpiresAt       int64  `json:"expires_at"`
	Used            bool   `json:"used"`
	UsedAt          int64  `json:"used_at,omitempty"`
}

// SessionSummary is a UI-safe view of an active refresh token family.
type SessionSummary struct {
	FamilyID   string `json:"familyId"`
	ClientID   string `json:"clientId"`
	ClientName string `json:"clientName"`
	Scope      string `json:"scope"`
	Resource   string `json:"resource"`
	CreatedAt  string `json:"createdAt"`
	ExpiresAt  string `json:"expiresAt"`
}

// PendingAuth represents an in-flight OAuth 2.1 authorization request awaiting owner approval.
type PendingAuth struct {
	ID                  string
	CSRFToken           string
	ClientID            string
	ClientName          string
	RedirectURI         string
	Scope               string
	State               string
	CodeChallenge       string
	CodeChallengeMethod string
	Resource            string
	Issuer              string
	RemoteIP            string
	CreatedAt           time.Time
	ExpiresAt           time.Time
	FailedAttempts      int
	Decision            string // "" | "approved" | "denied"
	IssuedCode          string
	RedirectResult      string
}

// PendingAuthSummary is a UI-safe snapshot of an in-flight authorization request.
type PendingAuthSummary struct {
	ID          string   `json:"id"`
	ClientID    string   `json:"clientId"`
	ClientName  string   `json:"clientName"`
	RedirectURI string   `json:"redirectUri"`
	Scopes      []string `json:"scopes"`
	Resource    string   `json:"resource"`
	RemoteIP    string   `json:"remoteIp"`
	CreatedAt   string   `json:"createdAt"`
	ExpiresAt   string   `json:"expiresAt"`
}

// AuthCode is a short-lived single-use authorization code stored in memory by SHA-256 hash.
type AuthCode struct {
	Hash           string
	ClientID       string
	RedirectURI    string
	Scope          string
	CodeChallenge  string
	Resource       string
	Issuer         string
	Subject        string
	ExpiresAt      time.Time
	Used           bool
	IssuedFamilyID string
}

// TokenResponse is the OAuth 2.1 token endpoint JSON response.
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	RefreshToken string `json:"refresh_token,omitempty"`
	Scope        string `json:"scope,omitempty"`
}

// ServerSnapshot is the UI-safe state payload embedded in BridgeState.
type ServerSnapshot struct {
	KeyID                 string               `json:"keyId"`
	Clients               []ClientSummary      `json:"clients"`
	Sessions              []SessionSummary     `json:"sessions"`
	PendingAuthorizations []PendingAuthSummary `json:"pendingAuthorizations"`
}

type persistedState struct {
	Clients     map[string]*Client         `json:"clients"`
	Sessions    map[string]*RefreshSession `json:"sessions"`
	RevokedJTIs map[string]int64           `json:"revoked_jtis"`
}
