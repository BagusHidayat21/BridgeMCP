package oauthserver

import (
	"net/http"

	"bridgemcp/internal/security"
)

func (s *Server) handleAuthServerMetadata(w http.ResponseWriter, r *http.Request) {
	applyDiscoveryCORS(w)
	snap, ok := s.guardEnabled(w, r)
	if !ok || !handleCORSAndMethod(w, r, http.MethodGet) {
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
		"service_documentation":                 "https://github.com/BagusHidayat21/BridgeMCP",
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
	if !handleCORSAndMethod(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, http.StatusOK, s.keys.JWKS())
}
