# BridgeMCP Architecture

On `main`, BridgeMCP is a single self-contained Go binary (`>= 1.24`) that embeds the React 19 + Tailwind v4 console (`web/dist`) via `//go:embed`, serves the stateless MCP Streamable HTTP endpoint, and runs a native OS system tray icon.

The original Node.js / TypeScript implementation is preserved on the `ts` branch.

## Layout

```text
local-mcp/
├── cmd/
│   └── bridgemcp/
│       └── main.go              # CLI flags, structured JSON slog setup, signal handling
├── internal/
│   ├── app/
│   │   └── app.go               # Dependency wiring, listener, tray/headless selection, shutdown
│   ├── config/
│   │   ├── envfile.go           # .env parser, atomic 0600 writer, 256-bit token generator
│   │   ├── config.go            # Immutable Snapshot, Store with RWMutex & subscribers
│   │   └── mutators.go          # Validated live config mutations synced to .env
│   ├── audit/
│   │   └── store.go             # Bounded ring store, counters, structured slog output
│   ├── approval/
│   │   └── queue.go             # In-memory HITL queue with timeout and cancel safety
│   ├── platform/
│   │   ├── platform.go          # OS-agnostic API (zero switch runtime.GOOS)
│   │   ├── platform_linux.go    # notify-send, zenity/kdialog, wl-copy/xclip/xsel, xdg-open
│   │   ├── platform_darwin.go   # osascript, pbcopy, open
│   │   ├── platform_windows.go  # PowerShell toast/MessageBox/FolderBrowserDialog, clip
│   │   └── platform_other.go    # Safe no-op fallbacks
│   ├── vault/
│   │   ├── atomic.go            # Atomic temp+rename writes, SHA-256, ignored dirs
│   │   ├── backup.go            # .mcp-backups/ snapshots with .meta.json sidecars
│   │   └── trash.go             # .mcp-trash/ recoverable move, cross-device fallback
│   ├── security/
│   │   ├── auth.go              # Constant-time SHA-256 Bearer comparison & masking
│   │   ├── oauth.go             # Stdlib-only JWKS verifier (RS/PS/ES/EdDSA), local hook & RFC 9728
│   │   ├── httpguard.go         # Host/Origin/loopback/CSRF middleware guards
│   │   ├── pathguard.go         # Symlink-safe workspace sandbox & sensitive denylist
│   │   ├── execguard.go         # No-shell allowlisted runner, flag guards, concurrency cap
│   │   └── redact.go            # Regex secret redaction for tokens, JWTs, and DB URIs
│   ├── oauthserver/
│   │   ├── keys.go              # Persisted ES256 (P-256) keypair manager & JWKS (0600)
│   │   ├── ratelimit.go         # Bounded sliding-window per-IP rate limiter
│   │   ├── store.go             # DCR clients, PKCE S256, refresh rotation & reuse detection
│   │   ├── consent_page.go      # html/template consent UI with CSRF & console polling
│   │   └── handler.go           # RFC 8414, JWKS, /oauth/{register,authorize,token,revoke}
│   ├── tunnel/
│   │   └── manager.go           # Cloudflare Quick Tunnel subprocess manager
│   ├── mcp/
│   │   ├── types.go             # JSON-RPC types, ToolMetadata, argument helpers
│   │   ├── registry.go          # Tool interface and deterministic Registry
│   │   ├── tools_fs.go          # list_files, read_file, edit_file, write_file, delete_to_trash
│   │   ├── tools_search.go      # search_code (rg + Go fallback) & playground runner
│   │   ├── tools_exec.go        # run_command
│   │   └── handler.go           # /health, /.well-known/oauth-protected-resource, POST /mcp
│   ├── dashboard/
│   │   ├── state.go             # BridgeState payload matching web/src/types.ts
│   │   ├── sse.go               # Non-blocking SSE broker with 1s uptime heartbeat
│   │   ├── static.go            # Loopback-only embedded SPA static handler
│   │   └── handlers.go          # All /api/dashboard/* GET/POST routes
│   ├── tray/
│   │   ├── icon.go              # Embedded 32x32 PNG and PNG-in-ICO builder
│   │   ├── icon_unix.go         # Uses PNG icon
│   │   ├── icon_windows.go      # Uses ICO icon
│   │   ├── tray_systray.go      # Native tray menu synced with live config/tunnel state
│   │   └── tray_headless.go     # Headless stub (build tag headless or darwin without CGO)
│   └── version/
│       └── version.go           # ldflags-injected version, commit, and build date
├── web/
│   ├── embed.go                 # //go:embed all:dist
│   └── src/                     # React 19 + Vite + Tailwind v4 console source
├── scripts/
│   └── install-desktop.sh       # Linux .desktop menu shortcut installer
├── Makefile                     # build-ui, vet, test, build, build-all
└── Dockerfile                   # Multi-stage static headless Go image
```

## Request Lifecycle

1. **MCP endpoint (`POST /mcp`)**
   - `security.GuardMCPRequest` enforces `Host` allowlist (DNS rebinding), exact-match `Origin` allowlist (CORS/CSRF), and auth (`bearer`, `oauth`, or `hybrid`).
   - Validates `Accept: application/json, text/event-stream`, `Content-Type: application/json`, and 1 MiB body limit.
   - Dispatches `initialize`, `notifications/initialized`, `ping`, `tools/list`, and `tools/call` through `mcp.Registry`, reading an immutable `config.Snapshot`.
   - Records an audit entry with status and latency, triggering an SSE state broadcast.

2. **Loopback console (`/` and `/api/dashboard/*`)**
   - Requires a direct socket from `127.0.0.1` or `::1` with no forwarding headers (`CF-Connecting-IP`, `X-Forwarded-For`, `Forwarded`, `X-Real-IP`).
   - Mutating `POST /api/dashboard/*` calls also require `X-BridgeMCP-Console: 1` and a matching loopback `Origin`.
   - Config updates write `.env` atomically (temp file + `os.Rename`, mode `0600`) and notify both the SSE broker and the system tray outside mutex locks.
   - `http.Server.WriteTimeout` is kept at `0` so long-lived SSE streams never drop.

3. **Approval queue (HITL)**
   - With `MCP_REQUIRE_APPROVAL=true`, mutating tools enqueue a preview in `approval.Manager` and wait on a race-free resolution channel.
   - Connected console tabs receive the prompt via SSE; if no console tab is open in desktop mode, a native OS dialog races alongside the queue.
   - Unanswered items deny automatically after `MCP_APPROVAL_TIMEOUT_MS`.

4. **Backups and trash**
   - `edit_file` and `write_file` snapshot existing file contents into `.mcp-backups/` with `.meta.json` sidecars before atomic replacement.
   - `delete_to_trash` moves entries into `.mcp-trash/` with `meta.json` and supports cross-device copy+remove fallback.
   - Backup previews redact common token, JWT, and database URI patterns before returning text to the UI.
