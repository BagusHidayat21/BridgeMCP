import { useMemo, useState } from "react";
import type { OAuthConfigHook } from "../../hooks/useOAuthConfig.ts";
import { OAUTH_PRESETS, type OAuthPresetId } from "../../oauthPresets.ts";
import type { Lang } from "../../types.ts";
import { BTN_PRIMARY, INPUT } from "../../components/ui.tsx";
import type { ConnectLabels } from "./types.ts";

export function ExternalOAuthFields({
  oauthConfig,
  lang,
  activeEndpoint,
  t,
}: {
  oauthConfig: OAuthConfigHook;
  lang: Lang;
  activeEndpoint: string;
  t: ConnectLabels;
}) {
  const [selectedPreset, setSelectedPreset] = useState<OAuthPresetId | null>(null);

  const activePreset = useMemo(
    () => OAUTH_PRESETS.find((p) => p.id === selectedPreset) ?? null,
    [selectedPreset]
  );

  return (
    <div className="space-y-4">
      <div className="flex items-center gap-2 flex-wrap">
        <span className="text-[12px] text-neutral-400 dark:text-neutral-500">
          {t.oauthPresetsLabel}:
        </span>
        {OAUTH_PRESETS.map((preset) => (
          <button
            type="button"
            key={preset.id}
            onClick={() =>
              setSelectedPreset(selectedPreset === preset.id ? null : preset.id)
            }
            className={`inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-[12px] border transition cursor-pointer ${
              selectedPreset === preset.id
                ? "bg-orange-600 dark:bg-orange-500 text-white border-orange-600 dark:border-orange-500"
                : "bg-white dark:bg-[#171717] text-neutral-700 dark:text-neutral-300 border-neutral-200 dark:border-[#262626] hover:bg-neutral-50 dark:hover:bg-[#262626]"
            }`}
          >
            <span className="font-medium">{preset.name}</span>
            <span
              className={`text-[10px] font-mono ${
                selectedPreset === preset.id
                  ? "text-orange-100"
                  : "text-neutral-400 dark:text-neutral-500"
              }`}
            >
              {preset.badge}
            </span>
          </button>
        ))}
      </div>

      {activePreset && (
        <div className="p-4 rounded-xl bg-neutral-50/90 dark:bg-[#0A0A0A] border border-neutral-200 dark:border-[#262626] flex flex-col sm:flex-row sm:items-start justify-between gap-4">
          <div className="space-y-1.5">
            <ol className="list-decimal list-inside space-y-1 text-[12px] text-neutral-700 dark:text-neutral-300">
              {activePreset.steps[lang].map((step, i) => (
                <li key={i}>{step}</li>
              ))}
            </ol>
            <p className="text-[11px] text-neutral-500 dark:text-neutral-400">
              {activePreset.note[lang]}
            </p>
          </div>
          <button
            type="button"
            onClick={() => oauthConfig.applyPreset(activePreset)}
            className={`shrink-0 ${BTN_PRIMARY}`}
          >
            {t.oauthApplyPreset}
          </button>
        </div>
      )}

      <div className="grid sm:grid-cols-2 gap-3.5">
        <label className="space-y-1.5 block">
          <span className="text-[12px] font-medium text-neutral-600 dark:text-neutral-400">
            {t.oauthIssuerLabel}
          </span>
          <input
            type="url"
            value={oauthConfig.issuer}
            onChange={(e) => oauthConfig.setIssuer(e.target.value)}
            placeholder="https://issuer.example.com"
            className={`w-full ${INPUT}`}
          />
        </label>

        <label className="space-y-1.5 block">
          <span className="text-[12px] font-medium text-neutral-600 dark:text-neutral-400">
            {t.oauthJwksLabel}
          </span>
          <input
            type="url"
            value={oauthConfig.jwksUri}
            onChange={(e) => oauthConfig.setJwksUri(e.target.value)}
            placeholder="https://issuer.example.com/.well-known/jwks.json"
            className={`w-full ${INPUT}`}
          />
        </label>

        <label className="space-y-1.5 block">
          <span className="text-[12px] font-medium text-neutral-600 dark:text-neutral-400">
            {t.oauthAudienceLabel}
          </span>
          <input
            type="text"
            value={oauthConfig.audience}
            onChange={(e) => oauthConfig.setAudience(e.target.value)}
            placeholder={t.oauthAudiencePlaceholder}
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
            placeholder="mcp:read, mcp:write"
            className={`w-full ${INPUT}`}
          />
        </label>

        <label className="space-y-1.5 block sm:col-span-2">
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
    </div>
  );
}
