package oauthserver

import (
	"encoding/json"
	"net/http"

	"bridgemcp/internal/config"
)

const (
	maxOAuthBodyBytes = 64 * 1024
	csrfCookieName    = "bmcp_oauth_csrf"
)

// Register mounts all built-in OAuth 2.1 discovery, DCR, authorization, token, and revocation routes.
func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("/.well-known/oauth-authorization-server", s.handleAuthServerMetadata)
	mux.HandleFunc("/.well-known/oauth-authorization-server/mcp", s.handleAuthServerMetadata)
	mux.HandleFunc("/.well-known/jwks.json", s.handleJWKS)
	mux.HandleFunc("/oauth/register", s.handleRegister)
	mux.HandleFunc("/oauth/authorize", s.handleAuthorize)
	mux.HandleFunc("/oauth/authorize/status", s.handleAuthorizeStatus)
	mux.HandleFunc("/oauth/token", s.handleToken)
	mux.HandleFunc("/oauth/revoke", s.handleRevoke)
}

func (s *Server) port() int {
	if s.boundPort != nil {
		return s.boundPort()
	}
	return s.cfg.Snapshot().Port
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeOAuthError(w http.ResponseWriter, status int, code, desc string) {
	writeJSON(w, status, map[string]string{
		"error":             code,
		"error_description": desc,
	})
}

func (s *Server) guardEnabled(w http.ResponseWriter, r *http.Request) (config.Snapshot, bool) {
	snap := s.cfg.Snapshot()
	if !snap.IsAllowedHost(r.Host, s.port()) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Forbidden: invalid Host header"})
		return snap, false
	}
	if snap.OAuth.Mode == config.AuthBearer || snap.OAuth.Provider != config.OAuthProviderBuiltin {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Built-in OAuth 2.1 server is disabled"})
		return snap, false
	}
	return snap, true
}

func applyDiscoveryCORS(w http.ResponseWriter) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Accept, MCP-Protocol-Version")
}

// handleCORSAndMethod handles CORS preflight OPTIONS and enforces the expected HTTP method.
// It returns true when the request should proceed to the endpoint handler.
func handleCORSAndMethod(w http.ResponseWriter, r *http.Request, method string) bool {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return false
	}
	if r.Method != method {
		w.Header().Set("Allow", method+", OPTIONS")
		writeOAuthError(w, http.StatusMethodNotAllowed, "invalid_request", "Method not allowed")
		return false
	}
	return true
}
