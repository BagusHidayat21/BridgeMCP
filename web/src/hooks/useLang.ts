import { useCallback, useState } from "react";
import type { Lang } from "../types.ts";

export function useLang() {
  const [lang, setLang] = useState<Lang>(
    () => (localStorage.getItem("bridgemcp_lang") as Lang) || "id"
  );

  const toggleLang = useCallback(() => {
    setLang((prev) => {
      const next: Lang = prev === "id" ? "en" : "id";
      localStorage.setItem("bridgemcp_lang", next);
      return next;
    });
  }, []);

  return { lang, toggleLang };
}
