package oauthserver

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"bridgemcp/internal/audit"
	"bridgemcp/internal/config"
	"bridgemcp/internal/security"
)

const (
	maxDynamicClients = 64
	maxPendingAuths   = 32
	maxAuthCodes      = 256
	pendingAuthTTL    = 5 * time.Minute
	authCodeTTL       = 60 * time.Second
	maxSecretAttempts = 5
	defaultScope      = "mcp:tools"
)

var (
	pkceVerifierRE = regexp.MustCompile(`^[A-Za-z0-9\-._~]{43,128}$`)
	customSchemeRE = regexp.MustCompile(`^[a-z][a-z0-9+.-]*$`)
	blockedSchemes = map[string]bool{
		"http":       true,
		"https":      true,
		"javascript": true,
		"data":       true,
		"vbscript":   true,
		"file":       true,
		"blob":       true,
		"about":      true,
	}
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

// Server is the self-contained OAuth 2.1 Authorization Server for BridgeMCP.
type Server struct {
	cfg       *config.Store
	audit     *audit.Store
	boundPort func() int
	keys      *KeyManager
	limiter   *RateLimiter
	dataDir   string
	statePath string

	mu             sync.Mutex
	clients        map[string]*Client
	sessions       map[string]*RefreshSession
	revokedJTIs    map[string]int64
	pendingAuths   map[string]*PendingAuth
	authCodes      map[string]*AuthCode
	nextListenerID int
	listeners      map[int]func()
	onPending      func(PendingAuthSummary)
}

// NewServer initializes (and loads persisted state for) the built-in OAuth 2.1 server.
func NewServer(cfg *config.Store, auditStore *audit.Store, boundPort func() int) (*Server, error) {
	dataDir := cfg.Snapshot().OAuth.DataDir
	if dataDir == "" {
		return nil, errors.New("OAuth data directory is not configured")
	}
	keys, err := NewKeyManager(dataDir)
	if err != nil {
		return nil, err
	}
	s := &Server{
		cfg:          cfg,
		audit:        auditStore,
		boundPort:    boundPort,
		keys:         keys,
		limiter:      NewRateLimiter(),
		dataDir:      dataDir,
		statePath:    filepath.Join(dataDir, "state.json"),
		clients:      make(map[string]*Client),
		sessions:     make(map[string]*RefreshSession),
		revokedJTIs:  make(map[string]int64),
		pendingAuths: make(map[string]*PendingAuth),
		authCodes:    make(map[string]*AuthCode),
		listeners:    make(map[int]func()),
	}
	s.loadState()
	return s, nil
}

func (s *Server) recordAudit(event string, status int, detail string) {
	if s.audit == nil {
		return
	}
	s.audit.Record(event, audit.WithStatus(status), audit.WithDetail(detail))
}

func (s *Server) Subscribe(fn func()) func() {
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

func (s *Server) SetOnPending(fn func(PendingAuthSummary)) {
	s.mu.Lock()
	s.onPending = fn
	s.mu.Unlock()
}

func (s *Server) notify() {
	s.mu.Lock()
	cbs := make([]func(), 0, len(s.listeners))
	for _, fn := range s.listeners {
		cbs = append(cbs, fn)
	}
	s.mu.Unlock()
	for _, fn := range cbs {
		fn()
	}
}

func (s *Server) notifyPending(summary PendingAuthSummary) {
	s.mu.Lock()
	cb := s.onPending
	s.mu.Unlock()
	if cb != nil {
		cb(summary)
	}
}

func sha256Hex(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func constantTimeEqualSHA256(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	h1 := sha256.Sum256([]byte(a))
	h2 := sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(h1[:], h2[:]) == 1
}

func (s *Server) loadState() {
	raw, err := os.ReadFile(s.statePath)
	if err != nil {
		return
	}
	var st persistedState
	if err := json.Unmarshal(raw, &st); err != nil {
		return
	}
	s.mu.Lock()
	if st.Clients != nil {
		s.clients = st.Clients
	}
	if st.Sessions != nil {
		s.sessions = st.Sessions
	}
	if st.RevokedJTIs != nil {
		s.revokedJTIs = st.RevokedJTIs
	}
	s.pruneLocked(time.Now())
	s.mu.Unlock()
}

func (s *Server) persistLocked() error {
	now := time.Now()
	s.pruneLocked(now)
	st := persistedState{
		Clients:     s.clients,
		Sessions:    s.sessions,
		RevokedJTIs: s.revokedJTIs,
	}
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return atomicWriteFile(s.statePath, raw, 0o600)
}

func (s *Server) pruneLocked(now time.Time) {
	nowSec := now.Unix()
	for jti, exp := range s.revokedJTIs {
		if exp > 0 && exp < nowSec {
			delete(s.revokedJTIs, jti)
		}
	}
	for hash, sess := range s.sessions {
		if sess.ExpiresAt < nowSec {
			delete(s.sessions, hash)
		}
	}
	for id, p := range s.pendingAuths {
		if now.After(p.ExpiresAt) {
			delete(s.pendingAuths, id)
		}
	}
	for hash, ac := range s.authCodes {
		if now.After(ac.ExpiresAt) {
			delete(s.authCodes, hash)
		}
	}
}

func isLoopbackHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	return h == "127.0.0.1" || h == "localhost" || h == "::1"
}

// ValidateRedirectURI enforces strict redirect URI rules (HTTPS, HTTP loopback only, or native custom scheme).
func ValidateRedirectURI(raw string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || len(trimmed) > 512 || strings.ContainsRune(trimmed, '\x00') {
		return errors.New("redirect_uri is empty or too long")
	}
	if strings.Contains(trimmed, "#") {
		return errors.New("redirect_uri must not contain a fragment")
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Scheme == "" {
		return errors.New("redirect_uri must be an absolute URI")
	}
	if u.User != nil {
		return errors.New("redirect_uri must not contain userinfo")
	}
	scheme := strings.ToLower(u.Scheme)
	switch scheme {
	case "https":
		if u.Host == "" {
			return errors.New("https redirect_uri requires a host")
		}
		return nil
	case "http":
		if !isLoopbackHost(u.Hostname()) {
			return errors.New("http redirect_uri is only allowed for loopback hosts (127.0.0.1, ::1, localhost)")
		}
		return nil
	default:
		if blockedSchemes[scheme] || !customSchemeRE.MatchString(scheme) {
			return fmt.Errorf("unsupported redirect_uri scheme: %s", scheme)
		}
		return nil
	}
}

// MatchesRegisteredRedirectURI checks exact match or RFC 8252 §7.3 loopback port flexibility.
func MatchesRegisteredRedirectURI(registered []string, requested string) bool {
	if slices.Contains(registered, requested) {
		return true
	}
	reqU, err := url.Parse(requested)
	if err != nil || strings.ToLower(reqU.Scheme) != "http" || !isLoopbackHost(reqU.Hostname()) {
		return false
	}
	for _, reg := range registered {
		regU, err := url.Parse(reg)
		if err != nil || strings.ToLower(regU.Scheme) != "http" {
			continue
		}
		if strings.EqualFold(regU.Hostname(), reqU.Hostname()) &&
			regU.Path == reqU.Path &&
			regU.RawQuery == reqU.RawQuery &&
			regU.Fragment == "" && reqU.Fragment == "" {
			return true
		}
	}
	return false
}

// VerifyPKCES256 validates an RFC 7636 S256 code_verifier against code_challenge.
func VerifyPKCES256(verifier, challenge string) bool {
	if !pkceVerifierRE.MatchString(verifier) || challenge == "" {
		return false
	}
	sum := sha256.Sum256([]byte(verifier))
	computed := base64.RawURLEncoding.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare([]byte(computed), []byte(challenge)) == 1
}

// VerifyOwnerSecret validates the owner passphrase (or falls back to the BridgeMCP Bearer token).
func VerifyOwnerSecret(candidate string, snap config.Snapshot) bool {
	trimmed := strings.TrimSpace(candidate)
	if trimmed == "" {
		return false
	}
	if snap.OAuth.OwnerSecret != "" {
		return constantTimeEqualSHA256(trimmed, snap.OAuth.OwnerSecret)
	}
	return constantTimeEqualSHA256(trimmed, snap.AuthToken)
}

func appendQueryParams(baseURI string, params map[string]string) string {
	u, err := url.Parse(baseURI)
	if err != nil {
		return baseURI
	}
	q := u.Query()
	for k, v := range params {
		if v != "" {
			q.Set(k, v)
		}
	}
	u.RawQuery = q.Encode()
	return u.String()
}

func (s *Server) normalizeRequestedScopes(raw string, snap config.Snapshot) []string {
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ' ' || r == ',' || r == '\t' || r == '\n'
	})
	seen := make(map[string]bool)
	out := make([]string, 0)
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f != "" && !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	if len(out) == 0 {
		if len(snap.OAuth.RequiredScopes) > 0 {
			out = append(out, snap.OAuth.RequiredScopes...)
		} else {
			out = append(out, defaultScope)
		}
	}
	return out
}

func (s *Server) RegisterClient(req RegisterClientRequest, dynamic bool) (*Client, string, *OAuthError) {
	if len(req.RedirectURIs) == 0 {
		return nil, "", &OAuthError{Status: 400, Code: "invalid_redirect_uri", Description: "At least one redirect_uri is required"}
	}
	cleanRedirects := make([]string, 0, len(req.RedirectURIs))
	for _, uri := range req.RedirectURIs {
		trimmed := strings.TrimSpace(uri)
		if err := ValidateRedirectURI(trimmed); err != nil {
			return nil, "", &OAuthError{Status: 400, Code: "invalid_redirect_uri", Description: err.Error()}
		}
		if !slices.Contains(cleanRedirects, trimmed) {
			cleanRedirects = append(cleanRedirects, trimmed)
		}
	}

	authMethod := strings.ToLower(strings.TrimSpace(req.TokenEndpointAuthMethod))
	if authMethod == "" {
		authMethod = "none"
	}
	switch authMethod {
	case "none", "client_secret_post", "client_secret_basic":
	default:
		return nil, "", &OAuthError{Status: 400, Code: "invalid_client_metadata", Description: "Unsupported token_endpoint_auth_method"}
	}

	grantTypes := make([]string, 0, len(req.GrantTypes))
	for _, gt := range req.GrantTypes {
		gt = strings.TrimSpace(gt)
		if gt == "authorization_code" || gt == "refresh_token" {
			if !slices.Contains(grantTypes, gt) {
				grantTypes = append(grantTypes, gt)
			}
		}
	}
	if len(grantTypes) == 0 {
		grantTypes = []string{"authorization_code", "refresh_token"}
	}

	respTypes := []string{"code"}
	if len(req.ResponseTypes) > 0 && !slices.Contains(req.ResponseTypes, "code") {
		return nil, "", &OAuthError{Status: 400, Code: "invalid_client_metadata", Description: "Only response_type=code is supported"}
	}

	clientName := strings.TrimSpace(req.ClientName)
	if clientName == "" {
		clientName = "MCP Client"
	}
	if len(clientName) > 80 {
		clientName = clientName[:80]
	}

	snap := s.cfg.Snapshot()
	scopes := s.normalizeRequestedScopes(req.Scope, snap)
	clientID := "bmcp_cli_" + randomHex(16)
	rawSecret := ""
	secretHash := ""
	if authMethod == "client_secret_post" || authMethod == "client_secret_basic" {
		rawSecret = "bmcp_sec_" + randomHex(32)
		secretHash = sha256Hex(rawSecret)
	}

	client := &Client{
		ClientID:                clientID,
		ClientSecretHash:        secretHash,
		ClientName:              clientName,
		RedirectURIs:            cleanRedirects,
		GrantTypes:              grantTypes,
		ResponseTypes:           respTypes,
		TokenEndpointAuthMethod: authMethod,
		Scopes:                  scopes,
		Dynamic:                 dynamic,
		CreatedAt:               time.Now().UTC().Format(time.RFC3339),
	}

	s.mu.Lock()
	if dynamic {
		s.evictDynamicClientIfFullLocked()
	}
	s.clients[clientID] = client
	err := s.persistLocked()
	s.mu.Unlock()
	if err != nil {
		return nil, "", &OAuthError{Status: 500, Code: "server_error", Description: "Failed to persist client"}
	}
	s.recordAudit("oauth_client_registered", 201, client.ClientName+" ("+client.ClientID+")")
	s.notify()
	return client, rawSecret, nil
}

func (s *Server) evictDynamicClientIfFullLocked() {
	dynCount := 0
	for _, c := range s.clients {
		if c.Dynamic {
			dynCount++
		}
	}
	if dynCount < maxDynamicClients {
		return
	}
	activeClients := make(map[string]bool)
	nowSec := time.Now().Unix()
	for _, sess := range s.sessions {
		if !sess.Used && sess.ExpiresAt > nowSec {
			activeClients[sess.ClientID] = true
		}
	}
	var victim *Client
	for _, c := range s.clients {
		if !c.Dynamic || activeClients[c.ClientID] {
			continue
		}
		if victim == nil || c.CreatedAt < victim.CreatedAt {
			victim = c
		}
	}
	if victim == nil {
		for _, c := range s.clients {
			if !c.Dynamic {
				continue
			}
			if victim == nil || c.CreatedAt < victim.CreatedAt {
				victim = c
			}
		}
	}
	if victim != nil {
		delete(s.clients, victim.ClientID)
	}
}

func (s *Server) DeleteClient(clientID string) error {
	target := strings.TrimSpace(clientID)
	s.mu.Lock()
	if _, ok := s.clients[target]; !ok {
		s.mu.Unlock()
		return errors.New("client not found")
	}
	delete(s.clients, target)
	s.revokeByClientLocked(target)
	err := s.persistLocked()
	s.mu.Unlock()
	if err != nil {
		return err
	}
	s.recordAudit("oauth_client_deleted", 200, target)
	s.notify()
	return nil
}

func (s *Server) revokeByClientLocked(clientID string) {
	for hash, sess := range s.sessions {
		if sess.ClientID == clientID {
			if sess.ActiveAccessJTI != "" {
				s.revokedJTIs[sess.ActiveAccessJTI] = sess.AccessExpiresAt
			}
			delete(s.sessions, hash)
		}
	}
	for hash, ac := range s.authCodes {
		if ac.ClientID == clientID {
			delete(s.authCodes, hash)
		}
	}
	for id, p := range s.pendingAuths {
		if p.ClientID == clientID {
			delete(s.pendingAuths, id)
		}
	}
}

func (s *Server) revokeFamilyLocked(familyID string) int {
	if familyID == "" {
		return 0
	}
	count := 0
	for hash, sess := range s.sessions {
		if sess.FamilyID == familyID {
			if sess.ActiveAccessJTI != "" {
				s.revokedJTIs[sess.ActiveAccessJTI] = sess.AccessExpiresAt
			}
			delete(s.sessions, hash)
			count++
		}
	}
	return count
}

func (s *Server) GetClient(clientID string) (*Client, bool) {
	s.mu.Lock()
	c, ok := s.clients[clientID]
	s.mu.Unlock()
	return c, ok
}

func (s *Server) CreatePendingAuth(client *Client, redirectURI, scope, state, codeChallenge, resource, issuer, remoteIP string) (*PendingAuth, error) {
	now := time.Now()
	p := &PendingAuth{
		ID:                  "auth_" + randomHex(16),
		CSRFToken:           randomHex(24),
		ClientID:            client.ClientID,
		ClientName:          client.ClientName,
		RedirectURI:         redirectURI,
		Scope:               scope,
		State:               state,
		CodeChallenge:       codeChallenge,
		CodeChallengeMethod: "S256",
		Resource:            resource,
		Issuer:              issuer,
		RemoteIP:            remoteIP,
		CreatedAt:           now,
		ExpiresAt:           now.Add(pendingAuthTTL),
	}

	s.mu.Lock()
	s.pruneLocked(now)
	if len(s.pendingAuths) >= maxPendingAuths {
		var oldestID string
		var oldestTime time.Time
		for id, cur := range s.pendingAuths {
			if oldestID == "" || cur.CreatedAt.Before(oldestTime) {
				oldestID = id
				oldestTime = cur.CreatedAt
			}
		}
		if oldestID != "" {
			delete(s.pendingAuths, oldestID)
		}
	}
	s.pendingAuths[p.ID] = p
	summary := toPendingSummary(p)
	s.mu.Unlock()

	s.notify()
	s.notifyPending(summary)
	return p, nil
}

func (s *Server) GetPendingAuth(id string) (*PendingAuth, bool) {
	s.mu.Lock()
	s.pruneLocked(time.Now())
	p, ok := s.pendingAuths[id]
	if !ok {
		s.mu.Unlock()
		return nil, false
	}
	cp := *p
	s.mu.Unlock()
	return &cp, true
}

func (s *Server) mintAuthCodeLocked(p *PendingAuth) string {
	now := time.Now()
	s.pruneLocked(now)
	if len(s.authCodes) >= maxAuthCodes {
		for h := range s.authCodes {
			delete(s.authCodes, h)
			break
		}
	}
	code := "bmcp_code_" + randomHex(24)
	hash := sha256Hex(code)
	s.authCodes[hash] = &AuthCode{
		Hash:          hash,
		ClientID:      p.ClientID,
		RedirectURI:   p.RedirectURI,
		Scope:         p.Scope,
		CodeChallenge: p.CodeChallenge,
		Resource:      p.Resource,
		Issuer:        p.Issuer,
		Subject:       "owner",
		ExpiresAt:     now.Add(authCodeTTL),
	}
	return code
}

// DecidePendingAuth approves or denies an in-flight OAuth request from the Local Console.
func (s *Server) DecidePendingAuth(id string, approve bool) (bool, PendingAuthSummary, error) {
	s.mu.Lock()
	s.pruneLocked(time.Now())
	p, ok := s.pendingAuths[id]
	if !ok || p.Decision != "" {
		s.mu.Unlock()
		return false, PendingAuthSummary{}, nil
	}
	summary := toPendingSummary(p)
	if approve {
		code := s.mintAuthCodeLocked(p)
		p.Decision = "approved"
		p.IssuedCode = code
		p.RedirectResult = appendQueryParams(p.RedirectURI, map[string]string{
			"code":  code,
			"state": p.State,
		})
	} else {
		p.Decision = "denied"
		p.RedirectResult = appendQueryParams(p.RedirectURI, map[string]string{
			"error":             "access_denied",
			"error_description": "Authorization denied by owner",
			"state":             p.State,
		})
	}
	s.mu.Unlock()

	if approve {
		s.recordAudit("oauth_auth_approved", 200, summary.ClientName+" (console)")
	} else {
		s.recordAudit("oauth_auth_denied", 200, summary.ClientName+" (console)")
	}
	s.notify()
	return true, summary, nil
}

// SubmitConsentForm handles POST /oauth/authorize consent submissions with CSRF + brute-force checks.
func (s *Server) SubmitConsentForm(id, csrfToken, action, secret string, snap config.Snapshot) (redirectURL string, errMsg string, status int) {
	s.mu.Lock()
	s.pruneLocked(time.Now())
	p, ok := s.pendingAuths[id]
	if !ok {
		s.mu.Unlock()
		return "", "Authorization request expired or not found.", 400
	}
	if !constantTimeEqualSHA256(csrfToken, p.CSRFToken) {
		s.mu.Unlock()
		return "", "Invalid CSRF token. Please reload the authorization page.", 403
	}
	if p.Decision != "" {
		res := p.RedirectResult
		delete(s.pendingAuths, id)
		s.mu.Unlock()
		s.notify()
		return res, "", 302
	}
	if action == "deny" {
		res := appendQueryParams(p.RedirectURI, map[string]string{
			"error":             "access_denied",
			"error_description": "Authorization denied by owner",
			"state":             p.State,
		})
		clientName := p.ClientName
		delete(s.pendingAuths, id)
		s.mu.Unlock()
		s.recordAudit("oauth_auth_denied", 200, clientName+" (consent page)")
		s.notify()
		return res, "", 302
	}
	if p.FailedAttempts >= maxSecretAttempts {
		s.mu.Unlock()
		return "", "Too many invalid attempts. Please restart authorization.", 429
	}
	if !VerifyOwnerSecret(secret, snap) {
		p.FailedAttempts++
		remaining := maxSecretAttempts - p.FailedAttempts
		clientName := p.ClientName
		s.mu.Unlock()
		s.recordAudit("oauth_auth_failed", 401, fmt.Sprintf("%s (bad secret, %d left)", clientName, remaining))
		if remaining <= 0 {
			return "", "Too many invalid attempts. Please restart authorization.", 429
		}
		return "", "Invalid BridgeMCP token or owner passphrase.", 401
	}

	code := s.mintAuthCodeLocked(p)
	res := appendQueryParams(p.RedirectURI, map[string]string{
		"code":  code,
		"state": p.State,
	})
	clientName := p.ClientName
	delete(s.pendingAuths, id)
	s.mu.Unlock()

	s.recordAudit("oauth_auth_approved", 200, clientName+" (consent page)")
	s.notify()
	return res, "", 302
}

// PollPendingAuth allows the consent page to auto-redirect once approved/denied in the Local Console.
func (s *Server) PollPendingAuth(id, csrfToken string) (decision string, redirectURL string, ok bool) {
	s.mu.Lock()
	s.pruneLocked(time.Now())
	p, exists := s.pendingAuths[id]
	if !exists {
		s.mu.Unlock()
		return "expired", "", false
	}
	if !constantTimeEqualSHA256(csrfToken, p.CSRFToken) {
		s.mu.Unlock()
		return "forbidden", "", false
	}
	if p.Decision == "" {
		s.mu.Unlock()
		return "pending", "", true
	}
	decision = p.Decision
	redirectURL = p.RedirectResult
	delete(s.pendingAuths, id)
	s.mu.Unlock()
	s.notify()
	return decision, redirectURL, true
}

func (s *Server) authenticateClientLocked(clientID, clientSecret string) (*Client, *OAuthError) {
	c, ok := s.clients[clientID]
	if !ok {
		return nil, &OAuthError{Status: 401, Code: "invalid_client", Description: "Unknown client_id"}
	}
	if c.TokenEndpointAuthMethod == "none" {
		return c, nil
	}
	if clientSecret == "" || !constantTimeEqualSHA256(sha256Hex(clientSecret), c.ClientSecretHash) {
		return nil, &OAuthError{Status: 401, Code: "invalid_client", Description: "Invalid client credentials"}
	}
	return c, nil
}

func (s *Server) issueTokensLocked(client *Client, familyID, issuer, resource, scope, subject string, snap config.Snapshot) (TokenResponse, error) {
	now := time.Now()
	nowSec := now.Unix()
	accessTTL := snap.OAuth.AccessTokenTTLSec
	if accessTTL < 300 {
		accessTTL = 3600
	}
	refreshTTL := snap.OAuth.RefreshTokenTTLSec
	if refreshTTL < 3600 {
		refreshTTL = 2592000
	}

	jti := "jti_" + randomHex(16)
	accessExp := nowSec + accessTTL
	claims := map[string]any{
		"iss":       issuer,
		"sub":       subject,
		"aud":       resource,
		"exp":       accessExp,
		"iat":       nowSec,
		"nbf":       nowSec,
		"jti":       jti,
		"client_id": client.ClientID,
		"scope":     scope,
	}
	accessJWT, err := s.keys.SignJWT(claims)
	if err != nil {
		return TokenResponse{}, err
	}

	refreshToken := "bmcp_rt_" + randomHex(32)
	refreshHash := sha256Hex(refreshToken)
	if familyID == "" {
		familyID = "fam_" + randomHex(12)
	}
	s.sessions[refreshHash] = &RefreshSession{
		TokenHash:       refreshHash,
		FamilyID:        familyID,
		ClientID:        client.ClientID,
		ClientName:      client.ClientName,
		Issuer:          issuer,
		Resource:        resource,
		Scope:           scope,
		Subject:         subject,
		ActiveAccessJTI: jti,
		AccessExpiresAt: accessExp,
		CreatedAt:       now.UTC().Format(time.RFC3339),
		ExpiresAt:       nowSec + refreshTTL,
	}
	client.LastUsedAt = now.UTC().Format(time.RFC3339)

	if err := s.persistLocked(); err != nil {
		return TokenResponse{}, err
	}
	return TokenResponse{
		AccessToken:  accessJWT,
		TokenType:    "Bearer",
		ExpiresIn:    accessTTL,
		RefreshToken: refreshToken,
		Scope:        scope,
	}, nil
}

// ExchangeAuthCode validates an authorization code + PKCE S256 verifier and mints tokens.
func (s *Server) ExchangeAuthCode(clientID, clientSecret, rawCode, redirectURI, codeVerifier, resource string, snap config.Snapshot) (TokenResponse, *OAuthError) {
	if rawCode == "" || codeVerifier == "" {
		return TokenResponse{}, &OAuthError{Status: 400, Code: "invalid_request", Description: "code and code_verifier are required"}
	}
	hash := sha256Hex(rawCode)

	s.mu.Lock()
	s.pruneLocked(time.Now())
	client, authErr := s.authenticateClientLocked(clientID, clientSecret)
	if authErr != nil {
		s.mu.Unlock()
		return TokenResponse{}, authErr
	}
	ac, ok := s.authCodes[hash]
	if !ok {
		s.mu.Unlock()
		return TokenResponse{}, &OAuthError{Status: 400, Code: "invalid_grant", Description: "Invalid or expired authorization code"}
	}
	if ac.Used {
		familyID := ac.IssuedFamilyID
		s.revokeFamilyLocked(familyID)
		_ = s.persistLocked()
		s.mu.Unlock()
		s.recordAudit("oauth_code_replay_detected", 400, client.ClientID)
		s.notify()
		return TokenResponse{}, &OAuthError{Status: 400, Code: "invalid_grant", Description: "Authorization code has already been used"}
	}
	if ac.ClientID != client.ClientID {
		s.mu.Unlock()
		return TokenResponse{}, &OAuthError{Status: 400, Code: "invalid_grant", Description: "Authorization code was issued to another client"}
	}
	if redirectURI != "" && redirectURI != ac.RedirectURI {
		s.mu.Unlock()
		return TokenResponse{}, &OAuthError{Status: 400, Code: "invalid_grant", Description: "redirect_uri mismatch"}
	}
	if resource != "" && strings.TrimRight(resource, "/") != strings.TrimRight(ac.Resource, "/") {
		s.mu.Unlock()
		return TokenResponse{}, &OAuthError{Status: 400, Code: "invalid_target", Description: "resource mismatch"}
	}
	if !VerifyPKCES256(codeVerifier, ac.CodeChallenge) {
		s.mu.Unlock()
		return TokenResponse{}, &OAuthError{Status: 400, Code: "invalid_grant", Description: "Invalid PKCE code_verifier"}
	}

	ac.Used = true
	familyID := "fam_" + randomHex(12)
	ac.IssuedFamilyID = familyID
	resp, err := s.issueTokensLocked(client, familyID, ac.Issuer, ac.Resource, ac.Scope, ac.Subject, snap)
	s.mu.Unlock()
	if err != nil {
		return TokenResponse{}, &OAuthError{Status: 500, Code: "server_error", Description: "Failed to issue tokens"}
	}
	s.recordAudit("oauth_token_issued", 200, client.ClientName)
	s.notify()
	return resp, nil
}

// ExchangeRefreshToken performs single-use refresh token rotation with family reuse detection.
func (s *Server) ExchangeRefreshToken(clientID, clientSecret, rawRefresh, resource string, snap config.Snapshot) (TokenResponse, *OAuthError) {
	if rawRefresh == "" {
		return TokenResponse{}, &OAuthError{Status: 400, Code: "invalid_request", Description: "refresh_token is required"}
	}
	hash := sha256Hex(rawRefresh)

	s.mu.Lock()
	s.pruneLocked(time.Now())
	client, authErr := s.authenticateClientLocked(clientID, clientSecret)
	if authErr != nil {
		s.mu.Unlock()
		return TokenResponse{}, authErr
	}
	sess, ok := s.sessions[hash]
	if !ok {
		s.mu.Unlock()
		return TokenResponse{}, &OAuthError{Status: 400, Code: "invalid_grant", Description: "Invalid or expired refresh token"}
	}
	if sess.ClientID != client.ClientID {
		s.mu.Unlock()
		return TokenResponse{}, &OAuthError{Status: 400, Code: "invalid_grant", Description: "Refresh token was issued to another client"}
	}
	if sess.Used {
		familyID := sess.FamilyID
		s.revokeFamilyLocked(familyID)
		_ = s.persistLocked()
		s.mu.Unlock()
		s.recordAudit("oauth_reuse_detected", 400, client.ClientName+" ("+familyID+")")
		s.notify()
		return TokenResponse{}, &OAuthError{Status: 400, Code: "invalid_grant", Description: "Refresh token reuse detected; session revoked"}
	}
	if resource != "" && strings.TrimRight(resource, "/") != strings.TrimRight(sess.Resource, "/") {
		s.mu.Unlock()
		return TokenResponse{}, &OAuthError{Status: 400, Code: "invalid_target", Description: "resource mismatch"}
	}

	sess.Used = true
	sess.UsedAt = time.Now().Unix()
	if sess.ActiveAccessJTI != "" {
		s.revokedJTIs[sess.ActiveAccessJTI] = sess.AccessExpiresAt
	}
	resp, err := s.issueTokensLocked(client, sess.FamilyID, sess.Issuer, sess.Resource, sess.Scope, sess.Subject, snap)
	s.mu.Unlock()
	if err != nil {
		return TokenResponse{}, &OAuthError{Status: 500, Code: "server_error", Description: "Failed to rotate tokens"}
	}
	s.recordAudit("oauth_token_refreshed", 200, client.ClientName)
	s.notify()
	return resp, nil
}

// RevokeToken revokes a refresh token family or an ES256 access token JTI (RFC 7009).
func (s *Server) RevokeToken(rawToken string) {
	trimmed := strings.TrimSpace(rawToken)
	if trimmed == "" {
		return
	}
	changed := false
	detail := ""

	if security.LooksLikeJWT(trimmed) {
		if claims, err := s.keys.VerifyJWT(trimmed); err == nil {
			jti, _ := claims["jti"].(string)
			if jti != "" {
				exp := numericClaimInt64(claims, "exp")
				if exp == 0 {
					exp = time.Now().Add(24 * time.Hour).Unix()
				}
				s.mu.Lock()
				s.revokedJTIs[jti] = exp
				_ = s.persistLocked()
				s.mu.Unlock()
				changed = true
				detail = "access_token"
			}
		}
	} else {
		hash := sha256Hex(trimmed)
		s.mu.Lock()
		if sess, ok := s.sessions[hash]; ok {
			s.revokeFamilyLocked(sess.FamilyID)
			_ = s.persistLocked()
			changed = true
			detail = sess.ClientName
		}
		s.mu.Unlock()
	}

	if changed {
		s.recordAudit("oauth_token_revoked", 200, detail)
		s.notify()
	}
}

// RevokeSession revokes a single token family from the Local Console.
func (s *Server) RevokeSession(familyID string) bool {
	s.mu.Lock()
	removed := s.revokeFamilyLocked(familyID)
	if removed > 0 {
		_ = s.persistLocked()
	}
	s.mu.Unlock()
	if removed > 0 {
		s.recordAudit("oauth_token_revoked", 200, familyID)
		s.notify()
		return true
	}
	return false
}

// RevokeAllSessions revokes all active sessions and their active access token JTIs.
func (s *Server) RevokeAllSessions() int {
	s.mu.Lock()
	families := make(map[string]bool)
	for _, sess := range s.sessions {
		families[sess.FamilyID] = true
		if sess.ActiveAccessJTI != "" {
			s.revokedJTIs[sess.ActiveAccessJTI] = sess.AccessExpiresAt
		}
	}
	s.sessions = make(map[string]*RefreshSession)
	_ = s.persistLocked()
	s.mu.Unlock()

	if len(families) > 0 {
		s.recordAudit("oauth_all_sessions_revoked", 200, fmt.Sprintf("%d session(s)", len(families)))
		s.notify()
	}
	return len(families)
}

// RotateSigningKey generates a fresh ES256 keypair, immediately invalidating old JWTs.
func (s *Server) RotateSigningKey() (string, error) {
	kid, err := s.keys.Rotate()
	if err != nil {
		return "", err
	}
	s.recordAudit("oauth_key_rotated", 200, kid)
	s.notify()
	return kid, nil
}

// KeyID returns the active ES256 key identifier.
func (s *Server) KeyID() string {
	return s.keys.KeyID()
}

// JWKS returns the public JWKS document for the built-in server.
func (s *Server) JWKS() map[string]any {
	return s.keys.JWKS()
}

func numericClaimInt64(claims map[string]any, key string) int64 {
	switch v := claims[key].(type) {
	case float64:
		return int64(v)
	case int64:
		return v
	default:
		return 0
	}
}

func trimSlash(u string) string {
	return strings.TrimRight(u, "/")
}

// VerifyAccessToken validates an ES256 JWT issued by this built-in OAuth 2.1 server.
func (s *Server) VerifyAccessToken(token string, oauth config.OAuthConfig, expectedIssuer, expectedResourceURL string) security.OAuthVerifyResult {
	if !security.LooksLikeJWT(token) {
		return security.OAuthVerifyResult{Status: 401, ErrCode: "invalid_token", Description: "Token is not a valid JWT"}
	}
	claims, err := s.keys.VerifyJWT(token)
	if err != nil {
		return security.OAuthVerifyResult{Status: 401, ErrCode: "invalid_token", Description: err.Error()}
	}

	nowSec := time.Now().Unix()
	skew := oauth.ClockSkewSec
	exp := numericClaimInt64(claims, "exp")
	if exp == 0 {
		return security.OAuthVerifyResult{Status: 401, ErrCode: "invalid_token", Description: "JWT missing required exp claim"}
	}
	if exp+skew < nowSec {
		return security.OAuthVerifyResult{Status: 401, ErrCode: "invalid_token", Description: "JWT has expired"}
	}
	if nbf := numericClaimInt64(claims, "nbf"); nbf > 0 && nbf-skew > nowSec {
		return security.OAuthVerifyResult{Status: 401, ErrCode: "invalid_token", Description: "JWT is not yet valid"}
	}

	if expectedIssuer != "" {
		tokenIss, _ := claims["iss"].(string)
		if trimSlash(tokenIss) != trimSlash(expectedIssuer) {
			return security.OAuthVerifyResult{Status: 401, ErrCode: "invalid_token", Description: "JWT issuer mismatch"}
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
				if str, ok := item.(string); ok {
					audList = append(audList, trimSlash(str))
				}
			}
		}
		if !slices.Contains(audList, normExpected) {
			return security.OAuthVerifyResult{Status: 401, ErrCode: "invalid_token", Description: "JWT audience mismatch"}
		}
	}

	jti, _ := claims["jti"].(string)
	clientID, _ := claims["client_id"].(string)
	s.mu.Lock()
	if jti != "" {
		if _, revoked := s.revokedJTIs[jti]; revoked {
			s.mu.Unlock()
			return security.OAuthVerifyResult{Status: 401, ErrCode: "invalid_token", Description: "Token has been revoked"}
		}
	}
	if clientID != "" {
		if _, exists := s.clients[clientID]; !exists {
			s.mu.Unlock()
			return security.OAuthVerifyResult{Status: 401, ErrCode: "invalid_token", Description: "OAuth client no longer exists"}
		}
	}
	s.mu.Unlock()

	if len(oauth.RequiredScopes) > 0 {
		tokenScopes := make(map[string]bool)
		if sc, ok := claims["scope"].(string); ok {
			for _, tok := range strings.Fields(sc) {
				tokenScopes[tok] = true
			}
		}
		var missing []string
		for _, req := range oauth.RequiredScopes {
			if !tokenScopes[req] {
				missing = append(missing, req)
			}
		}
		if len(missing) > 0 {
			return security.OAuthVerifyResult{
				Status:      403,
				ErrCode:     "insufficient_scope",
				Description: "Missing required scope(s): " + strings.Join(missing, " "),
			}
		}
	}

	return security.OAuthVerifyResult{OK: true, Claims: claims}
}

func toPendingSummary(p *PendingAuth) PendingAuthSummary {
	scopes := strings.Fields(p.Scope)
	if scopes == nil {
		scopes = make([]string, 0)
	}
	return PendingAuthSummary{
		ID:          p.ID,
		ClientID:    p.ClientID,
		ClientName:  p.ClientName,
		RedirectURI: p.RedirectURI,
		Scopes:      scopes,
		Resource:    p.Resource,
		RemoteIP:    p.RemoteIP,
		CreatedAt:   p.CreatedAt.UTC().Format(time.RFC3339),
		ExpiresAt:   p.ExpiresAt.UTC().Format(time.RFC3339),
	}
}

// Snapshot returns a UI-safe snapshot with guaranteed non-nil slices.
func (s *Server) Snapshot() ServerSnapshot {
	s.mu.Lock()
	s.pruneLocked(time.Now())

	clients := make([]ClientSummary, 0, len(s.clients))
	for _, c := range s.clients {
		redirects := make([]string, len(c.RedirectURIs))
		copy(redirects, c.RedirectURIs)
		scopes := make([]string, len(c.Scopes))
		copy(scopes, c.Scopes)
		clients = append(clients, ClientSummary{
			ClientID:                c.ClientID,
			ClientName:              c.ClientName,
			RedirectURIs:            redirects,
			TokenEndpointAuthMethod: c.TokenEndpointAuthMethod,
			Scopes:                  scopes,
			Dynamic:                 c.Dynamic,
			CreatedAt:               c.CreatedAt,
			LastUsedAt:              c.LastUsedAt,
		})
	}
	sort.Slice(clients, func(i, j int) bool { return clients[i].CreatedAt > clients[j].CreatedAt })

	latestByFamily := make(map[string]*RefreshSession)
	for _, sess := range s.sessions {
		if sess.Used {
			continue
		}
		prev, ok := latestByFamily[sess.FamilyID]
		if !ok || sess.ExpiresAt > prev.ExpiresAt {
			latestByFamily[sess.FamilyID] = sess
		}
	}
	sessions := make([]SessionSummary, 0, len(latestByFamily))
	for _, sess := range latestByFamily {
		sessions = append(sessions, SessionSummary{
			FamilyID:   sess.FamilyID,
			ClientID:   sess.ClientID,
			ClientName: sess.ClientName,
			Scope:      sess.Scope,
			Resource:   sess.Resource,
			CreatedAt:  sess.CreatedAt,
			ExpiresAt:  time.Unix(sess.ExpiresAt, 0).UTC().Format(time.RFC3339),
		})
	}
	sort.Slice(sessions, func(i, j int) bool { return sessions[i].CreatedAt > sessions[j].CreatedAt })

	pending := make([]PendingAuthSummary, 0, len(s.pendingAuths))
	for _, p := range s.pendingAuths {
		if p.Decision == "" {
			pending = append(pending, toPendingSummary(p))
		}
	}
	sort.Slice(pending, func(i, j int) bool { return pending[i].CreatedAt < pending[j].CreatedAt })
	s.mu.Unlock()

	return ServerSnapshot{
		KeyID:                 s.keys.KeyID(),
		Clients:               clients,
		Sessions:              sessions,
		PendingAuthorizations: pending,
	}
}
