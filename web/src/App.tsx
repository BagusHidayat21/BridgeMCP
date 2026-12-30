import { useCallback, useEffect, useMemo, useState } from "react";
import { AlertTriangle, RefreshCw } from "lucide-react";
import {
  ApprovalModal,
  BackupPreviewModal,
  ConfirmModal,
  OAuthConsentModal,
  Toast,
} from "./components/Modals.tsx";
import { Sidebar } from "./components/Sidebar.tsx";
import { Topbar } from "./components/Topbar.tsx";
import { BTN_SECONDARY } from "./components/ui.tsx";
import {
  postDashboard,
  useBridgeRealtime,
} from "./hooks/useBridgeRealtime.ts";
import { useTheme } from "./hooks/useTheme.ts";
import { DICT } from "./i18n.ts";
import type { OAuthPreset } from "./oauthPresets.ts";
import { ActivityPage, type AuditFilter } from "./pages/ActivityPage.tsx";
import { ConnectPage } from "./pages/ConnectPage.tsx";
import { OverviewPage } from "./pages/OverviewPage.tsx";
import { PlaygroundPage, type PlaygroundTool } from "./pages/PlaygroundPage.tsx";
import { VaultPage } from "./pages/VaultPage.tsx";
import { WorkspacesPage } from "./pages/WorkspacesPage.tsx";
import type {
  AuthMode,
  BackupPreviewData,
  BackupRecord,
  Lang,
  NavTab,
  OAuthProviderMode,
  TrashRecord,
} from "./types.ts";

export function App() {
  const { state, status } = useBridgeRealtime();
  const { theme, toggleTheme } = useTheme();
  const [lang, setLang] = useState<Lang>(
    () => (localStorage.getItem("bridgemcp_lang") as Lang) || "id"
  );
  const [nav, setNav] = useState<NavTab>("overview");
  const [snippetTab, setSnippetTab] = useState<"web" | "json" | "curl">("web");
  const [revealedToken, setRevealedToken] = useState<string | null>(null);
  const [copiedEndpoint, setCopiedEndpoint] = useState(false);
  const [rootInput, setRootInput] = useState("");
  const [tunnelHostInput, setTunnelHostInput] = useState("");
  const [tunnelHostBusy, setTunnelHostBusy] = useState(false);
  const [originInput, setOriginInput] = useState("");
  const [originBusy, setOriginBusy] = useState(false);
  const [tunnelBusy, setTunnelBusy] = useState(false);
  const [pickerBusy, setPickerBusy] = useState(false);
  const [pgTool, setPgTool] = useState<PlaygroundTool>("list_files");
  const [pgArg, setPgArg] = useState(".");
  const [pgOutput, setPgOutput] = useState("");
  const [pgMeta, setPgMeta] = useState("");
  const [pgBusy, setPgBusy] = useState(false);
  const [auditFilter, setAuditFilter] = useState<AuditFilter>("all");
  const [toast, setToast] = useState<{ msg: string; tone?: "ok" | "err" } | null>(null);
  const [modal, setModal] = useState<
    | null
    | "stop"
    | "rotate"
    | "rotate_oauth_key"
    | "empty_trash"
    | { type: "delete_backup"; id: string; relPath: string }
  >(null);
  const [oauthMode, setOauthMode] = useState<AuthMode>("bearer");
  const [oauthProvider, setOauthProvider] = useState<OAuthProviderMode>("builtin");
  const [oauthAllowDcr, setOauthAllowDcr] = useState(true);
  const [oauthAccessTtl, setOauthAccessTtl] = useState(3600);
  const [oauthRefreshTtl, setOauthRefreshTtl] = useState(2592000);
  const [oauthOwnerSecret, setOauthOwnerSecret] = useState("");
  const [oauthIssuer, setOauthIssuer] = useState("");
  const [oauthJwksUri, setOauthJwksUri] = useState("");
  const [oauthAudience, setOauthAudience] = useState("");
  const [oauthResourceUrl, setOauthResourceUrl] = useState("");
  const [oauthScopes, setOauthScopes] = useState("");
  const [oauthBusy, setOauthBusy] = useState(false);
  const [oauthConsentBusy, setOauthConsentBusy] = useState(false);
  const [newClientCreds, setNewClientCreds] = useState<{
    clientId: string;
    clientSecret: string;
  } | null>(null);
  const [hitlBusy, setHitlBusy] = useState(false);
  const [toolPolicyBusy, setToolPolicyBusy] = useState<string | null>(null);
  const [vaultTab, setVaultTab] = useState<"backups" | "trash">("backups");
  const [vaultBackups, setVaultBackups] = useState<BackupRecord[]>([]);
  const [vaultTrash, setVaultTrash] = useState<TrashRecord[]>([]);
  const [vaultLoading, setVaultLoading] = useState(false);
  const [vaultBusyId, setVaultBusyId] = useState<string | null>(null);
  const [backupPreview, setBackupPreview] = useState<BackupPreviewData | null>(null);
  const [decisionBusy, setDecisionBusy] = useState(false);
  const [denyReason, setDenyReason] = useState("");
  const [nowMs, setNowMs] = useState(() => Date.now());
  const [mobileNavOpen, setMobileNavOpen] = useState(false);

  const pendingApprovals = state?.approvals?.pending ?? [];
  const activeApproval = pendingApprovals[0] ?? null;
  const pendingOAuthConsents = state?.oauth?.builtin?.pendingAuthorizations ?? [];
  const activeOAuthConsent = pendingOAuthConsents[0] ?? null;
  const t = DICT[lang];

  useEffect(() => {
    const totalPending = pendingApprovals.length + pendingOAuthConsents.length;
    if (totalPending === 0) {
      document.title = "BridgeMCP | Local MCP Console";
      return;
    }
    document.title = `(${totalPending}) Approval Pending | BridgeMCP`;
    setNowMs(Date.now());
    const id = window.setInterval(() => setNowMs(Date.now()), 500);
    return () => window.clearInterval(id);
  }, [pendingApprovals.length, pendingOAuthConsents.length]);

  const oauthKey = state
    ? `${state.oauth.mode}|${state.oauth.provider}|${state.oauth.allowDynamicRegistration}|${state.oauth.accessTokenTtlSec}|${state.oauth.refreshTokenTtlSec}|${state.oauth.issuer}|${state.oauth.jwksUri}|${state.oauth.audience}|${state.oauth.resourceUrl}|${state.oauth.requiredScopes.join(",")}`
    : "";

  useEffect(() => {
    if (!state?.oauth) return;
    setOauthMode(state.oauth.mode);
    setOauthProvider(state.oauth.provider ?? "builtin");
    setOauthAllowDcr(state.oauth.allowDynamicRegistration ?? true);
    setOauthAccessTtl(state.oauth.accessTokenTtlSec || 3600);
    setOauthRefreshTtl(state.oauth.refreshTokenTtlSec || 2592000);
    setOauthIssuer(state.oauth.issuer);
    setOauthJwksUri(state.oauth.jwksUri);
    setOauthAudience(state.oauth.audience);
    setOauthResourceUrl(state.oauth.resourceUrl);
    setOauthScopes(state.oauth.requiredScopes.join(", "));
  }, [oauthKey]);

  const showToast = (msg: string, tone: "ok" | "err" = "ok") => {
    setToast({ msg, tone });
    window.setTimeout(() => setToast(null), 2600);
  };

  const toggleLang = () => {
    const next: Lang = lang === "id" ? "en" : "id";
    setLang(next);
    localStorage.setItem("bridgemcp_lang", next);
  };

  const endpointMeta = useMemo(() => {
    if (!state) return { url: "—", source: t.sourceLocalhost, isPublic: false };
    if (state.tunnel.publicUrl) {
      return {
        url: `${state.tunnel.publicUrl}/mcp`,
        source: t.sourceQuickTunnel,
        isPublic: true,
      };
    }
    if (state.tunnelHosts.length > 0) {
      return {
        url: `https://${state.tunnelHosts[0]}/mcp`,
        source: t.sourceCustomDomain,
        isPublic: true,
      };
    }
    return { url: state.endpoint, source: t.sourceLocalhost, isPublic: false };
  }, [state, t]);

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

  const activeEndpoint = endpointMeta.url;

  const buildSnippet = (tok: string): string => {
    if (snippetTab === "web") {
      if (state?.oauth.mode === "oauth" && state.oauth.provider === "builtin") {
        return `MCP Server URL:\n${activeEndpoint}\n\nAuth:\nOAuth 2.1 (Auto-Discovery via RFC 9728 / RFC 8414 — no Bearer header needed)`;
      }
      return `MCP Server URL:\n${activeEndpoint}\n\nHTTP Header:\nAuthorization: Bearer ${tok}`;
    }
    if (snippetTab === "json") {
      return JSON.stringify(
        {
          mcpServers: {
            bridgemcp: {
              url: activeEndpoint,
              headers: { Authorization: `Bearer ${tok}` },
            },
          },
        },
        null,
        2
      );
    }
    const payload = JSON.stringify({
      jsonrpc: "2.0",
      id: 1,
      method: "tools/list",
      params: {},
    });
    return [
      `curl -X POST "${activeEndpoint}" \\`,
      `  -H "Authorization: Bearer ${tok}" \\`,
      `  -H "Content-Type: application/json" \\`,
      `  -H "Accept: application/json, text/event-stream" \\`,
      `  -d '${payload}'`,
    ].join("\n");
  };

  const fetchRawToken = async (): Promise<string> => {
    if (revealedToken) return revealedToken;
    const data = await postDashboard<{ token: string }>("/api/dashboard/token/reveal");
    return data.token;
  };

  const copyText = async (value: string, label?: string) => {
    await navigator.clipboard.writeText(value);
    showToast(label ?? t.toastCopied);
  };

  const handleCopyEndpoint = async () => {
    await copyText(activeEndpoint, t.toastEndpointCopied);
    setCopiedEndpoint(true);
    window.setTimeout(() => setCopiedEndpoint(false), 1800);
  };

  const handleRevealToken = async () => {
    if (revealedToken) {
      setRevealedToken(null);
      return;
    }
    try {
      setRevealedToken(await fetchRawToken());
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    }
  };

  const handleCopyToken = async () => {
    try {
      const tok = await fetchRawToken();
      await copyText(tok, t.toastTokenCopied);
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    }
  };

  const handleCopySnippet = async () => {
    try {
      const tok = await fetchRawToken();
      await copyText(buildSnippet(tok), t.toastConfigCopied);
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    }
  };

  const handleRotateToken = async () => {
    setModal(null);
    try {
      const data = await postDashboard<{ token: string }>("/api/dashboard/token/rotate");
      setRevealedToken(data.token);
      showToast(t.toastTokenRotated);
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    }
  };

  const handleSaveOAuth = async (e: React.FormEvent) => {
    e.preventDefault();
    setOauthBusy(true);
    try {
      const payload: Record<string, unknown> = {
        mode: oauthMode,
        provider: oauthProvider,
        allowDynamicRegistration: oauthAllowDcr,
        accessTokenTtlSec: oauthAccessTtl,
        refreshTokenTtlSec: oauthRefreshTtl,
        issuer: oauthIssuer,
        jwksUri: oauthJwksUri,
        audience: oauthAudience,
        resourceUrl: oauthResourceUrl,
        requiredScopes: oauthScopes,
      };
      if (oauthOwnerSecret.trim() !== "") {
        payload.ownerSecret = oauthOwnerSecret.trim();
      }
      await postDashboard("/api/dashboard/auth/oauth", payload);
      setOauthOwnerSecret("");
      showToast(t.toastSaved);
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    } finally {
      setOauthBusy(false);
    }
  };

  const handleCreateOAuthClient = async (
    clientName: string,
    redirectUri: string,
    confidential: boolean
  ) => {
    try {
      const res = await postDashboard<{
        client: { clientId: string };
        clientSecret: string;
      }>("/api/dashboard/oauth/clients/create", {
        clientName,
        redirectUris: [redirectUri],
        confidential,
      });
      setNewClientCreds({
        clientId: res.client.clientId,
        clientSecret: res.clientSecret || "",
      });
      showToast(t.oauthToastClientCreated);
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    }
  };

  const handleDeleteOAuthClient = async (clientId: string) => {
    try {
      await postDashboard("/api/dashboard/oauth/clients/delete", { clientId });
      showToast(t.oauthToastClientDeleted);
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    }
  };

  const handleRevokeOAuthSession = async (familyId: string) => {
    try {
      await postDashboard("/api/dashboard/oauth/tokens/revoke", { familyId });
      showToast(t.oauthToastSessionRevoked);
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    }
  };

  const handleRevokeAllOAuthSessions = async () => {
    try {
      await postDashboard("/api/dashboard/oauth/tokens/revoke", { all: true });
      showToast(t.oauthToastAllRevoked);
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    }
  };

  const handleRotateOAuthKey = async () => {
    setModal(null);
    try {
      await postDashboard("/api/dashboard/oauth/keys/rotate");
      showToast(t.oauthToastKeyRotated);
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    }
  };

  const handleOAuthConsentDecision = async (approve: boolean) => {
    if (!activeOAuthConsent) return;
    setOauthConsentBusy(true);
    try {
      await postDashboard("/api/dashboard/oauth/authorize/decide", {
        id: activeOAuthConsent.id,
        approve,
      });
      showToast(
        approve ? t.oauthConsentApprove : t.oauthConsentDeny,
        approve ? "ok" : "err"
      );
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    } finally {
      setOauthConsentBusy(false);
    }
  };

  const applyOAuthPreset = (preset: OAuthPreset) => {
    if (oauthMode === "bearer") setOauthMode("oauth");
    setOauthProvider("external");
    setOauthIssuer(preset.issuer);
    setOauthJwksUri(preset.jwksUri);
    setOauthAudience(preset.audience(activeEndpoint));
    setOauthScopes(preset.scopes);
    setOauthResourceUrl(activeEndpoint !== "—" ? activeEndpoint : "");
    showToast(t.oauthPresetApplied);
  };

  const handleTunnelToggle = async () => {
    if (!state) return;
    setTunnelBusy(true);
    try {
      if (state.tunnel.running) {
        await postDashboard("/api/dashboard/tunnel/stop");
        showToast(t.toastTunnelStopped);
      } else {
        const res = await postDashboard<{ tunnel: { publicUrl: string } }>(
          "/api/dashboard/tunnel/start"
        );
        showToast(`${t.toastTunnelStarted}: ${res.tunnel.publicUrl}`);
      }
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    } finally {
      setTunnelBusy(false);
    }
  };

  const handleAddTunnelHost = async (e: React.FormEvent) => {
    e.preventDefault();
    const trimmed = tunnelHostInput.trim();
    if (!trimmed) return;
    setTunnelHostBusy(true);
    try {
      await postDashboard("/api/dashboard/tunnel-hosts/add", { host: trimmed });
      setTunnelHostInput("");
      showToast(`${t.toastDomainAdded}: ${trimmed}`);
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    } finally {
      setTunnelHostBusy(false);
    }
  };

  const handleRemoveTunnelHost = async (host: string) => {
    try {
      await postDashboard("/api/dashboard/tunnel-hosts/remove", { host });
      showToast(t.toastDomainRemoved);
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    }
  };

  const handleAddOrigin = async (e: React.FormEvent) => {
    e.preventDefault();
    const trimmed = originInput.trim();
    if (!trimmed) return;
    setOriginBusy(true);
    try {
      await postDashboard("/api/dashboard/origins/add", { origin: trimmed });
      setOriginInput("");
      showToast(t.toastOriginAdded);
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    } finally {
      setOriginBusy(false);
    }
  };

  const handleRemoveOrigin = async (origin: string) => {
    try {
      await postDashboard("/api/dashboard/origins/remove", { origin });
      showToast(t.toastOriginRemoved);
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    }
  };

  const handlePickFolder = async () => {
    setPickerBusy(true);
    try {
      const res = await postDashboard<{ cancelled?: boolean; added?: string }>(
        "/api/dashboard/roots/pick"
      );
      if (!res.cancelled && res.added) {
        showToast(`${t.toastFolderAdded}: ${res.added}`);
      }
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    } finally {
      setPickerBusy(false);
    }
  };

  const handleAddRoot = async (e: React.FormEvent) => {
    e.preventDefault();
    const trimmed = rootInput.trim();
    if (!trimmed) return;
    try {
      await postDashboard("/api/dashboard/roots/add", { path: trimmed });
      setRootInput("");
      showToast(t.toastWorkspaceAdded);
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    }
  };

  const handleRemoveRoot = async (dir: string) => {
    try {
      await postDashboard("/api/dashboard/roots/remove", { path: dir });
      showToast(t.toastWorkspaceRemoved);
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    }
  };

  const handleToggleHitl = async () => {
    if (!state) return;
    setHitlBusy(true);
    try {
      const next = !state.approvals.enabled;
      await postDashboard("/api/dashboard/approvals/toggle", { enabled: next });
      showToast(next ? t.toastHitlOn : t.toastHitlOff);
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    } finally {
      setHitlBusy(false);
    }
  };

  const handleToggleReadOnly = async () => {
    if (!state) return;
    setToolPolicyBusy("readOnly");
    try {
      const next = !state.toolPolicy.readOnly;
      await postDashboard("/api/dashboard/tools/policy", { readOnly: next });
      showToast(next ? t.toastReadOnlyOn : t.toastReadOnlyOff);
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    } finally {
      setToolPolicyBusy(null);
    }
  };

  const handleToggleTool = async (toolName: string, nextEnabled: boolean) => {
    setToolPolicyBusy(toolName);
    try {
      await postDashboard("/api/dashboard/tools/policy", {
        tool: toolName,
        enabled: nextEnabled,
      });
      showToast(
        `${toolName}: ${nextEnabled ? t.statusActive : t.statusInactive}`
      );
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    } finally {
      setToolPolicyBusy(null);
    }
  };

  const handleApprovalDecision = async (approve: boolean) => {
    if (!activeApproval) return;
    setDecisionBusy(true);
    try {
      await postDashboard("/api/dashboard/approvals/decide", {
        id: activeApproval.id,
        approve,
        reason: approve ? undefined : denyReason,
      });
      setDenyReason("");
      showToast(approve ? t.hitlApprove : t.hitlDeny, approve ? "ok" : "err");
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    } finally {
      setDecisionBusy(false);
    }
  };

  const handleRunPlayground = async (e: React.FormEvent) => {
    e.preventDefault();
    setPgBusy(true);
    try {
      const res = await postDashboard<{ output: string; durationMs: number }>(
        "/api/dashboard/playground",
        { tool: pgTool, arg: pgArg }
      );
      setPgOutput(res.output);
      setPgMeta(`${pgTool} · ${res.durationMs} ms`);
    } catch (err) {
      setPgOutput(err instanceof Error ? err.message : "Error");
      setPgMeta(`${pgTool} · error`);
    } finally {
      setPgBusy(false);
    }
  };

  const handleSelfTest = async () => {
    try {
      const res = await postDashboard<{ toolsCount: number; durationMs: number }>(
        "/api/dashboard/ping"
      );
      showToast(
        `${t.toastSelfTestOk} · ${res.toolsCount} ${t.tableTool.toLowerCase()} · ${res.durationMs} ms`
      );
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    }
  };

  const handleStopServer = async () => {
    setModal(null);
    try {
      await postDashboard("/api/dashboard/shutdown");
      showToast(t.stopped);
    } catch {
      showToast(t.stopped);
    }
  };

  const latestAuditId = state?.audit?.[0]?.id ?? 0;

  const loadVault = useCallback(async () => {
    setVaultLoading(true);
    try {
      const res = await fetch("/api/dashboard/vault", { cache: "no-store" });
      if (!res.ok) return;
      const data = (await res.json()) as {
        backups?: BackupRecord[];
        trash?: TrashRecord[];
      };
      setVaultBackups(data.backups ?? []);
      setVaultTrash(data.trash ?? []);
    } finally {
      setVaultLoading(false);
    }
  }, []);

  useEffect(() => {
    if (nav === "vault" && status === "live") void loadVault();
  }, [nav, status, latestAuditId, loadVault]);

  const handlePreviewBackup = async (backupId: string) => {
    setVaultBusyId(backupId);
    try {
      const res = await fetch(
        `/api/dashboard/backups/preview?id=${encodeURIComponent(backupId)}`,
        { cache: "no-store" }
      );
      const data = (await res.json()) as BackupPreviewData & { error?: string };
      if (!res.ok) throw new Error(data.error || "Error");
      setBackupPreview(data);
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    } finally {
      setVaultBusyId(null);
    }
  };

  const handleRestoreBackup = async (backupId: string) => {
    setVaultBusyId(backupId);
    try {
      await postDashboard("/api/dashboard/backups/restore", { id: backupId });
      setBackupPreview(null);
      showToast(t.toastBackupRestored);
      await loadVault();
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    } finally {
      setVaultBusyId(null);
    }
  };

  const handleDeleteBackup = async (backupId: string) => {
    setModal(null);
    setVaultBusyId(backupId);
    try {
      await postDashboard("/api/dashboard/backups/delete", { id: backupId });
      if (backupPreview?.record.id === backupId) setBackupPreview(null);
      showToast(t.toastBackupDeleted);
      await loadVault();
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    } finally {
      setVaultBusyId(null);
    }
  };

  const handleRestoreTrash = async (trashId: string, overwrite = false) => {
    setVaultBusyId(trashId);
    try {
      await postDashboard("/api/dashboard/trash/restore", { id: trashId, overwrite });
      showToast(t.toastTrashRestored);
      await loadVault();
    } catch (err) {
      const msg = err instanceof Error ? err.message : "Error";
      if (!overwrite && msg.includes("already exists")) {
        if (window.confirm(t.confirmOverwriteTrash)) {
          setVaultBusyId(null);
          await handleRestoreTrash(trashId, true);
          return;
        }
      } else {
        showToast(msg, "err");
      }
    } finally {
      setVaultBusyId(null);
    }
  };

  const handleEmptyTrash = async () => {
    setModal(null);
    setVaultBusyId("__empty_trash__");
    try {
      await postDashboard("/api/dashboard/trash/empty", {});
      showToast(t.toastTrashEmptied);
      await loadVault();
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Error", "err");
    } finally {
      setVaultBusyId(null);
    }
  };

  const auditCounts = useMemo(() => {
    const list = state?.audit ?? [];
    return {
      all: list.length,
      mcp: list.filter((a) => a.event === "mcp_request").length,
      blocked: list.filter((a) => a.status === 401 || a.status === 403).length,
      system: list.filter(
        (a) => a.event !== "mcp_request" && a.status !== 401 && a.status !== 403
      ).length,
    };
  }, [state?.audit]);

  const filteredAudit = useMemo(() => {
    const list = state?.audit ?? [];
    if (auditFilter === "all") return list;
    if (auditFilter === "mcp") return list.filter((a) => a.event === "mcp_request");
    if (auditFilter === "blocked") {
      return list.filter((a) => a.status === 401 || a.status === 403);
    }
    return list.filter(
      (a) => a.event !== "mcp_request" && a.status !== 401 && a.status !== 403
    );
  }, [state?.audit, auditFilter]);

  const metadataUrl = useMemo(() => {
    if (!state) return "—";
    const origin =
      state.tunnel.publicUrl ??
      (state.tunnelHosts.length > 0
        ? `https://${state.tunnelHosts[0]}`
        : state.baseUrl);
    return `${origin}/.well-known/oauth-protected-resource`;
  }, [state]);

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
        vaultCount={vaultBackups.length + vaultTrash.length}
        mobileOpen={mobileNavOpen}
        onCloseMobile={() => setMobileNavOpen(false)}
        readOnlyBusy={toolPolicyBusy === "readOnly"}
        onToggleReadOnly={() => void handleToggleReadOnly()}
        hitlBusy={hitlBusy}
        onToggleHitl={() => void handleToggleHitl()}
        pendingApprovalsCount={pendingApprovals.length}
        onSelfTest={() => void handleSelfTest()}
        onStopClick={() => setModal("stop")}
        t={t}
      />

      <div className="flex-1 flex flex-col min-w-0 bg-white dark:bg-[#0A0A0A]">
        <Topbar
          endpointSource={endpointMeta.source}
          activeEndpoint={activeEndpoint}
          isPublic={endpointMeta.isPublic}
          copiedEndpoint={copiedEndpoint}
          onCopyEndpoint={() => void handleCopyEndpoint()}
          onOpenMobileNav={() => setMobileNavOpen(true)}
          state={state}
          status={status}
          lang={lang}
          onToggleLang={toggleLang}
          theme={theme}
          onToggleTheme={toggleTheme}
          readOnlyBusy={toolPolicyBusy === "readOnly"}
          onToggleReadOnly={() => void handleToggleReadOnly()}
          hitlBusy={hitlBusy}
          onToggleHitl={() => void handleToggleHitl()}
          pendingApprovalsCount={pendingApprovals.length}
          onSelfTest={() => void handleSelfTest()}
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
              activeEndpoint={activeEndpoint}
              endpointSource={endpointMeta.source}
              isPublic={endpointMeta.isPublic}
              copiedEndpoint={copiedEndpoint}
              onCopyEndpoint={() => void handleCopyEndpoint()}
              tunnelBusy={tunnelBusy}
              onToggleTunnel={() => void handleTunnelToggle()}
              toolPolicyBusy={toolPolicyBusy}
              onToggleTool={(name, next) => void handleToggleTool(name, next)}
              onNavigate={setNav}
              tableLabels={tableLabels}
              t={t}
            />
          )}

          {nav === "connect" && (
            <ConnectPage
              state={state}
              lang={lang}
              activeEndpoint={activeEndpoint}
              metadataUrl={metadataUrl}
              revealedToken={revealedToken}
              onRevealToken={() => void handleRevealToken()}
              onCopyToken={() => void handleCopyToken()}
              onRotateClick={() => setModal("rotate")}
              snippetTab={snippetTab}
              onSnippetTabChange={setSnippetTab}
              snippetText={buildSnippet(revealedToken ?? state?.maskedToken ?? "<TOKEN>")}
              onCopySnippet={() => void handleCopySnippet()}
              tunnelBusy={tunnelBusy}
              onToggleTunnel={() => void handleTunnelToggle()}
              tunnelHostInput={tunnelHostInput}
              onTunnelHostInputChange={setTunnelHostInput}
              tunnelHostBusy={tunnelHostBusy}
              onAddTunnelHost={handleAddTunnelHost}
              onRemoveTunnelHost={(host) => void handleRemoveTunnelHost(host)}
              originInput={originInput}
              onOriginInputChange={setOriginInput}
              originBusy={originBusy}
              onAddOrigin={handleAddOrigin}
              onRemoveOrigin={(origin) => void handleRemoveOrigin(origin)}
              oauthMode={oauthMode}
              onOauthModeChange={setOauthMode}
              oauthProvider={oauthProvider}
              onOauthProviderChange={setOauthProvider}
              oauthAllowDcr={oauthAllowDcr}
              onOauthAllowDcrChange={setOauthAllowDcr}
              oauthAccessTtl={oauthAccessTtl}
              onOauthAccessTtlChange={setOauthAccessTtl}
              oauthRefreshTtl={oauthRefreshTtl}
              onOauthRefreshTtlChange={setOauthRefreshTtl}
              oauthOwnerSecret={oauthOwnerSecret}
              onOauthOwnerSecretChange={setOauthOwnerSecret}
              oauthIssuer={oauthIssuer}
              onOauthIssuerChange={setOauthIssuer}
              oauthJwksUri={oauthJwksUri}
              onOauthJwksUriChange={setOauthJwksUri}
              oauthAudience={oauthAudience}
              onOauthAudienceChange={setOauthAudience}
              oauthResourceUrl={oauthResourceUrl}
              onOauthResourceUrlChange={setOauthResourceUrl}
              oauthScopes={oauthScopes}
              onOauthScopesChange={setOauthScopes}
              oauthBusy={oauthBusy}
              onSaveOAuth={handleSaveOAuth}
              onCreateOAuthClient={handleCreateOAuthClient}
              onDeleteOAuthClient={(id) => void handleDeleteOAuthClient(id)}
              onRevokeOAuthSession={(famId) => void handleRevokeOAuthSession(famId)}
              onRevokeAllOAuthSessions={() => void handleRevokeAllOAuthSessions()}
              onRotateOAuthKeyClick={() => setModal("rotate_oauth_key")}
              newClientCreds={newClientCreds}
              onDismissNewClientCreds={() => setNewClientCreds(null)}
              onApplyPreset={applyOAuthPreset}
              onCopyText={(val, label) => void copyText(val, label)}
              t={t}
            />
          )}

          {nav === "workspaces" && (
            <WorkspacesPage
              state={state}
              pickerBusy={pickerBusy}
              onPickFolder={() => void handlePickFolder()}
              rootInput={rootInput}
              onRootInputChange={setRootInput}
              onAddRoot={handleAddRoot}
              onRemoveRoot={(dir) => void handleRemoveRoot(dir)}
              t={t}
            />
          )}

          {nav === "vault" && (
            <VaultPage
              tab={vaultTab}
              onTabChange={setVaultTab}
              backups={vaultBackups}
              trash={vaultTrash}
              loading={vaultLoading}
              busyId={vaultBusyId}
              onRefresh={() => void loadVault()}
              onPreviewBackup={(id) => void handlePreviewBackup(id)}
              onRestoreBackup={(id) => void handleRestoreBackup(id)}
              onDeleteBackupClick={(id, relPath) =>
                setModal({ type: "delete_backup", id, relPath })
              }
              onRestoreTrash={(id) => void handleRestoreTrash(id)}
              onEmptyTrashClick={() => setModal("empty_trash")}
              t={t}
            />
          )}

          {nav === "playground" && (
            <PlaygroundPage
              tool={pgTool}
              onToolChange={setPgTool}
              arg={pgArg}
              onArgChange={setPgArg}
              output={pgOutput}
              meta={pgMeta}
              busy={pgBusy}
              onRun={handleRunPlayground}
              t={t}
            />
          )}

          {nav === "activity" && (
            <ActivityPage
              entries={filteredAudit}
              filter={auditFilter}
              onFilterChange={setAuditFilter}
              counts={auditCounts}
              tableLabels={tableLabels}
              t={t}
            />
          )}
        </main>
      </div>

      {backupPreview && (
        <BackupPreviewModal
          preview={backupPreview}
          busy={vaultBusyId === backupPreview.record.id}
          onClose={() => setBackupPreview(null)}
          onRestore={(id) => void handleRestoreBackup(id)}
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
          queueCount={pendingApprovals.length}
          nowMs={nowMs}
          reason={denyReason}
          onReasonChange={setDenyReason}
          busy={decisionBusy}
          onApprove={() => void handleApprovalDecision(true)}
          onDeny={() => void handleApprovalDecision(false)}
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
          queueCount={pendingOAuthConsents.length}
          nowMs={nowMs}
          busy={oauthConsentBusy}
          onApprove={() => void handleOAuthConsentDecision(true)}
          onDeny={() => void handleOAuthConsentDecision(false)}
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
          onCancel={() => setModal(null)}
          onConfirm={() => {
            if (modal === "stop") void handleStopServer();
            else if (modal === "rotate") void handleRotateToken();
            else if (modal === "rotate_oauth_key") void handleRotateOAuthKey();
            else if (modal === "empty_trash") void handleEmptyTrash();
            else void handleDeleteBackup(modal.id);
          }}
        />
      )}

      {toast && <Toast msg={toast.msg} tone={toast.tone} />}
    </div>
  );
}
