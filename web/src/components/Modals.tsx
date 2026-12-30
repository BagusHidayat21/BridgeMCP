import {
  AlertTriangle,
  Check,
  FileCode2,
  KeyRound,
  RotateCcw,
  ShieldAlert,
  X,
} from "lucide-react";
import type {
  BackupPreviewData,
  PendingApproval,
  PendingOAuthAuthorization,
} from "../types.ts";
import { BTN_GHOST_DANGER, BTN_PRIMARY, BTN_SECONDARY, INPUT } from "./ui.tsx";

export function BackupPreviewModal({
  preview,
  busy,
  onClose,
  onRestore,
  labels,
}: {
  preview: BackupPreviewData;
  busy: boolean;
  onClose: () => void;
  onRestore: (id: string) => void;
  labels: {
    snapshot: string;
    current: string;
    deleted: string;
    cancel: string;
    undo: string;
  };
}) {
  return (
    <div className="fixed inset-0 z-50 bg-neutral-950/30 dark:bg-black/65 backdrop-blur-[3px] grid place-items-center p-4">
      <div className="w-full max-w-4xl rounded-2xl bg-white dark:bg-[#111111] border border-neutral-200 dark:border-[#262626] shadow-[0_24px_48px_-12px_rgba(0,0,0,0.16)] dark:shadow-[0_24px_48px_-12px_rgba(0,0,0,0.65)] overflow-hidden">
        <div className="px-5 py-3.5 border-b border-neutral-200 dark:border-[#262626] flex items-center justify-between gap-3">
          <div className="flex items-center gap-2.5 min-w-0">
            <FileCode2 className="w-4 h-4 text-neutral-500 dark:text-neutral-400 shrink-0" />
            <span className="font-mono text-[13px] font-medium text-neutral-900 dark:text-neutral-100 truncate">
              {preview.record.relPath}
            </span>
          </div>
          <button
            type="button"
            onClick={onClose}
            className="p-1.5 rounded-lg text-neutral-400 hover:text-neutral-900 dark:hover:text-neutral-100 hover:bg-neutral-100 dark:hover:bg-[#262626] transition cursor-pointer"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        <div className="p-5 grid md:grid-cols-2 gap-4">
          <div className="rounded-xl border border-neutral-200 dark:border-[#262626] overflow-hidden bg-neutral-50 dark:bg-[#0A0A0A]">
            <div className="px-3.5 py-2 text-[11px] font-medium bg-white dark:bg-[#171717]/70 border-b border-neutral-200 dark:border-[#262626] text-neutral-600 dark:text-neutral-300">
              {labels.snapshot}
            </div>
            <pre className="p-3.5 font-mono text-[12px] text-neutral-800 dark:text-neutral-200 overflow-auto max-h-80 whitespace-pre-wrap break-all leading-relaxed">
              {preview.backupContent}
            </pre>
          </div>
          <div className="rounded-xl border border-neutral-200 dark:border-[#262626] overflow-hidden bg-neutral-50 dark:bg-[#0A0A0A]">
            <div className="px-3.5 py-2 text-[11px] font-medium bg-white dark:bg-[#171717]/70 border-b border-neutral-200 dark:border-[#262626] text-neutral-500 dark:text-neutral-400">
              {labels.current}
            </div>
            <pre className="p-3.5 font-mono text-[12px] text-neutral-600 dark:text-neutral-300 overflow-auto max-h-80 whitespace-pre-wrap break-all leading-relaxed">
              {preview.currentExists ? (preview.currentContent ?? "") : labels.deleted}
            </pre>
          </div>
        </div>

        <div className="px-5 py-3.5 border-t border-neutral-200 dark:border-[#262626] bg-neutral-50 dark:bg-[#0A0A0A]/50 flex justify-end gap-2">
          <button type="button" onClick={onClose} className={BTN_SECONDARY}>
            {labels.cancel}
          </button>
          {preview.record.canRestore && (
            <button
              type="button"
              disabled={busy}
              onClick={() => onRestore(preview.record.id)}
              className={BTN_PRIMARY}
            >
              <RotateCcw className="w-3.5 h-3.5" />
              {labels.undo}
            </button>
          )}
        </div>
      </div>
    </div>
  );
}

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
    <div className="fixed inset-0 z-50 bg-neutral-950/35 dark:bg-black/70 backdrop-blur-[3px] grid place-items-center p-4">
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
                <span className="text-[11px] font-mono text-neutral-400">1 / {queueCount}</span>
              )}
            </div>
            <span className="text-[12px] font-mono text-neutral-500 dark:text-neutral-400 tabular-nums">
              {labels.expiresIn} {remainingSec}s
            </span>
          </div>

          {item.summary && (
            <p className="text-[13px] text-neutral-600 dark:text-neutral-400">{item.summary}</p>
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
              <button type="button" onClick={onDeny} disabled={busy} className={BTN_GHOST_DANGER}>
                <X className="w-3.5 h-3.5 shrink-0" />
                {labels.deny}
              </button>
              <button type="button" onClick={onApprove} disabled={busy} className={BTN_PRIMARY}>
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
    <div className="fixed inset-0 z-50 bg-neutral-950/35 dark:bg-black/70 backdrop-blur-[3px] grid place-items-center p-4">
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
                <span className="text-[11px] font-mono text-neutral-400">1 / {queueCount}</span>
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
            <button type="button" onClick={onDeny} disabled={busy} className={BTN_GHOST_DANGER}>
              <X className="w-3.5 h-3.5 shrink-0" />
              {labels.deny}
            </button>
            <button type="button" onClick={onApprove} disabled={busy} className={BTN_PRIMARY}>
              <Check className="w-3.5 h-3.5 shrink-0" />
              {labels.approve}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}

export function ConfirmModal({
  title,
  description,
  detail,
  cancelLabel,
  confirmLabel,
  onCancel,
  onConfirm,
}: {
  title: string;
  description: string;
  detail?: string;
  cancelLabel: string;
  confirmLabel: string;
  onCancel: () => void;
  onConfirm: () => void;
}) {
  return (
    <div className="fixed inset-0 z-50 bg-neutral-950/30 dark:bg-black/65 backdrop-blur-[3px] grid place-items-center p-4">
      <div className="w-full max-w-md rounded-2xl bg-white dark:bg-[#111111] border border-neutral-200 dark:border-[#262626] p-5 space-y-4 shadow-[0_24px_48px_-12px_rgba(0,0,0,0.16)] dark:shadow-[0_24px_48px_-12px_rgba(0,0,0,0.65)]">
        <div>
          <h3 className="text-[15px] font-semibold text-neutral-950 dark:text-neutral-50">{title}</h3>
          <p className="text-[13px] text-neutral-500 dark:text-neutral-400 mt-1.5 leading-relaxed">
            {description}
          </p>
        </div>
        {detail && (
          <div className="px-3 py-2 rounded-xl bg-neutral-50 dark:bg-[#0A0A0A] border border-neutral-200 dark:border-[#262626] font-mono text-[11px] text-neutral-700 dark:text-neutral-300 break-all">
            {detail}
          </div>
        )}
        <div className="flex justify-end gap-2 pt-1">
          <button type="button" onClick={onCancel} className={BTN_SECONDARY}>
            {cancelLabel}
          </button>
          <button
            type="button"
            onClick={onConfirm}
            className="px-3.5 py-2 rounded-xl text-[12px] font-medium bg-rose-600 hover:bg-rose-700 text-white cursor-pointer transition"
          >
            {confirmLabel}
          </button>
        </div>
      </div>
    </div>
  );
}

export function Toast({ msg, tone = "ok" }: { msg: string; tone?: "ok" | "err" }) {
  return (
    <div
      className={`fixed right-4 bottom-4 z-50 px-4 py-2.5 rounded-full text-[12px] font-medium shadow-[0_12px_30px_-8px_rgba(0,0,0,0.25)] border flex items-center gap-2 ${
        tone === "err"
          ? "bg-rose-600 border-rose-700 text-white"
          : "bg-[#111111] dark:bg-neutral-50 border-[#262626] dark:border-neutral-200 text-[#F5F5F5] dark:text-neutral-900"
      }`}
    >
      {tone === "err" ? (
        <AlertTriangle className="w-3.5 h-3.5 text-rose-100 shrink-0" />
      ) : (
        <Check className="w-3.5 h-3.5 text-emerald-400 dark:text-emerald-600 shrink-0" />
      )}
      {msg}
    </div>
  );
}
