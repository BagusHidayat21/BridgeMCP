import { useMemo, useState } from "react";
import { Check, Copy, Eye, EyeOff, Globe, KeyRound, Plus, RefreshCw, ShieldCheck, Trash2 } from "lucide-react";
import { OAUTH_PRESETS, type OAuthPreset, type OAuthPresetId } from "../oauthPresets.ts";
import type { AuthMode, BridgeState, Lang, OAuthProviderMode } from "../types.ts";
import {
  BTN_GHOST_DANGER,
  BTN_PRIMARY,
  BTN_SECONDARY,
  CARD,
  INPUT,
  InfoTip,
  PageHeader,
} from "../components/ui.tsx";

export interface ConnectLabels {
  navConnect: string;
  subConnect: string;
  infoConnect: string;
  tunnelTitle: string;
  tunnelDesc: string;
  tunnelHint: string;
  statusActive: string;
  statusInactive: string;
  stopping: string;
  starting: string;
  stopTunnel: string;
  startTunnel: string;
  tokenLabel: string;
  tokenHint: string;
  hide: string;
  reveal: string;
  copyToken: string;
  rotateToken: string;
  copyConfig: string;
  snippetWebTab: string;
  snippetJsonTab: string;
  snippetCurlTab: string;
  snippetHint: string;
  customDomainsTitle: string;
  customDomainsHint: string;
  customDomainPlaceholder: string;
  addDomain: string;
  customDomainsEmpty: string;
  allowedOriginsTitle: string;
  allowedOriginsHint: string;
  allowedOriginPlaceholder: string;
  addOrigin: string;
  allowedOriginsEmpty: string;
  remove: string;
  oauthTitle: string;
  oauthDesc: string;
  oauthHint: string;
  authModeBearer: string;
  authModeOauth: string;
  authModeHybrid: string;
  oauthPresetsLabel: string;
  oauthApplyPreset: string;
  oauthIssuerLabel: string;
  oauthJwksLabel: string;
  oauthAudienceLabel: string;
  oauthAudiencePlaceholder: string;
  oauthScopesLabel: string;
  oauthResourceLabel: string;
  oauthMetadataUrl: string;
  oauthAuthServerUrl: string;
  oauthJwksEndpointLabel: string;
  oauthProviderBuiltin: string;
  oauthProviderExternal: string;
  oauthDcrLabel: string;
  oauthAccessTtlLabel: string;
  oauthRefreshTtlLabel: string;
  oauthOwnerSecretLabel: string;
  oauthOwnerSecretPlaceholder: string;
  oauthOwnerSecretSet: string;
  oauthClientsTitle: string;
  oauthClientsEmpty: string;
  oauthAddClient: string;
  oauthClientNamePlaceholder: string;
  oauthClientRedirectPlaceholder: string;
  oauthClientConfidential: string;
  oauthClientDynamic: string;
  oauthClientManual: string;
  oauthClientSecretOnce: string;
  oauthSessionsTitle: string;
  oauthSessionsEmpty: string;
  oauthRevoke: string;
  oauthRevokeAll: string;
  oauthSigningKeyTitle: string;
  oauthRotateKey: string;
  oauthDiscoveryTitle: string;
  oauthBuiltinNote: string;
  oauthSave: string;
  activeModeLabel: string;
  toastMetadataCopied: string;
  copy: string;
}

export function ConnectPage({
  state,
  lang,
  activeEndpoint,
  metadataUrl,
  revealedToken,
  onRevealToken,
  onCopyToken,
  onRotateClick,
  snippetTab,
  onSnippetTabChange,
  snippetText,
  onCopySnippet,
  tunnelBusy,
  onToggleTunnel,
  tunnelHostInput,
  onTunnelHostInputChange,
  tunnelHostBusy,
  onAddTunnelHost,
  onRemoveTunnelHost,
  originInput,
  onOriginInputChange,
  originBusy,
  onAddOrigin,
  onRemoveOrigin,
  oauthMode,
  onOauthModeChange,
  oauthProvider,
  onOauthProviderChange,
  oauthAllowDcr,
  onOauthAllowDcrChange,
  oauthAccessTtl,
  onOauthAccessTtlChange,
  oauthRefreshTtl,
  onOauthRefreshTtlChange,
  oauthOwnerSecret,
  onOauthOwnerSecretChange,
  oauthIssuer,
  onOauthIssuerChange,
  oauthJwksUri,
  onOauthJwksUriChange,
  oauthAudience,
  onOauthAudienceChange,
  oauthResourceUrl,
  onOauthResourceUrlChange,
  oauthScopes,
  onOauthScopesChange,
  oauthBusy,
  onSaveOAuth,
  onCreateOAuthClient,
  onDeleteOAuthClient,
  onRevokeOAuthSession,
  onRevokeAllOAuthSessions,
  onRotateOAuthKeyClick,
  newClientCreds,
  onDismissNewClientCreds,
  onApplyPreset,
  onCopyText,
  t,
}: {
  state: BridgeState | null;
  lang: Lang;
  activeEndpoint: string;
  metadataUrl: string;
  revealedToken: string | null;
  onRevealToken: () => void;
  onCopyToken: () => void;
  onRotateClick: () => void;
  snippetTab: "web" | "json" | "curl";
  onSnippetTabChange: (tab: "web" | "json" | "curl") => void;
  snippetText: string;
  onCopySnippet: () => void;
  tunnelBusy: boolean;
  onToggleTunnel: () => void;
  tunnelHostInput: string;
  onTunnelHostInputChange: (v: string) => void;
  tunnelHostBusy: boolean;
  onAddTunnelHost: (e: React.FormEvent) => void;
  onRemoveTunnelHost: (host: string) => void;
  originInput: string;
  onOriginInputChange: (v: string) => void;
  originBusy: boolean;
  onAddOrigin: (e: React.FormEvent) => void;
  onRemoveOrigin: (origin: string) => void;
  oauthMode: AuthMode;
  onOauthModeChange: (m: AuthMode) => void;
  oauthProvider: OAuthProviderMode;
  onOauthProviderChange: (p: OAuthProviderMode) => void;
  oauthAllowDcr: boolean;
  onOauthAllowDcrChange: (v: boolean) => void;
  oauthAccessTtl: number;
  onOauthAccessTtlChange: (v: number) => void;
  oauthRefreshTtl: number;
  onOauthRefreshTtlChange: (v: number) => void;
  oauthOwnerSecret: string;
  onOauthOwnerSecretChange: (v: string) => void;
  oauthIssuer: string;
  onOauthIssuerChange: (v: string) => void;
  oauthJwksUri: string;
  onOauthJwksUriChange: (v: string) => void;
  oauthAudience: string;
  onOauthAudienceChange: (v: string) => void;
  oauthResourceUrl: string;
  onOauthResourceUrlChange: (v: string) => void;
  oauthScopes: string;
  onOauthScopesChange: (v: string) => void;
  oauthBusy: boolean;
  onSaveOAuth: (e: React.FormEvent) => void;
  onCreateOAuthClient: (name: string, redirectUri: string, confidential: boolean) => Promise<void>;
  onDeleteOAuthClient: (clientId: string) => void;
  onRevokeOAuthSession: (familyId: string) => void;
  onRevokeAllOAuthSessions: () => void;
  onRotateOAuthKeyClick: () => void;
  newClientCreds: { clientId: string; clientSecret: string } | null;
  onDismissNewClientCreds: () => void;
  onApplyPreset: (preset: OAuthPreset) => void;
  onCopyText: (value: string, label?: string) => void;
  t: ConnectLabels;
}) {
  const [selectedPreset, setSelectedPreset] = useState<OAuthPresetId | null>(null);
  const [clientNameInput, setClientNameInput] = useState("");
  const [clientRedirectInput, setClientRedirectInput] = useState("");
  const [clientConfidential, setClientConfidential] = useState(false);
  const [clientBusy, setClientBusy] = useState(false);
  const activeOAuthPreset = useMemo(
    () => OAUTH_PRESETS.find((p) => p.id === selectedPreset) ?? null,
    [selectedPreset]
  );
  const publicOrigin = useMemo(() => {
    if (!state) return "";
    return (
      state.tunnel.publicUrl ??
      (state.tunnelHosts.length > 0 ? `https://${state.tunnelHosts[0]}` : state.baseUrl)
    );
  }, [state]);
  const handleCreateClientSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!clientNameInput.trim() || !clientRedirectInput.trim()) return;
    setClientBusy(true);
    try {
      await onCreateOAuthClient(clientNameInput.trim(), clientRedirectInput.trim(), clientConfidential);
      setClientNameInput("");
      setClientRedirectInput("");
      setClientConfidential(false);
    } finally {
      setClientBusy(false);
    }
  };

  return (
    <>
      <PageHeader title={t.navConnect} subtitle={t.subConnect} info={t.infoConnect} />

      <div className="grid grid-cols-1 lg:grid-cols-12 gap-5 items-start">
        {/* Left Unified Card: Quick Tunnel + Bearer Token */}
        <div className={`lg:col-span-5 ${CARD} divide-y divide-neutral-100 dark:divide-neutral-800/80 min-w-0`}>
          <div className="p-4 sm:p-5 space-y-3">
            <div className="flex items-center justify-between gap-2">
              <h2 className="text-[13px] font-semibold text-neutral-900 dark:text-neutral-100 inline-flex items-center gap-2">
                <Globe className="w-4 h-4 text-neutral-400 dark:text-neutral-500 shrink-0" />
                {t.tunnelTitle}
                <InfoTip text={t.tunnelHint} />
              </h2>
              <span className="inline-flex items-center gap-1.5 text-[11px] font-medium text-neutral-500 dark:text-neutral-400">
                <span
                  className={`w-1.5 h-1.5 rounded-full ${
                    state?.tunnel.running ? "bg-emerald-500" : "bg-neutral-300 dark:bg-neutral-600"
                  }`}
                />
                {state?.tunnel.running ? t.statusActive : t.statusInactive}
              </span>
            </div>
            <p className="text-[12px] text-neutral-500 dark:text-neutral-400 leading-relaxed">
              {t.tunnelDesc}
            </p>
            {state?.tunnel.lastError && (
              <div className="px-3 py-2 rounded-xl bg-rose-50 dark:bg-rose-950/45 border border-rose-200/80 dark:border-rose-900/60 text-[11px] font-mono text-rose-700 dark:text-rose-300 break-words">
                {state.tunnel.lastError}
              </div>
            )}
            <button
              type="button"
              onClick={onToggleTunnel}
              disabled={!state?.tunnel.available || tunnelBusy}
              className={`w-full ${state?.tunnel.running ? BTN_GHOST_DANGER : BTN_PRIMARY}`}
            >
              <Globe className="w-3.5 h-3.5" />
              {tunnelBusy
                ? state?.tunnel.running
                  ? t.stopping
                  : t.starting
                : state?.tunnel.running
                  ? t.stopTunnel
                  : t.startTunnel}
            </button>
          </div>

          <div className="p-4 sm:p-5 space-y-3">
            <div className="flex items-center justify-between gap-2">
              <h2 className="text-[13px] font-semibold text-neutral-900 dark:text-neutral-100 inline-flex items-center gap-2">
                <KeyRound className="w-4 h-4 text-neutral-400 dark:text-neutral-500" />
                {t.tokenLabel}
                <InfoTip text={t.tokenHint} />
              </h2>
              <span className="text-[11px] font-mono text-neutral-400 dark:text-neutral-500">
                256-bit
              </span>
            </div>
            <div className="h-10 px-3.5 rounded-xl bg-neutral-50 dark:bg-[#0A0A0A] border border-neutral-200 dark:border-[#262626] flex items-center overflow-x-auto no-scrollbar">
              <span className="font-mono text-[13px] text-neutral-800 dark:text-neutral-200 whitespace-nowrap">
                {revealedToken ?? state?.maskedToken ?? "—"}
              </span>
            </div>
            <div className="grid grid-cols-2 sm:grid-cols-3 gap-2">
              <button
                type="button"
                onClick={onRevealToken}
                className={`${BTN_SECONDARY} !h-9 !text-[12px] !px-3`}
              >
                {revealedToken ? (
                  <EyeOff className="w-3.5 h-3.5 shrink-0" />
                ) : (
                  <Eye className="w-3.5 h-3.5 shrink-0" />
                )}
                <span>{revealedToken ? t.hide : t.reveal}</span>
              </button>
              <button
                type="button"
                onClick={onCopyToken}
                className={`${BTN_SECONDARY} !h-9 !text-[12px] !px-3`}
              >
                <Copy className="w-3.5 h-3.5 shrink-0" />
                <span>{t.copyToken}</span>
              </button>
              <button
                type="button"
                onClick={onRotateClick}
                className={`${BTN_GHOST_DANGER} !h-9 !text-[12px] !px-3 col-span-2 sm:col-span-1`}
              >
                <RefreshCw className="w-3.5 h-3.5 shrink-0" />
                <span>{t.rotateToken}</span>
              </button>
            </div>
          </div>
        </div>

        {/* Right Card: Snippets */}
        <div className={`lg:col-span-7 ${CARD} p-4 sm:p-5 flex flex-col gap-3.5 min-w-0`}>
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2.5">
            <div className="w-full sm:w-auto h-9 grid grid-cols-3 sm:inline-flex gap-1 p-1 rounded-xl bg-neutral-100/80 dark:bg-[#171717]">
              {(
                [
                  ["web", t.snippetWebTab],
                  ["json", t.snippetJsonTab],
                  ["curl", t.snippetCurlTab],
                ] as const
              ).map(([id, label]) => (
                <button
                  type="button"
                  key={id}
                  onClick={() => onSnippetTabChange(id)}
                  className={`h-7 px-3 rounded-lg text-[12px] font-medium whitespace-nowrap transition cursor-pointer ${
                    snippetTab === id
                      ? "bg-white dark:bg-neutral-800 text-neutral-950 dark:text-white shadow-[0_1px_2px_rgba(0,0,0,0.06)] dark:shadow-none"
                      : "text-neutral-500 dark:text-neutral-400 hover:text-neutral-900 dark:hover:text-neutral-100"
                  }`}
                >
                  {label}
                </button>
              ))}
            </div>
            <button
              type="button"
              onClick={onCopySnippet}
              className={`${BTN_PRIMARY} !h-9 !text-[12px] !px-3.5 w-full sm:w-auto`}
            >
              <Copy className="w-3.5 h-3.5 shrink-0" />
              <span>{t.copyConfig}</span>
            </button>
          </div>

          <pre className="w-full max-w-full min-h-48 p-3.5 sm:p-4 rounded-xl bg-neutral-50/90 dark:bg-[#0A0A0A] border border-neutral-200 dark:border-[#262626] font-mono text-[11px] sm:text-[12px] text-neutral-800 dark:text-neutral-200 overflow-x-auto whitespace-pre leading-relaxed">
            {snippetText}
          </pre>

          <p className="text-[11px] text-neutral-400 dark:text-neutral-500">
            {t.snippetHint}
          </p>
        </div>

        {/* Custom Domains */}
        <div className={`lg:col-span-6 ${CARD} p-4 sm:p-5 space-y-3 min-w-0`}>
          <div className="flex items-center justify-between gap-2">
            <h2 className="text-[13px] font-semibold text-neutral-900 dark:text-neutral-100 inline-flex items-center gap-1.5">
              {t.customDomainsTitle}
              <InfoTip text={t.customDomainsHint} />
            </h2>
            <span className="text-[11px] font-mono text-neutral-400 dark:text-neutral-500">
              {state?.tunnelHosts.length ?? 0}
            </span>
          </div>

          <form onSubmit={onAddTunnelHost} className="flex flex-col sm:flex-row gap-2">
            <input
              type="text"
              value={tunnelHostInput}
              onChange={(e) => onTunnelHostInputChange(e.target.value)}
              placeholder={t.customDomainPlaceholder}
              className={`w-full sm:flex-1 sm:min-w-0 ${INPUT}`}
            />
            <button
              type="submit"
              disabled={tunnelHostBusy || !tunnelHostInput.trim()}
              className={`${BTN_PRIMARY} w-full sm:w-auto`}
            >
              {t.addDomain}
            </button>
          </form>

          {(state?.tunnelHosts ?? []).length === 0 ? (
            <div className="text-[12px] text-neutral-400 dark:text-neutral-500 py-4 text-center rounded-xl border border-dashed border-neutral-200 dark:border-[#262626]">
              {t.customDomainsEmpty}
            </div>
          ) : (
            <div className="divide-y divide-neutral-100 dark:divide-neutral-800/70 rounded-xl border border-neutral-200 dark:border-[#262626] overflow-hidden">
              {(state?.tunnelHosts ?? []).map((host) => (
                <div
                  key={host}
                  className="flex items-center justify-between gap-2 px-3.5 py-2.5 bg-white dark:bg-[#0A0A0A]/60 hover:bg-neutral-50 dark:hover:bg-neutral-900/60 transition text-[12px] font-mono"
                >
                  <div className="flex items-center gap-2 min-w-0">
                    <span className="w-1.5 h-1.5 rounded-full bg-emerald-500 shrink-0" />
                    <span className="text-neutral-800 dark:text-neutral-200 truncate">{host}</span>
                  </div>
                  <div className="flex items-center gap-1 shrink-0">
                    <button
                      type="button"
                      title={`${t.copy} https://${host}/mcp`}
                      onClick={() => onCopyText(`https://${host}/mcp`)}
                      className="w-8 h-8 grid place-items-center rounded-lg text-neutral-400 hover:text-neutral-900 dark:hover:text-neutral-100 hover:bg-neutral-100 dark:hover:bg-[#262626] cursor-pointer"
                    >
                      <Copy className="w-3.5 h-3.5" />
                    </button>
                    <button
                      type="button"
                      title={t.remove}
                      onClick={() => onRemoveTunnelHost(host)}
                      className="w-8 h-8 grid place-items-center rounded-lg text-neutral-400 hover:text-rose-600 dark:hover:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-950/50 cursor-pointer"
                    >
                      <Trash2 className="w-3.5 h-3.5" />
                    </button>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>

        {/* CORS Origins */}
        <div className={`lg:col-span-6 ${CARD} p-4 sm:p-5 space-y-3 min-w-0`}>
          <div className="flex items-center justify-between gap-2">
            <h2 className="text-[13px] font-semibold text-neutral-900 dark:text-neutral-100 inline-flex items-center gap-1.5">
              {t.allowedOriginsTitle}
              <InfoTip text={t.allowedOriginsHint} />
            </h2>
            <span className="text-[11px] font-mono text-neutral-400 dark:text-neutral-500">
              {state?.allowedOrigins.length ?? 0}
            </span>
          </div>

          <form onSubmit={onAddOrigin} className="flex flex-col sm:flex-row gap-2">
            <input
              type="text"
              value={originInput}
              onChange={(e) => onOriginInputChange(e.target.value)}
              placeholder={t.allowedOriginPlaceholder}
              className={`w-full sm:flex-1 sm:min-w-0 ${INPUT}`}
            />
            <button
              type="submit"
              disabled={originBusy || !originInput.trim()}
              className={`${BTN_PRIMARY} w-full sm:w-auto`}
            >
              {t.addOrigin}
            </button>
          </form>

          {(state?.allowedOrigins ?? []).length === 0 ? (
            <div className="text-[12px] text-neutral-400 dark:text-neutral-500 py-4 text-center rounded-xl border border-dashed border-neutral-200 dark:border-[#262626]">
              {t.allowedOriginsEmpty}
            </div>
          ) : (
            <div className="divide-y divide-neutral-100 dark:divide-neutral-800/70 rounded-xl border border-neutral-200 dark:border-[#262626] overflow-hidden">
              {(state?.allowedOrigins ?? []).map((origin) => (
                <div
                  key={origin}
                  className="flex items-center justify-between gap-2 px-3.5 py-2.5 bg-white dark:bg-[#0A0A0A]/60 hover:bg-neutral-50 dark:hover:bg-neutral-900/60 transition text-[12px] font-mono"
                >
                  <span className="text-neutral-800 dark:text-neutral-200 truncate">{origin}</span>
                  <button
                    type="button"
                    title={t.remove}
                    onClick={() => onRemoveOrigin(origin)}
                    className="w-8 h-8 grid place-items-center rounded-lg text-neutral-400 hover:text-rose-600 dark:hover:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-950/50 cursor-pointer shrink-0"
                  >
                    <Trash2 className="w-3.5 h-3.5" />
                  </button>
                </div>
              ))}
            </div>
          )}
        </div>

        {/* OAuth 2.1 + JWKS */}
        <div className={`lg:col-span-12 ${CARD} p-4 sm:p-5 space-y-4 min-w-0`}>
          <div className="flex flex-col sm:flex-row sm:items-start justify-between gap-3">
            <div className="min-w-0">
              <h2 className="text-[13px] font-semibold text-neutral-900 dark:text-neutral-100 inline-flex items-center gap-1.5">
                {t.oauthTitle}
                <InfoTip text={t.oauthHint} />
              </h2>
              <p className="text-[12px] text-neutral-500 dark:text-neutral-400 mt-0.5 leading-relaxed">
                {t.oauthDesc}
              </p>
            </div>

            <div className="w-full sm:w-auto h-9 grid grid-cols-3 sm:inline-flex gap-1 p-1 rounded-xl bg-neutral-100/80 dark:bg-[#171717] shrink-0">
              {(
                [
                  ["bearer", t.authModeBearer],
                  ["oauth", t.authModeOauth],
                  ["hybrid", t.authModeHybrid],
                ] as const
              ).map(([m, label]) => (
                <button
                  type="button"
                  key={m}
                  onClick={() => onOauthModeChange(m)}
                  className={`h-7 px-3 rounded-lg text-[12px] font-medium whitespace-nowrap transition cursor-pointer ${
                    oauthMode === m
                      ? "bg-white dark:bg-neutral-800 text-neutral-950 dark:text-white shadow-[0_1px_2px_rgba(0,0,0,0.06)] dark:shadow-none"
                      : "text-neutral-500 dark:text-neutral-400 hover:text-neutral-900 dark:hover:text-neutral-100"
                  }`}
                >
                  {label}
                </button>
              ))}
            </div>
          </div>

          <form onSubmit={onSaveOAuth} className="space-y-4">
            {oauthMode !== "bearer" && (
              <div className="space-y-4">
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
                      onClick={() => onOauthProviderChange(p)}
                      className={`h-7 px-3 rounded-lg text-[12px] font-medium whitespace-nowrap transition cursor-pointer ${
                        oauthProvider === p
                          ? "bg-white dark:bg-neutral-800 text-neutral-950 dark:text-white shadow-[0_1px_2px_rgba(0,0,0,0.06)] dark:shadow-none"
                          : "text-neutral-500 dark:text-neutral-400 hover:text-neutral-900 dark:hover:text-neutral-100"
                      }`}
                    >
                      {label}
                    </button>
                  ))}
                </div>

                {oauthProvider === "builtin" ? (
                  <div className="space-y-4">
                    <div className="p-3.5 rounded-xl bg-emerald-50/60 dark:bg-emerald-950/25 border border-emerald-200/80 dark:border-emerald-900/60 flex items-start gap-2.5 text-[12px] text-emerald-900 dark:text-emerald-200">
                      <ShieldCheck className="w-4 h-4 shrink-0 mt-0.5 text-emerald-600 dark:text-emerald-400" />
                      <span>{t.oauthBuiltinNote}</span>
                    </div>

                    {publicOrigin && (
                      <div className="grid sm:grid-cols-3 gap-2.5">
                        {[
                          [t.oauthMetadataUrl, `${publicOrigin}/.well-known/oauth-protected-resource`],
                          [t.oauthAuthServerUrl, `${publicOrigin}/.well-known/oauth-authorization-server`],
                          [t.oauthJwksEndpointLabel, `${publicOrigin}/.well-known/jwks.json`],
                        ].map(([label, url]) => (
                          <button
                            type="button"
                            key={label}
                            onClick={() => onCopyText(url, t.toastMetadataCopied)}
                            className="h-10 px-3 rounded-xl bg-neutral-50 dark:bg-[#0A0A0A] border border-neutral-200 dark:border-[#262626] flex items-center justify-between gap-2 text-left min-w-0 hover:bg-neutral-100 dark:hover:bg-[#171717] transition cursor-pointer"
                          >
                            <span className="text-[11px] font-medium text-neutral-500 dark:text-neutral-400 shrink-0">
                              {label}
                            </span>
                            <Copy className="w-3.5 h-3.5 text-neutral-400 shrink-0" />
                          </button>
                        ))}
                      </div>
                    )}

                    <div className="grid sm:grid-cols-2 gap-3.5">
                      <label className="space-y-1.5 block">
                        <span className="text-[12px] font-medium text-neutral-600 dark:text-neutral-400">
                          {t.oauthAccessTtlLabel}
                        </span>
                        <select
                          value={oauthAccessTtl}
                          onChange={(e) => onOauthAccessTtlChange(Number(e.target.value))}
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
                          value={oauthRefreshTtl}
                          onChange={(e) => onOauthRefreshTtlChange(Number(e.target.value))}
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
                          value={oauthOwnerSecret}
                          onChange={(e) => onOauthOwnerSecretChange(e.target.value)}
                          placeholder={
                            state?.oauth.hasOwnerSecret
                              ? t.oauthOwnerSecretSet
                              : t.oauthOwnerSecretPlaceholder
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
                          value={oauthScopes}
                          onChange={(e) => onOauthScopesChange(e.target.value)}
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
                          value={oauthIssuer}
                          onChange={(e) => onOauthIssuerChange(e.target.value)}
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
                          value={oauthResourceUrl}
                          onChange={(e) => onOauthResourceUrlChange(e.target.value)}
                          placeholder={activeEndpoint}
                          className={`w-full ${INPUT}`}
                        />
                      </label>
                    </div>

                    <label className="inline-flex items-center gap-2.5 text-[12px] text-neutral-700 dark:text-neutral-300 cursor-pointer select-none">
                      <input
                        type="checkbox"
                        checked={oauthAllowDcr}
                        onChange={(e) => onOauthAllowDcrChange(e.target.checked)}
                        className="w-4 h-4 rounded accent-orange-600"
                      />
                      <span>{t.oauthDcrLabel}</span>
                    </label>
                  </div>
                ) : (
                  <>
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

                {activeOAuthPreset && (
                  <div className="p-4 rounded-xl bg-neutral-50/90 dark:bg-[#0A0A0A] border border-neutral-200 dark:border-[#262626] flex flex-col sm:flex-row sm:items-start justify-between gap-4">
                    <div className="space-y-1.5">
                      <ol className="list-decimal list-inside space-y-1 text-[12px] text-neutral-700 dark:text-neutral-300">
                        {activeOAuthPreset.steps[lang].map((step, i) => (
                          <li key={i}>{step}</li>
                        ))}
                      </ol>
                      <p className="text-[11px] text-neutral-500 dark:text-neutral-400">
                        {activeOAuthPreset.note[lang]}
                      </p>
                    </div>
                    <button
                      type="button"
                      onClick={() => onApplyPreset(activeOAuthPreset)}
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
                      value={oauthIssuer}
                      onChange={(e) => onOauthIssuerChange(e.target.value)}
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
                      value={oauthJwksUri}
                      onChange={(e) => onOauthJwksUriChange(e.target.value)}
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
                      value={oauthAudience}
                      onChange={(e) => onOauthAudienceChange(e.target.value)}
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
                      value={oauthScopes}
                      onChange={(e) => onOauthScopesChange(e.target.value)}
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
                      value={oauthResourceUrl}
                      onChange={(e) => onOauthResourceUrlChange(e.target.value)}
                      placeholder={activeEndpoint}
                      className={`w-full ${INPUT}`}
                    />
                  </label>
                </div>
                  </>
                )}
              </div>
            )}

            <div className="pt-3 border-t border-neutral-200 dark:border-[#262626] flex flex-col sm:flex-row sm:items-center justify-between gap-3">
              {state?.oauth.mode !== "bearer" ? (
                <button
                  type="button"
                  onClick={() => onCopyText(metadataUrl, t.toastMetadataCopied)}
                  className="inline-flex items-center gap-1.5 text-[12px] font-mono text-neutral-600 dark:text-neutral-300 hover:text-neutral-950 dark:hover:text-white min-w-0 max-w-full cursor-pointer text-left"
                >
                  <span className="text-neutral-400 dark:text-neutral-500 shrink-0">
                    {t.oauthMetadataUrl}:
                  </span>
                  <span className="truncate">{metadataUrl}</span>
                  <Copy className="w-3.5 h-3.5 shrink-0 text-neutral-400 dark:text-neutral-500" />
                </button>
              ) : (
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
              )}
              <button type="submit" disabled={oauthBusy} className={`${BTN_PRIMARY} w-full sm:w-auto shrink-0`}>
                <Check className="w-3.5 h-3.5 shrink-0" />
                {t.oauthSave}
              </button>
            </div>
          </form>
        </div>

        {state?.oauth.mode !== "bearer" && state?.oauth.provider === "builtin" && (
          <>
            {/* Registered OAuth Clients */}
            <div className={`lg:col-span-7 ${CARD} p-4 sm:p-5 space-y-3.5 min-w-0`}>
              <div className="flex items-center justify-between gap-2">
                <h2 className="text-[13px] font-semibold text-neutral-900 dark:text-neutral-100">
                  {t.oauthClientsTitle}
                </h2>
                <span className="text-[11px] font-mono text-neutral-400 dark:text-neutral-500">
                  {state.oauth.builtin.clients.length}
                </span>
              </div>

              {newClientCreds && (
                <div className="p-3.5 rounded-xl bg-amber-50/70 dark:bg-amber-950/35 border border-amber-200/80 dark:border-amber-900/60 space-y-2 text-[12px]">
                  <div className="flex items-center justify-between gap-2">
                    <span className="font-medium text-amber-900 dark:text-amber-200">
                      {t.oauthClientSecretOnce}
                    </span>
                    <button
                      type="button"
                      onClick={onDismissNewClientCreds}
                      className="text-[11px] text-amber-700 dark:text-amber-300 underline cursor-pointer"
                    >
                      OK
                    </button>
                  </div>
                  <div className="flex items-center gap-2 font-mono text-[11px] min-w-0">
                    <span className="truncate flex-1">{newClientCreds.clientId}</span>
                    <button
                      type="button"
                      onClick={() => onCopyText(newClientCreds.clientId)}
                      className={`${BTN_SECONDARY} !h-8 !px-2.5 shrink-0`}
                    >
                      <Copy className="w-3 h-3" />
                    </button>
                  </div>
                  {newClientCreds.clientSecret && (
                    <div className="flex items-center gap-2 font-mono text-[11px] min-w-0">
                      <span className="truncate flex-1">{newClientCreds.clientSecret}</span>
                      <button
                        type="button"
                        onClick={() => onCopyText(newClientCreds.clientSecret)}
                        className={`${BTN_SECONDARY} !h-8 !px-2.5 shrink-0`}
                      >
                        <Copy className="w-3 h-3" />
                      </button>
                    </div>
                  )}
                </div>
              )}

              <form onSubmit={(e) => void handleCreateClientSubmit(e)} className="space-y-2.5">
                <div className="grid sm:grid-cols-2 gap-2">
                  <input
                    type="text"
                    value={clientNameInput}
                    onChange={(e) => setClientNameInput(e.target.value)}
                    placeholder={t.oauthClientNamePlaceholder}
                    className={`w-full ${INPUT}`}
                  />
                  <input
                    type="text"
                    value={clientRedirectInput}
                    onChange={(e) => setClientRedirectInput(e.target.value)}
                    placeholder={t.oauthClientRedirectPlaceholder}
                    className={`w-full ${INPUT}`}
                  />
                </div>
                <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2">
                  <label className="inline-flex items-center gap-2 text-[12px] text-neutral-600 dark:text-neutral-400 cursor-pointer">
                    <input
                      type="checkbox"
                      checked={clientConfidential}
                      onChange={(e) => setClientConfidential(e.target.checked)}
                      className="w-4 h-4 rounded accent-orange-600"
                    />
                    <span>{t.oauthClientConfidential}</span>
                  </label>
                  <button
                    type="submit"
                    disabled={clientBusy || !clientNameInput.trim() || !clientRedirectInput.trim()}
                    className={`${BTN_PRIMARY} w-full sm:w-auto`}
                  >
                    <Plus className="w-3.5 h-3.5 shrink-0" />
                    {t.oauthAddClient}
                  </button>
                </div>
              </form>

              {state.oauth.builtin.clients.length === 0 ? (
                <div className="text-[12px] text-neutral-400 dark:text-neutral-500 py-4 text-center rounded-xl border border-dashed border-neutral-200 dark:border-[#262626]">
                  {t.oauthClientsEmpty}
                </div>
              ) : (
                <div className="divide-y divide-neutral-100 dark:divide-neutral-800/70 rounded-xl border border-neutral-200 dark:border-[#262626] overflow-hidden">
                  {state.oauth.builtin.clients.map((c) => (
                    <div
                      key={c.clientId}
                      className="p-3 bg-white dark:bg-[#0A0A0A]/60 flex items-start justify-between gap-2 min-w-0"
                    >
                      <div className="min-w-0 space-y-1">
                        <div className="flex items-center gap-2 flex-wrap">
                          <span className="text-[12px] font-semibold text-neutral-900 dark:text-neutral-100">
                            {c.clientName}
                          </span>
                          <span className="px-1.5 py-0.5 rounded text-[10px] font-mono bg-neutral-100 dark:bg-neutral-800 text-neutral-600 dark:text-neutral-300">
                            {c.dynamic ? t.oauthClientDynamic : t.oauthClientManual}
                          </span>
                        </div>
                        <div className="text-[11px] font-mono text-neutral-500 dark:text-neutral-400 truncate">
                          {c.clientId}
                        </div>
                        <div className="text-[11px] font-mono text-neutral-400 dark:text-neutral-500 truncate">
                          {c.redirectUris.join(", ")}
                        </div>
                      </div>
                      <div className="flex items-center gap-1 shrink-0">
                        <button
                          type="button"
                          onClick={() => onCopyText(c.clientId)}
                          className="w-8 h-8 grid place-items-center rounded-lg text-neutral-400 hover:text-neutral-900 dark:hover:text-neutral-100 hover:bg-neutral-100 dark:hover:bg-[#262626] cursor-pointer"
                        >
                          <Copy className="w-3.5 h-3.5" />
                        </button>
                        <button
                          type="button"
                          onClick={() => onDeleteOAuthClient(c.clientId)}
                          className="w-8 h-8 grid place-items-center rounded-lg text-neutral-400 hover:text-rose-600 dark:hover:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-950/50 cursor-pointer"
                        >
                          <Trash2 className="w-3.5 h-3.5" />
                        </button>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>

            {/* Active Sessions + Signing Key */}
            <div className={`lg:col-span-5 ${CARD} divide-y divide-neutral-100 dark:divide-neutral-800/80 min-w-0`}>
              <div className="p-4 sm:p-5 space-y-3">
                <div className="flex items-center justify-between gap-2">
                  <h2 className="text-[13px] font-semibold text-neutral-900 dark:text-neutral-100">
                    {t.oauthSessionsTitle}
                  </h2>
                  {state.oauth.builtin.sessions.length > 0 && (
                    <button
                      type="button"
                      onClick={onRevokeAllOAuthSessions}
                      className={`${BTN_GHOST_DANGER} !h-8 !px-2.5 !text-[11px]`}
                    >
                      {t.oauthRevokeAll}
                    </button>
                  )}
                </div>

                {state.oauth.builtin.sessions.length === 0 ? (
                  <div className="text-[12px] text-neutral-400 dark:text-neutral-500 py-4 text-center rounded-xl border border-dashed border-neutral-200 dark:border-[#262626]">
                    {t.oauthSessionsEmpty}
                  </div>
                ) : (
                  <div className="divide-y divide-neutral-100 dark:divide-neutral-800/70 rounded-xl border border-neutral-200 dark:border-[#262626] overflow-hidden">
                    {state.oauth.builtin.sessions.map((s) => (
                      <div
                        key={s.familyId}
                        className="p-3 bg-white dark:bg-[#0A0A0A]/60 flex items-center justify-between gap-2 min-w-0"
                      >
                        <div className="min-w-0">
                          <div className="text-[12px] font-medium text-neutral-900 dark:text-neutral-100 truncate">
                            {s.clientName}
                          </div>
                          <div className="text-[11px] font-mono text-neutral-400 truncate">
                            {s.scope}
                          </div>
                        </div>
                        <button
                          type="button"
                          onClick={() => onRevokeOAuthSession(s.familyId)}
                          className={`${BTN_GHOST_DANGER} !h-8 !px-2.5 !text-[11px] shrink-0`}
                        >
                          {t.oauthRevoke}
                        </button>
                      </div>
                    ))}
                  </div>
                )}
              </div>

              <div className="p-4 sm:p-5 space-y-3">
                <div className="flex items-center justify-between gap-2">
                  <h2 className="text-[13px] font-semibold text-neutral-900 dark:text-neutral-100">
                    {t.oauthSigningKeyTitle}
                  </h2>
                  <span className="text-[11px] font-mono text-neutral-400">ES256</span>
                </div>
                <div className="h-10 px-3.5 rounded-xl bg-neutral-50 dark:bg-[#0A0A0A] border border-neutral-200 dark:border-[#262626] flex items-center overflow-x-auto no-scrollbar">
                  <span className="font-mono text-[12px] text-neutral-700 dark:text-neutral-300 whitespace-nowrap">
                    kid: {state.oauth.builtin.keyId || "—"}
                  </span>
                </div>
                <button
                  type="button"
                  onClick={onRotateOAuthKeyClick}
                  className={`w-full ${BTN_GHOST_DANGER}`}
                >
                  <RefreshCw className="w-3.5 h-3.5 shrink-0" />
                  {t.oauthRotateKey}
                </button>
              </div>
            </div>
          </>
        )}
      </div>
    </>
  );
}
