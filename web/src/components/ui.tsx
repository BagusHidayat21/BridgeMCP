import { useEffect, useRef, useState, type ReactNode } from "react";
import { Info } from "lucide-react";
import type { AuditEntry } from "../types.ts";

export const CARD =
  "bg-white dark:bg-[#111111] border border-neutral-200 dark:border-neutral-800 shadow-[0_1px_2px_rgba(0,0,0,0.02)] dark:shadow-none rounded-2xl";

export const INPUT =
  "h-10 px-3.5 rounded-xl bg-white dark:bg-[#0A0A0A] border border-neutral-200 dark:border-neutral-800 focus:border-orange-500 dark:focus:border-orange-400 focus:ring-2 focus:ring-orange-500/15 outline-none font-mono text-[13px] text-neutral-900 dark:text-neutral-100 placeholder:text-neutral-400 dark:placeholder:text-neutral-600 transition";

export const BTN_PRIMARY =
  "inline-flex items-center justify-center gap-2 h-10 px-4 rounded-xl text-[13px] font-medium whitespace-nowrap bg-orange-600 hover:bg-orange-700 dark:bg-orange-500 dark:hover:bg-orange-600 active:scale-[0.99] text-white transition cursor-pointer disabled:opacity-40 disabled:pointer-events-none";

export const BTN_SECONDARY =
  "inline-flex items-center justify-center gap-2 h-10 px-3.5 rounded-xl text-[13px] font-medium whitespace-nowrap bg-white dark:bg-neutral-900 hover:bg-neutral-50 dark:hover:bg-neutral-800 active:scale-[0.99] border border-neutral-200 dark:border-neutral-800 text-neutral-700 dark:text-neutral-200 hover:text-neutral-950 dark:hover:text-white transition cursor-pointer disabled:opacity-40 disabled:pointer-events-none";

export const BTN_GHOST_DANGER =
  "inline-flex items-center justify-center gap-2 h-10 px-3.5 rounded-xl text-[13px] font-medium whitespace-nowrap bg-white dark:bg-neutral-900 hover:bg-rose-50 dark:hover:bg-rose-950/50 border border-neutral-200 dark:border-neutral-800 hover:border-rose-200 dark:hover:border-rose-800/70 text-neutral-600 dark:text-neutral-300 hover:text-rose-600 dark:hover:text-rose-400 transition cursor-pointer disabled:opacity-40 disabled:pointer-events-none";

export function formatUptime(sec: number): string {
  const h = Math.floor(sec / 3600);
  const m = Math.floor((sec % 3600) / 60);
  const s = sec % 60;
  if (h > 0) return `${h}h ${String(m).padStart(2, "0")}m ${String(s).padStart(2, "0")}s`;
  if (m > 0) return `${m}m ${String(s).padStart(2, "0")}s`;
  return `${s}s`;
}

export function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
}

export function accessTagStyle(access: "read" | "write" | "exec"): string {
  if (access === "exec") {
    return "bg-rose-50/80 dark:bg-rose-950/50 text-rose-700 dark:text-rose-300 border-rose-200/70 dark:border-rose-800/60";
  }
  if (access === "write") {
    return "bg-amber-50/80 dark:bg-amber-950/50 text-amber-700 dark:text-amber-300 border-amber-200/70 dark:border-amber-800/60";
  }
  return "bg-neutral-100/90 dark:bg-neutral-800/80 text-neutral-600 dark:text-neutral-300 border-neutral-200/70 dark:border-neutral-700/70";
}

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
  const thumbBg = "bg-white";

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
        className={`inline-block h-3.5 w-3.5 rounded-full ${thumbBg} shadow-[0_1px_2px_rgba(0,0,0,0.2)] transition-transform duration-150 ${
          checked ? "translate-x-[18px]" : "translate-x-[3px]"
        }`}
      />
    </button>
  );
}

export interface AuditTableLabels {
  time: string;
  event: string;
  method: string;
  status: string;
  detail: string;
  latency: string;
}

export function AuditTable({
  entries,
  emptyText,
  labels,
  showDetail = false,
  compact = false,
  stickyHeader = false,
}: {
  entries: AuditEntry[];
  emptyText: string;
  labels: AuditTableLabels;
  showDetail?: boolean;
  compact?: boolean;
  stickyHeader?: boolean;
}) {
  if (entries.length === 0) {
    return (
      <div className="text-[13px] text-neutral-400 dark:text-neutral-500 py-10 text-center">
        {emptyText}
      </div>
    );
  }
  return (
    <>
      {/* Mobile stacked rows */}
      <div className="md:hidden divide-y divide-neutral-100 dark:divide-neutral-800/70">
        {entries.map((a) => {
          const dotColor = !a.status
            ? "bg-neutral-300 dark:bg-neutral-600"
            : a.status >= 500
              ? "bg-rose-500"
              : a.status >= 400
                ? "bg-amber-500"
                : "bg-emerald-500";
          const secondary = a.rpcMethod || a.method;
          return (
            <div key={a.id} className="px-4 py-3 space-y-1.5">
              <div className="flex items-center justify-between gap-2">
                <div className="flex items-center gap-2 min-w-0">
                  <span className="font-mono text-[12px] font-medium text-neutral-900 dark:text-neutral-100 truncate">
                    {a.event}
                  </span>
                  {a.status && (
                    <span className="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-md bg-neutral-100 dark:bg-neutral-800 font-mono text-[10px] text-neutral-700 dark:text-neutral-300 tabular-nums shrink-0">
                      <span className={`w-1.5 h-1.5 rounded-full ${dotColor}`} />
                      {a.status}
                    </span>
                  )}
                </div>
                <div className="flex items-center gap-2 font-mono text-[11px] text-neutral-400 dark:text-neutral-500 tabular-nums shrink-0">
                  <span>{a.ts.slice(11, 19)}</span>
                  {a.durationMs !== undefined && <span>{a.durationMs}ms</span>}
                </div>
              </div>
              {!compact && (secondary || (showDetail && a.detail)) && (
                <div className="text-[11px] font-mono text-neutral-500 dark:text-neutral-400 space-y-0.5">
                  {secondary && <div className="truncate">{secondary}</div>}
                  {showDetail && a.detail && (
                    <div className="line-clamp-2 break-all text-neutral-400 dark:text-neutral-500">
                      {a.detail}
                    </div>
                  )}
                </div>
              )}
            </div>
          );
        })}
      </div>

      {/* Desktop table */}
      <div className="hidden md:block overflow-x-auto">
        <table className="w-full text-[12px] border-collapse">
          <thead
            className={
              stickyHeader
                ? "sticky top-0 z-10 bg-neutral-50 dark:bg-[#171717]"
                : undefined
            }
          >
            <tr className="border-b border-neutral-200 dark:border-[#262626] bg-neutral-50 dark:bg-[#171717] text-[11px] font-medium text-neutral-400 dark:text-neutral-500">
              <th className={`${compact ? "py-2 px-4" : "py-2.5 px-4"} text-left font-medium`}>
                {labels.time}
              </th>
              <th className={`${compact ? "py-2 px-2.5" : "py-2.5 px-3"} text-left font-medium`}>
                {labels.event}
              </th>
              {!compact && (
                <th className="py-2.5 px-3 text-left font-medium">{labels.method}</th>
              )}
              <th className={`${compact ? "py-2 px-2.5" : "py-2.5 px-3"} text-left font-medium`}>
                {labels.status}
              </th>
              {showDetail && (
                <th className="py-2.5 px-3 text-left font-medium">{labels.detail}</th>
              )}
              <th className={`${compact ? "py-2 px-4" : "py-2.5 px-4"} text-right font-medium`}>
                {labels.latency}
              </th>
            </tr>
          </thead>
          <tbody className="divide-y divide-neutral-100 dark:divide-neutral-800/70">
            {entries.map((a) => {
              const dotColor = !a.status
                ? "bg-neutral-300 dark:bg-neutral-600"
                : a.status >= 500
                  ? "bg-rose-500"
                  : a.status >= 400
                    ? "bg-amber-500"
                    : "bg-emerald-500";
              return (
                <tr
                  key={a.id}
                  className="hover:bg-neutral-50 dark:hover:bg-[#1F1F1F] transition-colors"
                >
                  <td
                    className={`${compact ? "py-2 px-4" : "py-2.5 px-4"} font-mono text-neutral-400 dark:text-neutral-500 whitespace-nowrap tabular-nums`}
                  >
                    {a.ts.slice(11, 19)}
                  </td>
                  <td
                    className={`${compact ? "py-2 px-2.5" : "py-2.5 px-3"} font-mono text-neutral-800 dark:text-neutral-200 whitespace-nowrap`}
                  >
                    {a.event}
                  </td>
                  {!compact && (
                    <td className="py-2.5 px-3 font-mono text-neutral-500 dark:text-neutral-400 truncate max-w-44">
                      {a.rpcMethod || a.method || "—"}
                    </td>
                  )}
                  <td className={`${compact ? "py-2 px-2.5" : "py-2.5 px-3"} whitespace-nowrap`}>
                    {a.status ? (
                      <span className="inline-flex items-center gap-1.5 font-mono text-neutral-700 dark:text-neutral-300 tabular-nums">
                        <span className={`w-1.5 h-1.5 rounded-full ${dotColor}`} />
                        {a.status}
                      </span>
                    ) : (
                      <span className="text-neutral-300 dark:text-neutral-700">—</span>
                    )}
                  </td>
                  {showDetail && (
                    <td
                      title={a.detail ?? ""}
                      className="py-2.5 px-3 font-mono text-[11px] text-neutral-500 dark:text-neutral-400 truncate max-w-72"
                    >
                      {a.detail || "—"}
                    </td>
                  )}
                  <td
                    className={`${compact ? "py-2 px-4" : "py-2.5 px-4"} text-right font-mono text-neutral-400 dark:text-neutral-500 whitespace-nowrap tabular-nums`}
                  >
                    {a.durationMs !== undefined ? `${a.durationMs} ms` : "—"}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </>
  );
}
