import { useCallback, useState } from "react";
import { postDashboard } from "./useBridgeRealtime.ts";
import type { BridgeState } from "../types.ts";

export function useTunnel({
  state,
  showToast,
  labels,
}: {
  state: BridgeState | null;
  showToast: (msg: string, tone?: "ok" | "err") => void;
  labels: {
    toastTunnelStopped: string;
    toastTunnelStarted: string;
  };
}) {
  const [busy, setBusy] = useState(false);

  const toggle = useCallback(async () => {
    if (!state) return;
    setBusy(true);
    try {
      if (state.tunnel.running) {
        await postDashboard("/api/dashboard/tunnel/stop");
        showToast(labels.toastTunnelStopped);
      } else {
        const res = await postDashboard<{ tunnel: { publicUrl: string } }>(
          "/api/dashboard/tunnel/start"
        );
        showToast(`${labels.toastTunnelStarted}: ${res.tunnel.publicUrl}`);
      }
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    } finally {
      setBusy(false);
    }
  }, [state, showToast, labels.toastTunnelStopped, labels.toastTunnelStarted]);

  return { busy, toggle };
}

export type TunnelHook = ReturnType<typeof useTunnel>;
