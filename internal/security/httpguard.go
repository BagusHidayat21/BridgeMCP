package security

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"bridgemcp/internal/config"
)

func writeJSONError(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func isLoopbackHostname(h string) bool {
	h = strings.ToLower(strings.TrimSpace(h))
	return h == "127.0.0.1" || h == "localhost" || h == "::1"
}

// ApplySecurityHeaders applies baseline hardening headers and CORS allowlist.
func ApplySecurityHeaders(w http.ResponseWriter, origin string, snap config.Snapshot) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if origin != "" && snap.IsAllowedOrigin(origin) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Accept, Mcp-Session-Id, MCP-Protocol-Version")
		w.Header().Set("Vary", "Origin")
	}
}

// IsLocalLoopbackRequest ensures console routes are reachable only directly from localhost.
func IsLocalLoopbackRequest(r *http.Request, boundPort int) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if host != "127.0.0.1" && host != "::1" && host != "::ffff:127.0.0.1" {
		return false
	}
	if r.Header.Get("X-Forwarded-For") != "" ||
		r.Header.Get("X-Forwarded-Host") != "" ||
		r.Header.Get("X-Forwarded-Proto") != "" ||
		r.Header.Get("CF-Connecting-IP") != "" ||
		r.Header.Get("Forwarded") != "" ||
		r.Header.Get("X-Real-IP") != "" {
		return false
	}
	reqHost, reqPort, err := net.SplitHostPort(strings.TrimSpace(r.Host))
	if err != nil {
		return false
	}
	return isLoopbackHostname(reqHost) && reqPort == strconv.Itoa(boundPort)
}

// IsValidLocalMutation adds CSRF protection (custom header + Origin check) for loopback mutations.
func IsValidLocalMutation(r *http.Request, boundPort int) bool {
	if !IsLocalLoopbackRequest(r, boundPort) {
		return false
	}
	if r.Header.Get("X-BridgeMCP-Console") != "1" {
		return false
	}
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin != "" {
		u, err := url.Parse(origin)
		if err != nil || !strings.EqualFold(u.Scheme, "http") {
			return false
		}
		return isLoopbackHostname(u.Hostname()) && u.Port() == strconv.Itoa(boundPort)
	}
	return true
}

// GuardMCPRequest enforces Host, Origin, OPTIONS, and Bearer/OAuth/Hybrid auth on /mcp.
// Returns true when the response has already been written and the caller must stop.
func GuardMCPRequest(
	ctx context.Context,
	w http.ResponseWriter,
	r *http.Request,
	snap config.Snapshot,
	boundPort int,
	verifier *OAuthVerifier,
) bool {
	origin := r.Header.Get("Origin")
	ApplySecurityHeaders(w, origin, snap)

	if !snap.IsAllowedHost(r.Host, boundPort) {
		writeJSONError(w, http.StatusForbidden, map[string]string{"error": "Forbidden: invalid Host header"})
		return true
	}
	if origin != "" && !snap.IsAllowedOrigin(origin) {
		writeJSONError(w, http.StatusForbidden, map[string]string{"error": "Forbidden: Origin not allowed"})
		return true
	}
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return true
	}

	authHeader := r.Header.Get("Authorization")
	token := ExtractBearerToken(authHeader)

	if snap.OAuth.Mode == config.AuthBearer {
		if !VerifyBearerToken(authHeader, snap.AuthToken) {
			w.Header().Set("WWW-Authenticate", `Bearer realm="bridgemcp"`)
			writeJSONError(w, http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
			return true
		}
		return false
	}

	metadataURL := ResolveMetadataURL(r, boundPort)
	if token == "" {
		w.Header().Set("WWW-Authenticate", BuildWWWAuthenticate(metadataURL, "", "", ""))
		writeJSONError(w, http.StatusUnauthorized, map[string]string{"error": "Unauthorized: Bearer token required"})
		return true
	}

	if snap.OAuth.Mode == config.AuthHybrid && !LooksLikeJWT(token) {
		if VerifyBearerToken(authHeader, snap.AuthToken) {
			return false
		}
		w.Header().Set("WWW-Authenticate", BuildWWWAuthenticate(metadataURL, "invalid_token", "Invalid static Bearer token", ""))
		writeJSONError(w, http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
		return true
	}

	if verifier == nil {
		verifier = NewOAuthVerifier()
	}
	res := verifier.VerifyAccessTokenWithIssuer(ctx, token, snap.OAuth, ResolveIssuer(snap, r, boundPort), ResolveResourceURL(snap, r, boundPort))
	if !res.OK {
		scopeHint := ""
		if res.ErrCode == "insufficient_scope" && len(snap.OAuth.RequiredScopes) > 0 {
			scopeHint = strings.Join(snap.OAuth.RequiredScopes, " ")
		}
		w.Header().Set("WWW-Authenticate", BuildWWWAuthenticate(metadataURL, res.ErrCode, res.Description, scopeHint))
		writeJSONError(w, res.Status, map[string]string{
			"error":             res.ErrCode,
			"error_description": res.Description,
		})
		return true
	}
	return false
}
