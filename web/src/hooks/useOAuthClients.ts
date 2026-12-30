import { useCallback, useState } from "react";
import { postDashboard } from "./useBridgeRealtime.ts";

export interface NewOAuthClientCreds {
  clientId: string;
  clientSecret: string;
}

export function useOAuthClients({
  showToast,
  labels,
}: {
  showToast: (msg: string, tone?: "ok" | "err") => void;
  labels: {
    oauthToastClientCreated: string;
    oauthToastClientDeleted: string;
  };
}) {
  const [newClientCreds, setNewClientCreds] = useState<NewOAuthClientCreds | null>(null);

  const createClient = useCallback(
    async (clientName: string, redirectUri: string, confidential: boolean) => {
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
        showToast(labels.oauthToastClientCreated);
      } catch (err) {
        showToast(err instanceof Error ? err.message : "Error", "err");
      }
    },
    [showToast, labels.oauthToastClientCreated]
  );

  const deleteClient = useCallback(
    async (clientId: string) => {
      try {
        await postDashboard("/api/dashboard/oauth/clients/delete", { clientId });
        showToast(labels.oauthToastClientDeleted);
      } catch (err) {
        showToast(err instanceof Error ? err.message : "Error", "err");
      }
    },
    [showToast, labels.oauthToastClientDeleted]
  );

  const dismissNewClientCreds = useCallback(() => setNewClientCreds(null), []);

  return {
    newClientCreds,
    dismissNewClientCreds,
    createClient,
    deleteClient,
  };
}

export type OAuthClientsHook = ReturnType<typeof useOAuthClients>;
