import { useMemo, useRef, useState } from "react";
import type { AllowedOriginsHook } from "../hooks/useAllowedOrigins.ts";
import type { BearerTokenHook } from "../hooks/useBearerToken.ts";
import type { CustomDomainsHook } from "../hooks/useCustomDomains.ts";
import type { EndpointHook } from "../hooks/useEndpoint.ts";
import type { OAuthClientsHook } from "../hooks/useOAuthClients.ts";
import type { OAuthConfigHook } from "../hooks/useOAuthConfig.ts";
import type { OAuthSessionsHook } from "../hooks/useOAuthSessions.ts";
import type { TunnelHook } from "../hooks/useTunnel.ts";
import type { BridgeState, Lang } from "../types.ts";
import { buildConnectSnippet, type SnippetTab } from "../utils/snippets.ts";
import { PageHeader } from "../components/ui.tsx";
import { AdvancedSettingsPanel } from "./connect/AdvancedSettingsPanel.tsx";
import { AuthModeCard } from "./connect/AuthModeCard.tsx";
import { EndpointBanner } from "./connect/EndpointBanner.tsx";
import { QuickGuideCard } from "./connect/QuickGuideCard.tsx";
import type { AdvancedTab, ConnectLabels } from "./connect/types.ts";

export type { ConnectLabels };

export function ConnectPage({
  state,
  lang,
  endpoint,
  bearerToken,
  tunnel,
  domains,
  origins,
  oauthConfig,
  oauthClients,
  oauthSessions,
  onRotateTokenClick,
  onRotateOAuthKeyClick,
  showToast,
  toastConfigCopied,
  t,
}: {
  state: BridgeState | null;
  lang: Lang;
  endpoint: EndpointHook;
  bearerToken: BearerTokenHook;
  tunnel: TunnelHook;
  domains: CustomDomainsHook;
  origins: AllowedOriginsHook;
  oauthConfig: OAuthConfigHook;
  oauthClients: OAuthClientsHook;
  oauthSessions: OAuthSessionsHook;
  onRotateTokenClick: () => void;
  onRotateOAuthKeyClick: () => void;
  showToast: (msg: string, tone?: "ok" | "err") => void;
  toastConfigCopied: string;
  t: ConnectLabels;
}) {
  const [snippetTab, setSnippetTab] = useState<SnippetTab>("web");
  const [advancedOpen, setAdvancedOpen] = useState(false);
  const [advancedTab, setAdvancedTab] = useState<AdvancedTab>("network");
  const advancedRef = useRef<HTMLDivElement | null>(null);

  const isOAuthOnly = state?.oauth.mode === "oauth";

  const snippetText = useMemo(
    () =>
      buildConnectSnippet({
        tab: snippetTab,
        endpoint: endpoint.activeEndpoint,
        token: bearerToken.revealedToken ?? state?.maskedToken ?? "<TOKEN>",
        isOAuthOnly,
      }),
    [snippetTab, endpoint.activeEndpoint, bearerToken.revealedToken, state?.maskedToken, isOAuthOnly]
  );

  const handleCopySnippet = async () => {
    try {
      const tok = isOAuthOnly ? "" : await bearerToken.fetchRawToken();
      const text = buildConnectSnippet({
        tab: snippetTab,
        endpoint: endpoint.activeEndpoint,
        token: tok,
        isOAuthOnly,
      });
      await endpoint.copyText(text, toastConfigCopied);
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    }
  };

  const openAdvancedTo = (tab: AdvancedTab) => {
    setAdvancedTab(tab);
    setAdvancedOpen(true);
    window.requestAnimationFrame(() => {
      advancedRef.current?.scrollIntoView({ behavior: "smooth", block: "nearest" });
    });
  };

  return (
    <>
      <PageHeader title={t.navConnect} subtitle={t.subConnect} info={t.infoConnect} />

      <EndpointBanner
        state={state}
        endpointMeta={endpoint.endpointMeta}
        copiedEndpoint={endpoint.copiedEndpoint}
        onCopyEndpoint={() => void endpoint.copyEndpoint()}
        tunnelBusy={tunnel.busy}
        onToggleTunnel={() => void tunnel.toggle()}
        onOpenNetworkSettings={() => openAdvancedTo("network")}
        t={t}
      />

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4 sm:gap-5 items-stretch">
        <AuthModeCard
          state={state}
          oauthBusy={oauthConfig.busy}
          onQuickAuthSwitch={(mode) => void oauthConfig.quickSwitch(mode)}
          revealedToken={bearerToken.revealedToken}
          onRevealToken={() => void bearerToken.toggleReveal()}
          onCopyToken={() => void bearerToken.copyToken()}
          onRotateClick={onRotateTokenClick}
          onOpenSessions={() => openAdvancedTo("sessions")}
          onOpenAdvancedAuth={() => openAdvancedTo("auth")}
          t={t}
        />

        <QuickGuideCard
          state={state}
          activeEndpoint={endpoint.activeEndpoint}
          snippetTab={snippetTab}
          onSnippetTabChange={setSnippetTab}
          snippetText={snippetText}
          onCopySnippet={() => void handleCopySnippet()}
          onCopyEndpoint={() => void endpoint.copyEndpoint()}
          t={t}
        />
      </div>

      <div ref={advancedRef}>
        <AdvancedSettingsPanel
          open={advancedOpen}
          onToggleOpen={() => setAdvancedOpen((prev) => !prev)}
          activeTab={advancedTab}
          onTabChange={setAdvancedTab}
          state={state}
          lang={lang}
          endpoint={endpoint}
          tunnel={tunnel}
          domains={domains}
          origins={origins}
          oauthConfig={oauthConfig}
          oauthClients={oauthClients}
          oauthSessions={oauthSessions}
          onRotateOAuthKeyClick={onRotateOAuthKeyClick}
          t={t}
        />
      </div>
    </>
  );
}
