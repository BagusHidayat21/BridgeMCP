package oauthserver

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"bridgemcp/internal/security"
)

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	snap, ok := s.guardEnabled(w, r)
	if !ok {
		return
	}
	security.ApplySecurityHeaders(w, r.Header.Get("Origin"), snap)
	if !handleCORSAndMethod(w, r, http.MethodPost) {
		return
	}
	if !snap.OAuth.AllowDynamicRegistration {
		writeOAuthError(w, http.StatusForbidden, "access_denied", "Dynamic client registration is disabled")
		return
	}
	if !s.limiter.Allow("reg:"+ClientIP(r), 20, time.Minute) {
		writeOAuthError(w, http.StatusTooManyRequests, "slow_down", "Too many registration requests")
		return
	}

	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxOAuthBodyBytes))
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeOAuthError(w, http.StatusRequestEntityTooLarge, "invalid_request", "Payload too large")
			return
		}
		writeOAuthError(w, http.StatusBadRequest, "invalid_client_metadata", "Unable to read request body")
		return
	}
	var req RegisterClientRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		writeOAuthError(w, http.StatusBadRequest, "invalid_client_metadata", "Invalid JSON body")
		return
	}

	client, secret, regErr := s.RegisterClient(req, true)
	if regErr != nil {
		writeOAuthError(w, regErr.Status, regErr.Code, regErr.Description)
		return
	}

	resp := map[string]any{
		"client_id":                  client.ClientID,
		"client_id_issued_at":        time.Now().Unix(),
		"client_name":                client.ClientName,
		"redirect_uris":              client.RedirectURIs,
		"grant_types":                client.GrantTypes,
		"response_types":             client.ResponseTypes,
		"token_endpoint_auth_method": client.TokenEndpointAuthMethod,
		"scope":                      strings.Join(client.Scopes, " "),
	}
	if secret != "" {
		resp["client_secret"] = secret
		resp["client_secret_expires_at"] = 0
	}
	writeJSON(w, http.StatusCreated, resp)
}
