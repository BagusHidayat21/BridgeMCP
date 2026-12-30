package dashboard

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"bridgemcp/internal/approval"
	"bridgemcp/internal/audit"
	"bridgemcp/internal/config"
	"bridgemcp/internal/mcp"
	"bridgemcp/internal/oauthserver"
	"bridgemcp/internal/platform"
	"bridgemcp/internal/security"
	"bridgemcp/internal/tunnel"
	"bridgemcp/internal/vault"
)

const maxDashboardBodyBytes = 64 * 1024

// Handler serves the loopback-only React console and all /api/dashboard/* routes.
type Handler struct {
	cfg         *config.Store
	audit       *audit.Store
	approvals   *approval.Manager
	verifier    *security.OAuthVerifier
	oauthServer *oauthserver.Server
	tunnel      *tunnel.Manager
	broker      *Broker
	webFS       fs.FS
	boundPort   func() int
	onShutdown  func()
}

type Deps struct {
	Config      *config.Store
	Audit       *audit.Store
	Approvals   *approval.Manager
	Verifier    *security.OAuthVerifier
	OAuthServer *oauthserver.Server
	Tunnel      *tunnel.Manager
	Broker      *Broker
	WebFS       fs.FS
	BoundPort   func() int
	OnShutdown  func()
}

func NewHandler(deps Deps) *Handler {
	return &Handler{
		cfg:         deps.Config,
		audit:       deps.Audit,
		approvals:   deps.Approvals,
		verifier:    deps.Verifier,
		oauthServer: deps.OAuthServer,
		tunnel:      deps.Tunnel,
		broker:      deps.Broker,
		webFS:       deps.WebFS,
		boundPort:   deps.BoundPort,
		onShutdown:  deps.OnShutdown,
	}
}

func (h *Handler) port() int {
	if h.boundPort != nil {
		return h.boundPort()
	}
	return h.cfg.Snapshot().Port
}

func (h *Handler) State() BridgeState {
	return BuildState(
		h.cfg.Snapshot(),
		h.port(),
		h.audit,
		h.approvals,
		h.oauthServer,
		h.tunnel,
		platform.FolderPickerAvailable(),
	)
}

func (h *Handler) isLoopback(r *http.Request) bool {
	return security.IsLocalLoopbackRequest(r, h.port())
}

func applyHeaders(w http.ResponseWriter, snap config.Snapshot) {
	security.ApplySecurityHeaders(w, "", snap)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func readJSONBody(r *http.Request) (map[string]any, error) {
	if r.Body == nil {
		return map[string]any{}, nil
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxDashboardBodyBytes+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > maxDashboardBodyBytes {
		return nil, fmt.Errorf("payload too large")
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return map[string]any{}, nil
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("invalid JSON body")
	}
	if out == nil {
		out = map[string]any{}
	}
	return out, nil
}

func (h *Handler) requireLoopback(fn http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		applyHeaders(w, h.cfg.Snapshot())
		if !h.isLoopback(r) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "Forbidden: loopback only"})
			return
		}
		fn(w, r)
	}
}

func (h *Handler) requireMutation(fn func(http.ResponseWriter, *http.Request, map[string]any)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		applyHeaders(w, h.cfg.Snapshot())
		if !security.IsValidLocalMutation(r, h.port()) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "Forbidden: loopback console header required"})
			return
		}
		body, err := readJSONBody(r)
		if err != nil {
			status := http.StatusBadRequest
			if strings.Contains(err.Error(), "too large") {
				status = http.StatusRequestEntityTooLarge
			}
			writeJSON(w, status, map[string]string{"error": err.Error()})
			return
		}
		fn(w, r, body)
	}
}

// Register mounts all dashboard API, SSE, and static SPA routes onto mux.
func (h *Handler) Register(mux *http.ServeMux) {
	// Realtime SSE & GET endpoints
	mux.HandleFunc("GET /api/dashboard/events", h.requireLoopback(func(w http.ResponseWriter, r *http.Request) {
		h.broker.ServeHTTP(w, r, func() any { return h.State() })
	}))
	mux.HandleFunc("GET /api/dashboard/state", h.requireLoopback(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, h.State())
	}))
	mux.HandleFunc("GET /api/dashboard/trash", h.requireLoopback(h.handleListTrash))
	mux.HandleFunc("GET /api/dashboard/vault", h.requireLoopback(h.handleVault))
	mux.HandleFunc("GET /api/dashboard/backups/preview", h.requireLoopback(h.handleBackupPreview))

	// Local-only CSRF-guarded POST mutations
	mux.HandleFunc("POST /api/dashboard/ping", h.requireMutation(h.handlePing))
	mux.HandleFunc("POST /api/dashboard/token/reveal", h.requireMutation(h.handleTokenReveal))
	mux.HandleFunc("POST /api/dashboard/token/rotate", h.requireMutation(h.handleTokenRotate))
	mux.HandleFunc("POST /api/dashboard/auth/oauth", h.requireMutation(h.handleOAuthUpdate))
	mux.HandleFunc("POST /api/dashboard/oauth/authorize/decide", h.requireMutation(h.handleOAuthAuthorizeDecide))
	mux.HandleFunc("POST /api/dashboard/oauth/clients/create", h.requireMutation(h.handleOAuthClientCreate))
	mux.HandleFunc("POST /api/dashboard/oauth/clients/delete", h.requireMutation(h.handleOAuthClientDelete))
	mux.HandleFunc("POST /api/dashboard/oauth/tokens/revoke", h.requireMutation(h.handleOAuthTokenRevoke))
	mux.HandleFunc("POST /api/dashboard/oauth/keys/rotate", h.requireMutation(h.handleOAuthKeyRotate))
	mux.HandleFunc("POST /api/dashboard/roots/pick", h.requireMutation(h.handleRootPick))
	mux.HandleFunc("POST /api/dashboard/roots/add", h.requireMutation(h.handleRootAdd))
	mux.HandleFunc("POST /api/dashboard/roots/remove", h.requireMutation(h.handleRootRemove))
	mux.HandleFunc("POST /api/dashboard/tunnel/start", h.requireMutation(h.handleTunnelStart))
	mux.HandleFunc("POST /api/dashboard/tunnel/stop", h.requireMutation(h.handleTunnelStop))
	mux.HandleFunc("POST /api/dashboard/tunnel-hosts/add", h.requireMutation(h.handleTunnelHostAdd))
	mux.HandleFunc("POST /api/dashboard/tunnel-hosts/remove", h.requireMutation(h.handleTunnelHostRemove))
	mux.HandleFunc("POST /api/dashboard/origins/add", h.requireMutation(h.handleOriginAdd))
	mux.HandleFunc("POST /api/dashboard/origins/remove", h.requireMutation(h.handleOriginRemove))
	mux.HandleFunc("POST /api/dashboard/approvals/toggle", h.requireMutation(h.handleApprovalToggle))
	mux.HandleFunc("POST /api/dashboard/approvals/decide", h.requireMutation(h.handleApprovalDecide))
	mux.HandleFunc("POST /api/dashboard/tools/policy", h.requireMutation(h.handleToolPolicy))
	mux.HandleFunc("POST /api/dashboard/backups/restore", h.requireMutation(h.handleBackupRestore))
	mux.HandleFunc("POST /api/dashboard/backups/delete", h.requireMutation(h.handleBackupDelete))
	mux.HandleFunc("POST /api/dashboard/trash/restore", h.requireMutation(h.handleTrashRestore))
	mux.HandleFunc("POST /api/dashboard/trash/empty", h.requireMutation(h.handleTrashEmpty))
	mux.HandleFunc("POST /api/dashboard/playground", h.requireMutation(h.handlePlayground))
	mux.HandleFunc("POST /api/dashboard/shutdown", h.requireMutation(h.handleShutdown))

	// Static embedded React SPA
	mux.HandleFunc("GET /{$}", h.handleStatic)
	mux.HandleFunc("GET /favicon.svg", h.handleStatic)
	mux.HandleFunc("GET /assets/", h.handleStatic)
}

func (h *Handler) handleListTrash(w http.ResponseWriter, _ *http.Request) {
	items, err := vault.ListTrash(h.cfg.Snapshot().DefaultRoot)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "items": items})
}

func (h *Handler) handleVault(w http.ResponseWriter, _ *http.Request) {
	root := h.cfg.Snapshot().DefaultRoot
	backups, err := vault.ListBackups(root)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	trash, err := vault.ListTrash(root)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "backups": backups, "trash": trash})
}

func (h *Handler) handleBackupPreview(w http.ResponseWriter, r *http.Request) {
	snap := h.cfg.Snapshot()
	id := r.URL.Query().Get("id")
	preview, err := vault.PreviewBackup(id, snap.DefaultRoot, func(p string) (string, error) {
		return security.ResolveSafePath(p, snap.WorkspaceRoots, snap.DefaultRoot)
	}, security.RedactSecrets)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":             true,
		"record":         preview.Record,
		"backupContent":  preview.BackupContent,
		"currentContent": preview.CurrentContent,
		"currentExists":  preview.CurrentExists,
		"truncated":      preview.Truncated,
	})
}

func (h *Handler) handlePing(w http.ResponseWriter, _ *http.Request, _ map[string]any) {
	started := time.Now()
	snap := h.cfg.Snapshot()
	count := 0
	for _, t := range mcp.RegisteredTools {
		if snap.IsToolEnabled(t.Name) {
			count++
		}
	}
	dur := time.Since(started).Milliseconds()
	h.audit.Record("dashboard_self_test", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDurationMs(dur))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "toolsCount": count, "durationMs": dur})
}

func (h *Handler) handleTokenReveal(w http.ResponseWriter, _ *http.Request, _ map[string]any) {
	h.audit.Record("token_revealed", audit.WithMethod("POST"), audit.WithStatus(200))
	writeJSON(w, http.StatusOK, map[string]string{"token": h.cfg.Snapshot().AuthToken})
}

func (h *Handler) handleTokenRotate(w http.ResponseWriter, _ *http.Request, _ map[string]any) {
	next, err := h.cfg.RotateToken()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	h.audit.Record("token_rotated", audit.WithMethod("POST"), audit.WithStatus(200))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "token": next, "maskedToken": security.MaskToken(next)})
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
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if h.verifier != nil {
		h.verifier.ClearCache()
	}
	h.audit.Record("auth_mode_updated", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(string(updated.Mode)+":"+string(updated.Provider)))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "oauth": buildOAuthState(updated, h.oauthServer)})
}

func (h *Handler) handleOAuthAuthorizeDecide(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	if h.oauthServer == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Built-in OAuth server unavailable"})
		return
	}
	id, _ := body["id"].(string)
	approve, _ := body["approve"].(bool)
	found, summary, err := h.oauthServer.DecidePendingAuth(id, approve)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if !found {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Authorization request not found or already decided"})
		return
	}
	decision := "denied"
	if approve {
		decision = "approved"
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": summary.ID, "decision": decision})
}

func (h *Handler) handleOAuthClientCreate(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	if h.oauthServer == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Built-in OAuth server unavailable"})
		return
	}
	name, _ := body["clientName"].(string)
	confidential, _ := body["confidential"].(bool)
	var redirects []string
	switch raw := body["redirectUris"].(type) {
	case []any:
		for _, item := range raw {
			if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
				redirects = append(redirects, strings.TrimSpace(s))
			}
		}
	case string:
		for _, line := range strings.FieldsFunc(raw, func(r rune) bool { return r == '\n' || r == ',' }) {
			if t := strings.TrimSpace(line); t != "" {
				redirects = append(redirects, t)
			}
		}
	}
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
		writeJSON(w, regErr.Status, map[string]string{"error": regErr.Description})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"ok":           true,
		"client":       oauthserver.ClientSummary{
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

func (h *Handler) handleOAuthClientDelete(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	if h.oauthServer == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Built-in OAuth server unavailable"})
		return
	}
	clientID, _ := body["clientId"].(string)
	if err := h.oauthServer.DeleteClient(clientID); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "clientId": clientID})
}

func (h *Handler) handleOAuthTokenRevoke(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	if h.oauthServer == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Built-in OAuth server unavailable"})
		return
	}
	if all, _ := body["all"].(bool); all {
		count := h.oauthServer.RevokeAllSessions()
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "revokedCount": count})
		return
	}
	familyID, _ := body["familyId"].(string)
	if !h.oauthServer.RevokeSession(familyID) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Session not found"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "familyId": familyID})
}

func (h *Handler) handleOAuthKeyRotate(w http.ResponseWriter, _ *http.Request, _ map[string]any) {
	if h.oauthServer == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Built-in OAuth server unavailable"})
		return
	}
	kid, err := h.oauthServer.RotateSigningKey()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "keyId": kid})
}

func (h *Handler) handleRootPick(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	selected, err := platform.PickFolder(r.Context(), h.cfg.Snapshot().DefaultRoot)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if selected == "" {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "cancelled": true})
		return
	}
	added, err := h.cfg.AddWorkspaceRoot(selected)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	h.audit.Record("workspace_root_added", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(added))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "cancelled": false, "added": added, "workspaceRoots": h.cfg.Snapshot().WorkspaceRoots})
}

func (h *Handler) handleRootAdd(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	dir, _ := body["path"].(string)
	added, err := h.cfg.AddWorkspaceRoot(dir)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	h.audit.Record("workspace_root_added", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(added))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "added": added, "workspaceRoots": h.cfg.Snapshot().WorkspaceRoots})
}

func (h *Handler) handleRootRemove(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	dir, _ := body["path"].(string)
	if err := h.cfg.RemoveWorkspaceRoot(dir); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	h.audit.Record("workspace_root_removed", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(dir))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "workspaceRoots": h.cfg.Snapshot().WorkspaceRoots})
}

func (h *Handler) handleTunnelStart(w http.ResponseWriter, r *http.Request, _ map[string]any) {
	localURL := fmt.Sprintf("http://127.0.0.1:%d", h.port())
	status, err := h.tunnel.Start(r.Context(), localURL, 25*time.Second)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	detail := ""
	if status.PublicURL != nil {
		detail = *status.PublicURL
	}
	h.audit.Record("tunnel_started", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(detail))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "tunnel": status})
}

func (h *Handler) handleTunnelStop(w http.ResponseWriter, _ *http.Request, _ map[string]any) {
	status := h.tunnel.Stop()
	h.audit.Record("tunnel_stopped", audit.WithMethod("POST"), audit.WithStatus(200))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "tunnel": status})
}

func (h *Handler) handleTunnelHostAdd(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	raw, _ := body["host"].(string)
	added, err := h.cfg.AddTunnelHost(raw)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	h.audit.Record("tunnel_host_added", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(added))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "added": added, "tunnelHosts": h.cfg.Snapshot().TunnelHosts})
}

func (h *Handler) handleTunnelHostRemove(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	raw, _ := body["host"].(string)
	removed, err := h.cfg.RemoveTunnelHost(raw)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	h.audit.Record("tunnel_host_removed", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(removed))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "removed": removed, "tunnelHosts": h.cfg.Snapshot().TunnelHosts})
}

func (h *Handler) handleOriginAdd(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	raw, _ := body["origin"].(string)
	added, err := h.cfg.AddAllowedOrigin(raw)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	h.audit.Record("origin_added", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(added))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "added": added, "allowedOrigins": h.cfg.Snapshot().AllowedOrigins})
}

func (h *Handler) handleOriginRemove(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	raw, _ := body["origin"].(string)
	removed, err := h.cfg.RemoveAllowedOrigin(raw)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	h.audit.Record("origin_removed", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(removed))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "removed": removed, "allowedOrigins": h.cfg.Snapshot().AllowedOrigins})
}

func (h *Handler) handleApprovalToggle(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	nextEnabled := !h.cfg.Snapshot().Approvals.Enabled
	if v, ok := body["enabled"].(bool); ok {
		nextEnabled = v
	}
	var timeoutPtr *int
	if v, ok := body["timeoutMs"].(float64); ok {
		n := int(v)
		timeoutPtr = &n
	}
	updated, err := h.cfg.UpdateApproval(&nextEnabled, timeoutPtr)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	detail := "disabled"
	if updated.Enabled {
		detail = "enabled"
	}
	h.audit.Record("approval_mode_updated", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(detail))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "approvals": ApprovalState{
		Enabled:   updated.Enabled,
		TimeoutMs: updated.TimeoutMs,
		Pending:   nonNilSlice(h.approvals.ListPending()),
	}})
}

func (h *Handler) handleApprovalDecide(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	id, _ := body["id"].(string)
	approve, _ := body["approve"].(bool)
	reason, _ := body["reason"].(string)
	found, item, decision := h.approvals.Decide(id, approve, reason)
	if !found {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Approval request not found or already resolved"})
		return
	}
	ev := "approval_denied"
	if approve {
		ev = "approval_approved"
	}
	h.audit.Record(ev, audit.WithMethod("POST"), audit.WithRPCMethod(item.Tool), audit.WithStatus(200), audit.WithDetail(item.Summary))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": id, "decision": decision})
}

func (h *Handler) handleToolPolicy(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	var roPtr *bool
	if v, ok := body["readOnly"].(bool); ok {
		roPtr = &v
	}
	tool, _ := body["tool"].(string)
	var enPtr *bool
	if v, ok := body["enabled"].(bool); ok {
		enPtr = &v
	}
	updated, err := h.cfg.UpdateToolPolicy(roPtr, tool, enPtr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	details := make([]string, 0, 2)
	if roPtr != nil {
		details = append(details, fmt.Sprintf("readOnly=%v", updated.ReadOnly))
	}
	if tool != "" {
		norm := strings.ToLower(strings.TrimSpace(tool))
		status := "on"
		for _, dt := range updated.DisabledTools {
			if dt == norm {
				status = "off"
				break
			}
		}
		details = append(details, fmt.Sprintf("%s=%s", norm, status))
	}
	h.audit.Record("tool_policy_updated", audit.WithMethod("POST"), audit.WithRPCMethod(tool), audit.WithStatus(200), audit.WithDetail(strings.Join(details, ", ")))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "toolPolicy": updated})
}

func (h *Handler) handleBackupRestore(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	snap := h.cfg.Snapshot()
	id, _ := body["id"].(string)
	res, err := vault.RestoreBackup(id, snap.DefaultRoot, func(p string) (string, error) {
		return security.ResolveSafePath(p, snap.WorkspaceRoots, snap.DefaultRoot)
	})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	h.audit.Record("backup_restored", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(res.RestoredPath))
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleBackupDelete(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	id, _ := body["id"].(string)
	if err := vault.DeleteBackup(id, h.cfg.Snapshot().DefaultRoot); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	h.audit.Record("backup_deleted", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(id))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": id})
}

func (h *Handler) handleTrashRestore(w http.ResponseWriter, _ *http.Request, body map[string]any) {
	snap := h.cfg.Snapshot()
	id, _ := body["id"].(string)
	overwrite, _ := body["overwrite"].(bool)
	restoredPath, err := vault.RestoreFromTrash(id, snap.WorkspaceRoots, snap.DefaultRoot, overwrite, func(p string) (string, error) {
		return security.ResolveSafePath(p, snap.WorkspaceRoots, snap.DefaultRoot)
	})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	h.audit.Record("trash_restored", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(restoredPath))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": id, "restoredPath": restoredPath})
}

func (h *Handler) handleTrashEmpty(w http.ResponseWriter, _ *http.Request, _ map[string]any) {
	removed, err := vault.EmptyTrash(h.cfg.Snapshot().DefaultRoot)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	h.audit.Record("trash_emptied", audit.WithMethod("POST"), audit.WithStatus(200), audit.WithDetail(fmt.Sprintf("%d item(s)", removed)))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "removedCount": removed})
}

func (h *Handler) handlePlayground(w http.ResponseWriter, r *http.Request, body map[string]any) {
	started := time.Now()
	tool, _ := body["tool"].(string)
	arg, _ := body["arg"].(string)
	output, err := mcp.RunPlayground(r.Context(), h.cfg.Snapshot(), tool, arg)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	dur := time.Since(started).Milliseconds()
	h.audit.Record("playground_run", audit.WithMethod("POST"), audit.WithRPCMethod(tool), audit.WithStatus(200), audit.WithDurationMs(dur))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "output": output, "durationMs": dur})
}

func (h *Handler) handleShutdown(w http.ResponseWriter, _ *http.Request, _ map[string]any) {
	h.audit.Record("server_shutdown_requested", audit.WithMethod("POST"), audit.WithStatus(200))
	h.broker.Broadcast("shutdown", map[string]string{"reason": "user_requested"})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": "Shutting down BridgeMCP"})
	if h.onShutdown != nil {
		go func() {
			time.Sleep(120 * time.Millisecond)
			h.onShutdown()
		}()
	}
}
