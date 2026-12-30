package oauthserver

import (
	"crypto/subtle"
	"net/http"
	"regexp"
	"strings"
	"time"

	"bridgemcp/internal/config"
	"bridgemcp/internal/security"
)

const maxAuthParamBytes = 512

var pkceChallengeRE = regexp.MustCompile(`^[A-Za-z0-9_-]{43,128}$`)

func isSecureRequest(r *http.Request) bool {
	return r.TLS != nil ||
		strings.HasPrefix(strings.ToLower(r.Header.Get("X-Forwarded-Proto")), "https") ||
		r.Header.Get("CF-Connecting-IP") != ""
}

func (s *Server) setCSRFCookie(w http.ResponseWriter, r *http.Request, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     csrfCookieName,
		Value:    token,
		Path:     "/oauth/authorize",
		MaxAge:   int(pendingAuthTTL.Seconds()),
		HttpOnly: true,
		Secure:   isSecureRequest(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) clearCSRFCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     csrfCookieName,
		Value:    "",
		Path:     "/oauth/authorize",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   isSecureRequest(r),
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
	if !s.limiter.Allow("authget:"+ClientIP(r), 30, time.Minute) {
		renderErrorPage(w, http.StatusTooManyRequests, "Too Many Requests", "Please wait a moment before starting another authorization request.")
		return
	}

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

	if len(state) > maxAuthParamBytes || len(scopeRaw) > maxAuthParamBytes || len(resourceRaw) > maxAuthParamBytes {
		renderErrorPage(w, http.StatusBadRequest, "Invalid Request", "Authorization parameters exceed maximum allowed length.")
		return
	}
	if responseType != "code" {
		redirectErr("unsupported_response_type", "Only response_type=code is supported")
		return
	}
	if codeChallengeMethod != "S256" || !pkceChallengeRE.MatchString(codeChallenge) {
		redirectErr("invalid_request", "PKCE with valid S256 code_challenge is required")
		return
	}

	expectedResource := security.ResolveResourceURL(snap, r, s.port())
	resource := expectedResource
	if resourceRaw != "" {
		if trimSlash(resourceRaw) != trimSlash(expectedResource) {
			redirectErr("invalid_target", "Requested resource does not match this MCP endpoint")
			return
		}
		resource = trimSlash(resourceRaw)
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
		s.clearCSRFCookie(w, r)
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
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if _, ok := s.guardEnabled(w, r); !ok {
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeOAuthError(w, http.StatusMethodNotAllowed, "invalid_request", "Method not allowed")
		return
	}
	if !s.limiter.Allow("authstat:"+ClientIP(r), 120, time.Minute) {
		writeOAuthError(w, http.StatusTooManyRequests, "slow_down", "Too many status requests")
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
