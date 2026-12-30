import type { AuditEntry } from "../types.ts";

export interface AuditTableLabels {
  time: string;
  event: string;
  method: string;
  status: string;
  detail: string;
  latency: string;
}

function statusDotColor(status?: number): string {
  if (!status) return "bg-neutral-300 dark:bg-neutral-600";
  if (status >= 500) return "bg-rose-500";
  if (status >= 400) return "bg-amber-500";
  return "bg-emerald-500";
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
          const dotColor = statusDotColor(a.status);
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
              const dotColor = statusDotColor(a.status);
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
