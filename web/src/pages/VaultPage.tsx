import { RefreshCw, RotateCcw, Trash2 } from "lucide-react";
import type { BackupRecord, TrashRecord } from "../types.ts";
import {
  BTN_GHOST_DANGER,
  BTN_SECONDARY,
  CARD,
  PageHeader,
  formatBytes,
} from "../components/ui.tsx";

export interface VaultLabels {
  vaultTitle: string;
  subVault: string;
  infoVault: string;
  vaultTabBackups: string;
  vaultTabTrash: string;
  vaultRefresh: string;
  vaultEmptyBackups: string;
  vaultEmptyTrash: string;
  vaultPreview: string;
  vaultUndo: string;
  vaultRestore: string;
  vaultLegacy: string;
  vaultEmptyTrashBtn: string;
  tableFile: string;
  tableTool: string;
  tableTime: string;
  tableSize: string;
  tableAction: string;
  tablePath: string;
  tableType: string;
  tableDeleted: string;
}

export function VaultPage({
  tab,
  onTabChange,
  backups,
  trash,
  loading,
  busyId,
  onRefresh,
  onPreviewBackup,
  onRestoreBackup,
  onDeleteBackupClick,
  onRestoreTrash,
  onEmptyTrashClick,
  t,
}: {
  tab: "backups" | "trash";
  onTabChange: (tab: "backups" | "trash") => void;
  backups: BackupRecord[];
  trash: TrashRecord[];
  loading: boolean;
  busyId: string | null;
  onRefresh: () => void;
  onPreviewBackup: (id: string) => void;
  onRestoreBackup: (id: string) => void;
  onDeleteBackupClick: (id: string, relPath: string) => void;
  onRestoreTrash: (id: string) => void;
  onEmptyTrashClick: () => void;
  t: VaultLabels;
}) {
  return (
    <>
      <PageHeader
        title={t.vaultTitle}
        subtitle={t.subVault}
        info={t.infoVault}
        action={
          <>
            <div className="w-full sm:w-auto h-9 grid grid-cols-2 sm:inline-flex gap-1 p-1 rounded-xl bg-neutral-100/80 dark:bg-[#171717]">
              <button
                type="button"
                onClick={() => onTabChange("backups")}
                className={`h-7 px-3 rounded-lg text-[12px] font-medium whitespace-nowrap cursor-pointer transition ${
                  tab === "backups"
                    ? "bg-white dark:bg-neutral-800 text-neutral-950 dark:text-white shadow-[0_1px_2px_rgba(0,0,0,0.06)] dark:shadow-none"
                    : "text-neutral-500 dark:text-neutral-400 hover:text-neutral-900 dark:hover:text-neutral-100"
                }`}
              >
                {t.vaultTabBackups} ({backups.length})
              </button>
              <button
                type="button"
                onClick={() => onTabChange("trash")}
                className={`h-7 px-3 rounded-lg text-[12px] font-medium whitespace-nowrap cursor-pointer transition ${
                  tab === "trash"
                    ? "bg-white dark:bg-neutral-800 text-neutral-950 dark:text-white shadow-[0_1px_2px_rgba(0,0,0,0.06)] dark:shadow-none"
                    : "text-neutral-500 dark:text-neutral-400 hover:text-neutral-900 dark:hover:text-neutral-100"
                }`}
              >
                {t.vaultTabTrash} ({trash.length})
              </button>
            </div>
            <div className="flex items-center gap-2 w-full sm:w-auto">
              <button
                type="button"
                onClick={onRefresh}
                disabled={loading}
                className={`${BTN_SECONDARY} !h-9 !px-3 !text-[12px] !rounded-lg flex-1 sm:flex-initial`}
              >
                <RefreshCw className={`w-3.5 h-3.5 shrink-0 ${loading ? "animate-spin" : ""}`} />
                <span>{t.vaultRefresh}</span>
              </button>
              {tab === "trash" && trash.length > 0 && (
                <button
                  type="button"
                  onClick={onEmptyTrashClick}
                  disabled={busyId === "__empty_trash__"}
                  className={`${BTN_GHOST_DANGER} !h-9 !px-3 !text-[12px] !rounded-lg flex-1 sm:flex-initial`}
                >
                  <Trash2 className="w-3.5 h-3.5 shrink-0" />
                  <span>{t.vaultEmptyTrashBtn}</span>
                </button>
              )}
            </div>
          </>
        }
      />

      <div className={`${CARD} overflow-hidden`}>
        {tab === "backups" ? (
          backups.length === 0 ? (
            <div className="text-[13px] text-neutral-400 dark:text-neutral-500 py-14 text-center">
              {t.vaultEmptyBackups}
            </div>
          ) : (
            <>
              {/* Mobile stacked cards */}
              <div className="md:hidden divide-y divide-neutral-100 dark:divide-neutral-800/70">
                {backups.map((b) => (
                  <div key={b.id} className="p-4 space-y-2.5">
                    <div className="flex items-start justify-between gap-2">
                      <span className="font-mono text-[12px] font-medium text-neutral-900 dark:text-neutral-100 break-all">
                        {b.relPath}
                      </span>
                      <span className="font-mono text-[10px] px-2 py-0.5 rounded-md bg-neutral-100 dark:bg-neutral-800 text-neutral-600 dark:text-neutral-300 shrink-0">
                        {b.tool}
                      </span>
                    </div>
                    <div className="flex items-center justify-between gap-2 font-mono text-[11px] text-neutral-400 dark:text-neutral-500 tabular-nums">
                      <span>{b.createdAt.replace("T", " ").slice(0, 19)}</span>
                      <span>{formatBytes(b.sizeBytes)}</span>
                    </div>
                    <div className="flex items-center gap-2 pt-0.5">
                      <button
                        type="button"
                        disabled={busyId === b.id}
                        onClick={() => onPreviewBackup(b.id)}
                        className="flex-1 h-8 px-3 rounded-lg text-[12px] font-medium bg-white dark:bg-[#171717] hover:bg-neutral-50 dark:hover:bg-[#262626] border border-neutral-200 dark:border-neutral-700 text-neutral-700 dark:text-neutral-200 cursor-pointer"
                      >
                        {t.vaultPreview}
                      </button>
                      {b.canRestore ? (
                        <button
                          type="button"
                          disabled={busyId === b.id}
                          onClick={() => onRestoreBackup(b.id)}
                          className="flex-1 inline-flex items-center justify-center gap-1.5 h-8 px-3 rounded-lg text-[12px] font-medium bg-orange-600 hover:bg-orange-700 dark:bg-orange-500 dark:hover:bg-orange-600 text-white cursor-pointer transition"
                        >
                          <RotateCcw className="w-3.5 h-3.5 shrink-0" />
                          {t.vaultUndo}
                        </button>
                      ) : (
                        <span className="flex-1 text-center text-[11px] font-mono text-neutral-400 dark:text-neutral-500 px-2">
                          {t.vaultLegacy}
                        </span>
                      )}
                      <button
                        type="button"
                        disabled={busyId === b.id}
                        onClick={() => onDeleteBackupClick(b.id, b.relPath)}
                        className="w-8 h-8 grid place-items-center rounded-lg border border-neutral-200 dark:border-[#262626] text-neutral-400 hover:text-rose-600 dark:hover:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-950/50 cursor-pointer shrink-0"
                        aria-label={t.vaultEmptyTrashBtn}
                      >
                        <Trash2 className="w-3.5 h-3.5" />
                      </button>
                    </div>
                  </div>
                ))}
              </div>

              {/* Desktop table */}
              <div className="hidden md:block overflow-x-auto">
                <table className="w-full text-[12px] border-collapse">
                  <thead>
                    <tr className="border-b border-neutral-200 dark:border-[#262626] bg-neutral-50 dark:bg-[#171717]/40 text-[11px] font-medium text-neutral-400 dark:text-neutral-500">
                      <th className="py-2.5 px-4 text-left font-medium">{t.tableFile}</th>
                      <th className="py-2.5 px-3 text-left font-medium">{t.tableTool}</th>
                      <th className="py-2.5 px-3 text-left font-medium">{t.tableTime}</th>
                      <th className="py-2.5 px-3 text-right font-medium">{t.tableSize}</th>
                      <th className="py-2.5 px-4 text-right font-medium">{t.tableAction}</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-neutral-100 dark:divide-neutral-800/70">
                    {backups.map((b) => (
                      <tr
                        key={b.id}
                        className="hover:bg-neutral-50 dark:hover:bg-[#1F1F1F] transition-colors"
                      >
                        <td className="py-2.5 px-4 font-mono text-neutral-800 dark:text-neutral-200 truncate max-w-md">
                          {b.relPath}
                        </td>
                        <td className="py-2.5 px-3">
                          <span className="font-mono text-[11px] px-2 py-0.5 rounded-md bg-neutral-100 dark:bg-neutral-800 text-neutral-600 dark:text-neutral-300">
                            {b.tool}
                          </span>
                        </td>
                        <td className="py-2.5 px-3 font-mono text-neutral-400 dark:text-neutral-500 whitespace-nowrap tabular-nums">
                          {b.createdAt.replace("T", " ").slice(0, 19)}
                        </td>
                        <td className="py-2.5 px-3 font-mono text-neutral-500 dark:text-neutral-400 text-right whitespace-nowrap tabular-nums">
                          {formatBytes(b.sizeBytes)}
                        </td>
                        <td className="py-2.5 px-4 text-right whitespace-nowrap">
                          <div className="inline-flex items-center gap-1.5">
                            <button
                              type="button"
                              disabled={busyId === b.id}
                              onClick={() => onPreviewBackup(b.id)}
                              className="h-8 px-2.5 rounded-lg text-[12px] font-medium bg-white dark:bg-[#171717] hover:bg-neutral-50 dark:hover:bg-[#262626] border border-neutral-200 dark:border-neutral-700 text-neutral-700 dark:text-neutral-200 cursor-pointer"
                            >
                              {t.vaultPreview}
                            </button>
                            {b.canRestore ? (
                              <button
                                type="button"
                                disabled={busyId === b.id}
                                onClick={() => onRestoreBackup(b.id)}
                                className="inline-flex items-center gap-1 h-8 px-2.5 rounded-lg text-[12px] font-medium bg-orange-600 hover:bg-orange-700 dark:bg-orange-500 dark:hover:bg-orange-600 text-white cursor-pointer transition"
                              >
                                <RotateCcw className="w-3.5 h-3.5 shrink-0" />
                                {t.vaultUndo}
                              </button>
                            ) : (
                              <span className="text-[11px] font-mono text-neutral-400 dark:text-neutral-500 px-1.5">
                                {t.vaultLegacy}
                              </span>
                            )}
                            <button
                              type="button"
                              disabled={busyId === b.id}
                              onClick={() => onDeleteBackupClick(b.id, b.relPath)}
                              className="w-8 h-8 grid place-items-center rounded-lg text-neutral-400 hover:text-rose-600 dark:hover:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-950/50 cursor-pointer"
                            >
                              <Trash2 className="w-3.5 h-3.5" />
                            </button>
                          </div>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </>
          )
        ) : trash.length === 0 ? (
          <div className="text-[13px] text-neutral-400 dark:text-neutral-500 py-14 text-center">
            {t.vaultEmptyTrash}
          </div>
        ) : (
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
        )}
      </div>
    </>
  );
}
