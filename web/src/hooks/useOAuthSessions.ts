import { useCallback } from "react";
import { postDashboard } from "./useBridgeRealtime.ts";

export function useOAuthSessions({
  showToast,
  clearModal,
  labels,
}: {
  showToast: (msg: string, tone?: "ok" | "err") => void;
  clearModal: () => void;
  labels: {
    oauthToastSessionRevoked: string;
    oauthToastAllRevoked: string;
    oauthToastKeyRotated: string;
  };
}) {
  const revokeSession = useCallback(
    async (familyId: string) => {
      try {
        await postDashboard("/api/dashboard/oauth/tokens/revoke", { familyId });
        showToast(labels.oauthToastSessionRevoked);
      } catch (err) {
        showToast(err instanceof Error ? err.message : "Error", "err");
      }
    },
    [showToast, labels.oauthToastSessionRevoked]
  );

  const revokeAllSessions = useCallback(async () => {
    try {
      await postDashboard("/api/dashboard/oauth/tokens/revoke", { all: true });
      showToast(labels.oauthToastAllRevoked);
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    }
  }, [showToast, labels.oauthToastAllRevoked]);

  const rotateSigningKey = useCallback(async () => {
    clearModal();
    try {
      await postDashboard("/api/dashboard/oauth/keys/rotate");
      showToast(labels.oauthToastKeyRotated);
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    }
  }, [clearModal, showToast, labels.oauthToastKeyRotated]);

  return {
    revokeSession,
    revokeAllSessions,
    rotateSigningKey,
  };
}

export type OAuthSessionsHook = ReturnType<typeof useOAuthSessions>;
