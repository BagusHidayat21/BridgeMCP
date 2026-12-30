import { useCallback, useState } from "react";
import { postDashboard } from "./useBridgeRealtime.ts";

export function useWorkspaces({
  showToast,
  labels,
}: {
  showToast: (msg: string, tone?: "ok" | "err") => void;
  labels: {
    toastFolderAdded: string;
    toastWorkspaceAdded: string;
    toastWorkspaceRemoved: string;
  };
}) {
  const [rootInput, setRootInput] = useState("");
  const [pickerBusy, setPickerBusy] = useState(false);

  const pickFolder = useCallback(async () => {
    setPickerBusy(true);
    try {
      const res = await postDashboard<{ cancelled?: boolean; added?: string }>(
        "/api/dashboard/roots/pick",
        {},
        { timeoutMs: 0 }
      );
      if (!res.cancelled && res.added) {
        showToast(`${labels.toastFolderAdded}: ${res.added}`);
      }
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    } finally {
      setPickerBusy(false);
    }
  }, [showToast, labels.toastFolderAdded]);

  const addRoot = useCallback(
    async (e: React.FormEvent) => {
      e.preventDefault();
      const trimmed = rootInput.trim();
      if (!trimmed) return;
      try {
        await postDashboard("/api/dashboard/roots/add", { path: trimmed });
        setRootInput("");
        showToast(labels.toastWorkspaceAdded);
      } catch (err) {
        showToast(err instanceof Error ? err.message : "Error", "err");
      }
    },
    [rootInput, showToast, labels.toastWorkspaceAdded]
  );

  const removeRoot = useCallback(
    async (dir: string) => {
      try {
        await postDashboard("/api/dashboard/roots/remove", { path: dir });
        showToast(labels.toastWorkspaceRemoved);
      } catch (err) {
        showToast(err instanceof Error ? err.message : "Error", "err");
      }
    },
    [showToast, labels.toastWorkspaceRemoved]
  );

  return {
    rootInput,
    setRootInput,
    pickerBusy,
    pickFolder,
    addRoot,
    removeRoot,
  };
}
