package dashboard

import (
	"net/http"
	"strings"

	"bridgemcp/internal/audit"
	"bridgemcp/internal/config"
	"bridgemcp/internal/oauthserver"
)

func (h *Handler) requireOAuthServer(w http.ResponseWriter) bool {
	if h.oauthServer == nil {
		writeError(w, http.StatusServiceUnavailable, "Built-in OAuth server unavailable")
		return false
	}
	return true
}

func (h *Handler) handleOAuthUpdate(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	optStr := func(k string) *string {
		v, ok := body[k].(string)
		if !ok {
			return nil
		}
		return &v
	}

	var scopesPtr *string
	if s, ok := body["requiredScopes"].(string); ok {
		scopesPtr = &s
	} else if arr, ok := body["requiredScopes"].([]any); ok {
		parts := make([]string, 0, len(arr))
		for _, item := range arr {
			if s, ok := item.(string); ok {
				parts = append(parts, s)
			}
		}
		joined := strings.Join(parts, " ")
		scopesPtr = &joined
	}

	var allowDCRPtr *bool
	if v, ok := body["allowDynamicRegistration"].(bool); ok {
		allowDCRPtr = &v
	}
	var accessTTLPtr *int64
	if v, ok := body["accessTokenTtlSec"].(float64); ok {
		n := int64(v)
		accessTTLPtr = &n
	}
	var refreshTTLPtr *int64
	if v, ok := body["refreshTokenTtlSec"].(float64); ok {
		n := int64(v)
		refreshTTLPtr = &n
	}
	var ownerSecretPtr *string
	if raw, present := body["ownerSecret"]; present {
		if s, ok := raw.(string); ok {
			ownerSecretPtr = &s
		}
	}

	updated, err := h.cfg.UpdateOAuth(config.OAuthPatch{
		Mode:                     optStr("mode"),
		Provider:                 optStr("provider"),
		Issuer:                   optStr("issuer"),
		JwksURI:                  optStr("jwksUri"),
		Audience:                 optStr("audience"),
		ResourceURL:              optStr("resourceUrl"),
		RequiredScopes:           scopesPtr,
		AllowDynamicRegistration: allowDCRPtr,
		AccessTokenTTLSec:        accessTTLPtr,
		RefreshTokenTTLSec:       refreshTTLPtr,
		OwnerSecret:              ownerSecretPtr,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if h.verifier != nil {
		h.verifier.ClearCache()
	}
	h.audit.Record("auth_mode_updated", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(string(updated.Mode)+":"+string(updated.Provider)))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "oauth": buildOAuthState(updated, h.oauthServer)})
}

func (h *Handler) handleOAuthAuthorizeDecide(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	if !h.requireOAuthServer(w) {
		return
	}
	id, _ := body["id"].(string)
	approve, _ := body["approve"].(bool)
	found, summary, err := h.oauthServer.DecidePendingAuth(id, approve)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "Authorization request not found or already decided")
		return
	}
	decision := "denied"
	if approve {
		decision = "approved"
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": summary.ID, "decision": decision})
}

func (h *Handler) handleOAuthClientCreate(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	if !h.requireOAuthServer(w) {
		return
	}
	name, _ := body["clientName"].(string)
	confidential, _ := body["confidential"].(bool)
	redirects := parseRedirectURIs(body["redirectUris"])

	authMethod := "none"
	if confidential {
		authMethod = "client_secret_post"
	}
	client, secret, regErr := h.oauthServer.RegisterClient(oauthserver.RegisterClientRequest{
		ClientName:              name,
		RedirectURIs:            redirects,
		TokenEndpointAuthMethod: authMethod,
	}, false)
	if regErr != nil {
		writeError(w, regErr.Status, regErr.Description)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"ok": true,
		"client": oauthserver.ClientSummary{
			ClientID:                client.ClientID,
			ClientName:              client.ClientName,
			RedirectURIs:            nonNilSlice(client.RedirectURIs),
			TokenEndpointAuthMethod: client.TokenEndpointAuthMethod,
			Scopes:                  nonNilSlice(client.Scopes),
			Dynamic:                 client.Dynamic,
			CreatedAt:               client.CreatedAt,
		},
		"clientSecret": secret,
	})
}

func parseRedirectURIs(raw any) []string {
	var redirects []string
	switch v := raw.(type) {
	case []any:
		for _, item := range v {
			if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
				redirects = append(redirects, strings.TrimSpace(s))
			}
		}
	case string:
		for _, line := range strings.FieldsFunc(v, func(r rune) bool { return r == '\n' || r == ',' }) {
			if t := strings.TrimSpace(line); t != "" {
				redirects = append(redirects, t)
			}
		}
	}
	return redirects
}

func (h *Handler) handleOAuthClientDelete(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	if !h.requireOAuthServer(w) {
		return
	}
	clientID, _ := body["clientId"].(string)
	if err := h.oauthServer.DeleteClient(clientID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "clientId": clientID})
}

func (h *Handler) handleOAuthTokenRevoke(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	if !h.requireOAuthServer(w) {
		return
	}
	if all, _ := body["all"].(bool); all {
		count := h.oauthServer.RevokeAllSessions()
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "revokedCount": count})
		return
	}
	familyID, _ := body["familyId"].(string)
	if !h.oauthServer.RevokeSession(familyID) {
		writeError(w, http.StatusNotFound, "Session not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "familyId": familyID})
}

func (h *Handler) handleOAuthKeyRotate(w http.ResponseWriter, _ *http.Request, _ map[string]any) {
	if !h.requireOAuthServer(w) {
		return
	}
	kid, err := h.oauthServer.RotateSigningKey()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "keyId": kid})
}
