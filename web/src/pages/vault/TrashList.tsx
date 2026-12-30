import { RotateCcw } from "lucide-react";
import type { TrashRecord } from "../../types.ts";
import { formatBytes } from "../../utils/format.ts";

export interface TrashListLabels {
  vaultEmptyTrash: string;
  vaultRestore: string;
  tablePath: string;
  tableType: string;
  tableDeleted: string;
  tableSize: string;
  tableAction: string;
}

export function TrashList({
  trash,
  busyId,
  onRestoreTrash,
  t,
}: {
  trash: TrashRecord[];
  busyId: string | null;
  onRestoreTrash: (id: string) => void;
  t: TrashListLabels;
}) {
  if (trash.length === 0) {
    return (
      <div className="text-[13px] text-neutral-400 dark:text-neutral-500 py-14 text-center">
        {t.vaultEmptyTrash}
      </div>
    );
  }

  return (
    <>
      {/* Mobile stacked cards */}
      <div className="md:hidden divide-y divide-neutral-100 dark:divide-neutral-800/70">
        {trash.map((item) => (
          <div key={item.id} className="p-4 space-y-2.5">
            <div className="flex items-start justify-between gap-2">
              <span className="font-mono text-[12px] font-medium text-neutral-900 dark:text-neutral-100 break-all">
                {item.relPath}
              </span>
              <span className="font-mono text-[10px] px-2 py-0.5 rounded-md bg-neutral-100 dark:bg-neutral-800 text-neutral-600 dark:text-neutral-300 shrink-0">
                {item.entryType}
              </span>
            </div>
            <div className="flex items-center justify-between gap-2 font-mono text-[11px] text-neutral-400 dark:text-neutral-500 tabular-nums">
              <span>{item.deletedAt.replace("T", " ").slice(0, 19)}</span>
              <span>{formatBytes(item.sizeBytes)}</span>
            </div>
            <button
              type="button"
              disabled={busyId === item.id}
              onClick={() => onRestoreTrash(item.id)}
              className="w-full inline-flex items-center justify-center gap-1.5 h-8 px-3 rounded-lg text-[12px] font-medium bg-orange-600 hover:bg-orange-700 dark:bg-orange-500 dark:hover:bg-orange-600 text-white cursor-pointer transition"
            >
              <RotateCcw className="w-3.5 h-3.5 shrink-0" />
              {t.vaultRestore}
            </button>
          </div>
        ))}
      </div>

      {/* Desktop table */}
      <div className="hidden md:block overflow-x-auto">
        <table className="w-full text-[12px] border-collapse">
          <thead>
            <tr className="border-b border-neutral-200 dark:border-[#262626] bg-neutral-50 dark:bg-[#171717]/40 text-[11px] font-medium text-neutral-400 dark:text-neutral-500">
              <th className="py-2.5 px-4 text-left font-medium">{t.tablePath}</th>
              <th className="py-2.5 px-3 text-left font-medium">{t.tableType}</th>
              <th className="py-2.5 px-3 text-left font-medium">{t.tableDeleted}</th>
              <th className="py-2.5 px-3 text-right font-medium">{t.tableSize}</th>
              <th className="py-2.5 px-4 text-right font-medium">{t.tableAction}</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-neutral-100 dark:divide-neutral-800/70">
            {trash.map((item) => (
              <tr
                key={item.id}
                className="hover:bg-neutral-50 dark:hover:bg-[#1F1F1F] transition-colors"
              >
                <td className="py-2.5 px-4 font-mono text-neutral-800 dark:text-neutral-200 truncate max-w-md">
                  {item.relPath}
                </td>
                <td className="py-2.5 px-3">
                  <span className="font-mono text-[11px] px-2 py-0.5 rounded-md bg-neutral-100 dark:bg-neutral-800 text-neutral-600 dark:text-neutral-300">
                    {item.entryType}
                  </span>
                </td>
                <td className="py-2.5 px-3 font-mono text-neutral-400 dark:text-neutral-500 whitespace-nowrap tabular-nums">
                  {item.deletedAt.replace("T", " ").slice(0, 19)}
                </td>
                <td className="py-2.5 px-3 font-mono text-neutral-500 dark:text-neutral-400 text-right whitespace-nowrap tabular-nums">
                  {formatBytes(item.sizeBytes)}
                </td>
                <td className="py-2.5 px-4 text-right whitespace-nowrap">
                  <button
                    type="button"
                    disabled={busyId === item.id}
                    onClick={() => onRestoreTrash(item.id)}
                    className="inline-flex items-center gap-1 h-8 px-2.5 rounded-lg text-[12px] font-medium bg-orange-600 hover:bg-orange-700 dark:bg-orange-500 dark:hover:bg-orange-600 text-white cursor-pointer transition"
                  >
                    <RotateCcw className="w-3.5 h-3.5 shrink-0" />
                    {t.vaultRestore}
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </>
  );
}
