package dashboard

import (
	"io/fs"
	"net/http"

	"bridgemcp/internal/approval"
	"bridgemcp/internal/audit"
	"bridgemcp/internal/config"
	"bridgemcp/internal/oauthserver"
	"bridgemcp/internal/platform"
	"bridgemcp/internal/security"
	"bridgemcp/internal/tunnel"
)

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

// Deps holds dependencies required by the dashboard HTTP handler.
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
