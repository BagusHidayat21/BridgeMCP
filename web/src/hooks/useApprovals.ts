import { useCallback, useEffect, useState } from "react";
import { postDashboard } from "./useBridgeRealtime.ts";
import type { BridgeState } from "../types.ts";

export function useApprovals({
  state,
  showToast,
  labels,
}: {
  state: BridgeState | null;
  showToast: (msg: string, tone?: "ok" | "err") => void;
  labels: {
    hitlApprove: string;
    hitlDeny: string;
    oauthConsentApprove: string;
    oauthConsentDeny: string;
  };
}) {
  const [decisionBusy, setDecisionBusy] = useState(false);
  const [denyReason, setDenyReason] = useState("");
  const [oauthConsentBusy, setOauthConsentBusy] = useState(false);

  const pendingApprovals = state?.approvals?.pending ?? [];
  const activeApproval = pendingApprovals[0] ?? null;
  const pendingOAuthConsents = state?.oauth?.builtin?.pendingAuthorizations ?? [];
  const activeOAuthConsent = pendingOAuthConsents[0] ?? null;

  useEffect(() => {
    const totalPending = pendingApprovals.length + pendingOAuthConsents.length;
    document.title =
      totalPending === 0
        ? "BridgeMCP | Local MCP Console"
        : `(${totalPending}) Approval Pending | BridgeMCP`;
  }, [pendingApprovals.length, pendingOAuthConsents.length]);

  const decideToolApproval = useCallback(
    async (approve: boolean) => {
      if (!activeApproval) return;
      setDecisionBusy(true);
      try {
        await postDashboard("/api/dashboard/approvals/decide", {
          id: activeApproval.id,
          approve,
          reason: approve ? undefined : denyReason,
        });
        setDenyReason("");
        showToast(
          approve ? labels.hitlApprove : labels.hitlDeny,
          approve ? "ok" : "err"
        );
      } catch (err) {
        showToast(err instanceof Error ? err.message : "Error", "err");
      } finally {
        setDecisionBusy(false);
      }
    },
    [activeApproval, denyReason, showToast, labels.hitlApprove, labels.hitlDeny]
  );

  const decideOAuthConsent = useCallback(
    async (approve: boolean) => {
      if (!activeOAuthConsent) return;
      setOauthConsentBusy(true);
      try {
        await postDashboard("/api/dashboard/oauth/authorize/decide", {
          id: activeOAuthConsent.id,
          approve,
        });
        showToast(
          approve ? labels.oauthConsentApprove : labels.oauthConsentDeny,
          approve ? "ok" : "err"
        );
      } catch (err) {
        showToast(err instanceof Error ? err.message : "Error", "err");
      } finally {
        setOauthConsentBusy(false);
      }
    },
    [activeOAuthConsent, showToast, labels.oauthConsentApprove, labels.oauthConsentDeny]
  );

  return {
    pendingApprovalsCount: pendingApprovals.length,
    activeApproval,
    pendingOAuthConsentsCount: pendingOAuthConsents.length,
    activeOAuthConsent,
    decisionBusy,
    denyReason,
    setDenyReason,
    decideToolApproval,
    oauthConsentBusy,
    decideOAuthConsent,
  };
}
