import { Play } from "lucide-react";
import { BTN_PRIMARY, CARD, INPUT, PageHeader } from "../components/ui.tsx";

export type PlaygroundTool = "list_files" | "read_file" | "search_code";

export interface PlaygroundLabels {
  navPlayground: string;
  subPlayground: string;
  infoPlayground: string;
  run: string;
  playgroundEmpty: string;
}

export function PlaygroundPage({
  tool,
  onToolChange,
  arg,
  onArgChange,
  output,
  meta,
  busy,
  onRun,
  t,
}: {
  tool: PlaygroundTool;
  onToolChange: (next: PlaygroundTool) => void;
  arg: string;
  onArgChange: (v: string) => void;
  output: string;
  meta: string;
  busy: boolean;
  onRun: (e: React.FormEvent) => void;
  t: PlaygroundLabels;
}) {
  return (
    <>
      <PageHeader
        title={t.navPlayground}
        subtitle={t.subPlayground}
        info={t.infoPlayground}
        action={
          meta ? (
            <span className="text-[12px] font-mono px-2.5 py-1 rounded-full bg-neutral-100 dark:bg-neutral-800 text-neutral-600 dark:text-neutral-300">
              {meta}
            </span>
          ) : undefined
        }
      />

      <div className={`${CARD} p-4 sm:p-5 space-y-3.5 min-w-0`}>
        <form onSubmit={onRun} className="flex flex-col sm:flex-row gap-2">
          <select
            value={tool}
            onChange={(e) => {
              const next = e.target.value as PlaygroundTool;
              onToolChange(next);
              if (next === "list_files") onArgChange(".");
              else if (next === "read_file") onArgChange("package.json");
              else onArgChange("BridgeMCP");
            }}
            className={`w-full sm:w-44 ${INPUT}`}
          >
            <option value="list_files">list_files</option>
            <option value="read_file">read_file</option>
            <option value="search_code">search_code</option>
          </select>
          <input
            type="text"
            value={arg}
            onChange={(e) => onArgChange(e.target.value)}
            className={`w-full sm:flex-1 sm:min-w-0 ${INPUT}`}
          />
          <button type="submit" disabled={busy} className={`${BTN_PRIMARY} w-full sm:w-auto`}>
            <Play className="w-3.5 h-3.5 shrink-0" />
            <span>{busy ? "..." : t.run}</span>
          </button>
        </form>

        <pre className="w-full max-w-full p-4 rounded-xl bg-neutral-50/90 dark:bg-[#0A0A0A] border border-neutral-200 dark:border-[#262626] font-mono text-[12px] text-neutral-800 dark:text-neutral-200 overflow-x-auto max-h-[520px] whitespace-pre-wrap break-words leading-relaxed">
          {output || t.playgroundEmpty}
        </pre>
      </div>
    </>
  );
}
