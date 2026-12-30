import { useCallback, useEffect, useState } from "react";
import { postDashboard } from "./useBridgeRealtime.ts";
import type { OAuthPreset } from "../oauthPresets.ts";
import type { AuthMode, BridgeState, OAuthProviderMode } from "../types.ts";

export function useOAuthConfig({
  state,
  activeEndpoint,
  showToast,
  labels,
}: {
  state: BridgeState | null;
  activeEndpoint: string;
  showToast: (msg: string, tone?: "ok" | "err") => void;
  labels: {
    toastSaved: string;
    oauthPresetApplied: string;
  };
}) {
  const [mode, setMode] = useState<AuthMode>("bearer");
  const [provider, setProvider] = useState<OAuthProviderMode>("builtin");
  const [allowDcr, setAllowDcr] = useState(true);
  const [accessTtl, setAccessTtl] = useState(3600);
  const [refreshTtl, setRefreshTtl] = useState(2592000);
  const [ownerSecret, setOwnerSecret] = useState("");
  const [issuer, setIssuer] = useState("");
  const [jwksUri, setJwksUri] = useState("");
  const [audience, setAudience] = useState("");
  const [resourceUrl, setResourceUrl] = useState("");
  const [scopes, setScopes] = useState("");
  const [busy, setBusy] = useState(false);

  const syncKey = state
    ? `${state.oauth.mode}|${state.oauth.provider}|${state.oauth.allowDynamicRegistration}|${state.oauth.accessTokenTtlSec}|${state.oauth.refreshTokenTtlSec}|${state.oauth.issuer}|${state.oauth.jwksUri}|${state.oauth.audience}|${state.oauth.resourceUrl}|${state.oauth.requiredScopes.join(",")}`
    : "";

  useEffect(() => {
    if (!state?.oauth) return;
    setMode(state.oauth.mode);
    setProvider(state.oauth.provider ?? "builtin");
    setAllowDcr(state.oauth.allowDynamicRegistration ?? true);
    setAccessTtl(state.oauth.accessTokenTtlSec || 3600);
    setRefreshTtl(state.oauth.refreshTokenTtlSec || 2592000);
    setIssuer(state.oauth.issuer);
    setJwksUri(state.oauth.jwksUri);
    setAudience(state.oauth.audience);
    setResourceUrl(state.oauth.resourceUrl);
    setScopes(state.oauth.requiredScopes.join(", "));
  }, [syncKey]);

  const persist = useCallback(
    async (overrides?: { mode?: AuthMode; provider?: OAuthProviderMode }) => {
      setBusy(true);
      try {
        const nextMode = overrides?.mode ?? mode;
        const nextProvider = overrides?.provider ?? provider;
        const payload: Record<string, unknown> = {
          mode: nextMode,
          provider: nextProvider,
          allowDynamicRegistration: allowDcr,
          accessTokenTtlSec: accessTtl,
          refreshTokenTtlSec: refreshTtl,
          issuer,
          jwksUri,
          audience,
          resourceUrl,
          requiredScopes: scopes,
        };
        if (ownerSecret.trim() !== "") {
          payload.ownerSecret = ownerSecret.trim();
        }
        await postDashboard("/api/dashboard/auth/oauth", payload);
        setMode(nextMode);
        setProvider(nextProvider);
        setOwnerSecret("");
        showToast(labels.toastSaved);
      } catch (err) {
        showToast(err instanceof Error ? err.message : "Error", "err");
      } finally {
        setBusy(false);
      }
    },
    [
      mode,
      provider,
      allowDcr,
      accessTtl,
      refreshTtl,
      issuer,
      jwksUri,
      audience,
      resourceUrl,
      scopes,
      ownerSecret,
      showToast,
      labels.toastSaved,
    ]
  );

  const quickSwitch = useCallback(
    async (nextMode: "oauth" | "bearer") => {
      if (busy || state?.oauth.mode === nextMode) return;
      let nextProvider: OAuthProviderMode = state?.oauth.provider ?? provider;
      if (nextMode === "oauth") {
        const hasExternalConfig = Boolean(
          (state?.oauth.issuer || issuer).trim() ||
            (state?.oauth.jwksUri || jwksUri).trim()
        );
        if (nextProvider === "external" && !hasExternalConfig) {
          nextProvider = "builtin";
        }
      }
      await persist({ mode: nextMode, provider: nextProvider });
    },
    [busy, state?.oauth, provider, issuer, jwksUri, persist]
  );

  const save = useCallback(
    async (e: React.FormEvent) => {
      e.preventDefault();
      if (busy) return;
      await persist();
    },
    [busy, persist]
  );

  const applyPreset = useCallback(
    (preset: OAuthPreset) => {
      setMode((prev) => (prev === "bearer" ? "oauth" : prev));
      setProvider("external");
      setIssuer(preset.issuer);
      setJwksUri(preset.jwksUri);
      setAudience(preset.audience(activeEndpoint));
      setScopes(preset.scopes);
      setResourceUrl(activeEndpoint !== "—" ? activeEndpoint : "");
      showToast(labels.oauthPresetApplied);
    },
    [activeEndpoint, showToast, labels.oauthPresetApplied]
  );

  return {
    mode,
    setMode,
    provider,
    setProvider,
    allowDcr,
    setAllowDcr,
    accessTtl,
    setAccessTtl,
    refreshTtl,
    setRefreshTtl,
    ownerSecret,
    setOwnerSecret,
    issuer,
    setIssuer,
    jwksUri,
    setJwksUri,
    audience,
    setAudience,
    resourceUrl,
    setResourceUrl,
    scopes,
    setScopes,
    busy,
    quickSwitch,
    save,
    applyPreset,
  };
}

export type OAuthConfigHook = ReturnType<typeof useOAuthConfig>;
