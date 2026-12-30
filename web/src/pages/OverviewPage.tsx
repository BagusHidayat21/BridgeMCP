import {
  ArrowRight,
  ArrowUpRight,
  Check,
  CheckCircle2,
  Copy,
  Globe,
  Lock,
} from "lucide-react";
import type { ConnectionStatus } from "../hooks/useBridgeRealtime.ts";
import { ACCESS_LABELS, TOOL_SUMMARIES } from "../i18n.ts";
import type { BridgeState, Lang, NavTab } from "../types.ts";
import { AuditTable, type AuditTableLabels } from "../components/AuditTable.tsx";
import {
  BTN_GHOST_DANGER,
  BTN_PRIMARY,
  BTN_SECONDARY,
  CARD,
  InfoTip,
  MetricBlock,
  PageHeader,
  Switch,
} from "../components/ui.tsx";
import { accessTagStyle, formatUptime } from "../utils/format.ts";

export interface OverviewLabels {
  navOverview: string;
  subOverview: string;
  infoOverview: string;
  endpointLabel: string;
  copy: string;
  copied: string;
  stopping: string;
  starting: string;
  stopTunnel: string;
  startTunnel: string;
  connectChangeAccess: string;
  statUptime: string;
  statCalls: string;
  statBlocked: string;
  statRoots: string;
  toolsTitle: string;
  toolsHint: string;
  toolsActive: string;
  readOnlyLocked: string;
  quickSetup: string;
  step1: string;
  step2: string;
  step3: string;
  navActivity: string;
  viewAll: string;
  noActivity: string;
}

export function OverviewPage({
  state,
  status,
  lang,
  activeEndpoint,
  endpointSource,
  isPublic,
  copiedEndpoint,
  onCopyEndpoint,
  tunnelBusy,
  onToggleTunnel,
  toolPolicyBusy,
  onToggleTool,
  onNavigate,
  tableLabels,
  t,
}: {
  state: BridgeState | null;
  status: ConnectionStatus;
  lang: Lang;
  activeEndpoint: string;
  endpointSource: string;
  isPublic: boolean;
  copiedEndpoint: boolean;
  onCopyEndpoint: () => void;
  tunnelBusy: boolean;
  onToggleTunnel: () => void;
  toolPolicyBusy: string | null;
  onToggleTool: (name: string, nextEnabled: boolean) => void;
  onNavigate: (next: NavTab) => void;
  tableLabels: AuditTableLabels;
  t: OverviewLabels;
}) {
  const enabledToolsCount = (state?.tools ?? []).filter((tool) => tool.effectiveEnabled).length;
  const totalToolsCount = (state?.tools ?? []).length;

  return (
    <>
      <PageHeader title={t.navOverview} subtitle={t.subOverview} info={t.infoOverview} />

      {/* Hero Endpoint Card */}
      <section className={`${CARD} p-4 sm:p-5 space-y-3`}>
        <div className="flex items-center justify-between gap-2 flex-wrap">
          <div className="flex items-center gap-2">
            <span className="text-[12px] font-medium text-neutral-500 dark:text-neutral-400">
              {t.endpointLabel}
            </span>
            <span className="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full text-[11px] font-medium bg-neutral-100 dark:bg-neutral-800 text-neutral-700 dark:text-neutral-300">
              <span
                className={`w-1.5 h-1.5 rounded-full ${
                  isPublic ? "bg-emerald-500" : "bg-neutral-400 dark:bg-neutral-500"
                }`}
              />
              {endpointSource}
            </span>
          </div>
        </div>

        <div className="flex flex-col lg:flex-row items-stretch gap-2.5">
          <div className="flex-1 min-w-0 h-10 px-3.5 rounded-xl bg-neutral-50 dark:bg-[#0A0A0A] border border-neutral-200 dark:border-[#262626] flex items-center overflow-x-auto no-scrollbar">
            <span className="font-mono text-[13px] text-neutral-900 dark:text-neutral-100 whitespace-nowrap">
              {activeEndpoint}
            </span>
          </div>

          <div className="grid grid-cols-2 lg:flex items-center gap-2 shrink-0">
            <button type="button" onClick={onCopyEndpoint} className={BTN_PRIMARY}>
              {copiedEndpoint ? (
                <Check className="w-4 h-4 text-white shrink-0" />
              ) : (
                <Copy className="w-4 h-4 shrink-0" />
              )}
              <span>{copiedEndpoint ? t.copied : `${t.copy} URL`}</span>
            </button>
            {isPublic && !state?.tunnel.running ? (
              <button
                type="button"
                onClick={() => onNavigate("connect")}
                className={BTN_SECONDARY}
              >
                <Globe className="w-4 h-4 shrink-0" />
                <span>{t.connectChangeAccess}</span>
              </button>
            ) : (
              <button
                type="button"
                onClick={onToggleTunnel}
                disabled={!state?.tunnel.available || tunnelBusy}
                className={state?.tunnel.running ? BTN_GHOST_DANGER : BTN_SECONDARY}
              >
                <Globe className="w-4 h-4 shrink-0" />
                <span>
                  {tunnelBusy
                    ? state?.tunnel.running
                      ? t.stopping
                      : t.starting
                    : state?.tunnel.running
                      ? t.stopTunnel
                      : t.startTunnel}
                </span>
              </button>
            )}
          </div>
        </div>
      </section>

      {/* Unified Metric Bar */}
      <section className={`${CARD} overflow-hidden`}>
        <div className="grid grid-cols-2 md:grid-cols-4 gap-px bg-neutral-200 dark:bg-neutral-800">
          <MetricBlock
            label={t.statUptime}
            value={state ? formatUptime(state.stats.uptimeSec) : "—"}
          />
          <MetricBlock
            label={t.statCalls}
            value={String(state?.stats.totalRequests ?? 0)}
          />
          <MetricBlock
            label={t.statBlocked}
            value={String(state?.stats.blockedRequests ?? 0)}
            tone={(state?.stats.blockedRequests ?? 0) > 0 ? "amber" : "default"}
          />
          <MetricBlock
            label={t.statRoots}
            value={String(state?.workspaceRoots.length ?? 0)}
          />
        </div>
      </section>

      {/* Tools & Right Rail */}
      <section className="grid grid-cols-1 lg:grid-cols-12 gap-5 items-stretch">
        <div className={`lg:col-span-7 ${CARD} overflow-hidden min-w-0`}>
          <div className="h-12 px-4 sm:px-5 border-b border-neutral-200 dark:border-[#262626] flex items-center justify-between gap-2">
            <div className="flex items-center gap-2 min-w-0">
              <h2 className="text-[13px] font-semibold text-neutral-900 dark:text-neutral-100 truncate">
                {t.toolsTitle}
              </h2>
              <InfoTip text={t.toolsHint} />
            </div>
            <span className="text-[12px] font-mono text-neutral-400 dark:text-neutral-500 tabular-nums shrink-0">
              {enabledToolsCount}/{totalToolsCount} {t.toolsActive}
            </span>
          </div>
          <div className="divide-y divide-neutral-100 dark:divide-neutral-800/70">
            {(state?.tools ?? []).map((tool) => {
              const isLocked = tool.blockedByReadOnly;
              const isOn = tool.effectiveEnabled;
              return (
                <div
                  key={tool.name}
                  className="px-4 sm:px-5 py-3.5 flex items-start sm:items-center justify-between gap-3 hover:bg-neutral-50 dark:hover:bg-[#1F1F1F] transition-colors"
                >
                  <div className="min-w-0 flex-1">
                    <div className="flex items-center gap-2 flex-wrap">
                      <span
                        className={`font-mono text-[13px] font-medium ${
                          isOn
                            ? "text-neutral-900 dark:text-neutral-100"
                            : "text-neutral-400 dark:text-neutral-600 line-through"
                        }`}
                      >
                        {tool.name}
                      </span>
                      <span
                        className={`text-[10px] font-mono uppercase px-1.5 py-0.5 rounded-md border ${accessTagStyle(
                          tool.access
                        )}`}
                      >
                        {ACCESS_LABELS[lang][tool.access]}
                      </span>
                      {isLocked && (
                        <span className="text-[10px] font-medium px-1.5 py-0.5 rounded-md bg-amber-50 dark:bg-amber-950/50 text-amber-700 dark:text-amber-300 border border-amber-200/80 dark:border-amber-800/60 inline-flex items-center gap-1">
                          <Lock className="w-2.5 h-2.5 shrink-0" />
                          {t.readOnlyLocked}
                        </span>
                      )}
                    </div>
                    <p className="text-[12px] text-neutral-500 dark:text-neutral-400 mt-0.5 line-clamp-2 sm:truncate">
                      {TOOL_SUMMARIES[lang][tool.name] ?? tool.summary}
                    </p>
                  </div>

                  <div className="mt-0.5 sm:mt-0 shrink-0">
                    <Switch
                      checked={isOn}
                      disabled={status !== "live" || isLocked || toolPolicyBusy === tool.name}
                      onChange={() => onToggleTool(tool.name, !tool.enabled)}
                    />
                  </div>
                </div>
              );
            })}
          </div>
        </div>

        <div className="lg:col-span-5 lg:relative min-w-0">
          <div className="lg:absolute lg:inset-0 flex flex-col gap-5">
            <div className={`${CARD} overflow-hidden shrink-0`}>
              <div className="h-12 px-4 sm:px-5 border-b border-neutral-200 dark:border-[#262626] flex items-center justify-between">
                <h2 className="text-[13px] font-semibold text-neutral-900 dark:text-neutral-100">
                  {t.quickSetup}
                </h2>
                <span className="text-[12px] font-mono text-neutral-400 dark:text-neutral-500 tabular-nums">
                  {[
                    (state?.workspaceRoots.length ?? 0) > 0,
                    isPublic,
                    (state?.stats.totalRequests ?? 0) > 0,
                  ].filter(Boolean).length}
                  /3
                </span>
              </div>
              <div className="px-4 sm:px-5 divide-y divide-neutral-100 dark:divide-neutral-800/70">
                <StepItem
                  done={(state?.workspaceRoots.length ?? 0) > 0}
                  num="1"
                  text={t.step1}
                  onAction={() => onNavigate("workspaces")}
                />
                <StepItem
                  done={isPublic}
                  num="2"
                  text={t.step2}
                  onAction={() => onNavigate("connect")}
                />
                <StepItem
                  done={(state?.stats.totalRequests ?? 0) > 0}
                  num="3"
                  text={t.step3}
                  onAction={() => onNavigate("connect")}
                />
              </div>
            </div>

            <div className={`${CARD} overflow-hidden flex-1 min-h-0 flex flex-col`}>
              <div className="h-12 px-4 sm:px-5 border-b border-neutral-200 dark:border-[#262626] flex items-center justify-between shrink-0">
                <h2 className="text-[13px] font-semibold text-neutral-900 dark:text-neutral-100 inline-flex items-center gap-2">
                  {t.navActivity}
                  <span className="w-1.5 h-1.5 rounded-full bg-emerald-500" />
                </h2>
                <button
                  type="button"
                  onClick={() => onNavigate("activity")}
                  className="inline-flex items-center gap-1 text-[12px] font-medium text-neutral-500 dark:text-neutral-400 hover:text-neutral-950 dark:hover:text-white transition cursor-pointer whitespace-nowrap"
                >
                  {t.viewAll}
                  <ArrowUpRight className="w-3.5 h-3.5 shrink-0" />
                </button>
              </div>
              <div className="flex-1 min-h-0 overflow-y-auto max-h-80 lg:max-h-none">
                <AuditTable
                  entries={(state?.audit ?? []).slice(0, 10)}
                  emptyText={t.noActivity}
                  labels={tableLabels}
                  compact
                  stickyHeader
                />
              </div>
            </div>
          </div>
        </div>
      </section>
    </>
  );
}

function StepItem({
  done,
  num,
  text,
  onAction,
}: {
  done: boolean;
  num: string;
  text: string;
  onAction: () => void;
}) {
  return (
    <button
      type="button"
      onClick={onAction}
      className="w-full py-2.5 flex items-center justify-between gap-3 text-left group cursor-pointer"
    >
      <div className="flex items-center gap-2.5 min-w-0">
        {done ? (
          <CheckCircle2 className="w-5 h-5 text-emerald-600 dark:text-emerald-400 shrink-0" />
        ) : (
          <span className="w-5 h-5 rounded-full border border-neutral-300 dark:border-neutral-700 text-[10px] font-mono font-medium grid place-items-center text-neutral-500 dark:text-neutral-400 shrink-0">
            {num}
          </span>
        )}
        <span
          className={`text-[13px] leading-snug transition-colors ${
            done
              ? "text-neutral-400 dark:text-neutral-600 line-through"
              : "text-neutral-700 dark:text-neutral-300 group-hover:text-neutral-950 dark:group-hover:text-white"
          }`}
        >
          {text}
        </span>
      </div>
      <ArrowRight className="w-3.5 h-3.5 text-neutral-300 dark:text-neutral-600 group-hover:text-neutral-700 dark:group-hover:text-neutral-300 group-hover:translate-x-0.5 transition shrink-0" />
    </button>
  );
}
