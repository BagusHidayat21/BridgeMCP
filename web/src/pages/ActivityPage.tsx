import { useEffect, useState } from "react";
import { ChevronLeft, ChevronRight } from "lucide-react";
import type { AuditEntry } from "../types.ts";
import { AuditTable, type AuditTableLabels } from "../components/AuditTable.tsx";
import { CARD, PageHeader } from "../components/ui.tsx";

export type AuditFilter = "all" | "mcp" | "blocked" | "system";

const PAGE_SIZE_OPTIONS = [10, 20, 50, 100] as const;

export interface ActivityLabels {
  navActivity: string;
  subActivity: string;
  infoActivity: string;
  filterAll: string;
  filterMcp: string;
  filterBlocked: string;
  filterSystem: string;
  noActivity: string;
  pageShowing: string;
  pageOf: string;
  pagePerPage: string;
  pagePrev: string;
  pageNext: string;
}

export function ActivityPage({
  entries,
  filter,
  onFilterChange,
  counts,
  tableLabels,
  t,
}: {
  entries: AuditEntry[];
  filter: AuditFilter;
  onFilterChange: (next: AuditFilter) => void;
  counts: Record<AuditFilter, number>;
  tableLabels: AuditTableLabels;
  t: ActivityLabels;
}) {
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState<number>(10);

  useEffect(() => {
    setPage(1);
  }, [filter, pageSize]);

  const total = entries.length;
  const totalPages = Math.max(1, Math.ceil(total / pageSize));
  const safePage = Math.min(page, totalPages);
  const startIdx = (safePage - 1) * pageSize;
  const pageEntries = entries.slice(startIdx, startIdx + pageSize);
  const rangeStart = total === 0 ? 0 : startIdx + 1;
  const rangeEnd = Math.min(startIdx + pageSize, total);

  return (
    <>
      <PageHeader
        title={t.navActivity}
        subtitle={t.subActivity}
        info={t.infoActivity}
        action={
          <div className="w-full sm:w-auto h-9 grid grid-cols-4 sm:inline-flex gap-1 p-1 rounded-xl bg-neutral-100/80 dark:bg-[#171717]">
            {(
              [
                ["all", t.filterAll, counts.all],
                ["mcp", t.filterMcp, counts.mcp],
                ["blocked", t.filterBlocked, counts.blocked],
                ["system", t.filterSystem, counts.system],
              ] as const
            ).map(([key, label, count]) => (
              <button
                key={key}
                type="button"
                onClick={() => onFilterChange(key)}
                className={`h-7 inline-flex items-center justify-center gap-1 px-2 sm:px-3 rounded-lg text-[12px] font-medium whitespace-nowrap transition cursor-pointer ${
                  filter === key
                    ? "bg-white dark:bg-neutral-800 text-neutral-950 dark:text-white shadow-[0_1px_2px_rgba(0,0,0,0.06)] dark:shadow-none"
                    : "text-neutral-500 dark:text-neutral-400 hover:text-neutral-900 dark:hover:text-neutral-100"
                }`}
              >
                <span className="truncate">{label}</span>
                <span className="hidden sm:inline text-[11px] font-mono text-neutral-400 dark:text-neutral-500 tabular-nums">
                  {count}
                </span>
              </button>
            ))}
          </div>
        }
      />

      <div className={`${CARD} overflow-hidden`}>
        <AuditTable
          entries={pageEntries}
          emptyText={t.noActivity}
          labels={tableLabels}
          showDetail
        />

        {total > 0 && (
          <div className="px-4 sm:px-5 py-3 border-t border-neutral-200 dark:border-[#262626] bg-neutral-50/60 dark:bg-[#171717]/40 flex flex-col sm:flex-row sm:items-center justify-between gap-3 text-[12px]">
            <div className="text-neutral-500 dark:text-neutral-400 font-mono tabular-nums">
              {t.pageShowing}{" "}
              <span className="text-neutral-900 dark:text-neutral-100 font-medium">
                {rangeStart}-{rangeEnd}
              </span>{" "}
              {t.pageOf}{" "}
              <span className="text-neutral-900 dark:text-neutral-100 font-medium">
                {total}
              </span>
            </div>

            <div className="flex items-center justify-between sm:justify-end gap-3">
              <label className="inline-flex items-center gap-2 text-neutral-500 dark:text-neutral-400">
                <span>{t.pagePerPage}</span>
                <select
                  value={pageSize}
                  onChange={(e) => setPageSize(Number(e.target.value))}
                  className="h-8 px-2 rounded-lg bg-white dark:bg-[#111111] border border-neutral-200 dark:border-[#262626] text-[12px] font-mono text-neutral-900 dark:text-neutral-100 outline-none focus:border-orange-500 cursor-pointer"
                >
                  {PAGE_SIZE_OPTIONS.map((size) => (
                    <option key={size} value={size}>
                      {size}
                    </option>
                  ))}
                </select>
              </label>

              <div className="inline-flex items-center gap-1.5">
                <button
                  type="button"
                  disabled={safePage <= 1}
                  onClick={() => setPage((p) => Math.max(1, p - 1))}
                  aria-label={t.pagePrev}
                  className="h-8 px-2.5 rounded-lg inline-flex items-center gap-1 bg-white dark:bg-[#111111] hover:bg-neutral-50 dark:hover:bg-[#1F1F1F] border border-neutral-200 dark:border-[#262626] text-neutral-700 dark:text-neutral-200 disabled:opacity-40 disabled:pointer-events-none transition cursor-pointer"
                >
                  <ChevronLeft className="w-3.5 h-3.5" />
                  <span className="hidden sm:inline">{t.pagePrev}</span>
                </button>
                <span className="px-2 font-mono text-neutral-600 dark:text-neutral-300 tabular-nums">
                  {safePage} / {totalPages}
                </span>
                <button
                  type="button"
                  disabled={safePage >= totalPages}
                  onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
                  aria-label={t.pageNext}
                  className="h-8 px-2.5 rounded-lg inline-flex items-center gap-1 bg-white dark:bg-[#111111] hover:bg-neutral-50 dark:hover:bg-[#1F1F1F] border border-neutral-200 dark:border-[#262626] text-neutral-700 dark:text-neutral-200 disabled:opacity-40 disabled:pointer-events-none transition cursor-pointer"
                >
                  <span className="hidden sm:inline">{t.pageNext}</span>
                  <ChevronRight className="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          </div>
        )}
      </div>
    </>
  );
}
