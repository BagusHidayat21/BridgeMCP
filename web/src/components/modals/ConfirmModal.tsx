import { useEffect } from "react";
import { BTN_SECONDARY } from "../ui.tsx";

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
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") onCancel();
    };
    document.addEventListener("keydown", onKeyDown);
    return () => document.removeEventListener("keydown", onKeyDown);
  }, [onCancel]);

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label={title}
      onClick={(e) => {
        if (e.target === e.currentTarget) onCancel();
      }}
      className="fixed inset-0 z-50 bg-neutral-950/30 dark:bg-black/65 backdrop-blur-[3px] grid place-items-center p-4"
    >
      <div className="w-full max-w-md rounded-2xl bg-white dark:bg-[#111111] border border-neutral-200 dark:border-[#262626] p-5 space-y-4 shadow-[0_24px_48px_-12px_rgba(0,0,0,0.16)] dark:shadow-[0_24px_48px_-12px_rgba(0,0,0,0.65)]">
        <div>
          <h3 className="text-[15px] font-semibold text-neutral-950 dark:text-neutral-50">
            {title}
          </h3>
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
