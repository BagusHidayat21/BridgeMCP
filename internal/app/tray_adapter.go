package app

import (
	"context"
	"sync"
	"time"

	"bridgemcp/internal/config"
	"bridgemcp/internal/platform"
	"bridgemcp/internal/security"
	"bridgemcp/internal/tray"
	"bridgemcp/internal/tunnel"
	"bridgemcp/internal/version"
)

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
