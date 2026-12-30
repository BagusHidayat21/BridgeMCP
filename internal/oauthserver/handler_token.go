package oauthserver

import (
	"encoding/base64"
	"net/http"
	"net/url"
	"strings"
	"time"

	"bridgemcp/internal/security"
)

func extractClientCredentials(r *http.Request) (clientID, clientSecret string, err *OAuthError) {
	bodyID := strings.TrimSpace(r.PostFormValue("client_id"))
	bodySecret := r.PostFormValue("client_secret")
	if scheme, encoded, ok := strings.Cut(strings.TrimSpace(r.Header.Get("Authorization")), " "); ok && strings.EqualFold(scheme, "Basic") {
		if bodyID != "" || bodySecret != "" {
			return "", "", &OAuthError{Status: 400, Code: "invalid_request", Description: "Client credentials must not be sent in both Authorization header and body"}
		}
		decoded, decErr := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
		if decErr != nil {
			return "", "", &OAuthError{Status: 401, Code: "invalid_client", Description: "Invalid Basic Authorization header"}
		}
		rawUser, rawPass, hasSep := strings.Cut(string(decoded), ":")
		if !hasSep {
			return "", "", &OAuthError{Status: 401, Code: "invalid_client", Description: "Malformed Basic Authorization header"}
		}
		user, uErr := url.QueryUnescape(rawUser)
		pass, pErr := url.QueryUnescape(rawPass)
		if uErr != nil || pErr != nil {
			return "", "", &OAuthError{Status: 401, Code: "invalid_client", Description: "Invalid percent-encoding in Basic credentials"}
		}
		return user, pass, nil
	}
	return bodyID, bodySecret, nil
}

func (s *Server) handleToken(w http.ResponseWriter, r *http.Request) {
	snap, ok := s.guardEnabled(w, r)
	if !ok {
		return
	}
	security.ApplySecurityHeaders(w, r.Header.Get("Origin"), snap)
	w.Header().Set("Pragma", "no-cache")
	if !handleCORSAndMethod(w, r, http.MethodPost) {
		return
	}
	if !s.limiter.Allow("tok:"+ClientIP(r), 60, time.Minute) {
		writeOAuthError(w, http.StatusTooManyRequests, "slow_down", "Too many token requests")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxOAuthBodyBytes)
	if err := r.ParseForm(); err != nil {
		writeOAuthError(w, http.StatusBadRequest, "invalid_request", "Invalid form payload")
		return
	}

	clientID, clientSecret, credErr := extractClientCredentials(r)
	if credErr != nil {
		writeOAuthError(w, credErr.Status, credErr.Code, credErr.Description)
		return
	}
	grantType := strings.TrimSpace(r.PostFormValue("grant_type"))
	resource := strings.TrimSpace(r.PostFormValue("resource"))

	var (
		tokResp TokenResponse
		tokErr  *OAuthError
	)
	switch grantType {
	case "authorization_code":
		tokResp, tokErr = s.ExchangeAuthCode(
			clientID,
			clientSecret,
			strings.TrimSpace(r.PostFormValue("code")),
			strings.TrimSpace(r.PostFormValue("redirect_uri")),
			strings.TrimSpace(r.PostFormValue("code_verifier")),
			resource,
			snap,
		)
	case "refresh_token":
		tokResp, tokErr = s.ExchangeRefreshToken(
			clientID,
			clientSecret,
			strings.TrimSpace(r.PostFormValue("refresh_token")),
			resource,
			snap,
		)
	default:
		tokErr = &OAuthError{Status: 400, Code: "unsupported_grant_type", Description: "Supported grant types: authorization_code, refresh_token"}
	}

	if tokErr != nil {
		writeOAuthError(w, tokErr.Status, tokErr.Code, tokErr.Description)
		return
	}
	writeJSON(w, http.StatusOK, tokResp)
}

func (s *Server) handleRevoke(w http.ResponseWriter, r *http.Request) {
	snap, ok := s.guardEnabled(w, r)
	if !ok {
		return
	}
	security.ApplySecurityHeaders(w, r.Header.Get("Origin"), snap)
	if !handleCORSAndMethod(w, r, http.MethodPost) {
		return
	}
	if !s.limiter.Allow("rev:"+ClientIP(r), 60, time.Minute) {
		writeOAuthError(w, http.StatusTooManyRequests, "slow_down", "Too many revocation requests")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxOAuthBodyBytes)
	if err := r.ParseForm(); err != nil {
		writeOAuthError(w, http.StatusBadRequest, "invalid_request", "Invalid form payload")
		return
	}
	s.RevokeToken(r.PostFormValue("token"))
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
