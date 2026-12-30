package oauthserver

import (
	"cmp"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"bridgemcp/internal/audit"
	"bridgemcp/internal/config"
)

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

func (s *Server) loadState() {
	raw, err := os.ReadFile(s.statePath)
	if err != nil {
		return
	}
	var st persistedState
	if err := json.Unmarshal(raw, &st); err != nil {
		slog.Warn("failed to parse persisted oauth state", "path", s.statePath, "error", err)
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
	slices.SortFunc(clients, func(a, b ClientSummary) int { return cmp.Compare(b.CreatedAt, a.CreatedAt) })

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
	slices.SortFunc(sessions, func(a, b SessionSummary) int { return cmp.Compare(b.CreatedAt, a.CreatedAt) })

	pending := make([]PendingAuthSummary, 0, len(s.pendingAuths))
	for _, p := range s.pendingAuths {
		if p.Decision == "" {
			pending = append(pending, toPendingSummary(p))
		}
	}
	slices.SortFunc(pending, func(a, b PendingAuthSummary) int { return cmp.Compare(a.CreatedAt, b.CreatedAt) })
	s.mu.Unlock()

	return ServerSnapshot{
		KeyID:                 s.keys.KeyID(),
		Clients:               clients,
		Sessions:              sessions,
		PendingAuthorizations: pending,
	}
}
