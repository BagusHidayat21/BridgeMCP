# BridgeMCP Architecture

BridgeMCP is a single self-contained Go binary (`>= 1.24`) that embeds the React 19 + Tailwind v4 console (`web/dist`) via `//go:embed`, serves the stateless MCP Streamable HTTP endpoint and built-in OAuth 2.1 authorization server, and runs a native OS system tray icon.

## Layout

```text
BridgeMCP/
├── cmd/
│   └── bridgemcp/
│       └── main.go                  # CLI flags, structured JSON slog setup, signal handling
├── internal/
│   ├── app/
│   │   ├── app.go                   # Dependency wiring, listener, tray/headless mode, graceful shutdown
│   │   └── tray_adapter.go          # Bridges system tray actions & live state to config/tunnel
│   ├── config/
│   │   ├── types.go                 # Immutable Snapshot, OAuth/Approval/ToolPolicy models
│   │   ├── parse.go                 # Env & URL/host/origin/scope validators & clamp helpers
│   │   ├── envfile.go               # Serialized .env parser/writer (0600, newline-sanitized, atomic)
│   │   ├── store.go                 # LoadOrBootstrap, RWMutex Store, Snapshot & subscribers
│   │   ├── mutators_auth.go         # Persist-before-commit RotateToken & UpdateOAuth
│   │   ├── mutators_policy.go       # Persist-before-commit UpdateToolPolicy & UpdateApproval
│   │   └── mutators_network.go      # Persist-before-commit WorkspaceRoots, TunnelHosts & Origins
│   ├── audit/
│   │   └── store.go                 # Bounded in-place ring store, counters, structured slog output
│   ├── approval/
│   │   └── queue.go                 # In-memory HITL queue with timeout, cancel safety & UTF-8 truncation
│   ├── platform/
│   │   ├── platform.go              # OS-agnostic API (zero switch runtime.GOOS)
│   │   ├── platform_linux.go        # notify-send, zenity/kdialog, wl-copy/xclip/xsel, xdg-open
│   │   ├── platform_darwin.go       # osascript (argv-safe), pbcopy, open
│   │   ├── platform_windows.go      # PowerShell (env-var-safe), clip, rundll32 URL handler
│   │   └── platform_other.go        # Safe no-op fallbacks
│   ├── vault/
│   │   ├── atomic.go                # Atomic temp+rename writes (preserves file mode), SHA-256
│   │   ├── backup.go                # .mcp-backups/ snapshots, bounded preview & restore
│   │   └── trash.go                 # .mcp-trash/ recoverable move, symlink-safe cross-device fallback
│   ├── security/
│   │   ├── auth.go                  # Constant-time SHA-256 Bearer comparison & RFC 9110 parsing
│   │   ├── oauth_jwks.go            # Bounded OIDC/JWKS fetch & cache, JWK parser, JWT signature verify
│   │   ├── oauth_verifier.go        # OAuthVerifier (built-in local hook & external claim/scope checks)
│   │   ├── oauth_metadata.go        # Request origin/issuer/resource resolution & RFC 9728 metadata
│   │   ├── httpguard.go             # Host/Origin/loopback/CSRF guards (IPv4 & IPv6 ::1)
│   │   ├── pathguard.go             # Symlink-safe workspace sandbox & sensitive file denylist
│   │   ├── execguard.go             # No-shell allowlisted runner, flag guards, semaphore & WaitDelay
│   │   └── redact.go                # Regex secret redaction (API tokens, bmcp_*, 64-char hex, JWTs, DB URIs)
│   ├── oauthserver/
│   │   ├── types.go                 # Client, RefreshSession, PendingAuth, AuthCode & snapshot models
│   │   ├── validation.go            # Redirect URI, RFC 8252 loopback match, PKCE S256 & owner secret
│   │   ├── keys.go                  # Persisted ES256 (P-256) keypair manager & JWKS (0600)
│   │   ├── ratelimit.go             # Bounded sliding-window per-IP rate limiter & trusted-proxy IP
│   │   ├── store.go                 # Server lifecycle, state.json persistence, prune & Snapshot
│   │   ├── clients.go               # DCR/manual client registration (max 10 URIs), eviction & cloning
│   │   ├── consent.go               # Pending auth queue, console decide, consent form & polling
│   │   ├── tokens.go                # Auth code burn/exchange, refresh rotation, reuse revocation & verify
│   │   ├── consent_page.go          # html/template consent UI with per-request nonce CSP & polling
│   │   ├── handler.go               # Route registration, enable guard & CORS/method helpers
│   │   ├── handler_discovery.go     # RFC 8414 metadata & /.well-known/jwks.json
│   │   ├── handler_register.go      # RFC 7591 Dynamic Client Registration (/oauth/register)
│   │   ├── handler_authorize.go     # /oauth/authorize (GET/POST) & /oauth/authorize/status
│   │   └── handler_token.go         # /oauth/token (Basic/body auth) & /oauth/revoke (RFC 7009)
│   ├── tunnel/
│   │   └── manager.go               # Cloudflare Quick Tunnel subprocess manager with start guard
│   ├── mcp/
│   │   ├── types.go                 # JSON-RPC types, ToolMetadata, argument & rune-safe helpers
│   │   ├── brand.go                 # Public 3x3 node brand icons (SVG, PNG 128x128, ICO)
│   │   ├── registry.go              # Tool interface and deterministic Registry
│   │   ├── tools_fs_read.go         # list_files & bounded regular-file read_file
│   │   ├── tools_fs_write.go        # edit_file, write_file & delete_to_trash
│   │   ├── tools_search.go          # search_code (rg + Go fallback, denylist-aware) & playground
│   │   ├── tools_exec.go            # run_command
│   │   └── handler.go               # /health, RFC 9728 metadata, brand icons, POST /mcp
│   ├── dashboard/
│   │   ├── state.go                 # BridgeState payload matching web/src/types.ts
│   │   ├── sse.go                   # Non-blocking SSE broker with shutdown guard & 1s heartbeat
│   │   ├── static.go                # Loopback-only embedded SPA static handler with CSP/X-Frame-Options
│   │   ├── http_helpers.go          # MaxBytesReader JSON decoder, loopback & CSRF wrappers
│   │   ├── handlers.go              # Handler deps & Go 1.22+ method-prefixed route registration
│   │   └── handlers_*.go            # Domain handlers: system, auth, oauth, workspaces, network, policy, vault
│   ├── tray/
│   │   ├── icon.go                  # Embedded 32x32 3x3 node PNG and PNG-in-ICO builder
│   │   ├── icon_unix.go             # Uses PNG icon
│   │   ├── icon_windows.go          # Uses ICO icon
│   │   ├── tray_systray.go          # Native tray menu synced with live config/tunnel state
│   │   └── tray_headless.go         # Headless stub (build tag headless or darwin without CGO)
│   └── version/
│       └── version.go               # ldflags-injected version, commit, and build date
├── web/
│   ├── embed.go                     # //go:embed all:dist
│   └── src/                         # React 19 + Vite + Tailwind v4 console (SRP hooks, pages, modals)
├── scripts/
│   └── install-desktop.sh           # Linux .desktop menu shortcut installer
├── Makefile                         # build-ui, vet, test, build, build-all
└── Dockerfile                       # Multi-stage static headless Go image
```

## Request Lifecycle

1. **MCP endpoint (`POST /mcp`)**
   - `security.GuardMCPRequest` enforces `Host` allowlist (DNS rebinding), exact-match `Origin` allowlist (CORS/CSRF), and auth (`bearer`, `oauth`, or `hybrid`).
   - Validates `Accept: application/json, text/event-stream`, `Content-Type: application/json`, and 1 MiB body limit via `http.MaxBytesReader`.
   - Dispatches `initialize`, `notifications/initialized`, `ping`, `tools/list`, and `tools/call` through `mcp.Registry`, reading an immutable `config.Snapshot`.
   - Records `mcp_request` or `mcp_error` audit entries with actual HTTP status and latency, triggering an SSE state broadcast.

2. **Built-in OAuth 2.1 server (`/.well-known/*`, `/oauth/*`)**
   - Enabled when `MCP_AUTH_MODE` is `oauth` or `hybrid` with `MCP_OAUTH_PROVIDER=builtin`.
   - Publishes RFC 8414 metadata and ES256 JWKS, registers clients via RFC 7591 DCR (or manual creation from the console), presents a CSRF-cookie + nonce-CSP consent page with live console polling, exchanges PKCE `S256` auth codes (burning codes on failed validation), rotates single-use refresh tokens with family reuse revocation, and supports RFC 7009 revocation.

3. **Loopback console (`/` and `/api/dashboard/*`)**
   - Requires a direct socket from `127.0.0.1` or `::1` with no forwarding headers (`CF-Connecting-IP`, `X-Forwarded-*`, `Forwarded`, `X-Real-IP`).
   - Mutating `POST /api/dashboard/*` calls also require `X-BridgeMCP-Console: 1` and a matching loopback `Origin`.
   - Config updates persist `.env` atomically (serialized, newline-sanitized, temp file + `os.Chmod(0600)` + `os.Rename`) before committing in-memory state, and notify both the SSE broker and system tray outside mutex locks.
   - `http.Server.WriteTimeout` is kept at `0` so long-lived SSE streams never drop, while `ReadHeaderTimeout`, `IdleTimeout`, and `MaxHeaderBytes` remain bounded.

4. **Approval queue (HITL)**
   - With `MCP_REQUIRE_APPROVAL=true`, mutating tools enqueue a redacted preview in `approval.Manager` and wait on a race-free resolution channel.
   - Connected console tabs receive the prompt via SSE; if no console tab is open in desktop mode, an injection-safe native OS dialog races alongside the queue.
   - Unanswered items deny automatically after `MCP_APPROVAL_TIMEOUT_MS`.

5. **Backups and trash**
   - `edit_file` and `write_file` snapshot existing file contents into `.mcp-backups/` with `.meta.json` sidecars before atomic replacement (preserving original file permissions).
   - `delete_to_trash` moves entries into `.mcp-trash/` with `meta.json` and supports symlink-preserving cross-device copy+remove fallback.
   - Backup previews bound reads to 10 MiB and redact common token, `bmcp_*`, 64-char hex, JWT, and database URI patterns before returning text to the UI.
