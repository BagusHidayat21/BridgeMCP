import { useCallback, useEffect, useRef, useState } from "react";
import { postDashboard } from "./useBridgeRealtime.ts";
import type { BackupPreviewData } from "../types.ts";

export function useBackupActions({
  refreshVault,
  showToast,
  clearModal,
  labels,
}: {
  refreshVault: () => Promise<void>;
  showToast: (msg: string, tone?: "ok" | "err") => void;
  clearModal: () => void;
  labels: {
    toastBackupRestored: string;
    toastBackupDeleted: string;
  };
}) {
  const [busyId, setBusyId] = useState<string | null>(null);
  const [preview, setPreview] = useState<BackupPreviewData | null>(null);
  const previewAbortRef = useRef<AbortController | null>(null);

  useEffect(() => {
    return () => {
      previewAbortRef.current?.abort();
    };
  }, []);

  const closePreview = useCallback(() => setPreview(null), []);

  const previewBackup = useCallback(
    async (backupId: string) => {
      previewAbortRef.current?.abort();
      const controller = new AbortController();
      previewAbortRef.current = controller;

      setBusyId(backupId);
      try {
        const res = await fetch(
          `/api/dashboard/backups/preview?id=${encodeURIComponent(backupId)}`,
          { cache: "no-store", signal: controller.signal }
        );
        const data = (await res.json()) as BackupPreviewData & { error?: string };
        if (!res.ok) throw new Error(data.error || "Error");
        if (!controller.signal.aborted) {
          setPreview(data);
        }
      } catch (err) {
        if (err instanceof DOMException && err.name === "AbortError") return;
        showToast(err instanceof Error ? err.message : "Error", "err");
      } finally {
        if (!controller.signal.aborted) {
          setBusyId(null);
        }
      }
    },
    [showToast]
  );

  const restoreBackup = useCallback(
    async (backupId: string) => {
      setBusyId(backupId);
      try {
        await postDashboard("/api/dashboard/backups/restore", { id: backupId });
        setPreview(null);
        showToast(labels.toastBackupRestored);
        await refreshVault();
      } catch (err) {
        showToast(err instanceof Error ? err.message : "Error", "err");
      } finally {
        setBusyId(null);
      }
    },
    [refreshVault, showToast, labels.toastBackupRestored]
  );

  const deleteBackup = useCallback(
    async (backupId: string) => {
      clearModal();
      setBusyId(backupId);
      try {
        await postDashboard("/api/dashboard/backups/delete", { id: backupId });
        setPreview((prev) => (prev?.record.id === backupId ? null : prev));
        showToast(labels.toastBackupDeleted);
        await refreshVault();
      } catch (err) {
        showToast(err instanceof Error ? err.message : "Error", "err");
      } finally {
        setBusyId(null);
      }
    },
    [clearModal, refreshVault, showToast, labels.toastBackupDeleted]
  );

  return {
    busyId,
    preview,
    closePreview,
    previewBackup,
    restoreBackup,
    deleteBackup,
  };
}
