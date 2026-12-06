import {
  createContext,
  type ReactNode,
  useContext,
  useEffect,
  useMemo,
  useState,
} from "react";
import { toPersianNumerals } from "../../shared/numerals";
import { type MessageKey, messages } from "./messages";

export type Locale = "fa" | "en";

export type { MessageKey } from "./messages";
export { messages } from "./messages";

type I18nValue = {
  locale: Locale;
  setLocale: (locale: Locale) => void;
  t: (key: MessageKey) => string;
  localizeDigits: (value: string) => string;
};

const I18nContext = createContext<I18nValue | null>(null);

export function I18nProvider({ children }: { children: ReactNode }) {
  const [locale, setLocale] = useState<Locale>("fa");

  useEffect(() => {
    try {
      const saved = localStorage.getItem("falak-locale") as Locale;
      if (saved === "fa" || saved === "en") setLocale(saved);
    } catch {}
  }, []);

  useEffect(() => {
    try {
      localStorage.setItem("falak-locale", locale);
    } catch {}
    if (typeof document !== "undefined") {
      document.documentElement.lang = locale;
      document.documentElement.dir = locale === "fa" ? "rtl" : "ltr";
    }
  }, [locale]);

  const value = useMemo<I18nValue>(
    () => ({
      locale,
      setLocale,
      t: (key) => messages[locale][key],
      localizeDigits: (value) =>
        locale === "fa" ? toPersianNumerals(value) : value,
    }),
    [locale],
  );

  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>;
}

export function useI18n() {
  const value = useContext(I18nContext);
  if (!value) throw new Error("useI18n must be used inside I18nProvider");
  return value;
}

export function useOptionalI18n() {
  return useContext(I18nContext);
}
