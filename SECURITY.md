# Security Policy

BridgeMCP bridges web-based AI clients to a local developer machine. Security is a first-class design requirement, and we appreciate responsible disclosure of any potential vulnerabilities.

## Supported Versions

| Version | Branch | Supported |
| :--- | :--- | :--- |
| `1.x` (Go) | `main` | Yes |
| `1.x` (Node/TS legacy) | `ts` | Security fixes only |
| `< 1.0` | - | No |

## Security Model & Trust Boundaries

BridgeMCP enforces defense-in-depth across four layers:

1. **Network & Console Isolation**
   - Bare-metal binding defaults strictly to `127.0.0.1`.
   - The embedded Console UI (`/`) and all `/api/dashboard/*` endpoints reject non-loopback sockets and any request carrying proxy/tunnel headers (`CF-Connecting-IP`, `X-Forwarded-For`, `Forwarded`, `X-Real-IP`).
   - Mutating Console endpoints additionally require the custom header `X-BridgeMCP-Console: 1` and a matching loopback `Origin`.
2. **HTTP & Authentication Guards (`/mcp`)**
   - Strict `Host` allowlist prevents DNS rebinding attacks.
   - Exact-match `Origin` allowlist prevents cross-site browser CSRF (wildcards `*` are rejected).
   - Static Bearer tokens are verified via SHA-256 digests with `crypto/subtle.ConstantTimeCompare`.
   - Built-in self-hosted OAuth 2.1 Authorization Server (default in `oauth`/`hybrid` mode) issues asymmetric `ES256` JWTs from a persisted `0600` keypair in `.mcp-oauth/`, enforces PKCE `S256`, strict `redirect_uri` validation, CSRF cookie + owner consent (or owner passphrase/token), single-use refresh token rotation with family reuse revocation, code replay revocation, and RFC 7009 token revocation.
   - Optional external OAuth 2.1 + JWKS mode accepts only asymmetric algorithms (`RS*`, `PS*`, `ES*`, `EdDSA`), rejects `alg: none` and symmetric `HS*`, and validates `exp`, `nbf`, `iss`, `aud`, and required `scope`/`scp`.
3. **Filesystem Sandbox & Recovery Vaults**
   - All file operations resolve symlinks (`filepath.EvalSymlinks`, walking up to the nearest existing ancestor for new files) and enforce boundaries with `filepath.Rel`.
   - Sensitive files (`.env*`, `.ssh/`, `.git/config`, `.mcp-oauth/`, `id_rsa`/`id_ed25519`, `*.pem`, `*.key`, `.npmrc`, `.aws/credentials`) are blocked even inside allowed workspace roots.
   - Destructive file removal is replaced by recoverable `delete_to_trash` (`.mcp-trash/`), and overwrites snapshot previous contents to `.mcp-backups/`.
4. **Command Execution & Human-in-the-Loop**
   - `run_command` executes allowlisted binaries directly via `exec.CommandContext` (no shell), blocks dangerous flags (`git -c`, `node -e/-p/-r`), isolates environment variables via an allowlist, enforces concurrency/timeout/output limits, and redacts secrets from stdout/stderr.
   - Optional Read-Only Mode (`MCP_READ_ONLY=true`) and realtime Human-in-the-Loop approvals (`MCP_REQUIRE_APPROVAL=true`) add explicit user control over all mutating tools.

## Reporting a Vulnerability

**Please do not open a public GitHub issue for security vulnerabilities.**

Instead, report it privately using **GitHub Security Advisories** ("Report a vulnerability" under the repository's **Security** tab), or contact the maintainers directly.

Please include:
- A clear description of the vulnerability and its potential impact.
- Step-by-step reproduction instructions or a minimal proof-of-concept.
- Affected version(s), branch (`main` or `ts`), OS, and runtime version.

### Response Timeline

- **Acknowledgment**: Within 48 hours of receipt.
- **Triage & Assessment**: Within 5 business days.
- **Fix & Disclosure**: We will coordinate a patch and public advisory once a fix is verified.

## Out of Scope

- Exposing BridgeMCP directly on `0.0.0.0` on an untrusted network without TLS/authentication.
- Custom reverse proxies configured to strip `X-Forwarded-For` / `CF-Connecting-IP` headers and rewrite `Host` to `localhost`, intentionally bypassing loopback detection.
- Vulnerabilities in third-party identity providers or external tunnel providers themselves.
