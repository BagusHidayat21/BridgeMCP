import { RefreshCw, Trash2 } from "lucide-react";
import type { BackupRecord, TrashRecord } from "../types.ts";
import {
  BTN_GHOST_DANGER_SM,
  BTN_SECONDARY_SM,
  CARD,
  PageHeader,
} from "../components/ui.tsx";
import { BackupList, type BackupListLabels } from "./vault/BackupList.tsx";
import { TrashList, type TrashListLabels } from "./vault/TrashList.tsx";

export interface VaultLabels extends BackupListLabels, TrashListLabels {
  vaultTitle: string;
  subVault: string;
  infoVault: string;
  vaultTabBackups: string;
  vaultTabTrash: string;
  vaultRefresh: string;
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
                className={`${BTN_SECONDARY_SM} flex-1 sm:flex-initial`}
              >
                <RefreshCw
                  className={`w-3.5 h-3.5 shrink-0 ${loading ? "animate-spin" : ""}`}
                />
                <span>{t.vaultRefresh}</span>
              </button>
              {tab === "trash" && trash.length > 0 && (
                <button
                  type="button"
                  onClick={onEmptyTrashClick}
                  disabled={busyId === "__empty_trash__"}
                  className={`${BTN_GHOST_DANGER_SM} flex-1 sm:flex-initial`}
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
          <BackupList
            backups={backups}
            busyId={busyId}
            onPreviewBackup={onPreviewBackup}
            onRestoreBackup={onRestoreBackup}
            onDeleteBackupClick={onDeleteBackupClick}
            t={t}
          />
        ) : (
          <TrashList
            trash={trash}
            busyId={busyId}
            onRestoreTrash={onRestoreTrash}
            t={t}
          />
        )}
      </div>
    </>
  );
}
