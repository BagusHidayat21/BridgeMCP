package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadOrBootstrapAndMutators(t *testing.T) {
	dir := t.TempDir()
	other := t.TempDir()

	store, bootstrapped, err := LoadOrBootstrap(dir, "", Options{Port: 0})
	if err != nil {
		t.Fatalf("LoadOrBootstrap failed: %v", err)
	}
	if !bootstrapped {
		t.Fatalf("expected bootstrapped=true on fresh dir")
	}

	envPath := filepath.Join(dir, ".env")
	info, err := os.Stat(envPath)
	if err != nil {
		t.Fatalf("expected .env to exist: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("expected .env mode 0600, got %o", info.Mode().Perm())
	}

	snap := store.Snapshot()
	if len(snap.AuthToken) != 64 {
		t.Fatalf("expected 64-char token, got %d", len(snap.AuthToken))
	}
	if !snap.Approvals.Enabled {
		t.Fatalf("expected MCP_REQUIRE_APPROVAL default true")
	}

	// Subscribe notification check (must not deadlock calling Snapshot inside callback)
	notified := 0
	unsub := store.Subscribe(func() {
		_ = store.Snapshot()
		notified++
	})
	defer unsub()

	nextTok, err := store.RotateToken()
	if err != nil || nextTok == snap.AuthToken {
		t.Fatalf("RotateToken failed: err=%v same=%v", err, nextTok == snap.AuthToken)
	}

	// Workspace root add/remove
	if err := store.RemoveWorkspaceRoot(snap.DefaultRoot); err == nil {
		t.Fatalf("expected error removing last workspace root")
	}
	added, err := store.AddWorkspaceRoot(other)
	if err != nil {
		t.Fatalf("AddWorkspaceRoot failed: %v", err)
	}
	if err := store.RemoveWorkspaceRoot(added); err != nil {
		t.Fatalf("RemoveWorkspaceRoot failed: %v", err)
	}

	// Tunnel host validation
	if _, err := store.AddTunnelHost("localhost"); err == nil {
		t.Fatalf("expected localhost tunnel host to be rejected")
	}
	if _, err := store.AddTunnelHost("*.example.com"); err == nil {
		t.Fatalf("expected wildcard tunnel host to be rejected")
	}
	host, err := store.AddTunnelHost("https://mcp.example.com/ignored")
	if err != nil || host != "mcp.example.com" {
		t.Fatalf("unexpected AddTunnelHost result: host=%q err=%v", host, err)
	}
	if !store.IsAllowedHost("mcp.example.com", 3847) {
		t.Fatalf("expected tunnel host to be allowed")
	}
	if _, err := store.RemoveTunnelHost("mcp.example.com"); err != nil {
		t.Fatalf("RemoveTunnelHost failed: %v", err)
	}

	// Origin validation
	if _, err := store.AddAllowedOrigin("*"); err == nil {
		t.Fatalf("expected wildcard origin to be rejected")
	}
	origin, err := store.AddAllowedOrigin("https://claude.ai/chat")
	if err != nil || origin != "https://claude.ai" {
		t.Fatalf("unexpected AddAllowedOrigin result: %q %v", origin, err)
	}

	// Tool policy
	ro := true
	if _, err := store.UpdateToolPolicy(&ro, "", nil); err != nil {
		t.Fatalf("UpdateToolPolicy failed: %v", err)
	}
	if store.IsToolEnabled("edit_file") {
		t.Fatalf("expected edit_file blocked under ReadOnly")
	}
	if !store.IsToolEnabled("read_file") {
		t.Fatalf("expected read_file enabled under ReadOnly")
	}

	// OAuth validation
	oauthMode := "oauth"
	builtinProvider := "builtin"
	externalProvider := "external"
	allowDCR := false
	accessTTL := int64(10)   // should clamp to 300
	refreshTTL := int64(99999999) // should clamp to 7776000
	updatedBuiltin, err := store.UpdateOAuth(OAuthPatch{
		Mode:                     &oauthMode,
		Provider:                 &builtinProvider,
		AllowDynamicRegistration: &allowDCR,
		AccessTokenTTLSec:        &accessTTL,
		RefreshTokenTTLSec:       &refreshTTL,
	})
	if err != nil {
		t.Fatalf("expected builtin oauth without issuer/jwksUri to succeed, got %v", err)
	}
	if updatedBuiltin.Provider != OAuthProviderBuiltin || updatedBuiltin.AllowDynamicRegistration {
		t.Fatalf("unexpected builtin oauth state: %+v", updatedBuiltin)
	}
	if updatedBuiltin.AccessTokenTTLSec != 300 || updatedBuiltin.RefreshTokenTTLSec != 7776000 {
		t.Fatalf("expected clamped TTLs (300, 7776000), got (%d, %d)", updatedBuiltin.AccessTokenTTLSec, updatedBuiltin.RefreshTokenTTLSec)
	}
	if _, err := store.UpdateOAuth(OAuthPatch{Mode: &oauthMode, Provider: &externalProvider}); err == nil {
		t.Fatalf("expected external oauth mode without issuer/jwksUri to fail")
	}
	issuer := "https://auth.example.com/"
	updatedOAuth, err := store.UpdateOAuth(OAuthPatch{Mode: &oauthMode, Provider: &externalProvider, Issuer: &issuer})
	if err != nil || updatedOAuth.Issuer != "https://auth.example.com" {
		t.Fatalf("UpdateOAuth failed: %+v %v", updatedOAuth, err)
	}

	if notified == 0 {
		t.Fatalf("expected subscriber notifications")
	}
}
