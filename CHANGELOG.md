# Changelog

All notable changes to **BridgeMCP** will be documented in this file.

The format is based on Keep a Changelog, and this project adheres to Semantic Versioning.

---

## [1.0.0] - 2026-12-30

### Added
- **All-in-One Go Runtime (`main`) & TypeScript Edition (`ts`):** Single-binary Go 1.24+ runtime (`cmd/bridgemcp`, `internal/*`) with an embedded React 19 + Vite + Tailwind v4 console (`web/embed.go`), native system tray (`fyne.io/systray`), headless mode (`--headless`), and OS-native folder pickers for Linux, macOS, and Windows. Feature-parity Node.js/TypeScript edition is maintained on the `ts` branch.
- **Built-in Self-Hosted OAuth 2.1 Authorization Server:** Full OAuth 2.1 + PKCE (`S256`) + Dynamic Client Registration (RFC 7591) + Protected Resource Metadata (RFC 9728) + Authorization Server Metadata (RFC 8414) + JWKS endpoint + interactive browser consent UI, alongside external OAuth 2.1 JWKS (Cloudflare Access, Supabase Auth, Auth0) and timing-safe Bearer token auth.
- **Connector Branding & Public Brand Icons:** Exposed read-only `/favicon.svg`, `/favicon.ico`, `/icon.png`, `/apple-touch-icon.png`, and `/apple-touch-icon-precomposed.png` behind the `Host` allowlist, plus `serverInfo.title` (`"BridgeMCP"`) and `serverInfo.icons` (SVG + 128x128 PNG) in MCP `initialize`.
- **Streamable HTTP MCP Server & Guarded Tools:** Supports `list_files`, `read_file`, `edit_file`, `write_file`, `delete_to_trash`, `search_code`, and `run_command` with canonical workspace path sandboxing, shell-free command execution, Read-Only Mode, per-tool toggles, and real-time Human-in-the-Loop (HITL) approvals.
- **Recovery Vault & Audit Log:** Automatic pre-edit backup snapshots (`.mcp-backups/`), recoverable trash vault (`.mcp-trash/`) with console restore/cleanup actions, and paginated real-time activity audit logs via SSE.
- **Cloudflare Quick Tunnel & Release Pipeline:** Built-in Cloudflare Quick Tunnel integration, hardened multi-stage Docker build (GHCR `linux/amd64`, `linux/arm64`), and automated GitHub Actions CI & multi-platform binary releases with SHA-256 checksums.
