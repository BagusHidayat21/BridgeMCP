import { useCallback, useState } from "react";
import { postDashboard } from "./useBridgeRealtime.ts";
import type { PlaygroundTool } from "../pages/PlaygroundPage.tsx";

export function usePlayground() {
  const [tool, setTool] = useState<PlaygroundTool>("list_files");
  const [arg, setArg] = useState(".");
  const [output, setOutput] = useState("");
  const [meta, setMeta] = useState("");
  const [busy, setBusy] = useState(false);

  const run = useCallback(
    async (e: React.FormEvent) => {
      e.preventDefault();
      setBusy(true);
      try {
        const res = await postDashboard<{ output: string; durationMs: number }>(
          "/api/dashboard/playground",
          { tool, arg }
        );
        setOutput(res.output);
        setMeta(`${tool} · ${res.durationMs} ms`);
      } catch (err) {
        setOutput(err instanceof Error ? err.message : "Error");
        setMeta(`${tool} · error`);
      } finally {
        setBusy(false);
      }
    },
    [tool, arg]
  );

  return { tool, setTool, arg, setArg, output, meta, busy, run };
}
