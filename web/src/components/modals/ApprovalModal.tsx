import { Check, ShieldAlert, X } from "lucide-react";
import type { PendingApproval } from "../../types.ts";
import { BTN_GHOST_DANGER, BTN_PRIMARY, INPUT } from "../ui.tsx";

export function ApprovalModal({
  item,
  queueCount,
  nowMs,
  reason,
  onReasonChange,
  busy,
  onApprove,
  onDeny,
  labels,
}: {
  item: PendingApproval;
  queueCount: number;
  nowMs: number;
  reason: string;
  onReasonChange: (v: string) => void;
  busy: boolean;
  onApprove: () => void;
  onDeny: () => void;
  labels: {
    title: string;
    approve: string;
    deny: string;
    reasonPlaceholder: string;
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
      <div className="w-full max-w-2xl rounded-2xl bg-white dark:bg-[#111111] border border-neutral-200 dark:border-[#262626] shadow-[0_24px_48px_-12px_rgba(0,0,0,0.18)] dark:shadow-[0_24px_48px_-12px_rgba(0,0,0,0.7)] overflow-hidden">
        <div className="h-1 bg-neutral-100 dark:bg-neutral-800">
          <div
            className="h-full bg-orange-600 dark:bg-orange-500 transition-all duration-300"
            style={{ width: `${pct}%` }}
          />
        </div>

        <div className="p-5 space-y-4">
          <div className="flex items-center justify-between gap-2">
            <div className="flex items-center gap-2.5 flex-wrap">
              <div className="w-7 h-7 rounded-lg bg-amber-50 dark:bg-amber-950/60 border border-amber-200/80 dark:border-amber-800/60 grid place-items-center">
                <ShieldAlert className="w-4 h-4 text-amber-600 dark:text-amber-400" />
              </div>
              <span className="text-[14px] font-semibold text-neutral-950 dark:text-neutral-50">
                {labels.title}
              </span>
              <span className="text-[11px] font-mono px-2 py-0.5 rounded-md bg-neutral-100 dark:bg-neutral-800 text-neutral-700 dark:text-neutral-300 border border-neutral-200 dark:border-neutral-700">
                {item.tool}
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

          {item.summary && (
            <p className="text-[13px] text-neutral-600 dark:text-neutral-400">
              {item.summary}
            </p>
          )}

          {item.tool === "edit_file" ? (
            <div className="space-y-2.5">
              <div className="px-3 py-2 rounded-xl bg-neutral-50 dark:bg-[#0A0A0A] border border-neutral-200 dark:border-[#262626] font-mono text-[12px] text-neutral-800 dark:text-neutral-200 break-all">
                {item.preview.path}
              </div>
              <div className="grid md:grid-cols-2 gap-2.5">
                <pre className="p-3 rounded-xl bg-rose-50/60 dark:bg-rose-950/35 border border-rose-200/80 dark:border-rose-900/60 font-mono text-[11px] text-rose-900 dark:text-rose-200 overflow-auto max-h-48 whitespace-pre-wrap break-all">
                  {item.preview.oldText ?? ""}
                </pre>
                <pre className="p-3 rounded-xl bg-emerald-50/60 dark:bg-emerald-950/35 border border-emerald-200/80 dark:border-emerald-900/60 font-mono text-[11px] text-emerald-900 dark:text-emerald-200 overflow-auto max-h-48 whitespace-pre-wrap break-all">
                  {item.preview.newText ?? ""}
                </pre>
              </div>
            </div>
          ) : item.tool === "write_file" ? (
            <div className="space-y-2.5">
              <div className="px-3 py-2 rounded-xl bg-neutral-50 dark:bg-[#0A0A0A] border border-neutral-200 dark:border-[#262626] font-mono text-[12px] text-neutral-800 dark:text-neutral-200 break-all">
                {item.preview.path}
              </div>
              <pre className="p-3 rounded-xl bg-neutral-50 dark:bg-[#0A0A0A] border border-neutral-200 dark:border-[#262626] font-mono text-[11px] text-neutral-900 dark:text-neutral-100 overflow-auto max-h-52 whitespace-pre-wrap break-all">
                {item.preview.newText ?? ""}
              </pre>
            </div>
          ) : item.tool === "delete_to_trash" ? (
            <div className="p-3 rounded-xl bg-rose-50/60 dark:bg-rose-950/35 border border-rose-200/80 dark:border-rose-900/60 font-mono text-[12px] text-rose-900 dark:text-rose-200 break-all">
              {item.preview.path} ({item.preview.entryType ?? "file"})
            </div>
          ) : (
            <pre className="p-3 rounded-xl bg-neutral-50 dark:bg-[#0A0A0A] border border-neutral-200 dark:border-[#262626] font-mono text-[12px] text-neutral-900 dark:text-neutral-100 overflow-x-auto whitespace-pre-wrap break-all">
              $ {[item.preview.bin, ...(item.preview.args ?? [])].join(" ")}
            </pre>
          )}

          <div className="flex flex-col sm:flex-row gap-2 pt-1">
            <input
              type="text"
              value={reason}
              onChange={(e) => onReasonChange(e.target.value)}
              placeholder={labels.reasonPlaceholder}
              className={`w-full sm:flex-1 sm:min-w-48 ${INPUT}`}
            />
            <div className="grid grid-cols-2 sm:flex gap-2 w-full sm:w-auto shrink-0">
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
    </div>
  );
}
