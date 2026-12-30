package security

import (
	"fmt"
	"net/http"
	"strings"

	"bridgemcp/internal/config"
)

// ResolveRequestOrigin derives the public scheme://host honoring reverse-proxy headers.
func ResolveRequestOrigin(r *http.Request, boundPort int) string {
	host := strings.TrimSpace(r.Host)
	if host == "" {
		host = fmt.Sprintf("127.0.0.1:%d", boundPort)
	}
	proto := "http"
	xfp := strings.ToLower(strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-Proto"), ",")[0]))
	if r.TLS != nil || xfp == "https" || r.Header.Get("CF-Connecting-IP") != "" {
		proto = "https"
	}
	return proto + "://" + host
}

// ResolveIssuer returns the configured issuer URL or the request origin for the built-in OAuth 2.1 server.
func ResolveIssuer(snap config.Snapshot, r *http.Request, boundPort int) string {
	if snap.OAuth.Issuer != "" {
		return trimSlash(snap.OAuth.Issuer)
	}
	if snap.OAuth.Provider == config.OAuthProviderBuiltin {
		return ResolveRequestOrigin(r, boundPort)
	}
	return ""
}

// ResolveResourceURL returns the configured resource URL or request-derived /mcp URL.
func ResolveResourceURL(snap config.Snapshot, r *http.Request, boundPort int) string {
	if snap.OAuth.ResourceURL != "" {
		return trimSlash(snap.OAuth.ResourceURL)
	}
	return ResolveRequestOrigin(r, boundPort) + "/mcp"
}

// ResolveMetadataURL returns the RFC 9728 metadata URL for the request.
func ResolveMetadataURL(r *http.Request, boundPort int) string {
	return ResolveRequestOrigin(r, boundPort) + "/.well-known/oauth-protected-resource"
}

// BuildProtectedResourceMetadata builds the RFC 9728 metadata JSON document.
func BuildProtectedResourceMetadata(snap config.Snapshot, r *http.Request, boundPort int) map[string]any {
	authServers := make([]string, 0)
	if iss := ResolveIssuer(snap, r, boundPort); iss != "" {
		authServers = append(authServers, iss)
	}
	meta := map[string]any{
		"resource":                 ResolveResourceURL(snap, r, boundPort),
		"authorization_servers":    authServers,
		"bearer_methods_supported": []string{"header"},
		"resource_name":            "BridgeMCP",
	}
	if len(snap.OAuth.RequiredScopes) > 0 {
		scopes := make([]string, len(snap.OAuth.RequiredScopes))
		copy(scopes, snap.OAuth.RequiredScopes)
		meta["scopes_supported"] = scopes
	} else if snap.OAuth.Provider == config.OAuthProviderBuiltin {
		meta["scopes_supported"] = []string{"mcp:tools"}
	}
	return meta
}

// BuildWWWAuthenticate formats the Bearer WWW-Authenticate header with RFC 9728 metadata hint.
func BuildWWWAuthenticate(metadataURL, errCode, desc, scope string) string {
	parts := []string{
		`realm="bridgemcp"`,
		fmt.Sprintf(`resource_metadata="%s"`, metadataURL),
	}
	if errCode != "" {
		parts = append(parts, fmt.Sprintf(`error="%s"`, errCode))
	}
	if desc != "" {
		safe := strings.NewReplacer(`"`, "", `\`, "").Replace(desc)
		parts = append(parts, fmt.Sprintf(`error_description="%s"`, safe))
	}
	if scope != "" {
		parts = append(parts, fmt.Sprintf(`scope="%s"`, scope))
	}
	return "Bearer " + strings.Join(parts, ", ")
}
