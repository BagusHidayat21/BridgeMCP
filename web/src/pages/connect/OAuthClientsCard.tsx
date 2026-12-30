import { useState } from "react";
import { Copy, Plus, Trash2 } from "lucide-react";
import type { OAuthClientsHook } from "../../hooks/useOAuthClients.ts";
import type { OAuthClientSummary } from "../../types.ts";
import { BTN_PRIMARY, BTN_SECONDARY_SM, INPUT } from "../../components/ui.tsx";
import type { ConnectLabels } from "./types.ts";

export function OAuthClientsCard({
  clients,
  oauthClients,
  onCopyText,
  t,
}: {
  clients: OAuthClientSummary[];
  oauthClients: OAuthClientsHook;
  onCopyText: (value: string, label?: string) => void;
  t: ConnectLabels;
}) {
  const [nameInput, setNameInput] = useState("");
  const [redirectInput, setRedirectInput] = useState("");
  const [confidential, setConfidential] = useState(false);
  const [busy, setBusy] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!nameInput.trim() || !redirectInput.trim()) return;
    setBusy(true);
    try {
      await oauthClients.createClient(nameInput.trim(), redirectInput.trim(), confidential);
      setNameInput("");
      setRedirectInput("");
      setConfidential(false);
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="p-4 rounded-xl border border-neutral-200 dark:border-[#262626] bg-neutral-50/40 dark:bg-[#0A0A0A]/40 flex flex-col gap-3.5 min-w-0">
      <div className="flex items-center justify-between gap-2">
        <h3 className="text-[13px] font-semibold text-neutral-900 dark:text-neutral-100">
          {t.oauthClientsTitle}
        </h3>
        <span className="text-[11px] font-mono text-neutral-400">{clients.length}</span>
      </div>

      {oauthClients.newClientCreds && (
        <div className="p-3.5 rounded-xl bg-amber-50/70 dark:bg-amber-950/35 border border-amber-200/80 dark:border-amber-900/60 space-y-2 text-[12px]">
          <div className="flex items-center justify-between gap-2">
            <span className="font-medium text-amber-900 dark:text-amber-200">
              {t.oauthClientSecretOnce}
            </span>
            <button
              type="button"
              onClick={oauthClients.dismissNewClientCreds}
              className="text-[11px] text-amber-700 dark:text-amber-300 underline cursor-pointer"
            >
              OK
            </button>
          </div>
          <div className="flex items-center gap-2 font-mono text-[11px] min-w-0">
            <span className="truncate flex-1">{oauthClients.newClientCreds.clientId}</span>
            <button
              type="button"
              onClick={() => onCopyText(oauthClients.newClientCreds!.clientId)}
              className={`${BTN_SECONDARY_SM} shrink-0`}
            >
              <Copy className="w-3 h-3" />
            </button>
          </div>
          {oauthClients.newClientCreds.clientSecret && (
            <div className="flex items-center gap-2 font-mono text-[11px] min-w-0">
              <span className="truncate flex-1">
                {oauthClients.newClientCreds.clientSecret}
              </span>
              <button
                type="button"
                onClick={() => onCopyText(oauthClients.newClientCreds!.clientSecret)}
                className={`${BTN_SECONDARY_SM} shrink-0`}
              >
                <Copy className="w-3 h-3" />
              </button>
            </div>
          )}
        </div>
      )}

      <form onSubmit={(e) => void handleSubmit(e)} className="space-y-2.5">
        <div className="grid sm:grid-cols-2 gap-2">
          <input
            type="text"
            value={nameInput}
            onChange={(e) => setNameInput(e.target.value)}
            placeholder={t.oauthClientNamePlaceholder}
            className={`w-full ${INPUT}`}
          />
          <input
            type="text"
            value={redirectInput}
            onChange={(e) => setRedirectInput(e.target.value)}
            placeholder={t.oauthClientRedirectPlaceholder}
            className={`w-full ${INPUT}`}
          />
        </div>
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2">
          <label className="inline-flex items-center gap-2 text-[12px] text-neutral-600 dark:text-neutral-400 cursor-pointer">
            <input
              type="checkbox"
              checked={confidential}
              onChange={(e) => setConfidential(e.target.checked)}
              className="w-4 h-4 rounded accent-orange-600"
            />
            <span>{t.oauthClientConfidential}</span>
          </label>
          <button
            type="submit"
            disabled={busy || !nameInput.trim() || !redirectInput.trim()}
            className={`${BTN_PRIMARY} w-full sm:w-auto`}
          >
            <Plus className="w-3.5 h-3.5 shrink-0" />
            {t.oauthAddClient}
          </button>
        </div>
      </form>

      {clients.length === 0 ? (
        <div className="flex-1 min-h-[72px] grid place-items-center text-[12px] text-neutral-400 dark:text-neutral-500 px-3 py-4 text-center rounded-xl border border-dashed border-neutral-200 dark:border-[#262626]">
          {t.oauthClientsEmpty}
        </div>
      ) : (
        <div className="divide-y divide-neutral-100 dark:divide-neutral-800/70 rounded-xl border border-neutral-200 dark:border-[#262626] overflow-hidden">
          {clients.map((c) => (
            <div
              key={c.clientId}
              className="p-3 bg-white dark:bg-[#0A0A0A]/60 flex items-start justify-between gap-2 min-w-0"
            >
              <div className="min-w-0 space-y-0.5">
                <div className="flex items-center gap-2 flex-wrap">
                  <span className="text-[12px] font-semibold text-neutral-900 dark:text-neutral-100">
                    {c.clientName}
                  </span>
                  <span className="px-1.5 py-0.5 rounded text-[10px] font-mono bg-neutral-100 dark:bg-neutral-800 text-neutral-600 dark:text-neutral-300">
                    {c.dynamic ? t.oauthClientDynamic : t.oauthClientManual}
                  </span>
                </div>
                <div className="text-[11px] font-mono text-neutral-500 dark:text-neutral-400 truncate">
                  {c.clientId}
                </div>
                <div className="text-[11px] font-mono text-neutral-400 dark:text-neutral-500 truncate">
                  {c.redirectUris.join(", ")}
                </div>
              </div>
              <div className="flex items-center gap-1 shrink-0">
                <button
                  type="button"
                  onClick={() => onCopyText(c.clientId)}
                  className="w-8 h-8 grid place-items-center rounded-lg text-neutral-400 hover:text-neutral-900 dark:hover:text-neutral-100 hover:bg-neutral-100 dark:hover:bg-[#262626] cursor-pointer"
                >
                  <Copy className="w-3.5 h-3.5" />
                </button>
                <button
                  type="button"
                  onClick={() => void oauthClients.deleteClient(c.clientId)}
                  className="w-8 h-8 grid place-items-center rounded-lg text-neutral-400 hover:text-rose-600 dark:hover:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-950/50 cursor-pointer"
                >
                  <Trash2 className="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
