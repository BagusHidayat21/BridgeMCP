export type SnippetTab = "web" | "json" | "curl";

export function buildConnectSnippet({
  tab,
  endpoint,
  token,
  isOAuthOnly,
}: {
  tab: SnippetTab;
  endpoint: string;
  token: string;
  isOAuthOnly: boolean;
}): string {
  if (tab === "web") {
    if (isOAuthOnly) {
      return `MCP Server URL:\n${endpoint}\n\nAuth:\nOAuth 2.1 (Auto-Discovery — no static token needed)`;
    }
    return `MCP Server URL:\n${endpoint}\n\nHTTP Header:\nAuthorization: Bearer ${token}`;
  }

  if (tab === "json") {
    const serverConfig: Record<string, unknown> = { url: endpoint };
    if (!isOAuthOnly) {
      serverConfig.headers = { Authorization: `Bearer ${token}` };
    }
    return JSON.stringify({ mcpServers: { bridgemcp: serverConfig } }, null, 2);
  }

  const payload = JSON.stringify({
    jsonrpc: "2.0",
    id: 1,
    method: "tools/list",
    params: {},
  });
  const authHeader = isOAuthOnly ? "<OAUTH_ACCESS_TOKEN>" : token;

  return [
    `curl -X POST "${endpoint}" \\`,
    `  -H "Authorization: Bearer ${authHeader}" \\`,
    `  -H "Content-Type: application/json" \\`,
    `  -H "Accept: application/json, text/event-stream" \\`,
    `  -d '${payload}'`,
  ].join("\n");
}
