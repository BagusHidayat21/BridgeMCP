package dashboard

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bridgemcp/internal/approval"
	"bridgemcp/internal/audit"
	"bridgemcp/internal/config"
	"bridgemcp/internal/mcp"
	"bridgemcp/internal/oauthserver"
	"bridgemcp/internal/security"
	"bridgemcp/internal/tunnel"
	webui "bridgemcp/web"
)

func setupDashboardTest(t *testing.T) (*httptest.Server, *config.Store, *Broker) {
	t.Helper()
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "sample.txt"), []byte("hello dashboard"), 0o644)

	cfg, _, err := config.LoadOrBootstrap(dir, "", config.Options{Port: 3847})
	if err != nil {
		t.Fatal(err)
	}
	auditStore := audit.NewStore(50)
	approvals := approval.NewManager()
	verifier := security.NewOAuthVerifier()
	oauthSrv, err := oauthserver.NewServer(cfg, auditStore, func() int { return 3847 })
	if err != nil {
		t.Fatal(err)
	}
	tunnelMgr := tunnel.NewManager(func(next, prev string) {
		cfg.SetDynamicTunnelHost(next, prev)
	})
	broker := NewBroker()
	webFS, err := webui.DistFS()
	if err != nil {
		t.Fatal(err)
	}

	h := NewHandler(Deps{
		Config:      cfg,
		Audit:       auditStore,
		Approvals:   approvals,
		Verifier:    verifier,
		OAuthServer: oauthSrv,
		Tunnel:      tunnelMgr,
		Broker:      broker,
		WebFS:       webFS,
		BoundPort:   func() int { return 3847 },
	})
	cfg.Subscribe(func() { broker.Broadcast("state", h.State()) })

	mux := http.NewServeMux()
	mcpHandler := mcp.NewHandler(cfg, auditStore, verifier, mcp.NewRegistry(approvals), func() int { return 3847 })
	mcpHandler.Register(mux)
	oauthSrv.Register(mux)
	h.Register(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, cfg, broker
}

func TestDashboardSecurityStateSSEAndStatic(t *testing.T) {
	srv, cfg, _ := setupDashboardTest(t)

	// Embedded SPA HTML served on loopback
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/", nil)
	req.Host = "127.0.0.1:3847"
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("GET / failed: resp=%v err=%v", resp, err)
	}
	_ = resp.Body.Close()

	// Forwarded header blocked (403) on console root
	req, _ = http.NewRequest(http.MethodGet, srv.URL+"/", nil)
	req.Host = "127.0.0.1:3847"
	req.Header.Set("X-Forwarded-For", "1.2.3.4")
	resp, err = http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 with X-Forwarded-For, got %v", resp)
	}
	_ = resp.Body.Close()

	// Public /favicon.svg remains reachable through proxy headers on unified mux
	req, _ = http.NewRequest(http.MethodGet, srv.URL+"/favicon.svg", nil)
	req.Host = "127.0.0.1:3847"
	req.Header.Set("CF-Connecting-IP", "203.0.113.10")
	resp, err = http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on public /favicon.svg via proxy, got %v %v", resp, err)
	}
	_ = resp.Body.Close()

	// Mutation without CSRF header rejected (403)
	req, _ = http.NewRequest(http.MethodPost, srv.URL+"/api/dashboard/ping", bytes.NewReader([]byte("{}")))
	req.Host = "127.0.0.1:3847"
	resp, err = http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 without CSRF header, got %v", resp)
	}
	_ = resp.Body.Close()

	// /api/dashboard/state has zero null slices
	req, _ = http.NewRequest(http.MethodGet, srv.URL+"/api/dashboard/state", nil)
	req.Host = "127.0.0.1:3847"
	resp, err = http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("state failed: %v %v", resp, err)
	}
	var raw map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&raw)
	_ = resp.Body.Close()

	for _, key := range []string{"workspaceRoots", "tunnelHosts", "allowedHosts", "allowedOrigins", "tools", "audit"} {
		if _, ok := raw[key].([]any); !ok {
			t.Fatalf("expected %s to be JSON array, got %T (%v)", key, raw[key], raw[key])
		}
	}
	oauthMap := raw["oauth"].(map[string]any)
	builtinMap := oauthMap["builtin"].(map[string]any)
	for _, key := range []string{"clients", "sessions", "pendingAuthorizations"} {
		if _, ok := builtinMap[key].([]any); !ok {
			t.Fatalf("expected oauth.builtin.%s to be JSON array, got %T", key, builtinMap[key])
		}
	}

	// Create manual OAuth client via dashboard
	req, _ = http.NewRequest(http.MethodPost, srv.URL+"/api/dashboard/oauth/clients/create", bytes.NewReader([]byte(`{"clientName":"CLI Test","redirectUris":["http://127.0.0.1/cb"],"confidential":true}`)))
	req.Host = "127.0.0.1:3847"
	req.Header.Set("X-BridgeMCP-Console", "1")
	resp, err = http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("create oauth client failed: %v %v", resp, err)
	}
	var created map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&created)
	_ = resp.Body.Close()
	if created["clientSecret"].(string) == "" {
		t.Fatalf("expected confidential clientSecret")
	}
	cid := created["client"].(map[string]any)["clientId"].(string)

	// Delete OAuth client via dashboard
	delBody, _ := json.Marshal(map[string]string{"clientId": cid})
	req, _ = http.NewRequest(http.MethodPost, srv.URL+"/api/dashboard/oauth/clients/delete", bytes.NewReader(delBody))
	req.Host = "127.0.0.1:3847"
	req.Header.Set("X-BridgeMCP-Console", "1")
	resp, err = http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("delete oauth client failed: %v %v", resp, err)
	}
	_ = resp.Body.Close()

	// Rotate signing key
	req, _ = http.NewRequest(http.MethodPost, srv.URL+"/api/dashboard/oauth/keys/rotate", bytes.NewReader([]byte(`{}`)))
	req.Host = "127.0.0.1:3847"
	req.Header.Set("X-BridgeMCP-Console", "1")
	resp, err = http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("rotate key failed: %v %v", resp, err)
	}
	_ = resp.Body.Close()

	// SSE initial state + live broadcast
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, _ = http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/api/dashboard/events", nil)
	req.Host = "127.0.0.1:3847"
	sseResp, err := http.DefaultClient.Do(req)
	if err != nil || sseResp.StatusCode != http.StatusOK {
		t.Fatalf("SSE failed: %v %v", sseResp, err)
	}
	defer sseResp.Body.Close()

	sc := bufio.NewScanner(sseResp.Body)
	if !sc.Scan() || !strings.HasPrefix(sc.Text(), "event: state") {
		t.Fatalf("expected initial SSE event: state, got %q", sc.Text())
	}
	if !sc.Scan() || !strings.HasPrefix(sc.Text(), "data: {") {
		t.Fatalf("expected SSE data line, got %q", sc.Text())
	}

	// Trigger mutation and verify live SSE push
	ro := true
	_, _ = cfg.UpdateToolPolicy(&ro, "", nil)
	foundUpdate := false
	for sc.Scan() {
		line := sc.Text()
		if strings.Contains(line, `"readOnly":true`) {
			foundUpdate = true
			break
		}
	}
	if !foundUpdate {
		t.Fatalf("expected live SSE update with readOnly:true")
	}

	// Playground endpoint
	req, _ = http.NewRequest(http.MethodPost, srv.URL+"/api/dashboard/playground", bytes.NewReader([]byte(`{"tool":"read_file","arg":"sample.txt"}`)))
	req.Host = "127.0.0.1:3847"
	req.Header.Set("X-BridgeMCP-Console", "1")
	resp, err = http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("playground failed: %v %v", resp, err)
	}
	var pg map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&pg)
	_ = resp.Body.Close()
	if !strings.Contains(pg["output"].(string), "hello dashboard") {
		t.Fatalf("unexpected playground output: %+v", pg)
	}
}
