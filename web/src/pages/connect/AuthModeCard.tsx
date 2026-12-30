import {
  ArrowRight,
  Copy,
  Eye,
  EyeOff,
  KeyRound,
  RefreshCw,
  ShieldCheck,
} from "lucide-react";
import type { BridgeState } from "../../types.ts";
import {
  BTN_GHOST_DANGER_SM,
  BTN_SECONDARY_SM,
  CARD,
  InfoTip,
} from "../../components/ui.tsx";
import type { ConnectLabels } from "./types.ts";

export function AuthModeCard({
  state,
  oauthBusy,
  onQuickAuthSwitch,
  revealedToken,
  onRevealToken,
  onCopyToken,
  onRotateClick,
  onOpenSessions,
  onOpenAdvancedAuth,
  t,
}: {
  state: BridgeState | null;
  oauthBusy: boolean;
  onQuickAuthSwitch: (mode: "oauth" | "bearer") => void;
  revealedToken: string | null;
  onRevealToken: () => void;
  onCopyToken: () => void;
  onRotateClick: () => void;
  onOpenSessions: () => void;
  onOpenAdvancedAuth: () => void;
  t: ConnectLabels;
}) {
  const activeMode = state?.oauth.mode ?? "bearer";
  const isOAuth = activeMode === "oauth";
  const isBearer = activeMode === "bearer";
  const isHybrid = activeMode === "hybrid";
  const isBuiltinOAuth = (state?.oauth.provider ?? "builtin") === "builtin";
  const sessionsCount = state?.oauth.builtin.sessions.length ?? 0;

  const activeBadge = isOAuth
    ? t.authModeOauth
    : isBearer
      ? t.authModeBearer
      : t.authModeHybrid;

  return (
    <section className={`${CARD} overflow-hidden flex flex-col h-full min-w-0`}>
      {/* Uniform Card Header */}
      <div className="h-12 px-4 sm:px-5 border-b border-neutral-200 dark:border-[#262626] flex items-center justify-between gap-2 shrink-0">
        <h2 className="text-[13px] font-semibold text-neutral-900 dark:text-neutral-100 inline-flex items-center gap-1.5 truncate">
          {t.connectAuthCardTitle}
          <InfoTip text={t.oauthHint} />
        </h2>
        <span className="px-2 py-0.5 rounded-md text-[11px] font-mono bg-neutral-100 dark:bg-neutral-800 text-neutral-600 dark:text-neutral-300 shrink-0">
          {activeBadge}
        </span>
      </div>

      {/* Card Body */}
      <div className="p-4 sm:p-5 flex-1 flex flex-col gap-3">
        <p className="text-[12px] text-neutral-500 dark:text-neutral-400 leading-relaxed">
          {t.connectAuthCardDesc}
        </p>

        <div className="flex-1 flex flex-col gap-2.5">
          {/* Option 1: Automatic Sign-In (OAuth 2.1) */}
          <button
            type="button"
            disabled={oauthBusy}
            onClick={() => onQuickAuthSwitch("oauth")}
            className={`w-full flex-1 text-left p-3.5 rounded-xl border transition cursor-pointer disabled:opacity-60 flex items-start gap-3 ${
              isOAuth
                ? "border-orange-500 dark:border-orange-500 bg-orange-50/50 dark:bg-orange-500/10"
                : "border-neutral-200 dark:border-[#262626] bg-white dark:bg-[#0A0A0A]/60 hover:border-neutral-300 dark:hover:border-neutral-700"
            }`}
          >
            <span
              className={`mt-0.5 w-4 h-4 rounded-full border-2 flex items-center justify-center shrink-0 ${
                isOAuth
                  ? "border-orange-600 dark:border-orange-400"
                  : "border-neutral-300 dark:border-neutral-600"
              }`}
            >
              {isOAuth && (
                <span className="w-2 h-2 rounded-full bg-orange-600 dark:bg-orange-400" />
              )}
            </span>
            <div className="min-w-0 flex-1 space-y-1">
              <div className="flex items-center gap-2 flex-wrap">
                <span className="text-[13px] font-semibold text-neutral-900 dark:text-neutral-100">
                  {t.connectSimpleOauthTitle}
                </span>
                <span className="px-1.5 py-0.5 rounded-md text-[10px] font-medium bg-emerald-50 dark:bg-emerald-950/60 text-emerald-700 dark:text-emerald-300 border border-emerald-200/70 dark:border-emerald-900/60">
                  {t.connectRecommended}
                </span>
              </div>
              <p className="text-[12px] text-neutral-500 dark:text-neutral-400 leading-relaxed">
                {t.connectSimpleOauthDesc}
              </p>
            </div>
          </button>

          {/* Option 2: Access Key (Static Bearer Token) */}
          <button
            type="button"
            disabled={oauthBusy}
            onClick={() => onQuickAuthSwitch("bearer")}
            className={`w-full flex-1 text-left p-3.5 rounded-xl border transition cursor-pointer disabled:opacity-60 flex items-start gap-3 ${
              isBearer
                ? "border-orange-500 dark:border-orange-500 bg-orange-50/50 dark:bg-orange-500/10"
                : "border-neutral-200 dark:border-[#262626] bg-white dark:bg-[#0A0A0A]/60 hover:border-neutral-300 dark:hover:border-neutral-700"
            }`}
          >
            <span
              className={`mt-0.5 w-4 h-4 rounded-full border-2 flex items-center justify-center shrink-0 ${
                isBearer
                  ? "border-orange-600 dark:border-orange-400"
                  : "border-neutral-300 dark:border-neutral-600"
              }`}
            >
              {isBearer && (
                <span className="w-2 h-2 rounded-full bg-orange-600 dark:bg-orange-400" />
              )}
            </span>
            <div className="min-w-0 flex-1 space-y-1">
              <span className="text-[13px] font-semibold text-neutral-900 dark:text-neutral-100 block">
                {t.connectSimpleBearerTitle}
              </span>
              <p className="text-[12px] text-neutral-500 dark:text-neutral-400 leading-relaxed">
                {t.connectSimpleBearerDesc}
              </p>
            </div>
          </button>
        </div>

        {isHybrid && (
          <div className="px-3 py-2 rounded-xl bg-amber-50/70 dark:bg-amber-950/35 border border-amber-200/80 dark:border-amber-900/60 flex items-center justify-between gap-2 text-[12px] text-amber-900 dark:text-amber-200">
            <span className="truncate">{t.connectHybridBanner}</span>
            <button
              type="button"
              onClick={onOpenAdvancedAuth}
              className="text-[11px] font-semibold underline shrink-0 cursor-pointer"
            >
              {t.connectAdvTabAuth}
            </button>
          </div>
        )}
      </div>

      {/* Contextual Footer Bar (aligns with QuickGuideCard footer) */}
      {isOAuth ? (
        <div className="px-4 sm:px-5 py-3 border-t border-neutral-200 dark:border-[#262626] bg-neutral-50/60 dark:bg-[#0A0A0A]/40 flex flex-col sm:flex-row sm:items-center justify-between gap-2.5 shrink-0">
          <div className="flex items-center gap-2 min-w-0 text-[12px]">
            <ShieldCheck className="w-4 h-4 text-emerald-600 dark:text-emerald-400 shrink-0" />
            <span className="text-neutral-700 dark:text-neutral-200 truncate">
              {isBuiltinOAuth
                ? `${sessionsCount} ${t.connectSessionsCount} · ${state?.oauth.builtin.clients.length ?? 0} ${t.connectClientsCount}`
                : t.connectOauthExternalSummary}
            </span>
          </div>

          {isBuiltinOAuth && (
            <button
              type="button"
              onClick={onOpenSessions}
              className={`${BTN_SECONDARY_SM} shrink-0`}
            >
              <span>{t.connectManageApps}</span>
              <ArrowRight className="w-3.5 h-3.5 text-neutral-400" />
            </button>
          )}
        </div>
      ) : (
        <div className="px-4 sm:px-5 py-3.5 border-t border-neutral-200 dark:border-[#262626] bg-neutral-50/60 dark:bg-[#0A0A0A]/40 space-y-2.5 shrink-0">
          <div className="flex items-center justify-between gap-2">
            <span className="text-[12px] font-semibold text-neutral-800 dark:text-neutral-200 inline-flex items-center gap-1.5">
              <KeyRound className="w-3.5 h-3.5 text-neutral-400 dark:text-neutral-500" />
              {t.tokenLabel}
              <InfoTip text={t.tokenHint} />
            </span>
            <span className="text-[11px] font-mono text-neutral-400 dark:text-neutral-500">
              256-bit
            </span>
          </div>

          <div className="h-9 px-3 rounded-lg bg-white dark:bg-[#0A0A0A] border border-neutral-200 dark:border-[#262626] flex items-center overflow-x-auto no-scrollbar">
            <span className="font-mono text-[12.5px] text-neutral-800 dark:text-neutral-200 whitespace-nowrap">
              {revealedToken ?? state?.maskedToken ?? "—"}
            </span>
          </div>

          <div className="grid grid-cols-3 gap-2">
            <button type="button" onClick={onRevealToken} className={BTN_SECONDARY_SM}>
              {revealedToken ? (
                <EyeOff className="w-3.5 h-3.5 shrink-0" />
              ) : (
                <Eye className="w-3.5 h-3.5 shrink-0" />
              )}
              <span className="truncate">{revealedToken ? t.hide : t.reveal}</span>
            </button>
            <button type="button" onClick={onCopyToken} className={BTN_SECONDARY_SM}>
              <Copy className="w-3.5 h-3.5 shrink-0" />
              <span className="truncate">{t.copy}</span>
            </button>
            <button type="button" onClick={onRotateClick} className={BTN_GHOST_DANGER_SM}>
              <RefreshCw className="w-3.5 h-3.5 shrink-0" />
              <span className="truncate">{t.rotateToken}</span>
            </button>
          </div>
        </div>
      )}
    </section>
  );
}
