"use client";

import { DirectionProvider } from "@manovaspace/ui";
import {
  LocalePreferenceProvider,
  useLocalePreference,
} from "@manovaspace/ui/experimental";
import { type ReactNode, useEffect, useRef } from "react";
import { type Locale, useI18n } from "../lib/i18n";

// Module-level constants on purpose: the kit re-reads storage whenever the
// identity of these arrays or the storage key changes.
const KIT_STORAGE_KEY = "falak-locale";
const KIT_LOCALES = ["fa", "en"] as const;
const KIT_RTL_LOCALES = ["fa"] as const;

function toAppLocale(value: string): Locale | null {
  return value === "fa" || value === "en" ? value : null;
}

/**
 * Keeps the kit locale and the app locale equal. The app locale (I18nProvider)
 * stays the source of truth on its own changes; a change made through the kit
 * setter is pulled into the app. The previous values decide which side moved,
 * so the two effects never push a stale value back over a fresh one.
 */
function LocaleSync() {
  const { locale: appLocale, setLocale: setAppLocale } = useI18n();
  const { locale: kitValue, setLocale: setKitLocale } = useLocalePreference();
  const kitLocale = toAppLocale(kitValue);
  const previous = useRef<{ app: Locale; kit: Locale | null }>({
    app: appLocale,
    kit: kitLocale,
  });

  useEffect(() => {
    const appChanged = appLocale !== previous.current.app;
    const kitChanged = kitLocale !== previous.current.kit;
    previous.current = { app: appLocale, kit: kitLocale };

    if (appChanged) {
      if (kitLocale !== appLocale) setKitLocale(appLocale);
      return;
    }
    if (kitChanged && kitLocale && kitLocale !== appLocale) {
      setAppLocale(kitLocale);
    }
  }, [appLocale, kitLocale, setAppLocale, setKitLocale]);

  return null;
}

/**
 * Mounts the kit LocalePreferenceProvider so kit components (DatePicker) get
 * the locale. Must sit inside I18nProvider, which owns the app locale.
 */
export function KitLocaleBridge({ children }: { children: ReactNode }) {
  const { locale } = useI18n();
  return (
    <DirectionProvider direction={locale === "fa" ? "rtl" : "ltr"}>
      <LocalePreferenceProvider
        storageKey={KIT_STORAGE_KEY}
        locales={KIT_LOCALES}
        defaultLocale="fa"
        rtlLocales={KIT_RTL_LOCALES}
      >
        <LocaleSync />
        {children}
      </LocalePreferenceProvider>
    </DirectionProvider>
  );
}
