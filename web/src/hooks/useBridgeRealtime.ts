import { useEffect, useState } from "react";
import type { BridgeState } from "../types.ts";

export type ConnectionStatus = "connecting" | "live" | "reconnecting" | "stopped";

const MUTATION_HEADERS: Record<string, string> = {
  "Content-Type": "application/json",
  "X-BridgeMCP-Console": "1",
};

const RECONNECT_DELAYS_MS = [1500, 3000, 5000, 8000, 10000] as const;

export interface PostDashboardOptions {
  retries?: number;
  timeoutMs?: number;
}

export async function postDashboard<T = Record<string, unknown>>(
  path: string,
  body: Record<string, unknown> = {},
  opts: PostDashboardOptions = {}
): Promise<T> {
  const retries = opts.retries ?? 0;
  const timeoutMs = opts.timeoutMs ?? 30_000;
  const payload = JSON.stringify(body);
  let lastError: unknown = null;

  for (let attempt = 0; attempt <= retries; attempt++) {
    try {
      const init: RequestInit = {
        method: "POST",
        headers: MUTATION_HEADERS,
        body: payload,
      };
      if (timeoutMs > 0 && typeof AbortSignal !== "undefined" && "timeout" in AbortSignal) {
        init.signal = AbortSignal.timeout(timeoutMs);
      }
      const res = await fetch(path, init);
      const data = (await res.json().catch(() => ({}))) as T & { error?: string };
      if (!res.ok) {
        throw new Error(data.error || `Request failed (HTTP ${res.status})`);
      }
      return data;
    } catch (err) {
      lastError = err;
      const isNetworkError =
        err instanceof TypeError && /fetch|network/i.test(err.message);
      if (!isNetworkError || attempt === retries) {
        throw err;
      }
      await new Promise((r) => setTimeout(r, 450 * (attempt + 1)));
    }
  }

  throw lastError instanceof Error ? lastError : new Error("Request failed");
}

/**
 * Pure realtime SSE subscription to /api/dashboard/events.
 * Updates immediately on every server event and ticks uptime every second
 * with capped exponential backoff on disconnects.
 */
export function useBridgeRealtime() {
  const [state, setState] = useState<BridgeState | null>(null);
  const [status, setStatus] = useState<ConnectionStatus>("connecting");

  useEffect(() => {
    let es: EventSource | null = null;
    let reconnectTimer: ReturnType<typeof setTimeout> | null = null;
    let reconnectAttempt = 0;
    let closedByUser = false;
    let disposed = false;

    const connect = () => {
      if (disposed || closedByUser) return;
      es = new EventSource("/api/dashboard/events");

      es.addEventListener("state", (ev) => {
        try {
          const parsed = JSON.parse((ev as MessageEvent).data) as BridgeState;
          reconnectAttempt = 0;
          setState(parsed);
          setStatus("live");
        } catch {
          // Ignore malformed frame
        }
      });

      es.addEventListener("tick", (ev) => {
        try {
          const { uptimeSec } = JSON.parse((ev as MessageEvent).data) as {
            uptimeSec: number;
          };
          reconnectAttempt = 0;
          setState((prev) =>
            prev ? { ...prev, stats: { ...prev.stats, uptimeSec } } : prev
          );
          setStatus("live");
        } catch {
          // Ignore
        }
      });

      es.addEventListener("shutdown", () => {
        closedByUser = true;
        setStatus("stopped");
        es?.close();
      });

      es.onerror = () => {
        es?.close();
        if (disposed || closedByUser) return;
        setStatus("reconnecting");
        const delay =
          RECONNECT_DELAYS_MS[
            Math.min(reconnectAttempt, RECONNECT_DELAYS_MS.length - 1)
          ];
        reconnectAttempt += 1;
        if (reconnectTimer) clearTimeout(reconnectTimer);
        reconnectTimer = setTimeout(connect, delay);
      };
    };

    connect();

    return () => {
      disposed = true;
      if (reconnectTimer) clearTimeout(reconnectTimer);
      es?.close();
    };
  }, []);

  return { state, status };
}
