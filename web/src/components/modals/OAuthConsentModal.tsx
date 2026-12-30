import { Check, KeyRound, X } from "lucide-react";
import type { PendingOAuthAuthorization } from "../../types.ts";
import { BTN_GHOST_DANGER, BTN_PRIMARY } from "../ui.tsx";

export function OAuthConsentModal({
  item,
  queueCount,
  nowMs,
  busy,
  onApprove,
  onDeny,
  labels,
}: {
  item: PendingOAuthAuthorization;
  queueCount: number;
  nowMs: number;
  busy: boolean;
  onApprove: () => void;
  onDeny: () => void;
  labels: {
    title: string;
    approve: string;
    deny: string;
    expiresIn: string;
  };
}) {
  const expiresMs = Date.parse(item.expiresAt);
  const createdMs = Date.parse(item.createdAt);
  const totalMs = Math.max(1000, expiresMs - createdMs);
  const remainingMs = Math.max(0, expiresMs - nowMs);
  const remainingSec = Math.ceil(remainingMs / 1000);
  const pct = Math.max(0, Math.min(100, (remainingMs / totalMs) * 100));

  return (
    <div
      role="alertdialog"
      aria-modal="true"
      aria-label={labels.title}
      className="fixed inset-0 z-50 bg-neutral-950/35 dark:bg-black/70 backdrop-blur-[3px] grid place-items-center p-4"
    >
      <div className="w-full max-w-lg rounded-2xl bg-white dark:bg-[#111111] border border-neutral-200 dark:border-[#262626] shadow-[0_24px_48px_-12px_rgba(0,0,0,0.18)] dark:shadow-[0_24px_48px_-12px_rgba(0,0,0,0.7)] overflow-hidden">
        <div className="h-1 bg-neutral-100 dark:bg-neutral-800">
          <div
            className="h-full bg-orange-600 dark:bg-orange-500 transition-all duration-300"
            style={{ width: `${pct}%` }}
          />
        </div>
        <div className="p-5 space-y-4">
          <div className="flex items-center justify-between gap-2">
            <div className="flex items-center gap-2.5 flex-wrap">
              <div className="w-7 h-7 rounded-lg bg-orange-50 dark:bg-orange-950/60 border border-orange-200/80 dark:border-orange-800/60 grid place-items-center">
                <KeyRound className="w-4 h-4 text-orange-600 dark:text-orange-400" />
              </div>
              <span className="text-[14px] font-semibold text-neutral-950 dark:text-neutral-50">
                {labels.title}
              </span>
              {queueCount > 1 && (
                <span className="text-[11px] font-mono text-neutral-400">
                  1 / {queueCount}
                </span>
              )}
            </div>
            <span className="text-[12px] font-mono text-neutral-500 dark:text-neutral-400 tabular-nums">
              {labels.expiresIn} {remainingSec}s
            </span>
          </div>

          <div className="rounded-xl bg-neutral-50 dark:bg-[#0A0A0A] border border-neutral-200 dark:border-[#262626] p-3.5 space-y-2 text-[12px]">
            <div className="flex justify-between gap-3">
              <span className="text-neutral-400 shrink-0">Client</span>
              <span className="font-semibold text-neutral-900 dark:text-neutral-100 text-right break-all">
                {item.clientName}
              </span>
            </div>
            <div className="flex justify-between gap-3">
              <span className="text-neutral-400 shrink-0">Client ID</span>
              <span className="font-mono text-neutral-700 dark:text-neutral-300 text-right break-all">
                {item.clientId}
              </span>
            </div>
            <div className="flex justify-between gap-3">
              <span className="text-neutral-400 shrink-0">Redirect URI</span>
              <span className="font-mono text-neutral-700 dark:text-neutral-300 text-right break-all">
                {item.redirectUri}
              </span>
            </div>
            <div className="flex justify-between gap-3">
              <span className="text-neutral-400 shrink-0">IP</span>
              <span className="font-mono text-neutral-700 dark:text-neutral-300 text-right">
                {item.remoteIp}
              </span>
            </div>
            <div className="flex justify-between gap-3 items-start">
              <span className="text-neutral-400 shrink-0">Scopes</span>
              <div className="flex flex-wrap justify-end gap-1">
                {item.scopes.map((sc) => (
                  <span
                    key={sc}
                    className="px-2 py-0.5 rounded-full bg-white dark:bg-[#171717] border border-neutral-200 dark:border-[#262626] font-mono text-[11px] text-neutral-700 dark:text-neutral-300"
                  >
                    {sc}
                  </span>
                ))}
              </div>
            </div>
          </div>

          <div className="grid grid-cols-2 gap-2">
            <button
              type="button"
              onClick={onDeny}
              disabled={busy}
              className={BTN_GHOST_DANGER}
            >
              <X className="w-3.5 h-3.5 shrink-0" />
              {labels.deny}
            </button>
            <button
              type="button"
              onClick={onApprove}
              disabled={busy}
              className={BTN_PRIMARY}
            >
              <Check className="w-3.5 h-3.5 shrink-0" />
              {labels.approve}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
