package config

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

var validHostRE = regexp.MustCompile(`^[a-z0-9.-]+(?::\d{1,5})?$`)

func parseAuthMode(raw string) (AuthMode, error) {
	val := strings.ToLower(strings.TrimSpace(raw))
	if val == "" {
		return AuthBearer, nil
	}
	switch AuthMode(val) {
	case AuthBearer, AuthOAuth, AuthHybrid:
		return AuthMode(val), nil
	default:
		return "", fmt.Errorf("invalid MCP_AUTH_MODE %q: use bearer, oauth, or hybrid", raw)
	}
}

func parseOAuthProvider(raw, issuer, jwksURI string) (OAuthProviderMode, error) {
	val := strings.ToLower(strings.TrimSpace(raw))
	if val == "" {
		if issuer != "" || jwksURI != "" {
			return OAuthProviderExternal, nil
		}
		return OAuthProviderBuiltin, nil
	}
	switch OAuthProviderMode(val) {
	case OAuthProviderBuiltin, OAuthProviderExternal:
		return OAuthProviderMode(val), nil
	default:
		return "", fmt.Errorf("invalid MCP_OAUTH_PROVIDER %q: use builtin or external", raw)
	}
}

func clampInt64(v, minVal, maxVal int64) int64 {
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}

func clampInt(v, minVal, maxVal int) int {
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}

func validateOptionalHTTPURL(raw, label string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("%s is not a valid URL: %s", label, trimmed)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("%s must use http:// or https://", label)
	}
	return strings.TrimRight(trimmed, "/"), nil
}

func splitCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return make([]string, 0)
	}
	seen := make(map[string]bool)
	out := make([]string, 0)
	for _, p := range strings.Split(raw, ",") {
		v := strings.TrimSpace(p)
		if v == "" || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}

func parseScopes(raw string) []string {
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t' || r == '\n'
	})
	seen := make(map[string]bool)
	out := make([]string, 0)
	for _, f := range fields {
		v := strings.TrimSpace(f)
		if v == "" || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k, v := range m {
		if v {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out
}

func normalizeTunnelHost(rawInput string) (string, error) {
	trimmed := strings.TrimSpace(rawInput)
	if trimmed == "" || strings.ContainsRune(trimmed, '\x00') || strings.ContainsAny(trimmed, " \t\r\n") {
		return "", errors.New("invalid tunnel hostname")
	}
	toParse := trimmed
	if !strings.Contains(trimmed, "://") {
		toParse = "https://" + trimmed
	}
	u, err := url.Parse(toParse)
	if err != nil {
		return "", fmt.Errorf("invalid hostname format: %s", trimmed)
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return "", errors.New("hostname must be a domain or http/https URL")
	}
	host := strings.ToLower(u.Host)
	hostnameOnly := strings.ToLower(u.Hostname())
	if hostnameOnly == "" || strings.Contains(hostnameOnly, "*") ||
		hostnameOnly == "localhost" || hostnameOnly == "127.0.0.1" || hostnameOnly == "::1" {
		return "", errors.New("use a valid public domain (not localhost or wildcard)")
	}
	if !validHostRE.MatchString(host) || !strings.Contains(hostnameOnly, ".") {
		return "", fmt.Errorf("invalid hostname: %s", host)
	}
	return host, nil
}

func normalizeAllowedOrigin(rawInput string) (string, error) {
	trimmed := strings.TrimSpace(rawInput)
	if trimmed == "" || strings.ContainsRune(trimmed, '\x00') ||
		strings.ContainsAny(trimmed, " \t\r\n") || strings.Contains(trimmed, "*") {
		return "", errors.New("invalid origin (wildcard * is not allowed)")
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("invalid origin format: %s (include http:// or https://)", trimmed)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", errors.New("origin must use http:// or https://")
	}
	return u.Scheme + "://" + u.Host, nil
}
