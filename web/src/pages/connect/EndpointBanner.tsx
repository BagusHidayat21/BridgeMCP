import { Check, Copy, Globe, Settings2 } from "lucide-react";
import type { EndpointMeta } from "../../hooks/useEndpoint.ts";
import type { BridgeState } from "../../types.ts";
import {
  BTN_GHOST_DANGER,
  BTN_PRIMARY,
  BTN_SECONDARY,
  CARD,
} from "../../components/ui.tsx";
import type { ConnectLabels } from "./types.ts";

export function EndpointBanner({
  state,
  endpointMeta,
  copiedEndpoint,
  onCopyEndpoint,
  tunnelBusy,
  onToggleTunnel,
  onOpenNetworkSettings,
  t,
}: {
  state: BridgeState | null;
  endpointMeta: EndpointMeta;
  copiedEndpoint: boolean;
  onCopyEndpoint: () => void;
  tunnelBusy: boolean;
  onToggleTunnel: () => void;
  onOpenNetworkSettings: () => void;
  t: ConnectLabels;
}) {
  const statusLabel =
    endpointMeta.mode === "domain"
      ? t.connectStatusOnlineDomain
      : endpointMeta.mode === "tunnel"
        ? t.connectStatusOnlineTunnel
        : t.connectStatusLocalOnly;

  const isLocalOnly = endpointMeta.mode === "local";
  const isTunnelRunning = Boolean(state?.tunnel.running);

  return (
    <section className={`${CARD} overflow-hidden`}>
      <div className="h-12 px-4 sm:px-5 border-b border-neutral-200 dark:border-[#262626] flex items-center justify-between gap-2">
        <div className="flex items-center gap-2 min-w-0">
          <h2 className="text-[13px] font-semibold text-neutral-900 dark:text-neutral-100 truncate">
            {t.connectServerAddrTitle}
          </h2>
          <span
            className={`inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-[11px] font-medium shrink-0 ${
              endpointMeta.isPublic
                ? "bg-emerald-50 dark:bg-emerald-950/50 text-emerald-700 dark:text-emerald-300 border border-emerald-200/80 dark:border-emerald-900/60"
                : "bg-neutral-100 dark:bg-neutral-800 text-neutral-600 dark:text-neutral-300 border border-neutral-200/70 dark:border-neutral-700/70"
            }`}
          >
            <span
              className={`w-1.5 h-1.5 rounded-full ${
                endpointMeta.isPublic ? "bg-emerald-500" : "bg-neutral-400 dark:bg-neutral-500"
              }`}
            />
            {statusLabel}
          </span>
        </div>

        <button
          type="button"
          onClick={onOpenNetworkSettings}
          className="inline-flex items-center gap-1.5 text-[12px] font-medium text-neutral-500 dark:text-neutral-400 hover:text-neutral-900 dark:hover:text-neutral-100 transition cursor-pointer shrink-0"
        >
          <Settings2 className="w-3.5 h-3.5" />
          <span>{t.connectChangeAccess}</span>
        </button>
      </div>

      <div className="p-4 sm:p-5 space-y-2.5">
        <div className="flex flex-col sm:flex-row items-stretch gap-2.5">
          <div className="flex-1 min-w-0 h-10 px-3.5 rounded-xl bg-neutral-50 dark:bg-[#0A0A0A] border border-neutral-200 dark:border-[#262626] flex items-center overflow-x-auto no-scrollbar">
            <span className="font-mono text-[13px] text-neutral-900 dark:text-neutral-100 whitespace-nowrap">
              {endpointMeta.url}
            </span>
          </div>

          <div className="flex items-center gap-2 shrink-0">
            <button
              type="button"
              onClick={onCopyEndpoint}
              className={`${BTN_PRIMARY} flex-1 sm:flex-initial`}
            >
              {copiedEndpoint ? (
                <Check className="w-4 h-4 shrink-0" />
              ) : (
                <Copy className="w-4 h-4 shrink-0" />
              )}
              <span>{copiedEndpoint ? t.copied : `${t.copy} URL`}</span>
            </button>

            {isLocalOnly && (
              <button
                type="button"
                onClick={onToggleTunnel}
                disabled={!state?.tunnel.available || tunnelBusy}
                className={`${BTN_SECONDARY} flex-1 sm:flex-initial`}
              >
                <Globe className="w-4 h-4 shrink-0" />
                <span>{tunnelBusy ? t.starting : t.startTunnel}</span>
              </button>
            )}

            {isTunnelRunning && (
              <button
                type="button"
                onClick={onToggleTunnel}
                disabled={tunnelBusy}
                className={`${BTN_GHOST_DANGER} flex-1 sm:flex-initial`}
              >
                <Globe className="w-4 h-4 shrink-0" />
                <span>{tunnelBusy ? t.stopping : t.stopTunnel}</span>
              </button>
            )}
          </div>
        </div>

        {isLocalOnly && (
          <p className="text-[12px] text-neutral-500 dark:text-neutral-400 leading-relaxed">
            {t.connectLocalHint}
          </p>
        )}

        {state?.tunnel.lastError && (
          <div className="px-3 py-2 rounded-xl bg-rose-50 dark:bg-rose-950/45 border border-rose-200/80 dark:border-rose-900/60 text-[11px] font-mono text-rose-700 dark:text-rose-300 break-words">
            {state.tunnel.lastError}
          </div>
        )}
      </div>
    </section>
  );
}
