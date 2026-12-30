<div align="center">

# BridgeMCP

Self-hosted Web-to-Local connector for the **Model Context Protocol (MCP)** over Streamable HTTP, shipped as a single Go binary with a built-in OAuth 2.1 server, native system tray, and embedded React console.

[![License: MIT](https://img.shields.io/badge/license-MIT-18181b.svg)](./LICENSE)
[![Go](https://img.shields.io/badge/go-1.24%2B-00ADD8.svg)](https://go.dev/)
[![MCP](https://img.shields.io/badge/MCP-Streamable%20HTTP-ea580c.svg)](https://modelcontextprotocol.io/)
[![Runtime Deps](https://img.shields.io/badge/go%20deps-1-2563eb.svg)](./go.mod)

**English** · [Bahasa Indonesia](./README.id.md) · [Architecture](./docs/ARCHITECTURE.md) · [Security](./SECURITY.md) · [Contributing](./CONTRIBUTING.md)

<br />

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./docs/screenshots/overview-dark.png" />
  <source media="(prefers-color-scheme: light)" srcset="./docs/screenshots/overview-light.png" />
  <img src="./docs/screenshots/overview-light.png" alt="BridgeMCP local console" width="100%" />
</picture>

</div>

---

BridgeMCP exposes local workspace folders to MCP clients over `POST /mcp` without moving your files to a hosted service. The entire Go backend, built-in OAuth 2.1 authorization server, security sandbox, native system tray, OS notifications/dialogs, and embedded React console compile into one lightweight binary (~8–11 MB).

- Free and MIT licensed. No accounts, no telemetry, no Electron, no Chromium, no hosted relay.
- Single Go runtime dependency: `fyne.io/systray` (pure-Go D-Bus on Linux, native tray on Windows/macOS).
- First run writes `.env` (`0600`) with a generated 256-bit Bearer token.
- Settings updated in the console or tray take effect immediately over SSE and persist atomically to `.env`.
- Runs in **~10.7 MB RSS** headless (~13.4 MB RSS with native system tray on Linux x86_64).

---

## Screenshots

<table>
  <tr>
    <td width="50%">
      <img src="./docs/screenshots/approval-modal.png" alt="Approval popup" />
      <p align="center"><strong>Approval popup.</strong> Shows the target path, diff, or command with a countdown before execution.</p>
    </td>
    <td width="50%">
      <img src="./docs/screenshots/connect-auth.png" alt="Connect and auth screen" />
      <p align="center"><strong>Connect &amp; Auth.</strong> Active endpoint banner, 2-option auth selector (Automatic OAuth 2.1 or Manual Token), client setup guide, and collapsible advanced network/OAuth settings.</p>
    </td>
  </tr>
  <tr>
    <td width="50%">
      <img src="./docs/screenshots/vault.png" alt="Recovery vault" />
      <p align="center"><strong>Recovery Vault.</strong> Pre-edit snapshots from <code>.mcp-backups/</code> and deleted items from <code>.mcp-trash/</code>.</p>
    </td>
    <td width="50%">
      <img src="./docs/screenshots/activity.png" alt="Activity log" />
      <p align="center"><strong>Activity log.</strong> Paginated live SSE stream of MCP calls, rejected requests (401/403), and latency.</p>
    </td>
  </tr>
  <tr>
    <td width="50%">
      <img src="./docs/screenshots/workspaces.png" alt="Workspaces screen" />
      <p align="center"><strong>Workspaces.</strong> Allowed root directories added by path or native OS folder picker.</p>
    </td>
    <td width="50%">
      <img src="./docs/screenshots/overview-dark.png" alt="Dark theme overview" />
      <p align="center"><strong>Dark mode.</strong> Follows system preference on first load and saves manual selection in <code>localStorage</code>.</p>
    </td>
  </tr>
</table>

---

## Architecture

```mermaid
flowchart LR
    AI["MCP Client<br/>(Claude, Cursor, VS Code, ChatGPT, cURL)"] -->|HTTPS + Bearer / OAuth 2.1| TUNNEL["Cloudflare Tunnel<br/>(optional)"]
    TUNNEL -->|/mcp & /oauth/*| GUARD["HTTP & Auth Guards<br/>(Host, Origin, SHA-256 / ES256 / JWKS)"]
    GUARD --> MCP["Stateless MCP Server<br/>(Streamable HTTP POST)"]
    MCP --> SANDBOX["Path Sandbox & Exec Guard<br/>(realpath, no shell, redaction)"]
    SANDBOX --> HITL["Approval Queue & Read-Only Policy"]
    HITL --> WS["Workspace Roots<br/>(.mcp-backups, .mcp-trash)"]

    USER["Local Browser / System Tray"] -->|127.0.0.1 / ::1 only| UI["Embedded Console & Tray<br/>(SSE, never proxied)"]
    UI <-->|Events, OAuth consent & HITL| HITL
```

The embedded console (`/`) and `/api/dashboard/*` only accept direct connections from `127.0.0.1` or `::1` with no forwarding headers (`CF-Connecting-IP`, `X-Forwarded-For`, `X-Forwarded-Host`, `X-Forwarded-Proto`, `Forwarded`, `X-Real-IP`). State-changing calls also require `X-BridgeMCP-Console: 1` and a matching loopback `Origin`. Enabling a tunnel exposes `/mcp`, public OAuth discovery/auth endpoints (when OAuth is enabled), and public brand icons — never the console.

More detail in [docs/ARCHITECTURE.md](./docs/ARCHITECTURE.md).

---

## Quick Start

### Prebuilt binaries (recommended)

Download the binary for your OS from GitHub Releases:

| Platform | File | Notes |
| :--- | :--- | :--- |
| Linux (x64) | `bridgemcp-linux-amd64` | Static binary (`CGO_ENABLED=0`), tray + embedded console |
| Linux (ARM64) | `bridgemcp-linux-arm64` | Static binary (`CGO_ENABLED=0`), tray + embedded console |
| Windows (x64) | `bridgemcp-windows-amd64.exe` | Static binary, tray icon (`.ico`) + embedded console |
| Windows (ARM64) | `bridgemcp-windows-arm64.exe` | Static binary, tray icon (`.ico`) + embedded console |
| macOS (Apple Silicon) | `bridgemcp-darwin-arm64` | Native menu bar tray when built with `CGO_ENABLED=1` |
| macOS (Intel) | `bridgemcp-darwin-amd64` | Native menu bar tray when built with `CGO_ENABLED=1` |

Run from the workspace directory you want to expose:

```bash
# Linux / macOS
chmod +x bridgemcp-linux-amd64
./bridgemcp-linux-amd64
```

On Windows, run `bridgemcp-windows-amd64.exe`. BridgeMCP creates `.env` on first launch, starts the native system tray icon, and opens `http://127.0.0.1:3847/` in your default browser.

> On desktop Linux, launching via double-click runs silently in the **System Tray** (orange 3×3 node icon in the top bar). Install the App Menu shortcut with `bash scripts/install-desktop.sh`.

### CLI flags

```bash
./bridgemcp --version               # Print version, OS/arch, tray support, commit
./bridgemcp --port 4000             # Override MCP_PORT (0 picks an ephemeral port)
./bridgemcp --host 127.0.0.1        # Override MCP_HOST
./bridgemcp --env ./custom.env      # Explicit .env file path
./bridgemcp --headless --no-open    # Server-only mode (no tray, no dialogs, no browser)
./bridgemcp --web-dir ./web/dist    # Serve UI from disk instead of embedded assets
```

### Build from source

Requires **Go >= 1.24** (plus **Node.js 24 / pnpm 10** only if rebuilding the embedded React console in `web/dist`).

```bash
make build      # Produces ./bridgemcp (native tray + embedded console)
make build-all  # Cross-compiles all 6 OS/arch binaries into dist/go/
```

---

## Client Compatibility

| Client | Transport / Auth | Status | Notes |
| :--- | :--- | :--- | :--- |
| Claude Code / Claude Desktop | Streamable HTTP | Works | Use the JSON config snippet in **Connect & Auth**. |
| Cursor / Windsurf / Cline | Streamable HTTP | Works | Set endpoint URL and `Authorization: Bearer <token>`. |
| VS Code (Copilot MCP) | Streamable HTTP | Works | Use the JSON config snippet. |
| Bruno / Postman / cURL | `POST /mcp` | Works | Requires `Accept: application/json, text/event-stream`. |
| Claude.ai (Custom Connectors) | Remote MCP + OAuth 2.1 | Supported | Works with the built-in self-hosted OAuth 2.1 server (or an external IdP) over HTTPS. |
| ChatGPT (Remote MCP) | Remote MCP + OAuth 2.1 | Supported | Requires stable HTTPS (Named Tunnel) and OAuth 2.1 (built-in or external IdP). |
| Gemini web UI | N/A | Not supported | Consumer UI has no custom remote MCP form. Use Gemini CLI, API, or ADK. |
| Legacy HTTP+SSE (`GET`) clients | SSE | Not supported | Stateless `POST /mcp` only. `GET /mcp` returns `405`. |

### Smoke test with cURL

```bash
curl -X POST "http://127.0.0.1:3847/mcp" \
  -H "Authorization: Bearer <YOUR_MCP_AUTH_TOKEN>" \
  -H "Content-Type: application/json" \
  -H "Accept: application/json, text/event-stream" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}'
```

Both `Content-Type: application/json` and `Accept: application/json, text/event-stream` are required by the Streamable HTTP spec.

---

## MCP Tools

| Tool | Access | Behavior |
| :--- | :--- | :--- |
| `list_files` | Read | Lists entries within allowed workspace roots (skips `node_modules`, `.git`, symlinks, and sensitive files). |
| `read_file` | Read | Line-sliced reader (regular files up to 10 MiB) returning line numbers and a SHA-256 content hash. |
| `edit_file` | Write | Exact unique snippet replacement with `.mcp-backups/` snapshot, permission preservation, and optional SHA-256 lock. |
| `write_file` | Write | Atomic create/overwrite with `.mcp-backups/` snapshot and optional SHA-256 lock. |
| `delete_to_trash` | Write | Moves target to `.mcp-trash/` for recovery instead of unlinking permanently. |
| `search_code` | Read | Regex/text search via `rg` with a pure-Go fallback, excluding sensitive file patterns. |
| `run_command` | Exec | Runs allowlisted binaries (`git`, `rg`, `fd`, `fdfind`, `pnpm`, `tsc`, `node`) with no shell. |

---

## Security Model and Limits

What is enforced today:

- **Console isolation.** Loopback socket check (`127.0.0.1` / `::1`), proxy header rejection (`X-Forwarded-*`, `CF-Connecting-IP`, `Forwarded`, `X-Real-IP`), `X-BridgeMCP-Console: 1`, loopback `Origin` match on mutations, `X-Frame-Options: DENY`, and CSP on console HTML.
- **Auth & Built-in OAuth 2.1.** Constant-time SHA-256 digest comparison (`crypto/subtle.ConstantTimeCompare`) for static Bearer tokens. Built-in self-hosted OAuth 2.1 Authorization Server issues asymmetric `ES256` JWTs from a persisted `0600` keypair in `.mcp-oauth/`, enforcing PKCE `S256`, Dynamic Client Registration (RFC 7591, capped at 10 redirect URIs), CSRF cookie + nonce-based CSP consent page, single-use refresh token rotation with reuse revocation, immediate auth-code burn on failed validation, RFC 7009 revocation, and per-IP sliding-window rate limiting. Optional external OAuth 2.1 + JWKS mode validates asymmetric JWTs (`RS*`, `PS*`, `ES*`, `EdDSA`) via Go stdlib crypto (`HS*` and `alg: none` are rejected).
- **Host and CORS checks.** Strict `Host` allowlist (DNS rebinding protection) and exact-match `Origin` allowlist on `/mcp` (no `*` wildcards).
- **Path sandbox.** Resolves symlinks with `filepath.EvalSymlinks` (walking up to the nearest existing ancestor for new files) and validates boundaries via `filepath.Rel`. Enforces regular-file checks with a 10 MiB read cap and blocks `.env*`, `.ssh/`, `.git/config`, `.mcp-oauth/`, `id_rsa`/`id_ed25519`, `*.pem`, `*.key`, `.npmrc`, and `.aws/credentials`.
- **Command runner.** Direct `exec.CommandContext` (no shell), binary allowlist, flag guards (`git -c/--config-env/--upload-pack/--exec`, `node -e/-p/-r/--import/--loader`), filtered environment variables, max 3 concurrent processes, timeout with `WaitDelay`, 256 KB per-stream output cap, and regex redaction for tokens, `bmcp_*` secrets, JWTs, and database URIs.
- **Recovery and approvals.** Read-Only mode, per-tool switches, realtime HITL approval popup in the console (with injection-safe native OS dialog fallback when no console tab is open), pre-edit backups with metadata sidecars, and recoverable trash relocation.

Known limits to account for before exposing `/mcp` publicly:

- Per-IP rate limiting is enforced on built-in OAuth endpoints (`/oauth/*`), while `/mcp` itself relies on authentication and concurrency/body-size limits.
- `run_command` blocks inline execution flags (`node -e/-p/-r/--import/--loader`), but `node` and `pnpm` can still execute scripts inside the workspace. Keep `MCP_REQUIRE_APPROVAL=true` or `MCP_READ_ONLY=true` when connecting untrusted or public clients.
- Cloudflare Quick Tunnels (`trycloudflare.com`) have no SLA and occasionally return `NXDOMAIN` or Error 1016. Use a Named Tunnel for anything long-lived.

Full details and reporting instructions: [SECURITY.md](./SECURITY.md).

---

## OAuth 2.1 Setup (Optional)

Default mode is `MCP_AUTH_MODE=bearer`. Switch to **Automatic Sign-In (OAuth 2.1)** or `hybrid` in **Connect & Auth** (or `.env`) to publish `/.well-known/oauth-protected-resource` and `/.well-known/oauth-authorization-server`.

- **Built-in Self-Hosted OAuth 2.1 Server (default provider):** Zero external IdP required. Supports Dynamic Client Registration (RFC 7591), PKCE `S256`, interactive browser consent (with one-click approval in the local console), session revocation, and ES256 signing key rotation.
- **External IdP (optional):** Built-in presets prefill the form for:
  - **Cloudflare Access** (`RS256`, `/cdn-cgi/access/certs`, Application AUD tag)
  - **Supabase Auth** (`ES256` or `RS256`, `/auth/v1/.well-known/jwks.json`; symmetric `HS256` is rejected)
  - **Auth0** (API Identifier matching your `/mcp` URL; optional scopes)

---

## Docker

```bash
export MCP_AUTH_TOKEN="$(openssl rand -hex 32)"
export HOST_WORKSPACE_DIR="/path/to/your/workspace"
docker compose up -d --build
```

The container builds a minimal Alpine image running the static headless Go binary (`--headless --no-open`) with `git`, `ripgrep`, and `ca-certificates`.

---

## Environment Variables

| Variable | Default | Description |
| :--- | :--- | :--- |
| `MCP_HOST` | `127.0.0.1` | Bind address (set `0.0.0.0` only inside Docker with host loopback port mapping). |
| `MCP_PORT` | `3847` | Listening port. |
| `MCP_AUTH_MODE` | `bearer` | `bearer`, `oauth`, or `hybrid`. |
| `MCP_AUTH_TOKEN` | *(generated)* | Bearer token (min 32 chars; 64 hex chars generated on first launch). |
| `MCP_OAUTH_PROVIDER` | `builtin` | `builtin` (self-hosted OAuth 2.1 server) or `external` (OIDC/JWKS IdP). |
| `MCP_OAUTH_ALLOW_DCR` | `true` | Allow Dynamic Client Registration (`POST /oauth/register`) for built-in OAuth. |
| `MCP_OAUTH_ACCESS_TTL_SEC` | `3600` | Built-in OAuth access token lifetime in seconds (`300`–`86400`). |
| `MCP_OAUTH_REFRESH_TTL_SEC` | `2592000` | Built-in OAuth refresh token lifetime in seconds (`3600`–`7776000`). |
| `MCP_OAUTH_OWNER_SECRET` | *(falls back to Bearer token)* | Optional custom passphrase for the built-in OAuth consent page. |
| `MCP_OAUTH_DATA_DIR` | `./.mcp-oauth` | Directory storing the persisted ES256 signing key and OAuth state (`0600`). |
| `MCP_OAUTH_ISSUER` | *(auto / request origin)* | OIDC/OAuth issuer URL (auto-discovers JWKS URI in `external` mode). |
| `MCP_OAUTH_JWKS_URI` | *(auto)* | Explicit JWKS endpoint URL (for `external` provider). |
| `MCP_OAUTH_AUDIENCE` | *(resource URL)* | Expected JWT `aud` claim. |
| `MCP_OAUTH_RESOURCE_URL` | *(request URL)* | Canonical resource URL for RFC 9728 metadata. |
| `MCP_OAUTH_SCOPES` | *(empty)* | Comma- or space-separated required scopes. |
| `MCP_WORKSPACE_ROOTS` | current working directory | Comma-separated allowed directories. |
| `MCP_ALLOWED_ORIGINS` | `http://localhost:3000` | Exact browser `Origin` allowlist for CORS. |
| `MCP_TUNNEL_HOSTS` | *(empty)* | Allowed remote `Host` values (editable in Console). |
| `MCP_REQUIRE_APPROVAL` | `false` | Require approval popup before mutating tools run. |
| `MCP_APPROVAL_TIMEOUT_MS` | `60000` | Timeout in ms before unanswered approval requests are denied. |
| `MCP_READ_ONLY` | `false` | Disable `edit_file`, `write_file`, `delete_to_trash`, and `run_command`. |
| `MCP_DISABLED_TOOLS` | *(empty)* | Comma-separated tool names to disable individually. |
| `MCP_AUTO_OPEN` | `true` | Set `false` to skip opening a browser tab on start. |

---

## Troubleshooting

- **`405 Method not allowed in stateless mode`**: `GET` sent to `/mcp`. Use `POST`.
- **`406 Not Acceptable`**: Missing `Accept: application/json, text/event-stream`.
- **`415 Unsupported Media Type`**: Missing `Content-Type: application/json`.
- **`403 Forbidden: invalid Host header`**: Add the tunnel hostname under **Connect & Auth -> Advanced Settings -> Network** or `MCP_TUNNEL_HOSTS`.
- **`NXDOMAIN` / Error 1016 on `trycloudflare.com`**: Cloudflare quick tunnel DNS record was dropped or failed to publish. Restart the tunnel or switch to a Named Tunnel. On Named Tunnel ingress, omit any trailing slash in Service URL (`http://127.0.0.1:3847`, not `http://127.0.0.1:3847/`).

---

## Memory Footprint

Measured on Linux x86_64:

- Go binary (`./bridgemcp --headless --no-open`): **~10.7 MB RSS** (`~2.2 MB` heap/anon, `~8.5 MB` file/shared, `0 MB` swap)
- Go binary with native system tray (`./bridgemcp`): **~13.4 MB RSS**

---

## Development

```bash
pnpm --dir web typecheck  # Typecheck React console
make build-ui             # Build React console into web/dist/
make vet                  # Run go vet ./...
make test                 # Run go test -race -count=1 ./...
make build                # Build ./bridgemcp for current OS/arch
make build-all            # Build all 6 OS/arch binaries into dist/go/
```

## License

[MIT](./LICENSE)
