import { useEffect, useRef, useState, type ReactNode } from "react";
import { Info } from "lucide-react";

export const CARD =
  "bg-white dark:bg-[#111111] border border-neutral-200 dark:border-neutral-800 shadow-[0_1px_2px_rgba(0,0,0,0.02)] dark:shadow-none rounded-2xl";

export const INPUT =
  "h-10 px-3.5 rounded-xl bg-white dark:bg-[#0A0A0A] border border-neutral-200 dark:border-neutral-800 focus:border-orange-500 dark:focus:border-orange-400 focus:ring-2 focus:ring-orange-500/15 outline-none font-mono text-[13px] text-neutral-900 dark:text-neutral-100 placeholder:text-neutral-400 dark:placeholder:text-neutral-600 transition";

export const BTN_PRIMARY =
  "inline-flex items-center justify-center gap-2 h-10 px-4 rounded-xl text-[13px] font-medium whitespace-nowrap bg-orange-600 hover:bg-orange-700 dark:bg-orange-500 dark:hover:bg-orange-600 active:scale-[0.99] text-white transition cursor-pointer disabled:opacity-40 disabled:pointer-events-none";

export const BTN_PRIMARY_SM =
  "inline-flex items-center justify-center gap-1.5 h-8.5 px-3 rounded-lg text-[12px] font-medium whitespace-nowrap bg-orange-600 hover:bg-orange-700 dark:bg-orange-500 dark:hover:bg-orange-600 active:scale-[0.99] text-white transition cursor-pointer disabled:opacity-40 disabled:pointer-events-none";

export const BTN_SECONDARY =
  "inline-flex items-center justify-center gap-2 h-10 px-3.5 rounded-xl text-[13px] font-medium whitespace-nowrap bg-white dark:bg-neutral-900 hover:bg-neutral-50 dark:hover:bg-neutral-800 active:scale-[0.99] border border-neutral-200 dark:border-neutral-800 text-neutral-700 dark:text-neutral-200 hover:text-neutral-950 dark:hover:text-white transition cursor-pointer disabled:opacity-40 disabled:pointer-events-none";

export const BTN_SECONDARY_SM =
  "inline-flex items-center justify-center gap-1.5 h-8.5 px-3 rounded-lg text-[12px] font-medium whitespace-nowrap bg-white dark:bg-neutral-900 hover:bg-neutral-50 dark:hover:bg-neutral-800 active:scale-[0.99] border border-neutral-200 dark:border-neutral-800 text-neutral-700 dark:text-neutral-200 hover:text-neutral-950 dark:hover:text-white transition cursor-pointer disabled:opacity-40 disabled:pointer-events-none";

export const BTN_GHOST_DANGER =
  "inline-flex items-center justify-center gap-2 h-10 px-3.5 rounded-xl text-[13px] font-medium whitespace-nowrap bg-white dark:bg-neutral-900 hover:bg-rose-50 dark:hover:bg-rose-950/50 border border-neutral-200 dark:border-neutral-800 hover:border-rose-200 dark:hover:border-rose-800/70 text-neutral-600 dark:text-neutral-300 hover:text-rose-600 dark:hover:text-rose-400 transition cursor-pointer disabled:opacity-40 disabled:pointer-events-none";

export const BTN_GHOST_DANGER_SM =
  "inline-flex items-center justify-center gap-1.5 h-8.5 px-3 rounded-lg text-[12px] font-medium whitespace-nowrap bg-white dark:bg-neutral-900 hover:bg-rose-50 dark:hover:bg-rose-950/50 border border-neutral-200 dark:border-neutral-800 hover:border-rose-200 dark:hover:border-rose-800/70 text-neutral-600 dark:text-neutral-300 hover:text-rose-600 dark:hover:text-rose-400 transition cursor-pointer disabled:opacity-40 disabled:pointer-events-none";

export function InfoTip({ text }: { text: string }) {
  const [open, setOpen] = useState(false);
  const [pos, setPos] = useState<{ top: number; left: number; width: number }>({
    top: 0,
    left: 12,
    width: 288,
  });
  const btnRef = useRef<HTMLButtonElement | null>(null);
  const popRef = useRef<HTMLDivElement | null>(null);

  const updatePosition = () => {
    const btn = btnRef.current;
    if (!btn) return;
    const rect = btn.getBoundingClientRect();
    const width = Math.min(288, window.innerWidth - 24);
    const estHeight = 110;
    const spaceBelow = window.innerHeight - rect.bottom;
    const top =
      spaceBelow >= estHeight + 16 ? rect.bottom + 8 : Math.max(12, rect.top - estHeight - 8);
    const rawLeft = rect.left + rect.width / 2 - width / 2;
    const left = Math.max(12, Math.min(window.innerWidth - width - 12, rawLeft));
    setPos({ top, left, width });
  };

  useEffect(() => {
    if (!open) return;
    updatePosition();
    const handlePointerDown = (e: MouseEvent | TouchEvent) => {
      const target = e.target as Node;
      if (btnRef.current?.contains(target) || popRef.current?.contains(target)) return;
      setOpen(false);
    };
    const handleKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setOpen(false);
    };
    const handleClose = () => setOpen(false);
    document.addEventListener("mousedown", handlePointerDown);
    document.addEventListener("touchstart", handlePointerDown);
    document.addEventListener("keydown", handleKey);
    window.addEventListener("scroll", handleClose, true);
    window.addEventListener("resize", handleClose);
    return () => {
      document.removeEventListener("mousedown", handlePointerDown);
      document.removeEventListener("touchstart", handlePointerDown);
      document.removeEventListener("keydown", handleKey);
      window.removeEventListener("scroll", handleClose, true);
      window.removeEventListener("resize", handleClose);
    };
  }, [open]);

  return (
    <>
      <button
        ref={btnRef}
        type="button"
        onClick={(e) => {
          e.stopPropagation();
          setOpen((prev) => !prev);
        }}
        aria-label={text}
        aria-expanded={open}
        className={`w-5 h-5 rounded-full inline-flex items-center justify-center transition cursor-pointer shrink-0 ${
          open
            ? "text-orange-600 dark:text-orange-400 bg-orange-50 dark:bg-orange-500/15"
            : "text-neutral-400 hover:text-orange-600 dark:text-neutral-500 dark:hover:text-orange-400 hover:bg-orange-50 dark:hover:bg-orange-500/15"
        }`}
      >
        <Info className="w-3.5 h-3.5" />
      </button>
      {open && (
        <div
          ref={popRef}
          role="tooltip"
          style={{ top: pos.top, left: pos.left, width: pos.width }}
          className="fixed z-50 rounded-xl bg-white dark:bg-[#171717] border border-neutral-200 dark:border-neutral-700 text-neutral-700 dark:text-neutral-200 text-[12px] font-normal leading-relaxed p-3 shadow-[0_12px_32px_-8px_rgba(0,0,0,0.16)] dark:shadow-[0_12px_32px_-8px_rgba(0,0,0,0.6)] whitespace-normal text-left"
        >
          {text}
        </div>
      )}
    </>
  );
}

export function PageHeader({
  title,
  subtitle,
  info,
  action,
}: {
  title: string;
  subtitle: string;
  info?: string;
  action?: ReactNode;
}) {
  return (
    <div className="flex flex-col sm:flex-row sm:items-end justify-between gap-3.5">
      <div className="min-w-0">
        <div className="flex items-center gap-1.5">
          <h1 className="text-[20px] sm:text-[22px] font-semibold tracking-[-0.025em] text-neutral-950 dark:text-neutral-50 leading-tight">
            {title}
          </h1>
          {info && <InfoTip text={info} />}
        </div>
        <p className="text-[13px] text-neutral-500 dark:text-neutral-400 mt-1 leading-relaxed">
          {subtitle}
        </p>
      </div>
      {action && (
        <div className="w-full sm:w-auto flex flex-col sm:flex-row sm:items-center gap-2 shrink-0">
          {action}
        </div>
      )}
    </div>
  );
}

export function MetricBlock({
  label,
  value,
  tone = "default",
}: {
  label: string;
  value: string;
  tone?: "default" | "amber";
}) {
  return (
    <div className="px-4 py-4 sm:px-5 bg-white dark:bg-[#111111] min-w-0">
      <div className="text-[12px] font-medium text-neutral-500 dark:text-neutral-400 truncate">
        {label}
      </div>
      <div
        className={`mt-1.5 text-[22px] font-semibold tracking-[-0.025em] font-mono tabular-nums leading-none ${
          tone === "amber"
            ? "text-amber-600 dark:text-amber-400"
            : "text-neutral-950 dark:text-neutral-50"
        }`}
      >
        {value}
      </div>
    </div>
  );
}

export function Switch({
  checked,
  disabled,
  onChange,
  tone = "dark",
}: {
  checked: boolean;
  disabled?: boolean;
  onChange: () => void;
  tone?: "dark" | "emerald" | "amber";
}) {
  const activeBg =
    tone === "emerald"
      ? "bg-emerald-600"
      : tone === "amber"
        ? "bg-amber-500"
        : "bg-orange-600 dark:bg-orange-500";

  return (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
      disabled={disabled}
      onClick={onChange}
      className={`relative inline-flex h-5 w-9 shrink-0 items-center rounded-full transition-colors cursor-pointer disabled:opacity-35 disabled:cursor-not-allowed ${
        checked ? activeBg : "bg-neutral-200 dark:bg-neutral-800"
      }`}
    >
      <span
        className={`inline-block h-3.5 w-3.5 rounded-full bg-white shadow-[0_1px_2px_rgba(0,0,0,0.2)] transition-transform duration-150 ${
          checked ? "translate-x-[18px]" : "translate-x-[3px]"
        }`}
      />
    </button>
  );
}
