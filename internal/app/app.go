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
		MaxHeaderBytes:    64 << 10, // 64 KiB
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
