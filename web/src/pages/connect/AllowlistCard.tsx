import { Trash2 } from "lucide-react";
import { BTN_PRIMARY, INPUT, InfoTip } from "../../components/ui.tsx";

export function AllowlistCard({
  title,
  hint,
  items,
  emptyText,
  placeholder,
  addLabel,
  removeLabel,
  input,
  busy,
  onInputChange,
  onAdd,
  onRemove,
}: {
  title: string;
  hint: string;
  items: string[];
  emptyText: string;
  placeholder: string;
  addLabel: string;
  removeLabel: string;
  input: string;
  busy: boolean;
  onInputChange: (v: string) => void;
  onAdd: (e: React.FormEvent) => void;
  onRemove: (item: string) => void;
}) {
  return (
    <div className="p-4 rounded-xl border border-neutral-200 dark:border-[#262626] bg-neutral-50/40 dark:bg-[#0A0A0A]/40 flex flex-col gap-3 min-w-0">
      <div className="flex items-center justify-between gap-2">
        <h3 className="text-[13px] font-semibold text-neutral-900 dark:text-neutral-100 inline-flex items-center gap-1.5">
          {title}
          <InfoTip text={hint} />
        </h3>
        <span className="text-[11px] font-mono text-neutral-400">{items.length}</span>
      </div>

      <form onSubmit={onAdd} className="flex flex-col sm:flex-row gap-2">
        <input
          type="text"
          value={input}
          onChange={(e) => onInputChange(e.target.value)}
          placeholder={placeholder}
          className={`flex-1 min-w-0 ${INPUT}`}
        />
        <button
          type="submit"
          disabled={busy || !input.trim()}
          className={`${BTN_PRIMARY} w-full sm:w-auto shrink-0`}
        >
          {addLabel}
        </button>
      </form>

      {items.length === 0 ? (
        <div className="flex-1 min-h-[72px] grid place-items-center text-[12px] text-neutral-400 dark:text-neutral-500 px-3 py-4 text-center rounded-xl border border-dashed border-neutral-200 dark:border-[#262626]">
          {emptyText}
        </div>
      ) : (
        <div className="divide-y divide-neutral-100 dark:divide-neutral-800/70 rounded-xl border border-neutral-200 dark:border-[#262626] overflow-hidden">
          {items.map((item) => (
            <div
              key={item}
              className="flex items-center justify-between gap-2 px-3.5 py-2.5 bg-white dark:bg-[#0A0A0A]/60 text-[12px] font-mono"
            >
              <span className="text-neutral-800 dark:text-neutral-200 truncate">{item}</span>
              <button
                type="button"
                title={removeLabel}
                onClick={() => onRemove(item)}
                className="w-8 h-8 grid place-items-center rounded-lg text-neutral-400 hover:text-rose-600 dark:hover:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-950/50 cursor-pointer shrink-0"
              >
                <Trash2 className="w-3.5 h-3.5" />
              </button>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
