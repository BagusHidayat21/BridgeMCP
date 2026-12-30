import { Check } from "lucide-react";
import type { OAuthConfigHook } from "../../hooks/useOAuthConfig.ts";
import type { BridgeState, Lang } from "../../types.ts";
import { BTN_PRIMARY } from "../../components/ui.tsx";
import { BuiltinOAuthFields } from "./BuiltinOAuthFields.tsx";
import { ExternalOAuthFields } from "./ExternalOAuthFields.tsx";
import type { ConnectLabels } from "./types.ts";

export function OAuthProviderTab({
  state,
  lang,
  publicOrigin,
  activeEndpoint,
  oauthConfig,
  t,
}: {
  state: BridgeState | null;
  lang: Lang;
  publicOrigin: string;
  activeEndpoint: string;
  oauthConfig: OAuthConfigHook;
  t: ConnectLabels;
}) {
  return (
    <form onSubmit={oauthConfig.save} className="space-y-4">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <div className="w-full sm:w-auto h-9 grid grid-cols-3 sm:inline-flex gap-1 p-1 rounded-xl bg-neutral-100/80 dark:bg-[#171717]">
          {(
            [
              ["oauth", t.authModeOauth],
              ["bearer", t.authModeBearer],
              ["hybrid", t.authModeHybrid],
            ] as const
          ).map(([m, label]) => (
            <button
              type="button"
              key={m}
              onClick={() => oauthConfig.setMode(m)}
              className={`h-7 px-3 rounded-lg text-[12px] font-medium whitespace-nowrap transition cursor-pointer ${
                oauthConfig.mode === m
                  ? "bg-white dark:bg-neutral-800 text-neutral-950 dark:text-white shadow-[0_1px_2px_rgba(0,0,0,0.06)] dark:shadow-none"
                  : "text-neutral-500 dark:text-neutral-400 hover:text-neutral-900 dark:hover:text-neutral-100"
              }`}
            >
              {label}
            </button>
          ))}
        </div>

        {oauthConfig.mode !== "bearer" && (
          <div className="w-full sm:w-auto h-9 grid grid-cols-2 sm:inline-flex gap-1 p-1 rounded-xl bg-neutral-100/80 dark:bg-[#171717]">
            {(
              [
                ["builtin", t.oauthProviderBuiltin],
                ["external", t.oauthProviderExternal],
              ] as const
            ).map(([p, label]) => (
              <button
                type="button"
                key={p}
                onClick={() => oauthConfig.setProvider(p)}
                className={`h-7 px-3 rounded-lg text-[12px] font-medium whitespace-nowrap transition cursor-pointer ${
                  oauthConfig.provider === p
                    ? "bg-white dark:bg-neutral-800 text-neutral-950 dark:text-white shadow-[0_1px_2px_rgba(0,0,0,0.06)] dark:shadow-none"
                    : "text-neutral-500 dark:text-neutral-400 hover:text-neutral-900 dark:hover:text-neutral-100"
                }`}
              >
                {label}
              </button>
            ))}
          </div>
        )}
      </div>

      {oauthConfig.mode !== "bearer" &&
        (oauthConfig.provider === "builtin" ? (
          <BuiltinOAuthFields
            oauthConfig={oauthConfig}
            hasOwnerSecret={Boolean(state?.oauth.hasOwnerSecret)}
            publicOrigin={publicOrigin}
            activeEndpoint={activeEndpoint}
            t={t}
          />
        ) : (
          <ExternalOAuthFields
            oauthConfig={oauthConfig}
            lang={lang}
            activeEndpoint={activeEndpoint}
            t={t}
          />
        ))}

      <div className="pt-3 border-t border-neutral-200 dark:border-[#262626] flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <span className="text-[12px] text-neutral-400 dark:text-neutral-500">
          {t.activeModeLabel}:{" "}
          <span className="font-mono text-neutral-700 dark:text-neutral-200">
            {state?.oauth.mode === "bearer"
              ? t.authModeBearer
              : state?.oauth.mode === "oauth"
                ? t.authModeOauth
                : t.authModeHybrid}
          </span>
        </span>
        <button
          type="submit"
          disabled={oauthConfig.busy}
          className={`${BTN_PRIMARY} w-full sm:w-auto shrink-0`}
        >
          <Check className="w-3.5 h-3.5 shrink-0" />
          {t.oauthSave}
        </button>
      </div>
    </form>
  );
}
