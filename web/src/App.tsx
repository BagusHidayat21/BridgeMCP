import { useCallback, useMemo, useState } from "react";
import { AlertTriangle, RefreshCw } from "lucide-react";
import { AppModals, type ActiveModal } from "./components/AppModals.tsx";
import { Sidebar } from "./components/Sidebar.tsx";
import { Topbar } from "./components/Topbar.tsx";
import { BTN_SECONDARY } from "./components/ui.tsx";
import { useAllowedOrigins } from "./hooks/useAllowedOrigins.ts";
import { useApprovals } from "./hooks/useApprovals.ts";
import { useAuditFilter } from "./hooks/useAuditFilter.ts";
import { useBackupActions } from "./hooks/useBackupActions.ts";
import { useBearerToken } from "./hooks/useBearerToken.ts";
import { useBridgeRealtime } from "./hooks/useBridgeRealtime.ts";
import { useCustomDomains } from "./hooks/useCustomDomains.ts";
import { useEndpoint } from "./hooks/useEndpoint.ts";
import { useLang } from "./hooks/useLang.ts";
import { useOAuthClients } from "./hooks/useOAuthClients.ts";
import { useOAuthConfig } from "./hooks/useOAuthConfig.ts";
import { useOAuthSessions } from "./hooks/useOAuthSessions.ts";
import { usePlayground } from "./hooks/usePlayground.ts";
import { useServerLifecycle } from "./hooks/useServerLifecycle.ts";
import { useTheme } from "./hooks/useTheme.ts";
import { useToast } from "./hooks/useToast.ts";
import { useToolPolicy } from "./hooks/useToolPolicy.ts";
import { useTrashActions } from "./hooks/useTrashActions.ts";
import { useTunnel } from "./hooks/useTunnel.ts";
import { useVaultData } from "./hooks/useVaultData.ts";
import { useWorkspaces } from "./hooks/useWorkspaces.ts";
import { DICT } from "./i18n.ts";
import { ActivityPage } from "./pages/ActivityPage.tsx";
import { ConnectPage } from "./pages/ConnectPage.tsx";
import { OverviewPage } from "./pages/OverviewPage.tsx";
import { PlaygroundPage } from "./pages/PlaygroundPage.tsx";
import { VaultPage } from "./pages/VaultPage.tsx";
import { WorkspacesPage } from "./pages/WorkspacesPage.tsx";
import type { AuditEntry, NavTab } from "./types.ts";

const EMPTY_AUDIT: AuditEntry[] = [];

export function App() {
  const { state, status } = useBridgeRealtime();
  const { theme, toggleTheme } = useTheme();
  const { lang, toggleLang } = useLang();
  const { toast, showToast } = useToast();

  const [nav, setNav] = useState<NavTab>("overview");
  const [modal, setModal] = useState<ActiveModal>(null);
  const [mobileNavOpen, setMobileNavOpen] = useState(false);

  const t = DICT[lang];
  const latestAuditId = state?.audit?.[0]?.id ?? 0;
  const clearModal = useCallback(() => setModal(null), []);

  const endpoint = useEndpoint({ state, showToast, labels: t });
  const bearerToken = useBearerToken({
    copyText: endpoint.copyText,
    showToast,
    clearModal,
    labels: t,
  });
  const tunnel = useTunnel({ state, showToast, labels: t });
  const domains = useCustomDomains({ showToast, labels: t });
  const origins = useAllowedOrigins({ showToast, labels: t });
  const oauthConfig = useOAuthConfig({
    state,
    activeEndpoint: endpoint.activeEndpoint,
    showToast,
    labels: t,
  });
  const oauthClients = useOAuthClients({ showToast, labels: t });
  const oauthSessions = useOAuthSessions({ showToast, clearModal, labels: t });

  const workspaces = useWorkspaces({ showToast, labels: t });
  const playground = usePlayground();
  const toolPolicy = useToolPolicy({ state, showToast, labels: t });
  const approvals = useApprovals({ state, showToast, labels: t });
  const server = useServerLifecycle({ showToast, clearModal, labels: t });
  const audit = useAuditFilter(state?.audit ?? EMPTY_AUDIT);

  const vaultData = useVaultData({ nav, status, latestAuditId });
  const backupActions = useBackupActions({
    refreshVault: vaultData.refresh,
    showToast,
    clearModal,
    labels: t,
  });
  const handleOverwriteConflict = useCallback(
    (trashId: string) => {
      const match = vaultData.trash.find((item) => item.id === trashId);
      setModal({ type: "overwrite_trash", id: trashId, relPath: match?.relPath });
    },
    [vaultData.trash]
  );

  const trashActions = useTrashActions({
    refreshVault: vaultData.refresh,
    showToast,
    clearModal,
    onOverwriteConflict: handleOverwriteConflict,
    labels: t,
  });

  const tableLabels = useMemo(
    () => ({
      time: t.tableTime,
      event: t.tableEvent,
      method: t.tableMethod,
      status: t.tableStatus,
      detail: t.tableDetail,
      latency: t.tableLatency,
    }),
    [t]
  );

  return (
    <div className="min-h-screen bg-white dark:bg-[#0A0A0A] text-neutral-950 dark:text-neutral-50 flex flex-col lg:flex-row">
      <Sidebar
        nav={nav}
        onNavChange={(next) => {
          setNav(next);
          setMobileNavOpen(false);
        }}
        state={state}
        status={status}
        vaultCount={vaultData.totalCount}
        mobileOpen={mobileNavOpen}
        onCloseMobile={() => setMobileNavOpen(false)}
        readOnlyBusy={toolPolicy.toolPolicyBusy === "readOnly"}
        onToggleReadOnly={() => void toolPolicy.toggleReadOnly()}
        hitlBusy={toolPolicy.hitlBusy}
        onToggleHitl={() => void toolPolicy.toggleHitl()}
        pendingApprovalsCount={approvals.pendingApprovalsCount}
        onSelfTest={() => void server.selfTest()}
        onStopClick={() => setModal("stop")}
        t={t}
      />

      <div className="flex-1 flex flex-col min-w-0 bg-white dark:bg-[#0A0A0A]">
        <Topbar
          endpointSource={endpoint.endpointMeta.source}
          activeEndpoint={endpoint.activeEndpoint}
          isPublic={endpoint.endpointMeta.isPublic}
          copiedEndpoint={endpoint.copiedEndpoint}
          onCopyEndpoint={() => void endpoint.copyEndpoint()}
          onOpenMobileNav={() => setMobileNavOpen(true)}
          state={state}
          status={status}
          lang={lang}
          onToggleLang={toggleLang}
          theme={theme}
          onToggleTheme={toggleTheme}
          readOnlyBusy={toolPolicy.toolPolicyBusy === "readOnly"}
          onToggleReadOnly={() => void toolPolicy.toggleReadOnly()}
          hitlBusy={toolPolicy.hitlBusy}
          onToggleHitl={() => void toolPolicy.toggleHitl()}
          pendingApprovalsCount={approvals.pendingApprovalsCount}
          onSelfTest={() => void server.selfTest()}
          onStopClick={() => setModal("stop")}
          labels={{
            readOnlyOn: t.readOnlyOn,
            readOnlyTitleAttr: t.readOnlyTitleAttr,
            hitlOn: t.hitlOn,
            hitlTitleAttr: t.hitlTitleAttr,
            selfTest: t.selfTest,
            stopServer: t.stopServer,
            themeLight: t.themeLight,
            themeDark: t.themeDark,
          }}
        />

        <main className="flex-1 w-full px-3.5 py-4 sm:px-5 sm:py-5 space-y-5">
          {status === "stopped" && (
            <div className="p-4 rounded-2xl bg-rose-50/70 dark:bg-rose-950/35 border border-rose-200/80 dark:border-rose-900/60 flex flex-col sm:flex-row sm:items-center justify-between gap-3 sm:gap-4">
              <div className="flex items-start gap-3">
                <AlertTriangle className="w-4 h-4 text-rose-600 dark:text-rose-400 mt-0.5 shrink-0" />
                <div>
                  <h2 className="text-[13px] font-semibold text-rose-900 dark:text-rose-200">
                    {t.stopped}
                  </h2>
                  <p className="text-[12px] text-rose-700 dark:text-rose-300/90 mt-0.5">
                    {t.stoppedHint}
                  </p>
                </div>
              </div>
              <button
                type="button"
                onClick={() => window.location.reload()}
                className={`${BTN_SECONDARY} w-full sm:w-auto shrink-0`}
              >
                <RefreshCw className="w-3.5 h-3.5 shrink-0" />
                {t.reconnect}
              </button>
            </div>
          )}

          {nav === "overview" && (
            <OverviewPage
              state={state}
              status={status}
              lang={lang}
              activeEndpoint={endpoint.activeEndpoint}
              endpointSource={endpoint.endpointMeta.source}
              isPublic={endpoint.endpointMeta.isPublic}
              copiedEndpoint={endpoint.copiedEndpoint}
              onCopyEndpoint={() => void endpoint.copyEndpoint()}
              tunnelBusy={tunnel.busy}
              onToggleTunnel={() => void tunnel.toggle()}
              toolPolicyBusy={toolPolicy.toolPolicyBusy}
              onToggleTool={(name, next) => void toolPolicy.toggleTool(name, next)}
              onNavigate={setNav}
              tableLabels={tableLabels}
              t={t}
            />
          )}

          {nav === "connect" && (
            <ConnectPage
              state={state}
              lang={lang}
              endpoint={endpoint}
              bearerToken={bearerToken}
              tunnel={tunnel}
              domains={domains}
              origins={origins}
              oauthConfig={oauthConfig}
              oauthClients={oauthClients}
              oauthSessions={oauthSessions}
              onRotateTokenClick={() => setModal("rotate")}
              onRotateOAuthKeyClick={() => setModal("rotate_oauth_key")}
              showToast={showToast}
              toastConfigCopied={t.toastConfigCopied}
              t={t}
            />
          )}

          {nav === "workspaces" && (
            <WorkspacesPage
              state={state}
              pickerBusy={workspaces.pickerBusy}
              onPickFolder={() => void workspaces.pickFolder()}
              rootInput={workspaces.rootInput}
              onRootInputChange={workspaces.setRootInput}
              onAddRoot={workspaces.addRoot}
              onRemoveRoot={(dir) => void workspaces.removeRoot(dir)}
              t={t}
            />
          )}

          {nav === "vault" && (
            <VaultPage
              tab={vaultData.tab}
              onTabChange={vaultData.setTab}
              backups={vaultData.backups}
              trash={vaultData.trash}
              loading={vaultData.loading}
              busyId={backupActions.busyId ?? trashActions.busyId}
              onRefresh={() => void vaultData.refresh()}
              onPreviewBackup={(id) => void backupActions.previewBackup(id)}
              onRestoreBackup={(id) => void backupActions.restoreBackup(id)}
              onDeleteBackupClick={(id, relPath) =>
                setModal({ type: "delete_backup", id, relPath })
              }
              onRestoreTrash={(id) => void trashActions.restoreTrash(id)}
              onEmptyTrashClick={() => setModal("empty_trash")}
              t={t}
            />
          )}

          {nav === "playground" && (
            <PlaygroundPage
              tool={playground.tool}
              onToolChange={playground.setTool}
              arg={playground.arg}
              onArgChange={playground.setArg}
              output={playground.output}
              meta={playground.meta}
              busy={playground.busy}
              onRun={playground.run}
              t={t}
            />
          )}

          {nav === "activity" && (
            <ActivityPage
              entries={audit.filtered}
              filter={audit.filter}
              onFilterChange={audit.setFilter}
              counts={audit.counts}
              tableLabels={tableLabels}
              t={t}
            />
          )}
        </main>
      </div>

      <AppModals
        backupPreview={backupActions.preview}
        backupBusyId={backupActions.busyId}
        onCloseBackupPreview={backupActions.closePreview}
        onRestoreBackup={(id) => void backupActions.restoreBackup(id)}
        activeApproval={approvals.activeApproval}
        pendingApprovalsCount={approvals.pendingApprovalsCount}
        activeOAuthConsent={approvals.activeOAuthConsent}
        pendingOAuthConsentsCount={approvals.pendingOAuthConsentsCount}
        denyReason={approvals.denyReason}
        onDenyReasonChange={approvals.setDenyReason}
        decisionBusy={approvals.decisionBusy}
        onDecideApproval={(approve) => void approvals.decideToolApproval(approve)}
        oauthConsentBusy={approvals.oauthConsentBusy}
        onDecideOAuthConsent={(approve) => void approvals.decideOAuthConsent(approve)}
        modal={modal}
        onCancelModal={clearModal}
        onConfirmStop={() => void server.stopServer()}
        onConfirmRotateToken={() => void bearerToken.rotateToken()}
        onConfirmRotateOAuthKey={() => void oauthSessions.rotateSigningKey()}
        onConfirmEmptyTrash={() => void trashActions.emptyTrash()}
        onConfirmDeleteBackup={(id) => void backupActions.deleteBackup(id)}
        onConfirmOverwriteTrash={(id) => void trashActions.restoreTrash(id, true)}
        toast={toast}
        t={t}
      />
    </div>
  );
}
