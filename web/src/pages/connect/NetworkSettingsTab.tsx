import { Globe } from "lucide-react";
import type { AllowedOriginsHook } from "../../hooks/useAllowedOrigins.ts";
import type { CustomDomainsHook } from "../../hooks/useCustomDomains.ts";
import type { TunnelHook } from "../../hooks/useTunnel.ts";
import type { BridgeState } from "../../types.ts";
import { BTN_GHOST_DANGER, BTN_PRIMARY, InfoTip } from "../../components/ui.tsx";
import { AllowlistCard } from "./AllowlistCard.tsx";
import type { ConnectLabels } from "./types.ts";

export function NetworkSettingsTab({
  state,
  tunnel,
  domains,
  origins,
  t,
}: {
  state: BridgeState | null;
  tunnel: TunnelHook;
  domains: CustomDomainsHook;
  origins: AllowedOriginsHook;
  t: ConnectLabels;
}) {
  return (
    <div className="space-y-4">
      <div className="p-4 rounded-xl bg-neutral-50/70 dark:bg-[#0A0A0A] border border-neutral-200 dark:border-[#262626] flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <div className="min-w-0 space-y-0.5">
          <div className="flex items-center gap-2">
            <Globe className="w-4 h-4 text-neutral-400 shrink-0" />
            <span className="text-[13px] font-semibold text-neutral-900 dark:text-neutral-100">
              {t.tunnelTitle}
            </span>
            <InfoTip text={t.tunnelHint} />
            <span className="inline-flex items-center gap-1.5 text-[11px] font-medium text-neutral-500 dark:text-neutral-400">
              <span
                className={`w-1.5 h-1.5 rounded-full ${
                  state?.tunnel.running
                    ? "bg-emerald-500"
                    : "bg-neutral-300 dark:bg-neutral-600"
                }`}
              />
              {state?.tunnel.running ? t.statusActive : t.statusInactive}
            </span>
          </div>
          <p className="text-[12px] text-neutral-500 dark:text-neutral-400">
            {t.tunnelDesc}
          </p>
        </div>

        <button
          type="button"
          onClick={() => void tunnel.toggle()}
          disabled={!state?.tunnel.available || tunnel.busy}
          className={`${
            state?.tunnel.running ? BTN_GHOST_DANGER : BTN_PRIMARY
          } w-full sm:w-auto shrink-0`}
        >
          <Globe className="w-3.5 h-3.5" />
          {tunnel.busy
            ? state?.tunnel.running
              ? t.stopping
              : t.starting
            : state?.tunnel.running
              ? t.stopTunnel
              : t.startTunnel}
        </button>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4 items-stretch">
        <AllowlistCard
          title={t.customDomainsTitle}
          hint={t.customDomainsHint}
          items={state?.tunnelHosts ?? []}
          emptyText={t.customDomainsEmpty}
          placeholder={t.customDomainPlaceholder}
          addLabel={t.addDomain}
          removeLabel={t.remove}
          input={domains.input}
          busy={domains.busy}
          onInputChange={domains.setInput}
          onAdd={domains.add}
          onRemove={(host) => void domains.remove(host)}
        />

        <AllowlistCard
          title={t.allowedOriginsTitle}
          hint={t.allowedOriginsHint}
          items={state?.allowedOrigins ?? []}
          emptyText={t.allowedOriginsEmpty}
          placeholder={t.allowedOriginPlaceholder}
          addLabel={t.addOrigin}
          removeLabel={t.remove}
          input={origins.input}
          busy={origins.busy}
          onInputChange={origins.setInput}
          onAdd={origins.add}
          onRemove={(origin) => void origins.remove(origin)}
        />
      </div>
    </div>
  );
}
