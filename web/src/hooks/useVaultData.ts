import { useCallback, useEffect, useState } from "react";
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

  const refresh = useCallback(async () => {
    setLoading(true);
    try {
      const res = await fetch("/api/dashboard/vault", { cache: "no-store" });
      if (!res.ok) return;
      const data = (await res.json()) as {
        backups?: BackupRecord[];
        trash?: TrashRecord[];
      };
      setBackups(data.backups ?? []);
      setTrash(data.trash ?? []);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    if (nav === "vault" && status === "live") void refresh();
  }, [nav, status, latestAuditId, refresh]);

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
