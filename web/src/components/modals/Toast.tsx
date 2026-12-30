import { AlertTriangle, Check } from "lucide-react";

export function Toast({ msg, tone = "ok" }: { msg: string; tone?: "ok" | "err" }) {
  return (
    <div
      role="status"
      aria-live="polite"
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
