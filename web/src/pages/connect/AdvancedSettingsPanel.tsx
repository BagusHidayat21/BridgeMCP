import { ChevronDown, SlidersHorizontal } from "lucide-react";
import type { AllowedOriginsHook } from "../../hooks/useAllowedOrigins.ts";
import type { CustomDomainsHook } from "../../hooks/useCustomDomains.ts";
import type { EndpointHook } from "../../hooks/useEndpoint.ts";
import type { OAuthClientsHook } from "../../hooks/useOAuthClients.ts";
import type { OAuthConfigHook } from "../../hooks/useOAuthConfig.ts";
import type { OAuthSessionsHook } from "../../hooks/useOAuthSessions.ts";
import type { TunnelHook } from "../../hooks/useTunnel.ts";
import type { BridgeState, Lang } from "../../types.ts";
import { CARD } from "../../components/ui.tsx";
import { NetworkSettingsTab } from "./NetworkSettingsTab.tsx";
import { OAuthProviderTab } from "./OAuthProviderTab.tsx";
import { OAuthSessionsTab } from "./OAuthSessionsTab.tsx";
import type { AdvancedTab, ConnectLabels } from "./types.ts";

export function AdvancedSettingsPanel({
  open,
  onToggleOpen,
  activeTab,
  onTabChange,
  state,
  lang,
  endpoint,
  tunnel,
  domains,
  origins,
  oauthConfig,
  oauthClients,
  oauthSessions,
  onRotateOAuthKeyClick,
  t,
}: {
  open: boolean;
  onToggleOpen: () => void;
  activeTab: AdvancedTab;
  onTabChange: (tab: AdvancedTab) => void;
  state: BridgeState | null;
  lang: Lang;
  endpoint: EndpointHook;
  tunnel: TunnelHook;
  domains: CustomDomainsHook;
  origins: AllowedOriginsHook;
  oauthConfig: OAuthConfigHook;
  oauthClients: OAuthClientsHook;
  oauthSessions: OAuthSessionsHook;
  onRotateOAuthKeyClick: () => void;
  t: ConnectLabels;
}) {
  const domainsCount = state?.tunnelHosts.length ?? 0;
  const sessionsCount = state?.oauth.builtin.sessions.length ?? 0;

  return (
    <section className={`${CARD} overflow-hidden`}>
      <button
        type="button"
        onClick={onToggleOpen}
        aria-expanded={open}
        className="w-full px-4 py-3.5 sm:px-5 flex items-center justify-between gap-3 text-left hover:bg-neutral-50/70 dark:hover:bg-neutral-900/50 transition cursor-pointer"
      >
        <div className="flex items-center gap-2.5 min-w-0">
          <SlidersHorizontal className="w-4 h-4 text-neutral-400 dark:text-neutral-500 shrink-0" />
          <div className="min-w-0">
            <div className="text-[13px] font-semibold text-neutral-900 dark:text-neutral-100">
              {t.connectAdvancedTitle}
            </div>
            <p className="text-[11.5px] text-neutral-500 dark:text-neutral-400 truncate">
              {t.connectAdvancedSubtitle}
            </p>
          </div>
        </div>

        <div className="flex items-center gap-2 shrink-0">
          <span className="hidden sm:inline-flex items-center gap-1.5 text-[11px] font-mono text-neutral-400 dark:text-neutral-500">
            <span>
              {domainsCount} {t.connectDomainsCount}
            </span>
            <span>·</span>
            <span>
              {sessionsCount} {t.connectSessionsCount}
            </span>
          </span>
          <ChevronDown
            className={`w-4 h-4 text-neutral-400 transition-transform ${
              open ? "rotate-180" : ""
            }`}
          />
        </div>
      </button>

      {open && (
        <div className="border-t border-neutral-200 dark:border-neutral-800 p-4 sm:p-5 space-y-5">
          <div className="w-full sm:w-auto h-9 grid grid-cols-3 sm:inline-flex gap-1 p-1 rounded-xl bg-neutral-100/80 dark:bg-[#171717]">
            {(
              [
                ["network", t.connectAdvTabNetwork],
                ["sessions", t.connectAdvTabSessions],
                ["auth", t.connectAdvTabAuth],
              ] as const
            ).map(([id, label]) => (
              <button
                type="button"
                key={id}
                onClick={() => onTabChange(id)}
                className={`h-7 px-3 rounded-lg text-[12px] font-medium whitespace-nowrap transition cursor-pointer ${
                  activeTab === id
                    ? "bg-white dark:bg-neutral-800 text-neutral-950 dark:text-white shadow-[0_1px_2px_rgba(0,0,0,0.06)] dark:shadow-none"
                    : "text-neutral-500 dark:text-neutral-400 hover:text-neutral-900 dark:hover:text-neutral-100"
                }`}
              >
                {label}
              </button>
            ))}
          </div>

          {activeTab === "network" && (
            <NetworkSettingsTab
              state={state}
              tunnel={tunnel}
              domains={domains}
              origins={origins}
              t={t}
            />
          )}

          {activeTab === "sessions" && (
            <OAuthSessionsTab
              state={state}
              publicOrigin={endpoint.endpointMeta.publicOrigin}
              oauthClients={oauthClients}
              oauthSessions={oauthSessions}
              onCopyText={(val, label) => void endpoint.copyText(val, label)}
              onRotateOAuthKeyClick={onRotateOAuthKeyClick}
              t={t}
            />
          )}

          {activeTab === "auth" && (
            <OAuthProviderTab
              state={state}
              lang={lang}
              publicOrigin={endpoint.endpointMeta.publicOrigin}
              activeEndpoint={endpoint.activeEndpoint}
              oauthConfig={oauthConfig}
              t={t}
            />
          )}
        </div>
      )}
    </section>
  );
}
