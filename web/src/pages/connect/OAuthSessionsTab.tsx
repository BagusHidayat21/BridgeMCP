import { Copy } from "lucide-react";
import type { OAuthClientsHook } from "../../hooks/useOAuthClients.ts";
import type { OAuthSessionsHook } from "../../hooks/useOAuthSessions.ts";
import type { BridgeState } from "../../types.ts";
import { OAuthClientsCard } from "./OAuthClientsCard.tsx";
import { OAuthSessionsCard } from "./OAuthSessionsCard.tsx";
import type { ConnectLabels } from "./types.ts";

export function OAuthSessionsTab({
  state,
  publicOrigin,
  oauthClients,
  oauthSessions,
  onCopyText,
  onRotateOAuthKeyClick,
  t,
}: {
  state: BridgeState | null;
  publicOrigin: string;
  oauthClients: OAuthClientsHook;
  oauthSessions: OAuthSessionsHook;
  onCopyText: (value: string, label?: string) => void;
  onRotateOAuthKeyClick: () => void;
  t: ConnectLabels;
}) {
  return (
    <div className="space-y-4">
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
              className="h-9.5 px-3 rounded-xl bg-neutral-50 dark:bg-[#0A0A0A] border border-neutral-200 dark:border-[#262626] flex items-center justify-between gap-2 text-left min-w-0 hover:bg-neutral-100 dark:hover:bg-[#171717] transition cursor-pointer"
            >
              <span className="text-[11px] font-medium text-neutral-500 dark:text-neutral-400 truncate">
                {label}
              </span>
              <Copy className="w-3.5 h-3.5 text-neutral-400 shrink-0" />
            </button>
          ))}
        </div>
      )}

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4 items-stretch">
        <OAuthClientsCard
          clients={state?.oauth.builtin.clients ?? []}
          oauthClients={oauthClients}
          onCopyText={onCopyText}
          t={t}
        />

        <OAuthSessionsCard
          sessions={state?.oauth.builtin.sessions ?? []}
          keyId={state?.oauth.builtin.keyId ?? ""}
          oauthSessions={oauthSessions}
          onRotateOAuthKeyClick={onRotateOAuthKeyClick}
          t={t}
        />
      </div>
    </div>
  );
}
