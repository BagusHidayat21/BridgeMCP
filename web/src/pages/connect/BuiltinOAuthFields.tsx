import { ShieldCheck } from "lucide-react";
import type { OAuthConfigHook } from "../../hooks/useOAuthConfig.ts";
import { INPUT } from "../../components/ui.tsx";
import type { ConnectLabels } from "./types.ts";

export function BuiltinOAuthFields({
  oauthConfig,
  hasOwnerSecret,
  publicOrigin,
  activeEndpoint,
  t,
}: {
  oauthConfig: OAuthConfigHook;
  hasOwnerSecret: boolean;
  publicOrigin: string;
  activeEndpoint: string;
  t: ConnectLabels;
}) {
  return (
    <div className="space-y-4">
      <div className="p-3 rounded-xl bg-emerald-50/60 dark:bg-emerald-950/25 border border-emerald-200/80 dark:border-emerald-900/60 flex items-start gap-2.5 text-[12px] text-emerald-900 dark:text-emerald-200">
        <ShieldCheck className="w-4 h-4 shrink-0 mt-0.5 text-emerald-600 dark:text-emerald-400" />
        <span>{t.oauthBuiltinNote}</span>
      </div>

      <div className="grid sm:grid-cols-2 gap-3.5">
        <label className="space-y-1.5 block">
          <span className="text-[12px] font-medium text-neutral-600 dark:text-neutral-400">
            {t.oauthAccessTtlLabel}
          </span>
          <select
            value={oauthConfig.accessTtl}
            onChange={(e) => oauthConfig.setAccessTtl(Number(e.target.value))}
            className={`w-full ${INPUT}`}
          >
            <option value={900}>15m</option>
            <option value={3600}>1h</option>
            <option value={21600}>6h</option>
            <option value={86400}>24h</option>
          </select>
        </label>

        <label className="space-y-1.5 block">
          <span className="text-[12px] font-medium text-neutral-600 dark:text-neutral-400">
            {t.oauthRefreshTtlLabel}
          </span>
          <select
            value={oauthConfig.refreshTtl}
            onChange={(e) => oauthConfig.setRefreshTtl(Number(e.target.value))}
            className={`w-full ${INPUT}`}
          >
            <option value={604800}>7d</option>
            <option value={2592000}>30d</option>
            <option value={7776000}>90d</option>
          </select>
        </label>

        <label className="space-y-1.5 block">
          <span className="text-[12px] font-medium text-neutral-600 dark:text-neutral-400">
            {t.oauthOwnerSecretLabel}
          </span>
          <input
            type="password"
            value={oauthConfig.ownerSecret}
            onChange={(e) => oauthConfig.setOwnerSecret(e.target.value)}
            placeholder={
              hasOwnerSecret ? t.oauthOwnerSecretSet : t.oauthOwnerSecretPlaceholder
            }
            className={`w-full ${INPUT}`}
          />
        </label>

        <label className="space-y-1.5 block">
          <span className="text-[12px] font-medium text-neutral-600 dark:text-neutral-400">
            {t.oauthScopesLabel}
          </span>
          <input
            type="text"
            value={oauthConfig.scopes}
            onChange={(e) => oauthConfig.setScopes(e.target.value)}
            placeholder="mcp:tools"
            className={`w-full ${INPUT}`}
          />
        </label>

        <label className="space-y-1.5 block">
          <span className="text-[12px] font-medium text-neutral-600 dark:text-neutral-400">
            {t.oauthIssuerLabel}
          </span>
          <input
            type="url"
            value={oauthConfig.issuer}
            onChange={(e) => oauthConfig.setIssuer(e.target.value)}
            placeholder={publicOrigin || "https://mcp.example.com"}
            className={`w-full ${INPUT}`}
          />
        </label>

        <label className="space-y-1.5 block">
          <span className="text-[12px] font-medium text-neutral-600 dark:text-neutral-400">
            {t.oauthResourceLabel}
          </span>
          <input
            type="url"
            value={oauthConfig.resourceUrl}
            onChange={(e) => oauthConfig.setResourceUrl(e.target.value)}
            placeholder={activeEndpoint}
            className={`w-full ${INPUT}`}
          />
        </label>
      </div>

      <label className="inline-flex items-center gap-2.5 text-[12px] text-neutral-700 dark:text-neutral-300 cursor-pointer select-none">
        <input
          type="checkbox"
          checked={oauthConfig.allowDcr}
          onChange={(e) => oauthConfig.setAllowDcr(e.target.checked)}
          className="w-4 h-4 rounded accent-orange-600"
        />
        <span>{t.oauthDcrLabel}</span>
      </label>
    </div>
  );
}
