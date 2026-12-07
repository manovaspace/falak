"use client";

import {
  createContext,
  type ReactNode,
  useContext,
  useEffect,
  useMemo,
  useState,
} from "react";

export type Locale = "fa" | "en";

const PERSIAN_DIGITS = ["۰", "۱", "۲", "۳", "۴", "۵", "۶", "۷", "۸", "۹"];

export function toPersianNumerals(input: string | number): string {
  return String(input).replace(
    /[0-9]/g,
    (char) => PERSIAN_DIGITS[Number(char)] ?? char,
  );
}

export type I18nValue<K extends string = string> = {
  locale: Locale;
  setLocale: (locale: Locale) => void;
  t: (key: K) => string;
  localizeDigits: (value: string | number) => string;
};

export type I18nProviderProps<K extends string = string> = {
  children: ReactNode;
  messages: Record<Locale, Record<K, string>>;
  storageKey: string;
  defaultLocale?: Locale;
  fallbackLocale?: Locale;
  localizeDigits?: (value: string | number, locale: Locale) => string;
};

const I18nContext = createContext<I18nValue<string> | null>(null);

export function I18nProvider<K extends string>({
  children,
  messages,
  storageKey,
  defaultLocale = "fa",
  fallbackLocale = "fa",
  localizeDigits: customLocalizeDigits,
}: I18nProviderProps<K>) {
  const [locale, setLocale] = useState<Locale>(defaultLocale);

  useEffect(() => {
    try {
      const saved = localStorage.getItem(storageKey) as Locale | null;
      if (saved === "fa" || saved === "en") setLocale(saved);
    } catch {}
  }, [storageKey]);

  useEffect(() => {
    try {
      localStorage.setItem(storageKey, locale);
    } catch {}
    if (typeof document !== "undefined") {
      document.documentElement.lang = locale;
      document.documentElement.dir = locale === "fa" ? "rtl" : "ltr";
    }
  }, [locale, storageKey]);

  const value = useMemo<I18nValue<string>>(
    () => ({
      locale,
      setLocale,
      t: (key) => {
        const dict = messages[locale] as Record<string, string>;
        const fallback = fallbackLocale
          ? (messages[fallbackLocale] as Record<string, string>)
          : undefined;
        return dict[key] || fallback?.[key] || String(key);
      },
      localizeDigits: (val) =>
        customLocalizeDigits
          ? customLocalizeDigits(val, locale)
          : locale === "fa"
            ? toPersianNumerals(val)
            : String(val),
    }),
    [locale, messages, fallbackLocale, customLocalizeDigits],
  );

  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>;
}

export function useI18n<K extends string = string>(): I18nValue<K> {
  const value = useContext(I18nContext);
  if (!value) throw new Error("useI18n must be used inside I18nProvider");
  return value as I18nValue<K>;
}

export function useOptionalI18n<
  K extends string = string,
>(): I18nValue<K> | null {
  return useContext(I18nContext) as I18nValue<K> | null;
}
