package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"sync"
	"time"

	"bridgemcp/internal/approval"
	"bridgemcp/internal/audit"
	"bridgemcp/internal/config"
	"bridgemcp/internal/dashboard"
	"bridgemcp/internal/mcp"
	"bridgemcp/internal/oauthserver"
	"bridgemcp/internal/platform"
	"bridgemcp/internal/security"
	"bridgemcp/internal/tray"
	"bridgemcp/internal/tunnel"
	"bridgemcp/internal/version"
	webui "bridgemcp/web"
)

// Options configures an all-in-one BridgeMCP runtime instance.
type Options struct {
	CWD      string
	EnvPath  string
	Host     string
	Port     int // -1 keeps env/default
	Headless bool
	NoOpen   bool
	WebDir   string
}

type trayAdapter struct {
	cfg        *config.Store
	tunnel     *tunnel.Manager
	consoleURL string
	localURL   string
	cancel     context.CancelFunc

	mu        sync.Mutex
	nextID    int
	listeners map[int]func(tray.State)
}

func (a *trayAdapter) State() tray.State {
	snap := a.cfg.Snapshot()
	ts := a.tunnel.Status()
	active := a.localURL + "/mcp"
	if ts.PublicURL != nil && *ts.PublicURL != "" {
		active = *ts.PublicURL + "/mcp"
	} else if len(snap.TunnelHosts) > 0 {
		active = "https://" + snap.TunnelHosts[0] + "/mcp"
	}
	return tray.State{
		ConsoleURL:      a.consoleURL,
		LocalEndpoint:   a.localURL + "/mcp",
		ActiveEndpoint:  active,
		TunnelRunning:   ts.Running,
		TunnelAvailable: ts.Available,
		ReadOnly:        snap.ToolPolicy.ReadOnly,
		RequireApproval: snap.Approvals.Enabled,
	}
}

func (a *trayAdapter) Subscribe(fn func(tray.State)) func() {
	a.mu.Lock()
	id := a.nextID
	a.nextID++
	a.listeners[id] = fn
	a.mu.Unlock()
	return func() {
		a.mu.Lock()
		delete(a.listeners, id)
		a.mu.Unlock()
	}
}

func (a *trayAdapter) emit() {
	st := a.State()
	a.mu.Lock()
	cbs := make([]func(tray.State), 0, len(a.listeners))
	for _, fn := range a.listeners {
		cbs = append(cbs, fn)
	}
	a.mu.Unlock()
	for _, fn := range cbs {
		fn(st)
	}
}

func (a *trayAdapter) OpenConsole() {
	if err := platform.OpenBrowser(a.consoleURL); err != nil {
		platform.Notify(version.Brand, "Open in browser: "+a.consoleURL)
	}
}

func (a *trayAdapter) CopyEndpoint() {
	url := a.State().ActiveEndpoint
	if err := platform.CopyClipboard(url); err == nil {
		platform.Notify(version.Brand, "Copied endpoint: "+url)
	} else {
		platform.Notify(version.Brand+" Error", err.Error())
	}
}

func (a *trayAdapter) CopyToken() {
	tok := a.cfg.Snapshot().AuthToken
	if err := platform.CopyClipboard(tok); err == nil {
		platform.Notify(version.Brand, "Copied Bearer token ("+security.MaskToken(tok)+")")
	} else {
		platform.Notify(version.Brand+" Error", err.Error())
	}
}

func (a *trayAdapter) RotateToken() {
	if next, err := a.cfg.RotateToken(); err == nil {
		platform.Notify(version.Brand, "Token rotated: "+security.MaskToken(next))
	} else {
		platform.Notify(version.Brand+" Error", err.Error())
	}
}

func (a *trayAdapter) ToggleReadOnly() {
	next := !a.cfg.Snapshot().ToolPolicy.ReadOnly
	if _, err := a.cfg.UpdateToolPolicy(&next, "", nil); err == nil {
		if next {
			platform.Notify(version.Brand, "Read-Only Mode enabled")
		} else {
			platform.Notify(version.Brand, "Read-Only Mode disabled")
		}
	}
}

func (a *trayAdapter) ToggleApproval() {
	next := !a.cfg.Snapshot().Approvals.Enabled
	if _, err := a.cfg.UpdateApproval(&next, nil); err == nil {
		if next {
			platform.Notify(version.Brand, "Approval popups enabled")
		} else {
			platform.Notify(version.Brand, "Approval popups disabled")
		}
	}
}

func (a *trayAdapter) AddWorkspaceFolder(ctx context.Context) {
	initial := a.cfg.Snapshot().DefaultRoot
	picked, err := platform.PickFolder(ctx, initial)
	if err != nil {
		platform.Notify(version.Brand+" Error", err.Error())
		return
	}
	if picked == "" {
		return
	}
	if added, err := a.cfg.AddWorkspaceRoot(picked); err == nil {
		platform.Notify(version.Brand, "Added workspace: "+added)
	} else {
		platform.Notify(version.Brand+" Error", err.Error())
	}
}

func (a *trayAdapter) ToggleTunnel(ctx context.Context) {
	if a.tunnel.Status().Running {
		a.tunnel.Stop()
		a.emit()
		platform.Notify(version.Brand, "Quick Tunnel stopped")
		return
	}
	st, err := a.tunnel.Start(ctx, a.localURL, 25*time.Second)
	a.emit()
	if err != nil {
		platform.Notify(version.Brand+" Tunnel Error", err.Error())
		return
	}
	if st.PublicURL != nil {
		platform.Notify(version.Brand+" HTTPS Live", *st.PublicURL+"/mcp")
	}
}

func (a *trayAdapter) Quit() {
	if a.cancel != nil {
		a.cancel()
	}
}

func resolveWebFS(webDir string) (fs.FS, error) {
	if webDir != "" {
		return os.DirFS(webDir), nil
	}
	return webui.DistFS()
}

// Run boots the unified BridgeMCP server (MCP + embedded Web Console + optional native System Tray).
func Run(parentCtx context.Context, opts Options) error {
	cwd := opts.CWD
	if cwd == "" {
		var err error
		cwd, err = os.Getwd()
		if err != nil {
			return err
		}
	}

	cfgStore, bootstrapped, err := config.LoadOrBootstrap(cwd, opts.EnvPath, config.Options{
		Host: opts.Host,
		Port: opts.Port,
	})
	if err != nil {
		return err
	}

	snap := cfgStore.Snapshot()
	addr := fmt.Sprintf("%s:%d", snap.Host, snap.Port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", addr, err)
	}
	defer ln.Close()

	boundPort := ln.Addr().(*net.TCPAddr).Port
	localURL := fmt.Sprintf("http://127.0.0.1:%d", boundPort)
	consoleURL := localURL + "/"

	webFS, err := resolveWebFS(opts.WebDir)
	if err != nil {
		slog.Warn("embedded web UI unavailable", "error", err)
	}

	ctx, cancel := context.WithCancel(parentCtx)
	defer cancel()

	auditStore := audit.NewStore(100)
	approvals := approval.NewManager()
	verifier := security.NewOAuthVerifier()
	oauthSrv, err := oauthserver.NewServer(cfgStore, auditStore, func() int { return boundPort })
	if err != nil {
		return fmt.Errorf("failed to initialize built-in OAuth 2.1 server: %w", err)
	}
	verifier.SetLocalVerifier(oauthSrv.VerifyAccessToken)
	broker := dashboard.NewBroker()

	var adapter *trayAdapter
	var dashHandler *dashboard.Handler

	broadcastState := func() {
		if dashHandler != nil {
			broker.Broadcast("state", dashHandler.State())
		}
		if adapter != nil {
			adapter.emit()
		}
	}

	tunnelMgr := tunnel.NewManager(func(nextHost, prevHost string) {
		cfgStore.SetDynamicTunnelHost(nextHost, prevHost)
		broadcastState()
	})

	registry := mcp.NewRegistry(approvals)
	mcpHandler := mcp.NewHandler(cfgStore, auditStore, verifier, registry, func() int { return boundPort })

	dashHandler = dashboard.NewHandler(dashboard.Deps{
		Config:      cfgStore,
		Audit:       auditStore,
		Approvals:   approvals,
		Verifier:    verifier,
		OAuthServer: oauthSrv,
		Tunnel:      tunnelMgr,
		Broker:      broker,
		WebFS:       webFS,
		BoundPort:   func() int { return boundPort },
		OnShutdown:  cancel,
	})

	adapter = &trayAdapter{
		cfg:        cfgStore,
		tunnel:     tunnelMgr,
		consoleURL: consoleURL,
		localURL:   localURL,
		cancel:     cancel,
		listeners:  make(map[int]func(tray.State)),
	}

	unsubCfg := cfgStore.Subscribe(broadcastState)
	defer unsubCfg()
	unsubAudit := auditStore.Subscribe(func(audit.Entry) { broadcastState() })
	defer unsubAudit()
	unsubAppr := approvals.Subscribe(broadcastState)
	defer unsubAppr()
	unsubOAuth := oauthSrv.Subscribe(broadcastState)
	defer unsubOAuth()

	effectiveHeadless := opts.Headless || !tray.Supported || !platform.HasDesktopSession()
	oauthSrv.SetOnPending(func(p oauthserver.PendingAuthSummary) {
		if effectiveHeadless {
			return
		}
		platform.Notify(version.Brand+": OAuth Sign-In Request", p.ClientName+" wants access")
	})
	approvals.SetOnPending(func(waitCtx context.Context, item approval.Pending) {
		if effectiveHeadless {
			return
		}
		platform.Notify(version.Brand+": Approval Required", item.Tool+": "+item.Summary)
		// If no browser console tab is open, fall back to a native OS dialog racing against Web SSE.
		if broker.ClientCount() == 0 {
			detail := item.Summary
			if item.Preview.Path != "" {
				detail += "\nPath: " + item.Preview.Path
			}
			approved, available := platform.ConfirmDialog(waitCtx, version.Brand+": Approve "+item.Tool, detail)
			if available && waitCtx.Err() == nil {
				approvals.Decide(item.ID, approved, "Decided via native OS dialog")
			}
		}
	})

	mux := http.NewServeMux()
	mcpHandler.Register(mux)
	oauthSrv.Register(mux)
	dashHandler.Register(mux)

	httpSrv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
		// WriteTimeout MUST stay 0 so long-lived SSE streams never drop.
	}

	broker.StartHeartbeat(ctx, func() int64 { return auditStore.Stats().UptimeSec })

	serveErrCh := make(chan error, 1)
	go func() {
		slog.Info("server_started",
			"brand", version.Brand,
			"version", version.Version,
			"bootstrappedEnv", bootstrapped,
			"consoleUrl", consoleURL,
			"mcpEndpoint", localURL+"/mcp",
			"headless", effectiveHeadless,
			"traySupported", tray.Supported,
			"roots", snap.WorkspaceRoots,
		)
		if err := httpSrv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErrCh <- err
		}
		close(serveErrCh)
	}()

	noOpen := opts.NoOpen || effectiveHeadless || os.Getenv("MCP_AUTO_OPEN") == "false" || os.Getenv("CI") == "true" || snap.Host != "127.0.0.1"
	if !noOpen {
		go func() {
			time.Sleep(150 * time.Millisecond)
			_ = platform.OpenBrowser(consoleURL)
		}()
	}

	if !effectiveHeadless {
		platform.Notify(version.Brand+" Running", "Console: "+consoleURL)
		tray.Run(ctx, adapter)
	} else {
		select {
		case <-ctx.Done():
		case err := <-serveErrCh:
			if err != nil {
				return err
			}
		}
	}

	// Graceful shutdown
	slog.Info("server_stopping")
	broker.Broadcast("shutdown", map[string]string{"reason": "server_stopping"})
	approvals.DenyAll("server_shutdown")
	tunnelMgr.Stop()
	broker.CloseAll()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer shutdownCancel()
	_ = httpSrv.Shutdown(shutdownCtx)
	return nil
}
