import { useCallback, useState } from "react";
import { postDashboard } from "./useBridgeRealtime.ts";

export function useCustomDomains({
  showToast,
  labels,
}: {
  showToast: (msg: string, tone?: "ok" | "err") => void;
  labels: {
    toastDomainAdded: string;
    toastDomainRemoved: string;
  };
}) {
  const [input, setInput] = useState("");
  const [busy, setBusy] = useState(false);

  const add = useCallback(
    async (e: React.FormEvent) => {
      e.preventDefault();
      const trimmed = input.trim();
      if (!trimmed) return;
      setBusy(true);
      try {
        await postDashboard("/api/dashboard/tunnel-hosts/add", { host: trimmed });
        setInput("");
        showToast(`${labels.toastDomainAdded}: ${trimmed}`);
      } catch (err) {
        showToast(err instanceof Error ? err.message : "Error", "err");
      } finally {
        setBusy(false);
      }
    },
    [input, showToast, labels.toastDomainAdded]
  );

  const remove = useCallback(
    async (host: string) => {
      try {
        await postDashboard("/api/dashboard/tunnel-hosts/remove", { host });
        showToast(labels.toastDomainRemoved);
      } catch (err) {
        showToast(err instanceof Error ? err.message : "Error", "err");
      }
    },
    [showToast, labels.toastDomainRemoved]
  );

  return { input, setInput, busy, add, remove };
}

export type CustomDomainsHook = ReturnType<typeof useCustomDomains>;
