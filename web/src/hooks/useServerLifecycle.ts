import { useCallback } from "react";
import { postDashboard } from "./useBridgeRealtime.ts";

export function useServerLifecycle({
  showToast,
  clearModal,
  labels,
}: {
  showToast: (msg: string, tone?: "ok" | "err") => void;
  clearModal: () => void;
  labels: {
    toastSelfTestOk: string;
    tableTool: string;
    stopped: string;
  };
}) {
  const selfTest = useCallback(async () => {
    try {
      const res = await postDashboard<{ toolsCount: number; durationMs: number }>(
        "/api/dashboard/ping"
      );
      showToast(
        `${labels.toastSelfTestOk} · ${res.toolsCount} ${labels.tableTool.toLowerCase()} · ${res.durationMs} ms`
      );
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    }
  }, [showToast, labels.toastSelfTestOk, labels.tableTool]);

  const stopServer = useCallback(async () => {
    clearModal();
    try {
      await postDashboard("/api/dashboard/shutdown");
      showToast(labels.stopped);
    } catch {
      showToast(labels.stopped);
    }
  }, [clearModal, showToast, labels.stopped]);

  return { selfTest, stopServer };
}
