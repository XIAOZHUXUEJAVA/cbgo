import { createContext, useCallback, useContext, useEffect, useMemo, useState } from "react";
import type { ReactNode } from "react";
import { Events } from "@wailsio/runtime";
import { ThemeService } from "../../bindings/cbgo/app";

export type ThemeMode = "light" | "dark" | "system";

type ThemeContextValue = {
  mode: ThemeMode;
  setTheme: (mode: ThemeMode) => Promise<void>;
};

const THEME_CACHE_KEY = "cbgo-theme";
const DARK_MEDIA = "(prefers-color-scheme: dark)";
const ThemeContext = createContext<ThemeContextValue | null>(null);

function parseTheme(value: unknown): ThemeMode | null {
  return value === "light" || value === "dark" || value === "system" ? value : null;
}

function applyTheme(mode: ThemeMode) {
  const systemDark = window.matchMedia(DARK_MEDIA).matches;
  const resolved = mode === "system" ? (systemDark ? "dark" : "light") : mode;
  document.documentElement.classList.toggle("dark", resolved === "dark");
}

function readCachedTheme(): ThemeMode {
  try {
    return parseTheme(window.localStorage.getItem(THEME_CACHE_KEY)) ?? "light";
  } catch {
    return "light";
  }
}

function cacheTheme(mode: ThemeMode) {
  try {
    window.localStorage.setItem(THEME_CACHE_KEY, mode);
  } catch {
    // Storage may be unavailable; the backend setting remains the source of truth.
  }
}

export function ThemeProvider({ children }: { children: ReactNode }) {
  const [mode, setModeState] = useState<ThemeMode>(() => {
    const cached = readCachedTheme();
    applyTheme(cached);
    return cached;
  });

  useEffect(() => {
    applyTheme(mode);
    if (mode !== "system") return;
    const media = window.matchMedia(DARK_MEDIA);
    const onChange = () => applyTheme("system");
    media.addEventListener("change", onChange);
    return () => media.removeEventListener("change", onChange);
  }, [mode]);

  useEffect(() => {
    let active = true;
    const sync = (value: unknown) => {
      const next = parseTheme(value);
      if (!next || !active) return;
      cacheTheme(next);
      setModeState(next);
    };
    void ThemeService.GetTheme().then(sync).catch((error) => {
      console.error("读取外观设置失败", error);
    });
    const unsubscribe = Events.On("theme:changed", (event) => sync(event.data));
    return () => {
      active = false;
      unsubscribe();
    };
  }, []);

  const setTheme = useCallback(async (next: ThemeMode) => {
    const previous = mode;
    cacheTheme(next);
    setModeState(next);
    try {
      await ThemeService.SetTheme(next);
    } catch (error) {
      cacheTheme(previous);
      setModeState(previous);
      throw error;
    }
  }, [mode]);

  const value = useMemo(() => ({ mode, setTheme }), [mode, setTheme]);
  return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
}

export function useTheme() {
  const context = useContext(ThemeContext);
  if (!context) throw new Error("useTheme must be used within ThemeProvider");
  return context;
}
