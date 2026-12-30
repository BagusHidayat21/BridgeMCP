import { useEffect } from "react";
import { FileCode2, RotateCcw, X } from "lucide-react";
import type { BackupPreviewData } from "../../types.ts";
import { BTN_PRIMARY, BTN_SECONDARY } from "../ui.tsx";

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
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    document.addEventListener("keydown", onKeyDown);
    return () => document.removeEventListener("keydown", onKeyDown);
  }, [onClose]);

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label={preview.record.relPath}
      onClick={(e) => {
        if (e.target === e.currentTarget) onClose();
      }}
      className="fixed inset-0 z-50 bg-neutral-950/30 dark:bg-black/65 backdrop-blur-[3px] grid place-items-center p-4"
    >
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
            aria-label={labels.cancel}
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
