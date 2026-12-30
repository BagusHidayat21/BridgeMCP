import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import type { BridgeState } from "../types.ts";

export type EndpointMode = "tunnel" | "domain" | "local";

export interface EndpointMeta {
  url: string;
  source: string;
  isPublic: boolean;
  mode: EndpointMode;
  publicOrigin: string;
}

export function useEndpoint({
  state,
  showToast,
  labels,
}: {
  state: BridgeState | null;
  showToast: (msg: string, tone?: "ok" | "err") => void;
  labels: {
    sourceLocalhost: string;
    sourceQuickTunnel: string;
    sourceCustomDomain: string;
    toastCopied: string;
    toastEndpointCopied: string;
  };
}) {
  const [copiedEndpoint, setCopiedEndpoint] = useState(false);
  const copiedTimerRef = useRef<number | null>(null);

  useEffect(() => {
    return () => {
      if (copiedTimerRef.current !== null) {
        window.clearTimeout(copiedTimerRef.current);
      }
    };
  }, []);

  const endpointMeta = useMemo<EndpointMeta>(() => {
    if (!state) {
      return {
        url: "—",
        source: labels.sourceLocalhost,
        isPublic: false,
        mode: "local",
        publicOrigin: "",
      };
    }
    if (state.tunnel.publicUrl) {
      return {
        url: `${state.tunnel.publicUrl}/mcp`,
        source: labels.sourceQuickTunnel,
        isPublic: true,
        mode: "tunnel",
        publicOrigin: state.tunnel.publicUrl,
      };
    }
    if (state.tunnelHosts.length > 0) {
      const origin = `https://${state.tunnelHosts[0]}`;
      return {
        url: `${origin}/mcp`,
        source: labels.sourceCustomDomain,
        isPublic: true,
        mode: "domain",
        publicOrigin: origin,
      };
    }
    return {
      url: state.endpoint,
      source: labels.sourceLocalhost,
      isPublic: false,
      mode: "local",
      publicOrigin: state.baseUrl,
    };
  }, [state, labels.sourceLocalhost, labels.sourceQuickTunnel, labels.sourceCustomDomain]);

  const copyText = useCallback(
    async (value: string, label?: string) => {
      try {
        await navigator.clipboard.writeText(value);
        showToast(label ?? labels.toastCopied);
      } catch (err) {
        showToast(err instanceof Error ? err.message : "Clipboard access denied", "err");
      }
    },
    [showToast, labels.toastCopied]
  );

  const copyEndpoint = useCallback(async () => {
    await copyText(endpointMeta.url, labels.toastEndpointCopied);
    if (copiedTimerRef.current !== null) {
      window.clearTimeout(copiedTimerRef.current);
    }
    setCopiedEndpoint(true);
    copiedTimerRef.current = window.setTimeout(() => {
      setCopiedEndpoint(false);
      copiedTimerRef.current = null;
    }, 1800);
  }, [copyText, endpointMeta.url, labels.toastEndpointCopied]);

  return {
    endpointMeta,
    activeEndpoint: endpointMeta.url,
    copiedEndpoint,
    copyText,
    copyEndpoint,
  };
}

export type EndpointHook = ReturnType<typeof useEndpoint>;
