package oauthserver

import (
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"bridgemcp/internal/config"
	"bridgemcp/internal/security"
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

func (s *Server) handleAuthServerMetadata(w http.ResponseWriter, r *http.Request) {
	applyDiscoveryCORS(w)
	snap, ok := s.guardEnabled(w, r)
	if !ok {
		return
	}
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET, OPTIONS")
		writeOAuthError(w, http.StatusMethodNotAllowed, "invalid_request", "Method not allowed")
		return
	}

	issuer := security.ResolveIssuer(snap, r, s.port())
	scopes := make([]string, len(snap.OAuth.RequiredScopes))
	copy(scopes, snap.OAuth.RequiredScopes)
	if len(scopes) == 0 {
		scopes = []string{defaultScope}
	}

	meta := map[string]any{
		"issuer":                                issuer,
		"authorization_endpoint":                issuer + "/oauth/authorize",
		"token_endpoint":                        issuer + "/oauth/token",
		"revocation_endpoint":                   issuer + "/oauth/revoke",
		"jwks_uri":                              issuer + "/.well-known/jwks.json",
		"response_types_supported":              []string{"code"},
		"response_modes_supported":              []string{"query"},
		"grant_types_supported":                 []string{"authorization_code", "refresh_token"},
		"code_challenge_methods_supported":      []string{"S256"},
		"token_endpoint_auth_methods_supported": []string{"none", "client_secret_post", "client_secret_basic"},
		"scopes_supported":                      scopes,
		"service_documentation":                 "https://github.com/hidayat-dev/BridgeMCP",
	}
	if snap.OAuth.AllowDynamicRegistration {
		meta["registration_endpoint"] = issuer + "/oauth/register"
	}
	writeJSON(w, http.StatusOK, meta)
}

func (s *Server) handleJWKS(w http.ResponseWriter, r *http.Request) {
	applyDiscoveryCORS(w)
	if _, ok := s.guardEnabled(w, r); !ok {
		return
	}
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET, OPTIONS")
		writeOAuthError(w, http.StatusMethodNotAllowed, "invalid_request", "Method not allowed")
		return
	}
	writeJSON(w, http.StatusOK, s.keys.JWKS())
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	snap, ok := s.guardEnabled(w, r)
	if !ok {
		return
	}
	security.ApplySecurityHeaders(w, r.Header.Get("Origin"), snap)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST, OPTIONS")
		writeOAuthError(w, http.StatusMethodNotAllowed, "invalid_request", "Method not allowed")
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

	raw, err := io.ReadAll(io.LimitReader(r.Body, maxOAuthBodyBytes+1))
	if err != nil || len(raw) > maxOAuthBodyBytes {
		writeOAuthError(w, http.StatusRequestEntityTooLarge, "invalid_request", "Payload too large")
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

func (s *Server) setCSRFCookie(w http.ResponseWriter, r *http.Request, token string) {
	secure := r.TLS != nil || strings.HasPrefix(strings.ToLower(r.Header.Get("X-Forwarded-Proto")), "https") || r.Header.Get("CF-Connecting-IP") != ""
	http.SetCookie(w, &http.Cookie{
		Name:     csrfCookieName,
		Value:    token,
		Path:     "/oauth/authorize",
		MaxAge:   int(pendingAuthTTL.Seconds()),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) handleAuthorize(w http.ResponseWriter, r *http.Request) {
	snap, ok := s.guardEnabled(w, r)
	if !ok {
		return
	}
	switch r.Method {
	case http.MethodGet:
		s.handleAuthorizeGET(w, r, snap)
	case http.MethodPost:
		s.handleAuthorizePOST(w, r, snap)
	default:
		w.Header().Set("Allow", "GET, POST")
		renderErrorPage(w, http.StatusMethodNotAllowed, "Method Not Allowed", "Use GET or POST for /oauth/authorize.")
	}
}

func (s *Server) handleAuthorizeGET(w http.ResponseWriter, r *http.Request, snap config.Snapshot) {
	q := r.URL.Query()
	clientID := strings.TrimSpace(q.Get("client_id"))
	redirectURI := strings.TrimSpace(q.Get("redirect_uri"))
	responseType := strings.TrimSpace(q.Get("response_type"))
	codeChallenge := strings.TrimSpace(q.Get("code_challenge"))
	codeChallengeMethod := strings.TrimSpace(q.Get("code_challenge_method"))
	state := q.Get("state")
	scopeRaw := q.Get("scope")
	resourceRaw := strings.TrimSpace(q.Get("resource"))

	client, exists := s.GetClient(clientID)
	if !exists {
		renderErrorPage(w, http.StatusBadRequest, "Invalid Client", "The requested client_id is not registered with this BridgeMCP server.")
		return
	}
	if redirectURI == "" {
		if len(client.RedirectURIs) == 1 {
			redirectURI = client.RedirectURIs[0]
		} else {
			renderErrorPage(w, http.StatusBadRequest, "Missing Redirect URI", "A valid redirect_uri parameter is required.")
			return
		}
	}
	if !MatchesRegisteredRedirectURI(client.RedirectURIs, redirectURI) {
		renderErrorPage(w, http.StatusBadRequest, "Invalid Redirect URI", "The redirect_uri does not match any URI registered for this client.")
		return
	}

	redirectErr := func(code, desc string) {
		target := appendQueryParams(redirectURI, map[string]string{
			"error":             code,
			"error_description": desc,
			"state":             state,
		})
		http.Redirect(w, r, target, http.StatusFound)
	}

	if responseType != "code" {
		redirectErr("unsupported_response_type", "Only response_type=code is supported")
		return
	}
	if codeChallenge == "" || codeChallengeMethod != "S256" {
		redirectErr("invalid_request", "PKCE with code_challenge_method=S256 is required")
		return
	}

	expectedResource := security.ResolveResourceURL(snap, r, s.port())
	resource := expectedResource
	if resourceRaw != "" {
		if strings.TrimRight(resourceRaw, "/") != strings.TrimRight(expectedResource, "/") {
			redirectErr("invalid_target", "Requested resource does not match this MCP endpoint")
			return
		}
		resource = strings.TrimRight(resourceRaw, "/")
	}

	scopes := s.normalizeRequestedScopes(scopeRaw, snap)
	issuer := security.ResolveIssuer(snap, r, s.port())
	pending, err := s.CreatePendingAuth(client, redirectURI, strings.Join(scopes, " "), state, codeChallenge, resource, issuer, ClientIP(r))
	if err != nil {
		renderErrorPage(w, http.StatusInternalServerError, "Server Error", "Unable to start authorization request.")
		return
	}

	s.setCSRFCookie(w, r, pending.CSRFToken)
	renderConsentPage(w, http.StatusOK, consentPageData{
		RequestID:   pending.ID,
		CSRFToken:   pending.CSRFToken,
		ClientName:  pending.ClientName,
		ClientID:    pending.ClientID,
		RedirectURI: pending.RedirectURI,
		Scopes:      scopes,
		Resource:    pending.Resource,
	})
}

func (s *Server) handleAuthorizePOST(w http.ResponseWriter, r *http.Request, snap config.Snapshot) {
	if !s.limiter.Allow("authpost:"+ClientIP(r), 30, time.Minute) {
		renderErrorPage(w, http.StatusTooManyRequests, "Too Many Requests", "Please wait a moment before trying again.")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxOAuthBodyBytes)
	if err := r.ParseForm(); err != nil {
		renderErrorPage(w, http.StatusBadRequest, "Invalid Request", "Unable to parse form body.")
		return
	}
	reqID := strings.TrimSpace(r.PostFormValue("request_id"))
	formCSRF := strings.TrimSpace(r.PostFormValue("csrf_token"))
	action := strings.TrimSpace(r.PostFormValue("action"))
	secret := r.PostFormValue("secret")

	cookie, err := r.Cookie(csrfCookieName)
	if err != nil || cookie.Value == "" || subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(formCSRF)) != 1 {
		renderErrorPage(w, http.StatusForbidden, "Security Check Failed", "Missing or invalid CSRF cookie. Please restart authorization.")
		return
	}

	redirectURL, errMsg, status := s.SubmitConsentForm(reqID, formCSRF, action, secret, snap)
	if redirectURL != "" {
		http.Redirect(w, r, redirectURL, http.StatusFound)
		return
	}
	if p, ok := s.GetPendingAuth(reqID); ok {
		renderConsentPage(w, status, consentPageData{
			RequestID:   p.ID,
			CSRFToken:   p.CSRFToken,
			ClientName:  p.ClientName,
			ClientID:    p.ClientID,
			RedirectURI: p.RedirectURI,
			Scopes:      strings.Fields(p.Scope),
			Resource:    p.Resource,
			ErrorMsg:    errMsg,
		})
		return
	}
	renderErrorPage(w, status, "Authorization Error", errMsg)
}

func (s *Server) handleAuthorizeStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")
	if _, ok := s.guardEnabled(w, r); !ok {
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeOAuthError(w, http.StatusMethodNotAllowed, "invalid_request", "Method not allowed")
		return
	}
	reqID := strings.TrimSpace(r.URL.Query().Get("request_id"))
	cookie, err := r.Cookie(csrfCookieName)
	if err != nil || cookie.Value == "" || reqID == "" {
		writeJSON(w, http.StatusForbidden, map[string]string{"status": "forbidden"})
		return
	}
	decision, redirectURL, _ := s.PollPendingAuth(reqID, cookie.Value)
	if decision == "forbidden" {
		writeJSON(w, http.StatusForbidden, map[string]string{"status": "forbidden"})
		return
	}
	resp := map[string]string{"status": decision}
	if redirectURL != "" {
		resp["redirectUrl"] = redirectURL
	}
	writeJSON(w, http.StatusOK, resp)
}

func extractClientCredentials(r *http.Request) (clientID, clientSecret string, err *OAuthError) {
	bodyID := strings.TrimSpace(r.PostFormValue("client_id"))
	bodySecret := r.PostFormValue("client_secret")
	auth := r.Header.Get("Authorization")
	if strings.HasPrefix(auth, "Basic ") {
		if bodyID != "" || bodySecret != "" {
			return "", "", &OAuthError{Status: 400, Code: "invalid_request", Description: "Client credentials must not be sent in both Authorization header and body"}
		}
		decoded, decErr := base64.StdEncoding.DecodeString(strings.TrimSpace(auth[6:]))
		if decErr != nil {
			return "", "", &OAuthError{Status: 401, Code: "invalid_client", Description: "Invalid Basic Authorization header"}
		}
		idx := strings.IndexByte(string(decoded), ':')
		if idx < 0 {
			return "", "", &OAuthError{Status: 401, Code: "invalid_client", Description: "Malformed Basic Authorization header"}
		}
		user, uErr := url.QueryUnescape(string(decoded[:idx]))
		pass, pErr := url.QueryUnescape(string(decoded[idx+1:]))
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
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST, OPTIONS")
		writeOAuthError(w, http.StatusMethodNotAllowed, "invalid_request", "Method not allowed")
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
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST, OPTIONS")
		writeOAuthError(w, http.StatusMethodNotAllowed, "invalid_request", "Method not allowed")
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
