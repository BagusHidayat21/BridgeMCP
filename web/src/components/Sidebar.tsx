import { useEffect } from "react";
import {
  Activity,
  ArchiveRestore,
  FolderOpen,
  LayoutDashboard,
  Link2,
  Lock,
  Power,
  ShieldAlert,
  ShieldCheck,
  Terminal,
  X,
  Zap,
} from "lucide-react";
import type { ConnectionStatus } from "../hooks/useBridgeRealtime.ts";
import type { BridgeState, NavTab } from "../types.ts";
import { BTN_GHOST_DANGER_SM, BTN_SECONDARY_SM, Switch } from "./ui.tsx";

export interface SidebarLabels {
  groupConsole: string;
  groupOps: string;
  navOverview: string;
  navConnect: string;
  navWorkspaces: string;
  navVault: string;
  navPlayground: string;
  navActivity: string;
  liveSse: string;
  reconnecting: string;
  stopped: string;
  loopbackLabel: string;
  authLabel: string;
  controlsLabel: string;
  readOnlyOn: string;
  hitlOn: string;
  selfTest: string;
  stopServer: string;
}

export function BrandMark({ size = 28 }: { size?: number }) {
  const iconSize = Math.round(size * 0.64);
  return (
    <div
      style={{ width: size, height: size }}
      className="rounded-lg bg-orange-600 dark:bg-orange-500 grid place-items-center shrink-0"
    >
      <svg width={iconSize} height={iconSize} viewBox="0 0 100 100" fill="none" aria-hidden="true">
        <rect x="22" y="45.5" width="56" height="9" rx="4.5" fill="#FFFFFF" />
        <circle cx="22" cy="22" r="9.25" fill="#FFFFFF" />
        <circle cx="50" cy="22" r="9.25" fill="#FFFFFF" fillOpacity="0.34" />
        <circle cx="78" cy="22" r="9.25" fill="#FFFFFF" />
        <circle cx="22" cy="50" r="9.25" fill="#FFFFFF" />
        <circle cx="50" cy="50" r="9.25" fill="#FFFFFF" />
        <circle cx="78" cy="50" r="9.25" fill="#FFFFFF" />
        <circle cx="22" cy="78" r="9.25" fill="#FFFFFF" />
        <circle cx="50" cy="78" r="9.25" fill="#FFFFFF" fillOpacity="0.34" />
        <circle cx="78" cy="78" r="9.25" fill="#FFFFFF" />
      </svg>
    </div>
  );
}

export function Sidebar({
  nav,
  onNavChange,
  state,
  status,
  vaultCount,
  mobileOpen,
  onCloseMobile,
  readOnlyBusy,
  onToggleReadOnly,
  hitlBusy,
  onToggleHitl,
  pendingApprovalsCount,
  onSelfTest,
  onStopClick,
  t,
}: {
  nav: NavTab;
  onNavChange: (next: NavTab) => void;
  state: BridgeState | null;
  status: ConnectionStatus;
  vaultCount: number;
  mobileOpen: boolean;
  onCloseMobile: () => void;
  readOnlyBusy: boolean;
  onToggleReadOnly: () => void;
  hitlBusy: boolean;
  onToggleHitl: () => void;
  pendingApprovalsCount: number;
  onSelfTest: () => void;
  onStopClick: () => void;
  t: SidebarLabels;
}) {
  useEffect(() => {
    if (!mobileOpen) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") onCloseMobile();
    };
    document.addEventListener("keydown", onKeyDown);
    return () => document.removeEventListener("keydown", onKeyDown);
  }, [mobileOpen, onCloseMobile]);

  const navGroups: Array<{
    label: string;
    items: Array<{
      id: NavTab;
      label: string;
      icon: typeof LayoutDashboard;
      badge?: number;
    }>;
  }> = [
    {
      label: t.groupConsole,
      items: [
        { id: "overview", label: t.navOverview, icon: LayoutDashboard },
        { id: "connect", label: t.navConnect, icon: Link2 },
        {
          id: "workspaces",
          label: t.navWorkspaces,
          icon: FolderOpen,
          badge: state?.workspaceRoots.length,
        },
      ],
    },
    {
      label: t.groupOps,
      items: [
        {
          id: "vault",
          label: t.navVault,
          icon: ArchiveRestore,
          badge: vaultCount || undefined,
        },
        { id: "playground", label: t.navPlayground, icon: Terminal },
        {
          id: "activity",
          label: t.navActivity,
          icon: Activity,
          badge: state?.audit.length,
        },
      ],
    },
  ];

  const renderBrand = (showClose = false) => (
    <div className="h-14 px-4 flex items-center justify-between gap-2 border-b border-neutral-200 dark:border-neutral-800 shrink-0">
      <div className="flex items-center gap-2.5 min-w-0">
        <BrandMark size={28} />
        <div className="flex items-baseline gap-1.5 min-w-0">
          <span className="font-semibold text-[14px] tracking-[-0.02em] text-neutral-900 dark:text-neutral-50">
            BridgeMCP
          </span>
          {state?.version && (
            <span className="text-[11px] font-mono text-neutral-400 dark:text-neutral-500">
              v{state.version}
            </span>
          )}
        </div>
      </div>
      {showClose && (
        <button
          type="button"
          onClick={onCloseMobile}
          aria-label="Close menu"
          className="w-9 h-9 rounded-lg border border-neutral-200 dark:border-neutral-800 grid place-items-center text-neutral-500 hover:text-neutral-900 dark:text-neutral-400 dark:hover:text-neutral-100 hover:bg-neutral-50 dark:hover:bg-neutral-900 transition cursor-pointer shrink-0"
        >
          <X className="w-4 h-4" />
        </button>
      )}
    </div>
  );

  const renderNavGroups = () => (
    <div className="space-y-5">
      {navGroups.map((group) => (
        <div key={group.label} className="space-y-1">
          <div className="px-3 pb-1 text-[11px] font-medium uppercase tracking-wider text-neutral-400 dark:text-neutral-500">
            {group.label}
          </div>
          {group.items.map((item) => {
            const Icon = item.icon;
            const active = nav === item.id;
            return (
              <button
                key={item.id}
                type="button"
                onClick={() => onNavChange(item.id)}
                className={`w-full h-10 flex items-center justify-between gap-2.5 px-3 rounded-xl text-[13px] border transition whitespace-nowrap cursor-pointer ${
                  active
                    ? "bg-orange-50/70 dark:bg-orange-500/12 text-neutral-950 dark:text-white font-medium border-orange-200/90 dark:border-orange-500/30"
                    : "border-transparent text-neutral-600 dark:text-neutral-400 hover:text-neutral-900 dark:hover:text-neutral-100 hover:bg-neutral-100 dark:hover:bg-neutral-900 font-normal"
                }`}
              >
                <span className="flex items-center gap-2.5 min-w-0">
                  <Icon
                    className={`w-4 h-4 shrink-0 ${
                      active
                        ? "text-orange-600 dark:text-orange-400"
                        : "text-neutral-400 dark:text-neutral-500"
                    }`}
                  />
                  <span className="truncate">{item.label}</span>
                </span>
                {item.badge !== undefined && item.badge > 0 && (
                  <span
                    className={`text-[11px] font-mono tabular-nums shrink-0 ${
                      active
                        ? "text-orange-600 dark:text-orange-400 font-medium"
                        : "text-neutral-400 dark:text-neutral-500"
                    }`}
                  >
                    {item.badge}
                  </span>
                )}
              </button>
            );
          })}
        </div>
      ))}
    </div>
  );

  const renderStatusFooter = () => (
    <div className="p-3 border-t border-neutral-200 dark:border-neutral-800 shrink-0">
      <div className="px-3 py-2.5 rounded-xl bg-neutral-50 dark:bg-neutral-900/70 border border-neutral-200/80 dark:border-neutral-800 space-y-1.5">
        <div className="flex items-center justify-between text-[12px]">
          <span className="inline-flex items-center gap-1.5 font-medium text-neutral-800 dark:text-neutral-200">
            <span
              className={`w-1.5 h-1.5 rounded-full ${
                status === "live"
                  ? "bg-emerald-500"
                  : status === "stopped"
                    ? "bg-rose-500"
                    : "bg-amber-500 animate-pulse"
              }`}
            />
            {status === "live"
              ? t.liveSse
              : status === "stopped"
                ? t.stopped
                : t.reconnecting}
          </span>
          <span className="font-mono text-[11px] text-neutral-400 dark:text-neutral-500">
            127.0.0.1
          </span>
        </div>
        <div className="flex items-center justify-between text-[11px] text-neutral-400 dark:text-neutral-500">
          <span className="inline-flex items-center gap-1">
            <ShieldCheck className="w-3 h-3 shrink-0" />
            {t.loopbackLabel}
          </span>
          <span className="font-mono uppercase text-neutral-600 dark:text-neutral-300">
            {state?.oauth.mode ?? "bearer"}
          </span>
        </div>
      </div>
    </div>
  );

  return (
    <>
      {/* Desktop Sticky Sidebar */}
      <aside className="hidden lg:flex w-60 shrink-0 sticky top-0 h-screen bg-white dark:bg-[#0E0E0E] border-r border-neutral-200 dark:border-neutral-800 flex-col">
        {renderBrand(false)}
        <nav className="flex-1 overflow-y-auto p-3">{renderNavGroups()}</nav>
        {renderStatusFooter()}
      </aside>

      {/* Mobile Slide-Over Drawer */}
      {mobileOpen && (
        <div className="fixed inset-0 z-40 lg:hidden flex" role="dialog" aria-modal="true">
          <button
            type="button"
            aria-label="Close navigation"
            onClick={onCloseMobile}
            className="fixed inset-0 bg-neutral-950/40 backdrop-blur-[2px] cursor-pointer"
          />
          <aside className="relative z-10 w-72 max-w-[85vw] h-full bg-white dark:bg-[#0E0E0E] border-r border-neutral-200 dark:border-neutral-800 flex flex-col shadow-2xl">
            {renderBrand(true)}
            <div className="flex-1 overflow-y-auto p-3 space-y-5">
              <nav>{renderNavGroups()}</nav>

              <div className="pt-4 border-t border-neutral-200 dark:border-neutral-800 space-y-2">
                <div className="px-3 pb-0.5 text-[11px] font-medium uppercase tracking-wider text-neutral-400 dark:text-neutral-500">
                  {t.authLabel} &amp; {t.controlsLabel}
                </div>

                <div className="h-10 px-3 rounded-xl border border-neutral-200 dark:border-neutral-800 bg-white dark:bg-[#141414] flex items-center justify-between gap-2">
                  <span className="inline-flex items-center gap-2 text-[13px] font-medium text-neutral-700 dark:text-neutral-200">
                    <Lock className="w-4 h-4 text-neutral-400 shrink-0" />
                    {t.readOnlyOn}
                  </span>
                  <Switch
                    checked={Boolean(state?.toolPolicy?.readOnly)}
                    disabled={status !== "live" || readOnlyBusy}
                    onChange={onToggleReadOnly}
                    tone="amber"
                  />
                </div>

                <div className="h-10 px-3 rounded-xl border border-neutral-200 dark:border-neutral-800 bg-white dark:bg-[#141414] flex items-center justify-between gap-2">
                  <span className="inline-flex items-center gap-2 text-[13px] font-medium text-neutral-700 dark:text-neutral-200">
                    <ShieldAlert className="w-4 h-4 text-neutral-400 shrink-0" />
                    {t.hitlOn}
                    {pendingApprovalsCount > 0 && (
                      <span className="px-1.5 rounded-full bg-amber-400 text-neutral-950 font-mono text-[10px] font-bold">
                        {pendingApprovalsCount}
                      </span>
                    )}
                  </span>
                  <Switch
                    checked={Boolean(state?.approvals?.enabled)}
                    disabled={status !== "live" || hitlBusy}
                    onChange={onToggleHitl}
                    tone="emerald"
                  />
                </div>

                <div className="grid grid-cols-2 gap-2 pt-1">
                  <button
                    type="button"
                    onClick={() => {
                      onCloseMobile();
                      onSelfTest();
                    }}
                    disabled={status !== "live"}
                    className={BTN_SECONDARY_SM}
                  >
                    <Zap className="w-3.5 h-3.5 text-neutral-500 dark:text-neutral-400 shrink-0" />
                    {t.selfTest}
                  </button>
                  <button
                    type="button"
                    onClick={() => {
                      onCloseMobile();
                      onStopClick();
                    }}
                    disabled={status !== "live"}
                    className={BTN_GHOST_DANGER_SM}
                  >
                    <Power className="w-3.5 h-3.5 shrink-0" />
                    {t.stopServer}
                  </button>
                </div>
              </div>
            </div>
            {renderStatusFooter()}
          </aside>
        </div>
      )}
    </>
  );
}
