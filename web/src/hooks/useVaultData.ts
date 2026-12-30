import { useCallback, useEffect, useRef, useState } from "react";
import type { ConnectionStatus } from "./useBridgeRealtime.ts";
import type { BackupRecord, NavTab, TrashRecord } from "../types.ts";

export function useVaultData({
  nav,
  status,
  latestAuditId,
}: {
  nav: NavTab;
  status: ConnectionStatus;
  latestAuditId: number;
}) {
  const [tab, setTab] = useState<"backups" | "trash">("backups");
  const [backups, setBackups] = useState<BackupRecord[]>([]);
  const [trash, setTrash] = useState<TrashRecord[]>([]);
  const [loading, setLoading] = useState(false);
  const controllerRef = useRef<AbortController | null>(null);

  const refresh = useCallback(async () => {
    controllerRef.current?.abort();
    const controller = new AbortController();
    controllerRef.current = controller;

    setLoading(true);
    try {
      const res = await fetch("/api/dashboard/vault", {
        cache: "no-store",
        signal: controller.signal,
      });
      if (!res.ok) return;
      const data = (await res.json()) as {
        backups?: BackupRecord[];
        trash?: TrashRecord[];
      };
      if (!controller.signal.aborted) {
        setBackups(data.backups ?? []);
        setTrash(data.trash ?? []);
      }
    } catch (err) {
      if (err instanceof DOMException && err.name === "AbortError") return;
    } finally {
      if (!controller.signal.aborted) {
        setLoading(false);
      }
    }
  }, []);

  useEffect(() => {
    if (nav === "vault" && status === "live") void refresh();
  }, [nav, status, latestAuditId, refresh]);

  useEffect(() => {
    return () => {
      controllerRef.current?.abort();
    };
  }, []);

  return {
    tab,
    setTab,
    backups,
    trash,
    totalCount: backups.length + trash.length,
    loading,
    refresh,
  };
}
