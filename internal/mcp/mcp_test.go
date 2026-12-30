package mcp

import (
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
	"bridgemcp/internal/security"
)

func setupMCPTest(t *testing.T) (*httptest.Server, *config.Store, *approval.Manager, *audit.Store, string) {
	t.Helper()
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "hello.txt"), []byte("line1\nhello bridgemcp\n"), 0o644)

	cfg, _, err := config.LoadOrBootstrap(dir, "", config.Options{Port: 3847})
	if err != nil {
		t.Fatal(err)
	}
	auditStore := audit.NewStore(50)
	approvals := approval.NewManager()
	verifier := security.NewOAuthVerifier()
	reg := NewRegistry(approvals)
	h := NewHandler(cfg, auditStore, verifier, reg, func() int { return 3847 })

	mux := http.NewServeMux()
	h.Register(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, cfg, approvals, auditStore, dir
}

func doMCP(t *testing.T, url, token string, body map[string]any) (*http.Response, map[string]any) {
	t.Helper()
	raw, _ := json.Marshal(body)
	req, _ := http.NewRequest(http.MethodPost, url+"/mcp", bytes.NewReader(raw))
	req.Host = "127.0.0.1:3847"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var parsed map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&parsed)
	return resp, parsed
}

func TestMCPEndToEndToolsAndGuards(t *testing.T) {
	srv, cfg, approvals, auditStore, dir := setupMCPTest(t)
	tok := cfg.Snapshot().AuthToken

	// /health
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/health", nil)
	req.Host = "127.0.0.1:3847"
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("health failed: resp=%v err=%v", resp, err)
	}
	_ = resp.Body.Close()

	// Auth failure increments blockedRequests
	resp, _ = doMCP(t, srv.URL, "wrong", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"})
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
	if auditStore.Stats().BlockedRequests != 1 {
		t.Fatalf("expected blockedRequests=1, got %d", auditStore.Stats().BlockedRequests)
	}

	// initialize & tools/list
	_, initRes := doMCP(t, srv.URL, tok, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize"})
	if initRes["result"] == nil {
		t.Fatalf("expected initialize result: %+v", initRes)
	}
	serverInfo := initRes["result"].(map[string]any)["serverInfo"].(map[string]any)
	if serverInfo["title"] != "BridgeMCP" {
		t.Fatalf("expected serverInfo.title=BridgeMCP, got %+v", serverInfo)
	}
	icons, ok := serverInfo["icons"].([]any)
	if !ok || len(icons) < 2 {
		t.Fatalf("expected serverInfo.icons with SVG and PNG, got %+v", serverInfo["icons"])
	}

	// Public brand icons work even via reverse proxy / tunnel headers
	for _, tc := range []struct {
		path   string
		ct     string
		prefix string
	}{
		{"/favicon.svg", "image/svg+xml", "<svg"},
		{"/favicon.ico", "image/x-icon", "\x00\x00\x01\x00"},
		{"/icon.png", "image/png", "\x89PNG"},
		{"/apple-touch-icon.png", "image/png", "\x89PNG"},
	} {
		ireq, _ := http.NewRequest(http.MethodGet, srv.URL+tc.path, nil)
		ireq.Host = "127.0.0.1:3847"
		ireq.Header.Set("CF-Connecting-IP", "203.0.113.10")
		iresp, err := http.DefaultClient.Do(ireq)
		if err != nil {
			t.Fatalf("%s failed: %v", tc.path, err)
		}
		var ibuf bytes.Buffer
		_, _ = ibuf.ReadFrom(iresp.Body)
		_ = iresp.Body.Close()
		if iresp.StatusCode != http.StatusOK {
			t.Fatalf("%s expected 200, got %d", tc.path, iresp.StatusCode)
		}
		if !strings.HasPrefix(iresp.Header.Get("Content-Type"), tc.ct) {
			t.Fatalf("%s unexpected Content-Type: %s", tc.path, iresp.Header.Get("Content-Type"))
		}
		if !strings.HasPrefix(ibuf.String(), tc.prefix) {
			t.Fatalf("%s unexpected body prefix", tc.path)
		}
	}
	_, listRes := doMCP(t, srv.URL, tok, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/list"})
	tools := listRes["result"].(map[string]any)["tools"].([]any)
	if len(tools) != 7 {
		t.Fatalf("expected 7 tools, got %d", len(tools))
	}

	// read_file
	_, readRes := doMCP(t, srv.URL, tok, map[string]any{
		"jsonrpc": "2.0", "id": 3, "method": "tools/call",
		"params": map[string]any{"name": "read_file", "arguments": map[string]any{"path": "hello.txt"}},
	})
	txt := readRes["result"].(map[string]any)["content"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.Contains(txt, "hello bridgemcp") {
		t.Fatalf("unexpected read_file text: %s", txt)
	}

	// write_file + edit_file + delete_to_trash (disable default HITL temporarily)
	hitlOff := false
	_, _ = cfg.UpdateApproval(&hitlOff, nil)
	_, wRes := doMCP(t, srv.URL, tok, map[string]any{
		"jsonrpc": "2.0", "id": 4, "method": "tools/call",
		"params": map[string]any{"name": "write_file", "arguments": map[string]any{"path": "tmp.txt", "content": "alpha beta"}},
	})
	if wRes["result"].(map[string]any)["isError"].(bool) {
		t.Fatalf("write_file failed: %+v", wRes)
	}
	_, eRes := doMCP(t, srv.URL, tok, map[string]any{
		"jsonrpc": "2.0", "id": 5, "method": "tools/call",
		"params": map[string]any{"name": "edit_file", "arguments": map[string]any{"path": "tmp.txt", "old_text": "alpha", "new_text": "gamma"}},
	})
	if eRes["result"].(map[string]any)["isError"].(bool) {
		t.Fatalf("edit_file failed: %+v", eRes)
	}
	_, dRes := doMCP(t, srv.URL, tok, map[string]any{
		"jsonrpc": "2.0", "id": 6, "method": "tools/call",
		"params": map[string]any{"name": "delete_to_trash", "arguments": map[string]any{"path": "tmp.txt", "reason": "test"}},
	})
	if dRes["result"].(map[string]any)["isError"].(bool) {
		t.Fatalf("delete_to_trash failed: %+v", dRes)
	}
	if _, err := os.Stat(filepath.Join(dir, "tmp.txt")); !os.IsNotExist(err) {
		t.Fatalf("expected tmp.txt moved to trash")
	}

	// search_code
	_, sRes := doMCP(t, srv.URL, tok, map[string]any{
		"jsonrpc": "2.0", "id": 7, "method": "tools/call",
		"params": map[string]any{"name": "search_code", "arguments": map[string]any{"pattern": "bridgemcp"}},
	})
	if !strings.Contains(sRes["result"].(map[string]any)["content"].([]any)[0].(map[string]any)["text"].(string), "hello.txt") {
		t.Fatalf("unexpected search_code result: %+v", sRes)
	}

	// Read-only blocks edit_file
	ro := true
	_, _ = cfg.UpdateToolPolicy(&ro, "", nil)
	_, roRes := doMCP(t, srv.URL, tok, map[string]any{
		"jsonrpc": "2.0", "id": 8, "method": "tools/call",
		"params": map[string]any{"name": "edit_file", "arguments": map[string]any{"path": "hello.txt", "old_text": "line1", "new_text": "lineX"}},
	})
	if !roRes["result"].(map[string]any)["isError"].(bool) {
		t.Fatalf("expected ReadOnly to block edit_file")
	}

	// HITL approval flow
	ro = false
	hitl := true
	_, _ = cfg.UpdateToolPolicy(&ro, "", nil)
	_, _ = cfg.UpdateApproval(&hitl, nil)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	done := make(chan bool, 1)
	go func() {
		_, r := doMCP(t, srv.URL, tok, map[string]any{
			"jsonrpc": "2.0", "id": 9, "method": "tools/call",
			"params": map[string]any{"name": "write_file", "arguments": map[string]any{"path": "hitl.txt", "content": "ok"}},
		})
		done <- r["result"].(map[string]any)["isError"].(bool)
	}()

	for len(approvals.ListPending()) == 0 && ctx.Err() == nil {
		time.Sleep(10 * time.Millisecond)
	}
	pending := approvals.ListPending()
	if len(pending) != 1 {
		t.Fatalf("expected pending approval")
	}
	approvals.Decide(pending[0].ID, true, "")
	if isErr := <-done; isErr {
		t.Fatalf("expected approved HITL write_file to succeed")
	}
}
