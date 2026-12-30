# Security Policy

BridgeMCP bridges web-based AI clients to a local developer machine. Security is a first-class design requirement, and we appreciate responsible disclosure of any potential vulnerabilities.

## Supported Versions

| Version | Branch | Supported |
| :--- | :--- | :--- |
| `1.x` (Go) | `main` | Yes |
| `< 1.0` | - | No |

## Security Model & Trust Boundaries

BridgeMCP enforces defense-in-depth across four layers:

1. **Network & Console Isolation**
   - Bare-metal binding defaults strictly to `127.0.0.1`, with `http.Server.MaxHeaderBytes` capped at 64 KiB.
   - The embedded Console UI (`/`) and all `/api/dashboard/*` endpoints reject non-loopback sockets and any request carrying proxy/tunnel headers (`CF-Connecting-IP`, `X-Forwarded-For`, `X-Forwarded-Host`, `X-Forwarded-Proto`, `Forwarded`, `X-Real-IP`).
   - Mutating Console endpoints additionally require the custom header `X-BridgeMCP-Console: 1` and a matching loopback `Origin`.
   - Console assets enforce `X-Frame-Options: DENY` and a strict `Content-Security-Policy` (`frame-ancestors 'none'`).
2. **HTTP & Authentication Guards (`/mcp` & `/oauth/*`)**
   - Strict `Host` allowlist prevents DNS rebinding attacks.
   - Exact-match `Origin` allowlist prevents cross-site browser CSRF (wildcards `*` are rejected).
   - Static Bearer tokens are verified via SHA-256 digests with `crypto/subtle.ConstantTimeCompare` and RFC 9110 case-insensitive scheme parsing.
   - Built-in self-hosted OAuth 2.1 Authorization Server (default in `oauth`/`hybrid` mode) issues asymmetric `ES256` JWTs from a persisted `0600` keypair in `.mcp-oauth/`, enforces PKCE `S256`, strict `redirect_uri` validation (capped at 10 URIs per client), CSRF cookie + nonce-based CSP consent page, per-IP sliding-window rate limiting (trusting `CF-Connecting-IP` only from local/private peers), single-use refresh token rotation with family reuse revocation, immediate authorization-code invalidation on replay or failed validation, and RFC 7009 token revocation.
   - Optional external OAuth 2.1 + JWKS mode bounds OIDC/JWKS HTTP response reads to 1 MiB, accepts only asymmetric algorithms (`RS*`, `PS*`, `ES*`, `EdDSA`), rejects `alg: none` and symmetric `HS*`, and validates `exp`, `nbf`, `iss`, `aud`, and required `scope`/`scp`.
3. **Filesystem Sandbox & Recovery Vaults**
   - All file operations resolve symlinks (`filepath.EvalSymlinks`, walking up to the nearest existing ancestor for new files) and enforce boundaries with `filepath.Rel`.
   - File reads open the target directly, require a regular file (`info.Mode().IsRegular()`), and enforce a 10 MiB bound.
   - Sensitive files (`.env*`, `.ssh/`, `.git/config`, `.mcp-oauth/`, `id_rsa`/`id_ed25519`, `*.pem`, `*.key`, `.npmrc`, `.aws/credentials`) are blocked across reads, writes, directory listings, and searches.
   - `.env` persistence serializes writes, strips newline/NUL characters to prevent injection, and writes atomically with mode `0600`.
   - Destructive file removal is replaced by recoverable `delete_to_trash` (`.mcp-trash/`), and overwrites snapshot previous contents to `.mcp-backups/` while preserving existing file permissions.
4. **Command Execution, OS Helpers & Human-in-the-Loop**
   - `run_command` executes allowlisted binaries directly via `exec.CommandContext` (no shell), blocks dangerous flags (`git -c/--config-env/--upload-pack/--exec`, `node -e/-p/-r/--import/--loader`), isolates environment variables via an allowlist, enforces concurrency/timeout/`WaitDelay`/output limits, and redacts tokens, `bmcp_*` secrets, 64-character hex tokens, JWTs, and database URIs.
   - Native OS notifications and dialogs pass parameters via environment variables (Windows) or `on run argv` (macOS) rather than string interpolation, with strict timeouts.
   - Human-in-the-Loop approval is on by default (`MCP_REQUIRE_APPROVAL=true`) for all mutating tools, and Read-Only Mode (`MCP_READ_ONLY=true`) blocks them entirely. The bundled Docker Compose file starts in Read-Only Mode.

## Reporting a Vulnerability

**Please do not open a public GitHub issue for security vulnerabilities.**

Instead, report it privately using **GitHub Security Advisories** ("Report a vulnerability" under the repository's **Security** tab), or contact the maintainers directly.

Please include:
- A clear description of the vulnerability and its potential impact.
- Step-by-step reproduction instructions or a minimal proof-of-concept.
- Affected version(s), OS, and Go runtime version.

### Response Timeline

- **Acknowledgment**: Within 48 hours of receipt.
- **Triage & Assessment**: Within 5 business days.
- **Fix & Disclosure**: We will coordinate a patch and public advisory once a fix is verified.

## Out of Scope

- Exposing BridgeMCP directly on `0.0.0.0` on an untrusted network without TLS/authentication.
- Custom reverse proxies configured to strip `X-Forwarded-*` / `CF-Connecting-IP` headers and rewrite `Host` to `localhost`, intentionally bypassing loopback detection.
- Vulnerabilities in third-party identity providers or external tunnel providers themselves.
