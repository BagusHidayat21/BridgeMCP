import type { ToastMessage } from "../hooks/useToast.ts";
import type {
  BackupPreviewData,
  PendingApproval,
  PendingOAuthAuthorization,
} from "../types.ts";
import {
  ApprovalModal,
  BackupPreviewModal,
  ConfirmModal,
  OAuthConsentModal,
  Toast,
} from "./Modals.tsx";

export type ActiveModal =
  | null
  | "stop"
  | "rotate"
  | "rotate_oauth_key"
  | "empty_trash"
  | { type: "delete_backup"; id: string; relPath: string };

export interface AppModalsLabels {
  vaultPreviewSnapshot: string;
  vaultPreviewCurrent: string;
  vaultFileDeleted: string;
  cancel: string;
  vaultUndo: string;
  hitlModalTitle: string;
  hitlApprove: string;
  hitlDeny: string;
  hitlReasonPlaceholder: string;
  hitlExpiresIn: string;
  oauthConsentTitle: string;
  oauthConsentApprove: string;
  oauthConsentDeny: string;
  confirmStopTitle: string;
  confirmStopDesc: string;
  confirmRotateTitle: string;
  confirmRotateDesc: string;
  oauthConfirmRotateKeyTitle: string;
  oauthConfirmRotateKeyDesc: string;
  confirmEmptyTrashTitle: string;
  confirmEmptyTrashDesc: string;
  confirmDeleteBackupTitle: string;
  confirmDeleteBackupDesc: string;
  confirm: string;
}

export function AppModals({
  backupPreview,
  backupBusyId,
  onCloseBackupPreview,
  onRestoreBackup,
  activeApproval,
  pendingApprovalsCount,
  activeOAuthConsent,
  pendingOAuthConsentsCount,
  nowMs,
  denyReason,
  onDenyReasonChange,
  decisionBusy,
  onDecideApproval,
  oauthConsentBusy,
  onDecideOAuthConsent,
  modal,
  onCancelModal,
  onConfirmStop,
  onConfirmRotateToken,
  onConfirmRotateOAuthKey,
  onConfirmEmptyTrash,
  onConfirmDeleteBackup,
  toast,
  t,
}: {
  backupPreview: BackupPreviewData | null;
  backupBusyId: string | null;
  onCloseBackupPreview: () => void;
  onRestoreBackup: (id: string) => void;
  activeApproval: PendingApproval | null;
  pendingApprovalsCount: number;
  activeOAuthConsent: PendingOAuthAuthorization | null;
  pendingOAuthConsentsCount: number;
  nowMs: number;
  denyReason: string;
  onDenyReasonChange: (v: string) => void;
  decisionBusy: boolean;
  onDecideApproval: (approve: boolean) => void;
  oauthConsentBusy: boolean;
  onDecideOAuthConsent: (approve: boolean) => void;
  modal: ActiveModal;
  onCancelModal: () => void;
  onConfirmStop: () => void;
  onConfirmRotateToken: () => void;
  onConfirmRotateOAuthKey: () => void;
  onConfirmEmptyTrash: () => void;
  onConfirmDeleteBackup: (id: string) => void;
  toast: ToastMessage | null;
  t: AppModalsLabels;
}) {
  return (
    <>
      {backupPreview && (
        <BackupPreviewModal
          preview={backupPreview}
          busy={backupBusyId === backupPreview.record.id}
          onClose={onCloseBackupPreview}
          onRestore={onRestoreBackup}
          labels={{
            snapshot: t.vaultPreviewSnapshot,
            current: t.vaultPreviewCurrent,
            deleted: t.vaultFileDeleted,
            cancel: t.cancel,
            undo: t.vaultUndo,
          }}
        />
      )}

      {activeApproval && (
        <ApprovalModal
          item={activeApproval}
          queueCount={pendingApprovalsCount}
          nowMs={nowMs}
          reason={denyReason}
          onReasonChange={onDenyReasonChange}
          busy={decisionBusy}
          onApprove={() => onDecideApproval(true)}
          onDeny={() => onDecideApproval(false)}
          labels={{
            title: t.hitlModalTitle,
            approve: t.hitlApprove,
            deny: t.hitlDeny,
            reasonPlaceholder: t.hitlReasonPlaceholder,
            expiresIn: t.hitlExpiresIn,
          }}
        />
      )}

      {activeOAuthConsent && !activeApproval && (
        <OAuthConsentModal
          item={activeOAuthConsent}
          queueCount={pendingOAuthConsentsCount}
          nowMs={nowMs}
          busy={oauthConsentBusy}
          onApprove={() => onDecideOAuthConsent(true)}
          onDeny={() => onDecideOAuthConsent(false)}
          labels={{
            title: t.oauthConsentTitle,
            approve: t.oauthConsentApprove,
            deny: t.oauthConsentDeny,
            expiresIn: t.hitlExpiresIn,
          }}
        />
      )}

      {modal && (
        <ConfirmModal
          title={
            modal === "stop"
              ? t.confirmStopTitle
              : modal === "rotate"
                ? t.confirmRotateTitle
                : modal === "rotate_oauth_key"
                  ? t.oauthConfirmRotateKeyTitle
                  : modal === "empty_trash"
                    ? t.confirmEmptyTrashTitle
                    : t.confirmDeleteBackupTitle
          }
          description={
            modal === "stop"
              ? t.confirmStopDesc
              : modal === "rotate"
                ? t.confirmRotateDesc
                : modal === "rotate_oauth_key"
                  ? t.oauthConfirmRotateKeyDesc
                  : modal === "empty_trash"
                    ? t.confirmEmptyTrashDesc
                    : t.confirmDeleteBackupDesc
          }
          detail={
            typeof modal === "object" && modal.type === "delete_backup"
              ? modal.relPath
              : undefined
          }
          cancelLabel={t.cancel}
          confirmLabel={t.confirm}
          onCancel={onCancelModal}
          onConfirm={() => {
            if (modal === "stop") onConfirmStop();
            else if (modal === "rotate") onConfirmRotateToken();
            else if (modal === "rotate_oauth_key") onConfirmRotateOAuthKey();
            else if (modal === "empty_trash") onConfirmEmptyTrash();
            else onConfirmDeleteBackup(modal.id);
          }}
        />
      )}

      {toast && <Toast msg={toast.msg} tone={toast.tone} />}
    </>
  );
}
