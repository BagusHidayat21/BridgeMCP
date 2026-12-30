import type { Lang } from "./types.ts";

export type OAuthPresetId = "cloudflare" | "supabase" | "auth0";

export interface OAuthPreset {
  readonly id: OAuthPresetId;
  readonly name: string;
  readonly badge: string;
  readonly issuer: string;
  readonly jwksUri: string;
  readonly audience: (activeEndpoint: string) => string;
  readonly scopes: string;
  readonly steps: Record<Lang, readonly string[]>;
  readonly note: Record<Lang, string>;
}

const HTTPS = "https://";
const CF_DOMAIN = ["cloudflareaccess", "com"].join(".");
const SB_DOMAIN = ["supabase", "co"].join(".");
const AUTH0_DOMAIN = ["auth0", "com"].join(".");

export const OAUTH_PRESETS: readonly OAuthPreset[] = [
  {
    id: "cloudflare",
    name: "Cloudflare Access",
    badge: "Zero Trust",
    issuer: `${HTTPS}<team-name>.${CF_DOMAIN}`,
    jwksUri: `${HTTPS}<team-name>.${CF_DOMAIN}/cdn-cgi/access/certs`,
    audience: () => "<application-aud-tag>",
    scopes: "",
    steps: {
      id: [
        "Buka Cloudflare Zero Trust -> Access -> Applications -> buat Self-Hosted App untuk domain MCP kamu.",
        "Salin Application Audience (AUD) Tag dari tab Overview, lalu tempel ke kolom Expected Audience.",
        "Ganti <team-name> dengan nama tim Zero Trust kamu pada Issuer URL & JWKS URI, lalu klik Simpan.",
      ],
      en: [
        "Open Cloudflare Zero Trust -> Access -> Applications -> create a Self-Hosted App for your MCP domain.",
        "Copy the Application Audience (AUD) Tag from the Overview tab into Expected Audience.",
        "Replace <team-name> with your Zero Trust team name in Issuer URL & JWKS URI, then click Save.",
      ],
    },
    note: {
      id: "Cloudflare Access menandatangani JWT dengan RS256. Kosongkan Required Scopes karena otorisasi diatur oleh Access Policy.",
      en: "Cloudflare Access signs JWTs with RS256. Leave Required Scopes empty since access is enforced by Access Policies.",
    },
  },
  {
    id: "supabase",
    name: "Supabase Auth",
    badge: "JWKS / ES256",
    issuer: `${HTTPS}<project-ref>.${SB_DOMAIN}/auth/v1`,
    jwksUri: `${HTTPS}<project-ref>.${SB_DOMAIN}/auth/v1/.well-known/jwks.json`,
    audience: () => "authenticated",
    scopes: "",
    steps: {
      id: [
        "Buka Supabase Dashboard -> Project Settings -> JWT Keys -> pastikan Signing Key asimetris (ES256 / RS256) aktif.",
        "Ganti <project-ref> dengan Project Reference ID Supabase kamu pada Issuer URL & JWKS URI.",
        "Biarkan Expected Audience = authenticated (atau sesuaikan jika memakai Supabase OAuth 2.1 Server), lalu klik Simpan.",
      ],
      en: [
        "Open Supabase Dashboard -> Project Settings -> JWT Keys -> ensure asymmetric signing keys (ES256 / RS256) are enabled.",
        "Replace <project-ref> with your Supabase Project Reference ID in Issuer URL & JWKS URI.",
        "Keep Expected Audience = authenticated (or your custom aud if using Supabase OAuth 2.1 Server), then click Save.",
      ],
    },
    note: {
      id: "BridgeMCP menolak algoritma simetris HS256 demi keamanan; pastikan proyek Supabase sudah memakai asymmetric JWKS.",
      en: "BridgeMCP rejects symmetric HS256 tokens for security; make sure your Supabase project uses asymmetric JWKS.",
    },
  },
  {
    id: "auth0",
    name: "Auth0",
    badge: "OIDC / PKCE",
    issuer: `${HTTPS}<tenant>.<region>.${AUTH0_DOMAIN}`,
    jwksUri: `${HTTPS}<tenant>.<region>.${AUTH0_DOMAIN}/.well-known/jwks.json`,
    audience: (activeEndpoint) => activeEndpoint,
    scopes: "mcp:read, mcp:tools",
    steps: {
      id: [
        "Buka Auth0 Dashboard -> Applications -> APIs -> Create API dengan Identifier sama persis seperti URL /mcp kamu.",
        "Tambahkan Permissions (misal mcp:read, mcp:tools) di tab Permissions jika ingin membatasi scope akses.",
        "Ganti <tenant>.<region> dengan domain tenant Auth0 kamu (JWKS URI juga bisa dikosongkan untuk auto-discovery).",
      ],
      en: [
        "Open Auth0 Dashboard -> Applications -> APIs -> Create API with Identifier matching your exact /mcp URL.",
        "Define Permissions (e.g. mcp:read, mcp:tools) in the Permissions tab if you want scope enforcement.",
        "Replace <tenant>.<region> with your Auth0 tenant domain (JWKS URI can also be left blank for auto-discovery).",
      ],
    },
    note: {
      id: "BridgeMCP menormalisasi trailing slash secara otomatis sehingga cocok dengan klaim iss Auth0.",
      en: "BridgeMCP normalizes trailing slashes automatically to match Auth0's iss claim.",
    },
  },
];
