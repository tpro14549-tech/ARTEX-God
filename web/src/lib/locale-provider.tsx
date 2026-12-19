"use client";

import * as React from "react";

import enStrings from "../../public/locales/en/strings.json";
import zhStrings from "../../public/locales/zh/strings.json";

export type Locale = "en" | "zh";
export type TranslateVars = Record<string, string | number>;
export type TranslateFn = (key: string, vars?: TranslateVars) => string;

type LocaleContextType = {
  locale: Locale;
  setLocale: (locale: Locale) => void;
  t: TranslateFn;
};

const STORAGE_KEY = "artex-locale";
const DEFAULT_LOCALE: Locale = "en";

const catalogs: Record<Locale, Record<string, unknown>> = {
  en: enStrings as Record<string, unknown>,
  zh: zhStrings as Record<string, unknown>,
};

function isLocale(value: string | null | undefined): value is Locale {
  return value === "en" || value === "zh";
}

export function getCurrentLocale(): Locale {
  if (typeof window === "undefined") return DEFAULT_LOCALE;
  try {
    const stored = window.localStorage.getItem(STORAGE_KEY);
    if (isLocale(stored)) return stored;
    if (typeof navigator !== "undefined" && navigator.language.toLowerCase().startsWith("zh")) {
      return "zh";
    }
  } catch {
    // ignore storage errors
  }
  return DEFAULT_LOCALE;
}

function resolveKey(obj: Record<string, unknown>, key: string): string | undefined {
  let cur: unknown = obj;
  for (const part of key.split(".")) {
    if (cur && typeof cur === "object" && part in (cur as Record<string, unknown>)) {
      cur = (cur as Record<string, unknown>)[part];
    } else {
      return undefined;
    }
  }
  return typeof cur === "string" && cur !== "" ? cur : undefined;
}

export function translate(locale: Locale, key: string, vars?: TranslateVars): string {
  const primary = resolveKey(catalogs[locale], key);
  const fallback = primary ?? resolveKey(catalogs.en, key) ?? resolveKey(catalogs.zh, key) ?? key;
  if (!vars) return fallback;
  return fallback.replace(/\{(\w+)\}/g, (match, name: string) =>
    Object.prototype.hasOwnProperty.call(vars, name) ? String(vars[name]) : match,
  );
}

export const LocaleContext = React.createContext<LocaleContextType>({
  locale: DEFAULT_LOCALE,
  setLocale: () => {},
  t: (key, vars) => translate(DEFAULT_LOCALE, key, vars),
});

export function LocaleProvider({ children }: { children: React.ReactNode }) {
  const [locale, setLocaleState] = React.useState<Locale>(DEFAULT_LOCALE);

  React.useEffect(() => {
    const initial = getCurrentLocale();
    setLocaleState(initial);
    document.documentElement.lang = initial === "zh" ? "zh-CN" : "en";
  }, []);

  const setLocale = React.useCallback((next: Locale) => {
    try {
      window.localStorage.setItem(STORAGE_KEY, next);
    } catch {
      // ignore storage errors
    }
    if (typeof document !== "undefined") {
      document.documentElement.lang = next === "zh" ? "zh-CN" : "en";
    }
    setLocaleState(next);
  }, []);

  const t = React.useCallback<TranslateFn>((key, vars) => translate(locale, key, vars), [locale]);

  const value = React.useMemo(() => ({ locale, setLocale, t }), [locale, setLocale, t]);

  return <LocaleContext.Provider value={value}>{children}</LocaleContext.Provider>;
}

export const LocalesProvider = LocaleProvider;

export function useTranslation(): LocaleContextType {
  return React.useContext(LocaleContext);
}
