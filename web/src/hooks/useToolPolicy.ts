import { useCallback, useState } from "react";
import { postDashboard } from "./useBridgeRealtime.ts";
import type { BridgeState } from "../types.ts";

export function useToolPolicy({
  state,
  showToast,
  labels,
}: {
  state: BridgeState | null;
  showToast: (msg: string, tone?: "ok" | "err") => void;
  labels: {
    toastHitlOn: string;
    toastHitlOff: string;
    toastReadOnlyOn: string;
    toastReadOnlyOff: string;
    statusActive: string;
    statusInactive: string;
  };
}) {
  const [hitlBusy, setHitlBusy] = useState(false);
  const [toolPolicyBusy, setToolPolicyBusy] = useState<string | null>(null);

  const toggleHitl = useCallback(async () => {
    if (!state) return;
    setHitlBusy(true);
    try {
      const next = !state.approvals.enabled;
      await postDashboard("/api/dashboard/approvals/toggle", { enabled: next });
      showToast(next ? labels.toastHitlOn : labels.toastHitlOff);
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    } finally {
      setHitlBusy(false);
    }
  }, [state, showToast, labels.toastHitlOn, labels.toastHitlOff]);

  const toggleReadOnly = useCallback(async () => {
    if (!state) return;
    setToolPolicyBusy("readOnly");
    try {
      const next = !state.toolPolicy.readOnly;
      await postDashboard("/api/dashboard/tools/policy", { readOnly: next });
      showToast(next ? labels.toastReadOnlyOn : labels.toastReadOnlyOff);
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    } finally {
      setToolPolicyBusy(null);
    }
  }, [state, showToast, labels.toastReadOnlyOn, labels.toastReadOnlyOff]);

  const toggleTool = useCallback(
    async (toolName: string, nextEnabled: boolean) => {
      setToolPolicyBusy(toolName);
      try {
        await postDashboard("/api/dashboard/tools/policy", {
          tool: toolName,
          enabled: nextEnabled,
        });
        showToast(
          `${toolName}: ${nextEnabled ? labels.statusActive : labels.statusInactive}`
        );
      } catch (err) {
        showToast(err instanceof Error ? err.message : "Error", "err");
      } finally {
        setToolPolicyBusy(null);
      }
    },
    [showToast, labels.statusActive, labels.statusInactive]
  );

  return {
    hitlBusy,
    toolPolicyBusy,
    toggleHitl,
    toggleReadOnly,
    toggleTool,
  };
}
