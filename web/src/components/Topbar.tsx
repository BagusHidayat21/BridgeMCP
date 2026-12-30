import { Check, Copy, Lock, Menu, Moon, Power, ShieldAlert, Sun, Zap } from "lucide-react";
import type { ConnectionStatus } from "../hooks/useBridgeRealtime.ts";
import type { Theme } from "../hooks/useTheme.ts";
import type { BridgeState, Lang } from "../types.ts";
import { BrandMark } from "./Sidebar.tsx";
import { BTN_GHOST_DANGER, BTN_SECONDARY, Switch } from "./ui.tsx";

export interface TopbarLabels {
  readOnlyOn: string;
  readOnlyTitleAttr: string;
  hitlOn: string;
  hitlTitleAttr: string;
  selfTest: string;
  stopServer: string;
  themeLight: string;
  themeDark: string;
}

export function Topbar({
  endpointSource,
  activeEndpoint,
  isPublic,
  copiedEndpoint,
  onCopyEndpoint,
  onOpenMobileNav,
  state,
  status,
  lang,
  onToggleLang,
  theme,
  onToggleTheme,
  readOnlyBusy,
  onToggleReadOnly,
  hitlBusy,
  onToggleHitl,
  pendingApprovalsCount,
  onSelfTest,
  onStopClick,
  labels,
}: {
  endpointSource: string;
  activeEndpoint: string;
  isPublic: boolean;
  copiedEndpoint: boolean;
  onCopyEndpoint: () => void;
  onOpenMobileNav: () => void;
  state: BridgeState | null;
  status: ConnectionStatus;
  lang: Lang;
  onToggleLang: () => void;
  theme: Theme;
  onToggleTheme: () => void;
  readOnlyBusy: boolean;
  onToggleReadOnly: () => void;
  hitlBusy: boolean;
  onToggleHitl: () => void;
  pendingApprovalsCount: number;
  onSelfTest: () => void;
  onStopClick: () => void;
  labels: TopbarLabels;
}) {
  return (
    <header className="h-14 px-3.5 sm:px-5 bg-white dark:bg-[#0A0A0A] border-b border-neutral-200 dark:border-neutral-800 flex items-center justify-between gap-3 sticky top-0 z-30">
      {/* Mobile Left: Hamburger + Brand */}
      <div className="flex lg:hidden items-center gap-2.5 min-w-0">
        <button
          type="button"
          onClick={onOpenMobileNav}
          aria-label="Open menu"
          className="relative w-9 h-9 rounded-lg border border-neutral-200 dark:border-neutral-800 bg-white dark:bg-[#171717] hover:bg-neutral-50 dark:hover:bg-[#262626] grid place-items-center text-neutral-700 dark:text-neutral-200 transition cursor-pointer shrink-0"
        >
          <Menu className="w-4 h-4" />
          {pendingApprovalsCount > 0 && (
            <span className="absolute -top-1 -right-1 w-2.5 h-2.5 rounded-full bg-orange-500 ring-2 ring-white dark:ring-[#0A0A0A]" />
          )}
        </button>
        <div className="flex items-center gap-2 min-w-0">
          <BrandMark size={26} />
          <span className="font-semibold text-[14px] tracking-[-0.02em] text-neutral-900 dark:text-neutral-50 truncate">
            BridgeMCP
          </span>
          <span
            className={`w-1.5 h-1.5 rounded-full shrink-0 ${
              status === "live"
                ? "bg-emerald-500"
                : status === "stopped"
                  ? "bg-rose-500"
                  : "bg-amber-500 animate-pulse"
            }`}
          />
        </div>
      </div>

      {/* Desktop Left: Endpoint Copy Pill */}
      <button
        type="button"
        onClick={onCopyEndpoint}
        title={activeEndpoint}
        className="hidden lg:inline-flex items-center gap-2 h-9 px-3 rounded-lg bg-neutral-50 dark:bg-[#171717] hover:bg-neutral-100 dark:hover:bg-[#262626] border border-neutral-200 dark:border-[#262626] transition min-w-0 max-w-lg cursor-pointer"
      >
        <span
          className={`w-1.5 h-1.5 rounded-full shrink-0 ${
            isPublic ? "bg-emerald-500" : "bg-neutral-400 dark:bg-neutral-500"
          }`}
        />
        <span className="text-[12px] font-medium text-neutral-600 dark:text-neutral-300 shrink-0">
          {endpointSource}
        </span>
        <span className="h-3.5 w-px bg-neutral-200 dark:bg-neutral-700 shrink-0" />
        <span className="font-mono text-[12px] text-neutral-800 dark:text-neutral-200 truncate">
          {activeEndpoint}
        </span>
        {copiedEndpoint ? (
          <Check className="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400 shrink-0" />
        ) : (
          <Copy className="w-3.5 h-3.5 text-neutral-400 dark:text-neutral-500 shrink-0" />
        )}
      </button>

      {/* Right Controls (uniform h-9 across everything) */}
      <div className="flex items-center gap-2 shrink-0">
        {/* Desktop Quick Security Switches */}
        <div className="hidden lg:flex items-center gap-2">
          <div
            title={labels.readOnlyTitleAttr}
            className={`inline-flex items-center gap-2 h-9 px-2.5 rounded-lg border text-[12px] transition ${
              state?.toolPolicy?.readOnly
                ? "bg-amber-50/70 dark:bg-amber-950/40 border-amber-200 dark:border-amber-800/60 text-amber-800 dark:text-amber-300"
                : "bg-white dark:bg-[#171717] border-neutral-200 dark:border-[#262626] text-neutral-600 dark:text-neutral-300"
            }`}
          >
            <Lock className="w-3.5 h-3.5 opacity-75 shrink-0" />
            <span className="hidden xl:inline font-medium whitespace-nowrap">
              {labels.readOnlyOn}
            </span>
            <Switch
              checked={Boolean(state?.toolPolicy?.readOnly)}
              disabled={status !== "live" || readOnlyBusy}
              onChange={onToggleReadOnly}
              tone="amber"
            />
          </div>

          <div
            title={labels.hitlTitleAttr}
            className={`inline-flex items-center gap-2 h-9 px-2.5 rounded-lg border text-[12px] transition ${
              state?.approvals?.enabled
                ? "bg-emerald-50/60 dark:bg-emerald-950/40 border-emerald-200 dark:border-emerald-800/60 text-emerald-800 dark:text-emerald-300"
                : "bg-white dark:bg-[#171717] border-neutral-200 dark:border-[#262626] text-neutral-600 dark:text-neutral-300"
            }`}
          >
            <ShieldAlert className="w-3.5 h-3.5 opacity-75 shrink-0" />
            <span className="hidden xl:inline font-medium whitespace-nowrap">
              {labels.hitlOn}
            </span>
            {pendingApprovalsCount > 0 && (
              <span className="px-1.5 rounded-full bg-amber-400 text-neutral-950 font-mono text-[10px] font-bold">
                {pendingApprovalsCount}
              </span>
            )}
            <Switch
              checked={Boolean(state?.approvals?.enabled)}
              disabled={status !== "live" || hitlBusy}
              onChange={onToggleHitl}
              tone="emerald"
            />
          </div>

          <span className="h-5 w-px bg-neutral-200 dark:bg-neutral-800 mx-0.5" />
        </div>

        {/* Theme Toggle */}
        <button
          type="button"
          onClick={onToggleTheme}
          title={theme === "dark" ? labels.themeLight : labels.themeDark}
          aria-label={theme === "dark" ? labels.themeLight : labels.themeDark}
          className="inline-flex items-center justify-center w-9 h-9 rounded-lg bg-white dark:bg-[#171717] hover:bg-neutral-50 dark:hover:bg-[#262626] border border-neutral-200 dark:border-[#262626] text-neutral-700 dark:text-neutral-200 transition cursor-pointer shrink-0"
        >
          {theme === "dark" ? <Sun className="w-4 h-4" /> : <Moon className="w-4 h-4" />}
        </button>

        {/* Language Toggle */}
        <button
          type="button"
          onClick={onToggleLang}
          title={lang === "id" ? "Ganti ke Bahasa Inggris" : "Switch to Indonesian"}
          className="inline-flex items-center justify-center h-9 min-w-[36px] px-2.5 rounded-lg bg-white dark:bg-[#171717] hover:bg-neutral-50 dark:hover:bg-[#262626] border border-neutral-200 dark:border-[#262626] text-[12px] font-mono font-semibold text-neutral-700 dark:text-neutral-200 transition cursor-pointer shrink-0"
        >
          {lang === "id" ? "ID" : "EN"}
        </button>

        {/* Desktop Self-Test & Stop Server */}
        <div className="hidden lg:flex items-center gap-2 shrink-0">
          <button
            type="button"
            onClick={onSelfTest}
            disabled={status !== "live"}
            className={`${BTN_SECONDARY} !h-9 !px-3 !text-[12px] !rounded-lg shrink-0`}
            title={labels.selfTest}
          >
            <Zap className="w-3.5 h-3.5 text-neutral-500 dark:text-neutral-400 shrink-0" />
            <span>{labels.selfTest}</span>
          </button>

          <button
            type="button"
            onClick={onStopClick}
            disabled={status !== "live"}
            className={`${BTN_GHOST_DANGER} !h-9 !px-3 !text-[12px] !rounded-lg shrink-0`}
            title={labels.stopServer}
          >
            <Power className="w-3.5 h-3.5 shrink-0" />
            <span>{labels.stopServer}</span>
          </button>
        </div>
      </div>
    </header>
  );
}
