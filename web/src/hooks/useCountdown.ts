import { useEffect, useState } from "react";

export function useCountdown(createdAt: string, expiresAt: string) {
  const [nowMs, setNowMs] = useState(() => Date.now());

  useEffect(() => {
    setNowMs(Date.now());
    const id = window.setInterval(() => setNowMs(Date.now()), 500);
    return () => window.clearInterval(id);
  }, [createdAt, expiresAt]);

  const expiresMs = Date.parse(expiresAt);
  const createdMs = Date.parse(createdAt);
  const totalMs = Math.max(1000, expiresMs - createdMs);
  const remainingMs = Math.max(0, expiresMs - nowMs);
  const remainingSec = Math.ceil(remainingMs / 1000);
  const pct = Math.max(0, Math.min(100, (remainingMs / totalMs) * 100));

  return { remainingSec, pct };
}
