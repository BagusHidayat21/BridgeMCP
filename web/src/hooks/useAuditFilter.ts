import { useMemo, useState } from "react";
import type { AuditFilter } from "../pages/ActivityPage.tsx";
import type { AuditEntry } from "../types.ts";

export function useAuditFilter(entries: AuditEntry[]) {
  const [filter, setFilter] = useState<AuditFilter>("all");

  const counts = useMemo(
    () => ({
      all: entries.length,
      mcp: entries.filter((a) => a.event === "mcp_request").length,
      blocked: entries.filter((a) => a.status === 401 || a.status === 403).length,
      system: entries.filter(
        (a) => a.event !== "mcp_request" && a.status !== 401 && a.status !== 403
      ).length,
    }),
    [entries]
  );

  const filtered = useMemo(() => {
    if (filter === "all") return entries;
    if (filter === "mcp") return entries.filter((a) => a.event === "mcp_request");
    if (filter === "blocked") {
      return entries.filter((a) => a.status === 401 || a.status === 403);
    }
    return entries.filter(
      (a) => a.event !== "mcp_request" && a.status !== 401 && a.status !== 403
    );
  }, [entries, filter]);

  return { filter, setFilter, counts, filtered };
}
