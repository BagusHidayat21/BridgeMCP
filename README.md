<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./docs/assets/banner-dark.svg" />
    <img src="./docs/assets/banner-light.svg" alt="BridgeMCP — Self-Hosted Web-to-Local MCP Connector" width="100%" />
  </picture>

  <h3>Give Web &amp; Local AI safe, direct access to your machine — without surrendering control.</h3>

  <p>
    A single <strong>~9 MB Go binary</strong> combining a Streamable HTTP MCP server, built-in OAuth 2.1 authorization server,<br />
    native system tray, and embedded React console — <strong>zero Electron, zero cloud relay, zero telemetry.</strong>
  </p>

  <p>
    <a href="https://github.com/BagusHidayat21/BridgeMCP/releases"><img src="https://img.shields.io/github/v/release/BagusHidayat21/BridgeMCP?style=flat-square&color=ea580c&label=release" alt="Latest Release" /></a>
    <a href="https://github.com/BagusHidayat21/BridgeMCP/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/BagusHidayat21/BridgeMCP/ci.yml?style=flat-square&label=CI" alt="CI Status" /></a>
    <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.24%2B-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.24+" /></a>
    <a href="https://modelcontextprotocol.io/"><img src="https://img.shields.io/badge/MCP-Streamable%20HTTP-ea580c?style=flat-square" alt="MCP Streamable HTTP" /></a>
    <a href="./go.mod"><img src="https://img.shields.io/badge/Go%20Deps-1-2563eb?style=flat-square" alt="Runtime Deps" /></a>
    <a href="./LICENSE"><img src="https://img.shields.io/badge/License-MIT-18181b?style=flat-square" alt="License: MIT" /></a>
  </p>

  <p>
    <a href="#2-installation"><strong>Install</strong></a> ·
    <a href="#3-user-guide">Quick Start</a> ·
    <a href="#7-security">Security</a> ·
    <a href="#9-architecture">Architecture</a>
    &nbsp;&nbsp;|&nbsp;&nbsp;
    <strong>English</strong> · <a href="./README.id.md">Bahasa Indonesia</a>
  </p>
</div>

<br />

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./docs/screenshots/overview-dark.png" />
  <img src="./docs/screenshots/overview-light.png" alt="BridgeMCP local console" width="100%" />
</picture>

<br />

| Single Binary | Ultra-Light Footprint | Defense-in-Depth | 100% Local-First |
| :---: | :---: | :---: | :---: |
| **~8–11 MB** for Win, macOS & Linux | **~10.7 MB RAM** · Zero Electron | **OAuth 2.1**, HITL & Path Sandbox | **No Relay**, No Account, No Telemetry |

---

## Contents

1. [Overview](#1-overview)
2. [Installation](#2-installation)
3. [User Guide](#3-user-guide)
4. [Client Compatibility](#4-client-compatibility)
5. [Configuration](#5-configuration)
6. [MCP Tools and API](#6-mcp-tools-and-api)
7. [Security](#7-security)
8. [Troubleshooting](#8-troubleshooting)
9. [Architecture](#9-architecture)
10. [Development](#10-development)

## 1. Overview

BridgeMCP exposes local workspace folders to MCP clients over `POST /mcp` without moving your files to a hosted service.

- Free and MIT licensed. No accounts, no telemetry, no Electron, no Chromium, no hosted relay.
- One binary (~8–11 MB) for Windows, macOS, and Linux.
- Single Go runtime dependency: `fyne.io/systray`.
- First run writes `.env` (`0600`) with a generated 256-bit Bearer token.
- Settings changed in the console or tray apply immediately and are saved to `.env`.
- About 10.7 MB RSS headless and 13.4 MB with the system tray (Linux x86_64).

## 2. Installation

### Prebuilt binaries (recommended)

Download your file from GitHub Releases:

| Computer | File |
| :--- | :--- |
| Windows x64 (most PCs) | `bridgemcp-windows-amd64.exe` |
| Windows ARM64 | `bridgemcp-windows-arm64.exe` |
| macOS, Apple chip | `bridgemcp-darwin-arm64` |
| macOS, Intel chip | `bridgemcp-darwin-amd64` |
| Linux x64 | `bridgemcp-linux-amd64` |
| Linux ARM64 | `bridgemcp-linux-arm64` |

Install the binary in a standard application directory. Project folders accessible to the AI are managed directly from the **Workspaces** tab.

**Windows:**

1. Create `%LOCALAPPDATA%\BridgeMCP\` and move the downloaded `.exe` there as `bridgemcp.exe`.
2. Double-click `bridgemcp.exe` (optionally pin a shortcut to the Start Menu or Desktop). If SmartScreen appears, click **More info → Run anyway**.

Configuration (`.env`) is saved next to `bridgemcp.exe`. Add `%LOCALAPPDATA%\BridgeMCP` to your user `PATH` if you also want to run `bridgemcp` from Terminal.

**macOS:** in Terminal (use `bridgemcp-darwin-amd64` on Intel):

```bash
mkdir -p ~/.local/bin ~/.config/bridgemcp
mv ~/Downloads/bridgemcp-darwin-arm64 ~/.local/bin/bridgemcp
chmod +x ~/.local/bin/bridgemcp
~/.local/bin/bridgemcp --env ~/.config/bridgemcp/.env
```

Add `~/.local/bin` to your `PATH` (or install to `/usr/local/bin/bridgemcp`) to run `bridgemcp` from anywhere. If macOS blocks it, open **System Settings → Privacy & Security** and click **Open Anyway**.

**Linux:** (use `bridgemcp-linux-arm64` on ARM):

```bash
mkdir -p ~/.local/bin ~/.config/bridgemcp
mv ~/Downloads/bridgemcp-linux-amd64 ~/.local/bin/bridgemcp
chmod +x ~/.local/bin/bridgemcp
~/.local/bin/bridgemcp --env ~/.config/bridgemcp/.env
```

Ensure `~/.local/bin` is in your `PATH` to run `bridgemcp` from anywhere. On desktop Linux, BridgeMCP runs in the system tray (orange 3×3 node icon); add an app menu shortcut with `bash scripts/install-desktop.sh` from the source repository.

Only bypass OS security warnings for files from the official GitHub Releases page.

### Docker

```bash
export MCP_AUTH_TOKEN="$(openssl rand -hex 32)"
export HOST_WORKSPACE_DIR="/path/to/your/workspace"
docker compose up -d --build
```

The container runs a headless Alpine image with `git`, `ripgrep`, and `ca-certificates`.

> **Write access in Docker:** the bundled `docker-compose.yml` starts in Read-Only mode, because the console only accepts loopback connections and write requests cannot be approved from a standard port mapping. To allow writes without approval (trusted clients only):
>
> ```bash
> export MCP_READ_ONLY=false MCP_REQUIRE_APPROVAL=false
> docker compose up -d
> ```

### Build from source

Requires Go 1.24+. Node.js 24 and pnpm 10 are needed only to rebuild the console.

```bash
make build      # ./bridgemcp for this computer
make build-all  # all 6 OS/arch binaries in dist/go/
```

## 3. User Guide

### Step 1: Open the console

BridgeMCP opens `http://127.0.0.1:3847/` in your browser. Use the top bar to switch language or theme.

### Step 2: Choose your folders

1. Open **Workspaces**.
2. Click **Pick Folder**, or type a path and click **Add** to include the project folders you want the AI to access.
3. Remove the default startup folder (or any folder the AI does not need).

![Workspaces](./docs/screenshots/workspaces.png)

### Step 3: Set the safety level

| You want the AI to | Setting |
| :--- | :--- |
| Only read | Turn on **Read-Only** |
| Edit, but ask you first (default) | Keep **HITL** on |
| Edit without asking | Turn both off (trusted clients only) |

With HITL on, check the file or command in the popup, then click **Approve** or **Deny**. Unanswered requests are denied after 60 seconds.

![Approval popup](./docs/screenshots/approval-modal.png)

### Step 4: Connect your AI app

Open **Connect & Auth**.

![Connect and Auth](./docs/screenshots/connect-auth.png)

**App on this computer** (Claude Code, Cursor, VS Code):

1. Select **Access Key (Static Token)**.
2. In **Quick Connect Guide**, open the **Editor** tab.
3. Click **Copy Config** and paste it into your app's MCP settings.
4. Restart the app.

**Web AI** (Claude, ChatGPT, Gemini):

1. Get a public HTTPS address: **Quick Tunnel** for a trial, or a **Custom Domain** (Named Tunnel) for daily use. ChatGPT needs the Custom Domain.
2. Select **Automatic Sign-In (OAuth)**.
3. Copy the **MCP Server Address** into the Connector / MCP settings of your AI app.
4. When asked, click **Authorize**.

### Step 5: Test the connection

1. Open **Playground**, choose `list_files`, and click **Run**.
2. Ask your AI app: "List the files in my workspace."

![Playground](./docs/screenshots/playground.png)

### Step 6: Undo a change

1. Open **Recovery Vault**.
2. Edited file: in **Backups**, click **Diff** to compare, then **Undo**.
3. Deleted file: in **Trash**, click **Restore**.

![Recovery Vault](./docs/screenshots/vault.png)

### Step 7: Monitor activity

Open **Activity** to see each request and its latency. Use the **Blocked** filter for rejected ones.

![Activity](./docs/screenshots/activity.png)

## 4. Client Compatibility

| Client | Transport / Auth | Status | Notes |
| :--- | :--- | :--- | :--- |
| Claude Code / Claude Desktop | Streamable HTTP | Works | Use the JSON config from **Connect & Auth** |
| Cursor / Windsurf / Cline | Streamable HTTP | Works | Set the URL and `Authorization: Bearer <token>` |
| VS Code (Copilot MCP) | Streamable HTTP | Works | Use the JSON config |
| Bruno / Postman / cURL | `POST /mcp` | Works | Needs the `Accept` header below |
| Claude.ai (Custom Connectors) | Remote MCP + OAuth 2.1 | Supported | Built-in or external OAuth over HTTPS |
| ChatGPT (Remote MCP) | Remote MCP + OAuth 2.1 | Supported | Needs a stable HTTPS address |
| Gemini | Remote MCP + OAuth 2.1 / Streamable HTTP | Supported | Tested working; support varies by Gemini client |
| Legacy HTTP+SSE (`GET`) | SSE | Not supported | `GET /mcp` returns `405` |

## 5. Configuration

### CLI flags

| Flag | Purpose |
| :--- | :--- |
| `--version` | Print version, OS/arch, tray support, commit |
| `--port 4000` | Override `MCP_PORT` (`0` picks a free port) |
| `--host 127.0.0.1` | Override `MCP_HOST` |
| `--env ./custom.env` | Use another `.env` file |
| `--headless` | No system tray or OS dialogs |
| `--no-open` | Do not open the browser |
| `--web-dir ./web/dist` | Serve the console from disk |

### Environment variables

| Variable | Default | Description |
| :--- | :--- | :--- |
| `MCP_HOST` | `127.0.0.1` | Bind address (`0.0.0.0` only inside Docker with loopback port mapping) |
| `MCP_PORT` | `3847` | Listening port |
| `MCP_WORKSPACE_ROOTS` | current folder | Comma-separated allowed folders |
| `MCP_AUTH_MODE` | `bearer` | `bearer`, `oauth`, or `hybrid` |
| `MCP_AUTH_TOKEN` | generated | Bearer token, min 32 characters |
| `MCP_REQUIRE_APPROVAL` | `true` | Ask before write and exec tools run |
| `MCP_APPROVAL_TIMEOUT_MS` | `60000` | Deny unanswered requests after this |
| `MCP_READ_ONLY` | `false` | Disable `edit_file`, `write_file`, `delete_to_trash`, `run_command` |
| `MCP_DISABLED_TOOLS` | empty | Comma-separated tools to disable |
| `MCP_ALLOWED_ORIGINS` | `http://localhost:3000` | Exact browser `Origin` allowlist |
| `MCP_TUNNEL_HOSTS` | empty | Allowed remote `Host` values |
| `MCP_AUTO_OPEN` | `true` | Open the browser on start |
| `MCP_OAUTH_PROVIDER` | `builtin` | `builtin` or `external` |
| `MCP_OAUTH_ALLOW_DCR` | `true` | Dynamic Client Registration |
| `MCP_OAUTH_ACCESS_TTL_SEC` | `3600` | Access token lifetime, `300`–`86400` |
| `MCP_OAUTH_REFRESH_TTL_SEC` | `2592000` | Refresh token lifetime, `3600`–`7776000` |
| `MCP_OAUTH_OWNER_SECRET` | Bearer token | Consent page passphrase |
| `MCP_OAUTH_DATA_DIR` | `.mcp-oauth` next to `.env` | Signing key and OAuth state |
| `MCP_OAUTH_ISSUER` | auto | Issuer URL |
| `MCP_OAUTH_JWKS_URI` | auto | JWKS endpoint for `external` |
| `MCP_OAUTH_JWKS_TTL_MS` | `300000` | JWKS cache lifetime |
| `MCP_OAUTH_CLOCK_SKEW_SEC` | `30` | Allowed clock difference for tokens |
| `MCP_OAUTH_AUDIENCE` | resource URL | Expected `aud` claim |
| `MCP_OAUTH_RESOURCE_URL` | request URL | Canonical resource URL |
| `MCP_OAUTH_SCOPES` | empty | Required scopes |

Docker Compose also reads `HOST_WORKSPACE_DIR` (default `./`), the host folder mounted at `/workspace`.

### OAuth 2.1 (optional)

The default is a static Bearer token. Choose **Automatic Sign-In (OAuth)** or `hybrid` to publish `/.well-known/oauth-protected-resource` and `/.well-known/oauth-authorization-server`.

- **Built-in server (default):** no external identity provider. Supports Dynamic Client Registration, PKCE `S256`, browser consent, session revocation, and ES256 key rotation.
- **External provider:** presets for Cloudflare Access (`RS256`, `/cdn-cgi/access/certs`, AUD tag), Supabase Auth (`ES256`/`RS256`; `HS256` is rejected), and Auth0 (API Identifier matching your `/mcp` URL).

## 6. MCP Tools and API

| Tool | Access | Behavior |
| :--- | :--- | :--- |
| `list_files` | Read | Lists workspace entries; skips `node_modules`, `.git`, symlinks, sensitive files |
| `read_file` | Read | Line-sliced read up to 10 MiB, with SHA-256 hash |
| `search_code` | Read | Regex/text search via `rg`, with Go fallback |
| `edit_file` | Write | Replaces a unique snippet, with backup and optional hash lock |
| `write_file` | Write | Atomic create/overwrite, with backup and optional hash lock |
| `delete_to_trash` | Write | Moves to `.mcp-trash/` |
| `run_command` | Exec | No shell; allows `git`, `rg`, `fd`, `fdfind`, `pnpm`, `tsc`, `node` if installed |

Health check: `GET /health`. Smoke test:

```bash
curl -X POST "http://127.0.0.1:3847/mcp" \
  -H "Authorization: Bearer <YOUR_MCP_AUTH_TOKEN>" \
  -H "Content-Type: application/json" \
  -H "Accept: application/json, text/event-stream" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}'
```

## 7. Security

- **Console isolation:** loopback only (`127.0.0.1` / `::1`), proxy headers rejected, `X-BridgeMCP-Console: 1` and loopback `Origin` required for changes, `X-Frame-Options: DENY`, and CSP.
- **Authentication:** constant-time SHA-256 digest comparison (`crypto/subtle.ConstantTimeCompare`). Built-in OAuth issues `ES256` JWTs from a `0600` keypair in `.mcp-oauth/`, with PKCE `S256`, Dynamic Client Registration (RFC 7591, max 10 redirect URIs), a consent page with CSRF cookie and nonce-based CSP, single-use refresh token rotation with reuse revocation, auth-code burn on failed validation, RFC 7009 revocation, and per-IP sliding-window rate limits. External mode verifies asymmetric JWTs (`RS*`, `PS*`, `ES*`, `EdDSA`) through JWKS; `HS*` and `none` are rejected.
- **Host and CORS:** strict `Host` allowlist against DNS rebinding and exact-match `Origin` on `/mcp`.
- **Path sandbox:** symlinks are resolved and boundaries checked. `.env*`, `.ssh/`, `.git/config`, `.mcp-oauth/`, `id_rsa`, `id_ed25519`, `*.pem`, `*.key`, `.npmrc`, and `.aws/credentials` are blocked.
- **Command runner:** no shell, binary allowlist, blocked flags (`git -c/--config-env/--upload-pack/--exec`, `node -e/-p/-r/--import/--loader`), filtered environment, 3 concurrent processes, timeouts, 256 KB output cap, and secret redaction.
- **Recovery:** Read-Only mode, per-tool switches, approval popup (native OS dialog if no console tab is open), backups, and trash.

**Known limits before exposing `/mcp`:**

- Rate limiting covers `/oauth/*` only; `/mcp` relies on authentication and size and concurrency limits.
- `node` and `pnpm` can still run scripts inside the workspace. Keep approval or Read-Only on for clients you do not fully trust.
- Quick Tunnels have no uptime guarantee. Use a Named Tunnel for long-term use.

Reporting a vulnerability: see [SECURITY.md](./SECURITY.md).

## 8. Troubleshooting

| Problem | Fix |
| :--- | :--- |
| Console does not open | Check BridgeMCP is running and open the address on the same computer |
| `401` | Copy the config again; a rotated token stops working immediately |
| `403 invalid Host header` | Add the domain in **Advanced Settings → Network & Domains** or `MCP_TUNNEL_HOSTS` |
| `405` | Use `POST /mcp`, not `GET` |
| `406` | Add `Accept: application/json, text/event-stream` |
| `415` | Add `Content-Type: application/json` |
| `NXDOMAIN` / `1016` | Restart the Quick Tunnel or use a Named Tunnel (no trailing slash in Service URL) |
| Write request times out | Approve it in the console; without a desktop session there is no OS dialog |
| AI cannot edit files | Turn off **Read-Only** and check the tool is enabled on **Overview** |

## 9. Architecture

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

A tunnel exposes `/mcp`, the OAuth endpoints (when enabled), and brand icons, never the console. Details: [docs/ARCHITECTURE.md](./docs/ARCHITECTURE.md).

## 10. Development

```bash
pnpm --dir web typecheck                   # Typecheck the console
make build-ui                              # Build the console into web/dist/
make vet                                   # go vet ./...
make test                                  # go test -race -count=1 ./...
make build                                 # Build ./bridgemcp
make build-all                             # Build all 6 binaries
```

See [CONTRIBUTING.md](./CONTRIBUTING.md) and [CHANGELOG.md](./CHANGELOG.md).

## License

[MIT](./LICENSE)
