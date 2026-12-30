import { FolderOpen, FolderPlus, ShieldCheck, Trash2 } from "lucide-react";
import type { BridgeState } from "../types.ts";
import { BTN_PRIMARY, BTN_SECONDARY, CARD, INPUT, PageHeader } from "../components/ui.tsx";

export interface WorkspacesLabels {
  navWorkspaces: string;
  subWorkspaces: string;
  infoWorkspaces: string;
  browseFolder: string;
  openingFolder: string;
  folderPlaceholder: string;
  addFolder: string;
  defaultBadge: string;
  remove: string;
  sandboxNotice: string;
}

export function WorkspacesPage({
  state,
  pickerBusy,
  onPickFolder,
  rootInput,
  onRootInputChange,
  onAddRoot,
  onRemoveRoot,
  t,
}: {
  state: BridgeState | null;
  pickerBusy: boolean;
  onPickFolder: () => void;
  rootInput: string;
  onRootInputChange: (v: string) => void;
  onAddRoot: (e: React.FormEvent) => void;
  onRemoveRoot: (dir: string) => void;
  t: WorkspacesLabels;
}) {
  return (
    <>
      <PageHeader
        title={t.navWorkspaces}
        subtitle={t.subWorkspaces}
        info={t.infoWorkspaces}
        action={
          state?.folderPickerAvailable ? (
            <button
              type="button"
              onClick={onPickFolder}
              disabled={pickerBusy}
              className={`${BTN_PRIMARY} w-full sm:w-auto`}
            >
              <FolderPlus className="w-3.5 h-3.5 shrink-0" />
              {pickerBusy ? t.openingFolder : t.browseFolder}
            </button>
          ) : undefined
        }
      />

      <div className={`${CARD} overflow-hidden`}>
        <form
          onSubmit={onAddRoot}
          className="p-4 border-b border-neutral-200 dark:border-[#262626] flex flex-col sm:flex-row gap-2"
        >
          <input
            type="text"
            value={rootInput}
            onChange={(e) => onRootInputChange(e.target.value)}
            placeholder={t.folderPlaceholder}
            className={`w-full sm:flex-1 sm:min-w-0 ${INPUT}`}
          />
          <button type="submit" disabled={!rootInput.trim()} className={`${BTN_SECONDARY} w-full sm:w-auto`}>
            {t.addFolder}
          </button>
        </form>

        <div className="divide-y divide-neutral-100 dark:divide-neutral-800/70">
          {(state?.workspaceRoots ?? []).map((dir, idx) => (
            <div
              key={dir}
              className="px-4 sm:px-5 py-3.5 flex items-center justify-between gap-3 hover:bg-neutral-50 dark:hover:bg-[#1F1F1F] transition-colors"
            >
              <div className="flex items-center gap-3 flex-1 min-w-0">
                <div className="w-9 h-9 rounded-lg bg-neutral-100 dark:bg-neutral-800/80 grid place-items-center shrink-0">
                  <FolderOpen className="w-4 h-4 text-neutral-500 dark:text-neutral-400" />
                </div>
                <div className="flex-1 min-w-0 flex flex-col sm:flex-row sm:items-center gap-1 sm:gap-2">
                  <span className="font-mono text-[13px] text-neutral-800 dark:text-neutral-200 truncate">
                    {dir}
                  </span>
                  {idx === 0 && (
                    <span className="self-start sm:self-auto text-[11px] font-medium px-2 py-0.5 rounded-full bg-neutral-100 dark:bg-neutral-800 text-neutral-600 dark:text-neutral-300 shrink-0">
                      {t.defaultBadge}
                    </span>
                  )}
                </div>
              </div>
              {(state?.workspaceRoots.length ?? 0) > 1 && (
                <button
                  type="button"
                  onClick={() => onRemoveRoot(dir)}
                  className="w-8 h-8 grid place-items-center rounded-lg text-neutral-400 hover:text-rose-600 dark:hover:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-950/50 transition cursor-pointer shrink-0"
                  title={t.remove}
                >
                  <Trash2 className="w-4 h-4" />
                </button>
              )}
            </div>
          ))}
        </div>

        <div className="px-4 py-3 border-t border-neutral-200 dark:border-[#262626] bg-neutral-50 dark:bg-[#0A0A0A]/40 text-[12px] text-neutral-500 dark:text-neutral-400 flex items-start sm:items-center gap-2">
          <ShieldCheck className="w-3.5 h-3.5 text-neutral-400 dark:text-neutral-500 shrink-0 mt-0.5 sm:mt-0" />
          <span>{t.sandboxNotice}</span>
        </div>
      </div>
    </>
  );
}
