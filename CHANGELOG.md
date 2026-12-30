# Changelog

All notable changes to **BridgeMCP** will be documented in this file.

The format is based on Keep a Changelog, and this project adheres to Semantic Versioning (`0.x` pre-1.0 development series).

---

## [0.2.0] - 2026-12-31

### Changed
- **Breaking:** the bundled `docker-compose.yml` now starts in Read-Only mode (`MCP_READ_ONLY=true`) because the local console is loopback-only and cannot answer HITL prompts over standard Docker port mappings. Set `MCP_READ_ONLY=false` and `MCP_REQUIRE_APPROVAL=false` to allow unattended writes for trusted clients.
- `MCP_REQUIRE_APPROVAL` now defaults to `true` for safer out-of-the-box local usage.

### Security
- Expanded secret redaction in `RedactSecrets` to also mask `bmcp_cli_*` client secrets and 64-character hex tokens.

### Documentation
- Merged the full user guide and reference into `README.md` and `README.id.md` with per-OS installation steps and refreshed English & Indonesian console screenshots.
- Added adaptive light/dark architectural hero banners (`docs/assets/banner-light.svg`, `docs/assets/banner-dark.svg`) and updated README header branding and release/CI badges.

## [0.1.0] - 2026-12-30

### Added
- **All-in-One Go 1.24+ Runtime:** Single-binary Go runtime (`cmd/bridgemcp`, `internal/*`) with an embedded React 19 + Vite + Tailwind v4 console (`web/embed.go`), native system tray (`fyne.io/systray`), headless mode (`--headless`), and injection-safe OS-native notifications, dialogs, and folder pickers for Linux, macOS, and Windows.
- **Built-in Self-Hosted OAuth 2.1 Authorization Server:** Full OAuth 2.1 + PKCE (`S256`) + Dynamic Client Registration (RFC 7591) + Protected Resource Metadata (RFC 9728) + Authorization Server Metadata (RFC 8414) + ES256 JWKS endpoint + nonce-CSP interactive consent UI + per-IP sliding-window rate limiting, alongside external OAuth 2.1 JWKS (Cloudflare Access, Supabase Auth, Auth0) and constant-time Bearer token auth.
- **Redesigned Connect & Auth Console:** Symmetrical progressive-disclosure UI with an active endpoint banner, simple 2-option auth selector (Automatic OAuth 2.1 vs Manual Token), step-by-step client guide, and collapsible advanced tabs for Network, OAuth Provider, and Sessions/Clients.
- **Connector Branding & Public Brand Icons:** Unified 3×3 orange node brand mark across the console, system tray, consent page, and public read-only icon endpoints (`/favicon.svg`, `/favicon.ico`, `/icon.png`, `/apple-touch-icon.png`, `/apple-touch-icon-precomposed.png`), plus `serverInfo.title` (`"BridgeMCP"`) and `serverInfo.icons` in MCP `initialize`.
- **Streamable HTTP MCP Server & Hardened Tools:** Supports `list_files`, `read_file`, `edit_file`, `write_file`, `delete_to_trash`, `search_code`, and `run_command` with canonical workspace path sandboxing, 10 MiB bounded regular-file reads, shell-free command execution, Read-Only Mode, per-tool toggles, and real-time Human-in-the-Loop (HITL) approvals.
- **Recovery Vault & Audit Log:** Automatic pre-edit backup snapshots (`.mcp-backups/`) with file-mode preservation, recoverable trash vault (`.mcp-trash/`) with console restore/cleanup actions, and paginated real-time activity audit logs via SSE.
- **Cloudflare Quick Tunnel & Release Pipeline:** Built-in Cloudflare Quick Tunnel integration, hardened multi-stage Alpine Docker build (GHCR `linux/amd64`, `linux/arm64`), and automated GitHub Actions CI & multi-platform binary releases with SHA-256 checksums.
