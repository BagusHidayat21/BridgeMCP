# Contributing to BridgeMCP

Thank you for considering contributing to **BridgeMCP**. We welcome bug reports, security improvements, documentation fixes, and focused feature pull requests.

BridgeMCP is an all-in-one Go application (Streamable HTTP MCP server + built-in OAuth 2.1 server + native system tray + embedded React console).

## Prerequisites

- **Go >= 1.24**
- **Node.js 24+** and **pnpm 10+** (only needed when editing the embedded console UI in `web/src/`)
- Optional: `ripgrep` (`rg`), `cloudflared`, and `zenity`/`kdialog` (Linux GUI dialogs)

## Local Setup

```bash
go mod download
make build
```

If you are editing the React console UI:

```bash
pnpm --dir web install
pnpm --dir web typecheck
make build-ui
make build
```

## Project Layout

```text
cmd/bridgemcp/main.go    # CLI flags, slog setup, signal handling
internal/
  app/                   # Runtime wiring (app.go) & desktop tray adapter (tray_adapter.go)
  approval/              # Realtime HITL approval queue
  audit/                 # Ring-buffer audit store & counters
  config/                # .env bootstrap, serialized 0600 writer, types, parser & domain mutators
  dashboard/             # Loopback Console API split by domain, SSE broker, embedded SPA
  mcp/                   # Stateless MCP handler, Registry, brand icons, read/write/search/exec tools
  oauthserver/           # Built-in OAuth 2.1 server (ES256 keys, DCR, PKCE, consent, tokens, handlers)
  platform/              # Build-tagged OS helpers (linux, darwin, windows, other)
  security/              # Bearer, OAuth 2.1 JWKS/verifier/metadata, HTTP/CSRF, path & exec guards
  tray/                  # Embedded 3x3 PNG/ICO icons, systray menu, headless stub
  tunnel/                # Cloudflare Quick Tunnel lifecycle manager
  vault/                 # .mcp-backups/ and .mcp-trash/ storage with atomic writes
  version/               # Build metadata injected via ldflags
web/                     # React 19 + Vite + Tailwind v4 Console UI + embed.go
```

## Coding & Security Guidelines

1. **Idiomatic Go 1.24 & SRP**: Keep files and packages focused on a single responsibility, avoid `switch runtime.GOOS` (use build-tagged files in `internal/platform/` and `internal/tray/`), and never emit `null` JSON slices for fields expected as arrays by `web/src/types.ts`.
2. **Avoid unnecessary dependencies**: Prefer the Go standard library over third-party modules.
3. **Never weaken security invariants**:
   - Never invoke a shell in `internal/security/execguard.go` or interpolate untrusted strings into OS scripts (`internal/platform/`).
   - Always validate filesystem paths through `security.ResolveSafePath()` and bound regular-file reads.
   - Keep `/` and `/api/dashboard/*` strictly gated by `security.IsLocalLoopbackRequest()` and mutating dashboard routes gated by `security.IsValidLocalMutation()` (`X-BridgeMCP-Console: 1`).
   - Persist configuration updates to disk before committing in-memory state, and never invoke subscriber callbacks while holding a mutex.
   - Keep `http.Server.WriteTimeout` set to `0` so SSE streams stay open.
   - Redact secrets (`security.RedactSecrets()`) before returning file previews or command output.
4. **Tests required**: Every new feature or bug fix must include tests alongside the package (`*_test.go`).

## Verification Before Opening a PR

Run all checks locally and ensure they pass cleanly:

```bash
pnpm --dir web typecheck
make build-ui
go vet ./...
go test -race -count=1 ./...
make build
./bridgemcp --version
```

## Pull Request Process

1. Fork the repository and create a feature branch (`feat/...` or `fix/...`).
2. Keep PRs focused and small with clear per-feature commits so they are easy to review.
3. Describe the problem, the change, and how you verified it in the PR description.
