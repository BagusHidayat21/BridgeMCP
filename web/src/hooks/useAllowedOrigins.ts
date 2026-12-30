import { useCallback, useState } from "react";
import { postDashboard } from "./useBridgeRealtime.ts";

export function useAllowedOrigins({
  showToast,
  labels,
}: {
  showToast: (msg: string, tone?: "ok" | "err") => void;
  labels: {
    toastOriginAdded: string;
    toastOriginRemoved: string;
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
        await postDashboard("/api/dashboard/origins/add", { origin: trimmed });
        setInput("");
        showToast(labels.toastOriginAdded);
      } catch (err) {
        showToast(err instanceof Error ? err.message : "Error", "err");
      } finally {
        setBusy(false);
      }
    },
    [input, showToast, labels.toastOriginAdded]
  );

  const remove = useCallback(
    async (origin: string) => {
      try {
        await postDashboard("/api/dashboard/origins/remove", { origin });
        showToast(labels.toastOriginRemoved);
      } catch (err) {
        showToast(err instanceof Error ? err.message : "Error", "err");
      }
    },
    [showToast, labels.toastOriginRemoved]
  );

  return { input, setInput, busy, add, remove };
}

export type AllowedOriginsHook = ReturnType<typeof useAllowedOrigins>;
