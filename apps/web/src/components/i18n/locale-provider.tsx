"use client";

import { LocalePreferenceProvider, useLocalePreference } from "@manovaspace/ui";
import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useMemo,
} from "react";

import {
  isLocale,
  LOCALE_STORAGE_KEY,
  LOCALES,
  type Locale,
  type MessageKey,
  translate,
} from "@/i18n";

type LocaleContextValue = {
  locale: Locale;
  setLocale: (locale: Locale) => void;
  t: (key: MessageKey, vars?: Record<string, string | number>) => string;
  ready: boolean;
};

const LocaleContext = createContext<LocaleContextValue | null>(null);

function LocaleMessagesBridge({ children }: { children: ReactNode }) {
  const { locale, setLocale: setPrefLocale, ready } = useLocalePreference();

  const setLocale = useCallback(
    (next: Locale) => {
      setPrefLocale(next);
    },
    [setPrefLocale],
  );

  const safeLocale: Locale = isLocale(locale) ? locale : "en";

  const t = useCallback(
    (key: MessageKey, vars?: Record<string, string | number>) =>
      translate(safeLocale, key, vars),
    [safeLocale],
  );

  const value = useMemo(
    () => ({ locale: safeLocale, setLocale, t, ready }),
    [safeLocale, setLocale, t, ready],
  );

  return (
    <LocaleContext.Provider value={value}>{children}</LocaleContext.Provider>
  );
}

export function LocaleProvider({ children }: { children: ReactNode }) {
  return (
    <LocalePreferenceProvider
      storageKey={LOCALE_STORAGE_KEY}
      locales={LOCALES}
      defaultLocale="en"
      rtlLocales={["fa"]}
    >
      <LocaleMessagesBridge>{children}</LocaleMessagesBridge>
    </LocalePreferenceProvider>
  );
}

export function useLocale(): LocaleContextValue {
  const ctx = useContext(LocaleContext);
  if (!ctx) {
    throw new Error("useLocale must be used within LocaleProvider");
  }
  return ctx;
}

export function useT() {
  return useLocale().t;
}
