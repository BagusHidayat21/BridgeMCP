import { useCallback, useState } from "react";
import { postDashboard } from "./useBridgeRealtime.ts";

export function useBearerToken({
  copyText,
  showToast,
  clearModal,
  labels,
}: {
  copyText: (value: string, label?: string) => Promise<void>;
  showToast: (msg: string, tone?: "ok" | "err") => void;
  clearModal: () => void;
  labels: {
    toastTokenCopied: string;
    toastTokenRotated: string;
  };
}) {
  const [revealedToken, setRevealedToken] = useState<string | null>(null);

  const fetchRawToken = useCallback(async (): Promise<string> => {
    if (revealedToken) return revealedToken;
    const data = await postDashboard<{ token: string }>("/api/dashboard/token/reveal");
    return data.token;
  }, [revealedToken]);

  const toggleReveal = useCallback(async () => {
    if (revealedToken) {
      setRevealedToken(null);
      return;
    }
    try {
      setRevealedToken(await fetchRawToken());
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    }
  }, [revealedToken, fetchRawToken, showToast]);

  const copyToken = useCallback(async () => {
    try {
      const tok = await fetchRawToken();
      await copyText(tok, labels.toastTokenCopied);
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    }
  }, [fetchRawToken, copyText, showToast, labels.toastTokenCopied]);

  const rotateToken = useCallback(async () => {
    clearModal();
    try {
      const data = await postDashboard<{ token: string }>("/api/dashboard/token/rotate");
      setRevealedToken(data.token);
      showToast(labels.toastTokenRotated);
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    }
  }, [clearModal, showToast, labels.toastTokenRotated]);

  return {
    revealedToken,
    fetchRawToken,
    toggleReveal,
    copyToken,
    rotateToken,
  };
}

export type BearerTokenHook = ReturnType<typeof useBearerToken>;
