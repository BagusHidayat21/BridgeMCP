import { RefreshCw } from "lucide-react";
import type { OAuthSessionsHook } from "../../hooks/useOAuthSessions.ts";
import type { OAuthSessionSummary } from "../../types.ts";
import { BTN_GHOST_DANGER_SM } from "../../components/ui.tsx";
import type { ConnectLabels } from "./types.ts";

export function OAuthSessionsCard({
  sessions,
  keyId,
  oauthSessions,
  onRotateOAuthKeyClick,
  t,
}: {
  sessions: OAuthSessionSummary[];
  keyId: string;
  oauthSessions: OAuthSessionsHook;
  onRotateOAuthKeyClick: () => void;
  t: ConnectLabels;
}) {
  return (
    <div className="p-4 rounded-xl border border-neutral-200 dark:border-[#262626] bg-neutral-50/40 dark:bg-[#0A0A0A]/40 flex flex-col justify-between gap-4 min-w-0">
      <div className="flex-1 flex flex-col gap-3">
        <div className="flex items-center justify-between gap-2">
          <h3 className="text-[13px] font-semibold text-neutral-900 dark:text-neutral-100">
            {t.oauthSessionsTitle}
          </h3>
          {sessions.length > 0 && (
            <button
              type="button"
              onClick={() => void oauthSessions.revokeAllSessions()}
              className={BTN_GHOST_DANGER_SM}
            >
              {t.oauthRevokeAll}
            </button>
          )}
        </div>

        {sessions.length === 0 ? (
          <div className="flex-1 min-h-[72px] grid place-items-center text-[12px] text-neutral-400 dark:text-neutral-500 px-3 py-4 text-center rounded-xl border border-dashed border-neutral-200 dark:border-[#262626]">
            {t.oauthSessionsEmpty}
          </div>
        ) : (
          <div className="divide-y divide-neutral-100 dark:divide-neutral-800/70 rounded-xl border border-neutral-200 dark:border-[#262626] overflow-hidden">
            {sessions.map((s) => (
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
                  onClick={() => void oauthSessions.revokeSession(s.familyId)}
                  className={`${BTN_GHOST_DANGER_SM} shrink-0`}
                >
                  {t.oauthRevoke}
                </button>
              </div>
            ))}
          </div>
        )}
      </div>

      <div className="space-y-2.5 pt-4 border-t border-neutral-200 dark:border-[#262626]">
        <div className="flex items-center justify-between gap-2">
          <h3 className="text-[13px] font-semibold text-neutral-900 dark:text-neutral-100">
            {t.oauthSigningKeyTitle}
          </h3>
          <span className="text-[11px] font-mono text-neutral-400">ES256</span>
        </div>
        <div className="h-9.5 px-3 rounded-xl bg-white dark:bg-[#0A0A0A] border border-neutral-200 dark:border-[#262626] flex items-center overflow-x-auto no-scrollbar">
          <span className="font-mono text-[12px] text-neutral-700 dark:text-neutral-300 whitespace-nowrap">
            kid: {keyId || "—"}
          </span>
        </div>
        <button
          type="button"
          onClick={onRotateOAuthKeyClick}
          className={`w-full ${BTN_GHOST_DANGER_SM}`}
        >
          <RefreshCw className="w-3.5 h-3.5 shrink-0" />
          {t.oauthRotateKey}
        </button>
      </div>
    </div>
  );
}
