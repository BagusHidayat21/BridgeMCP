import { CheckCircle2, Copy } from "lucide-react";
import type { SnippetTab } from "../../utils/snippets.ts";
import type { BridgeState } from "../../types.ts";
import { BTN_PRIMARY_SM, CARD } from "../../components/ui.tsx";
import type { ConnectLabels } from "./types.ts";

export function QuickGuideCard({
  state,
  activeEndpoint,
  snippetTab,
  onSnippetTabChange,
  snippetText,
  onCopySnippet,
  onCopyEndpoint,
  t,
}: {
  state: BridgeState | null;
  activeEndpoint: string;
  snippetTab: SnippetTab;
  onSnippetTabChange: (tab: SnippetTab) => void;
  snippetText: string;
  onCopySnippet: () => void;
  onCopyEndpoint: () => void;
  t: ConnectLabels;
}) {
  const isOAuthOnly = state?.oauth.mode === "oauth";
  const showOAuthSteps = isOAuthOnly && snippetTab === "web";

  return (
    <section className={`${CARD} overflow-hidden flex flex-col h-full min-w-0`}>
      {/* Uniform Card Header */}
      <div className="h-12 px-4 sm:px-5 border-b border-neutral-200 dark:border-[#262626] flex items-center justify-between gap-2 shrink-0">
        <h2 className="text-[13px] font-semibold text-neutral-900 dark:text-neutral-100 truncate">
          {t.connectGuideTitle}
        </h2>

        <div className="h-8 inline-flex gap-0.5 p-0.5 rounded-lg bg-neutral-100/90 dark:bg-[#171717] shrink-0">
          {(
            [
              ["web", t.connectGuideWebTab],
              ["json", t.connectGuideEditorTab],
              ["curl", t.connectGuideCurlTab],
            ] as const
          ).map(([id, label]) => (
            <button
              type="button"
              key={id}
              onClick={() => onSnippetTabChange(id)}
              className={`h-7 px-2.5 rounded-md text-[11.5px] font-medium whitespace-nowrap transition cursor-pointer ${
                snippetTab === id
                  ? "bg-white dark:bg-neutral-800 text-neutral-950 dark:text-white shadow-[0_1px_2px_rgba(0,0,0,0.06)] dark:shadow-none"
                  : "text-neutral-500 dark:text-neutral-400 hover:text-neutral-900 dark:hover:text-neutral-100"
              }`}
            >
              {label}
            </button>
          ))}
        </div>
      </div>

      {/* Card Body (stretches cleanly to match AuthModeCard height) */}
      <div className="p-4 sm:p-5 flex-1 flex flex-col gap-3 min-h-0">
        {showOAuthSteps ? (
          <>
            <ol className="flex-1 flex flex-col gap-2.5">
              {[
                t.connectGuideOauthStep1,
                t.connectGuideOauthStep2,
                t.connectGuideOauthStep3,
              ].map((step, index) => (
                <li
                  key={index}
                  className="flex-1 flex items-center gap-3 px-3.5 py-2.5 rounded-xl bg-neutral-50/90 dark:bg-[#0A0A0A] border border-neutral-200/80 dark:border-[#262626]"
                >
                  <span className="w-5 h-5 rounded-full bg-orange-600/10 dark:bg-orange-500/20 text-orange-600 dark:text-orange-400 text-[11px] font-semibold flex items-center justify-center shrink-0">
                    {index + 1}
                  </span>
                  <span className="text-[12.5px] text-neutral-700 dark:text-neutral-200 leading-snug">
                    {step}
                  </span>
                </li>
              ))}
            </ol>

            <div className="px-3.5 py-2 rounded-xl bg-emerald-50/60 dark:bg-emerald-950/25 border border-emerald-200/80 dark:border-emerald-900/60 flex items-center gap-2 text-[12px] text-emerald-900 dark:text-emerald-200 shrink-0">
              <CheckCircle2 className="w-4 h-4 text-emerald-600 dark:text-emerald-400 shrink-0" />
              <span className="truncate font-mono text-[11.5px]">{activeEndpoint}</span>
            </div>
          </>
        ) : (
          <pre className="w-full max-w-full flex-1 min-h-48 p-3.5 sm:p-4 rounded-xl bg-neutral-50/90 dark:bg-[#0A0A0A] border border-neutral-200 dark:border-[#262626] font-mono text-[11.5px] sm:text-[12px] text-neutral-800 dark:text-neutral-200 overflow-x-auto whitespace-pre leading-relaxed">
            {snippetText}
          </pre>
        )}
      </div>

      {/* Uniform Footer Bar */}
      <div className="px-4 sm:px-5 py-3 border-t border-neutral-200 dark:border-[#262626] bg-neutral-50/60 dark:bg-[#0A0A0A]/40 flex flex-col sm:flex-row sm:items-center justify-between gap-2.5 shrink-0">
        <p className="text-[11.5px] text-neutral-500 dark:text-neutral-400 truncate">
          {isOAuthOnly ? t.connectGuideOauthHint : t.connectGuideBearerHint}
        </p>

        <button
          type="button"
          onClick={showOAuthSteps ? onCopyEndpoint : onCopySnippet}
          className={`${BTN_PRIMARY_SM} shrink-0`}
        >
          <Copy className="w-3.5 h-3.5 shrink-0" />
          <span>{showOAuthSteps ? `${t.copy} URL` : t.copyConfig}</span>
        </button>
      </div>
    </section>
  );
}
