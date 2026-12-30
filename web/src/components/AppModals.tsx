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
  | { type: "delete_backup"; id: string; relPath: string }
  | { type: "overwrite_trash"; id: string; relPath?: string };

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
  confirmOverwriteTrashTitle: string;
  confirmOverwriteTrash: string;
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
  onConfirmOverwriteTrash,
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
  onConfirmOverwriteTrash: (id: string) => void;
  toast: ToastMessage | null;
  t: AppModalsLabels;
}) {
  const modalCopy =
    modal === "stop"
      ? { title: t.confirmStopTitle, description: t.confirmStopDesc }
      : modal === "rotate"
        ? { title: t.confirmRotateTitle, description: t.confirmRotateDesc }
        : modal === "rotate_oauth_key"
          ? { title: t.oauthConfirmRotateKeyTitle, description: t.oauthConfirmRotateKeyDesc }
          : modal === "empty_trash"
            ? { title: t.confirmEmptyTrashTitle, description: t.confirmEmptyTrashDesc }
            : modal && modal.type === "overwrite_trash"
              ? {
                  title: t.confirmOverwriteTrashTitle,
                  description: t.confirmOverwriteTrash,
                  detail: modal.relPath,
                }
              : modal
                ? {
                    title: t.confirmDeleteBackupTitle,
                    description: t.confirmDeleteBackupDesc,
                    detail: modal.relPath,
                  }
                : null;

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

      {modal && modalCopy && (
        <ConfirmModal
          title={modalCopy.title}
          description={modalCopy.description}
          detail={modalCopy.detail}
          cancelLabel={t.cancel}
          confirmLabel={t.confirm}
          onCancel={onCancelModal}
          onConfirm={() => {
            if (modal === "stop") onConfirmStop();
            else if (modal === "rotate") onConfirmRotateToken();
            else if (modal === "rotate_oauth_key") onConfirmRotateOAuthKey();
            else if (modal === "empty_trash") onConfirmEmptyTrash();
            else if (modal.type === "overwrite_trash") onConfirmOverwriteTrash(modal.id);
            else onConfirmDeleteBackup(modal.id);
          }}
        />
      )}

      {toast && <Toast msg={toast.msg} tone={toast.tone} />}
    </>
  );
}
