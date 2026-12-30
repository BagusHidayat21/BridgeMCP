import { useCallback, useState } from "react";
import { postDashboard } from "./useBridgeRealtime.ts";

export function useTrashActions({
  refreshVault,
  showToast,
  clearModal,
  labels,
}: {
  refreshVault: () => Promise<void>;
  showToast: (msg: string, tone?: "ok" | "err") => void;
  clearModal: () => void;
  labels: {
    toastTrashRestored: string;
    toastTrashEmptied: string;
    confirmOverwriteTrash: string;
  };
}) {
  const [busyId, setBusyId] = useState<string | null>(null);

  const restoreTrash = useCallback(
    async (trashId: string, overwrite = false): Promise<void> => {
      setBusyId(trashId);
      try {
        await postDashboard("/api/dashboard/trash/restore", { id: trashId, overwrite });
        showToast(labels.toastTrashRestored);
        await refreshVault();
      } catch (err) {
        const msg = err instanceof Error ? err.message : "Error";
        if (!overwrite && msg.includes("already exists")) {
          if (window.confirm(labels.confirmOverwriteTrash)) {
            setBusyId(null);
            await restoreTrash(trashId, true);
            return;
          }
        } else {
          showToast(msg, "err");
        }
      } finally {
        setBusyId(null);
      }
    },
    [refreshVault, showToast, labels.toastTrashRestored, labels.confirmOverwriteTrash]
  );

  const emptyTrash = useCallback(async () => {
    clearModal();
    setBusyId("__empty_trash__");
    try {
      await postDashboard("/api/dashboard/trash/empty", {});
      showToast(labels.toastTrashEmptied);
      await refreshVault();
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    } finally {
      setBusyId(null);
    }
  }, [clearModal, refreshVault, showToast, labels.toastTrashEmptied]);

  return { busyId, restoreTrash, emptyTrash };
}
